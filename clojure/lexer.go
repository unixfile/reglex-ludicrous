// Package clojure has the lexer of chroma's clojure as machine code.
package clojure

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(52, image)
