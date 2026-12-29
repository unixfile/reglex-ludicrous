// Package lua has the lexer of chroma's lua as machine code.
package lua

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(152, image)
