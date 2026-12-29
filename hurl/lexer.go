// Package hurl has the lexer of chroma's hurl as machine code.
package hurl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(122, image)
