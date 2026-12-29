// Package genshi_text has the lexer of chroma's genshi_text as machine code.
package genshi_text

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(99, image)
