// Package postscript has the lexer of chroma's postscript as machine code.
package postscript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(209, image)
