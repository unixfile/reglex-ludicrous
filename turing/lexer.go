// Package turing has the lexer of chroma's turing as machine code.
package turing

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(287, image)
