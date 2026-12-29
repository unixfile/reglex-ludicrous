// Package json has the lexer of chroma's json as machine code.
package json

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(137, image)
