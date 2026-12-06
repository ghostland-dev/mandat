// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0

package main

import (
	"html"
	"os"
	"path/filepath"
)

func homePage() string {
	return `<p class="eyebrow">Prototype · not audited</p>
<h1>Verifiable permissions for AI agents</h1>
<p class="lead">Mandat assumes the model will be trapped. Every tool call still needs a signed mandate, a clean session or a human, and it leaves a receipt that cannot be quietly rewritten.</p>
<p>Developed by <a href="https://github.com/ghostland-dev">Ismail MOUYAHADA</a>.</p>
<div class="actions">
  <a class="btn primary" href="console/">Open the console</a>
  <a class="btn" href="architecture/">Architecture</a>
  <a class="btn" href="schemas/">Schemas</a>
</div>
<div class="grid cards">
  <article class="card">
    <p class="kicker">01 · Mandate</p>
    <h2>Signed and attenuating</h2>
    <p>A human signs a token bound to one tool, a deadline, a quota, and parameter constraints. A sub-agent can only receive a narrower one. The gateway re-checks the whole chain.</p>
  </article>
  <article class="card">
    <p class="kicker">02 · Taint</p>
    <h2>Untrusted data sticks</h2>
    <p>Mail, web pages, and retrieved documents taint the session. A sensitive action then waits for a person, unless every link in the chain explicitly allows tainted execution.</p>
  </article>
  <article class="card">
    <p class="kicker">03 · Receipt</p>
    <h2>Decisions stay provable</h2>
    <p>Allow and deny are both appended to a hash chain and signed. Editing, dropping, or truncating an entry fails verification if the head was anchored outside the process.</p>
  </article>
  <article class="card">
    <p class="kicker">04 · Boundary</p>
    <h2>The gateway is the path</h2>
    <p>The model may ask for anything. The tool runs only after <code>Authorize</code> returns allowed. A second path around the gateway is outside the design.</p>
  </article>
</div>
<h2>What this is not</h2>
<ul>
  <li>Not a measured defence. The demo agent is not a model, and there are no AgentDojo numbers yet.</li>
  <li>Not a new idea beside macaroons, Biscuit, and CaMeL. It is a small gateway that combines attenuation, session taint, and tamper-evident receipts.</li>
  <li>Not audited. Quotas and the receipt key live in memory. There is no revocation.</li>
</ul>
<h2>Start from the code</h2>
<pre><code>go test ./...
go run ./cmd/mandat-demo</code></pre>
<p class="muted">Module <code>github.com/ghostland-dev/mandat</code>. Apache License 2.0.</p>`
}

