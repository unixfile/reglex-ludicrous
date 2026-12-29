// Package kotlin has the lexer of chroma's kotlin as machine code.
package kotlin

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(144, image)
