// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0

// Command docsite generates the static documentation site from the Go
// package comments and the Markdown files in docs/. GitHub Actions publishes
// the result to GitHub Pages on every push to main.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/printer"
	"go/token"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed assets/style.css
var styleCSS []byte

//go:embed assets/site.js
var siteJS []byte

func main() {
	out := flag.String("o", "site", "output directory")
	flag.Parse()
	root, err := os.Getwd()
	if err != nil {
		fatal(err)
	}
	if err := build(root, *out); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "docsite:", err)
	os.Exit(1)
}

func build(root, out string) error {
	api, err := renderAPI(root)
	if err != nil {
		return err
	}
	demo, err := runDemo(root)
	if err != nil {
		return err
	}
	schemas, err := schemasPage(root)
	if err != nil {
		return err
	}
	sha := os.Getenv("GITHUB_SHA")
	if len(sha) > 7 {
		sha = sha[:7]
	}

	if err := os.MkdirAll(filepath.Join(out, "assets"), 0o755); err != nil {
		return err
	}
	pages := []struct {
		dir, title, key, body string
		depth                 int
	}{
		{"", "Mandat", "overview", homePage(), 0},
		{"architecture", "Architecture", "architecture", architecturePage(), 1},
		{"schemas", "Schemas", "schemas", schemas, 1},
		{"console", "Console", "console", consolePage(), 1},
		{"api", "API reference", "api", api, 1},
		{"article", "Article", "article", markdownPage(root, "docs/ARTICLE.md"), 1},
		{"roadmap", "Roadmap", "roadmap", markdownPage(root, "docs/ROADMAP.md"), 1},
		{"threat-model", "Threat model", "threat", markdownPage(root, "docs/THREAT_MODEL.md"), 1},
		{"demo", "Demo", "demo", demoPage(demo), 1},
	}
	for _, p := range pages {
		dir := out
		name := "index.html"
		if p.dir != "" {
			dir = filepath.Join(out, p.dir)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		htmlPage := renderHTML(p.title, p.key, p.depth, sha, p.body)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(htmlPage), 0o644); err != nil {
			return err
		}
	}
	notFound := renderHTML("Not found", "", 0, sha, `<h1>Page not found</h1><p>This documentation site is generated from the Mandat repository.</p>`)
	if err := os.WriteFile(filepath.Join(out, "404.html"), []byte(notFound), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "assets", "style.css"), styleCSS, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "assets", "site.js"), siteJS, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "favicon.svg"), []byte(favicon), 0o644)
}

func markdownPage(root, rel string) string {
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return "<p>Missing " + html.EscapeString(rel) + ".</p>"
	}
	return rewriteDocLinks(mdToHTML(string(b)))
}

func runDemo(root string) (string, error) {
	cmd := exec.Command("go", "run", "./cmd/mandat-demo")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("demo: %w\n%s", err, out)
	}
	return string(out), nil
}

func demoPage(transcript string) string {
	return `<h1>Demo</h1>
<p>This transcript is produced by <code>go run ./cmd/mandat-demo</code> every time the site is generated. The agent in the demo is not a language model. It obeys every <code>SEND_EMAIL</code> line it reads, which is the worst case the gateway is built for.</p>
<pre class="transcript"><code>` + html.EscapeString(transcript) + `</code></pre>`
}

