// Package holyc has the lexer of chroma's holyc as machine code.
package holyc

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(120, image)
