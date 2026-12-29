// Package smali has the lexer of chroma's smali as machine code.
package smali

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(251, image)
