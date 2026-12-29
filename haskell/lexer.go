// Package haskell has the lexer of chroma's haskell as machine code.
package haskell

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(115, image)
