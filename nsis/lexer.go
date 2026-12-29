// Package nsis has the lexer of chroma's nsis as machine code.
package nsis

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(185, image)
