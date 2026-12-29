// Package vhdl has the lexer of chroma's vhdl as machine code.
package vhdl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(304, image)