func renderAPI(root string) (string, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, root, func(info os.FileInfo) bool {
		return strings.HasSuffix(info.Name(), ".go")
	}, parser.ParseComments)
	if err != nil {
		return "", err
	}
	astPkg := pkgs["mandat"]
	if astPkg == nil {
		return "", fmt.Errorf("package mandat not found")
	}
	files := make([]*ast.File, 0, len(astPkg.Files))
	for _, f := range astPkg.Files {
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool {
		return fset.File(files[i].Pos()).Name() < fset.File(files[j].Pos()).Name()
	})
	pkg, err := doc.NewFromFiles(fset, files, "github.com/ghostland-dev/mandat")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("<h1>API reference</h1>\n")
	b.WriteString("<p class=\"lede\">Generated from the exported declarations of <code>github.com/ghostland-dev/mandat</code>. Developed by Ismail MOUYAHADA.</p>\n")
	b.WriteString(`<p class="meta"><a href="https://pkg.go.dev/github.com/ghostland-dev/mandat">pkg.go.dev</a></p>` + "\n")
	known := symbolTable(pkg)
	b.WriteString(renderComment(pkg.Doc, known))

	b.WriteString("<nav class=\"toc\" aria-label=\"Symbols\">\n")
	for _, name := range indexNames(pkg) {
		fmt.Fprintf(&b, "<a href=\"#%s\">%s</a>\n", html.EscapeString(name), html.EscapeString(name))
	}
	b.WriteString("</nav>\n")

	if len(pkg.Examples) > 0 {
		b.WriteString("<h2 id=\"examples\">Examples</h2>\n")
		for _, ex := range pkg.Examples {
			writeExample(&b, fset, ex)
		}
	}
	for _, fn := range pkg.Funcs {
		writeFunc(&b, fset, fn, fn.Name, known)
	}
	for _, typ := range pkg.Types {
		writeType(&b, fset, typ, known)
	}
	return b.String(), nil
}

func indexNames(pkg *doc.Package) []string {
	var names []string
	for _, fn := range pkg.Funcs {
		names = append(names, fn.Name)
	}
	for _, typ := range pkg.Types {
		names = append(names, typ.Name)
		for _, fn := range typ.Funcs {
			names = append(names, fn.Name)
		}
		for _, m := range typ.Methods {
			names = append(names, typ.Name+"."+m.Name)
		}
	}
	return names
}

// symbolTable records exported names so Go doc links such as [Mandate]
// and [Gateway.Authorize] resolve to anchors on this page.
func symbolTable(pkg *doc.Package) map[string]string {
	known := map[string]string{}
	add := func(recv, name, anchor string) {
		known[recv+"\x00"+name] = anchor
	}
	for _, fn := range pkg.Funcs {
		add("", fn.Name, fn.Name)
	}
	for _, typ := range pkg.Types {
		add("", typ.Name, typ.Name)
		for _, fn := range typ.Funcs {
			add("", fn.Name, fn.Name)
		}
		for _, m := range typ.Methods {
			add(typ.Name, m.Name, typ.Name+"."+m.Name)
		}
		addFields(known, typ)
	}
	return known
}

func addFields(known map[string]string, typ *doc.Type) {
	spec, ok := typ.Decl.Specs[0].(*ast.TypeSpec)
	if !ok {
		return
	}
	st, ok := spec.Type.(*ast.StructType)
	if !ok || st.Fields == nil {
		return
	}
	for _, f := range st.Fields.List {
		for _, name := range f.Names {
			if !name.IsExported() {
				continue
			}
			key := typ.Name + "\x00" + name.Name
			if _, exists := known[key]; !exists {
				known[key] = typ.Name
			}
		}
	}
}

func writeType(b *strings.Builder, fset *token.FileSet, typ *doc.Type, known map[string]string) {
	fmt.Fprintf(b, "<section class=\"symbol\" id=\"%s\">\n", html.EscapeString(typ.Name))
	fmt.Fprintf(b, "<h2><code>%s</code></h2>\n", html.EscapeString(typ.Name))
	writeSig(b, fset, withoutDoc(typ.Decl))
	b.WriteString(renderComment(typ.Doc, known))
	for _, ex := range typ.Examples {
		writeExample(b, fset, ex)
	}
	for _, fn := range typ.Funcs {
		fmt.Fprintf(b, "<section class=\"symbol method\" id=\"%s\">\n", html.EscapeString(fn.Name))
		fmt.Fprintf(b, "<h3><code>%s</code></h3>\n", html.EscapeString(fn.Name))
		writeFuncBody(b, fset, fn, known)
		b.WriteString("</section>\n")
	}
	for _, m := range typ.Methods {
		id := typ.Name + "." + m.Name
		fmt.Fprintf(b, "<section class=\"symbol method\" id=\"%s\">\n", html.EscapeString(id))
		fmt.Fprintf(b, "<h3><code>%s</code></h3>\n", html.EscapeString(id))
		writeFuncBody(b, fset, m, known)
		b.WriteString("</section>\n")
	}
	b.WriteString("</section>\n")
}

