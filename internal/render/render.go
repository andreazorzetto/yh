// Package render highlights YAML from goccy/go-yaml lexer tokens.
package render

import (
	"bufio"
	"io"
	"strings"

	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/token"

	"github.com/isindir/yeh/internal/theme"
)

const (
	lineBreaks = "\r\n"
	whitespace = " \t" + lineBreaks
	reset      = "\x1b[0m"
)

// Render writes src to w with each element wrapped in its style from th.
//
// Only bytes of src are written between the escape codes. Tokens decide where
// styles go but never what text is written, so output with styles removed is
// always src, even where the lexer's view of the input is wrong.
func Render(w io.Writer, src string, th theme.Theme) error {
	out := &styler{w: bufio.NewWriter(w)}
	cursor := 0
	for _, tk := range lexer.Tokenize(src) {
		text := strings.Trim(tk.Origin, whitespace)
		if text == "" {
			continue
		}
		i := strings.Index(src[cursor:], text)
		if i < 0 {
			continue
		}
		start := cursor + i
		end := start + len(text)
		out.plain(src[cursor:start])
		out.styled(src[start:end], th[element(tk)].SGR())
		cursor = end
	}
	out.plain(src[cursor:])
	return out.finish()
}

func element(tk *token.Token) theme.Element {
	if named, ok := anchorOrAliasName(tk); ok {
		return named
	}
	if isBlockScalarContent(tk) {
		return theme.BlockScalar
	}
	if inDirective(tk) {
		return theme.Document
	}
	if scalar, ok := scalarElement(tk.Type); ok {
		if tk.NextType() == token.MappingValueType || tk.PreviousType() == token.MappingKeyType {
			return theme.Key
		}
		return scalar
	}
	switch tk.Type {
	case token.MergeKeyType:
		return theme.Key
	case token.AnchorType:
		return theme.Anchor
	case token.AliasType:
		return theme.Alias
	case token.TagType:
		return theme.Tag
	case token.DocumentHeaderType, token.DocumentEndType:
		return theme.Document
	case token.CommentType:
		return theme.Comment
	case token.InvalidType:
		return theme.Invalid
	default:
		return theme.Indicator
	}
}

// anchorOrAliasName reports whether tk is the name of an anchor or alias,
// which the lexer emits as a separate token directly after a bare & or *.
func anchorOrAliasName(tk *token.Token) (theme.Element, bool) {
	prev := tk.Prev
	if prev == nil || tk.Origin == "" || strings.ContainsRune(whitespace, rune(tk.Origin[0])) {
		return 0, false
	}
	switch text := strings.Trim(prev.Origin, whitespace); {
	case prev.Type == token.AnchorType && text == "&":
		return theme.Anchor, true
	case prev.Type == token.AliasType && text == "*":
		return theme.Alias, true
	default:
		return 0, false
	}
}

// isBlockScalarContent reports whether tk is the content the lexer emits as a
// single string token after a | or > header and the header's comment, if any.
func isBlockScalarContent(tk *token.Token) bool {
	if tk.Type != token.StringType {
		return false
	}
	header := tk.Prev
	if header != nil && header.Type == token.CommentType {
		header = header.Prev
	}
	return header != nil && (header.Type == token.LiteralType || header.Type == token.FoldedType)
}

// inDirective reports whether tk is a %YAML or %TAG directive or one of its
// parameters, which the lexer emits as further tokens on the same line.
func inDirective(tk *token.Token) bool {
	if tk.Type == token.CommentType {
		return false
	}
	for t := tk; t != nil && t.Position.Line == tk.Position.Line; t = t.Prev {
		if t.Type == token.DirectiveType {
			return true
		}
	}
	return false
}

func scalarElement(t token.Type) (theme.Element, bool) {
	switch t {
	case token.StringType, token.SingleQuoteType, token.DoubleQuoteType:
		return theme.String, true
	case token.IntegerType, token.BinaryIntegerType, token.OctetIntegerType, token.HexIntegerType,
		token.FloatType, token.InfinityType, token.NanType:
		return theme.Number, true
	case token.BoolType:
		return theme.Bool, true
	case token.NullType, token.ImplicitNullType:
		return theme.Null, true
	default:
		return 0, false
	}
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
