// Package odin has the lexer of chroma's odin as machine code.
package odin

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(191, image)
