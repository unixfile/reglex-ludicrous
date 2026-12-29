// Package zig has the lexer of chroma's zig as machine code.
package zig

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(320, image)
