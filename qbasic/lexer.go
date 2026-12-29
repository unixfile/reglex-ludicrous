// Package qbasic has the lexer of chroma's qbasic as machine code.
package qbasic

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(223, image)
