// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"path/filepath"
	"testing"

	"github.com/resoltico/pdfconcat/internal/oracle"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func TestMixedLegacyRoleMapsPreserveVersionedBindings(t *testing.T) {
	dir := t.TempDir()
	var items []map[string]string
	for _, fixture := range []struct {
		name, version, override, role, entries string
	}{
		{"legacy", "1.4", "", "P", "/P /Art"},
		{"later", "1.5", "", "P", "/P /Art"},
		{"alias", "1.4", "", "Custom", "/Custom /P /P /Art"},
		{"legacy", "1.4", "", "P", "/P /Art"},
		{"override", "1.4", "/Version /1.5", "P", "/P /Art"},
		{"later-role-name", "1.4", "", "Ruby", "/Ruby /P"},
	} {
		doc := pdffixture.Tagged(fixture.name)
		doc.Version = fixture.version
		doc.Objs[0] = bytes.Replace(doc.Objs[0], []byte("/Type /Catalog"), []byte("/Type /Catalog "+fixture.override), 1)
		doc.Objs[5] = bytes.Replace(doc.Objs[5], []byte("/Type /StructTreeRoot"), []byte("/Type /StructTreeRoot /RoleMap << "+fixture.entries+" >>"), 1)
		doc.Objs[6] = bytes.Replace(doc.Objs[6], []byte("/S /P"), []byte("/S /"+fixture.role), 1)
		filename := fixture.name + ".pdf"
		if err := doc.WriteFile(filepath.Join(dir, filename)); err != nil {
			t.Fatal(err)
		}
		items = append(items, map[string]string{"source": filename})
	}
	plan, err := json.Marshal(map[string]any{"version": 11, "items": items})
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "mixed.pdf")
	for _, operation := range []string{"check", "build"} {
		args := []string{operation, "--plan", "-", "--base-dir", dir}
		if operation == "build" {
			args = append(args, "-o", output)
		}
		result, exit, _ := invokeJSON(t, args, string(plan))
		if exit != 0 || result.Status != "ok" || result.Pages == nil || result.Pages.Total == nil || *result.Pages.Total != int64(len(items)) {
			t.Fatalf("%s: %d %+v", operation, exit, result)
		}
	}
	tools := oracle.RequireTools(t)
	if err := tools.Check(output); err != nil {
		t.Fatal(err)
	}
	serialized, err := oracle.QPDFJSON(tools, output)
	if err != nil {
		t.Fatal(err)
	}
	var dump struct {
		QPDF []jsontext.Value `json:"qpdf"`
	}
	if err := json.Unmarshal(serialized, &dump); err != nil || len(dump.QPDF) != 2 {
		t.Fatalf("qpdf sections: %v", err)
	}
	var objects map[string]struct {
		Value struct {
			Role string            `json:"/S"`
			Kind string            `json:"/Type"`
			Map  map[string]string `json:"/RoleMap"`
		} `json:"value"`
	}
	if err := json.Unmarshal(dump.QPDF[1], &objects); err != nil {
		t.Fatal(err)
	}
	actualRoles := map[string]int{}
	var actualMap map[string]string
	for _, object := range objects {
		value := object.Value
		switch value.Kind {
		case "/StructElem":
			actualRoles[value.Role]++
		case "/StructTreeRoot":
			actualMap = value.Map
		}
	}
	wantMap := map[string]string{"/PC2_P": "/Art", "/PC3_Custom": "/P", "/PC5_P": "/Art", "/PC6_Ruby": "/P"}
	wantRoles := map[string]int{"/Document": 1, "/Part": 6, "/P": 2, "/PC2_P": 1, "/PC3_Custom": 1, "/PC5_P": 1, "/PC6_Ruby": 1}
	if !maps.Equal(actualMap, wantMap) || !maps.Equal(actualRoles, wantRoles) {
		t.Fatalf("serialized role map %v and roles %v", actualMap, actualRoles)
	}
}
