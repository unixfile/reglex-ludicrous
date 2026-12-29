// Package quint has the lexer of chroma's quint as machine code.
package quint

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(225, image)
