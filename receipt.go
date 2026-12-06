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

package mandat

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Receipt is a signed proof of one decision. Receipts form a hash chain:
// editing, deleting, or reordering an entry is detectable. Parameters are
// not stored, only their digest, so the audit log does not keep a second
// copy of secrets that were passed to a tool.
type Receipt struct {
	Seq           int       `json:"seq"`
	Time          time.Time `json:"time"`
	Tool          string    `json:"tool"`
	ParamsSHA256  string    `json:"params_sha256"`
	Mandate       string    `json:"mandate"`
	Allowed       bool      `json:"allowed"`
	Reason        string    `json:"reason"`
	Tainted       bool      `json:"tainted"`
	HumanApproved bool      `json:"human_approved"`
	Prev          string    `json:"prev"`
	Sig           []byte    `json:"sig"`
}

func (r Receipt) hash() string {
	r.Sig = nil
	j, _ := json.Marshal(r)
	h := sha256.Sum256(j)
	return hex.EncodeToString(h[:])
}

func (g *Gateway) record(req Request, chain []*Mandate, d Decision) {
	r := Receipt{
		Seq:           len(g.log) + 1,
		Time:          g.Now().UTC().Truncate(time.Second),
		Tool:          req.Tool,
		ParamsSHA256:  paramsHash(req.Params),
		Allowed:       d.Allowed,
		Reason:        d.Reason,
		Tainted:       req.Session != nil && req.Session.Tainted,
		HumanApproved: d.HumanApproved,
		Prev:          g.prev,
	}
	if len(chain) > 0 {
		r.Mandate = chain[len(chain)-1].Body.ID
	}
	h := r.hash()
	r.Sig = ed25519.Sign(g.priv, []byte(h))
	g.log = append(g.log, r)
	g.prev = h
}

// VerifyReceipts checks the hash chain and the signatures of a log.
// When head is non-empty, the hash of the last receipt must equal it.
// That detects truncation. An empty log matches an empty head.
func VerifyReceipts(rs []Receipt, gatewayPub ed25519.PublicKey, head string) error {
	prev := ""
	for i, r := range rs {
		if r.Seq != i+1 {
			return fmt.Errorf("receipt %d: inconsistent sequence number", i+1)
		}
		if r.Prev != prev {
			return fmt.Errorf("receipt %d: chain broken", i+1)
		}
		h := r.hash()
		if !ed25519.Verify(gatewayPub, []byte(h), r.Sig) {
			return fmt.Errorf("receipt %d: invalid signature", i+1)
		}
		prev = h
	}
	if head != "" && prev != head {
		return fmt.Errorf("log truncated or anchor mismatch")
	}
	return nil
}
