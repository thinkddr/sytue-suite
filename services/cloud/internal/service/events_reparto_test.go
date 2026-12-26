// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// Cada evento lo atiende uno y solo uno: el que no esté en ninguna lista se queda en el
// outbox para siempre, y el que esté en las dos se lo queda el que llegue antes.
func TestCadaEventoTieneQuienLoAtienda(t *testing.T) {
	def := regexp.MustCompile(`(?m)^\s*(?:const )?Event\w+\s*=\s*"(cloud\.[a-z_.]+)"`)
	var all []string
	for _, dir := range []string{".", "../store"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range def.FindAllSubmatch(src, -1) {
				all = append(all, string(m[1]))
			}
		}
	}
	got := slices.Concat(OrderEvents, noticeEvents)
	slices.Sort(all)
	slices.Sort(got)
	if !slices.Equal(got, all) {
		t.Errorf("con dueño:  %v\ndeclarados: %v", got, all)
	}
}
