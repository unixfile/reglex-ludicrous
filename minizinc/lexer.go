// Package minizinc has the lexer of chroma's minizinc as machine code.
package minizinc

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(167, image)
