// Package twig has the lexer of chroma's twig as machine code.
package twig

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(289, image)
