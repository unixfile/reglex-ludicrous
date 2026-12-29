// Package scilab has the lexer of chroma's scilab as machine code.
package scilab

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(246, image)
