// Package whiley has the lexer of chroma's whiley as machine code.
package whiley

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(312, image)
