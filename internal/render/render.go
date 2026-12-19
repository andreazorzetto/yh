// Package render highlights YAML from goccy/go-yaml lexer tokens.
package render

import (
	"bufio"
	"errors"
	"io"
	"strings"

	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/token"

	"github.com/isindir/yeh/internal/theme"
)

const reset = "\x1b[0m"

// span is the visible text of one token, as rune indices into the source.
type span struct {
	start, end int
	element    theme.Element
	token      int
}

// Render writes src to w with each element wrapped in its style from th.
//
// Only bytes of src are written between the escape codes. Tokens decide where
// styles go but never what text is written, so fidelity holds even where the
// lexer's view of the input is wrong.
func Render(w io.Writer, src string, th theme.Theme) error {
	text := newSource(src)
	tokens := lexer.Tokenize(src)
	spans := locate(text, tokens)
	if errToken, ok := firstSyntaxError(tokens); ok {
		spans = flagInvalid(text, spans, errToken)
	}

	out := &styler{w: bufio.NewWriter(w)}
	cursor := 0
	for _, sp := range spans {
		start, end := text.offsets[sp.start], text.offsets[sp.end]
		out.plain(src[cursor:start])
		out.styled(src[start:end], th[sp.element].SGR())
		cursor = end
	}
	out.plain(src[cursor:])
	return out.finish()
}

func locate(text source, tokens token.Tokens) []span {
	var spans []span
	cursor := 0
	for i, tk := range tokens {
		visible := []rune(strings.Trim(tk.Origin, whitespace))
		if len(visible) == 0 {
			continue
		}
		start, end, ok := text.find(tk, visible, cursor)
		if !ok {
			continue
		}
		el := element(tk)
		if br := text.lastLineBreak(start, end); el == theme.Key && br >= 0 {
			// An implicit key is one line, so earlier lines are the value the
			// lexer ran on into the next key.
			value, _ := scalarElement(tk)
			spans = append(spans, span{start: start, end: br, element: value, token: i})
			start = br + 1
		}
		spans = append(spans, span{start: start, end: end, element: el, token: i})
		cursor = end
	}
	return spans
}

// maxParsedMappingKeys bounds the keys of any one mapping for which the parser
// is run: it takes time quadratic in the number of keys of a mapping.
const maxParsedMappingKeys = 10_000

// firstSyntaxError returns the index of the token at which the parser finds
// the first syntax error, which the lexer alone does not see. The parser
// rewires the links between tokens, so it runs only once they are classified.
func firstSyntaxError(tokens token.Tokens) (index int, ok bool) {
	if largestMapping(tokens) > maxParsedMappingKeys {
		return 0, false
	}
	// The parser is only consulted for the error location, so a panic in it
	// costs that location and nothing else.
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	positions := make([]int, len(tokens))
	for i, tk := range tokens {
		if tk.Position != nil {
			positions[i] = tk.Position.Offset
		}
	}
	_, err := parser.Parse(tokens, 0)
	var located interface{ GetToken() *token.Token }
	if !errors.As(err, &located) || located.GetToken() == nil {
		return 0, false
	}
	errToken := located.GetToken()
	if errToken.Type == token.DirectiveType {
		// The parser rejects a second directive before a document, which
		// YAML allows.
		return 0, false
	}
	for i, tk := range tokens {
		if tk == errToken {
			return i, true
		}
	}
	if errToken.Position == nil {
		return 0, false
	}
	for i, offset := range positions {
		if offset >= errToken.Position.Offset {
			return i, true
		}
	}
	return 0, false
}

// largestMapping estimates the most keys any one mapping has, counting keys
// that share a column with no shallower key between them in a document.
func largestMapping(tokens token.Tokens) int {
	type level struct{ column, keys int }
	var levels []level
	largest := 0
	for _, tk := range tokens {
		if tk.Type == token.DocumentHeaderType {
			levels = levels[:0]
			continue
		}
		if tk.NextType() != token.MappingValueType || tk.Position == nil {
			continue
		}
		column := tk.Position.Column
		for len(levels) > 0 && levels[len(levels)-1].column > column {
			levels = levels[:len(levels)-1]
		}
		if n := len(levels); n > 0 && levels[n-1].column == column {
			levels[n-1].keys++
		} else {
			levels = append(levels, level{column: column, keys: 1})
		}
		largest = max(largest, levels[len(levels)-1].keys)
	}
	return largest
}

// flagInvalid styles visible text as invalid from the token at errToken to the
// end of that line. A whitespace-only error token, such as a tab used for
// indentation, flags the visible text that follows it.
func flagInvalid(text source, spans []span, errToken int) []span {
	first := len(spans)
	for i, sp := range spans {
		if sp.token >= errToken {
			first = i
			break
		}
	}
	if first == len(spans) {
		return spans
	}
	end := text.lineEnd(spans[first].start)
	flagged := append([]span(nil), spans[:first]...)
	for _, sp := range spans[first:] {
		switch {
		case sp.start >= end:
			flagged = append(flagged, sp)
		case sp.end <= end:
			sp.element = theme.Invalid
			flagged = append(flagged, sp)
		default:
			flagged = append(flagged,
				span{start: sp.start, end: end, element: theme.Invalid, token: sp.token},
				span{start: end, end: sp.end, element: sp.element, token: sp.token})
		}
	}
	return flagged
}

// styler writes text with styles that wrap only visible text and that merge
// when the same style continues directly.
type styler struct {
	w    *bufio.Writer
	open string
}

func (s *styler) plain(text string) {
	if text == "" {
		return
	}
	s.close()
	_, _ = s.w.WriteString(text)
}

func (s *styler) styled(text, sgr string) {
	if sgr == "" {
		s.plain(text)
		return
	}
	for text != "" {
		rest := strings.TrimLeft(text, whitespace)
		s.plain(text[:len(text)-len(rest)])
		if rest == "" {
			return
		}
		end := strings.IndexAny(rest, lineBreaks)
		if end < 0 {
			end = len(rest)
		}
		visible := strings.TrimRight(rest[:end], whitespace)
		if s.open != sgr {
			s.close()
			_, _ = s.w.WriteString(sgr)
			s.open = sgr
		}
		_, _ = s.w.WriteString(visible)
		text = rest[len(visible):]
	}
}

func (s *styler) close() {
	if s.open != "" {
		_, _ = s.w.WriteString(reset)
		s.open = ""
	}
}

func (s *styler) finish() error {
	s.close()
	return s.w.Flush()
}
