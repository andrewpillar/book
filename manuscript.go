package main

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"unicode/utf8"
)

type buffer struct {
	buf []byte
	pos int
}

func (b *buffer) get() rune {
	if b.pos >= len(b.buf) {
		return -1
	}

	r := rune(b.buf[b.pos])
	w := 1

	if r >= utf8.RuneSelf {
		r, w = utf8.DecodeRune(b.buf[b.pos:])
	}

	b.pos += w

	return r
}

func (b *buffer) skipWhitespace() rune {
	r := b.get()

	for r == ' ' || r == '\t' {
		r = b.get()
	}
	return r
}

type Macro struct {
	Name string
	Args []string
}

func (m *Macro) Arg(n int) string {
	if n >= len(m.Args) {
		return ""
	}
	return m.Args[n]
}

type ManuscriptLine struct {
	Macro *Macro
	Text  string
}

type manuscriptInput struct {
	c  io.Closer
	sc *bufio.Scanner
}

type Manuscript struct {
	includes map[string]struct{}
	inputs   []*manuscriptInput
	line     *ManuscriptLine
	name     string
	err      error
}

type Token interface {
	aToken()
}

type Inline struct {
	Escape string
}

func (i *Inline) aToken() {}

type Text struct {
	Value string
}

func (t *Text) aToken() {}

func Tokenize(s string) []Token {
	buf := buffer{
		buf: []byte(s),
		pos: 0,
	}

	tmp := make([]rune, 0, len(s))
	toks := make([]Token, 0)

	r := buf.get()

	for r != -1 {
		if r == '\\' {
			if s := string(tmp); s != "" {
				toks = append(toks, &Text{
					Value: string(tmp),
				})
			}

			tmp = tmp[0:0]

			r = buf.get()

			if r == '*' || r == '[' {
				r = buf.get()

				if r == '[' {
					r = buf.get()
				}

				for r != -1 {
					if r == ']' {
						break
					}

					tmp = append(tmp, r)
					r = buf.get()
				}

				toks = append(toks, &Inline{
					Escape: string(tmp),
				})

				tmp = tmp[0:0]
				r = buf.get()

				continue
			}
		}

		tmp = append(tmp, r)
		r = buf.get()
	}

	if len(tmp) > 0 {
		toks = append(toks, &Text{
			Value: string(tmp),
		})
	}
	return toks
}

func OpenManuscript(name string) (*Manuscript, error) {
	f, err := os.Open(name)

	if err != nil {
		return nil, err
	}

	return &Manuscript{
		includes: make(map[string]struct{}),
		inputs: []*manuscriptInput{
			{
				c:  f,
				sc: bufio.NewScanner(f),
			},
		},
		name: name,
	}, nil
}

func (m *Manuscript) scan() (string, bool, error) {
	if len(m.inputs) == 0 {
		return "", false, nil
	}

	in := m.inputs[len(m.inputs)-1]

	if in.sc.Scan() {
		return in.sc.Text(), true, nil
	}

	if err := in.sc.Err(); err != nil {
		return "", false, err
	}

	in.c.Close()

	m.inputs = m.inputs[:len(m.inputs)-1]
	return m.scan()
}

func (m *Manuscript) Parse() bool {
redo:
	txt, ok, err := m.scan()

	if err != nil {
		m.err = err
		return false
	}

	if !ok {
		return false
	}

	if len(txt) == 0 {
		goto redo
	}

	m.line = &ManuscriptLine{
		Macro: nil,
		Text:  txt,
	}

	buf := buffer{
		buf: []byte(txt),
		pos: 0,
	}

	r := buf.get()

	if r == '\\' {
		r = buf.get()

		// Comment line, so skip over.
		if r == '#' || r == '"' {
			goto redo
		}
	}

	tmp := make([]rune, 0)

	if r == '.' {
		r = buf.skipWhitespace()

		for r != -1 {
			if r == ' ' || r == '\t' {
				break
			}

			tmp = append(tmp, r)
			r = buf.get()
		}

		m.line.Macro = &Macro{
			Name: string(tmp),
		}

		tmp = tmp[0:0]
		r = buf.skipWhitespace()

		inQuote := false

		for r != -1 {
			if r == ' ' || r == '\t' {
				if !inQuote {
					m.line.Macro.Args = append(m.line.Macro.Args, string(tmp))
					tmp = tmp[0:0]

					r = buf.skipWhitespace()
					continue
				}
			}

			if r == '"' {
				if inQuote {
					m.line.Macro.Args = append(m.line.Macro.Args, string(tmp))
					tmp = tmp[0:0]
				}

				inQuote = !inQuote
				r = buf.get()
				continue
			}

			tmp = append(tmp, r)
			r = buf.get()
		}

		if len(tmp) > 0 {
			m.line.Macro.Args = append(m.line.Macro.Args, string(tmp))
		}

		if m.line.Macro.Name == "INCLUDE" {
			if name := m.line.Macro.Arg(0); name != "" {
				if _, ok := m.includes[name]; ok {
					goto redo
				}

				if filepath.Base(m.name) == name {
					goto redo
				}

				f, err := os.Open(name)

				if err != nil {
					m.err = err
					return false
				}

				m.includes[name] = struct{}{}

				m.inputs = append(m.inputs, &manuscriptInput{
					c:  f,
					sc: bufio.NewScanner(f),
				})

				goto redo
			}
		}
	}
	return ok
}

