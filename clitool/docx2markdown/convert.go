package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/fumiama/go-docx"
)

// Options 控制转换行为。
type Options struct {
	ImagesDir string // 抽取图片的保存目录（相对输出文件所在目录）
	NoImages  bool   // 不导出图片，仅保留图片名作为替代文本
}

// converter 保存一次转换过程中的状态。
type converter struct {
	doc      *docx.Docx
	opts     Options
	imgDir   string            // 图片输出目录（绝对/相对到输出目录）
	imgRel   string            // markdown 中引用图片的相对路径前缀
	images   map[string]string // media 文件名 -> markdown 路径（去重复用）
	imgCount int               // 成功导出的图片数
	listCnt  map[string][]int  // 有序列表计数器，按 numId -> 各层级
}

var (
	headingWordRe = regexp.MustCompile(`(?i)^(?:heading|标题)\s*(\d{1,2})$`)
	headingNumRe  = regexp.MustCompile(`^(\d)$`)
	styleCodeRe   = regexp.MustCompile(`(?i)code`)
)

// ConvertFile 把 docx 转写为 markdown 文件，返回导出的图片数量。
func ConvertFile(input, output string, opts Options) (int, error) {
	f, err := os.Open(input)
	if err != nil {
		return 0, err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return 0, err
	}
	doc, err := docx.Parse(f, fi.Size())
	f.Close()
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", input, err)
	}
	if len(doc.Document.Body.Items) == 0 {
		return 0, fmt.Errorf("parse %s: empty document body", input)
	}

	num, err := loadNumbering(input)
	if err != nil {
		return 0, err
	}

	c := &converter{
		doc:     doc,
		opts:    opts,
		images:  map[string]string{},
		listCnt: map[string][]int{},
	}
	if !opts.NoImages {
		c.imgDir = filepath.Join(filepath.Dir(output), opts.ImagesDir)
		c.imgRel = filepath.ToSlash(opts.ImagesDir)
	}

	var blocks []string
	prevList := false
	for _, item := range doc.Document.Body.Items {
		switch it := item.(type) {
		case *docx.Paragraph:
			kind, level, numID, ilvl := classifyParagraph(it)
			switch kind {
			case kindSkip:
				prevList = false
				continue
			case kindHeading:
				blocks = append(blocks, c.heading(it, level))
				prevList = false
			case kindList:
				if !prevList {
					delete(c.listCnt, numID)
				}
				blocks = append(blocks, c.listItem(it, num, numID, ilvl))
				prevList = true
			case kindQuote:
				blocks = append(blocks, quote(c.renderInline(it.Children)))
				prevList = false
			case kindCode:
				if text := plainText(it.Children); strings.TrimSpace(text) != "" {
					blocks = append(blocks, codeBlock(strings.TrimRight(text, "\n")))
				}
				prevList = false
			default:
				if content := c.renderInline(it.Children); content != "" {
					blocks = append(blocks, content)
				}
				prevList = false
			}
		case *docx.Table:
			if tbl := c.renderTable(it); tbl != "" {
				blocks = append(blocks, tbl)
			}
			prevList = false
		}
	}

	md := strings.Join(blocks, "\n\n")
	if md != "" {
		md += "\n"
	}
	if err := os.WriteFile(output, []byte(md), 0o644); err != nil {
		return c.imgCount, err
	}
	return c.imgCount, nil
}

// 段落分类
const (
	kindNormal = iota
	kindHeading
	kindList
	kindQuote
	kindCode
	kindSkip
)

// classifyParagraph 依据段落样式和编号属性判断段落类型。
func classifyParagraph(p *docx.Paragraph) (kind, level int, numID string, ilvl int) {
	style := ""
	if p.Properties != nil && p.Properties.Style != nil {
		style = p.Properties.Style.Val
	}

	if m := headingWordRe.FindStringSubmatch(style); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= 9 {
			return kindHeading, n, "", 0
		}
	}
	if m := headingNumRe.FindStringSubmatch(style); m != nil {
		n, _ := strconv.Atoi(m[1])
		if n >= 1 && n <= 9 {
			return kindHeading, n, "", 0
		}
	}
	if strings.EqualFold(style, "title") {
		return kindHeading, 1, "", 0
	}
	// 目录段落是自动生成内容，转换后只会留下脏链接，直接跳过
	if strings.HasPrefix(strings.ToUpper(style), "TOC") {
		return kindSkip, 0, "", 0
	}
	if strings.EqualFold(style, "quote") {
		return kindQuote, 0, "", 0
	}
	if styleCodeRe.MatchString(style) {
		return kindCode, 0, "", 0
	}
	if p.Properties != nil && p.Properties.NumProperties != nil && p.Properties.NumProperties.NumID != nil {
		id := p.Properties.NumProperties.NumID.Val
		if id != "" && id != "0" { // numId=0 表示无编号
			lvl := 0
			if p.Properties.NumProperties.Ilvl != nil {
				if v, err := strconv.Atoi(p.Properties.NumProperties.Ilvl.Val); err == nil && v >= 0 {
					lvl = v
				}
			}
			return kindList, 0, id, lvl
		}
	}
	return kindNormal, 0, "", 0
}

