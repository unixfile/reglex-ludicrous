// Package javascript has the lexer of chroma's javascript as machine code.
package javascript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(135, image)
