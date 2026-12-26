// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func (d *dialogoOrden) nombres() string {
	out := make([]string, len(d.filas))
	for i, f := range d.filas {
		out[i] = f.nombre
	}
	return strings.Join(out, ", ")
}

// Se mueve una fila con el teclado, el foco va con ella, y al aplicar cambia el orden en que
// se rellenan.
func TestElOrdenDeTabulacion(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	elegir(p, CampoNuevo)
	var d *dialogoOrden
	abrir := func() {
		p.abrirOrdenDeCampos()
		d = nuevoDialogoOrden(p.dialogo)
		p.dialogo.pintar = d.vista
		p.dialogo.rehacer()
	}
	abrir()
	antes := d.nombres()
	if !strings.HasPrefix(antes, "nombre, nif, ") || !strings.Contains(antes, "sexo · F") {
		t.Fatalf("van %s", antes)
	}
	if !p.dialogo.botonAplicar.Inerte {
		t.Error("deja aplicar sin cambiar nada")
	}
	nif := d.filas[1]
	w.Canvas().Focus(nif.subir)
	nif.subir.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !strings.HasPrefix(d.nombres(), "nif, nombre, ") || w.Canvas().Focused() != nif.bajar {
		t.Errorf("van %s, con el foco en %v", d.nombres(), w.Canvas().Focused())
	}
	test.Tap(nif.bajar)
	if d.nombres() != antes || w.Canvas().Focused() != nif.bajar {
		t.Errorf("van %s, con el foco en %v", d.nombres(), w.Canvas().Focused())
	}
	test.Tap(nif.subir)
	p.dialogo.enviar()
	orden := func() (out []string) {
		for _, c := range p.Contenido.camposPorPagina()[0] {
			out = append(out, c.x.Nombre)
		}
		return out
	}
	hasta(t, func() bool { return p.dialogo == nil && !p.Trabajando && orden()[0] != "nombre" })
	if p.Aviso != p.t("pdf.saved.fieldsOrdered") {
		t.Errorf("dice %q", p.Aviso)
	}
	if !slices.Equal(orden()[:3], []string{"nif", "nombre", "notas"}) {
		t.Errorf("quedan %v", orden())
	}
	abrir()
	if !strings.HasPrefix(d.nombres(), "nif, nombre, ") {
		t.Errorf("al volver, van %s", d.nombres())
	}
}

func TestElOrdenDeOtrasPaginas(t *testing.T) {
	p, _, _, _ := abrirElFormulario(t)
	elegir(p, CampoNuevo)
	p.abrirOrdenDeCampos()
	d := nuevoDialogoOrden(p.dialogo)
	d.verPagina(1)
	if d.nombres() != "nombre, observ" {
		t.Errorf("en la segunda están %s", d.nombres())
	}
	d.modo = 2
	if got := d.datos(); !slices.EqualFunc(got, []int{0, 1}, func(o motor.OrdenDePagina, n int) bool { return o.Pagina == n && o.Modo == "columnas" }) {
		t.Errorf("todas son %+v", got)
	}
	d.modo = 1
	d.paginas.entrada.PonerTexto("2")
	if got := d.datos(); len(got) != 1 || got[0].Pagina != 1 || got[0].Modo != "filas" {
		t.Errorf("la 2 es %+v", got)
	}
	d.paginas.entrada.PonerTexto("9")
	if got := d.datos(); len(got) != 0 {
		t.Errorf("la 9 es %+v", got)
	}
}
