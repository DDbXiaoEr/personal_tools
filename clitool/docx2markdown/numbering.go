package main

import (
	"archive/zip"
	"encoding/xml"
	"io"
)

// Numbering 记录 numbering.xml 中的编号格式，用于区分有序 / 无序列表。
// 文档没有 numbering.xml 时值为 nil，方法仍可安全调用。
type Numbering struct {
	abstractFmt map[string][]string // abstractNumId -> 各层级 numFmt
	numAbstract map[string]string   // numId -> abstractNumId
}

type numberingXML struct {
	Abstract []abstractNum `xml:"abstractNum"`
	Nums     []numDef      `xml:"num"`
}

type abstractNum struct {
	ID  string     `xml:"abstractNumId,attr"`
	Lvl []levelDef `xml:"lvl"`
}

type levelDef struct {
	Ilvl   int       `xml:"ilvl,attr"`
	NumFmt numFmtRef `xml:"numFmt"`
}

type numFmtRef struct {
	Val string `xml:"val,attr"`
}

type numDef struct {
	ID         string    `xml:"numId,attr"`
	AbstractID numFmtRef `xml:"abstractNumId"`
}

// ParseNumbering 解析 numbering.xml。
func ParseNumbering(r io.Reader) (*Numbering, error) {
	var x numberingXML
	if err := xml.NewDecoder(r).Decode(&x); err != nil {
		return nil, err
	}
	n := &Numbering{
		abstractFmt: map[string][]string{},
		numAbstract: map[string]string{},
	}
	for _, a := range x.Abstract {
		fmts := make([]string, len(a.Lvl))
		for _, l := range a.Lvl {
			if l.Ilvl >= 0 && l.Ilvl < len(fmts) {
				fmts[l.Ilvl] = l.NumFmt.Val
			}
		}
		n.abstractFmt[a.ID] = fmts
	}
	for _, m := range x.Nums {
		n.numAbstract[m.ID] = m.AbstractID.Val
	}
	return n, nil
}

// IsOrdered 判断 numId 在指定层级是否为有序编号。
func (n *Numbering) IsOrdered(numID string, ilvl int) bool {
	if n == nil || numID == "" {
		return false
	}
	abs, ok := n.numAbstract[numID]
	if !ok {
		return false
	}
	fmts := n.abstractFmt[abs]
	if ilvl < 0 || ilvl >= len(fmts) || fmts[ilvl] == "" {
		if len(fmts) == 0 {
			return false
		}
		ilvl = 0
	}
	return fmts[ilvl] != "bullet" && fmts[ilvl] != "none"
}

// loadNumbering 从 docx 压缩包里读取 word/numbering.xml；不存在时返回 nil。
func loadNumbering(docxPath string) (*Numbering, error) {
	zr, err := zip.OpenReader(docxPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "word/numbering.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return ParseNumbering(rc)
	}
	return nil, nil
}