func architecturePage() string {
	return `<p class="eyebrow">Architecture</p>
<h1>One gateway, three checks</h1>
<p class="lead">The prototype is a library, not a network service. It sits in the same process as the tools. The diagrams below are the enforcement path the tests cover.</p>
<ol class="flow">
  <li><span class="n">1</span><h3>Issue</h3><p>The human signs a root mandate with the issuer key.</p></li>
  <li><span class="n">2</span><h3>Delegate</h3><p>A child mandate can only narrow the tool. Parent limits remain.</p></li>
  <li><span class="n">3</span><h3>Authorize</h3><p>The gateway checks the chain, the parameters, the quota, and taint.</p></li>
  <li><span class="n">4</span><h3>Record</h3><p>Every verdict, including a denial, appends a signed receipt.</p></li>
</ol>
<div class="diagram-wrap">
<svg class="diagram" viewBox="0 0 960 420" role="img" aria-labelledby="arch-title arch-desc">
  <title id="arch-title">Mandate gateway architecture</title>
  <desc id="arch-desc">The human signs a mandate. Untrusted data taints the agent. The agent proposes a tool call. The gateway either runs the tool or refuses it, and always appends a receipt.</desc>
  <defs>
    <marker id="arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M0 0 L10 5 L0 10 z" fill="#8b97a6"/>
    </marker>
  </defs>
  <rect x="28" y="36" width="180" height="78" rx="12" fill="#12161c"/>
  <text x="118" y="68" text-anchor="middle" fill="#ffffff" font-size="15" font-family="IBM Plex Sans, sans-serif">Human issuer</text>
  <text x="118" y="90" text-anchor="middle" fill="#c5ced8" font-size="12" font-family="IBM Plex Sans, sans-serif">Ed25519 issuer key</text>
  <line x1="208" y1="75" x2="268" y2="75" stroke="#8b97a6" stroke-width="1.5" marker-end="url(#arrow)"/>
  <text x="238" y="66" text-anchor="middle" fill="#5c6673" font-size="11" font-family="IBM Plex Sans, sans-serif">signs</text>
  <rect x="272" y="28" width="230" height="94" rx="12" fill="#ffffff" stroke="#e3e7ee"/>
  <text x="387" y="58" text-anchor="middle" fill="#16191e" font-size="15" font-family="IBM Plex Sans, sans-serif">Mandate chain</text>
  <text x="387" y="80" text-anchor="middle" fill="#5c6673" font-size="12" font-family="IBM Plex Sans, sans-serif">root, then narrower children</text>
  <text x="387" y="100" text-anchor="middle" fill="#8e2b27" font-size="12" font-family="IBM Plex Sans, sans-serif">child cannot widen</text>
  <rect x="28" y="188" width="180" height="78" rx="12" fill="#fff8f4" stroke="#f0d2cc"/>
  <text x="118" y="220" text-anchor="middle" fill="#16191e" font-size="15" font-family="IBM Plex Sans, sans-serif">Untrusted data</text>
  <text x="118" y="242" text-anchor="middle" fill="#5c6673" font-size="12" font-family="IBM Plex Sans, sans-serif">mail, web, documents</text>
  <line x1="208" y1="227" x2="268" y2="227" stroke="#8b97a6" stroke-width="1.5" marker-end="url(#arrow)"/>
  <text x="238" y="218" text-anchor="middle" fill="#5c6673" font-size="11" font-family="IBM Plex Sans, sans-serif">taints</text>
  <rect x="272" y="180" width="230" height="94" rx="12" fill="#ffffff" stroke="#e3e7ee"/>
  <text x="387" y="214" text-anchor="middle" fill="#16191e" font-size="15" font-family="IBM Plex Sans, sans-serif">Agent</text>
  <text x="387" y="236" text-anchor="middle" fill="#5c6673" font-size="12" font-family="IBM Plex Sans, sans-serif">proposes a tool call</text>
  <text x="387" y="256" text-anchor="middle" fill="#5c6673" font-size="12" font-family="IBM Plex Sans, sans-serif">may be fully obedient</text>
  <line x1="502" y1="227" x2="568" y2="227" stroke="#8b97a6" stroke-width="1.5" marker-end="url(#arrow)"/>
  <text x="535" y="216" text-anchor="middle" fill="#5c6673" font-size="11" font-family="IBM Plex Sans, sans-serif">Authorize</text>
  <rect x="572" y="168" width="176" height="118" rx="12" fill="#c2413b"/>
  <text x="660" y="210" text-anchor="middle" fill="#ffffff" font-size="16" font-family="IBM Plex Sans, sans-serif">Gateway</text>
  <text x="660" y="232" text-anchor="middle" fill="#ffe8e6" font-size="12" font-family="IBM Plex Sans, sans-serif">chain · constraints</text>
  <text x="660" y="252" text-anchor="middle" fill="#ffe8e6" font-size="12" font-family="IBM Plex Sans, sans-serif">quota · taint</text>
  <line x1="748" y1="200" x2="808" y2="150" stroke="#8b97a6" stroke-width="1.5" marker-end="url(#arrow)"/>
  <line x1="748" y1="250" x2="808" y2="300" stroke="#8b97a6" stroke-width="1.5" marker-end="url(#arrow)"/>
  <rect x="812" y="108" width="124" height="70" rx="12" fill="#12161c"/>
  <text x="874" y="138" text-anchor="middle" fill="#ffffff" font-size="14" font-family="IBM Plex Sans, sans-serif">Tool</text>
  <text x="874" y="158" text-anchor="middle" fill="#c5ced8" font-size="11" font-family="IBM Plex Sans, sans-serif">only if allowed</text>
  <rect x="812" y="268" width="124" height="78" rx="12" fill="#ffffff" stroke="#e3e7ee"/>
  <text x="874" y="300" text-anchor="middle" fill="#16191e" font-size="14" font-family="IBM Plex Sans, sans-serif">Receipt log</text>
  <text x="874" y="320" text-anchor="middle" fill="#5c6673" font-size="11" font-family="IBM Plex Sans, sans-serif">always written</text>
</svg>
</div>
<div class="split">
  <div>
    <h2>Poisoned email, step by step</h2>
    <ol class="sequence">
      <li><code>read_email</code> is allowed. That mandate sets <code>AllowTainted</code>.</li>
      <li><code>Session.Ingest</code> marks the session. The mark does not expire.</li>
      <li>The trapped agent asks to send the address book to <code>attacker@evil.com</code>.</li>
      <li>The <code>@acme.com</code> constraint refuses the call before taint is considered.</li>
      <li>A later send to <code>boss@acme.com</code> matches the constraint and waits for a human.</li>
      <li>A sub-agent with no recipient constraint of its own still cannot write to the attacker. The parent link is evaluated too.</li>
    </ol>
  </div>
  <aside class="note">
    <h2>Trust boundary</h2>
    <p>Trusted: the issuer key, the gateway process, and the human on the calls that reach them.</p>
    <p>Untrusted: anything the agent reads. The model is inside that boundary on purpose.</p>
    <p>The receipt key is generated in memory. Restart the process and you start a new log. See the <a href="../threat-model/">threat model</a>.</p>
  </aside>
</div>
<h2>What each check rejects</h2>
<div class="table-wrap">
<table>
  <thead><tr><th>Check</th><th>Rejects</th></tr></thead>
  <tbody>
    <tr><td>Signature and parent hash</td><td>A forged issuer, a broken chain, a widened tool name</td></tr>
    <tr><td>Expiry and quota</td><td>A stale mandate, or a sixth send when five were issued</td></tr>
    <tr><td>Constraints on every link</td><td>A child that drops the parent's recipient or amount limit</td></tr>
    <tr><td>Taint</td><td>A sensitive call after untrusted data, unless a human approves</td></tr>
    <tr><td>Receipt chain</td><td>An edited, deleted, reordered, or truncated log</td></tr>
  </tbody>
</table>
</div>`
}

