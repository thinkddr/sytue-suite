// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

// Un espaciado negativo que se deshace letra a letra es el de una palabra normal: ni al
// copiarla, ni al buscarla, ni al editarla tiene huecos dentro.
func TestElEspaciadoNegativoNoParteLasPalabras(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"en un operador", "BT /F1 10 Tf -2 Tc 50 700 Td [(M) -200 (o) -200 (d) -200 (e) -200 (l)] TJ ET", "Model"},
		{"en varios", "BT /F1 10 Tf -2 Tc 50 700 Td (M) Tj 8.33 0 Td (o) Tj 5.56 0 Td (d) Tj 5.56 0 Td (e) Tj 5.56 0 Td (l) Tj ET", "Model"},
		{"más grande", "BT /F1 1 Tf -0.2 Tc 10 0 0 10 50 700 Tm (M) Tj 0.833 0 Td (o) Tj 0.556 0 Td (d) Tj 0.556 0 Td (e) Tj 0.556 0 Td (l) Tj ET", "Model"},
		{"dos palabras", "BT /F1 10 Tf -1 Tc 50 700 Td [(Dos) -700 (palabras)] TJ ET", "Dos palabras"},
		{"y en dos operadores", "BT /F1 10 Tf -1 Tc 50 700 Td (Dos) Tj 20.56 0 Td (palabras) Tj ET", "Dos palabras"},
		{"muy apretadas", "BT /F1 10 Tf -2 Tc 50 700 Td (Dos) Tj 18.5 0 Td (palabras) Tj ET", "Dos palabras"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "")
			if hay, err := d.TextoPlano(0); err != nil || strings.TrimSpace(hay) != c.quiero {
				t.Errorf("se copia %q (%v)", hay, err)
			}
			r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{c.quiero}, PalabraEntera: true})
			if err != nil || len(r.Coincidencias) != 1 || r.Coincidencias[0].Texto != c.quiero {
				t.Errorf("se encuentra %+v (%v)", r.Coincidencias, err)
			}
			if b := bloquesDe(t, d); len(b) != 1 || b[0].Texto != c.quiero {
				t.Errorf("se edita %+v", b)
			}
			a, err := d.AnalizarEdicion(0)
			if err != nil {
				t.Fatal(err)
			}
			var trozos []string
			for _, f := range a.Fragmentos {
				trozos = append(trozos, f.Texto)
			}
			if s := strings.Join(trozos, "|"); s != c.quiero && strings.Contains(s, " ") != strings.Contains(c.quiero, " ") {
				t.Errorf("se reemplaza en %q", trozos)
			}
		})
	}
}
