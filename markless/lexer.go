// Package markless has the lexer of chroma's markless as machine code.
package markless

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(157, image)
