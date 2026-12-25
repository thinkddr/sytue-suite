// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import "testing"

func TestElTamanoDeTextoDeWindowsEsUnaEscala(t *testing.T) {
	for v, quiero := range map[uint64]float32{100: 1, 125: 1.25, 225: 2.25, 0: 1, 99: 1, 226: 1, 1 << 40: 1} {
		if e := escalaDeTamano(v); e != quiero {
			t.Errorf("%d es %v y no %v", v, e, quiero)
		}
	}
	// Y lo que se usa no pasa del doble, por mucho que Windows deje.
	if e := acotarEscala(escalaDeTamano(225)); e != 2 {
		t.Errorf("la escala que se usa es %v", e)
	}
}

func TestSoloSeReleePorNuestrosAjustes(t *testing.T) {
	for _, c := range []struct {
		mensaje uint32
		w       uintptr
		quiero  bool
	}{
		{wmSettingChange, spiSetHighContrast, true},
		{wmSettingChange, spiSetClientAreaAnimation, true},
		{wmSettingChange, spiSetNonClientMetrics, true},
		{wmThemeChanged, 0, true},
		{wmSysColorChange, 0, true},
		{wmSettingChange, 0, false},      // las variables de entorno, por ejemplo
		{wmSettingChange, 0x0014, false}, // el fondo de pantalla
		{0x0218, spiSetHighContrast, false},
	} {
		if r := esAjusteNuestro(c.mensaje, c.w); r != c.quiero {
			t.Errorf("%#x/%#x da %v", c.mensaje, c.w, r)
		}
	}
}
