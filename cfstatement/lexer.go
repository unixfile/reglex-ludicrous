// Package cfstatement has the lexer of chroma's cfstatement as machine code.
package cfstatement

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(48, image)
