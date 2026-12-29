// Package typespec has the lexer of chroma's typespec as machine code.
package typespec

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(292, image)
