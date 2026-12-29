// Package fortran has the lexer of chroma's fortran as machine code.
package fortran

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(87, image)
