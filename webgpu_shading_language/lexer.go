// Package webgpu_shading_language has the lexer of chroma's webgpu_shading_language as machine code.
package webgpu_shading_language

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(310, image)