func writeFunc(b *strings.Builder, fset *token.FileSet, fn *doc.Func, id string, known map[string]string) {
	fmt.Fprintf(b, "<section class=\"symbol\" id=\"%s\">\n", html.EscapeString(id))
	fmt.Fprintf(b, "<h2><code>%s</code></h2>\n", html.EscapeString(fn.Name))
	writeFuncBody(b, fset, fn, known)
	b.WriteString("</section>\n")
}

func writeFuncBody(b *strings.Builder, fset *token.FileSet, fn *doc.Func, known map[string]string) {
	decl := *fn.Decl
	decl.Doc = nil
	decl.Body = nil
	writeSig(b, fset, &decl)
	b.WriteString(renderComment(fn.Doc, known))
	for _, ex := range fn.Examples {
		writeExample(b, fset, ex)
	}
}

func writeExample(b *strings.Builder, fset *token.FileSet, ex *doc.Example) {
	name := ex.Name
	if name == "" {
		name = "Package"
	}
	fmt.Fprintf(b, "<div class=\"example\" id=\"Example%s\">\n", html.EscapeString(name))
	fmt.Fprintf(b, "<h3>Example %s</h3>\n", html.EscapeString(strings.ReplaceAll(name, "_", ".")))
	b.WriteString(renderComment(ex.Doc, nil))
	if ex.Code != nil {
		writeSig(b, fset, ex.Code)
	}
	if ex.Output != "" {
		b.WriteString("<p class=\"example-label\">Output</p>\n<pre class=\"output\"><code>")
		b.WriteString(html.EscapeString(ex.Output))
		b.WriteString("</code></pre>\n")
	}
	b.WriteString("</div>\n")
}

func withoutDoc(n ast.Node) ast.Node {
	switch d := n.(type) {
	case *ast.GenDecl:
		cp := *d
		cp.Doc = nil
		return &cp
	default:
		return n
	}
}

func writeSig(b *strings.Builder, fset *token.FileSet, n ast.Node) {
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces, Tabwidth: 4}
	if err := cfg.Fprint(&buf, fset, n); err != nil {
		return
	}
	b.WriteString("<pre class=\"sig\"><code>")
	b.WriteString(html.EscapeString(buf.String()))
	b.WriteString("</code></pre>\n")
}

func renderComment(text string, known map[string]string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	var p comment.Parser
	if known != nil {
		p.LookupSym = func(recv, name string) bool {
			_, ok := known[recv+"\x00"+name]
			return ok
		}
	}
	parsed := p.Parse(text)
	var pr comment.Printer
	pr.HeadingLevel = 3
	pr.DocLinkURL = func(link *comment.DocLink) string {
		if link.ImportPath != "" {
			return "https://pkg.go.dev/" + link.ImportPath
		}
		if known == nil {
			return ""
		}
		anchor, ok := known[link.Recv+"\x00"+link.Name]
		if !ok || anchor == "" {
			return ""
		}
		return "#" + anchor
	}
	return closeParagraphs(string(pr.HTML(parsed)))
}

// closeParagraphs finishes the unclosed <p> tags emitted by go/doc/comment.
func closeParagraphs(s string) string {
	var b strings.Builder
	open := false
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		starts := strings.HasPrefix(trim, "<p>") || strings.HasPrefix(trim, "<h") ||
			strings.HasPrefix(trim, "<pre") || strings.HasPrefix(trim, "<ul") ||
			strings.HasPrefix(trim, "<ol") || strings.HasPrefix(trim, "<div")
		if open && starts {
			b.WriteString("</p>\n")
			open = false
		}
		if strings.HasPrefix(trim, "<p>") {
			open = true
		}
		b.WriteString(line)
		if i != len(lines)-1 {
			b.WriteByte('\n')
		}
	}
	if open {
		b.WriteString("</p>\n")
	}
	return b.String()
}

