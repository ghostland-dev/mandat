# Assume the model is compromised

*Ismail MOUYAHADA, 6 December 2026. Draft for the Mandat prototype. Mandat has no benchmark numbers of its own yet. Do not cite this draft as an evaluation.*

## 1. The problem

Agents fail in a specific way. They read untrusted text — a web page, an email, a ticket — and they can also call tools that send mail, move money, or read a repository. Prompt injection is what happens when the untrusted text is treated as an instruction.

This is not a bug of one model. The UK National Cyber Security Centre describes prompt injection as unlike SQL injection: a language model has no enforced boundary between data and instructions, because both are just more tokens ([NCSC, 2025](https://www.ncsc.gov.uk/blog-post/prompt-injection-is-not-sql-injection)). OWASP lists prompt injection as LLM01 for generative-AI applications. Asking the model, in the prompt, to ignore hostile instructions does not survive an adaptive attacker.

## 2. Invert the problem

Defences that live inside the model try to stop the trap from working. Mandat starts from the other assumption: **the model is compromised**. The question becomes the old one of least privilege. What damage can it do with the rights it actually holds?

The practical form of that question is a gateway. The model may emit any tool call it likes. The gateway executes a call only when a signed mandate allows that call.

## 3. The design

A mandate is an Ed25519-signed token. It names one tool (or `*`), a deadline, an optional use quota, parameter constraints, and whether the action may run after untrusted data has been seen. The issuer is a human or an organisation, not the model.

**Attenuation.** An agent may delegate to a sub-agent only by signing a new mandate with a delegation key the parent carried. The child cannot name a broader tool. At evaluation time the gateway checks every constraint on every ancestor. A child that sets `AllowTainted` does not erase a parent that requires a human. There is no separate inclusion proof to get wrong: the chain is re-evaluated as a whole.

**Taint.** `Session.Ingest` marks the session as having consumed untrusted data. The mark is sticky for the life of the session. A later sensitive call then needs an explicit human approval, unless every link in the chain opted in to tainted execution. Reading mail can be opted in. Sending mail should not be.

**Receipts.** Each decision, denial included, appends a hash-chained receipt signed by the gateway. The receipt stores a digest of the parameters, not the parameters. Editing, deleting, reordering, or truncating the log fails verification if the caller kept the anchor returned by `Gateway.Head`.

The code is the library in this repository. The narrative walk-through is `cmd/mandat-demo`.

## 4. The demonstration

The demo agent is deliberately not a model. It executes every `SEND_EMAIL` line it reads. That is the worst case, and it is the case the gateway is for.

Without a gateway, the poisoned email sends the address book to `attacker@evil.com`. With a mandate that only allows `@acme.com`, that call is refused on the constraint. A later call to `boss@acme.com` is inside the constraint but the session is tainted, so it waits for a human. A sub-agent holding a mandate with no recipient constraint of its own still cannot write to the attacker, because the parent constraint remains in force. Flipping a denial to an allow in the log fails signature verification.

This shows the mechanism. It does not measure how often a real model would attempt the bad call, and it does not measure utility on real tasks.

## 5. Related work

Mandat sits next to two lines of work that should be named plainly.

**Capability tokens.** Macaroons (Birgisson et al., NDSS 2014) and [Biscuit](https://www.biscuitsec.org/) already attenuate authority with caveats. Mandat uses the same idea and aims it at tool calls: the caveat is a tool name, a parameter constraint, a quota, a deadline, and a taint bit. The receipt log is the part those tokens do not provide.

**Separating data from instructions.** Simon Willison's dual-LLM pattern keeps a privileged model away from untrusted text. CaMeL (Debenedetti et al., [arXiv:2503.18813](https://arxiv.org/abs/2503.18813), SaTML 2026) goes further: a privileged model writes a plan, a quarantined model parses untrusted data, and a custom interpreter tracks capabilities so a tool call can be blocked or sent to a human. On AgentDojo, the CaMeL paper reports solving 77% of tasks with provable security, against 84% for an undefended agent. Those are their numbers. Mandat has not been run on AgentDojo.

The difference in mechanism, not a claim of better results: CaMeL tracks provenance per value inside an interpreter. Mandat is a gateway in front of existing tools, with signed tokens that attenuate across agents and a hash-chained audit log. A measured comparison is future work. Until it exists, Mandat should be described as an engineering prototype of that gateway, not as a new state of the art.

|  | Macaroons / Biscuit | CaMeL | Mandat |
|---|---|---|---|
| Authority | Attenuating token | Capabilities on values | Signed mandate, whole chain re-checked |
| Untrusted data | Not the subject | Provenance and policies | Sticky session taint, then a human |
| Audit | Not a hash-chained tool log | Interpreter trace | Signed hash-chained receipts |
| Measured on AgentDojo | No | Yes, in the paper | Not yet |

## 6. Limits

Session taint will ask for approval more often than a fine data-flow analysis would. That is a product cost, and it is accepted in this prototype because the alternative is guessing.

The gateway is a single point of enforcement and a single point of failure. A tool the model can reach some other way is unconstrained.

Use counters and the receipt key live in process memory. Restart the process and both the quotas and the log start over. Revocation is not implemented: a mandate is valid until it expires.

Human approval can be fatigued. A gateway that asks too often will be rubber-stamped. The constraints have to be tight enough that the human is not the only control.

Text-only attacks that never call a tool — a lying summary, a phishing sentence — are outside this design. CaMeL's authors make the same scope cut. Receipts can show what was approved. They cannot make the prose true.

## 7. What has to happen next

Run a real model against a public benchmark, publish the utility and the attack-success numbers, including the bad ones, and only then compare Mandat with CaMeL and with a plain tool-using agent. The demo in this repository is a specification you can execute. It is not that measurement.

## References

- Birgisson et al. *Macaroons: Cookies with Contextual Caveats for Decentralized Authorization in the Cloud.* NDSS 2014.
- Biscuit. <https://www.biscuitsec.org/>
- Debenedetti et al. *AgentDojo: A Dynamic Environment to Evaluate Prompt Injection Attacks and Defenses for LLM Agents.* NeurIPS 2024 Datasets and Benchmarks.
- Debenedetti et al. *Defeating Prompt Injections by Design* (CaMeL). arXiv:2503.18813. SaTML 2026.
- UK NCSC. *Prompt injection is not SQL injection (it may be worse).* 2025. <https://www.ncsc.gov.uk/blog-post/prompt-injection-is-not-sql-injection>
- Simon Willison. *The Dual LLM pattern for building AI assistants that can resist prompt injection.* 2023. <https://simonwillison.net/2023/Apr/25/dual-llm-pattern/>
- OWASP. *LLM01: Prompt Injection.* <https://genai.owasp.org/llmrisk/llm01-prompt-injection/>
