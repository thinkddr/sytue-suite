// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestElContadorLlevaCifrasTabulares es el `tabular-nums` de `<Badge count>`: medido en
// Chromium a raíz de 16px (2026-10-03; con IBM Plex Sans desde el 2026-12-06), «3» mide 18
// (el suelo de `min-w-[18px]`), «12» 22,406 y «99+» 29,609: 7,203 por carácter más los 8 de
// `px-1`. En Plex las cifras ya son tabulares, así que `tnum` no cambia el ancho; la
// propiedad se queda porque es lo que pide la web y vale para cualquier fuente.
func TestElContadorLlevaCifrasTabulares(t *testing.T) {
	for _, c := range []struct {
		texto string
		web   float32
	}{{"3", 18}, {"12", 22.406}, {"99+", 29.609}} {
		if got := MedidaContador(c.texto).Width; got < c.web-0.05 || got > c.web+0.05 {
			t.Errorf("el contador «%s» mide %v de ancho y la web %v", c.texto, got, c.web)
		}
	}
}

// TestLasCifrasTabularesSonLasDeLaFuente: el `tnum` de la fuente, no el ancho del dígito
// más ancho (lo que hacía Calendar): «11:11» y «08:00» miden lo mismo, y cada cifra lo que
// la fuente dice, que en IBM Plex Sans SemiBold a 12px son 7,203 en Chromium (0,6 em;
// medido el 2026-12-06).
func TestLasCifrasTabularesSonLasDeLaFuente(t *testing.T) {
	if a, b := MedirTabular("11:11", tema.TextoSM, Normal), MedirTabular("08:00", tema.TextoSM, Normal); a != b {
		t.Errorf("«11:11» mide %v y «08:00» %v con `tabular-nums`", a, b)
	}
	if got := MedirTabular("0", tema.TextoXS, SemiNegrita); got < 7.173 || got > 7.233 {
		t.Errorf("la cifra tabular mide %v y Chromium 7,203", got)
	}
}

// TestElPomoDelConmutadorLlevaSuSombra compara con Chromium a raíz de 16px
// (×2; re-medido el 2026-12-06 con los fondos neutros, sobre las declaraciones
// del carril y del pomo de Form.tsx): bajo el pomo apagado el carril
// `bg-subtle`, #eceeef, se oscurece a #e7e9ea con `shadow-xs`. Sin sombra, la
// fila conserva el color del carril, a cinco niveles de ahí.
//
// La sombra no ha cambiado —`0 1px 2px rgba(14, 26, 20, .04)`—, y en esa fila
// llega con algo más de media cobertura: son los mismos cinco niveles que
// oscurecía el carril petróleo (#e8efef a #e3eaea, medido el 2026-10-04).
func TestElPomoDelConmutadorLlevaSuSombra(t *testing.T) {
	tema.Elegir("claro")
	t.Cleanup(func() { tema.Elegir("") })
	c := NuevoConmutador("", nil)
	img := colocado(t, c, fyne.NewSize(AnchoCarril, AltoCarril), 6)
	x := int((6 + MargenPomo + LadoPomo/2) * escala)
	y := int((6+MargenPomo+LadoPomo)*escala) + 1
	got, quiero := px(img, x, y), hex(0xe7e9ea)
	if !cerca(got, quiero) {
		t.Errorf("bajo el pomo el carril es %v; Chromium pinta %v con shadow-xs", got, quiero)
	}
}
