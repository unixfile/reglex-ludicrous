// Package antlr has the lexer of chroma's antlr as machine code.
package antlr

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(11, image)
