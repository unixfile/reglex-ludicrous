// Package svelte has the lexer of chroma's svelte as machine code.
package svelte

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(266, image)
