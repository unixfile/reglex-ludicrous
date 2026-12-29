// Package xorg has the lexer of chroma's xorg as machine code.
package xorg

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(314, image)
