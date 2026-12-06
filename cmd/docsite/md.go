// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0

package main

import (
	"fmt"
	"html"
	"strings"
	"unicode"
)

// mdToHTML renders the small Markdown subset used by this repository:
// ATX headings, fenced code, tables, lists, task lists, blockquotes,
// links, images, bold, italic, and inline code.
func mdToHTML(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var b strings.Builder
	seen := map[string]int{}
	for i := 0; i < len(lines); {
		trim := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trim, "```") {
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			b.WriteString("<pre><code>")
			b.WriteString(html.EscapeString(strings.Join(code, "\n")))
			b.WriteString("</code></pre>\n")
			continue
		}
		if trim == "" {
			i++
			continue
		}
		if isRule(trim) {
			b.WriteString("<hr>\n")
			i++
			continue
		}
		if strings.HasPrefix(trim, "|") && i+1 < len(lines) && isTableRule(lines[i+1]) {
			headers := splitRow(trim)
			i += 2
			var rows [][]string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				rows = append(rows, splitRow(lines[i]))
				i++
			}
			b.WriteString("<div class=\"table-wrap\"><table><thead><tr>")
			for _, h := range headers {
				b.WriteString("<th>")
				b.WriteString(inline(strings.TrimSpace(h)))
				b.WriteString("</th>")
			}
			b.WriteString("</tr></thead><tbody>\n")
			for _, row := range rows {
				b.WriteString("<tr>")
				for _, c := range row {
					b.WriteString("<td>")
					b.WriteString(inline(strings.TrimSpace(c)))
					b.WriteString("</td>")
				}
				b.WriteString("</tr>\n")
			}
			b.WriteString("</tbody></table></div>\n")
			continue
		}
		if level, text, ok := heading(trim); ok {
			id := uniqueSlug(text, seen)
			fmt.Fprintf(&b, "<h%d id=%q>%s</h%d>\n", level, id, inline(text), level)
			i++
			continue
		}
		if strings.HasPrefix(trim, ">") {
			var parts []string
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				if t == ">" {
					i++
					continue
				}
				if strings.HasPrefix(t, "> ") {
					parts = append(parts, strings.TrimPrefix(t, "> "))
					i++
					continue
				}
				break
			}
			b.WriteString("<blockquote><p>")
			b.WriteString(inline(strings.Join(parts, " ")))
			b.WriteString("</p></blockquote>\n")
			continue
		}
		if isListItem(trim) {
			ordered := isOrdered(trim)
			tag := "ul"
			if ordered {
				tag = "ol"
			}
			fmt.Fprintf(&b, "<%s>\n", tag)
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				if !isListItem(t) || isOrdered(t) != ordered {
					break
				}
				item := listText(t)
				b.WriteString("<li>")
				switch {
				case strings.HasPrefix(item, "[ ] "):
					b.WriteString(`<input type="checkbox" disabled> `)
					b.WriteString(inline(strings.TrimPrefix(item, "[ ] ")))
				case strings.HasPrefix(item, "[x] "), strings.HasPrefix(item, "[X] "):
					b.WriteString(`<input type="checkbox" disabled checked> `)
					b.WriteString(inline(item[4:]))
				default:
					b.WriteString(inline(item))
				}
				b.WriteString("</li>\n")
				i++
			}
			fmt.Fprintf(&b, "</%s>\n", tag)
			continue
		}
		var para []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" && !startsBlock(lines, i) {
			para = append(para, strings.TrimSpace(lines[i]))
			i++
		}
		b.WriteString("<p>")
		b.WriteString(inline(strings.Join(para, " ")))
		b.WriteString("</p>\n")
	}
	return b.String()
}

func startsBlock(lines []string, i int) bool {
	trim := strings.TrimSpace(lines[i])
	if strings.HasPrefix(trim, "```") || isRule(trim) || isListItem(trim) || strings.HasPrefix(trim, ">") {
		return true
	}
	if _, _, ok := heading(trim); ok {
		return true
	}
	return strings.HasPrefix(trim, "|") && i+1 < len(lines) && isTableRule(lines[i+1])
}

func heading(trim string) (int, string, bool) {
	level := 0
	for level < len(trim) && trim[level] == '#' {
		level++
	}
	if level < 1 || level > 4 {
		return 0, "", false
	}
	if level == len(trim) || trim[level] != ' ' {
		return 0, "", false
	}
	return level, strings.TrimSpace(trim[level:]), true
}

func isRule(trim string) bool {
	if len(trim) < 3 {
		return false
	}
	for _, r := range trim {
		if r != '-' && r != '*' && r != '_' {
			return false
		}
	}
	return true
}

func isTableRule(line string) bool {
	trim := strings.TrimSpace(line)
	if !strings.Contains(trim, "-") {
		return false
	}
	for _, r := range trim {
		if r != '|' && r != '-' && r != ':' && r != ' ' {
			return false
		}
	}
	return true
}

func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.Trim(line, "|")
	return strings.Split(line, "|")
}

func isListItem(trim string) bool {
	return strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") || isOrdered(trim)
}

func isOrdered(trim string) bool {
	return orderedSkip(trim) > 0
}

