// Package dtd has the lexer of chroma's dtd as machine code.
package dtd

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(75, image)
