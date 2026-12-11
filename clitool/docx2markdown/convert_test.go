package main

import (
	"strings"
	"testing"

	"github.com/fumiama/go-docx"
)

func TestClassifyParagraph(t *testing.T) {
	cases := []struct {
		name      string
		style     string
		numID     string
		ilvl      string
		wantKind  int
		wantLevel int
		wantNumID string
		wantIlvl  int
	}{
		{"heading en", "Heading2", "", "", kindHeading, 2, "", 0},
		{"heading en space", "heading 3", "", "", kindHeading, 3, "", 0},
		{"heading zh", "标题1", "", "", kindHeading, 1, "", 0},
		{"heading numeric id", "4", "", "", kindHeading, 4, "", 0},
		{"title", "Title", "", "", kindHeading, 1, "", 0},
		{"toc skipped", "TOC1", "", "", kindSkip, 0, "", 0},
		{"quote", "Quote", "", "", kindQuote, 0, "", 0},
		{"code", "Code", "", "", kindCode, 0, "", 0},
		{"list", "ListParagraph", "3", "2", kindList, 0, "3", 2},
		{"list default level", "ListParagraph", "3", "", kindList, 0, "3", 0},
		{"numId 0 is normal", "ListParagraph", "0", "1", kindNormal, 0, "", 0},
		{"normal", "BodyText", "", "", kindNormal, 0, "", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := &docx.Paragraph{Properties: &docx.ParagraphProperties{Style: &docx.Style{Val: c.style}}}
			if c.numID != "" {
				p.Properties.NumProperties = &docx.NumProperties{
					NumID: &docx.NumID{Val: c.numID},
					Ilvl:  &docx.Ilevel{Val: c.ilvl},
				}
			}
			kind, level, numID, ilvl := classifyParagraph(p)
			if kind != c.wantKind || level != c.wantLevel || numID != c.wantNumID || ilvl != c.wantIlvl {
				t.Fatalf("got (%d,%d,%q,%d), want (%d,%d,%q,%d)",
					kind, level, numID, ilvl, c.wantKind, c.wantLevel, c.wantNumID, c.wantIlvl)
			}
		})
	}
}

func TestParseNumberingIsOrdered(t *testing.T) {
	const xmlData = `<w:numbering xmlns:w="x">
		<w:abstractNum w:abstractNumId="0">
			<w:lvl w:ilvl="0"><w:numFmt w:val="bullet"/></w:lvl>
			<w:lvl w:ilvl="1"><w:numFmt w:val="decimal"/></w:lvl>
		</w:abstractNum>
		<w:abstractNum w:abstractNumId="1">
			<w:lvl w:ilvl="0"><w:numFmt w:val="decimal"/></w:lvl>
		</w:abstractNum>
		<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>
		<w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>
	</w:numbering>`
	n, err := ParseNumbering(strings.NewReader(xmlData))
	if err != nil {
		t.Fatal(err)
	}
	if n.IsOrdered("1", 0) {
		t.Error("bullet level 0 should not be ordered")
	}
	if !n.IsOrdered("1", 1) {
		t.Error("decimal level 1 should be ordered")
	}
	if !n.IsOrdered("2", 0) {
		t.Error("decimal list should be ordered")
	}
	if n.IsOrdered("99", 0) {
		t.Error("unknown numId should not be ordered")
	}
	var nilNum *Numbering
	if nilNum.IsOrdered("1", 0) {
		t.Error("nil numbering should not be ordered")
	}
}

func TestMergeSegments(t *testing.T) {
	segs := []segment{
		{text: "Hel", bold: true},
		{text: "lo ", bold: true},
		{text: "wor", bold: false},
		{text: "ld", bold: false},
		{text: " ", plain: true},
	}
	got := mergeSegments(segs)
	if len(got) != 3 {
		t.Fatalf("got %d segments, want 3: %+v", len(got), got)
	}
	if got[0].text != "Hello " || !got[0].bold {
		t.Errorf("first segment = %+v", got[0])
	}
	if got[1].text != "world" {
		t.Errorf("second segment = %+v", got[1])
	}
}

