// Package docopt has the lexer of chroma's docopt as machine code.
package docopt

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(74, image)
