// Package desktop_entry has the lexer of chroma's desktop_entry as machine code.
package desktop_entry

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(68, image)
