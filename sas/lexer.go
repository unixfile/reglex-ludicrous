// Package sas has the lexer of chroma's sas as machine code.
package sas

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(241, image)
