// Package markdown has the lexer of chroma's markdown as machine code.
package markdown

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(156, image)
