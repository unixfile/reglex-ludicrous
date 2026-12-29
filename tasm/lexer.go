// Package tasm has the lexer of chroma's tasm as machine code.
package tasm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(272, image)
