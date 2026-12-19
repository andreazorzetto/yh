package render

import (
	"regexp"
	"strings"

	"github.com/goccy/go-yaml/token"

	"github.com/isindir/yeh/internal/theme"
)

// coreFloat is the YAML 1.2 core schema float, which the lexer leaves as a
// string when it has an exponent but no decimal point, such as 1e3.
var coreFloat = regexp.MustCompile(`^[-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?$`)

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
	if scalar, ok := scalarElement(tk); ok {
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

func scalarElement(tk *token.Token) (theme.Element, bool) {
	switch tk.Type {
	case token.StringType:
		if coreFloat.MatchString(tk.Value) {
			return theme.Number, true
		}
		return theme.String, true
	case token.SingleQuoteType, token.DoubleQuoteType:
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
