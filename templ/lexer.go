// Package templ has the lexer of chroma's templ as machine code.
package templ

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(275, image)
