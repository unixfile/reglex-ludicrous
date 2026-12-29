// Package sieve has the lexer of chroma's sieve as machine code.
package sieve

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(249, image)
