package main

// A small Markdown to HTML converter, for the project's own documents (CRAWLING.md). It supports what those documents use: headings (with anchors),
// paragraphs, bullet and numbered lists (with continuation lines and code blocks inside an item), fenced code blocks, tables, `code`, **bold**,
// *italic* and [links](address). All text is escaped first, so a document cannot put HTML or script on the page.

import (
	"html"
	"regexp"
	"strings"
)

var (
	mdCode   = regexp.MustCompile("`([^`]+)`")
	mdBold   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdItalic = regexp.MustCompile(`(^|[^*\w])\*([^*\s][^*]*)\*`)
	mdLink   = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	mdItem   = regexp.MustCompile(`^(\s*)([-*]|\d+\.)\s+(.*)$`)
	mdSlug   = regexp.MustCompile(`[^a-z0-9 -]`)
)

func mdInline(s string) string {
	s = html.EscapeString(s)
	var codes []string
	s = mdCode.ReplaceAllStringFunc(s, func(m string) string {
		codes = append(codes, "<code>"+m[1:len(m)-1]+"</code>")
		return "\x00" + string(rune('A'+len(codes)-1)) + "\x00"
	})
	s = mdBold.ReplaceAllString(s, "<strong>$1</strong>")
	s = mdItalic.ReplaceAllString(s, "$1<em>$2</em>")
	s = mdLink.ReplaceAllStringFunc(s, func(m string) string {
		p := mdLink.FindStringSubmatch(m)
		href := strings.ReplaceAll(p[2], "&amp;", "&")
		if !(strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "/") || strings.HasPrefix(href, "#")) {
			return p[1]
		}
		ext := ""
		if strings.HasPrefix(href, "http") {
			ext = ` rel="noopener noreferrer"`
		}
		return `<a href="` + html.EscapeString(href) + `"` + ext + `>` + p[1] + `</a>`
	})
	for i, c := range codes {
		s = strings.Replace(s, "\x00"+string(rune('A'+i))+"\x00", c, 1)
	}
	return s
}

func mdSlugOf(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = mdSlug.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, " ", "-")
}

func mdToHTML(src string) string {
	var b strings.Builder
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var para []string
	list := "" // "ul", "ol" or ""
	liOpen := false
	inFence := false
	fenceIndent := 0
	flushPara := func() {
		if len(para) > 0 {
			b.WriteString("<p>" + mdInline(strings.Join(para, " ")) + "</p>\n")
			para = nil
		}
	}
	closeList := func() {
		if liOpen {
			b.WriteString("</li>\n")
			liOpen = false
		}
		if list != "" {
			b.WriteString("</" + list + ">\n")
			list = ""
		}
	}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trim := strings.TrimSpace(line)
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if inFence {
			if trim == "```" {
				b.WriteString("</code></pre>\n")
				inFence = false
				continue
			}
			l := line
			if len(l) >= fenceIndent && strings.TrimSpace(l[:fenceIndent]) == "" {
				l = l[fenceIndent:]
			}
			b.WriteString(html.EscapeString(l) + "\n")
			continue
		}
		switch {
		case strings.HasPrefix(trim, "```"):
			flushPara()
			if list != "" && indent == 0 {
				closeList()
			}
			inFence, fenceIndent = true, indent
			b.WriteString("<pre><code>")
		case trim == "":
			flushPara()
		case strings.HasPrefix(line, "#"):
			flushPara()
			closeList()
			n := len(line) - len(strings.TrimLeft(line, "#"))
			n = min(max(n, 1), 4)
			text := strings.TrimSpace(line[n:])
			b.WriteString("<h" + string(rune('0'+n)) + ` id="` + mdSlugOf(text) + `">` + mdInline(text) + "</h" + string(rune('0'+n)) + ">\n")
		case strings.HasPrefix(trim, "|"):
			flushPara()
			closeList()
			var rows [][]string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				t := strings.Trim(strings.TrimSpace(lines[i]), "|")
				cells := strings.Split(t, "|")
				for k := range cells {
					cells[k] = strings.TrimSpace(cells[k])
				}
				if len(cells) > 0 && strings.Trim(cells[0], "-: ") == "" { // the line under the header
					continue
				}
				rows = append(rows, cells)
			}
			i--
			b.WriteString("<table>")
			for ri, r := range rows {
				tag := "td"
				if ri == 0 {
					tag = "th"
				}
				b.WriteString("<tr>")
				for _, c := range r {
					b.WriteString("<" + tag + ">" + mdInline(c) + "</" + tag + ">")
				}
				b.WriteString("</tr>")
			}
			b.WriteString("</table>\n")
		default:
			if m := mdItem.FindStringSubmatch(line); m != nil && len(m[1]) < 4 {
				flushPara()
				kind := "ul"
				if m[2] != "-" && m[2] != "*" {
					kind = "ol"
				}
				if list != kind {
					closeList()
					list = kind
					b.WriteString("<" + kind + ">\n")
				}
				if liOpen {
					b.WriteString("</li>\n")
				}
				b.WriteString("<li>" + mdInline(m[3]))
				liOpen = true
			} else if list != "" && indent >= 2 {
				b.WriteString(" " + mdInline(trim)) // the next line of the same list item
			} else {
				closeList()
				para = append(para, trim)
			}
		}
	}
	flushPara()
	closeList()
	if inFence {
		b.WriteString("</code></pre>\n")
	}
	return b.String()
}
