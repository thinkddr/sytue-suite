// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestElTituloLargoAcabaEnPuntosSuspensivos: en el teléfono el título del documento
// tiene el hueco entre «Volver» y las acciones, y uno largo se cortaba a tijera
// («Resultados del trimes»), que parece el título entero. El `<input>` de
// `EditorHeader.tsx` lleva `text-ellipsis`: sin el foco acaba en «…».
func TestElTituloLargoAcabaEnPuntosSuspensivos(t *testing.T) {
	ctx := &Contexto{
		Tipo: Presentacion, Zoom: 100, Estado: Listo, Guardado: Limpio,
		Titulo: "Resultados del trimestre de otoño", AlRenombrar: func(string) {},
		T: func(k string, _ i18n.Vars) string { return k },
	}
	c := NuevaCabecera(ctx, func() {})
	c.Sincronizar()
	w := test.NewWindow(c)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, AltoCabeceraMovil))
	if r := c.titulo.Recortado(); !strings.HasSuffix(r, "…") || !strings.HasPrefix(ctx.Titulo, strings.TrimSuffix(r, "…")) {
		t.Errorf("a 390 el título enseña %q; tocaba el principio de %q con «…»", r, ctx.Titulo)
	}
	if c.titulo.Texto() != ctx.Titulo {
		t.Errorf("el valor del título es %q", c.titulo.Texto())
	}
}

// TestElTituloSinPermisoSeLeeEntero: quien solo puede leer un documento no lo renombra,
// pero el título es lo primero que lee. En `EditorHeader.tsx` el `<input>` es siempre
// `text-text`; aquí se apagaba como un control deshabilitado (2,2:1 sobre blanco) y en
// una presentación compartida parecía que no tenía título. Se lee entero y no se escribe.
//
// Visto en ROJO a mano el 2026-12-22: el texto salía en {170 178 180}.
func TestElTituloSinPermisoSeLeeEntero(t *testing.T) {
	ctx := &Contexto{
		Tipo: Presentacion, Zoom: 100, Estado: Listo, Guardado: Limpio, Titulo: "Resultados",
		T: func(k string, _ i18n.Vars) string { return k },
	}
	c := NuevaCabecera(ctx, func() {})
	c.Sincronizar()
	w := test.NewWindow(c)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, AltoCabecera))
	var tinta color.Color
	var andar func(o fyne.CanvasObject)
	andar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *canvas.Text:
			if x.Text == ctx.Titulo {
				tinta = x.Color
			}
		case *fyne.Container:
			for _, h := range x.Objects {
				andar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				andar(h)
			}
		}
	}
	andar(c.titulo)
	quiero := tema.Color("text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	if tinta == nil || !reflect.DeepEqual(color.NRGBAModel.Convert(tinta), color.NRGBAModel.Convert(quiero)) {
		t.Errorf("sin permiso para renombrar el título se pinta en %v y `text` es %v", tinta, quiero)
	}
	test.Type(c.titulo, "x")
	if c.titulo.Texto() != ctx.Titulo || ctx.Titulo != "Resultados" {
		t.Errorf("sin permiso se ha escrito en el título: %q", c.titulo.Texto())
	}
}
