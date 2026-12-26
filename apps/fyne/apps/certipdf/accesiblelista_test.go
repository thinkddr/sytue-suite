// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// arbol son elementos escritos con su profundidad en sangrías: «Document/ P uno/  Link dos».
func arbol(lineas string) *motor.InformeDeAccesibilidad {
	inf := &motor.InformeDeAccesibilidad{Etiquetado: true, Idioma: "es", Titulo: "Largo"}
	for i, l := range strings.Split(lineas, "/") {
		tipo, texto, _ := strings.Cut(strings.TrimLeft(l, " "), " ")
		inf.Elementos = append(inf.Elementos, elementoAccesible{
			ID: fmt.Sprint("e", i), Tipo: tipo, Texto: texto, Prof: len(l) - len(strings.TrimLeft(l, " ")), Caja: Rect{60, 700, 200, 720},
		})
	}
	return inf
}

func TestAdondeVaAlSubirYBajar(t *testing.T) {
	const doc = "Document/ P a/ L/  LI b/  LI c/ Sect/  P d/  P e/ Table/  TR/   TH f/   TD g/  TR h/ P i"
	for _, c := range []struct {
		inf     *motor.InformeDeAccesibilidad
		i, hace int
		quiero  string
	}{
		{arbol(doc), 1, -1, "-"},           // el primero
		{arbol(doc), 1, 1, "detras 2 4"},   // pasa la lista entera
		{arbol(doc), 2, -1, "delante 1 1"}, // la lista, con lo suyo
		{arbol(doc), 4, -1, "delante 3 3"}, // dentro de su lista
		{arbol(doc), 4, 1, "-"},            // y no sale de ella
		{arbol(doc), 6, -1, "delante 5 5"}, // de un apartado sí se sale
		{arbol(doc), 7, 1, "detras 5 7"},
		{arbol(doc), 11, -1, "delante 10 10"}, // la celda, en su fila
		{arbol(doc), 10, -1, "-"},
		{arbol(doc), 13, 1, "-"},
		{arbol(doc), 0, 1, "-"},
		{arbol("Document/ Table/  P a"), 2, 1, "detras 1 2"},
		{arbol("Document/ L/  L/   P a"), 3, 1, "-"}, // la lista de fuera no admite un párrafo
	} {
		hay := "-"
		if d, si := haciaDonde(c.inf, c.i, c.hace); si {
			hay = fmt.Sprintf("%s %d %d", d.donde, d.junto, d.sitio)
		}
		if hay != c.quiero {
			t.Errorf("el %d hacia %d va a %q y tenía que ir a %q", c.i, c.hace, hay, c.quiero)
		}
	}
	// Con la lista cortada, detrás del último que se ve puede haber más.
	cortado := arbol("Document/ Sect/  P a")
	cortado.Recortado = true
	if _, si := haciaDonde(cortado, 2, 1); si {
		t.Error("lo saca de un apartado que sigue")
	}
	els := arbol(doc).Elementos
	if puedeSerAdorno(els, 10) || puedeSerAdorno(els, 5) || !puedeSerAdorno(els, 2) {
		t.Error("una celda o un apartado entero no pueden ser un adorno; una lista, sí")
	}
	if els[2].Interactivo = true; puedeSerAdorno(els, 2) {
		t.Error("lo que lleva un enlace o un campo no puede ser un adorno")
	}
}

func TestLasCajasDeCadaPagina(t *testing.T) {
	inf := arbol("Document/ H1 a/ Sect/  P b/  Table/   TR c/   TR d/   TR e/ P f")
	for i, pagina := range []int{0, 0, 0, 0, 0, 0, 1, 1, 1} {
		inf.Elementos[i].Pagina = pagina
	}
	inf.Elementos[7].Caja = Rect{40, 500, 180, 710}
	hay := bloquesPorPagina(inf.Elementos)
	// El apartado no sale: sale lo que lleva. La tabla está en las dos páginas en las que está.
	if quiero := []bloque{{1, 1, Rect{60, 700, 200, 720}}, {3, 2, Rect{60, 700, 200, 720}}, {4, 3, Rect{60, 700, 200, 720}}}; !slices.Equal(hay[0], quiero) {
		t.Errorf("en la primera, %v", hay[0])
	}
	if quiero := []bloque{{4, 1, Rect{40, 500, 200, 720}}, {8, 2, Rect{60, 700, 200, 720}}}; !slices.Equal(hay[1], quiero) {
		t.Errorf("en la segunda, %v", hay[1])
	}
}

