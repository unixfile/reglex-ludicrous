// Package spade has the lexer of chroma's spade as machine code.
package spade

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(258, image)
