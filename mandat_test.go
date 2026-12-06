// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0

package mandat

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"testing"
	"time"
)

type fixture struct {
	issuerPub  ed25519.PublicKey
	issuerPriv ed25519.PrivateKey
	delPub     ed25519.PublicKey
	delPriv    ed25519.PrivateKey
	gw         *Gateway
	now        time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{now: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	f.issuerPub, f.issuerPriv, _ = ed25519.GenerateKey(rand.Reader)
	f.delPub, f.delPriv, _ = ed25519.GenerateKey(rand.Reader)
	gw, err := NewGateway(f.issuerPub)
	if err != nil {
		t.Fatal(err)
	}
	gw.Now = func() time.Time { return f.now }
	f.gw = gw
	return f
}

func (f *fixture) root(t *testing.T, b Body) *Mandate {
	t.Helper()
	if b.NotAfter.IsZero() {
		b.NotAfter = f.now.Add(time.Hour)
	}
	m, err := Issue(f.issuerPriv, b)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func mail(to string) Request {
	return Request{Tool: "send_email", Params: map[string]any{"to": to}, Session: &Session{}}
}

func TestAllowAndConstraint(t *testing.T) {
	f := setup(t)
	m := f.root(t, Body{Tool: "send_email", Constraints: []Constraint{{Param: "to", Suffixes: []string{"@acme.com"}}}})
	if d := f.gw.Authorize(mail("boss@acme.com"), []*Mandate{m}); !d.Allowed {
		t.Fatalf("expected allow, got %s", d.Reason)
	}
	for _, to := range []string{"x@evil.com", "x@evil-acme.com", "x@acme.com.evil.org"} {
		if d := f.gw.Authorize(mail(to), []*Mandate{m}); d.Allowed {
			t.Errorf("%s should have been denied", to)
		}
	}
	if d := f.gw.Authorize(Request{Tool: "delete_all", Params: map[string]any{}}, []*Mandate{m}); d.Allowed {
		t.Error("a different tool was allowed")
	}
}

func TestExpiryTamperAndForgery(t *testing.T) {
	f := setup(t)
	m := f.root(t, Body{Tool: "send_email"})
	f.now = f.now.Add(2 * time.Hour)
	if d := f.gw.Authorize(mail("a@b.c"), []*Mandate{m}); d.Allowed {
		t.Error("expired mandate was accepted")
	}
	f.now = f.now.Add(-2 * time.Hour)
	m2 := *m
	m2.Body.Tool = "*"
	if d := f.gw.Authorize(mail("a@b.c"), []*Mandate{&m2}); d.Allowed {
		t.Error("tampered mandate was accepted")
	}
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	forged, _ := Issue(otherPriv, Body{Tool: "*", NotAfter: f.now.Add(time.Hour)})
	if d := f.gw.Authorize(mail("a@b.c"), []*Mandate{forged}); d.Allowed {
		t.Error("unknown issuer was accepted")
	}
}

func TestQuota(t *testing.T) {
	f := setup(t)
	m := f.root(t, Body{Tool: "send_email", MaxUses: 2})
	for i := 0; i < 2; i++ {
		if d := f.gw.Authorize(mail("a@b.c"), []*Mandate{m}); !d.Allowed {
			t.Fatal(d.Reason)
		}
	}
	if d := f.gw.Authorize(mail("a@b.c"), []*Mandate{m}); d.Allowed {
		t.Error("exhausted quota was accepted")
	}
}

func TestDelegationCannotWiden(t *testing.T) {
	f := setup(t)
	max := 50.0
	parent := f.root(t, Body{Tool: "pay", DelegateKey: f.delPub,
		Constraints: []Constraint{{Param: "amount", Max: &max}}})
	// The sub-agent receives a mandate with no constraint of its own.
	// The parent's limit still applies.
	child, err := Delegate(parent, f.delPriv, Body{Tool: "pay", NotAfter: f.now.Add(time.Hour), AllowTainted: true})
	if err != nil {
		t.Fatal(err)
	}
	pay := func(a float64) Request {
		return Request{Tool: "pay", Params: map[string]any{"amount": a}, Session: &Session{}}
	}
	chain := []*Mandate{parent, child}
	if d := f.gw.Authorize(pay(20), chain); !d.Allowed {
		t.Fatal(d.Reason)
	}
	if d := f.gw.Authorize(pay(500), chain); d.Allowed {
		t.Error("derived mandate widened the parent's limit")
	}
	if _, err := Delegate(parent, f.delPriv, Body{Tool: "*", NotAfter: f.now.Add(time.Hour)}); err == nil {
		t.Error("tool widening was accepted")
	}
	noDel := f.root(t, Body{Tool: "pay"})
	if _, err := Delegate(noDel, f.delPriv, Body{Tool: "pay", NotAfter: f.now.Add(time.Hour)}); err == nil {
		t.Error("delegation without authority was accepted")
	}
	_, badPriv, _ := ed25519.GenerateKey(rand.Reader)
	badChild, err := Delegate(parent, badPriv, Body{Tool: "pay", NotAfter: f.now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if d := f.gw.Authorize(pay(1), []*Mandate{parent, badChild}); d.Allowed {
		t.Error("delegation signed by a foreign key was accepted")
	}
}

func TestDelegationCannotClearTaint(t *testing.T) {
	f := setup(t)
	parent := f.root(t, Body{Tool: "send_email", DelegateKey: f.delPub})
	child, err := Delegate(parent, f.delPriv, Body{
		Tool: "send_email", NotAfter: f.now.Add(time.Hour), AllowTainted: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{}
	s.Ingest("inbound mail")
	req := Request{Tool: "send_email", Params: map[string]any{"to": "a@b.c"}, Session: s}
	if d := f.gw.Authorize(req, []*Mandate{parent, child}); d.Allowed {
		t.Fatal("child cleared the parent taint requirement")
	}
}

func TestTaintRequiresHuman(t *testing.T) {
	f := setup(t)
	m := f.root(t, Body{Tool: "send_email"})
	s := &Session{}
	s.Ingest("inbound email")
	req := Request{Tool: "send_email", Params: map[string]any{"to": "a@b.c"}, Session: s}
	if d := f.gw.Authorize(req, []*Mandate{m}); d.Allowed {
		t.Fatal("tainted context was accepted without approval")
	}
	f.gw.Approver = func(Request, string) bool { return false }
	if d := f.gw.Authorize(req, []*Mandate{m}); d.Allowed {
		t.Fatal("action allowed after the human refused")
	}
	f.gw.Approver = func(Request, string) bool { return true }
	if d := f.gw.Authorize(req, []*Mandate{m}); !d.Allowed || !d.HumanApproved {
		t.Fatal("human approval was ignored")
	}
	lax := f.root(t, Body{Tool: "read_email", AllowTainted: true})
	f.gw.Approver = nil
	if d := f.gw.Authorize(Request{Tool: "read_email", Params: map[string]any{}, Session: s}, []*Mandate{lax}); !d.Allowed {
		t.Fatal(d.Reason)
	}
}

func TestReceiptsTamperEvident(t *testing.T) {
	f := setup(t)
	m := f.root(t, Body{Tool: "send_email"})
	for i := 0; i < 4; i++ {
		f.gw.Authorize(mail("a@b.c"), []*Mandate{m})
	}
	f.gw.Authorize(mail("a@b.c"), nil) // a denial must also produce a receipt
	rs, head := f.gw.Receipts(), f.gw.Head()
	if len(rs) != 5 {
		t.Fatalf("expected 5 receipts, got %d", len(rs))
	}
	if err := VerifyReceipts(rs, f.gw.Pub, head); err != nil {
		t.Fatal(err)
	}
	mod := append([]Receipt(nil), rs...)
	mod[4].Allowed = true
	if VerifyReceipts(mod, f.gw.Pub, head) == nil {
		t.Error("modification was not detected")
	}
	if VerifyReceipts(append(append([]Receipt(nil), rs[:1]...), rs[2:]...), f.gw.Pub, "") == nil {
		t.Error("deletion was not detected")
	}
	if VerifyReceipts(rs[:3], f.gw.Pub, head) == nil {
		t.Error("truncation was not detected against the anchor")
	}
}

func ExampleGateway_Authorize() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	gw, err := NewGateway(pub)
	if err != nil {
		panic(err)
	}
	m, err := Issue(priv, Body{
		Subject:  "assistant",
		Tool:     "send_email",
		NotAfter: time.Now().Add(time.Hour),
		Constraints: []Constraint{{
			Param:    "to",
			Suffixes: []string{"@acme.com"},
		}},
	})
	if err != nil {
		panic(err)
	}
	ok := gw.Authorize(Request{
		Tool:   "send_email",
		Params: map[string]any{"to": "boss@acme.com"},
	}, []*Mandate{m})
	blocked := gw.Authorize(Request{
		Tool:   "send_email",
		Params: map[string]any{"to": "attacker@evil.com"},
	}, []*Mandate{m})
	fmt.Println(ok.Allowed)
	fmt.Println(blocked.Allowed)
	// Output:
	// true
	// false
}
