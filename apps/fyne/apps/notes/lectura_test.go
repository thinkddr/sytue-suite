// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestElPieDeUnaImagen(t *testing.T) {
	pie := pieDe([]Adjunto{{ID: "x", Name: "IMG_2041.jpg"}})
	if pie("IMG_2041.jpg") != "" || pie("El plano del salón") != "El plano del salón" {
		t.Error("el nombre del fichero no es un pie; lo que alguien escribe, sí")
	}
	doc := func(conPie bool) *Maquetado {
		d := Leer(`<p><img src="x" alt="El plano del salón" width="200" height="100"></p>`)
		if conPie {
			d.Pie = pie
		}
		return Maquetar(d, 400, tema.Claro)
	}
	con, sin := doc(true), doc(false)
	if im := con.Lineas[0].Trozos[0].img; im.pie == nil || im.al <= im.foto.Height || im.foto.Width != 200 {
		t.Errorf("la imagen queda en %+v", im)
	}
	if con.Alto <= sin.Alto {
		t.Errorf("con pie mide %v y sin él %v", con.Alto, sin.Alto)
	}
	// Al escribir no se pinta: el pie se cambia en su menú.
	d := Leer(`<p>a</p>`)
	d.Pie, d.franjaCodigo = pie, true
	if c := d.ParaEditar(); c.Pie != nil || c.franjaCodigo {
		t.Error("la copia que se edita se lleva lo de leer")
	}
}

// TestLosBotonesDeLeer: cada imagen se pulsa para ampliarla —menos la que es un enlace— y cada
// bloque de código lleva su botón de copiar, con el foco donde estaba tras repintar.
func TestLosBotonesDeLeer(t *testing.T) {
	test.NewTempApp(t)
	foto := image.NewRGBA(image.Rect(0, 0, 40, 20))
	d := Leer(`<p><img src="x" alt="Plano" width="40" height="20"></p><p><a href="https://a.es/"><img src="y" alt="Enlazada"></a></p><pre>uno
dos</pre>`)
	d.Imagenes, d.franjaCodigo = func(string) image.Image { return foto }, true
	p := NuevaProsa(d)
	p.tr = trInterno(t)
	var ampliada, copiado string
	p.AlImagen = func(_ image.Image, alt string) { ampliada = alt }
	p.AlCopiarCodigo = func(s string) { copiado = s }
	r := test.WidgetRenderer(p)
	p.Resize(fyne.NewSize(400, 300))
	if len(p.botones.imagenes) != 1 || len(p.botones.copiar) != 1 {
		t.Fatalf("%d imágenes y %d bloques con botón", len(p.botones.imagenes), len(p.botones.copiar))
	}
	im, copiar := p.botones.imagenes[0], p.botones.copiar[0]
	if !slices.Contains(r.Objects(), fyne.CanvasObject(im)) || !strings.Contains(im.Rotulo, "Plano") {
		t.Errorf("la imagen no es un botón con su nombre: %q", im.Rotulo)
	}
	im.AlPulsar()
	copiar.AlPulsar()
	if ampliada != "Plano" || copiado != "uno\ndos" {
		t.Errorf("amplía %q y copia %q", ampliada, copiado)
	}
	p.Resize(fyne.NewSize(300, 300))
	if p.botones.imagenes[0] != im || p.botones.copiar[0] != copiar {
		t.Error("al repintar se rehacen, y el foco se pierde")
	}
}

// TestAmpliarUnaImagen: el diálogo la enseña ajustada, y pulsarla la pone a su tamaño real.
func TestAmpliarUnaImagen(t *testing.T) {
	c := &cajaVisor{natural: fyne.NewSize(2000, 1000), tope: 300}
	if got := c.AltoCon(nil, 1000); got != 300 {
		t.Errorf("no pasa del tope: %v", got)
	}
	if got := c.AltoCon(nil, 400); got != 200 {
		t.Errorf("se ajusta al ancho: %v", got)
	}
	if got := (&cajaVisor{natural: fyne.NewSize(50, 40), tope: 300}).AltoCon(nil, 1000); got != 40 {
		t.Errorf("una pequeña no se agranda: %v", got)
	}
}

func hojaDe(t *testing.T, html string) (*Pantalla, []string) {
	t.Helper()
	test.NewTempApp(t)
	p, _ := pantallaConServicio(t, nil, api.Note{ID: "n1", NotebookID: "c1", Kind: "text", Title: "Guía", Content: html})
	p.activo.Vista, p.lienzo.Seleccionada = VistaArbol, "n1"
	p.enganchar()
	p.sincronizar()
	return p, pintado(t, p)
}

// TestLaFranjaDeLaHoja: cuánto es, cuántas casillas van hechas y el índice, que se abre.
func TestLaFranjaDeLaHoja(t *testing.T) {
	html := `<h2>Antes</h2><p>uno dos tres</p><h3>Después</h3><div class="task-row"><input type="checkbox" checked>Pan</div><p>` + strings.Repeat("palabra ", 400) + `</p>`
	p, textos := hojaDe(t, html)
	todo := strings.Join(textos, "\n")
	for _, k := range []string{p.tr.T("note.readingTime", i18n.Vars{"count": 3}), p.tr.T("note.outline", nil) + " (2)", "1/1"} {
		if !strings.Contains(todo, k) {
			t.Errorf("la hoja no dice %q:\n%.300s", k, todo)
		}
	}
	veces := func() int { return strings.Count(strings.Join(pintado(t, p), "\n"), "Después") }
	cerrado := veces()
	p.alternarIndice("n1")
	p.sincronizar()
	if abierto := veces(); abierto != cerrado+1 {
		t.Errorf("«Después» sale %d veces con el índice abierto y %d cerrado", abierto, cerrado)
	}
	p.alternarIndice("n1")
	if p.lienzo.Indice != "" {
		t.Error("el índice no se cierra")
	}
}

