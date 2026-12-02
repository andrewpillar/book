package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

var LsCmd = &Command{
	Usage: "ls [-n] [-wc] [file]",
	Short: "list manuscripts and their chapters",
	Long: `List manuscripts in the current directory, if an argument is given, then this
will list the manuscript's chapters.

The -n flag will display chapter numbers, if listing a manuscript's chapters.

The -wc flag will print the word count of each manuscript, or each chapter if
an individual manuscript was given.`,
	Run: lsCmd,
}

func FormatNumber(n int) string {
	s := strconv.FormatInt(int64(n), 10)

	for i := len(s); i > 3; {
		i -= 3
		s = s[:i] + "," + s[i:]
	}
	return s
}

func lsCmd(cmd *Command, args []string) error {
	var (
		number bool
		wc     bool
	)

	fs := flag.NewFlagSet(cmd.Argv0, flag.ExitOnError)
	fs.BoolVar(&number, "n", false, "display chapter number")
	fs.BoolVar(&wc, "wc", false, "display word count of the chapters")
	fs.Parse(args)

	args = fs.Args()

	if len(args) == 0 {
		names, err := filepath.Glob("*.mom")

		if err != nil {
			return err
		}

		infos := make([]*Info, 0, len(names))
		pad := 0

		for _, name := range names {
			info, err := ParseInfo(name)

			if err != nil {
				return err
			}

			infos = append(infos, info)

			if l := utf8.RuneCountInString(info.Title); l > pad {
				pad = l
			}
		}

		for _, info := range infos {
			// Most likely a file that is included by another, so skip over.
			if info.Title == "" {
				continue
			}

			if wc {
				if n := pad - utf8.RuneCountInString(info.Title); n > 0 {
					info.Title += strings.Repeat(" ", n)
				}

				cmd.Printf("%s %6s\n", info.Title, FormatNumber(info.WordCount))
				continue
			}
			cmd.Println(info.Title)
		}
		return nil
	}

	info, err := ParseInfo(args[0])

	if err != nil {
		return err
	}

	chapters := info.Chapters.All()
	pad := 0

	for _, ch := range chapters {
		if ch.Title == "" {
			ch.Title = fmt.Sprintf("%s %s", ch.String, ch.Number)
		}

		if l := utf8.RuneCountInString(ch.Title); l > pad {
			pad = l
		}
	}

	for _, ch := range chapters {
		if number {
			cmd.Printf("%3d ", ch.Count)
		}

		cmd.Print(ch.Title)

		if wc {
			if n := pad - utf8.RuneCountInString(ch.Title); n > 0 {
				cmd.Print(strings.Repeat(" ", n))
			}
			cmd.Printf(" %6s", FormatNumber(ch.WordCount))
		}
		cmd.Println()
	}
	return nil
}
