package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	xhtml "golang.org/x/net/html"
	"notepad/model"
)

func ExportNote(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}
	note, err := model.GetNote(id, userID.(int64))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "笔记不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取笔记失败"})
		}
		return
	}
	format := strings.ToLower(c.DefaultQuery("format", "md"))
	filename := fmt.Sprintf("note-%d-%s", note.ID, safeFilename(note.Title))
	switch format {
	case "md", "markdown":
		writeDownload(c, filename+".md", "text/markdown; charset=utf-8", []byte(noteToMarkdown(*note)))
	case "txt", "text":
		writeDownload(c, filename+".txt", "text/plain; charset=utf-8", []byte(noteToText(*note)))
	case "json":
		data, _ := json.MarshalIndent(noteExportPayload(*note), "", "  ")
		writeDownload(c, filename+".json", "application/json; charset=utf-8", data)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的导出格式"})
	}
}

func ExportAllNotes(c *gin.Context) {
	userID, _ := c.Get("userID")
	notes, err := model.ExportNotes(userID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出笔记失败"})
		return
	}
	format := strings.ToLower(c.DefaultQuery("format", "md"))
	stamp := time.Now().Format("20060102-150405")
	switch format {
	case "md", "markdown":
		writeDownload(c, "notepad-notes-"+stamp+".md", "text/markdown; charset=utf-8", []byte(notesToMarkdown(notes)))
	case "txt", "text":
		writeDownload(c, "notepad-notes-"+stamp+".txt", "text/plain; charset=utf-8", []byte(notesToText(notes)))
	case "json":
		payload := make([]map[string]interface{}, 0, len(notes))
		for _, note := range notes {
			payload = append(payload, noteExportPayload(note))
		}
		data, _ := json.MarshalIndent(map[string]interface{}{"exported_at": time.Now(), "count": len(notes), "notes": payload}, "", "  ")
		writeDownload(c, "notepad-notes-"+stamp+".json", "application/json; charset=utf-8", data)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的导出格式"})
	}
}

func writeDownload(c *gin.Context, filename, contentType string, data []byte) {
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, contentType, data)
}

func safeFilename(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "untitled"
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_")
	title = replacer.Replace(title)
	title = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, title)
	runes := []rune(title)
	if len(runes) > 60 {
		title = string(runes[:60])
	}
	return title
}

func noteExportPayload(note model.Note) map[string]interface{} {
	return map[string]interface{}{
		"id": note.ID, "title": note.Title, "tags": note.Tags, "pinned": note.Pinned,
		"created_at": note.CreatedAt, "updated_at": note.UpdatedAt,
		"content_html": note.Content, "content_text": htmlToText(note.Content), "content_markdown": htmlToMarkdown(note.Content),
	}
}

func noteToMarkdown(note model.Note) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", note.Title)
	if note.Tags != "" {
		fmt.Fprintf(&b, "标签：%s\n\n", note.Tags)
	}
	fmt.Fprintf(&b, "创建：%s\n\n", note.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "修改：%s\n\n", note.UpdatedAt.Format("2006-01-02 15:04:05"))
	b.WriteString(htmlToMarkdown(note.Content))
	b.WriteString("\n")
	return b.String()
}

func noteToText(note model.Note) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", note.Title)
	if note.Tags != "" {
		fmt.Fprintf(&b, "标签：%s\n\n", note.Tags)
	}
	b.WriteString(htmlToText(note.Content))
	b.WriteString("\n")
	return b.String()
}

func notesToMarkdown(notes []model.Note) string {
	var b strings.Builder
	b.WriteString("# 记事本导出\n\n")
	for _, note := range notes {
		b.WriteString(noteToMarkdown(note))
		b.WriteString("\n---\n\n")
	}
	return b.String()
}

func notesToText(notes []model.Note) string {
	var b strings.Builder
	for _, note := range notes {
		b.WriteString(noteToText(note))
		b.WriteString("\n\n")
	}
	return b.String()
}

func htmlToText(input string) string {
	doc, err := xhtml.Parse(strings.NewReader(input))
	if err != nil {
		return input
	}
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			b.WriteString(n.Data)
			return
		}
		if n.Type == xhtml.ElementNode {
			switch n.Data {
			case "script", "style":
				return
			case "br", "p", "div", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6":
				b.WriteString("\n")
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if n.Type == xhtml.ElementNode {
			switch n.Data {
			case "p", "div", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6":
				b.WriteString("\n")
			}
		}
	}
	walk(doc)
	lines := strings.Split(b.String(), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, "\n")
}

func htmlToMarkdown(input string) string {
	doc, err := xhtml.Parse(strings.NewReader(input))
	if err != nil {
		return input
	}
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			b.WriteString(n.Data)
			return
		}
		if n.Type != xhtml.ElementNode {
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				walk(child)
			}
			return
		}
		switch n.Data {
		case "script", "style":
			return
		case "br":
			b.WriteString("\n")
			return
		case "hr":
			b.WriteString("\n---\n")
			return
		case "img":
			src := attr(n, "src")
			alt := attr(n, "alt")
			lowerSrc := strings.ToLower(src)
			if strings.HasPrefix(lowerSrc, "http://") || strings.HasPrefix(lowerSrc, "https://") {
				fmt.Fprintf(&b, "![%s](%s)", alt, src)
			}
			return
		case "strong", "b":
			b.WriteString("**")
		case "em", "i":
			b.WriteString("*")
		case "s", "strike", "del":
			b.WriteString("~~")
		case "code":
			if n.Parent == nil || n.Parent.Data != "pre" {
				b.WriteString("`")
			}
		case "pre":
			b.WriteString("\n```\n")
		case "h1", "h2", "h3", "h4", "h5", "h6":
			level := int(n.Data[1] - '0')
			b.WriteString(strings.Repeat("#", level) + " ")
		case "li":
			b.WriteString("- ")
		case "blockquote":
			b.WriteString("> ")
		case "a":
			if safeHref(attr(n, "href")) != "" {
				b.WriteString("[")
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		switch n.Data {
		case "pre":
			b.WriteString("\n```\n")
			return
		case "strong", "b":
			b.WriteString("**")
		case "em", "i":
			b.WriteString("*")
		case "s", "strike", "del":
			b.WriteString("~~")
		case "code":
			if n.Parent == nil || n.Parent.Data != "pre" {
				b.WriteString("`")
			}
		case "a":
			if href := safeHref(attr(n, "href")); href != "" {
				fmt.Fprintf(&b, "](%s)", href)
			}
		case "h1", "h2", "h3", "h4", "h5", "h6", "p", "div", "li", "blockquote", "ul", "ol":
			b.WriteString("\n")
		}
	}
	walk(doc)
	result := strings.ReplaceAll(b.String(), "\r\n", "\n")
	for strings.Contains(result, "\n\n\n") {
		result = strings.ReplaceAll(result, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(result)
}

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func safeHref(href string) string {
	href = strings.TrimSpace(href)
	lower := strings.ToLower(href)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "vbscript:") {
		return ""
	}
	return href
}
