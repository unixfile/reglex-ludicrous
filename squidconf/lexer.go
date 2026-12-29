// Package squidconf has the lexer of chroma's squidconf as machine code.
package squidconf

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(261, image)
