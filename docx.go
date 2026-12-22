package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mmonterroca/docxgo/v2"
	"github.com/mmonterroca/docxgo/v2/domain"
)

const HeadingSize = 36

func BuildCover(doc domain.Document, info *Info) error {
	for i := 0; i < 10; i++ {
		if _, err := doc.AddParagraph(); err != nil {
			return err
		}
	}

	for i, txt := range []string{info.Title, "by", info.Author} {
		p, err := doc.AddParagraph()

		if err != nil {
			return err
		}

		if err := p.SetAlignment(domain.AlignmentCenter); err != nil {
			return err
		}

		r, err := p.AddRun()

		if err != nil {
			return err
		}

		if err := r.SetText(txt); err != nil {
			return err
		}

		if err := r.SetSize(HeadingSize); err != nil {
			return err
		}

		if i == 0 {
			if err := r.SetBold(true); err != nil {
				return err
			}
			continue
		}

		if err := r.SetItalic(true); err != nil {
			return err
		}
	}

	s, err := doc.DefaultSection()

	if err != nil {
		return err
	}

	ftr, err := s.Footer(domain.FooterDefault)

	if err != nil {
		return err
	}

	p, err := ftr.AddParagraph()

	if err != nil {
		return err
	}

	p.SetAlignment(domain.AlignmentRight)

	r, err := p.AddRun()

	if err != nil {
		return err
	}

	r.SetText(fmt.Sprintf("© %d %s", time.Now().Year(), info.Author))
	return nil
}

const (
	LineSpacing = 480
	ParaIndent  = 567
)

func BuildHeading(doc domain.Document, txt string) error {
	p, err := doc.AddParagraph()

	if err != nil {
		return err
	}

	p.SetLineSpacing(domain.LineSpacing{
		Value: LineSpacing,
	})

	if err := p.SetAlignment(domain.AlignmentCenter); err != nil {
		return err
	}

	r, err := p.AddRun()

	if err != nil {
		return err
	}

	if err := r.SetSize(HeadingSize); err != nil {
		return err
	}

	if err := r.SetText(txt); err != nil {
		return err
	}
	return nil
}

func BuildText(p domain.Paragraph, txt string) error {
	toks := Tokenize(txt)
	i := 0

	for i < len(toks) {
		tok := toks[i]

		switch v := tok.(type) {
		case *Inline:
			r, err := p.AddRun()

			if err != nil {
				return err
			}

			switch v.Escape {
			case "IT", "BD", "BDI":
				switch v.Escape {
				case "IT":
					r.SetItalic(true)
				case "BD":
					r.SetBold(true)
				case "BDI":
					r.SetItalic(true)
					r.SetBold(true)
				}

				i++

			inner:
				for i < len(toks) {
					tok = toks[i]

					switch v := tok.(type) {
					case *Inline:
						break inner
					case *Text:
						r.SetText(v.Value)
					}
					i++
				}
			case "lq":
				r, err := p.AddRun()

				if err != nil {
					return err
				}
				r.SetText("“")
			case "rq":
				r, err := p.AddRun()

				if err != nil {
					return err
				}
				r.SetText("”")
			}
		case *Text:
			r, err := p.AddRun()

			if err != nil {
				return err
			}
			r.SetText(v.Value)
		}
		i++
	}
	return nil
}

