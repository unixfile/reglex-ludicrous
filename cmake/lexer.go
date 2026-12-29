// Package cmake has the lexer of chroma's cmake as machine code.
package cmake

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(53, image)
