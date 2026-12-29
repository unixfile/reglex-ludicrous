// Package autoit has the lexer of chroma's autoit as machine code.
package autoit

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(22, image)