func (c *converter) heading(p *docx.Paragraph, level int) string {
	return strings.Repeat("#", level) + " " + c.renderInline(p.Children)
}

func (c *converter) listItem(p *docx.Paragraph, num *Numbering, numID string, level int) string {
	if num.IsOrdered(numID, level) {
		cnt := c.listCnt[numID]
		for len(cnt) <= level {
			cnt = append(cnt, 0)
		}
		cnt = cnt[:level+1]
		cnt[level]++
		c.listCnt[numID] = cnt
		return strings.Repeat("   ", level) + strconv.Itoa(cnt[level]) + ". " + c.renderInline(p.Children)
	}
	return strings.Repeat("  ", level) + "- " + c.renderInline(p.Children)
}

func quote(content string) string {
	return "> " + content
}

func codeBlock(text string) string {
	return "```\n" + text + "\n```"
}

// renderTable 输出 GFM 表格，第一行作为表头。合并单元格无法在 markdown
// 中表达，按普通单元格处理；单元格内的换行渲染为 <br>。
func (c *converter) renderTable(t *docx.Table) string {
	var rows [][]string
	ncols := 0
	for _, tr := range t.TableRows {
		var cells []string
		for _, tc := range tr.TableCells {
			cells = append(cells, c.renderCell(tc))
		}
		if len(cells) == 0 {
			continue
		}
		rows = append(rows, cells)
		if len(cells) > ncols {
			ncols = len(cells)
		}
	}
	if len(rows) == 0 || ncols == 0 {
		return ""
	}

	var b strings.Builder
	writeRow := func(cells []string) {
		b.WriteString("|")
		for i := 0; i < ncols; i++ {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			b.WriteString(" " + cell + " |")
		}
		b.WriteString("\n")
	}
	writeRow(rows[0])
	b.WriteString("|")
	for i := 0; i < ncols; i++ {
		b.WriteString(" --- |")
	}
	b.WriteString("\n")
	for _, r := range rows[1:] {
		writeRow(r)
	}
	return strings.TrimRight(b.String(), "\n")
}

func (c *converter) renderCell(tc *docx.WTableCell) string {
	var parts []string
	for _, p := range tc.Paragraphs {
		line := c.renderInline(p.Children)
		line = strings.ReplaceAll(strings.TrimSpace(line), "\n", " ")
		if line != "" {
			parts = append(parts, line)
		}
	}
	cell := strings.Join(parts, "<br>")
	return strings.ReplaceAll(cell, "|", `\|`)
}

// segment 是一段格式统一的行内内容。
type segment struct {
	text         string
	bold, italic bool
	strike       bool
	code         bool
	link         string
	plain        bool // 图片等内容原样输出，不再包格式
}

// renderInline 把段落的子元素渲染成一行 markdown。
func (c *converter) renderInline(children []interface{}) string {
	var segs []segment
	c.collect(children, &segment{}, &segs)
	segs = mergeSegments(segs)

	var b strings.Builder
	for _, s := range segs {
		b.WriteString(renderSegment(s))
	}
	content := b.String()
	content = strings.Trim(content, " \t")
	// 段首的列表标记需要转义，避免普通段落被识别成列表
	if strings.HasPrefix(content, "- ") || strings.HasPrefix(content, "+ ") || strings.HasPrefix(content, "* ") {
		content = "\\" + content[:1] + content[1:]
	} else if m := listNumRe.FindStringSubmatch(content); m != nil {
		content = m[1] + "\\." + content[len(m[0]):]
	}
	// 段内换行转成 markdown 硬换行
	return strings.ReplaceAll(content, "\n", "  \n")
}

var listNumRe = regexp.MustCompile(`^(\d+)\. `)

// collect 递归收集行内片段，base 携带外层（如超链接）继承的格式。
func (c *converter) collect(children []interface{}, base *segment, out *[]segment) {
	for _, ch := range children {
		switch v := ch.(type) {
		case *docx.Run:
			st := *base
			if rp := v.RunProperties; rp != nil {
				st.bold = st.bold || rp.Bold != nil
				st.italic = st.italic || rp.Italic != nil
				if rp.Strike != nil {
					st.strike = st.strike || (rp.Strike.Val != "false" && rp.Strike.Val != "0")
				}
				if rp.RunStyle != nil && styleCodeRe.MatchString(rp.RunStyle.Val) {
					st.code = true
				}
			}
			for _, rch := range v.Children {
				c.collect([]interface{}{rch}, &st, out)
			}
		case *docx.Text:
			s := *base
			s.text = v.Text
			*out = append(*out, s)
		case *docx.Tab:
			s := *base
			s.text = " "
			*out = append(*out, s)
		case *docx.BarterRabbet:
			if v.Type == "page" {
				continue // 分页符在 markdown 中没有对应物，跳过
			}
			s := *base
			s.text = "\n"
			*out = append(*out, s)
		case *docx.Hyperlink:
			target, err := c.doc.ReferTarget(v.ID)
			if err != nil || target == "" {
				// 锚点等内部链接没有 URL，按普通文本输出
				c.collect(v.Run.Children, base, out)
				continue
			}
			st := *base
			st.link = target
			c.collect(v.Run.Children, &st, out)
		case *docx.Drawing:
			if img := c.saveImage(v); img != "" {
				s := *base
				s.text = img
				s.plain = true
				*out = append(*out, s)
			}
		}
	}
}

