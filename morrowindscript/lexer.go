// Package morrowindscript has the lexer of chroma's morrowindscript as machine code.
package morrowindscript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(175, image)
