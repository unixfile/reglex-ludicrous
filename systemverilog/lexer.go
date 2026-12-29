// Package systemverilog has the lexer of chroma's systemverilog as machine code.
package systemverilog

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(269, image)
