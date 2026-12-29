// Package wdte has the lexer of chroma's wdte as machine code.
package wdte

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(309, image)
