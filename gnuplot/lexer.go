// Package gnuplot has the lexer of chroma's gnuplot as machine code.
package gnuplot

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(105, image)
