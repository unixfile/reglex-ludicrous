// Package bsl has the lexer of chroma's bsl as machine code.
package bsl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(36, image)
