// Package tcl has the lexer of chroma's tcl as machine code.
package tcl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(273, image)
