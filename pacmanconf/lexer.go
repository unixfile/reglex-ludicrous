// Package pacmanconf has the lexer of chroma's pacmanconf as machine code.
package pacmanconf

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(196, image)
