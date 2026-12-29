// Package v has the lexer of chroma's v as machine code.
package v

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(298, image)
