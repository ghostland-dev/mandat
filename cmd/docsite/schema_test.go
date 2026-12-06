// Copyright 2026 Ismail MOUYAHADA
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ghostland-dev/mandat"
)

func TestSchemaExamplesDecode(t *testing.T) {
	root := moduleRoot(t)
	var mandate mandat.Mandate
	mustUnmarshal(t, filepath.Join(root, "schemas/mandate.example.json"), &mandate)
	if mandate.Body.Tool != "send_email" || mandate.Body.AllowTainted {
		t.Fatalf("mandate example: %+v", mandate.Body)
	}
	if len(mandate.Body.Constraints) != 1 || mandate.Body.Constraints[0].Param != "to" {
		t.Fatalf("constraint: %+v", mandate.Body.Constraints)
	}
	var receipt mandat.Receipt
	mustUnmarshal(t, filepath.Join(root, "schemas/receipt.example.json"), &receipt)
	if receipt.Tool != "send_email" || receipt.Allowed {
		t.Fatalf("receipt example: %+v", receipt)
	}
	page, err := schemasPage(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"send_email", "params_sha256", "allow_tainted", "data-tabs"} {
		if !contains(page, want) {
			t.Fatalf("schemas page missing %s", want)
		}
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func mustUnmarshal(t *testing.T, path string, dest any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, dest); err != nil {
		t.Fatal(err)
	}
}

func contains(s, part string) bool {
	return len(s) >= len(part) && (s == part || len(part) == 0 || indexOf(s, part) >= 0)
}

func indexOf(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}
