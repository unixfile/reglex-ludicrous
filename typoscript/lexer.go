// Package typoscript has the lexer of chroma's typoscript as machine code.
package typoscript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(293, image)
