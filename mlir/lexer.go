// Package mlir has the lexer of chroma's mlir as machine code.
package mlir

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(168, image)
