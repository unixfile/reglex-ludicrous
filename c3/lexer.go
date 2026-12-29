// Package c3 has the lexer of chroma's c3 as machine code.
package c3

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(38, image)
