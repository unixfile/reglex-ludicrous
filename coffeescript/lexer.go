// Package coffeescript has the lexer of chroma's coffeescript as machine code.
package coffeescript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(55, image)
