// Package pkgconfig has the lexer of chroma's pkgconfig as machine code.
package pkgconfig

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(201, image)
