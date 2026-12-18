// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): el vacío de cada carpeta dice lo suyo. Todas decían «No
// hay correos en {carpeta}… escribe tú el primero» con el sobre vacío y «Redactar»:
// Recibidos vacío es estar al día, no una carpeta triste; en Spam y la Papelera
// «Redactar» no pinta nada; y una búsqueda o un filtro sin resultados llevaban el
// mismo sobre que una carpeta vacía.
//
// Vigila: Recibidos con «Estás al día», el dibujo de «hecho» y «Redactar»; Spam y
// Papelera con su texto y sin «Redactar»; el resto como siempre; y la búsqueda con la
// lupa. Web: `vacio-por-carpeta.test.tsx`.
func TestElVacioDeCadaCarpeta(t *testing.T) {
	s := servicioConTodas()
	s.paginas, s.siguiente = map[string][]api.MailMessage{"": nil}, nil
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := traductor(t)
	r := test.WidgetRenderer(b.P.Bandeja).(*bandejaRenderer)
	redactar := func() bool { return textoDeAccion(r.vacio.Accion) == tr.T("nav.compose", nil) }

	if r.vacio.Titulo != tr.T("list.inboxEmptyTitle", nil) || r.vacio.Descripcion != tr.T("list.inboxEmptyDescription", nil) {
		t.Fatalf("Recibidos vacío dice %q", r.vacio.Titulo)
	}
	if r.marcaVacio.ilus != iconos.TodoHecho || !redactar() {
		t.Errorf("Recibidos vacío va sin el dibujo de «hecho» (%v) o sin «Redactar»", r.marcaVacio.ilus)
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-recibidos-al-dia")

	for _, c := range []struct {
		carpeta       Carpeta
		titulo, desc  string
		conRedactar   bool
		quiereDibujo  iconos.Ilustracion
		descripcionDe string
	}{
		{Carpeta{ID: "jk", Nombre: "Junk", Rol: "junk"}, tr.T("list.junkEmptyTitle", nil), tr.T("list.junkEmptyDescription", nil), false, iconos.VacioMail, "Spam"},
		{Carpeta{ID: "tr", Nombre: "Trash", Rol: "trash"}, tr.T("list.trashEmptyTitle", nil), tr.T("list.trashEmptyDescription", nil), false, iconos.VacioMail, "la Papelera"},
		{Carpeta{ID: "pr", Nombre: "Proyectos"}, "No hay correos en Proyectos", tr.T("list.emptyDescription", nil), true, iconos.VacioMail, "una carpeta propia"},
	} {
		b.ElegirCarpeta(c.carpeta)
		if r.vacio.Titulo != c.titulo || r.vacio.Descripcion != c.desc {
			t.Errorf("%s vacía dice %q · %q", c.descripcionDe, r.vacio.Titulo, r.vacio.Descripcion)
		}
		if redactar() != c.conRedactar || r.marcaVacio.ilus != c.quiereDibujo {
			t.Errorf("%s vacía: «Redactar» %v y dibujo %v", c.descripcionDe, redactar(), r.marcaVacio.ilus)
		}
	}

	// Buscar desde Recibidos no es estar al día: es no haber encontrado nada.
	b.ElegirCarpeta(Carpeta{ID: "in", Nombre: "INBOX", Rol: "inbox"})
	b.buscarYa("factura")
	if r.vacio.Titulo == tr.T("list.inboxEmptyTitle", nil) || r.marcaVacio.ilus != iconos.VacioBusqueda {
		t.Errorf("una búsqueda sin resultados dice %q con el dibujo %v", r.vacio.Titulo, r.marcaVacio.ilus)
	}
}
