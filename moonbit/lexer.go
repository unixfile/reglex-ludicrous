// Package moonbit has the lexer of chroma's moonbit as machine code.
package moonbit

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(173, image)
