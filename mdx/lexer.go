// Package mdx has the lexer of chroma's mdx as machine code.
package mdx

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(163, image)