func TestCasillasDelTexto(t *testing.T) {
	d := &Documento{Bloques: []Bloque{{Tipo: Tarea, Marcada: true}, {Tipo: Tarea}, {Tipo: Parrafo}}}
	if h, n := casillas(d); h != 1 || n != 2 {
		t.Errorf("%d de %d", h, n)
	}
}

// TestCambiarUnaImagenDelTexto: el tamaño es su `width`, sin el alto que la deformaría; el pie,
// su `alt`; y lo de antes, para deshacer, no cambia.
func TestCambiarUnaImagenDelTexto(t *testing.T) {
	d := Leer(`<p>a<img src="x" alt="IMG.jpg" width="900" height="400"></p>`)
	antes := d.copia()
	p := Pos{0, 1}
	d.cambiarImagen(p, "width", "480")
	d.cambiarImagen(p, "alt", "El salón")
	if as, ok := d.atributosDeImagen(p); !ok || attr(as, "width") != "480" || attr(as, "height") != "" || attr(as, "alt") != "El salón" {
		t.Errorf("queda %v", as)
	}
	if as, _ := antes.atributosDeImagen(p); attr(as, "width") != "900" || attr(as, "alt") != "IMG.jpg" {
		t.Errorf("la copia de deshacer ha cambiado: %v", as)
	}
	d.cambiarImagen(p, "width", "")
	if strings.Contains(d.HTML(), "width") {
		t.Errorf("«Tamaño original» deja %s", d.HTML())
	}
	if _, ok := d.atributosDeImagen(Pos{0, 0}); ok {
		t.Error("una letra no es una imagen")
	}
}

// TestElMenuDeUnaImagen: pulsarla en el editor ofrece los tamaños, el pie y quitarla.
func TestElMenuDeUnaImagen(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	ed := NuevoEditorNota(trInterno(t), Leer(`<p><img src="x" alt="IMG.jpg" width="240" height="60"></p>`), "")
	ed.NombreDeImagen = func(string) string { return "IMG.jpg" }
	w.SetContent(ed)
	w.Resize(fyne.NewSize(700, 500))
	q := fyne.NewPos(ed.zona.pxIzq()+20, PYZonaEd+20)
	if _, ok := ed.zona.imagenEn(q); !ok {
		t.Fatal("bajo el puntero no hay imagen")
	}
	if !ed.zona.tocarEspecial(q) {
		t.Fatal("pulsarla no abre nada")
	}
	tr := ed.tr.T
	quiero := []string{
		tr("editor.imageSmall", nil), tr("editor.imageMedium", nil), tr("editor.imageLarge", nil), tr("editor.imageOriginal", nil),
		tr("editor.imageCaption", nil) + "…", tr("editor.delete", nil),
	}
	if got := elementosDelMenu(w); !slices.Equal(got, quiero) {
		t.Fatalf("ofrece %q, quiero %q", got, quiero)
	}
	recorrerInterno(w.Canvas().Overlays().Top(), func(x fyne.CanvasObject) {
		e, ok := x.(*ui.ElementoMenu)
		if ok && e.Marcada != (e.Texto == quiero[0]) {
			t.Errorf("%q marcada: %v", e.Texto, e.Marcada)
		}
		if ok && e.Texto == quiero[1] {
			defer test.Tap(e)
		}
	})
	if html := ed.doc.HTML(); !strings.Contains(html, `width="480"`) || strings.Contains(html, "height") {
		t.Errorf("«Mediana» deja %s", html)
	}
	if ed.haySeleccion() {
		t.Error("deja la imagen seleccionada, y encima sale la barra de las letras")
	}
}

// TestElMenuDeUnaImagenConElTeclado: Mayús+← la elige e Intro abre sus opciones, sin partir el
// párrafo; con el cursor suelto, Intro sigue siendo Intro.
func TestElMenuDeUnaImagenConElTeclado(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	ed := NuevoEditorNota(trInterno(t), Leer(`<p>a<img src="x" alt="IMG.jpg" width="240"></p>`), "")
	ed.NombreDeImagen = func(string) string { return "IMG.jpg" }
	w.SetContent(ed)
	w.Resize(fyne.NewSize(700, 500))
	ed.cur, ed.ancla = Pos{0, 2}, Pos{0, 2}
	ed.shift = true
	ed.tecla(fyne.KeyLeft)
	ed.shift = false
	ed.tecla(fyne.KeyReturn)
	if got := elementosDelMenu(w); len(got) != 6 || len(ed.doc.Bloques) != 1 {
		t.Fatalf("ofrece %q y hay %d párrafos", got, len(ed.doc.Bloques))
	}
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
	ed.cur, ed.ancla = Pos{0, 1}, Pos{0, 1}
	ed.tecla(fyne.KeyReturn)
	if len(ed.doc.Bloques) != 2 {
		t.Errorf("con el cursor suelto Intro deja %d párrafos", len(ed.doc.Bloques))
	}
}
