# reglex-ludicrous

320 of the lexers of [chroma](https://github.com/alecthomas/chroma) as ready-made machine code. The Linux kernel becomes coloured HTML in 1.5 seconds on a 2024 laptop with the files in memory, and chroma takes 91.

Most programs don't need this, since a program with all of them is 152 MB. It is for a server that colours code of any language all day. As Go code, in [reglex-go](https://github.com/unixfile/reglex-go), all the lexers take minutes to compile and the program is twice as large.

There is nothing to compile: no C compiler, no cgo and no slow first build. `go get` is all it takes.

## Use

The root package has every language, with the functions of chroma's package `lexers`:

```go
import lexers "github.com/unixfile/reglex-ludicrous"

lexer := lexers.Get("go")
```

The lexers are chroma's own type `chroma.Lexer`, and chroma's formatters take their tokens.

For one language, import its package. The program then holds that language alone:

```go
import (
	"github.com/unixfile/reglex-ludicrous/json"
	"github.com/unixfile/reglex/rt/html"
)

src, spans, err := json.Lexer.SpansAppend(nil, text)
page := html.AppendSpans(nil, src, spans)
```

This is also the fastest way. A span is a type with a start and an end in `src`. `src` is the text with `\n` as its line ends, so take the text of a span from `src` and not from `text`. The list can be used again for the next text. `rt/html` turns the list into HTML, and `rt/tty` turns it into coloured text for a terminal. A language that calls others, eg HTML with CSS and JavaScript, needs their packages imported too.

## Where it runs

- Linux on amd64. Any such processor will do
- On other systems the root package compiles and gives chroma's own lexers. The package of one language gives an error there
- A system can forbid a program to load code, eg SELinux with `execmem` denied or systemd with `MemoryDenyWriteExecute=yes`. The root package gives chroma's own lexers there too

## What it costs

Size. A program with every lexer is 152 MB, against 8 MB with chroma's. One language takes from 61 kB to 3.2 MB, eg 165 kB for JSON and 3.2 MB for CSS. `go get` downloads 44 MB.

The first build of a program with every lexer takes 3.7 seconds on the same laptop from an empty build cache, Go's standard library included. After a change it takes 0.4 seconds.

The program holds the code of every language you import. A lexer is loaded when a text first needs it, which takes under a millisecond for most.

## The same tokens as chroma

Checked against chroma v3.1.1 on 2026-12-29, with no difference:

- 27,838 files in 258 languages, each whole and cut short
- Every file that has a lexer in Linux 7.4, LLVM 21.1.0 and Go 1.27.1, as HTML: about 91,000, 141,000 and 14,000

chroma gave up on 9 more files of Linux. The other languages have no file among these, and there the lexers were compared through reglex's own checks, which [its docs](https://github.com/unixfile/reglex/blob/master/doc/checks.md) describe. [doc/ludicrous.md](https://github.com/unixfile/reglex/blob/master/doc/ludicrous.md) has the commands that repeat all of this.

To compare on files of your own, put them in a directory for each language, eg `texts/go/`, and run this in a clone of this repository:

```sh
TEXTS=$PWD/texts go test -v -run TestFiles .
```

Two things differ from chroma's tokens: empty ones are left out, and some runs of one-character tokens of one type come as one.

Haxe, HTTP, Raku and Plan 9 rc are always chroma's own, also for a block of one in eg Markdown. So is a text that starts in another state than the first, one to be traced, and one too large for the lexer's memory of 1 GB. The package of a single language has no chroma to ask, so there such a block comes out plain.

## How the kernel was timed

All 97,294 files of Linux 7.4 are read, and the 91,068 that have a lexer become HTML in memory, 1.66 GB of source. The laptop has an Intel Core Ultra 5 125H and uses its 18 threads. The times are medians of five rounds, taken in turn on 2026-12-29.

| | reglex-ludicrous | chroma v3.1.1 |
|---|---|---|
| Files already in memory | 1.45 s | 90.9 s |
| Files read from the disk | 2.02 s | 93.8 s |

reglex-ludicrous writes its HTML with `rt/html` and chroma with its own formatter. chroma gave up on 7 files, where a rule ran for over two seconds.

[bench/kernel.sh](https://github.com/unixfile/reglex/blob/master/bench/kernel.sh) in reglex fetches the kernel and repeats this.

## Versions

The lexers are made from those of chroma v3.1.1. The module needs that version or a later v3.

[reglex](https://github.com/unixfile/reglex) makes every file here from [ludicrous/](https://github.com/unixfile/reglex/tree/master/ludicrous), and changes go there. [reglex-go](https://github.com/unixfile/reglex-go) has the lexers as Go code, for any system.

## License

MIT for reglex and chroma, BSD for Pygments, from which many of the lexers come. See [LICENSE](LICENSE), and pass it on with your program.
