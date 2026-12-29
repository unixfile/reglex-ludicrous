// Package modelica has the lexer of chroma's modelica as machine code.
package modelica

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(169, image)
