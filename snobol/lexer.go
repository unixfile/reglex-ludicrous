// Package snobol has the lexer of chroma's snobol as machine code.
package snobol

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(255, image)
