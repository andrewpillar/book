package main

import (
	"bytes"
	"strconv"
	"strings"
)

var CatCmd = &Command{
	Usage: "cat <file> [chapter,...]",
	Short: "print out text content of the manuscript",
	Run:   catCmd,
}

func PrintEpigraph(cmd *Command, m *Manuscript) error {
	for m.Parse() {
		l := m.Line()

		if l.Macro == nil {
			for _, tok := range Tokenize(l.Text) {
				if txt, ok := tok.(*Text); ok {
					cmd.Print(txt.Value)
				}
			}

			cmd.Println()
			continue
		}

		if l.Macro.Name == "EPIGRAPH" {
			if l.Macro.Arg(0) == "OFF" {
				cmd.Println()
				return nil
			}
		}
	}

	if err := m.Err(); err != nil {
		return err
	}
	return nil
}

func PrintParagraph(cmd *Command, m *Manuscript) error {
	var buf bytes.Buffer

	newline := false

	for m.Parse() {
		l := m.Line()

		if l.Macro == nil {
			for _, tok := range Tokenize(l.Text) {
				if txt, ok := tok.(*Text); ok {
					buf.WriteString(txt.Value)
				}
				buf.WriteString(" ")
			}
			continue
		}

		if l.Macro.Name == "DROPCAP" {
			buf.WriteString(l.Macro.Arg(0))
			continue
		}

		if l.Macro.Name == "PP" {
			newline = true
			break
		}

		if l.Macro.Name == "COLLATE" {
			newline = true
			break
		}
	}

	if err := m.Err(); err != nil {
		return err
	}

	cmd.Print(strings.TrimSuffix(buf.String(), " "))

	if newline {
		cmd.Println()
	}
	return nil
}

func catCmd(cmd *Command, args []string) error {
	if len(args) == 0 {
		return ErrUsage
	}

	m, err := OpenManuscript(args[0])

	if err != nil {
		return err
	}

	chapters, err := ExpandChapters(args[1:]...)

	if err != nil {
		return err
	}

	var (
		title  string
		author string
		ch     *Chapter
	)

	printedCover := false
	printText := true

	chapterCount := 0

	for m.Parse() {
		if !printedCover {
			if title != "" && author != "" {
				cmd.Println(title, "by", author)

				printedCover = true
			}
		}

		l := m.Line()

		if l.Macro == nil {
			continue
		}

		switch l.Macro.Name {
		case "DOCTITLE":
			title = l.Macro.Arg(0)
		case "AUTHOR":
			author = l.Macro.Arg(0)
		case "DOCTYPE":
			if l.Macro.Arg(0) == "CHAPTER" {
				chapterCount++

				ch = &Chapter{
					Count:  chapterCount,
					String: "CHAPTER",
				}

				if len(chapters) > 0 {
					_, ok := chapters[strconv.Itoa(ch.Count)]
					printText = ok
				}
			}
		case "CHAPTER":
			if ch != nil {
				ch.Number = l.Macro.Arg(0)

				if len(chapters) > 0 {
					if !printText {
						_, ok := chapters[strconv.Itoa(ch.Count)]
						printText = ok
					}
				}
			}
		case "CHAPTER_STRING":
			if ch != nil {
				ch.String = l.Macro.Arg(0)
			}
		case "CHAPTER_TITLE":
			if ch != nil {
				ch.Title = l.Macro.Arg(0)

				if len(chapters) > 0 {
					if !printText {
						_, ok := chapters[ch.Title]
						printText = ok
					}
				}
			}
		case "START":
			if ch != nil {
				if printText {
					cmd.Println()

					if ch.Number != "" {
						cmd.Println(ch.String, ch.Number)
					}
					if ch.Title != "" {
						cmd.Println(ch.Title)
					}
					cmd.Println()
				}
			}
		case "EPIGRAPH":
			if printText {
				PrintEpigraph(cmd, m)
			}
		case "PP":
			if printText {
				PrintParagraph(cmd, m)
			}
		}
	}

	if err := m.Err(); err != nil {
		return err
	}
	return nil
}
