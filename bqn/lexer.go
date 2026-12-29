// Package bqn has the lexer of chroma's bqn as machine code.
package bqn

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(34, image)
