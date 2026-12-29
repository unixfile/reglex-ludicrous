// Package kdl has the lexer of chroma's kdl as machine code.
package kdl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(143, image)
