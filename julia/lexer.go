// Package julia has the lexer of chroma's julia as machine code.
package julia

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(140, image)
