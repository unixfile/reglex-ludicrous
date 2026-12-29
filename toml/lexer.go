// Package toml has the lexer of chroma's toml as machine code.
package toml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(282, image)
