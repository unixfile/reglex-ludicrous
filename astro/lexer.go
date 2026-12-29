// Package astro has the lexer of chroma's astro as machine code.
package astro

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(19, image)
