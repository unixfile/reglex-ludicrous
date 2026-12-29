// Package lilypond has the lexer of chroma's lilypond as machine code.
package lilypond

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(148, image)
