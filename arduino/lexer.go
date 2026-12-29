// Package arduino has the lexer of chroma's arduino as machine code.
package arduino

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(16, image)
