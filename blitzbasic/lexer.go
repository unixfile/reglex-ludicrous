// Package blitzbasic has the lexer of chroma's blitzbasic as machine code.
package blitzbasic

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(32, image)
