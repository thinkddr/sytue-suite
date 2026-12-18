// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// TestLaRevocacionEnLineaSeEnciendeEnAjustes (ADR 0093): el apartado de la revocación en
// línea solo sale con su ajuste; la casilla enseña lo guardado sin «cambiarlo» al
// pintarse, y marcarla lo guarda. Con el apartado, el de las anclas deja de decir que no
// se consulta; y el panel «Firmas» dice, antes de verificar, si se preguntará en línea.
func TestLaRevocacionEnLineaSeEnciendeEnAjustes(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	p.Idioma = "es"
	if p.AjustesLocales() != nil {
		t.Fatal("la edición conectada no tiene Ajustes de CertiPDF")
	}
	p.Anclas = &AjusteAnclas{Carpeta: func() string { return "/a" }, Cuantos: func() int { return 0 }, Elegir: func(func()) {}}
	ajustes := func() (casillas []*widget.Check, etiquetas []string) {
		fyne.DoAndWait(func() {
			todos(p.AjustesLocales(), func(o fyne.CanvasObject) {
				switch x := o.(type) {
				case *widget.Check:
					casillas = append(casillas, x)
				case *widget.Label:
					etiquetas = append(etiquetas, x.Text)
				}
			})
		})
		return casillas, etiquetas
	}
	// Sin el ajuste (otra edición que monte solo las anclas): ni casilla, y la nota de siempre.
	casillas, etiquetas := ajustes()
	if len(casillas) != 0 || !slices.Contains(etiquetas, p.propio("revocacion")) {
		t.Fatalf("sin ajuste de revocación: %d casillas, %q", len(casillas), etiquetas)
	}

	encendida, puestas := true, 0
	p.Revocacion = &AjusteRevocacion{Leer: func() bool { return encendida }, Poner: func(si bool) { encendida = si; puestas++ }}
	casillas, etiquetas = ajustes()
	if len(casillas) != 1 || casillas[0].Text != "Comprobar en línea si el certificado está revocado" || !casillas[0].Checked {
		t.Fatalf("la casilla no enseña lo guardado: %d casillas", len(casillas))
	}
	if puestas != 0 {
		t.Fatal("pintar la casilla guardó el ajuste: eso no es un cambio de la persona")
	}
	if slices.Contains(etiquetas, p.propio("revocacion")) || !slices.Contains(etiquetas, p.propio("revocaAyuda")) {
		t.Fatalf("con la casilla, los Ajustes siguen diciendo que no se consulta: %q", etiquetas)
	}
	fyne.DoAndWait(func() { casillas[0].SetChecked(false) })
	if encendida || puestas != 1 {
		t.Fatalf("desmarcar no lo guardó: encendida=%v puestas=%d", encendida, puestas)
	}

	// El panel «Firmas», antes de verificar.
	l := &PanelLateral{pant: p, t: p.tv, c: &Contenido{}}
	f := &panelFirmas{l: l, vista: container.NewVBox()}
	nota := func() (texto string) {
		fyne.DoAndWait(func() { texto = textoDe(container.NewVBox(f.anclasLocales(true)...)) })
		return texto
	}
	if texto := nota(); !strings.Contains(texto, p.propio("revocacion")) || strings.Contains(texto, p.propio("revocaActiva")) {
		t.Fatalf("apagada, el panel dice: %q", texto)
	}
	encendida = true
	if texto := nota(); !strings.Contains(texto, p.propio("revocaActiva")) || strings.Contains(texto, p.propio("revocacion")) {
		t.Fatalf("encendida, el panel dice: %q", texto)
	}
}
