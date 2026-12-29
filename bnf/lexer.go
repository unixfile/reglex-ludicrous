// Package bnf has the lexer of chroma's bnf as machine code.
package bnf

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(33, image)
