// Package gleam has the lexer of chroma's gleam as machine code.
package gleam

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(103, image)
