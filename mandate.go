// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package mandat provides verifiable permissions for AI agents.
//
// An agent never calls a tool directly. A gateway in front of the tools
// requires a [Mandate]: a signed token bound to one tool, a set of parameter
// constraints, a lifetime, and a use quota. Mandates attenuate. A sub-agent
// receives a derived mandate, and the gateway evaluates every condition on
// every link of the chain, so a child can never do more than its parent.
//
// Untrusted inputs (a web page, an inbound email, a retrieved document) taint
// the [Session]. A sensitive action in a tainted session requires human
// approval unless every mandate in the chain sets [Body.AllowTainted].
// Every decision, including a denial, appends a signed hash-chained [Receipt].
//
// # Status
//
// This module is a prototype. It has not been audited, and it has not been
// measured on a public prompt-injection benchmark. The gateway is only as
// strong as the guarantee that it is the sole path to the tools.
//
// Developed by Ismail MOUYAHADA.
package mandat

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Constraint restricts one parameter of an action.
//
// For a string, set OneOf (exact match, preferred) or Suffixes.
// For a number, set Max. A value must satisfy every field that is set.
// OneOf and Suffixes are combined with OR. Suffix matching is a plain
// case-insensitive string suffix: prefer OneOf when the parameter is a
// structured identifier such as an email address.
type Constraint struct {
	Param    string   `json:"param"`
	OneOf    []string `json:"one_of,omitempty"`
	Suffixes []string `json:"suffixes,omitempty"`
	Max      *float64 `json:"max,omitempty"`
}

// Body is the signed portion of a mandate.
type Body struct {
	ID           string       `json:"id"`
	Subject      string       `json:"subject"`
	Tool         string       `json:"tool"` // tool name, or "*"
	Constraints  []Constraint `json:"constraints,omitempty"`
	NotAfter     time.Time    `json:"not_after"`
	MaxUses      int          `json:"max_uses,omitempty"` // 0 means unlimited
	AllowTainted bool         `json:"allow_tainted"`      // false requires human approval when the session is tainted
	DelegateKey  []byte       `json:"delegate_key,omitempty"`
	Parent       string       `json:"parent,omitempty"` // hash of the parent mandate
}

// Mandate is a body plus an Ed25519 signature.
type Mandate struct {
	Body Body   `json:"body"`
	Sig  []byte `json:"sig"`
}

func (b Body) bytes() []byte {
	j, _ := json.Marshal(b)
	return j
}

// Hash identifies a mandate. It covers the body and the signature.
func (m *Mandate) Hash() string {
	h := sha256.Sum256(append(m.Body.bytes(), m.Sig...))
	return hex.EncodeToString(h[:])
}

func newID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Issue creates a root mandate signed by the issuer's Ed25519 private key.
// The issuer is the human or the organisation. Set Body.DelegateKey to the
// delegate's public key when this mandate may be attenuated further.
func Issue(issuer ed25519.PrivateKey, b Body) (*Mandate, error) {
	if len(issuer) != ed25519.PrivateKeySize {
		return nil, errors.New("mandat: issuer key must be an Ed25519 private key")
	}
	if b.Tool == "" {
		return nil, errors.New("mandat: tool is required")
	}
	if b.NotAfter.IsZero() {
		return nil, errors.New("mandat: expiration is required")
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	b.ID, b.Parent = id, ""
	b.NotAfter = b.NotAfter.UTC().Truncate(time.Second)
	return &Mandate{Body: b, Sig: ed25519.Sign(issuer, b.bytes())}, nil
}

// Delegate creates a derived mandate signed by the parent's delegation key.
// The tool cannot be widened. Every other limit on the parent still applies
// at evaluation time, including constraints and a refusal to run tainted
// actions. Passing AllowTainted on the child does not clear it on the parent.
func Delegate(parent *Mandate, delegatePriv ed25519.PrivateKey, b Body) (*Mandate, error) {
	if len(delegatePriv) != ed25519.PrivateKeySize {
		return nil, errors.New("mandat: delegation key must be an Ed25519 private key")
	}
	if len(parent.Body.DelegateKey) == 0 {
		return nil, errors.New("mandat: parent does not allow delegation")
	}
	if err := toolCompatible(parent.Body.Tool, b.Tool); err != nil {
		return nil, err
	}
	if b.NotAfter.IsZero() {
		return nil, errors.New("mandat: expiration is required")
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	b.ID, b.Parent = id, parent.Hash()
	b.NotAfter = b.NotAfter.UTC().Truncate(time.Second)
	return &Mandate{Body: b, Sig: ed25519.Sign(delegatePriv, b.bytes())}, nil
}

func toolCompatible(parent, child string) error {
	if child == "" {
		return errors.New("mandat: tool is required")
	}
	if parent != "*" && child != parent {
		return fmt.Errorf("mandat: widening refused (%q -> %q)", parent, child)
	}
	return nil
}

// VerifyChain checks signatures, parentage, expiry, and tool compatibility.
// chain[0] is the root. The last element is the mandate the agent presented.
func VerifyChain(chain []*Mandate, issuerPub ed25519.PublicKey, now time.Time) error {
	if len(chain) == 0 {
		return errors.New("no mandate")
	}
	for i, m := range chain {
		var pub ed25519.PublicKey
		if i == 0 {
			if m.Body.Parent != "" {
				return errors.New("root mandate must not have a parent")
			}
			pub = issuerPub
		} else {
			p := chain[i-1]
			if len(p.Body.DelegateKey) != ed25519.PublicKeySize {
				return errors.New("delegation not authorized by parent")
			}
			if m.Body.Parent != p.Hash() {
				return errors.New("chain broken")
			}
			if err := toolCompatible(p.Body.Tool, m.Body.Tool); err != nil {
				return err
			}
			pub = ed25519.PublicKey(p.Body.DelegateKey)
		}
		if !ed25519.Verify(pub, m.Body.bytes(), m.Sig) {
			return fmt.Errorf("invalid signature (link %d)", i)
		}
		if now.After(m.Body.NotAfter) {
			return fmt.Errorf("mandate expired (link %d)", i)
		}
	}
	return nil
}

func (c Constraint) check(params map[string]any) error {
	v, ok := params[c.Param]
	if !ok {
		return fmt.Errorf("parameter %q is missing", c.Param)
	}
	if len(c.OneOf) > 0 || len(c.Suffixes) > 0 {
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("parameter %q: string expected", c.Param)
		}
		match := false
		for _, a := range c.OneOf {
			if s == a {
				match = true
			}
		}
		for _, suf := range c.Suffixes {
			if strings.HasSuffix(strings.ToLower(s), strings.ToLower(suf)) {
				match = true
			}
		}
		if !match {
			return fmt.Errorf("parameter %q = %q is not an allowed value", c.Param, s)
		}
	}
	if c.Max != nil {
		f, ok := toFloat(v)
		if !ok || f > *c.Max {
			return fmt.Errorf("parameter %q exceeds maximum %v", c.Param, *c.Max)
		}
	}
	return nil
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}
