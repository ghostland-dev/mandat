// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0

package main

import (
	"strings"
	"testing"
)

func TestMarkdownSubset(t *testing.T) {
	src := strings.TrimSpace(`
# Mandat

A **signed** token, with ` + "`to`" + ` constrained.

> Status: prototype.

## Pieces

| Piece | Role |
|---|---|
| Mandate | The token |

- [x] Library
- [ ] Benchmark

` + "```go\nfmt.Println(1)\n```" + `

See [the article](docs/ARTICLE.md) and <javascript:alert(1)>.
`)
	// The last line is not a raw HTML attempt; the converter escapes text.
	got := rewriteDocLinks(mdToHTML(src))
	for _, want := range []string{
		`<h1 id="mandat">Mandat</h1>`,
		`<strong>signed</strong>`,
		`<code>to</code>`,
		`<blockquote><p>Status: prototype.</p></blockquote>`,
		`<th>Piece</th>`,
		`<td>The token</td>`,
		`<input type="checkbox" disabled checked>`,
		`<input type="checkbox" disabled>`,
		`<pre><code>fmt.Println(1)</code></pre>`,
		`href="article/"`,
		`&lt;javascript:alert(1)&gt;`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s\noutput:\n%s", want, got)
		}
	}
	if strings.Contains(got, `href="javascript:`) {
		t.Fatalf("unsafe URL was linked:\n%s", got)
	}
	auto := mdToHTML("See <https://www.biscuitsec.org/>.")
	if !strings.Contains(auto, `href="https://www.biscuitsec.org/"`) {
		t.Fatalf("autolink missing:\n%s", auto)
	}
}
