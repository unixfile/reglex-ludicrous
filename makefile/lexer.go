// Package makefile has the lexer of chroma's makefile as machine code.
package makefile

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(154, image)
