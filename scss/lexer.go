// Package scss has the lexer of chroma's scss as machine code.
package scss

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(247, image)
