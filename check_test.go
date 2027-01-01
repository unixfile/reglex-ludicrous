package lexers

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v3"
	theirs "github.com/alecthomas/chroma/v3/lexers"
)

// merged gives the tokens of text without empty ones, those of one type beside
// each other as one. A lexer that panics, as chroma does after 2 s, gives an error.
func merged(l chroma.Lexer, text string) (out []chroma.Token, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%v", p)
		}
	}()
	it, err := l.Tokenise(text)
	if err != nil {
		return nil, err
	}
	for k := range it {
		if n := len(out); k.Value == "" {
			continue
		} else if n > 0 && out[n-1].Type == k.Type {
			out[n-1].Value += k.Value
		} else {
			out = append(out, k)
		}
	}
	return out, nil
}

// TestFiles compares the tokens with chroma's for the files of TEXTS/LANGUAGE,
// all languages at once, so that lexers load while others run. LIMIT is the most
// bytes to take of a language, all if it is not set.
func TestFiles(t *testing.T) {
	if os.Getenv("TEXTS") == "" {
		t.Skip("TEXTS is not set")
	}
	dirs, _ := os.ReadDir(os.Getenv("TEXTS"))
	var wg sync.WaitGroup
	var mu sync.Mutex
	n, ours, gaveUp := 0, 0, 0
	most, _ := strconv.Atoi(os.Getenv("LIMIT"))
	var unknown []string
	limit := make(chan bool, 16)
	for _, d := range dirs {
		name := strings.ReplaceAll(d.Name(), "_", " ")
		if theirs.Get(name) == nil {
			name = d.Name()
		}
		if theirs.Get(name) == nil {
			unknown = append(unknown, d.Name())
			continue
		}
		l, c := Get(name), theirs.Get(name)
		if l == nil {
			continue
		}
		if _, ok := l.(*Lexer); !ok {
			continue
		}
		ours++
		files, _ := filepath.Glob(filepath.Join(os.Getenv("TEXTS"), d.Name(), "*"))
		wg.Go(func() {
			limit <- true
			defer func() { <-limit }()
			size := 0
			for _, f := range files {
				b, err := os.ReadFile(f)
				if size += len(b); err != nil || most > 0 && size > most {
					break
				}
				// The text as it is, and cut in the middle of a line or a character.
				for _, text := range []string{string(b), string(b[:len(b)*2/3])} {
					want, err := merged(c, text)
					if err != nil {
						mu.Lock()
						gaveUp++
						mu.Unlock()
						t.Logf("%s: chroma gives up on %d bytes: %.100v", f, len(text), err)
						continue
					}
					got, err := merged(l, text)
					if err != nil {
						t.Errorf("%s: no tokens of %d bytes: %.100v", f, len(text), err)
					} else if !reflect.DeepEqual(got, want) {
						t.Errorf("%s: the tokens of %d bytes differ from chroma's", f, len(text))
					}
				}
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	t.Logf("%d files, %d languages of %d, chroma gave up on %d texts", n, ours, len(All()), gaveUp)
	t.Log("no such lexer:", unknown)
}

func TestFirst(t *testing.T) {
	for _, name := range []string{"JSON", "CSS", "HTML", "Markdown"} {
		l := Get(name).(*Lexer)
		a := time.Now()
		l.SpansAppend(nil, "a\n")
		b := time.Now()
		l.SpansAppend(nil, "a\n")
		t.Logf("%s: the first text %v, the next %v", name, b.Sub(a), time.Since(b))
	}
}

// TestNamesNUL compares texts that name a lexer with a NUL in the name: chroma
// finds one for the ending of a file name alone.
func TestNamesNUL(t *testing.T) {
	texts := map[string]string{"svelte": "<script lang=\"typescript\x00\">y:A</script>"}
	for _, name := range []string{"json", "json\x00", "JSON\x00", "\x00json", "x\x00.json", "x\x00.JSON"} {
		texts["org"] += "#+begin_src " + name + "\n[1, 2]\n#+end_src\n"
	}
	for name, text := range texts {
		want, err := merged(theirs.Get(name), text)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := merged(Get(name), text); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, want)
		}
	}
}

// TestNames compares texts that name lexers in every way chroma knows: by
// file name and ending, those that only chroma has, and more unknown ones than
// are looked up for one text.
func TestNames(t *testing.T) {
	block := func(name, text string) string { return "a *b*\n\n```" + name + "\n" + text + "\n```\n\nc `d` é\n" }
	text := "x = \"1\" // é\nPOST / HTTP/1.1\nA: b\n"
	var many, all strings.Builder
	for i := range 3 * 16 {
		many.WriteString(block(fmt.Sprintf("nosuch%d", i), text))
	}
	texts := []string{many.String(), many.String() + block("gradle", text)}
	for _, name := range []string{"gradle", "main.go", "Dockerfile", "x.h", "GRADLE", "JSON", "Go", "md", "mermaid", "", "x/y.py", "a.py.orig", "é", "1"} {
		texts = append(texts, block(name, text))
		all.WriteString(block(name, text))
	}
	for _, name := range []string{"http", "HTTP", "raku", "haxe", "x.hx", "plan9rc"} {
		texts = append(texts, block(name, text))
	}
	texts = append(texts, all.String(), all.String()+block("http", text), "no line end\n\n```http\nGET / HTTP/1.1")
	http := block("http", text)
	if _, _, err := Get("markdown").(*Lexer).code.SpansOrChroma(nil, strings.Repeat(http, 3)); err != nil {
		t.Errorf("three blocks of HTTP go to chroma with the whole text: %v", err)
	}
	texts = append(texts, strings.Repeat(http, 3)+block("raku", text)+block("go", text), strings.Repeat(http, 70), strings.ReplaceAll(http, "\n", "\r\n"), "> "+http+"- "+http)
	for range 2 { // names are remembered the second time
		for _, text := range texts {
			want, err := merged(theirs.Get("markdown"), text)
			if err != nil {
				t.Fatal(err)
			}
			got, err := merged(Get("markdown"), text)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("Tokenise differs from chroma's, %v: %.80q", err, text)
			}
			src, spans, err := Get("markdown").(*Lexer).SpansAppend(nil, text)
			got = nil
			for _, s := range spans {
				if n := len(got); n > 0 && got[n-1].Type == chroma.TokenType(s.Type) {
					got[n-1].Value += src[s.Start:s.End]
				} else {
					got = append(got, chroma.Token{Type: chroma.TokenType(s.Type), Value: src[s.Start:s.End]})
				}
			}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("SpansAppend differs from chroma's, %v: %.80q", err, text)
			}
		}
	}
}
