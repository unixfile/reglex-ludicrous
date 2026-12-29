// Package chapel has the lexer of chroma's chapel as machine code.
package chapel

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(50, image)
