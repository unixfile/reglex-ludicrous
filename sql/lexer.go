// Package sql has the lexer of chroma's sql as machine code.
package sql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(260, image)
