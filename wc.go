package main

import (
	"errors"
	"fmt"
)

var WcCmd = &Command{
	Usage: "wc <file> [chapter]",
	Short: "display manuscript word count and average chapter word count",
	Run:   wcCmd,
}

type ChapterNotFoundError string

func (e ChapterNotFoundError) Error() string {
	return fmt.Sprintf("no such chapter %s", string(e))
}

var ErrNoChapters = errors.New("no chapters")

func wcCmd(cmd *Command, args []string) error {
	if len(args) == 0 {
		return ErrUsage
	}

	info, err := ParseInfo(args[0])

	if err != nil {
		return err
	}

	l := info.Chapters.Len()

	if len(args) > 1 {
		if l == 0 {
			return ErrNoChapters
		}

		chapter := args[1]

		ch, ok := info.Chapters.Get(chapter)

		if !ok {
			return ChapterNotFoundError(chapter)
		}

		cmd.Println(FormatNumber(ch.WordCount))
		return nil
	}

	if l > 0 {
		cmd.Println("Average chapter word count:", FormatNumber(info.WordCount/l))
		cmd.Println("Manuscript word count:     ", FormatNumber(info.WordCount))
		return nil
	}

	cmd.Println("Manuscript word count:", FormatNumber(info.WordCount))
	return nil
}
