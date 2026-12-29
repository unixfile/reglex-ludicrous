// Package myghty has the lexer of chroma's myghty as machine code.
package myghty

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(176, image)