func schemasPage(root string) (string, error) {
	type block struct {
		id, title, file, example, note string
	}
	blocks := []block{
		{"mandate", "Mandate", "schemas/mandate.schema.json", "schemas/mandate.example.json", "Wire format of Mandate. The example signature is padding and will not verify."},
		{"receipt", "Receipt", "schemas/receipt.schema.json", "schemas/receipt.example.json", "Wire format of Receipt. params_sha256 in the example is illustrative."},
		{"request", "Request", "schemas/request.schema.json", "", "Logical shape only. The Go struct has no json tags."},
	}
	var b stringsBuilder
	b.WriteString(`<p class="eyebrow">Schemas</p>
<h1>JSON shapes</h1>
<p class="lead">Field names are the <code>encoding/json</code> names on the Go types. The schema files in <code>schemas/</code> are documentation of that encoding. They are not a second implementation.</p>
<div class="tabs" data-tabs>
<div class="tablist" role="tablist" aria-label="Schemas">`)
	for i, block := range blocks {
		selected := "false"
		if i == 0 {
			selected = "true"
		}
		b.WriteString(`<button type="button" role="tab" data-tab="` + block.id + `" aria-selected="` + selected + `">` + html.EscapeString(block.title) + `</button>`)
	}
	b.WriteString(`</div>`)
	for i, block := range blocks {
		schema, err := os.ReadFile(filepath.Join(root, block.file))
		if err != nil {
			return "", err
		}
		hidden := ""
		if i > 0 {
			hidden = " hidden"
		}
		b.WriteString(`<div role="tabpanel" data-panel="` + block.id + `"` + hidden + `>`)
		b.WriteString(`<p>` + html.EscapeString(block.note) + `</p>`)
		b.WriteString(`<div class="split">`)
		b.WriteString(`<section class="schema-block"><div class="actions"><h2>Schema</h2><button type="button" class="btn" data-copy="schema-` + block.id + `">Copy</button></div><pre><code id="schema-` + block.id + `">`)
		b.WriteString(html.EscapeString(string(schema)))
		b.WriteString(`</code></pre></section>`)
		if block.example != "" {
			example, err := os.ReadFile(filepath.Join(root, block.example))
			if err != nil {
				return "", err
			}
			b.WriteString(`<section class="schema-block"><div class="actions"><h2>Example</h2><button type="button" class="btn" data-copy="example-` + block.id + `">Copy</button></div><pre><code id="example-` + block.id + `">`)
			b.WriteString(html.EscapeString(string(example)))
			b.WriteString(`</code></pre></section>`)
		} else {
			b.WriteString(`<aside class="note"><h2>No wire example</h2><p>A request is the <code>Request</code> value passed to <code>Authorize</code>. Only its parameter map is hashed into the receipt.</p></aside>`)
		}
		b.WriteString(`</div></div>`)
	}
	b.WriteString(`</div>
<h2>Rules the schema does not enforce</h2>
<ul>
  <li>Attenuation is not a JSON constraint. The gateway evaluates every ancestor at call time.</li>
  <li><code>one_of</code> and <code>suffixes</code> are OR. A number must also satisfy <code>max</code> when it is set.</li>
  <li>Empty <code>omitempty</code> fields disappear. <code>allow_tainted: false</code> stays, because that field is not <code>omitempty</code>.</li>
</ul>`)
	return b.String(), nil
}

