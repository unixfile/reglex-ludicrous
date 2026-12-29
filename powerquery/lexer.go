// Package powerquery has the lexer of chroma's powerquery as machine code.
package powerquery

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(211, image)
