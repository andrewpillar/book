package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	ErrRangeFormat  = errors.New("range must be in format of start:end")
	ErrRangeType    = errors.New("range can only contain integers")
	ErrRangeInvalid = errors.New("range invalid, start must be less than end")
)

func ExpandChapters(chapters ...string) (map[string]struct{}, error) {
	m := make(map[string]struct{})

	for _, ch := range chapters {
		if strings.Contains(ch, ":") {
			parts := strings.SplitN(ch, ":", 2)

			if len(parts) != 2 {
				return nil, ErrRangeFormat
			}

			start, err := strconv.Atoi(parts[0])

			if err != nil {
				return nil, ErrRangeType
			}

			end, err := strconv.Atoi(parts[1])

			if err != nil {
				return nil, ErrRangeType
			}

			if start > end {
				return nil, ErrRangeInvalid
			}

			for i := start; i < end+1; i++ {
				m[strconv.Itoa(i)] = struct{}{}
			}
			continue
		}
		m[ch] = struct{}{}
	}
	return m, nil
}

func run(args []string) error {
	cmds := CommandSet{
		Argv0: os.Args[0],
		Long: `book is a tool for working with groff mom manuscripts for writing books.

Usage:

    book <command> [arguments]
`,
	}

	cmds.Add("cat", CatCmd)
	cmds.Add("clean", CleanCmd)
	cmds.Add("ls", LsCmd)
	cmds.Add("new", NewCmd)
	cmds.Add("pub", PubCmd)
	cmds.Add("wc", WcCmd)

	cmds.Add("help", HelpCmd(&cmds))

	return cmds.Parse(args[1:])
}

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
