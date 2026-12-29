// Package psl has the lexer of chroma's psl as machine code.
package psl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(219, image)
