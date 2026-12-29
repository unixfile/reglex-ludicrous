// Package stas has the lexer of chroma's stas as machine code.
package stas

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(264, image)
