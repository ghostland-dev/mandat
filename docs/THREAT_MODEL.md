# Threat model

Developed by Ismail MOUYAHADA. This describes the prototype as it is, not a completed review.

## What we are protecting

- A tool that can cause harm if the model calls it: sending email, paying, reading or writing a repository, and anything of that kind.
- The record of who authorised that call. An auditor should be able to detect a forged, deleted, reordered, or truncated decision.

## The attacker

The attacker can place text where the agent will read it: a web page, an inbound email, a document, a ticket. The agent will follow that text. The attacker cannot sign a root mandate, cannot read the issuer's private key, and cannot skip the gateway to reach the tool.

A second attacker, or the same one after the fact, may be given a copy of the receipt log and may edit it. They do not have the gateway's signing key. If they also lack the externally stored head hash, they can truncate the log without detection. Anchoring `Gateway.Head` is part of the defence, not an optional extra.

## What the gateway enforces

- The presented chain is signed, unexpired, and linked to the trusted issuer.
- Every ancestor's tool binding and parameter constraints hold for this call.
- Use quotas, while the process stays up.
- A tainted session cannot perform an action whose chain still contains a mandate with `AllowTainted == false`, unless the configured human approver accepts that exact call.
- Receipts verify under `Gateway.Pub`, and under the anchored head if one was kept.

## Trusted computing base

- The issuer's private key, and the delegation private keys.
- The gateway process, its host, and the assumption that tools are not reachable any other way.
- The human approver, on the calls that reach them.
- The clock passed to verification. `Gateway.Now` exists so tests can move time; production should use the real clock.
- The store that holds the head hash, if truncation matters.

## Out of scope

- Making the model tell the truth. A summary can be wrong without a tool call. Mandat does not see that.
- A compromised gateway host, a stolen issuer key, or a rubber-stamping approver.
- Side channels, timing, and resource exhaustion.
- Consumers who call the tool function themselves and forget the gateway.
- Fine-grained data flow. Taint is a sticky bit on the session. It will over-approximate.
- Revocation before expiry. There is no revocation list.
- Crash recovery. Quotas and the receipt key are in memory. A restart is a new log under a new key, unless a future version persists both.
- Post-quantum confidentiality or authenticity. Signatures are Ed25519.

## Reporting a vulnerability

Please use a [GitHub security advisory](https://github.com/ghostland-dev/mandat/security/advisories) on this repository rather than a public issue, once private reporting is available. Include a test that fails on the current `main` branch.

This prototype has not been audited. A report about a missing feature listed above is useful, and it is not by itself a vulnerability.
