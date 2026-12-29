// Package newspeak has the lexer of chroma's newspeak as machine code.
package newspeak

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(181, image)