// mergeSegments 合并相邻同格式片段。Word 常把一句话拆成多个 run，
// 不合并会产生 **a****b** 这类破损的 markdown。
func mergeSegments(segs []segment) []segment {
	var out []segment
	for _, s := range segs {
		if s.text == "" {
			continue
		}
		if n := len(out); n > 0 && canMerge(out[n-1], s) {
			out[n-1].text += s.text
			continue
		}
		out = append(out, s)
	}
	return out
}

func canMerge(a, b segment) bool {
	if a.plain || b.plain {
		return false
	}
	return a.bold == b.bold && a.italic == b.italic && a.strike == b.strike &&
		a.code == b.code && a.link == b.link
}

func renderSegment(s segment) string {
	if s.plain {
		return s.text
	}
	if s.code {
		text := strings.ReplaceAll(s.text, "`", "ʻ")
		return "`" + text + "`"
	}
	text := escapeText(s.text)
	if s.strike {
		text = "~~" + text + "~~"
	}
	if s.bold && s.italic {
		text = "***" + text + "***"
	} else if s.bold {
		text = "**" + text + "**"
	} else if s.italic {
		text = "*" + text + "*"
	}
	if s.link != "" {
		return "[" + text + "](" + escapeLink(s.link) + ")"
	}
	return text
}

// escapeText 转义行内文本中会破坏 markdown 结构的字符。
func escapeText(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		"`", "\\`",
		`*`, `\*`,
		`_`, `\_`,
		`[`, `\[`,
		`]`, `\]`,
		`<`, `\<`,
	)
	return replacer.Replace(s)
}

// escapeLink 转义 URL 中会提前结束 markdown 链接的字符。
func escapeLink(u string) string {
	u = strings.ReplaceAll(u, " ", "%20")
	u = strings.ReplaceAll(u, "(", "%28")
	return strings.ReplaceAll(u, ")", "%29")
}

// plainText 提取纯文本（用于代码块），保留换行。
func plainText(children []interface{}) string {
	var b strings.Builder
	var walk func(nodes []interface{})
	walk = func(nodes []interface{}) {
		for _, ch := range nodes {
			switch v := ch.(type) {
			case *docx.Run:
				for _, rch := range v.Children {
					walk([]interface{}{rch})
				}
			case *docx.Text:
				b.WriteString(v.Text)
			case *docx.Tab:
				b.WriteString("    ")
			case *docx.BarterRabbet:
				if v.Type != "page" {
					b.WriteString("\n")
				}
			case *docx.Hyperlink:
				walk(v.Run.Children)
			}
		}
	}
	walk(children)
	return b.String()
}

// saveImage 导出图片到 ImagesDir，返回 markdown 图片语法；失败时返回空串。
func (c *converter) saveImage(d *docx.Drawing) string {
	if c.imgDir == "" {
		return ""
	}
	embed := ""
	alt := ""
	switch {
	case d.Inline != nil:
		embed, alt = blipOf(d.Inline.Graphic)
	case d.Anchor != nil:
		embed, alt = blipOf(d.Anchor.Graphic)
	}
	if embed == "" {
		return ""
	}
	target, err := c.doc.ReferTarget(embed)
	if err != nil || target == "" {
		return ""
	}
	name := path.Base(target)
	if p, ok := c.images[name]; ok {
		return p
	}
	media := c.doc.Media(name)
	if media == nil || len(media.Data) == 0 {
		return ""
	}
	if err := os.MkdirAll(c.imgDir, 0o755); err != nil {
		return ""
	}
	if err := os.WriteFile(filepath.Join(c.imgDir, name), media.Data, 0o644); err != nil {
		return ""
	}
	if alt == "" {
		alt = name
	}
	p := c.imgRel + "/" + name
	c.images[name] = p
	c.imgCount++
	return "![" + alt + "](" + p + ")"
}

// blipOf 从 Drawing 的 graphic 中取出图片的关系 ID 和名称（用作替代文本）。
func blipOf(g *docx.AGraphic) (embed, alt string) {
	if g == nil || g.GraphicData == nil || g.GraphicData.Pic == nil {
		return "", ""
	}
	pic := g.GraphicData.Pic
	embed = pic.BlipFill.Blip.Embed
	if name := pic.NonVisualPicProperties.NonVisualDrawingProperties.Name; name != "" {
		alt = name
	}
	return embed, alt
}
