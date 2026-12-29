// Package mason has the lexer of chroma's mason as machine code.
package mason

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(158, image)
