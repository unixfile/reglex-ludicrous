// Package hyprlang has the lexer of chroma's hyprlang as machine code.
package hyprlang

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(124, image)
