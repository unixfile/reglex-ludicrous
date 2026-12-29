// Package solidity has the lexer of chroma's solidity as machine code.
package solidity

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(256, image)