// conInforme pone ese en el panel, sin leerlo del documento.
func conInforme(t *testing.T, inf *motor.InformeDeAccesibilidad) (*Pantalla, *panelAccesible, fyne.Window) {
	t.Helper()
	p, a, _, w := conAccesibilidad(t, informeConFotos())
	fyne.DoAndWait(func() { a.poner(inf); a.rehacer() })
	return p, a, w
}

// Veinte mil elementos: se montan los que se ven, y con las flechas se va por ellos sin volver
// a leer nada.
func TestLaListaDeVeinteMil(t *testing.T) {
	inf := arbol("Document" + strings.Repeat("/ P linea/ L/  LI uno/  LI dos", 5000))
	inf.Recortado = true
	p, a, w := conInforme(t, inf)
	if n := len(a.lista.filas); n < 10 || n > 60 {
		t.Fatalf("monta %d filas", n)
	}
	if textos, _, _ := textosDelPanel(p); !slices.Contains(textos, "Solo se enseñan los primeros 20.001 elementos.") {
		t.Errorf("no dice que hay más: %q", textos)
	}
	antes := time.Now()
	fyne.DoAndWait(func() {
		a.lista.enfocar(a.lista.parada())
		teclear := func(ks ...fyne.KeyName) {
			for _, k := range ks {
				w.Canvas().Focused().(*filaDeLista).TypedKey(&fyne.KeyEvent{Name: k})
			}
		}
		en := func(quiero int) {
			t.Helper()
			f, es := w.Canvas().Focused().(*filaDeLista)
			if a.elegido != quiero || !es || f.i != quiero || !f.elegida {
				t.Fatalf("elige el %d y tenía que ser el %d", a.elegido, quiero)
			}
			for i, f := range a.lista.filas {
				if f.elegida != (i == quiero) {
					t.Fatalf("la %d se pinta mal", i)
				}
			}
			s := a.l.desplazador
			if y := a.lista.arriba() + float32(quiero)*a.lista.alto(); y < s.Offset.Y || y+a.lista.alto() > s.Offset.Y+s.Size().Height {
				t.Fatalf("el %d no se ve", quiero)
			}
		}
		teclear(fyne.KeyDown, fyne.KeyDown)
		en(2)
		teclear(fyne.KeyRight)
		en(3)
		teclear(fyne.KeyRight) // no lleva nada dentro
		en(3)
		teclear(fyne.KeyDown, fyne.KeyLeft)
		en(2)
		teclear(fyne.KeyPageDown, fyne.KeyPageDown, fyne.KeyPageUp)
		en(12)
		teclear(fyne.KeyEnd)
		en(20000)
		teclear(fyne.KeyDown)
		en(20000)
		for range 40 {
			teclear(fyne.KeyUp)
		}
		en(19960)
		teclear(fyne.KeyPageDown, fyne.KeyPageDown, fyne.KeyPageDown, fyne.KeyPageDown, fyne.KeyUp, fyne.KeyPageDown)
		en(20000)
		teclear(fyne.KeyHome, fyne.KeyUp)
		en(0)
	})
	t.Logf("60 teclas en %v", time.Since(antes))
	if a.leyendo || a.informe != inf || len(a.lista.filas) > 60 {
		t.Errorf("lo vuelve a leer, o tiene montadas %d", len(a.lista.filas))
	}
	// Al desplazarla se montan las que asoman, y el tabulador sigue parando en una sola.
	fyne.DoAndWait(func() {
		a.l.desplazador.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -30000)})
	})
	paradas := 0
	for i, f := range a.lista.filas {
		if !f.Disabled() {
			paradas++
		}
		if i != 0 && (i < a.lista.desde || i > a.lista.desde+60) {
			t.Errorf("sigue montada la %d", i)
		}
	}
	if paradas != 1 || a.lista.desde < 900 || a.lista.filas[0] == nil {
		t.Errorf("desde la %d para en %d", a.lista.desde, paradas)
	}
	fyne.DoAndWait(func() {
		a.l.desplazador.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -3*a.lista.alto())})
	})
	if a.lista.filas[a.lista.desde] == nil || a.lista.filas[a.lista.desde-1] != nil {
		t.Errorf("de tres en tres no monta la %d", a.lista.desde)
	}
	// Al volver de otro panel empieza por arriba, y ahí también están.
	fyne.DoAndWait(func() { p.abrirPanel(PanelPaginas); p.abrirPanel(PanelAccesibilidad) })
	if a.l.desplazador.Offset.Y != 0 || a.lista.filas[5] == nil {
		t.Errorf("en %v no está montada la 5", a.l.desplazador.Offset.Y)
	}
}

