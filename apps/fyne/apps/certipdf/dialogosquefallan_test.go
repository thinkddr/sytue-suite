// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// escrito es lo que hay en los campos del diálogo, de arriba abajo.
func escrito(objs []fyne.CanvasObject) (r []string) {
	for _, o := range objs {
		if e, ok := o.(*ui.Entrada); ok {
			r = append(r, e.Texto())
		}
	}
	return r
}

// TestUnDialogoNoSeCierraSiFalla: proteger, organizar, firmar, comprimir… Si el motor dice
// que no, el diálogo sigue abierto con lo escrito y lo dice en el pie, se haya desplazado el
// cuerpo o no; y cerrarlo sigue siendo cosa de quien lo abrió.
func TestUnDialogoNoSeCierraSiFalla(t *testing.T) {
	const fallo = "No se ha podido aplicar el cambio."
	aplicar := func(objs []fyne.CanvasObject) func() { return botonesDe(objs)["Aplicar"].AlPulsar }
	accion := func(rotulo string) func([]fyne.CanvasObject) func() {
		return func(objs []fyne.CanvasObject) func() { return accionesDe(objs)[rotulo][0].AlPulsar }
	}
	casos := map[string]struct {
		dialogo Dialogo
		enviar  func([]fyne.CanvasObject) func()
	}{
		"organizar":            {DialogoOrganizar, aplicar},
		"cartera":              {DialogoCartera, aplicar},
		"capas":                {DialogoCapas, aplicar},
		"proteger":             {DialogoProteger, aplicar},
		"quitar los metadatos": {DialogoProteger, accion("Quitar los metadatos")},
		"comprimir":            {DialogoHerramientas, accion("Comprimir")},
		"recomponer":           {DialogoRecomponer, aplicar},
		"resumen":              {DialogoResumen, aplicar},
		"etiquetas":            {DialogoRotulos, aplicar},
		"transiciones":         {DialogoTransiciones, aplicar},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			p, listo, objetos := dialogoConMotor(t, &motorDeCapas{}, c.dialogo)
			// Al abrirse preguntan: uno, las capas que hay; el otro, si se puede reconocer texto y en
			// qué se va el tamaño.
			for range map[Dialogo]int{DialogoCapas: 1, DialogoHerramientas: 2}[c.dialogo] {
				esperarRed(t, listo)
			}
			for _, o := range objetos() {
				if e, ok := o.(*ui.Entrada); ok && e.Texto() == "" {
					e.PonerTexto("2")
				}
			}
			antes := escrito(objetos())
			c.enviar(objetos())()
			if p.dialogo.fallo != "" {
				t.Error("se dice que ha fallado antes de saberlo")
			}
			esperarRed(t, listo)
			if p.dialogo == nil {
				t.Fatal("ha fallado y el diálogo se ha cerrado")
			}
			if ahora := escrito(objetos()); !slices.Equal(ahora, antes) {
				t.Errorf("tras el fallo los campos dicen %q; decían %q", ahora, antes)
			}
			var pie []fyne.CanvasObject
			todos(p.dialogo.dlg.Pie, func(o fyne.CanvasObject) { pie = append(pie, o) })
			if !dice(pie, fallo) {
				t.Error("el pie no dice que ha fallado")
			}
			if p.Error != "" {
				t.Errorf("el fallo sale duplicado en la pantalla: %q", p.Error)
			}
			if b := botonesDe(pie)["Aplicar"]; b != nil && b.Inerte {
				t.Error("no se puede volver a intentar")
			}
			// Con el siguiente intento, el fallo de antes se va.
			c.enviar(objetos())()
			if p.dialogo.fallo != "" {
				t.Error("se está volviendo a intentar y sigue diciendo que falló")
			}
			esperarRed(t, listo)
		})
	}
}

// TestElDialogoSeCierraSoloSiSaleBien: decir que no a la pregunta de las firmas no es un
// fallo, y el diálogo se queda como estaba.
func TestElDialogoSeCierraSoloSiSaleBien(t *testing.T) {
	p, _, _ := dialogoDePrueba(t, DialogoProteger)
	a := p.dialogo
	p.Error = ""
	a.alAplicar(false)
	if p.dialogo != a || a.fallo != "" {
		t.Errorf("no aplicar sin que nada falle: abierto=%v, fallo=%q", p.dialogo == a, a.fallo)
	}
	a.alAplicar(true)
	if p.dialogo != nil {
		t.Error("ha salido bien y el diálogo sigue abierto")
	}
}
