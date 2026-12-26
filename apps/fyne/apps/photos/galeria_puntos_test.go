// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestElGrupoDiceCuantasSoloSiSeSabe: el último grupo puede seguir en la página que falta,
// y el primero empezar a mitad si se ha saltado a un día.
func TestElGrupoDiceCuantasSoloSiSeSabe(t *testing.T) {
	a, _ := appViva(t, 1)
	dia := func(s string) api.Photo {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return api.Photo{ID: s, TakenAt: d, TakenFromEXIF: true}
	}
	fotos := []api.Photo{dia("2026-07-10"), dia("2026-07-02"), dia("2026-06-30"), dia("2026-05-01")}
	cuantas := func(por, desde string, fin bool) []int {
		a.g.desde, a.g.fin = desde, fin
		a.guardarComoSeVe(func(c *ComoSeVe) { c.Agrupar = por })
		grupos := Agrupar(fotos, por, a.v.T)
		a.contarGrupos(grupos)
		out := make([]int, len(grupos))
		for i, g := range grupos {
			out[i] = g.Cuantas
		}
		return out
	}
	for _, c := range []struct {
		por, desde string
		fin        bool
		quiero     []int
	}{
		{AgruparMes, "", true, []int{2, 1, 1}},
		{AgruparMes, "", false, []int{2, 1, 0}},
		{AgruparMes, "2026-07-31", true, []int{2, 1, 1}},
		{AgruparMes, "2026-07-10", true, []int{0, 1, 1}},
		{AgruparDia, "2026-07-10", true, []int{1, 1, 1, 1}},
		{AgruparAnyo, "2026-12-31", true, []int{4}},
		{AgruparAnyo, "2026-07-31", true, []int{0}},
	} {
		if got := cuantas(c.por, c.desde, c.fin); !slices.Equal(got, c.quiero) {
			t.Errorf("por %q desde %q fin=%v: %v, quiero %v", c.por, c.desde, c.fin, got, c.quiero)
		}
	}
	g := GrupoMes{Titulo: "julio de 2026", Cuantas: 42, Aproximadas: 3}
	quiero := a.v.T.T("gallery.photoCount", i18n.Vars{"count": 42}) + " · " + a.v.T.T("gallery.approxCount", i18n.Vars{"count": 3})
	if !seLee(cabeceraMes(a.v, g, Galeria{}), quiero) {
		t.Errorf("la cabecera no dice %q", quiero)
	}
}

// TestFavoritasVaciaLlevaAFotos: ahí es donde se marcan.
func TestFavoritasVaciaLlevaAFotos(t *testing.T) {
	a, _ := appDePrueba(t, &servicioFalso{porPagina: 10})
	a.Arrancar()
	a.Ir(RutaFavoritas)
	fyne.DoAndWait(func() {})
	v, d := a.datosGaleria()
	b := buscarObjeto(PantallaGaleria(v, d), func(o fyne.CanvasObject) bool {
		b, ok := o.(*ui.Boton)
		return ok && b.Texto == a.v.Traduce("favorites.browse")
	})
	if b == nil {
		// El vacío es un widget: su acción se mira en él.
		var accion fyne.CanvasObject
		recorrer(PantallaGaleria(v, d), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if x, ok := o.(*ui.Boton); ok && x.Texto == a.v.Traduce("favorites.browse") {
				accion = x
			}
		})
		if b = accion; b == nil {
			t.Fatal("no ofrece ir a Fotos")
		}
	}
	b.(*ui.Boton).AlPulsar()
	if a.ruta != RutaFotos {
		t.Errorf("lleva a %v", a.ruta)
	}
}

