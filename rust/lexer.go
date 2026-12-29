// Package rust has the lexer of chroma's rust as machine code.
package rust

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(240, image)
