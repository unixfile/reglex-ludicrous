// Package ebnf has the lexer of chroma's ebnf as machine code.
package ebnf

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(77, image)
