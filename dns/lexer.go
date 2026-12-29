// Package dns has the lexer of chroma's dns as machine code.
package dns

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(72, image)
