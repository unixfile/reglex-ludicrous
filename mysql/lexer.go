// Package mysql has the lexer of chroma's mysql as machine code.
package mysql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(177, image)
