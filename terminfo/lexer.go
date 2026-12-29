// Package terminfo has the lexer of chroma's terminfo as machine code.
package terminfo

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(277, image)
