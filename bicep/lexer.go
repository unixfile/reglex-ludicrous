// Package bicep has the lexer of chroma's bicep as machine code.
package bicep

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(30, image)
