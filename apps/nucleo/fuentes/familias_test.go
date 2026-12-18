// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"strings"
	"testing"

	"golang.org/x/image/font/sfnt"
)

// TestLaLetraDeLaInterfazTraeLosTresAlfabetos: la familia de la interfaz es IBM Plex
// Sans y cubre latín, griego y cirílico en sus seis caras. Es la razón de haberla
// elegido (ADR 0092): con la anterior, griego y búlgaro salían en la letra del sistema.
//
// VISTO EN ROJO apuntando Nombres a las caras de Figtree: «Ω» y «Ж» dan glifo 0.
func TestLaLetraDeLaInterfazTraeLosTresAlfabetos(t *testing.T) {
	if len(Nombres) != 6 || len(Documento) != 6 {
		t.Fatalf("cada familia son seis caras: %d y %d", len(Nombres), len(Documento))
	}
	for _, nombre := range Nombres {
		f, err := sfnt.Parse(Leer(nombre))
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if familia, _ := f.Name(nil, sfnt.NameIDFamily); !strings.HasPrefix(familia, "IBM Plex Sans") {
			t.Errorf("%s: la familia es %q y la interfaz es IBM Plex Sans", nombre, familia)
		}
		for _, r := range "ñçŁőßÆ€ΩλЖяђ" {
			if g, err := f.GlyphIndex(nil, r); err != nil || g == 0 {
				t.Errorf("%s no trae %q (U+%04X): %v", nombre, r, r, err)
			}
		}
	}
}

// TestLaLetraDeLosDocumentosSigueSiendoFigtree: lo ya escrito no se recompone. Si un día
// Documento apuntara a la familia de la interfaz, cada documento guardado cambiaría de
// saltos de línea y de página sin que nadie lo hubiera tocado.
func TestLaLetraDeLosDocumentosSigueSiendoFigtree(t *testing.T) {
	for _, nombre := range Documento {
		f, err := sfnt.Parse(Leer(nombre))
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if familia, _ := f.Name(nil, sfnt.NameIDFamily); !strings.HasPrefix(familia, "Figtree") {
			t.Errorf("%s: la familia es %q y los documentos van en Figtree", nombre, familia)
		}
	}
}

// TestLasLicenciasViajanConLasLetras: las dos familias son SIL OFL 1.1, y la licencia de
// cada una se distribuye con sus ficheros, sin tocar.
func TestLasLicenciasViajanConLasLetras(t *testing.T) {
	for fichero, titular := range map[string]string{
		"OFL-IBMPlexSans.txt": "IBM Corp",
		"OFL.txt":             "Figtree",
	} {
		texto := string(Leer(fichero))
		if !strings.Contains(strings.ToUpper(texto), "SIL OPEN FONT LICENSE VERSION 1.1") {
			t.Errorf("%s no es la SIL OFL 1.1", fichero)
		}
		if !strings.Contains(texto, titular) {
			t.Errorf("%s no nombra a su titular (%s)", fichero, titular)
		}
	}
}
