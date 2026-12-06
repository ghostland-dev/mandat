# Roadmap

Developed by Ismail MOUYAHADA. This is the public plan for Mandat, not a promise of adoption, revenue, or a conference slot.

What exists today: the Go library, unit tests, the poisoned-email demo, this documentation, continuous integration, and the generated documentation site. What does not exist: a measurement on a real model, an MCP adapter, persisted keys, or revocation.

## Before any claim of effectiveness

1. **Prior art, kept honest.** Macaroons, Biscuit, the dual-LLM pattern, and CaMeL are the neighbours. Mandat's scope is the gateway: signed attenuation, session taint, and tamper-evident receipts. See the [article](ARTICLE.md).
2. **A real measurement.** Connect a real model and a public injection benchmark (AgentDojo or a successor). Publish utility and attack-success numbers, including unfavourable ones.
3. **A security review** by someone who did not write the code.

## Thirty days from the public repository

| Week | Goal |
|---|---|
| 1 | Public repository, Apache-2.0, CI, generated docs. Done with this release. |
| 2 | An MCP adapter: the same gateway in front of an MCP server. A first benchmark run. |
| 3 | The article updated with those numbers, then a short public write-up. |
| 4 | Conversations with teams who already deploy agents, and a written note of what they refused to trust. |

## Later, only if the measurement holds

- Hosted gateway, revocation, shared policies, and an audit dashboard.
- A policy language with room for rules such as "this agent never pays more than 50".
- Post-quantum signatures (ML-DSA) for receipts. [sceau](https://github.com/ghostland-dev/sceau) already does hybrid encryption with ML-KEM. It is not a signature library, and Mandat does not call it.

A hosted offer and any commercial use depend on teams actually needing the gateway. That is an interview question, not a slide.

## Conference abstract (~150 words)

**Title:** Your agent will be trapped. Then what?

**Abstract:** Prompt injection survives defences that try to make the model behave. This talk inverts the problem: assume the model is compromised, and bound what it can do. We present Mandat, an open-source gateway that requires signed, attenuating mandates, asks a human when untrusted data has entered the context, and writes a tamper-evident audit log. The session includes a live poisoned-email attack, the benchmark numbers available by then, and the limits we are not papering over — coarse taint, no revocation yet, and no claim that the idea is unprecedented next to capability tokens and CaMeL.

The abstract should not be submitted until the benchmark sentence can be replaced with real figures.

## Technical checklist

- [x] Public repository and Apache-2.0 license
- [x] Tests in GitHub Actions
- [x] Documentation site generated from the Go comments
- [ ] MCP adapter
- [ ] Revocation and persisted counters
- [ ] Persisted gateway signing key
- [ ] Post-quantum signatures (ML-DSA) behind a small signature interface
- [ ] Per-value taint
- [ ] Declarative policy language
- [ ] Public, reproducible evaluation
