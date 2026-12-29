// Package prql has the lexer of chroma's prql as machine code.
package prql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(218, image)
