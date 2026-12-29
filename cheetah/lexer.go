// Package cheetah has the lexer of chroma's cheetah as machine code.
package cheetah

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(51, image)
