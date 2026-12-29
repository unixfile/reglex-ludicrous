// Package objectpascal has the lexer of chroma's objectpascal as machine code.
package objectpascal

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(188, image)
