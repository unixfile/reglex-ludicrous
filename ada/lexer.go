// Package ada has the lexer of chroma's ada as machine code.
package ada

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(5, image)
