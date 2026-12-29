// Package nu has the lexer of chroma's nu as machine code.
package nu

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(186, image)
