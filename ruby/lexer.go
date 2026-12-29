// Package ruby has the lexer of chroma's ruby as machine code.
package ruby

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(239, image)
