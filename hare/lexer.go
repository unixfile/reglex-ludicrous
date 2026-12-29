// Package hare has the lexer of chroma's hare as machine code.
package hare

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(114, image)
