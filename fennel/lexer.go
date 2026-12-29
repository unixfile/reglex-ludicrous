// Package fennel has the lexer of chroma's fennel as machine code.
package fennel

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(84, image)
