// Package turtle has the lexer of chroma's turtle as machine code.
package turtle

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(288, image)