func orderedSkip(trim string) int {
	i := 0
	for i < len(trim) && trim[i] >= '0' && trim[i] <= '9' {
		i++
	}
	if i > 0 && i+1 < len(trim) && trim[i] == '.' && trim[i+1] == ' ' {
		return i + 2
	}
	return 0
}

func listText(trim string) string {
	switch {
	case strings.HasPrefix(trim, "- "), strings.HasPrefix(trim, "* "):
		return strings.TrimSpace(trim[2:])
	default:
		return strings.TrimSpace(trim[orderedSkip(trim):])
	}
}

func uniqueSlug(text string, seen map[string]int) string {
	base := slug(text)
	if base == "" {
		base = "section"
	}
	seen[base]++
	if seen[base] == 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, seen[base])
}

func slug(text string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(stripInline(text)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func stripInline(s string) string {
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "*", "")
	return s
}

func inline(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '<' {
			if end := strings.IndexByte(s[i+1:], '>'); end > 0 {
				inner := s[i+1 : i+1+end]
				if href := safeURL(inner); strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
					fmt.Fprintf(&b, `<a href="%s" rel="noopener noreferrer">%s</a>`, html.EscapeString(href), html.EscapeString(href))
					i += end + 2
					continue
				}
			}
		}
		if strings.HasPrefix(s[i:], "![") {
			if alt, url, next, ok := parseLinkAt(s, i+1); ok && safeURL(url) != "" {
				fmt.Fprintf(&b, `<img alt="%s" src="%s">`, html.EscapeString(alt), html.EscapeString(url))
				i = next
				continue
			}
		}
		if s[i] == '`' {
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				b.WriteString("<code>")
				b.WriteString(html.EscapeString(s[i+1 : i+1+j]))
				b.WriteString("</code>")
				i += j + 2
				continue
			}
		}
		if s[i] == '[' {
			if text, url, next, ok := parseLinkAt(s, i); ok {
				if href := safeURL(url); href != "" {
					rel := ""
					if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
						rel = ` rel="noopener noreferrer"`
					}
					fmt.Fprintf(&b, `<a href="%s"%s>%s</a>`, html.EscapeString(href), rel, inline(text))
					i = next
					continue
				}
			}
		}
		if strings.HasPrefix(s[i:], "**") {
			if j := strings.Index(s[i+2:], "**"); j >= 0 {
				b.WriteString("<strong>")
				b.WriteString(inline(s[i+2 : i+2+j]))
				b.WriteString("</strong>")
				i += j + 4
				continue
			}
		}
		if s[i] == '*' {
			if j := strings.IndexByte(s[i+1:], '*'); j > 0 {
				b.WriteString("<em>")
				b.WriteString(inline(s[i+1 : i+1+j]))
				b.WriteString("</em>")
				i += j + 2
				continue
			}
		}
		n := i + 1
		for n < len(s) && s[n] != '`' && s[n] != '[' && s[n] != '*' && s[n] != '<' && !strings.HasPrefix(s[n:], "![") {
			n++
		}
		b.WriteString(html.EscapeString(s[i:n]))
		i = n
	}
	return b.String()
}

// parseLinkAt reads a Markdown link whose '[' is at open.
// Nested brackets are counted, so a badge of the form
// [![alt](image)](page) keeps the image inside the link text.
func parseLinkAt(s string, open int) (text, url string, next int, ok bool) {
	if open >= len(s) || s[open] != '[' {
		return "", "", 0, false
	}
	depth := 1
	for j := open + 1; j < len(s); j++ {
		switch s[j] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				if j+1 >= len(s) || s[j+1] != '(' {
					return "", "", 0, false
				}
				end := strings.IndexByte(s[j+2:], ')')
				if end < 0 {
					return "", "", 0, false
				}
				return s[open+1 : j], s[j+2 : j+2+end], j + 2 + end + 1, true
			}
		}
	}
	return "", "", 0, false
}

func safeURL(u string) string {
	u = strings.TrimSpace(u)
	lower := strings.ToLower(u)
	switch {
	case strings.HasPrefix(lower, "https://"),
		strings.HasPrefix(lower, "http://"),
		strings.HasPrefix(lower, "mailto:"),
		strings.HasPrefix(u, "#"),
		strings.HasPrefix(u, "/"),
		strings.HasPrefix(u, "./"),
		strings.HasPrefix(u, "../"):
		return u
	case !strings.Contains(u, ":"):
		return u
	default:
		return ""
	}
}

// rewriteDocLinks points repository-relative docs at the generated site.
func rewriteDocLinks(htmlSrc string) string {
	repl := strings.NewReplacer(
		`href="docs/ARTICLE.md"`, `href="article/"`,
		`href="docs/ROADMAP.md"`, `href="roadmap/"`,
		`href="docs/THREAT_MODEL.md"`, `href="threat-model/"`,
		`href="LICENSE"`, `href="https://github.com/ghostland-dev/mandat/blob/main/LICENSE"`,
		`href="ARTICLE.md"`, `href="../article/"`,
		`href="ROADMAP.md"`, `href="../roadmap/"`,
		`href="THREAT_MODEL.md"`, `href="../threat-model/"`,
	)
	return repl.Replace(htmlSrc)
}
