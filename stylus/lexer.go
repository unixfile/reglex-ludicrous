// Package stylus has the lexer of chroma's stylus as machine code.
package stylus

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(265, image)
