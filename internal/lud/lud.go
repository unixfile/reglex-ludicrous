// Package lud runs lexers that are machine code, without cgo, a linker or a C
// library. A lexer is loaded when a text first needs it.
package lud

import (
	"slices"
	"strings"

	"github.com/unixfile/reglex/rt"
)

// A Span is a token of a text from Start to End, in bytes.
type Span = rt.Span

// A Trouble is why a text was not lexed.
type Trouble string

func (t Trouble) Error() string { return "reglex-ludicrous: " + string(t) }

const (
	GaveUp   Trouble = "the lexer gave up"
	TooLarge Trouble = "the text is too large"
	Chroma   Trouble = "the text needs chroma's own lexer"
	NoCode   Trouble = "there are no lexers for this system, only for Linux on amd64"
)

// Find looks up a name that is no lexer's name or alias, by chroma's rules. It
// gives the lexer, or nil with whether chroma alone has one. Without it such a
// name has no lexer. The root package sets it.
var Find func(name string) (l *Lexer, chroma bool)

// Block gives chroma's tokens of a block for a lexer that only chroma has, as
// types and lengths in characters in turn. It gives nil where they do not
// cover the block. The root package sets it with Find.
var Block func(name, text string, nested bool) []int32

// Get gives the lexer of a name or an alias, as it is or else in lower case,
// or nil.
func Get(s string) *Lexer {
	for _, s := range []string{s, strings.ToLower(s)} {
		i, ok := slices.BinarySearchFunc(nameList, s, func(n struct {
			name string
			id   int
		}, s string) int {
			return strings.Compare(n.name, s)
		})
		if ok {
			return list[nameList[i].id]
		}
	}
	return nil
}
