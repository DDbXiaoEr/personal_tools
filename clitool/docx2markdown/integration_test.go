package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fumiama/go-docx"
)

// 标准 1x1 透明 PNG。
const testPNGB64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

// makeTestDocx 用 go-docx 的写能力生成一份覆盖常用元素的测试文档。
func makeTestDocx(t *testing.T, path string) {
	t.Helper()
	png, err := base64.StdEncoding.DecodeString(testPNGB64)
	if err != nil {
		t.Fatal(err)
	}

	f := docx.New()

	// text 创建一个 run（不落在文档里，由调用方挂到目标段落上）
	text := func(s string) *docx.Run {
		p := docx.New().AddParagraph().AddText(s)
		return p
	}

	p0 := f.AddParagraph()
	p0.Children = append(p0.Children, text("普通段落，包含 "))
	bold := text("加粗文字")
	bold.RunProperties = &docx.RunProperties{Bold: &docx.Bold{}}
	p0.Children = append(p0.Children, bold, text(" 与普通文字。"))

	pl := f.AddParagraph()
	pl.Properties = &docx.ParagraphProperties{NumProperties: &docx.NumProperties{
		NumID: &docx.NumID{Val: "1"},
	}}
	pl.Children = append(pl.Children, text("列表项"))

	f.AddParagraph().Properties = &docx.ParagraphProperties{Style: &docx.Style{Val: "Heading1"}}
	h1 := f.Document.Body.Items[len(f.Document.Body.Items)-1].(*docx.Paragraph)
	h1.Children = append(h1.Children, text("第一章"))

	f.AddParagraph().Properties = &docx.ParagraphProperties{Style: &docx.Style{Val: "Heading2"}}
	h2 := f.Document.Body.Items[len(f.Document.Body.Items)-1].(*docx.Paragraph)
	h2.Children = append(h2.Children, text("1.1 小节"))

	tbl := f.AddTable(2, 2, 4000, nil)
	set := func(row, col int, s string) {
		p := tbl.TableRows[row].TableCells[col].AddParagraph()
		p.Children = append(p.Children, text(s))
	}
	set(0, 0, "名称")
	set(0, 1, "说明")
	set(1, 0, "a|b")
	set(1, 1, "内容")

	if _, err := f.AddParagraph().AddInlineDrawing(png); err != nil {
		t.Fatal(err)
	}

	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := f.WriteTo(out); err != nil {
		t.Fatal(err)
	}
}

func TestConvertFileEndToEnd(t *testing.T) {
	dir := t.TempDir()
	docxPath := filepath.Join(dir, "test.docx")
	makeTestDocx(t, docxPath)

	outPath := filepath.Join(dir, "test.md")
	images, err := ConvertFile(docxPath, outPath, Options{ImagesDir: "images"})
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	md := string(data)

	for _, want := range []string{
		"# 第一章",
		"## 1.1 小节",
		"**加粗文字**",
		"普通段落，包含 ",
		"| 名称 | 说明 |",
		`| a\|b |`,
		"![",
		"](images/image",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("output missing %q:\n%s", want, md)
		}
	}

	if images != 1 {
		t.Errorf("extracted %d images, want 1", images)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "images"))
	if err != nil || len(entries) != 1 {
		t.Errorf("images dir should contain exactly one file, got %v (err %v)", entries, err)
	}
}
