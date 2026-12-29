// Package elixir has the lexer of chroma's elixir as machine code.
package elixir

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(78, image)
