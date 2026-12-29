// Package go_template has the lexer of chroma's go_template as machine code.
package go_template

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(108, image)