// Si el que tenía el teclado ya no está, lo tiene la lista y no uno que no se ve.
func TestElTecladoNoSeQuedaEnUnoQueNoEsta(t *testing.T) {
	_, a, w := conInforme(t, arbol("Document/ P a/ P b/ P c"))
	fyne.DoAndWait(func() {
		a.elegir(3, true)
		a.lista.enfocar(3)
		a.poner(arbol("Document/ H1 a"))
		a.rehacer()
	})
	f, es := w.Canvas().Focused().(*filaDeLista)
	if a.elegido != -1 || !es || a.lista.filas[f.i] != f {
		t.Fatalf("lo tiene %v", w.Canvas().Focused())
	}
	fyne.DoAndWait(func() { f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight}) })
	if a.elegido != 1 {
		t.Errorf("elige el %d", a.elegido)
	}
	// Ni en un mando de arriba o del pie que deja de estar.
	for _, mando := range []string{"arreglo sinTitulo", "adorno"} {
		inf := arbol("Document/ H1 a")
		inf.Titulo, inf.Problemas = "Uno", []motor.ProblemaAccesible{{Codigo: "sinTitulo", Pagina: -1}}
		fyne.DoAndWait(func() {
			a.poner(inf)
			a.rehacer()
			a.elegir(1, true)
			w.Canvas().Focus(a.mando(mando).(*Accion))
			a.poner(arbol("Document/ P otro"))
			a.rehacer()
		})
		if f, es := w.Canvas().Focused().(*filaDeLista); !es || a.lista.filas[f.i] != f {
			t.Errorf("sin %q lo tiene %T", mando, w.Canvas().Focused())
		}
	}
}

func TestLaFilaDiceLoQueEs(t *testing.T) {
	_, a, _ := conInforme(t, arbol("Document/ H2 Un  titulo/ L/  LI/   LBody primero/  LI segundo/ Figure/ Raro x"))
	for i, quiero := range []string{1: "Título 2. Un titulo", 2: "Lista. primero segundo", 6: "Imagen", 7: "Raro. x"} {
		if f := a.lista.filas[i]; quiero != "" && f.AccessibilityLabel() != quiero {
			t.Errorf("la %d dice %q", i, f.AccessibilityLabel())
		}
	}
	if a.lista.filas[4].sangria <= a.lista.filas[1].sangria {
		t.Error("no se ve qué lleva a qué")
	}
	// Y lo que está muy dentro no se queda sin sitio.
	fyne.DoAndWait(func() { a.informe.Elementos[4].Prof = 40; a.lista.refrescar(4) })
	if f := a.lista.filas[4]; f.sangria > f.ancho/2 {
		t.Errorf("empieza en %v de %v", f.sangria, f.ancho)
	}
}

// El pie no se come la lista, y al aparecer lo elegido no se queda debajo.
func TestElPieNoTapaLoElegido(t *testing.T) {
	_, a, w := conInforme(t, arbol("Document"+strings.Repeat("/ Figure", 60)))
	fyne.DoAndWait(func() {
		w.Resize(fyne.NewSize(1280, 420))
		a.elegir(30, true)
	})
	pie := a.marco.Objects[2].(*container.Scroll)
	if alto := a.marco.Size().Height; pie.Size().Height > 0.6*alto+1 || pie.Position().Y+pie.Size().Height > alto+1 {
		t.Errorf("el pie mide %v de %v", pie.Size(), alto)
	}
	f, d := a.lista.filas[a.elegido], fyne.CurrentApp().Driver()
	if y := d.AbsolutePositionForObject(f).Y + f.Size().Height; y > d.AbsolutePositionForObject(pie).Y {
		t.Errorf("la elegida acaba en %v, debajo del pie", y)
	}
	// Con la ventana más alta se montan las que ahora caben.
	fyne.DoAndWait(func() { w.Resize(fyne.NewSize(1280, 1400)) })
	sinHuecos := func() {
		t.Helper()
		s := a.l.desplazador
		for i := a.lista.desde; i <= 60 && a.lista.arriba()+float32(i)*a.lista.alto() < s.Offset.Y+s.Size().Height; i++ {
			if a.lista.filas[i] == nil {
				t.Fatalf("la %d se ve y no está", i)
			}
		}
	}
	sinHuecos()
	// Y con un pie más bajo, que es el de lo que no se describe.
	fyne.DoAndWait(func() { a.cambiarTipo("P") })
	sinHuecos()
}

