// Package materialize_sql_dialect has the lexer of chroma's materialize_sql_dialect as machine code.
package materialize_sql_dialect

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(159, image)
