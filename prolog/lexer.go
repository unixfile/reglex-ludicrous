// Package prolog has the lexer of chroma's prolog as machine code.
package prolog

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(213, image)
