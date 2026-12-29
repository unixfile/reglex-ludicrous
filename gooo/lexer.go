// Package gooo has the lexer of chroma's gooo as machine code.
package gooo

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(109, image)
