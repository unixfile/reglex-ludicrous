// Package al has the lexer of chroma's al as machine code.
package al

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(7, image)
