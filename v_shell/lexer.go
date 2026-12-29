// Package v_shell has the lexer of chroma's v_shell as machine code.
package v_shell

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(299, image)
