// Package pony has the lexer of chroma's pony as machine code.
package pony

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(207, image)
