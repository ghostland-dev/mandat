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
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		return err
	}
	api, err := renderAPI(root)
	if err != nil {
		return err
	}
	demo, err := runDemo(root)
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
		{"", "Mandat", "overview", rewriteDocLinks(mdToHTML(string(readme))), 0},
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
	if err := os.WriteFile(filepath.Join(out, "assets", "style.css"), []byte(stylesheet), 0o644); err != nil {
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

func navLinks(depth int) []navLink {
	prefix := strings.Repeat("../", depth)
	return []navLink{
		{"overview", "Overview", prefix + "index.html"},
		{"api", "API", prefix + "api/"},
		{"article", "Article", prefix + "article/"},
		{"roadmap", "Roadmap", prefix + "roadmap/"},
		{"threat", "Threat model", prefix + "threat-model/"},
		{"demo", "Demo", prefix + "demo/"},
	}
}

func renderHTML(title, key string, depth int, sha, body string) string {
	prefix := strings.Repeat("../", depth)
	var nav strings.Builder
	for _, link := range navLinks(depth) {
		current := ""
		if link.key == key {
			current = ` aria-current="page"`
		}
		fmt.Fprintf(&nav, `<a href="%s"%s>%s</a>`, html.EscapeString(link.href), current, html.EscapeString(link.label))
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
<link href="https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,560;9..144,640&family=IBM+Plex+Mono:wght@400;500&family=Source+Sans+3:ital,wght@0,400;0,600;1,400&display=swap" rel="stylesheet">
</head>
<body>
<a class="skip" href="#content">Skip to content</a>
<header class="top">
  <a class="brand" href="` + prefix + `index.html"><span class="seal" aria-hidden="true">M</span> Mandat</a>
  <nav class="site-nav" aria-label="Documentation">` + nav.String() + `</nav>
</header>
<main id="content">
` + body + `
</main>
<footer>
  <p>Developed by <a href="https://github.com/ghostland-dev">Ismail MOUYAHADA</a>.
  <a href="https://www.ismail-mouyahada.com">ismail-mouyahada.com</a>.
  <a href="https://github.com/ghostland-dev/mandat">Source</a>.
  <a href="https://github.com/ghostland-dev/mandat/blob/main/LICENSE">Apache License 2.0</a>.</p>
  <p>` + html.EscapeString(stamp) + ` Prototype, not audited.</p>
</footer>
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

const stylesheet = `:root {
  --paper: #f3efe6;
  --ink: #1c1915;
  --muted: #5e584e;
  --line: #ddd4c4;
  --seal: #8f2d2d;
  --seal-dark: #6e2222;
  --card: #fffdf8;
  --code: #211e1a;
  --code-fg: #f6f1e7;
  --link: #7a2a2a;
}
* { box-sizing: border-box; }
html { scroll-behavior: smooth; }
body {
  margin: 0;
  background:
    radial-gradient(1200px 400px at 10% -10%, rgba(143, 45, 45, 0.08), transparent 50%),
    var(--paper);
  color: var(--ink);
  font-family: "Source Sans 3", "Segoe UI", sans-serif;
  font-size: 1.0625rem;
  line-height: 1.65;
}
.skip {
  position: absolute;
  left: 0.5rem;
  top: -3rem;
  background: var(--ink);
  color: var(--paper);
  padding: 0.4rem 0.7rem;
}
.skip:focus { top: 0.5rem; }
.top {
  position: sticky;
  top: 0;
  z-index: 2;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1.25rem;
  padding: 0.75rem 1.25rem;
  background: rgba(243, 239, 230, 0.92);
  border-bottom: 1px solid var(--line);
  backdrop-filter: blur(8px);
}
.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  color: var(--ink);
  text-decoration: none;
  font-family: Fraunces, Georgia, serif;
  font-weight: 640;
  font-size: 1.25rem;
  letter-spacing: -0.02em;
}
.seal {
  display: inline-grid;
  place-items: center;
  width: 1.7rem;
  height: 1.7rem;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #c45c5c, var(--seal) 42%, var(--seal-dark));
  color: #f6f1e7;
  font-family: Fraunces, Georgia, serif;
  font-size: 0.85rem;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.35);
}
.site-nav { display: flex; flex-wrap: wrap; gap: 0.35rem 0.9rem; }
.site-nav a {
  color: var(--ink);
  text-decoration: none;
  font-size: 0.95rem;
}
.site-nav a[aria-current="page"] {
  color: var(--seal);
  text-decoration: underline;
  text-underline-offset: 0.25rem;
}
main {
  max-width: 46rem;
  margin: 0 auto;
  padding: 2.25rem 1.25rem 4rem;
}
main:has(.toc) { max-width: 52rem; }
h1, h2, h3 {
  font-family: Fraunces, Georgia, serif;
  font-weight: 560;
  letter-spacing: -0.02em;
  line-height: 1.2;
}
h1 { font-size: 2.4rem; margin: 0 0 0.6rem; }
h2 { font-size: 1.55rem; margin-top: 2.2rem; }
h3 { font-size: 1.15rem; margin-top: 1.4rem; }
a { color: var(--link); }
p, li { hyphens: auto; }
.lede, .meta { color: var(--muted); }
img { height: 1.25rem; margin: 0 0.15rem 0.15rem 0; vertical-align: middle; }
blockquote {
  margin: 1.25rem 0;
  padding: 0.15rem 0 0.15rem 1rem;
  border-left: 3px solid var(--seal);
  color: var(--muted);
}
hr { border: 0; border-top: 1px solid var(--line); margin: 2rem 0; }
code {
  font-family: "IBM Plex Mono", ui-monospace, monospace;
  font-size: 0.86em;
}
p code, li code, td code {
  background: rgba(33, 30, 26, 0.06);
  padding: 0.05rem 0.28rem;
  border-radius: 0.25rem;
}
pre {
  background: var(--code);
  color: var(--code-fg);
  padding: 1rem 1.05rem;
  overflow-x: auto;
  border-radius: 0.45rem;
  line-height: 1.5;
}
pre code { font-size: 0.84rem; }
.sig { background: var(--card); color: var(--ink); border: 1px solid var(--line); }
.table-wrap { overflow-x: auto; margin: 1rem 0 1.4rem; }
table { width: 100%; border-collapse: collapse; font-size: 0.98rem; }
th, td {
  text-align: left;
  vertical-align: top;
  padding: 0.55rem 0.55rem 0.55rem 0;
  border-bottom: 1px solid var(--line);
}
th { font-size: 0.82rem; letter-spacing: 0.03em; text-transform: uppercase; color: var(--muted); }
.toc {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem 0.85rem;
  padding: 0.8rem 0 1rem;
  margin: 0.5rem 0 1.5rem;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}
.toc a {
  font-family: "IBM Plex Mono", ui-monospace, monospace;
  font-size: 0.75rem;
  text-decoration: none;
}
.symbol { scroll-margin-top: 4.5rem; }
.method { margin-left: 0.25rem; }
.example { margin: 1rem 0 1.4rem; }
.example-label {
  margin: 0.6rem 0 0.3rem;
  color: var(--muted);
  font-size: 0.85rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.output { background: #2a2622; }
input[type="checkbox"] { accent-color: var(--seal); }
footer {
  max-width: 52rem;
  margin: 0 auto;
  padding: 1.25rem 1.25rem 2.5rem;
  border-top: 1px solid var(--line);
  color: var(--muted);
  font-size: 0.92rem;
}
footer p { margin: 0.3rem 0; }
@media (max-width: 640px) {
  h1 { font-size: 1.85rem; }
  main { padding: 1.4rem 1rem 3rem; }
  .top { padding: 0.65rem 0.85rem; }
}
`
