// Package hlsl has the lexer of chroma's hlsl as machine code.
package hlsl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(119, image)
