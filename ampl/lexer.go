// Package ampl has the lexer of chroma's ampl as machine code.
package ampl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(9, image)
