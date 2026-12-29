// Package tlaplus has the lexer of chroma's tlaplus as machine code.
package tlaplus

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(281, image)
