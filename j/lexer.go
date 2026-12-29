// Package j has the lexer of chroma's j as machine code.
package j

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(132, image)