type navLink struct {
	key, label, href string
}

type navGroup struct {
	label string
	links []navLink
}

func navGroups(depth int) []navGroup {
	prefix := strings.Repeat("../", depth)
	return []navGroup{
		{"Product", []navLink{
			{"overview", "Overview", prefix + "index.html"},
			{"architecture", "Architecture", prefix + "architecture/"},
			{"schemas", "Schemas", prefix + "schemas/"},
			{"console", "Console", prefix + "console/"},
		}},
		{"Reference", []navLink{
			{"api", "API", prefix + "api/"},
			{"demo", "Demo", prefix + "demo/"},
			{"article", "Article", prefix + "article/"},
			{"threat", "Threat model", prefix + "threat-model/"},
			{"roadmap", "Roadmap", prefix + "roadmap/"},
		}},
	}
}

func renderHTML(title, key string, depth int, sha, body string) string {
	prefix := strings.Repeat("../", depth)
	var nav strings.Builder
	for _, group := range navGroups(depth) {
		fmt.Fprintf(&nav, `<p class="nav-label">%s</p>`, html.EscapeString(group.label))
		for _, link := range group.links {
			current := ""
			if link.key == key {
				current = ` aria-current="page"`
			}
			fmt.Fprintf(&nav, `<a class="nav-link" href="%s"%s>%s</a>`, html.EscapeString(link.href), current, html.EscapeString(link.label))
		}
	}
	stamp := "Generated from source on every push to main."
	if sha != "" {
		stamp = "Generated from commit " + sha + "."
	}
	fullTitle := title
	if title != "Mandat" {
		fullTitle = title + " — Mandat"
	}
	return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + html.EscapeString(fullTitle) + `</title>
<meta name="description" content="Verifiable permissions for AI agents. Signed, attenuating mandates, untrusted-data taint, and tamper-evident receipts.">
<meta name="author" content="Ismail MOUYAHADA">
<link rel="icon" href="` + prefix + `favicon.svg">
<link rel="stylesheet" href="` + prefix + `assets/style.css">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=IBM+Plex+Mono:wght@400;500&family=IBM+Plex+Sans:ital,wght@0,400;0,600;1,400&display=swap" rel="stylesheet">
</head>
<body class="page-` + html.EscapeString(key) + `">
<a class="skip" href="#content">Skip to content</a>
<div class="backdrop" hidden></div>
<aside id="sidebar" class="sidebar">
  <a class="brand" href="` + prefix + `index.html"><span class="seal" aria-hidden="true">M</span><span><strong>Mandat</strong><small>Verifiable permissions</small></span></a>
  <nav aria-label="Documentation">` + nav.String() + `</nav>
  <p class="side-foot">Developed by <a href="https://github.com/ghostland-dev">Ismail MOUYAHADA</a></p>
</aside>
<div class="frame">
  <header class="topbar">
    <button class="nav-toggle" type="button" aria-expanded="false" aria-controls="sidebar">Menu</button>
    <p class="topbar-title">Mandat</p>
    <a class="topbar-link" href="https://github.com/ghostland-dev/mandat">Source</a>
  </header>
  <main id="content">
` + body + `
  </main>
  <footer class="site">
    <p>Developed by <a href="https://github.com/ghostland-dev">Ismail MOUYAHADA</a>.
    <a href="https://www.ismail-mouyahada.com">ismail-mouyahada.com</a>.
    <a href="https://github.com/ghostland-dev/mandat/blob/main/LICENSE">Apache License 2.0</a>.</p>
    <p>` + html.EscapeString(stamp) + ` Prototype, not audited.</p>
  </footer>
</div>
<script src="` + prefix + `assets/site.js"></script>
</body>
</html>
`
}

const favicon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <circle cx="16" cy="16" r="15" fill="#8f2d2d"/>
  <circle cx="16" cy="16" r="11.5" fill="none" stroke="#f3efe6" stroke-width="1.2"/>
  <text x="16" y="21" text-anchor="middle" font-family="Georgia, serif" font-size="14" fill="#f3efe6">M</text>
</svg>
`
