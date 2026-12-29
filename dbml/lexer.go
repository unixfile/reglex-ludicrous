// Package dbml has the lexer of chroma's dbml as machine code.
package dbml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(67, image)