// cajasEnLaHoja son las de las etiquetas en esa página.
func cajasEnLaHoja(p *Pantalla, n int) (todas []*cajaPulsable, soloSeVen []*cajaDeEtiqueta) {
	for _, m := range p.hojas[n-1].marcas {
		switch x := m.objeto.(type) {
		case *cajaPulsable:
			todas = append(todas, x)
		case *cajaDeEtiqueta:
			soloSeVen = append(soloSeVen, x)
		}
	}
	return todas, soloSeVen
}

func TestLasEtiquetasSobreLaPagina(t *testing.T) {
	p, a, _, w := yaEtiquetado(t, informeConFotos())
	hasta(t, func() bool { return p.imagenes[1] != nil && p.imagenes[2] != nil })
	if todas, una := cajasEnLaHoja(p, 1); len(todas)+len(una) != 0 {
		t.Fatal("se ven sin pedirlas")
	}
	fyne.DoAndWait(func() { test.Tap(a.mando("cajas").(*casillaNativa)) })
	todas, _ := cajasEnLaHoja(p, 1)
	if len(todas) != 5 || todas[2].Nombre != "3. Imagen" || !todas[2].Disabled() {
		t.Fatalf("en la primera hay %d", len(todas))
	}
	h, q := p.hojas[0], todas[2]
	if c := h.cajaVista(Rect{60, 560, 220, 680}); q.Position() != fyne.NewPos(float32(c.X*h.zoom), float32(c.Y*h.zoom)) || q.Size().Width != float32(c.Ancho*h.zoom) {
		t.Errorf("la foto está en %v %v", q.Position(), q.Size())
	}
	fyne.DoAndWait(func() { test.Tap(q) })
	if a.elegido != 3 || !a.lista.filas[3].elegida {
		t.Errorf("elige el %d", a.elegido)
	}
	if _, una := cajasEnLaHoja(p, 1); len(una) != 1 || una[0].Size() != q.Size() {
		t.Error("no se marca la elegida")
	}
	// Con otra herramienta no se comen el gesto, y en otro panel no se ven.
	fyne.DoAndWait(func() { elegir(p, Lapiz) })
	if todas, una := cajasEnLaHoja(p, 1); len(todas) != 0 || len(una) != 6 {
		t.Errorf("con el lápiz se pulsan %d y se ven %d", len(todas), len(una))
	}
	fyne.DoAndWait(func() { elegir(p, Mano); p.abrirPanel(PanelPaginas) })
	if todas, una := cajasEnLaHoja(p, 1); len(todas)+len(una) != 0 {
		t.Error("en otro panel siguen ahí")
	}
	fyne.DoAndWait(func() { p.abrirPanel(PanelAccesibilidad) })
	if todas, una := cajasEnLaHoja(p, 1); len(todas) != 5 || len(una) != 1 {
		t.Error("al volver no están")
	}
	// Con otro papel son de otro color.
	fyne.DoAndWait(func() { p.ponerPapel(2) })
	if todas, una := cajasEnLaHoja(p, 1); todas[0].papel != 2 || una[0].papel != 2 {
		t.Error("siguen del color de antes")
	}
	fyne.DoAndWait(func() { p.ponerPapel(0) })
	// Se ponen cuando la página está dibujada, y no antes.
	fyne.DoAndWait(func() {
		img := p.imagenes[1]
		delete(p.imagenes, 1)
		p.refrescarEtiquetas()
		if todas, una := cajasEnLaHoja(p, 1); len(todas) != 0 || len(una) != 1 {
			t.Error("sin dibujar están todas")
		}
		p.ponerImagen(1, img)
	})
	if todas, _ := cajasEnLaHoja(p, 1); len(todas) != 5 {
		t.Error("al dibujarla no están")
	}
	// En el teléfono el panel tapa la página: pulsar una caja lo abre por ella.
	fyne.DoAndWait(func() { w.Resize(fyne.NewSize(390, 800)) })
	fyne.DoAndWait(func() {
		p.PanelAbierto = false
		p.Recomponer()
		todas, _ := cajasEnLaHoja(p, 1)
		test.Tap(todas[0])
	})
	if !p.PanelAbierto || a.elegido != 1 {
		t.Errorf("el panel abierto: %v; elegido, el %d", p.PanelAbierto, a.elegido)
	}
	// Y las cambia todas quitar la marca.
	fyne.DoAndWait(func() { test.Tap(a.mando("cajas").(*casillaNativa)) })
	if todas, una := cajasEnLaHoja(p, 1); len(todas) != 0 || len(una) != 1 {
		t.Error("no se quitan")
	}
}

