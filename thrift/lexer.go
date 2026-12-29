// Package thrift has the lexer of chroma's thrift as machine code.
package thrift

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(280, image)
