//go:build !linux || !amd64

package lud

// A Lexer has no code on this system.
type Lexer struct{}

var list [lexers + 1]*Lexer

// Register adds the lexer with a number.
func Register(id int, image string) *Lexer {
	list[id] = &Lexer{}
	return list[id]
}

// Load gives NoCode.
func (l *Lexer) Load() error { return NoCode }

// Forget does nothing.
func Forget() {}

// SpansOrChroma gives NoCode.
func (l *Lexer) SpansOrChroma(out []Span, text string) (src string, spans []Span, err error) {
	return text, out, NoCode
}

// SpansAppend gives NoCode.
func (l *Lexer) SpansAppend(out []Span, text string) (src string, spans []Span, err error) {
	return text, out, NoCode
}
