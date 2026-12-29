// Package graphql has the lexer of chroma's graphql as machine code.
package graphql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(110, image)
