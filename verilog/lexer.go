// Package verilog has the lexer of chroma's verilog as machine code.
package verilog

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(302, image)
