// Package csv has the lexer of chroma's csv as machine code.
package csv

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(61, image)