// TestLasBusquedasRecientes: se apuntan al confirmarlas o al abrir una foto, salen al
// enfocar el buscador vacío y se pueden borrar.
func TestLasBusquedasRecientes(t *testing.T) {
	a, w := appDePrueba(t, &servicioFalso{fotos: fotosDelServicio(4), porPagina: 10})
	a.Arrancar()
	tecla := func(k fyne.KeyName) {
		fyne.DoAndWait(func() { w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k}) })
	}
	fyne.DoAndWait(func() { w.Canvas().Focus(a.buscador) })
	if a.recientes.Abiertas() {
		t.Fatal("sin ninguna no se abre nada")
	}
	a.buscador.PonerTexto("playa")
	tecla(fyne.KeyReturn)
	a.buscador.PonerTexto(fotosDelServicio(1)[0].Name)
	fyne.DoAndWait(func() {})
	if len(a.g.fotos) == 0 {
		t.Fatal("la búsqueda no encuentra nada")
	}
	a.abrirDeLinea(a.g.fotos[0])
	a.cerrarVisor()
	quiero := []string{a.buscador.Texto(), "playa"}
	if got := a.listaPersonal(claveBusquedas); !slices.Equal(got, quiero) {
		t.Fatalf("se guardan %q, quiero %q", got, quiero)
	}

	fyne.DoAndWait(func() { w.Canvas().Focus(a.buscador); a.buscador.PonerTexto("") })
	esperar(t, "no salen las recientes", a.recientes.Abiertas)
	if !seLee(&a.recientes, a.v.Traduce("gallery.recentSearches")) {
		t.Error("la lista no dice qué es")
	}
	// La primera flecha señala la última búsqueda, no el título.
	tecla(fyne.KeyDown)
	tecla(fyne.KeyDown)
	tecla(fyne.KeyReturn)
	if a.g.texto != "playa" || a.recientes.Abiertas() {
		t.Errorf("busca %q", a.g.texto)
	}
	fyne.DoAndWait(func() { a.buscador.PonerTexto("") })
	esperar(t, "no vuelven a salir", a.recientes.Abiertas)
	tecla(fyne.KeyEscape)
	if a.recientes.Abiertas() || a.g.texto != "" {
		t.Error("Escape no la cierra")
	}
	fyne.DoAndWait(func() { w.Canvas().Unfocus(); w.Canvas().Focus(a.buscador) })
	esperar(t, "al volver al campo no salen", a.recientes.Abiertas)
	tecla(fyne.KeyUp) // desde ninguna, la de abajo: «Borrar las recientes»
	tecla(fyne.KeyReturn)
	if len(a.listaPersonal(claveBusquedas)) != 0 || a.buscador.Texto() != "" {
		t.Errorf("quedan %q y el campo dice %q", a.listaPersonal(claveBusquedas), a.buscador.Texto())
	}
}

