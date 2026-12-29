// Package brainfuck has the lexer of chroma's brainfuck as machine code.
package brainfuck

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(35, image)
