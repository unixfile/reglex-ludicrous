// Package awk has the lexer of chroma's awk as machine code.
package awk

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(23, image)
