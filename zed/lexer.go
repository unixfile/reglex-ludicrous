// Package zed has the lexer of chroma's zed as machine code.
package zed

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(319, image)