// TestEtiquetarVarias: se suman a las que hay, la que no puede con una más se queda marcada
// y «Deshacer» quita solo lo que se puso.
func TestEtiquetarVarias(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(s.fotos)
	llena := make([]string, maxEtiquetas)
	for i := range llena {
		llena[i] = strings.Repeat("x", i+1)
	}
	s.fotos[0].Tags, s.fotos[1].Tags, s.fotos[2].Tags = []string{"Mar"}, nil, llena
	s.fotos[1].Description = "Una cala"
	if got := etiquetasEscritas(" #mar, , verano,MAR "); !slices.Equal(got, []string{"mar", "verano"}) {
		t.Fatalf("se leen %q", got)
	}
	marcar(a, ids[0], ids[1], ids[2])
	if l := a.loteDeGaleria(a.lineaMezclada()); l.AlEtiquetar == nil {
		t.Fatal("la barra no lo ofrece")
	}
	a.etiquetar(a.seleccionadas(), []string{"mar", "verano"})
	fyne.DoAndWait(func() {})
	if !slices.Equal(s.fotos[0].Tags, []string{"Mar", "verano"}) || !slices.Equal(s.fotos[1].Tags, []string{"mar", "verano"}) ||
		s.fotos[1].Description != "Una cala" || len(s.fotos[2].Tags) != maxEtiquetas {
		t.Fatalf("quedan %q %q %d", s.fotos[0].Tags, s.fotos[1].Tags, len(s.fotos[2].Tags))
	}
	if got := idsDe(a.marcadas()); !slices.Equal(got, []string{ids[2]}) {
		t.Errorf("siguen marcadas %v", got)
	}
	if av := ultimoAviso(a); av.Titulo != a.v.T.T("viewer.tagLimit", i18n.Vars{"count": maxEtiquetas}) {
		t.Errorf("lo último que dice es %q", av.Titulo)
	}
	if !slices.Equal(a.g.fotos[0].Tags, []string{"Mar", "verano"}) {
		t.Errorf("la lista no lo sabe: %q", a.g.fotos[0].Tags)
	}
	s.mu.Lock()
	s.fotos[0].Tags = append(s.fotos[0].Tags, "de otra persona")
	s.mu.Unlock()
	deshacerUltimo(t, a)
	if !slices.Equal(s.fotos[0].Tags, []string{"Mar", "de otra persona"}) || len(s.fotos[1].Tags) != 0 {
		t.Errorf("deshacer deja %q y %q", s.fotos[0].Tags, s.fotos[1].Tags)
	}
	// Si no contesta, se dice y sigue marcada.
	s.niega["PUT "+ids[3]] = true
	a.salirDeSeleccion()
	marcar(a, ids[3])
	a.etiquetar(a.seleccionadas(), []string{"mar"})
	fyne.DoAndWait(func() {})
	if got := idsDe(a.marcadas()); !slices.Equal(got, []string{ids[3]}) || ultimoAviso(a).Titulo != a.v.T.T("gallery.batchFailed", i18n.Vars{"count": 1}) {
		t.Errorf("si falla dice %q y quedan %v", ultimoAviso(a).Titulo, got)
	}
}

// TestCompararVariasEnUnAlbum: de dos a diez, diciendo por cuál va; las que sobran salen
// del álbum y «Deshacer» las devuelve a su sitio.
func TestCompararVariasEnUnAlbum(t *testing.T) {
	a, s := appViva(t, 12)
	ids := idsDe(s.fotos)
	abrirAlbum(t, a, s, "m1", ids...)
	marcar(a, ids[1:4]...)
	vale := func() bool {
		for _, e := range masAcciones(a.v, a.loteDelAlbum()) {
			if x, ok := e.(*ui.ElementoMenu); ok && x.Texto == a.v.Traduce("gallery.compare") {
				return !x.Inerte
			}
		}
		t.Fatal("el álbum no ofrece comparar")
		return false
	}
	if !vale() {
		t.Error("con tres no se puede")
	}
	a.seleccionarTodo()
	if vale() {
		t.Error("con doce se puede")
	}
	a.salirDeSeleccion()
	marcar(a, ids[1:4]...)
	c := a.comparar(a.seleccionadas(), func(_ api.Photo, sobran []api.Photo) { a.tirarDelServidor(idsDe(sobran), nil) })
	if quiero := a.v.T.T("compare.progress", i18n.Vars{"index": 1, "total": 2}); c.progreso.Texto != quiero {
		t.Errorf("dice %q, quiero %q", c.progreso.Texto, quiero)
	}
	c.quedarse(c.duelo[0])
	if quiero := a.v.T.T("compare.progress", i18n.Vars{"index": 2, "total": 2}); c.progreso.Texto != quiero {
		t.Errorf("dice %q, quiero %q", c.progreso.Texto, quiero)
	}
	c.quedarse(c.duelo[0])
	fyne.DoAndWait(func() {})
	if got := idsDe(a.uno.fotos); slices.Contains(got, ids[2]) || slices.Contains(got, ids[3]) || !slices.Contains(got, ids[1]) {
		t.Fatalf("en el álbum quedan %v", got)
	}
	deshacerUltimo(t, a)
	if got := idsDe(a.uno.fotos); !slices.Equal(got, ids) {
		t.Errorf("deshacer deja %v", got)
	}
}
