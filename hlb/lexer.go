// Package hlb has the lexer of chroma's hlb as machine code.
package hlb

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(118, image)
