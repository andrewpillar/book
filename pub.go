package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

var PubCmd = &Command{
	Usage: "pub <-f docx|pdf> <-wc count> <-o file> <-v> <file> [chapter,...]",
	Short: "publish the manuscript into a pdf or docx file",
	Long: `Publish the manuscript as the given format, either docx or pdf as specified via
the -f flag. If pdf, then pdfmom is used under the hood to produce the final
pdf.

The -wc flag can be given to only publish the first N words of the manuscript.
If given alongside a chapter, then the word count limit will be applied from
that chapter onwards.

The -o flag can be given to control the output name of the file. By default the
output name of the final file will be the name of the manuscript, suffixed with
the format, either pdf or docx.

The -o flag takes placeholder strings to better control the formatting of the
filename,

    %T - The title of the manuscript
    %A - The author of the manuscript
`,

	Run: pubCmd,
}

func sentenceEndPos(s string) int {
	i := bytes.IndexRune([]byte(s), '.')

	if i > -1 {
		return i
	}
	return bytes.IndexRune([]byte(s), '—')
}

func pubCmd(cmd *Command, args []string) error {
	var (
		format  string
		wc      int
		out     string
		verbose bool
	)

	fs := flag.NewFlagSet(cmd.Argv0, flag.ExitOnError)
	fs.StringVar(&format, "f", "", "the format to publish in, either docx or pdf")
	fs.IntVar(&wc, "wc", 0, "the number of words to publish")
	fs.StringVar(&out, "o", "", "write to file instead of the default")
	fs.BoolVar(&verbose, "v", false, "print the name of the file once published")
	fs.Parse(args)

	args = fs.Args()

	if len(args) == 0 {
		return ErrUsage
	}

	if format == "" {
		return ErrUsage
	}

	file := args[0]
	args = args[1:]

	chapters, err := ExpandChapters(args...)

	if err != nil {
		return err
	}

	info, err := ParseInfo(file)

	if err != nil {
		return err
	}

	dir := filepath.Dir(file)

	// Change into the directory of the source file being published. This ensures
	// any relative paths used in INCLUDE and PDF_IMAGE macros remain correct.
	if err := os.Chdir(dir); err != nil {
		return err
	}

	name := file[:len(file)-4] + "." + format

	if out != "" {
		buf := buffer{
			buf: []byte(out),
			pos: 0,
		}

		r := buf.get()

		tmp := make([]rune, 0, len(name))

	loop:
		for r != -1 {
			if r == '%' {
				switch buf.get() {
				case -1:
					break loop
				case 'T':
					tmp = append(tmp, []rune(info.Title)...)
				case 'A':
					tmp = append(tmp, []rune(info.Author)...)
				}

				r = buf.get()
				continue
			}

			tmp = append(tmp, r)
			r = buf.get()
		}
		name = string(tmp) + "." + format
	}

	// Since we're now in the same directory as the file itself, we can discard
	// the absolute path, and use the base.
	file = filepath.Base(file)
	name = filepath.Base(name)

	wordSum := 0
	inSentence := false

	chapterCount := 0
	write := true

	var ch *Chapter

	switch format {
	case "docx":
		if err := os.Remove(name); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}

		m, err := OpenManuscript(file)

		if err != nil {
			return err
		}

		if err := WriteToDOCX(name, info, m, wc, chapters); err != nil {
			return err
		}
	case "pdf":
		tmp, err := os.CreateTemp("", name)

		if err != nil {
			return err
		}

		m, err := OpenManuscript(file)

		if err != nil {
			return err
		}

		defer m.Close()

		for m.Parse() {
			if wc > 0 {
				if wordSum >= wc && !inSentence {
					break
				}
			}

			l := m.Line()

			if l.Macro == nil {
				wordSum += CountWords(l.Text)

				for _, r := range l.Text {
					inSentence = r != '.'
				}
				goto doWrite
			}

			switch l.Macro.Name {
			case "DOCTYPE":
				if l.Macro.Arg(0) == "CHAPTER" {
					chapterCount++

					ch = &Chapter{
						Count: chapterCount,
					}

					if len(chapters) > 0 {
						_, ok := chapters[strconv.Itoa(ch.Count)]
						write = ok
					}
				}
			case "CHAPTER":
				if ch != nil {
					ch.Number = l.Macro.Arg(0)

					if len(chapters) > 0 {
						if !write {
							_, ok := chapters[ch.Number]
							write = ok
						}
					}
				}
			case "CHAPTER_TITLE":
				if ch != nil {
					ch.Title = l.Macro.Arg(0)

					if len(chapters) > 0 {
						if !write {
							_, ok := chapters[ch.Title]
							write = ok
						}
					}
				}
			}

		doWrite:
			if write {
				if _, err := fmt.Fprintln(tmp, l.Text); err != nil {
					return err
				}
			}
		}

		defer os.Remove(tmp.Name())
		defer tmp.Close()

		f, err := os.Create(name)

		if err != nil {
			return err
		}

		defer f.Close()

		c := exec.Command("pdfmom", "-k", tmp.Name())
		c.Stdin = os.Stdin
		c.Stdout = f
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			return err
		}
	default:
		return errors.New("unrecognized publish format, must be one of: [docx, pdf]")
	}

	if verbose {
		cmd.Println(name)
	}
	return nil
}
