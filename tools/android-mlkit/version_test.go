// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import "testing"

func TestOrdenDeGradle(t *testing.T) {
	for _, c := range [][2]string{
		{"1.0.0-beta5", "1.0.0"},
		{"1.0.0-beta4", "1.0.0-beta5"},
		{"1.0.0-alpha2", "1.0.0-beta1"},
		{"2.2.20", "2.4.0"},
		{"1.9.0", "1.10.0"},
		{"1.0", "9999.0-empty-to-avoid-conflict-with-guava"},
		{"32.0.0", "32.0.0-jre"},
		// Lo que el guion hacía también: milestone y rc entre beta y la final, y números
		// sin límite de tamaño.
		{"1.0-beta9", "1.0-m1"},
		{"1.0-M2", "1.0-rc1"},
		{"1.0-RC2", "1.0"},
		{"1.0", "1.0.1"},
		{"18446744073709551615", "18446744073709551616"},
		{"1.0-beta", "1.0-beta1"},
	} {
		menor, mayorVersion := c[0], c[1]
		if v := mayor(menor, mayorVersion); v != mayorVersion {
			t.Errorf("mayor(%q, %q) = %q", menor, mayorVersion, v)
		}
		if v := mayor(mayorVersion, menor); v != mayorVersion {
			t.Errorf("mayor(%q, %q) = %q", mayorVersion, menor, v)
		}
	}
	if comparar(trocear("1.0"), trocear("1.0.0")) != 0 {
		t.Fatal("1.0 y 1.0.0 deben ser la misma versión")
	}
	// Con dos iguales gana la primera, como `a if _trozos(a) >= _trozos(b) else b`.
	if v := mayor("1.0", "1.0.0"); v != "1.0" {
		t.Fatalf("mayor(1.0, 1.0.0) = %q", v)
	}
}