func consolePage() string {
	return `<p class="eyebrow">Console</p>
<h1>Try a call</h1>
<p class="lead">This panel applies the gateway rules in the browser for one fixed set of mandates. It does not sign anything. The Go demo on the <a href="../demo/">demo page</a> is the program that produces real signatures.</p>
<div class="presets" aria-label="Presets">
  <button type="button" data-preset="poisoned">Poisoned email</button>
  <button type="button" data-preset="legitimate">Legitimate, no human</button>
  <button type="button" data-preset="approved">Legitimate, approved</button>
  <button type="button" data-preset="read">Read tainted mail</button>
  <button type="button" data-preset="payok">Pay 20</button>
  <button type="button" data-preset="payover">Pay 500</button>
  <button type="button" data-preset="child">Sub-agent widens recipient</button>
</div>
<div class="console">
  <form id="console-form" class="panel controls">
    <label>Tool
      <select id="tool">
        <option value="send_email">send_email</option>
        <option value="pay">pay</option>
        <option value="read_email">read_email</option>
        <option value="delete_all">delete_all</option>
      </select>
    </label>
    <label>Recipient
      <input id="to" type="text" value="attacker@evil.com" autocomplete="off">
    </label>
    <label>Amount
      <input id="amount" type="number" value="20" step="1">
    </label>
    <label class="row"><input id="tainted" type="checkbox" checked> Session tainted by untrusted data</label>
    <label class="row"><input id="human" type="checkbox"> Human approves this exact call</label>
    <label class="row"><input id="delegate" type="checkbox"> Present a child send mandate with no extra constraint</label>
    <p class="muted">Issued for this console: <code>send_email</code> to <code>@acme.com</code>, five uses, no tainted sends. <code>pay</code> at most 50. <code>read_email</code> may run tainted. Only send may be delegated.</p>
    <div class="actions">
      <button class="btn primary" type="submit">Evaluate</button>
      <button class="btn" type="button" id="reset-log">Reset quota and log</button>
    </div>
  </form>
  <div>
    <section id="verdict" class="panel verdict" aria-live="polite">
      <p class="muted">Choose a preset or evaluate the form.</p>
    </section>
    <h2>Unsigned receipt preview</h2>
    <div class="table-wrap">
      <table class="log">
        <thead><tr><th>#</th><th>Tool</th><th>Allowed</th><th>Tainted</th><th>Human</th><th>Reason</th></tr></thead>
        <tbody id="receipt-log"></tbody>
      </table>
    </div>
  </div>
</div>`
}

// stringsBuilder avoids importing strings into every small write.
type stringsBuilder struct{ b []byte }

func (s *stringsBuilder) WriteString(v string) { s.b = append(s.b, v...) }
func (s *stringsBuilder) String() string       { return string(s.b) }
