// Package fsharp has the lexer of chroma's fsharp as machine code.
package fsharp

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(89, image)
