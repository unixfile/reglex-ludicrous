// Package agda has the lexer of chroma's agda as machine code.
package agda

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(6, image)
