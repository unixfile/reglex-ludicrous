// Package nasm has the lexer of chroma's nasm as machine code.
package nasm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(178, image)
