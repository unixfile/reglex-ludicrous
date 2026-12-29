// Package handlebars has the lexer of chroma's handlebars as machine code.
package handlebars

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(113, image)