func TestRenderSegment(t *testing.T) {
	cases := []struct {
		name string
		seg  segment
		want string
	}{
		{"plain", segment{text: "hello"}, "hello"},
		{"escape", segment{text: "a*b_[c]"}, `a\*b\_\[c\]`},
		{"bold", segment{text: "hi", bold: true}, "**hi**"},
		{"italic", segment{text: "hi", italic: true}, "*hi*"},
		{"strike", segment{text: "hi", strike: true}, "~~hi~~"},
		{"bold italic", segment{text: "hi", bold: true, italic: true}, "***hi***"},
		{"code", segment{text: "x := 1", code: true}, "`x := 1`"},
		{"link", segment{text: "baidu", link: "https://baidu.com"}, "[baidu](https://baidu.com)"},
		{"link space", segment{text: "doc", link: "my file(1).pdf"}, "[doc](my%20file%281%29.pdf)"},
		{"plain image", segment{text: "![pic](images/a.png)", plain: true}, "![pic](images/a.png)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := renderSegment(c.seg); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestRenderInlineParagraphStart(t *testing.T) {
	c := &converter{doc: docx.New()}
	// 段首 "- x" 不应被当成列表
	p := &docx.Paragraph{Children: []interface{}{
		&docx.Run{Children: []interface{}{&docx.Text{Text: "- x"}}},
	}}
	if got := c.renderInline(p.Children); got != `\- x` {
		t.Errorf("got %q, want %q", got, `\- x`)
	}
	// 段内换行转硬换行
	p2 := &docx.Paragraph{Children: []interface{}{
		&docx.Run{Children: []interface{}{&docx.Text{Text: "a"}, &docx.BarterRabbet{}, &docx.Text{Text: "b"}}},
	}}
	if got := c.renderInline(p2.Children); got != "a  \nb" {
		t.Errorf("got %q, want %q", got, "a  \nb")
	}
}

func TestListMarker(t *testing.T) {
	num := mustNumbering(t, `<w:numbering xmlns:w="x">
		<w:abstractNum w:abstractNumId="0">
			<w:lvl w:ilvl="0"><w:numFmt w:val="decimal"/></w:lvl>
		</w:abstractNum>
		<w:abstractNum w:abstractNumId="1">
			<w:lvl w:ilvl="0"><w:numFmt w:val="bullet"/></w:lvl>
		</w:abstractNum>
		<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>
		<w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>
	</w:numbering>`)
	c := &converter{listCnt: map[string][]int{}}

	got := []string{
		c.listItem(&docx.Paragraph{}, num, "1", 0),
		c.listItem(&docx.Paragraph{}, num, "1", 0),
		c.listItem(&docx.Paragraph{}, num, "2", 1),
	}
	want := []string{"1. ", "2. ", "  - "}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("marker[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestRenderTable(t *testing.T) {
	c := &converter{doc: docx.New()}
	tbl := &docx.Table{TableRows: []*docx.WTableRow{
		{TableCells: []*docx.WTableCell{
			{Paragraphs: []*docx.Paragraph{para("名称")}},
			{Paragraphs: []*docx.Paragraph{para("说|明")}},
		}},
		{TableCells: []*docx.WTableCell{
			{Paragraphs: []*docx.Paragraph{para("a"), para("b")}},
			{},
		}},
	}}
	got := c.renderTable(tbl)
	want := strings.Join([]string{
		"| 名称 | 说\\|明 |",
		"| --- | --- |",
		"| a<br>b |  |",
	}, "\n")
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func para(text string) *docx.Paragraph {
	return &docx.Paragraph{Children: []interface{}{
		&docx.Run{Children: []interface{}{&docx.Text{Text: text}}},
	}}
}

func mustNumbering(t *testing.T, xmlData string) *Numbering {
	t.Helper()
	n, err := ParseNumbering(strings.NewReader(xmlData))
	if err != nil {
		t.Fatal(err)
	}
	return n
}
