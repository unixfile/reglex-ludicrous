// Package mcfunction has the lexer of chroma's mcfunction as machine code.
package mcfunction

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(162, image)
