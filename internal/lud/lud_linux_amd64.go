package lud

import (
	"encoding/binary"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

const (
	block = 1 << 30
	kept  = 1 << 26 // what a free block may keep of the memory it used
	stack = 2 << 20
	page  = 4096
)

// name and call are structs of shim.c.
type name struct {
	name  *byte
	lexer uintptr
	id    int64
}

type call struct {
	lexer        uintptr
	name         *byte
	text         *byte
	size         int64
	out          *Span
	room, n      int64
	names        *name
	nnames, need int64
	more         *name
	nmore, ask   int64
	plain        int64
	asked        *byte
	hosted       *hosted
	nhosted      int64
	used         int64
	block        *int32
	nblock       int64
	nested       int64
}

type hosted struct {
	v *int32
	n int64
}

const (
	newName  = 16   // the most names to look up for one text
	mostSeen = 4096 // the most names to remember
	blocksOf = 64   // the most blocks of one text to hand to chroma
)

// seen holds the names that Find was asked about, in order. It is replaced
// and never changed, since C reads it.
var seen struct {
	sync.Mutex
	list atomic.Pointer[[]name]
}

// Forget drops what Find has said, eg after another lexer is registered.
func Forget() {
	seen.Lock()
	seen.list.Store(nil)
	seen.Unlock()
}

func cstring(p *byte) string {
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return unsafe.String(p, n)
}

// decoded gives the name that the C wrote as s, with a NUL in it as C0 80.
func decoded(s string) string { return strings.ReplaceAll(s, "\xc0\x80", "\x00") }

// look asks Find about s and remembers the answer.
func look(s string) error {
	n := name{unsafe.StringData(s + "\x00"), 0, 0}
	if l, chroma := Find(decoded(s)); l != nil {
		if err := l.Load(); err != nil {
			return err
		}
		n.lexer, n.id = l.lexer, int64(l.id)
	} else if chroma {
		n.id = -1
	}
	seen.Lock()
	defer seen.Unlock()
	var old []name
	if p := seen.list.Load(); p != nil && len(*p) < mostSeen {
		old = *p
	}
	i, ok := slices.BinarySearchFunc(old, s, func(n name, s string) int { return strings.Compare(cstring(n.name), s) })
	if !ok {
		list := slices.Concat(old[:i], []name{n}, old[i:])
		seen.list.Store(&list)
	}
	return nil
}

//go:noescape
func enter(fn uintptr, c *call, sp uintptr) int32

// A Lexer lexes texts of one language.
type Lexer struct {
	id        int
	image     string
	once      sync.Once
	err       error
	fn, lexer uintptr
}

var (
	list [lexers + 1]*Lexer // by number
	// names is read by C, so it holds the lexers' addresses, 0 for one that is
	// not loaded.
	names = func() []name {
		size := 0
		for _, n := range nameList {
			size += len(n.name) + 1
		}
		text := make([]byte, 0, size)
		out := make([]name, len(nameList))
		for i, n := range nameList {
			at := len(text)
			text = append(append(text, n.name...), 0)
			out[i] = name{&text[at], 0, int64(n.id)}
		}
		return out
	}()
)

// Register adds the lexer with a number. The packages of the languages call it.
func Register(id int, image string) *Lexer {
	list[id] = &Lexer{id: id, image: image}
	return list[id]
}

// Load loads the lexer, if it is not. The first text would do the same. It
// gives an error where the system does not let a program load code.
func (l *Lexer) Load() error {
	l.once.Do(func() { l.err = l.load() })
	return l.err
}

func (l *Lexer) load() error {
	head := func(i int) int { return int(binary.LittleEndian.Uint32([]byte(l.image[4*i : 4*i+4]))) }
	code, size, places := head(0), head(1), head(2)
	mem, err := syscall.Mmap(-1, 0, (size+page-1)&^(page-1), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		return err
	}
	copy(mem, l.image[20:20+size])
	base := uintptr(unsafe.Pointer(&mem[0]))
	for i := range places {
		at := int(binary.LittleEndian.Uint32([]byte(l.image[20+size+4*i:][:4])))
		*(*uintptr)(unsafe.Pointer(&mem[at])) += base
	}
	err = syscall.Mprotect(mem[:code], syscall.PROT_READ|syscall.PROT_EXEC)
	if err == nil && len(mem) > code {
		err = syscall.Mprotect(mem[code:], syscall.PROT_READ)
	}
	if err != nil {
		syscall.Munmap(mem)
		return err
	}
	l.fn = base + uintptr(head(3))
	l.lexer = *(*uintptr)(unsafe.Pointer(&mem[head(4)]))
	for i := range names {
		if names[i].id == int64(l.id) {
			atomic.StoreUintptr(&names[i].lexer, l.lexer)
		}
	}
	return nil
}

// blocks holds the free blocks. A block is aligned to its size and lies
// outside Go's heap, which would clear it. The system gives a page of it only
// when it is touched.
var blocks struct {
	sync.Mutex
	free []uintptr
}

func take() uintptr {
	blocks.Lock()
	defer blocks.Unlock()
	if n := len(blocks.free); n > 0 {
		b := blocks.free[n-1]
		blocks.free = blocks.free[:n-1]
		return b
	}
	m, err := syscall.Mmap(-1, 0, 2*block, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE|syscall.MAP_NORESERVE)
	if err != nil {
		panic(err)
	}
	return (uintptr(unsafe.Pointer(&m[0])) + block - 1) &^ (block - 1)
}

func give(b uintptr) {
	blocks.Lock()
	blocks.free = append(blocks.free, b)
	blocks.Unlock()
}

// append appends the spans of text to out, which it grows when it must. The
// text has to be UTF-8 with \n as its line end. With plain, the part for a
// lexer that only chroma has comes out plain, else it gives the error Chroma.
func (l *Lexer) append(out []Span, text string, plain bool) ([]Span, error) {
	if err := l.Load(); err != nil {
		return out, err
	}
	base := take()
	defer func() {
		if len(text) > kept/32 {
			syscall.Syscall(syscall.SYS_MADVISE, base+kept, block-kept, syscall.MADV_DONTNEED)
		}
		give(base)
	}()
	if cap(out)-len(out) < 16 || cap(out)-len(out) < len(text)/16 {
		out = append(out, make([]Span, len(text)/4+16)...)[:len(out)]
	}
	var theirs []hosted
	for looked := 0; ; {
		free := out[len(out):cap(out)]
		c := call{lexer: l.lexer, text: unsafe.StringData(text), size: int64(len(text)), out: &free[0], room: int64(len(free)), names: &names[0], nnames: int64(len(names))}
		more := seen.list.Load()
		if more != nil {
			c.more, c.nmore = &(*more)[0], int64(len(*more))
		}
		if Find != nil && (looked < newName || !plain) {
			c.ask = 1
		}
		if plain {
			c.plain = 1
		}
		if len(theirs) > 0 {
			c.hosted, c.nhosted = &theirs[0], int64(len(theirs))
		}
		status := enter(l.fn, &c, base+stack)
		runtime.KeepAlive(more)
		runtime.KeepAlive(theirs)
		switch status {
		case 0:
			if c.n <= c.room {
				runtime.KeepAlive(text)
				return out[:len(out)+int(c.n)], nil
			}
			out = append(out, make([]Span, c.n)...)[:len(out)]
		case 2:
			return out, TooLarge
		case 4: // a lexer it calls is not loaded: load it and begin again
			if c.need == -1 { // a block for chroma: get its tokens and begin again
				if len(theirs) == blocksOf || Block == nil {
					return out, Chroma
				}
				v := Block(decoded(strings.Clone(cstring(c.asked))), string(unsafe.Slice(c.block, c.nblock)), c.nested != 0)
				if len(v) == 0 {
					return out, Chroma
				}
				theirs = append(theirs, hosted{&v[0], int64(len(v))})
				continue
			}
			if c.need == -2 {
				if looked++; looked > newName {
					return out, Chroma
				}
				if err := look(strings.Clone(cstring(c.asked))); err != nil {
					return out, err
				}
				continue
			}
			callee := list[c.need]
			if callee == nil {
				return out, Trouble("a lexer it calls is not imported")
			}
			if err := callee.Load(); err != nil {
				return out, err
			}
		default:
			return out, GaveUp
		}
	}
}

// source gives text as the lexer reads it. The lexer adds a last line end
// itself where its language needs one, and gives no token for it.
func source(text string, lf bool) string {
	if lf && strings.IndexByte(text, '\r') >= 0 {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	}
	if !utf8.ValidString(text) {
		text = string([]rune(text))
	}
	return text
}

// SpansAppend lexes text and appends its spans to out. They are places in
// src, which is text with \n as its line end and with a last one that the lexer
// may have added. A part for a lexer that only chroma has comes out plain.
func (l *Lexer) SpansAppend(out []Span, text string) (src string, spans []Span, err error) {
	return l.spans(out, text, true)
}

// SpansOrChroma is SpansAppend, but has chroma lex the parts for a lexer that
// only chroma has. It gives the error Chroma for a text with very many of them,
// or that names very many lexers.
func (l *Lexer) SpansOrChroma(out []Span, text string) (src string, spans []Span, err error) {
	return l.spans(out, text, false)
}

func (l *Lexer) spans(out []Span, text string, plain bool) (src string, spans []Span, err error) {
	src = source(text, true)
	n := len(out)
	spans, err = l.append(out, src, plain)
	if !strings.HasSuffix(src, "\n") && slices.ContainsFunc(spans[n:], func(s Span) bool { return int(s.End) > len(src) }) {
		src += "\n"
	}
	return src, spans, err
}