func (m *Manuscript) Line() *ManuscriptLine {
	return m.line
}

func (m *Manuscript) Err() error {
	return m.err
}

func (m *Manuscript) Close() error {
	errs := make([]error, 0)

	for _, in := range m.inputs {
		if err := in.c.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

type Chapters struct {
	stab map[string]*Chapter
	itab map[int]*Chapter
	len  int
}

func (c *Chapters) add(ch *Chapter) {
	if c.stab == nil {
		c.stab = make(map[string]*Chapter)
	}

	if c.itab == nil {
		c.itab = make(map[int]*Chapter)
	}

	c.stab[ch.Title] = ch
	c.itab[ch.Count] = ch
	c.len++
}

func (c *Chapters) All() []*Chapter {
	if c.len == 0 {
		return nil
	}

	arr := make([]*Chapter, 0, c.len)

	for i := 0; i < c.len; i++ {
		arr = append(arr, c.itab[i+1])
	}
	return arr
}

func (c *Chapters) Get(key string) (*Chapter, bool) {
	i, err := strconv.Atoi(key)

	if err != nil {
		if c.stab == nil {
			return nil, false
		}

		ch, ok := c.stab[key]
		return ch, ok
	}

	if c.itab == nil {
		return nil, false
	}

	ch, ok := c.itab[i]
	return ch, ok
}

func (c *Chapters) Len() int {
	return c.len
}

// Info represents metadata about the Manuscript file itself.
type Info struct {
	Title     string
	Author    string
	Chapters  *Chapters
	WordCount int
}

func CountWords(s string) int {
	inWord := false
	wc := 0

	for _, r := range s {
		switch r {
		case ' ':
			fallthrough
		case '\t':
			if inWord {
				inWord = false
				wc++
			}
		default:
			inWord = true
		}
	}

	if len(s) > 0 {
		wc++
	}
	return wc
}

func ParseInfo(name string) (*Info, error) {
	m, err := OpenManuscript(name)

	if err != nil {
		return nil, err
	}

	info := Info{
		Chapters: &Chapters{},
	}

	var ch *Chapter

	for m.Parse() {
		l := m.Line()

		if l.Macro == nil {
			wc := CountWords(l.Text)

			info.WordCount += wc

			if ch != nil {
				ch.WordCount += wc
			}
			continue
		}

		switch l.Macro.Name {
		case "DOCTITLE":
			if info.Title == "" {
				info.Title = l.Macro.Arg(0)
			}
		case "AUTHOR":
			if info.Author == "" {
				info.Author = l.Macro.Arg(0)
			}
		case "DOCTYPE":
			if l.Macro.Arg(0) == "CHAPTER" {
				ch = &Chapter{
					Count:  info.Chapters.Len() + 1,
					String: "CHAPTER",
				}
			}
		case "CHAPTER":
			if ch != nil {
				if ch.Number == "" {
					ch.Number = l.Macro.Arg(0)
				}
			}
		case "CHAPTER_TITLE":
			if ch != nil {
				if ch.Title == "" {
					ch.Title = l.Macro.Arg(0)
				}
			}
		case "CHAPTER_STRING":
			if ch != nil {
				if ch.String == "" {
					ch.String = l.Macro.Arg(0)
				}
			}
		case "COLLATE":
			if ch != nil {
				if ch.Title != "" || ch.Number != "" {
					info.Chapters.add(ch)
				}
				ch = nil
			}
		}
	}

	if ch != nil {
		if ch.Title != "" || ch.Number != "" {
			info.Chapters.add(ch)
		}
	}
	return &info, nil
}

type Chapter struct {
	Count     int
	String    string
	Number    string
	Title     string
	WordCount int
}
