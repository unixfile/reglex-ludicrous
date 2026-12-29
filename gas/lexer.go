// Package gas has the lexer of chroma's gas as machine code.
package gas

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(92, image)
