// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestArchivarOBorrarElCuadernoQueSeEscribe: archivar el cuaderno de la nota que se está
// escribiendo la guarda antes; borrarlo se la lleva, y no dice que no se ha podido guardar.
//
// VISTO EN ROJO: archivarlo no mandaba lo último que se había escrito y dejaba el editor abierto;
// borrarlo acababa en «No se ha podido guardar».
func TestArchivarOBorrarElCuadernoQueSeEscribe(t *testing.T) {
	for _, caso := range []struct {
		que, peticion string
		hacer         func(*Pantalla)
		guardar       bool
	}{
		{"archivar", "POST /notebooks/c1/archive", func(p *Pantalla) {
			c := p.activo
			for _, o := range p.accionesIzquierdaAjustes(&c) {
				if b, es := o.(*ui.Boton); es && b.Texto == p.tr.T("archive.archive", nil) {
					b.AlPulsar()
				}
			}
		}, true},
		{"borrar", "DELETE /notebooks/c1", func(p *Pantalla) { p.borrarCuaderno(p.activo) }, false},
	} {
		p, falso := pantallaConServicio(t, map[string]string{
			"GET /notebooks": `{"notebooks":[{"id":"c2","title":"Trabajo","layout":"list"}]}`,
			"PUT /notes/a":   `{"id":"a","notebook_id":"c1","kind":"text","content":"<p>hola y más</p>"}`,
		}, api.Note{ID: "a", NotebookID: "c1", Kind: "text", Content: "<p>hola</p>"})
		p.Yo = func() string { return "yo" }
		p.activo.Crudo.OwnerSub = "yo"
		n, _ := p.nota("a")
		p.abrirEditor(n)
		ed := p.edicion.editor
		ed.cur = ed.fin()
		ed.ancla = ed.cur
		ed.escribir(" y más")
		caso.hacer(p)
		esperar(t, func() bool { return slices.Contains(falso.rutas(), "GET /notebooks") && p.activo.ID != "c1" })
		if p.edicion != nil {
			t.Errorf("%s: el editor sigue abierto", caso.que)
		}
		guardado := slices.IndexFunc(falso.rutas(), func(r string) bool { return strings.HasSuffix(r, "/notes/a") })
		if hecho := slices.Index(falso.rutas(), caso.peticion); (guardado >= 0) != caso.guardar || guardado > hecho {
			t.Errorf("%s: lo escrito se guarda antes = %v; %v", caso.que, caso.guardar, falso.rutas())
		}
		for _, a := range p.avisos.Avisos() {
			if a.Titulo == p.tr.T("note.saveFailed", nil) {
				t.Errorf("%s: dice «%s»", caso.que, a.Titulo)
			}
		}
	}
}
