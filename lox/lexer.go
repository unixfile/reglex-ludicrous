// Package lox has the lexer of chroma's lox as machine code.
package lox

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(151, image)
