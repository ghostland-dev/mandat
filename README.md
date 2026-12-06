# Mandat

[![CI](https://github.com/ghostland-dev/mandat/actions/workflows/ci.yml/badge.svg)](https://github.com/ghostland-dev/mandat/actions/workflows/ci.yml)
[![Documentation](https://img.shields.io/badge/docs-GitHub%20Pages-8f2d2d)](https://ghostland-dev.github.io/mandat/)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
[![Go reference](https://pkg.go.dev/badge/github.com/ghostland-dev/mandat.svg)](https://pkg.go.dev/github.com/ghostland-dev/mandat)

**Verifiable permissions for AI agents.** Developed by [Ismail MOUYAHADA](https://github.com/ghostland-dev).

> **Status: prototype, not audited.** A Go library with no third-party dependencies.

Prompt injection will not be solved by asking the model to ignore hostile instructions. Mandat assumes the model will be trapped, and makes the trap unable to perform a sensitive action on its own.

An agent does not call tools directly. Every call goes through a gateway that requires a **mandate**: a signed token that bounds the tool, the parameters, the lifetime, and the number of uses.

| Piece | What it gives you |
|---|---|
| **Signed mandates** | A human or an organisation decides. The signature is the proof. |
| **Constraints** | `to` must be one of an allow-list, or `amount` ≤ 50, with at most five uses. |
| **Attenuating delegation** | A sub-agent receives a derived mandate. The gateway evaluates the whole chain, so the child can never do more than its parent. |
| **Data taint** | Once untrusted content enters the context, a sensitive action requires human approval. |
| **Chained signed receipts** | Every decision, including a denial, is provable. A forged or truncated log is rejected. |

## Documentation

The documentation site is rebuilt on every push to `main` from these pages and from the Go doc comments:

- [Overview](https://ghostland-dev.github.io/mandat/)
- [Architecture](https://ghostland-dev.github.io/mandat/architecture/)
- [Schemas](https://ghostland-dev.github.io/mandat/schemas/)
- [Console](https://ghostland-dev.github.io/mandat/console/)
- [API reference](https://ghostland-dev.github.io/mandat/api/) (generated)
- [Article](docs/ARTICLE.md)
- [Roadmap](docs/ROADMAP.md)
- [Threat model](docs/THREAT_MODEL.md)

Regenerate it locally with `make docs`. The published HTML is not committed.

## Try it

```bash
go test ./...
go run ./cmd/mandat-demo
```

```go
pub, priv, _ := ed25519.GenerateKey(rand.Reader)
gw, _ := mandat.NewGateway(pub)
m, _ := mandat.Issue(priv, mandat.Body{
    Subject:  "assistant",
    Tool:     "send_email",
    NotAfter: time.Now().Add(time.Hour),
    Constraints: []mandat.Constraint{{
        Param:    "to",
        Suffixes: []string{"@acme.com"},
    }},
})
d := gw.Authorize(mandat.Request{
    Tool:   "send_email",
    Params: map[string]any{"to": "boss@acme.com"},
}, []*mandat.Mandate{m})
```

The demo runs a naive agent that obeys a poisoned email. Without the gateway, the address book is sent to the attacker. With Mandat, that send is refused, a legitimate send waits for a human, a sub-agent cannot widen the recipient constraint, and a forged audit log is rejected.

Install the library once the module is public:

```bash
go get github.com/ghostland-dev/mandat
```

## What this prototype does not prove

- The demo agent is **not a real model**. It models the worst case: total obedience. There is no measurement yet on AgentDojo or any other public attack benchmark. That measurement comes before any claim of effectiveness.
- Taint is **per session**, not per value. It is coarse. It is also safe under that coarseness: the gateway does not guess which output depends on which input.
- `Suffixes` is a plain string suffix. Prefer `OneOf` for identifiers.
- Security holds only if the gateway is the **only path** to the tools.
- Signatures are Ed25519. Post-quantum receipt signatures are on the roadmap. [sceau](https://github.com/ghostland-dev/sceau) is a separate hybrid-encryption project (ML-KEM); it does not sign these receipts.
- Not built yet: revocation, persisted counters, a native MCP adapter.
- Nearby ideas already exist: capability tokens such as macaroons and Biscuit, and research systems that separate data from instructions (notably CaMeL). Mandat is an integration of signed attenuation, session taint, and tamper-evident receipts. It is not a claim to have invented least privilege.

## License

Apache License 2.0. Copyright 2026 Ismail MOUYAHADA.

## Author

Ismail MOUYAHADA — [github.com/ghostland-dev](https://github.com/ghostland-dev) — [ismail-mouyahada.com](https://www.ismail-mouyahada.com)
