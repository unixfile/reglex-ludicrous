// Package genshi has the lexer of chroma's genshi as machine code.
package genshi

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(97, image)
