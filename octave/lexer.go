// Package octave has the lexer of chroma's octave as machine code.
package octave

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(190, image)
