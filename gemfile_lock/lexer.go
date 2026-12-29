// Package gemfile_lock has the lexer of chroma's gemfile_lock as machine code.
package gemfile_lock

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(95, image)