// Una caja que cae fuera de lo que se enseña de la página no se pinta sobre la de al lado.
func TestLasCajasDeFueraDeLaPaginaNoSePintan(t *testing.T) {
	inf := arbol("Document/ P a/ P b/ P c")
	inf.Elementos[2].Caja, inf.Elementos[3].Caja = Rect{700, 100, 800, 120}, Rect{90, 100, 90, 120}
	p, a, _ := conInforme(t, inf)
	hasta(t, func() bool { return p.imagenes[1] != nil })
	fyne.DoAndWait(func() { test.Tap(a.mando("cajas").(*casillaNativa)); a.elegir(2, false) })
	if todas, una := cajasEnLaHoja(p, 1); len(todas) != 1 || len(una) != 0 {
		t.Errorf("pinta %d y %d", len(todas), len(una))
	}
}

// Al cambiar de tema con el panel abierto queda como si hubiera nacido en él.
func TestElPanelDeAccesibilidadSigueAlTema(t *testing.T) {
	t.Cleanup(func() { elegirTemaEnCaliente("") })
	var p *Pantalla
	abrir := func() fyne.Window {
		q, a, w := conInforme(t, arbol("Document/ P linea/ Figure"))
		p = q
		hasta(t, func() bool { return p.imagenes[1] != nil })
		fyne.DoAndWait(func() {
			a.informe.Problemas = []motor.ProblemaAccesible{{Codigo: "imagenSinAlternativo", Pagina: 0, Elemento: "e2"}, {Codigo: "sinTitulo", Pagina: -1}}
			a.abiertos["imagenSinAlternativo"], a.verTodas = true, true
			a.contarBloques()
			a.rehacer()
			a.elegir(1, false)
			p.Aviso = ""
			p.Recomponer()
		})
		return w
	}
	elegirTemaEnCaliente("claro")
	w := abrir()
	fyne.DoAndWait(func() { elegirTemaEnCaliente("oscuro") })
	cambiado := w.Canvas().Capture()
	directo := abrir().Canvas().Capture()
	if n, donde := pixelesDistintos(cambiado, directo, image.Rect(0, 0, 1280, 800)); n > 0 {
		t.Errorf("%d píxeles distintos, el primero en %v", n, donde)
	}
	// Y si cambia con otro panel delante.
	elegirTemaEnCaliente("claro")
	w = abrir()
	fyne.DoAndWait(func() {
		p.abrirPanel(PanelPaginas)
		elegirTemaEnCaliente("oscuro")
		p.abrirPanel(PanelAccesibilidad)
	})
	if n, donde := pixelesDistintos(w.Canvas().Capture(), directo, image.Rect(0, 0, 1280, 800)); n > 0 {
		t.Errorf("con otro panel, %d píxeles distintos, el primero en %v", n, donde)
	}
}

// Con el dedo todo se alcanza: ningún mando del panel baja de 44.
func TestLosMandosDeAccesibilidadConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() {
		a.abiertos["imagenSinAlternativo"] = true
		a.rehacer()
		a.elegir(3, true)
	})
	vistos := 0
	todos(a.marco, func(o fyne.CanvasObject) {
		switch o.(type) {
		case *Accion, *ui.Selector, *ui.Entrada, *ui.AreaTexto, *ui.BotonIcono, *filaDeProblema, *filaAccesible, *filaDeLista:
			vistos++
			if alto := o.Size().Height; alto < 43.9 {
				t.Errorf("%T mide %v", o, alto)
			}
		}
	})
	if vistos < 15 || p.Error != "" {
		t.Errorf("solo hay %d", vistos)
	}
}
