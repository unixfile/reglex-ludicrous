// Package openscad has the lexer of chroma's openscad as machine code.
package openscad

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(194, image)
