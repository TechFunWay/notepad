package handler

import (
	"strings"
	"testing"
)

func TestHTMLToMarkdown(t *testing.T) {
	input := `<h1>标题</h1><p>Hello <strong>world</strong></p><ul><li>甲</li><li>乙</li></ul><pre><code>line1\nline2</code></pre><script>alert(1)</script><img src="data:image/png;base64,AAAA" alt="x">`
	got := htmlToMarkdown(input)
	for _, want := range []string{"# 标题", "**world**", "- 甲", "```", "line1", "line2"} {
		if !strings.Contains(got, want) {
			t.Fatalf("markdown missing %q: %s", want, got)
		}
	}
	for _, bad := range []string{"alert(1)", "data:image"} {
		if strings.Contains(got, bad) {
			t.Fatalf("markdown contains %q: %s", bad, got)
		}
	}
}

func TestSafeFilename(t *testing.T) {
	got := safeFilename(" a/b\nc:d ")
	if strings.ContainsAny(got, "/\\:\n\r\"") {
		t.Fatalf("unsafe filename: %q", got)
	}
}
