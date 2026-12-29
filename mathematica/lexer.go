// Package mathematica has the lexer of chroma's mathematica as machine code.
package mathematica

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(160, image)
