package converter

import (
	"maps"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// highlightTheme is the chroma style used by both rendering engines.
const highlightTheme = "tokyonight-dark"

var highlightStyleOnce sync.Once

// ensureHighlightStyle registers the custom Tokyo Night Dark style once.
// chroma v2.2.0 does not bundle it, and token names stay within v2.2.0 exports.
func ensureHighlightStyle() {
	highlightStyleOnce.Do(registerHighlightStyle)
}

func registerHighlightStyle() {
	entries := make(chroma.StyleEntries)
	maps.Copy(entries, tokyoNightCoreEntries())
	maps.Copy(entries, tokyoNightNameEntries())
	maps.Copy(entries, tokyoNightLiteralEntries())
	styles.Register(chroma.MustNewStyle(highlightTheme, entries))
}

// tokyoNightCoreEntries covers base text, comments, keywords, operators, and generics.
func tokyoNightCoreEntries() chroma.StyleEntries {
	return chroma.StyleEntries{
		chroma.Background: tokyoNightFg + " bg:#1a1b2e",
		chroma.Text:       tokyoNightFg,
		chroma.Other:      tokyoNightFg,

		// Comments — muted blue-grey
		chroma.Comment:          tokyoNightComment,
		chroma.CommentHashbang:  tokyoNightComment,
		chroma.CommentMultiline: tokyoNightComment,
		chroma.CommentSingle:    tokyoNightComment,
		chroma.CommentSpecial:   tokyoNightComment,
		chroma.CommentPreproc:   tokyoNightPurple,

		// Keywords — purple
		chroma.Keyword:            tokyoNightPurple,
		chroma.KeywordConstant:    tokyoNightPurple,
		chroma.KeywordDeclaration: tokyoNightPurple,
		chroma.KeywordNamespace:   tokyoNightPurple,
		chroma.KeywordPseudo:      tokyoNightPurple,
		chroma.KeywordReserved:    tokyoNightPurple,
		chroma.KeywordType:        ChromeFooterColorCyan, // primitive types (int, string…) — cyan

		// Operators & punctuation
		chroma.Operator:     "#89ddff",        // light cyan
		chroma.OperatorWord: tokyoNightPurple, // word operators — purple
		chroma.Punctuation:  tokyoNightFg,

		// Generics (diffs, shell output…)
		chroma.Generic:           tokyoNightFg,
		chroma.GenericDeleted:    tokyoNightRed,
		chroma.GenericEmph:       "italic",
		chroma.GenericError:      tokyoNightRed,
		chroma.GenericHeading:    tokyoNightBlue + " bold",
		chroma.GenericInserted:   tokyoNightGreen + " bold",
		chroma.GenericOutput:     tokyoNightComment,
		chroma.GenericPrompt:     tokyoNightFg,
		chroma.GenericStrong:     "bold",
		chroma.GenericSubheading: tokyoNightBlue + " bold",
		chroma.GenericTraceback:  tokyoNightFg,
		chroma.GenericUnderline:  "underline",

		chroma.Error: tokyoNightRed,
	}
}

// tokyoNightNameEntries maps identifier token types:
// variables → neutral fg, types/classes → cyan, functions → blue.
func tokyoNightNameEntries() chroma.StyleEntries {
	return chroma.StyleEntries{
		chroma.Name:                 tokyoNightFg,
		chroma.NameAttribute:        tokyoNightBlue,        // struct tags / HTML attrs — blue
		chroma.NameBuiltin:          ChromeFooterColorCyan, // built-in functions — cyan
		chroma.NameBuiltinPseudo:    tokyoNightFg,
		chroma.NameClass:            ChromeFooterColorCyan, // type / class names — cyan
		chroma.NameConstant:         tokyoNightOrange,      // named constants — orange
		chroma.NameDecorator:        tokyoNightBlue,
		chroma.NameEntity:           tokyoNightFg,
		chroma.NameException:        ChromeFooterColorCyan,
		chroma.NameFunction:         tokyoNightBlue, // function names — blue
		chroma.NameLabel:            ChromeFooterColorCyan + " italic",
		chroma.NameNamespace:        tokyoNightFg,
		chroma.NameOther:            tokyoNightFg,
		chroma.NameTag:              tokyoNightPurple,
		chroma.NameVariable:         tokyoNightFg, // local variables — neutral fg
		chroma.NameVariableClass:    ChromeFooterColorCyan,
		chroma.NameVariableGlobal:   tokyoNightFg,
		chroma.NameVariableInstance: "#e0af68", // instance fields — warm yellow
	}
}

// tokyoNightLiteralEntries covers dates, strings (green), and numbers (orange).
func tokyoNightLiteralEntries() chroma.StyleEntries {
	return chroma.StyleEntries{
		chroma.Literal:     tokyoNightFg,
		chroma.LiteralDate: tokyoNightGreen,

		// Strings — green
		chroma.LiteralString:         tokyoNightGreen,
		chroma.LiteralStringBacktick: tokyoNightGreen,
		chroma.LiteralStringChar:     tokyoNightGreen,
		chroma.LiteralStringDoc:      tokyoNightGreen,
		chroma.LiteralStringDouble:   tokyoNightGreen,
		chroma.LiteralStringEscape:   tokyoNightPurple, // escape sequences — purple
		chroma.LiteralStringHeredoc:  tokyoNightGreen,
		chroma.LiteralStringInterpol: tokyoNightGreen,
		chroma.LiteralStringOther:    tokyoNightGreen,
		chroma.LiteralStringRegex:    tokyoNightGreen,
		chroma.LiteralStringSingle:   tokyoNightGreen,
		chroma.LiteralStringSymbol:   tokyoNightGreen,

		// Numbers — orange
		chroma.LiteralNumber:            tokyoNightOrange,
		chroma.LiteralNumberBin:         tokyoNightOrange,
		chroma.LiteralNumberFloat:       tokyoNightOrange,
		chroma.LiteralNumberHex:         tokyoNightOrange,
		chroma.LiteralNumberInteger:     tokyoNightOrange,
		chroma.LiteralNumberIntegerLong: tokyoNightOrange,
		chroma.LiteralNumberOct:         tokyoNightOrange,
	}
}

// tokenize returns the chroma token stream for the given language and source.
// Falls back to plain-text when the language is unknown.
func tokenize(lang, src string) ([]chroma.Token, error) {
	ensureHighlightStyle()

	var lexer chroma.Lexer
	if lang != "" {
		lexer = lexers.Get(strings.ToLower(lang))
	}
	if lexer == nil {
		lexer = lexers.Analyse(src)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	iter, err := lexer.Tokenise(nil, src)
	if err != nil {
		return nil, err
	}
	if iter != nil {
		return iter.Tokens(), nil
	}
	return []chroma.Token{{Type: chroma.Text, Value: src}}, nil
}

// tokenRGB returns the foreground RGB for a chroma token type using highlightTheme.
// Falls back to plain code foreground (#c0caf5) when the token has no assigned color.
func tokenRGB(t chroma.TokenType) (r, g, b uint8) {
	ensureHighlightStyle()
	style := styles.Get(highlightTheme)
	if style == nil {
		return uint8(HighlightColorR), uint8(HighlightColorG), uint8(HighlightColorB)
	}
	if c := style.Get(t).Colour; c != 0 {
		return c.Red(), c.Green(), c.Blue()
	}
	return uint8(HighlightColorR), uint8(HighlightColorG), uint8(HighlightColorB)
}

// splitTokensByLine groups a flat token list into per-line slices, splitting
// on \n within token values.
func splitTokensByLine(tokens []chroma.Token) [][]chroma.Token {
	var lines [][]chroma.Token
	var current []chroma.Token

	for _, tok := range tokens {
		parts := strings.Split(tok.Value, "\n")
		for i, part := range parts {
			if part != "" {
				current = append(current, chroma.Token{Type: tok.Type, Value: part})
			}
			if i < len(parts)-1 {
				lines = append(lines, current)
				current = []chroma.Token{}
			}
		}
	}
	if len(current) > 0 {
		lines = append(lines, current)
	}
	return lines
}
