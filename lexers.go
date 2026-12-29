package lexers

import (
	"fmt"
	"iter"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v3"
	theirs "github.com/alecthomas/chroma/v3/lexers"

	"github.com/unixfile/reglex-ludicrous/internal/lud"
)

// A Span is a token of a text from Start to End, in bytes.
type Span = lud.Span

// Lexer is a chroma.Lexer.
type Lexer struct {
	chroma.Lexer // chroma's own, for its config and for what this one lacks
	code         *lud.Lexer
}

// SpansAppend lexes text and appends its spans to out. They are places in
// src, which is text with \n as its line end and with a last one that the lexer
// may have added. chroma's own lexer takes what Tokenise says.
func (l *Lexer) SpansAppend(out []Span, text string) (src string, spans []Span, err error) {
	src, spans, err = l.code.SpansOrChroma(out, text)
	if err == nil || err == lud.GaveUp {
		return src, spans, err
	}
	it, err := l.Lexer.Tokenise(text)
	if err != nil {
		return text, out, err
	}
	var b strings.Builder
	spans = out
	for t := range it {
		if t.Value == "" {
			continue
		}
		start := b.Len()
		b.WriteString(t.Value)
		if n := len(spans); n > len(out) && spans[n-1].Type == int32(t.Type) {
			spans[n-1].End = int32(b.Len())
		} else {
			spans = append(spans, Span{Type: int32(t.Type), Start: int32(start), End: int32(b.Len())})
		}
	}
	return b.String(), spans, nil
}

// Tokenise gives the tokens of text. chroma's own lexer takes a text that
// starts in another state than root, is part of another or is to be traced,
// one that calls a lexer only chroma has, eg an HTTP block in Markdown, one
// that is too large, and any text on a system that does not let a program load
// code.
func (l *Lexer) Tokenise(text string, options ...chroma.TokeniseOption) (iter.Seq[chroma.Token], error) {
	o := chroma.NewTokeniseOptions(options...)
	if o.State != "root" || o.Nested || o.Trace != nil || !o.EnsureLF || l.code.Load() != nil {
		return l.Lexer.Tokenise(text, options...)
	}
	return func(yield func(chroma.Token) bool) {
		src, spans, err := l.code.SpansOrChroma(nil, text)
		if err == lud.TooLarge || err == lud.Chroma {
			it, err := l.Lexer.Tokenise(text, options...)
			if err != nil {
				panic(err)
			}
			it(yield)
			return
		}
		if err != nil {
			panic(fmt.Errorf("%s: %w", l.Config().Name, err))
		}
		for _, s := range spans {
			if !yield(chroma.Token{Type: chroma.TokenType(s.Type), Value: src[s.Start:s.End]}) {
				return
			}
		}
	}, nil
}

func init() {
	// A name in a text, eg of a code block in Markdown, may be a file name or
	// its ending, which chroma's registry knows.
	lud.Find = func(name string) (*lud.Lexer, bool) {
		switch l := GlobalLexerRegistry.Get(name).(type) {
		case nil:
			return nil, false
		case *Lexer:
			return l.code, false
		default:
			return nil, true
		}
	}
	lud.Block = block
}

// block lexes a part of a text with a lexer that only chroma has, as chroma
// does for its own lexers. It gives nil where the tokens are not the text, or
// where chroma panics: chroma's own lexer then takes the whole text.
func block(name, text string, nested bool) (out []int32) {
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	l := GlobalLexerRegistry.Get(name)
	if l == nil {
		return nil
	}
	it, err := l.Tokenise(text, func(o *chroma.TokeniseOptions) {
		if nested {
			o.Nested, o.EnsureLF = true, false
		}
	})
	if err != nil {
		return nil
	}
	at := 0
	for t := range it {
		if t.Type == chroma.Ignore || !strings.HasPrefix(text[at:], t.Value) {
			return nil
		}
		if at += len(t.Value); t.Value != "" {
			out = append(out, int32(t.Type), int32(utf8.RuneCountInString(t.Value)))
		}
	}
	if at != len(text) {
		return nil
	}
	return out
}

// SetRegistry does nothing but for texts that chroma's own lexer takes: the
// lexers here find each other.
func (l *Lexer) SetRegistry(r *chroma.LexerRegistry) chroma.Lexer {
	l.Lexer.SetRegistry(r)
	return l
}

// SetAnalyser sets the function AnalyseText calls.
func (l *Lexer) SetAnalyser(f func(text string) float32) chroma.Lexer {
	l.Lexer.SetAnalyser(f)
	return l
}

// byHand are the lexers that stay chroma's own: reglex has none for the first
// three, and that of Plan 9 rc comes from an XML file chroma does not use.
var byHand = map[string]bool{"Haxe": true, "HTTP": true, "Raku": true, "Plan 9 rc": true}

// GlobalLexerRegistry holds the lexers this package gives.
var GlobalLexerRegistry = func() *chroma.LexerRegistry {
	reg := chroma.NewLexerRegistry()
	for _, c := range theirs.All() {
		if code := lud.Get(c.Config().Name); code != nil && !byHand[c.Config().Name] {
			reg.Register(&Lexer{c, code})
		} else {
			reg.Register(c)
		}
	}
	return reg
}()

// Fallback is the lexer for a text that no other is found for.
var Fallback = theirs.Fallback

// All gives the lexers, sorted by name.
func All() []chroma.Lexer { return GlobalLexerRegistry.All() }

// Names gives the names of the lexers, and their aliases too if asked.
func Names(withAliases bool) []string { return GlobalLexerRegistry.Names(withAliases) }

// Aliases gives the aliases of the lexers. A lexer without one is left out
// or gives its name.
func Aliases(skipWithoutAliases bool) []string {
	return GlobalLexerRegistry.Aliases(skipWithoutAliases)
}

// Get gives the lexer of a name, an alias or a file name, or nil.
func Get(name string) chroma.Lexer { return GlobalLexerRegistry.Get(name) }

// MatchMimeType gives the lexer of a MIME type, or nil.
func MatchMimeType(mimeType string) chroma.Lexer {
	return GlobalLexerRegistry.MatchMimeType(mimeType)
}

// Match gives the lexer of a file name, or nil.
func Match(filename string) chroma.Lexer { return GlobalLexerRegistry.Match(filename) }

// Register adds a lexer.
func Register(lexer chroma.Lexer) chroma.Lexer {
	defer lud.Forget()
	return GlobalLexerRegistry.Register(lexer)
}

// Analyse gives the lexer that scores a text highest, or nil.
func Analyse(text string) chroma.Lexer { return GlobalLexerRegistry.Analyse(text) }
