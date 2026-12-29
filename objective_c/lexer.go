// Package objective_c has the lexer of chroma's objective_c as machine code.
package objective_c

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(187, image)
