// Package arturo has the lexer of chroma's arturo as machine code.
package arturo

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(18, image)
