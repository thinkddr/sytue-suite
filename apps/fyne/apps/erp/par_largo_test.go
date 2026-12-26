// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestUnValorLargoNoSaleDeLaFilaDelTelefono: en la lista del teléfono cada campo es un
// «Rótulo: valor» de una línea, y uno más ancho que la fila —un cliente con razón
// social de noventa letras— salía por la derecha cortado a media letra (auditoría del
// 2026-12-20, erp-lista-nombre-largo-telefono). El valor se recorta con «…» al ancho
// de la fila.
// VISTO EN ROJO (2026-12-20) sin recortar.
func TestUnValorLargoNoSaleDeLaFilaDelTelefono(t *testing.T) {
	l := NuevaLista(traductor(t))
	l.Modelo, l.Pagina, l.Fase = facturaArnes(), facturasArnes(), Exito
	l.Pagina.Etiquetas = map[string]string{
		"c1": "Suministros Industriales del Norte, Sociedad Limitada Unipersonal y Compañía de Distribución Comarcal",
	}
	const ancho = 358
	o, _ := l.filasMovil(tema.Claro, ancho)
	disponible := float32(ancho) - 2*FilaMovilPX
	vistos := 0
	for _, c := range o.(*fyne.Container).Objects {
		fc, es := c.(*fyne.Container)
		if !es {
			continue
		}
		f, es := fc.Layout.(*filaMovil)
		if !es {
			continue
		}
		for i, p := range f.campos {
			vistos++
			if fin := f.pos[i].X + p.ancho; fin > disponible+0.5 {
				t.Errorf("el campo %d de «%s» acaba en %v; la fila da %v", i, f.completo, fin, disponible)
			}
		}
	}
	if vistos == 0 {
		t.Fatal("no se ha mirado ningún campo")
	}
}
