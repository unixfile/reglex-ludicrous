// Package llvm has the lexer of chroma's llvm as machine code.
package llvm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(150, image)
