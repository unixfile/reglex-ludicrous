// Package idris has the lexer of chroma's idris as machine code.
package idris

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(125, image)
