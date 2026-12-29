// Package smarty has the lexer of chroma's smarty as machine code.
package smarty

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(253, image)
