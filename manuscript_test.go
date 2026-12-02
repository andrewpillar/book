package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		txt  string
		want []Token
	}{
		{
			`\*[IT]italics text\*[PREV] goes here.`,
			[]Token{
				&Inline{
					Escape: "IT",
				},
				&Text{
					Value: "italics text",
				},
				&Inline{
					Escape: "PREV",
				},
				&Text{
					Value: " goes here.",
				},
			},
		},
		{
			`\*[IT]italics text\*[PREV] goes here.\*[BD]`,
			[]Token{
				&Inline{
					Escape: "IT",
				},
				&Text{
					Value: "italics text",
				},
				&Inline{
					Escape: "PREV",
				},
				&Text{
					Value: " goes here.",
				},
				&Inline{
					Escape: "BD",
				},
			},
		},
		{
			`\*[IT]italics text\*[PREV] goes here.\*[B`,
			[]Token{
				&Inline{
					Escape: "IT",
				},
				&Text{
					Value: "italics text",
				},
				&Inline{
					Escape: "PREV",
				},
				&Text{
					Value: " goes here.",
				},
				&Inline{
					Escape: "B",
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.txt, func(t *testing.T) {
			toks := Tokenize(test.txt)

			if diff := cmp.Diff(test.want, toks); diff != "" {
				t.Fatalf("Tokenize(%q) mismatch (-want +got):\n%s", test.txt, diff)
			}
		})
	}
}

func TestManuscriptParse(t *testing.T) {
	t.Chdir("testdata")

	tests := []struct {
		name string
		want []*ManuscriptLine
	}{
		{
			"include-cycle.mom",
			[]*ManuscriptLine{
				{
					Macro: &Macro{
						Name: "DOCTYPE",
						Args: []string{"CHAPTER"},
					},
					Text: ".DOCTYPE CHAPTER",
				},
				{
					Macro: &Macro{
						Name: "CHAPTER",
						Args: []string{"I"},
					},
					Text: ".CHAPTER I",
				},
				{
					Macro: &Macro{
						Name: "START",
					},
					Text: ".START",
				},
				{
					Macro: &Macro{
						Name: "COLLATE",
					},
					Text: ".COLLATE",
				},
			},
		},
		{
			"include.mom",
			[]*ManuscriptLine{
				{
					Macro: &Macro{
						Name: "DOCTITLE",
						Args: []string{"INCLUDE EXAMPLE"},
					},
					Text: `.DOCTITLE   "INCLUDE EXAMPLE"`,
				},
				{
					Macro: &Macro{
						Name: "PRINTSTYLE",
						Args: []string{"TYPEWRITE"},
					},
					Text: ".PRINTSTYLE TYPEWRITE",
				},
				{
					Macro: &Macro{
						Name: "TITLE",
						Args: []string{"DOC_COVER", "\\*[$DOCTITLE]"},
					},
					Text: `.TITLE      DOC_COVER "\*[$DOCTITLE]"`,
				},
				{
					Macro: &Macro{
						Name: "AUTHOR",
						Args: []string{"Andrew Pillar"},
					},
					Text: `.AUTHOR     "Andrew Pillar"`,
				},
				{
					Macro: &Macro{
						Name: "COPYRIGHT",
						Args: []string{"DOC_COVER", "2026 \\*[$AUTHOR]"},
					},
					Text: `.COPYRIGHT  DOC_COVER "2026 \*[$AUTHOR]"`,
				},
				{
					Macro: &Macro{
						Name: "DOC_COVER",
						Args: []string{"TITLE", "AUTHOR", "COPYRIGHT"},
					},
					Text: ".DOC_COVER  TITLE AUTHOR COPYRIGHT",
				},
				{
					Macro: &Macro{
						Name: "RECTO_VERSO",
					},
					Text: ".RECTO_VERSO",
				},
				{
					Macro: &Macro{
						Name: "HEADER_RECTO",
						Args: []string{"CENTER", "\\E*[$AUTHOR]"},
					},
					Text: `.HEADER_RECTO CENTER "\E*[$AUTHOR]"`,
				},
				{
					Macro: &Macro{
						Name: "HEADER_VERSO",
						Args: []string{"CENTER", "\\E*[$DOCTITLE]"},
					},
					Text: `.HEADER_VERSO CENTER "\E*[$DOCTITLE]"`,
				},
				{
					Macro: &Macro{
						Name: "DOCTYPE",
						Args: []string{"CHAPTER"},
					},
					Text: ".DOCTYPE CHAPTER",
				},
				{
					Macro: &Macro{
						Name: "CHAPTER",
						Args: []string{"I"},
					},
					Text: ".CHAPTER I",
				},
				{
					Macro: &Macro{
						Name: "CHAPTER_TITLE",
						Args: []string{"THE FIRST"},
					},
					Text: `.CHAPTER_TITLE "THE FIRST"`,
				},
				{
					Macro: &Macro{
						Name: "START",
					},
					Text: `.START`,
				},
				{
					Macro: &Macro{
						Name: "EPIGRAPH",
					},
					Text: `.EPIGRAPH`,
				},
				{
					Text: "The epigraph.",
				},
				{
					Macro: &Macro{
						Name: "EPIGRAPH",
						Args: []string{"OFF"},
					},
					Text: `.EPIGRAPH OFF`,
				},
				{
					Macro: &Macro{
						Name: "PP",
					},
					Text: `.PP`,
				},
				{
					Text: "The first.",
				},
				{
					Macro: &Macro{
						Name: "COLLATE",
					},
					Text: `.COLLATE`,
				},
				{
					Macro: &Macro{
						Name: "DOCTYPE",
						Args: []string{"CHAPTER"},
					},
					Text: ".DOCTYPE CHAPTER",
				},
				{
					Macro: &Macro{
						Name: "CHAPTER",
						Args: []string{"II"},
					},
					Text: ".CHAPTER II",
				},
				{
					Macro: &Macro{
						Name: "CHAPTER_TITLE",
						Args: []string{"THE SECOND"},
					},
					Text: `.CHAPTER_TITLE "THE SECOND"`,
				},
				{
					Macro: &Macro{
						Name: "START",
					},
					Text: `.START`,
				},
				{
					Macro: &Macro{
						Name: "PP",
					},
					Text: `.PP`,
				},
				{
					Text: "The second.",
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m, err := OpenManuscript(test.name)

			if err != nil {
				t.Fatalf("OpenManuscript(%q): %v\n", test.name, err)
			}

			defer m.Close()

			i := 0

			for m.Parse() {
				l := m.Line()

				if diff := cmp.Diff(test.want[i], l); diff != "" {
					t.Fatalf("m.Line() mismatch (-want +got):\n%s", diff)
				}
				i++
			}
		})
	}
}