func WriteToDOCX(name string, info *Info, m *Manuscript, wc int, chapters map[string]struct{}) error {
	doc := docx.NewDocument()
	doc.SetMetadata(&domain.Metadata{
		Title:   info.Title,
		Creator: info.Author,
		Created: time.Now().Format(time.RFC3339),
	})

	s, err := doc.DefaultSection()

	if err != nil {
		return err
	}

	s.SetPageSize(domain.PageSizeA4)

	type FontSetter interface {
		SetDefaultFont(string) error
	}

	if f, ok := doc.(FontSetter); ok {
		f.SetDefaultFont("Times New Roman")
	}

	type FontSize interface {
		SetDefaultFontSize(int) error
	}

	if f, ok := doc.(FontSize); ok {
		f.SetDefaultFontSize(24)
	}

	if err := BuildCover(doc, info); err != nil {
		return err
	}

	s2, err := doc.AddSectionWithBreak(domain.SectionBreakTypeNextPage)

	if err != nil {
		return err
	}

	ftr, err := s2.Footer(domain.FooterDefault)

	if err != nil {
		return err
	}

	ftrPara, err := ftr.AddParagraph()

	if err != nil {
		return err
	}

	if err := ftrPara.SetAlignment(domain.AlignmentCenter); err != nil {
		return err
	}

	for i := 0; i < 3; i++ {
		r, err := ftrPara.AddRun()

		if err != nil {
			return err
		}

		switch i {
		case 0:
			err = r.AddField(docx.NewPageNumberField())
		case 1:
			err = r.AddText(" of ")
		case 2:
			err = r.AddField(docx.NewPageCountField())
		}

		if err != nil {
			return err
		}
	}

	wordSum := 0
	inSentence := false

	chapterCount := 0
	write := true

	firstPara := true

	var (
		buf bytes.Buffer
		ch  *Chapter
	)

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
			continue
		}

		switch l.Macro.Name {
		case "DOCTYPE":
			if l.Macro.Arg(0) == "CHAPTER" {
				chapterCount++

				ch = &Chapter{
					Count:  chapterCount,
					String: "CHAPTER",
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
		case "CHAPTER_STRING":
			if ch != nil {
				ch.String = l.Macro.Arg(0)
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
		case "START":
			if ch != nil {
				if write {
					if ch.Number != "" {
						if err := BuildHeading(doc, fmt.Sprintf("%s %s", ch.String, ch.Number)); err != nil {
							return err
						}
					}

					if ch.Title != "" {
						if err := BuildHeading(doc, ch.Title); err != nil {
							return err
						}
					}
				}
			}
		case "EPIGRAPH":
			for m.Parse() {
				l := m.Line()

				if l.Macro == nil {
					p, err := doc.AddParagraph()

					if err != nil {
						return err
					}

					p.SetLineSpacing(domain.LineSpacing{
						Value: LineSpacing,
					})

					if err := p.SetAlignment(domain.AlignmentCenter); err != nil {
						return err
					}

					if err := BuildText(p, l.Text); err != nil {
						return err
					}
					continue
				}

				if l.Macro.Name == "EPIGRAPH" {
					if l.Macro.Arg(0) == "OFF" {
						break
					}
				}
			}
		case "PP":
		buildPara:
			p, err := doc.AddParagraph()

			if err != nil {
				return err
			}

			if !firstPara {
				p.SetIndent(domain.Indentation{
					FirstLine: ParaIndent,
				})
			}

			p.SetLineSpacing(domain.LineSpacing{
				Value: LineSpacing,
			})

		paraLoop:
			for m.Parse() {
				l = m.Line()

				if l.Macro == nil {
					buf.WriteString(l.Text)
					buf.WriteString(" ")
					continue
				}

				switch l.Macro.Name {
				case "DROPCAP":
					buf.WriteString(l.Macro.Arg(0))
				case "PP":
					firstPara = false
					if err := BuildText(p, strings.TrimSuffix(buf.String(), " ")); err != nil {
						return err
					}
					buf.Reset()
					goto buildPara
				case "RIGHT":
					p.SetAlignment(domain.AlignmentRight)
				case "COLLATE":
					firstPara = true
					ch = nil

					if _, err := doc.AddSectionWithBreak(domain.SectionBreakTypeNextPage); err != nil {
						return err
					}
					break paraLoop
				}
			}

			if err := BuildText(p, strings.TrimSuffix(buf.String(), " ")); err != nil {
				return err
			}
			buf.Reset()
		}
	}

	if err := doc.SaveAs(name); err != nil {
		return err
	}
	return nil
}
