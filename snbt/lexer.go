// Package snbt has the lexer of chroma's snbt as machine code.
package snbt

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(254, image)
