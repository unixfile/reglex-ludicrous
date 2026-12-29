// Package iscdhcpd has the lexer of chroma's iscdhcpd as machine code.
package iscdhcpd

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(131, image)
