// Package perl has the lexer of chroma's perl as machine code.
package perl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(197, image)
