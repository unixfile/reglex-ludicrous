// Package batchfile has the lexer of chroma's batchfile as machine code.
package batchfile

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(27, image)
