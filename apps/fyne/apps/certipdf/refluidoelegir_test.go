// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// punto es dónde cae, en la columna, el hueco que hay delante de la runa k de una pieza.
func (l *lectorEnColumna) punto(z *pieza, k int) fyne.Position {
	l.Helper()
	c := l.p.columna
	r := z.renglones[z.renglonDe(k)]
	for _, x := range r.trazos {
		if k >= x.desde && k <= x.hasta {
			en := z.enSuPagina()
			return fyne.NewPos(c.izquierda()+en.X+x.hueco(z, k), c.arribas[z.pagina-1]+en.Y+r.y+z.linea/2)
		}
	}
	l.Fatalf("no hay ningún trazo con la runa %d", k)
	return fyne.Position{}
}

// arrastrar lleva el ratón de un punto a otro, a trozos.
func (l *lectorEnColumna) arrastrar(desde, hasta fyne.Position) {
	k := l.p.columna.lienzo.capa.(*capaConRaton)
	paso := hasta.Subtract(desde)
	for i := range 4 {
		e := &fyne.DragEvent{Dragged: fyne.NewDelta(paso.X/4, paso.Y/4)}
		e.Position = desde.Add(fyne.NewPos(paso.X*float32(i+1)/4, paso.Y*float32(i+1)/4))
		k.Dragged(e)
	}
	k.DragEnd()
}

func (l *lectorEnColumna) copiado() string {
	l.p.copiarSeleccion()
	return fyne.CurrentApp().Clipboard().Content()
}

// unaPagina es un lector con esos bloques en su única página.
func unaPagina(t *testing.T, bs ...motor.BloqueRefluido) (*lectorEnColumna, *columna) {
	t.Helper()
	l := abrirLector(t, &motorDeColumna{total: 1, bloques: func(int) []motor.BloqueRefluido { return bs }})
	c := l.leer()
	return l, c
}

// buscarEn es la pieza que dice eso, y en qué runa empieza.
func (l *lectorEnColumna) buscarEn(s string) (*pieza, int) {
	l.Helper()
	for n := 1; n <= len(l.p.columna.altos); n++ {
		for _, z := range l.p.columna.hacer(n).leidas {
			if z.texto == nil {
				continue
			}
			if antes, _, hay := strings.Cut(string(z.texto.runas), s); hay {
				return z, len([]rune(antes))
			}
		}
	}
	l.Fatalf("nadie dice %q", s)
	return nil, 0
}

// Se selecciona arrastrando, de un párrafo a otro y de una página a otra, y se copia como se lee.
func TestSeSeleccionaEntreBloques(t *testing.T) {
	l, c := unaPagina(
		t,
		motor.BloqueRefluido{Tipo: "H1", Trozos: trozos("Título del texto")},
		motor.BloqueRefluido{Tipo: "L", Bloques: []motor.BloqueRefluido{{Tipo: "LI", Rotulo: "1.", Trozos: trozos("Primero esto")}}},
		motor.BloqueRefluido{Tipo: "Table", Bloques: []motor.BloqueRefluido{fila("TD", "Enero", "31"), fila("TD", "Febrero", "28")}},
		motor.BloqueRefluido{Tipo: "P", Trozos: trozos("Y se acaba aquí mismo.")},
	)
	desde, k := l.buscarEn("del texto")
	hasta, n := l.buscarEn("acaba")
	const quiere = "del texto\n1. Primero esto\nEnero\t31\nFebrero\t28\nY se "
	l.arrastrar(l.punto(desde, k), l.punto(hasta, n))
	if got := l.copiado(); got != quiere {
		t.Errorf("hacia abajo se copia %q", got)
	}
	// Al revés, lo mismo.
	l.arrastrar(l.punto(hasta, n), l.punto(desde, k))
	if got := l.copiado(); got != quiere {
		t.Errorf("hacia arriba se copia %q", got)
	}
	// Se ve lo que está marcado, y solo eso.
	azules := func(z *pieza) (ancho float32) {
		a := tema.Color("focus-ring", tema.Claro)
		for _, o := range c.montadas[z].(*textoDeColumna).objs {
			if q, ok := o.(*canvas.Rectangle); ok && q.FillColor == (color.NRGBA{R: a.R, G: a.G, B: a.B, A: 66}) {
				ancho += q.Size().Width
			}
		}
		return ancho
	}
	entero := c.medidor.de(hasta.texto, 0, len(hasta.texto.runas), hasta.tam)
	if parte := azules(hasta); parte <= 0 || parte > entero/2 {
		t.Errorf("del último párrafo se marcan %v de %v", parte, entero)
	}
	// Un clic lo quita, y sin nada marcado Ctrl+C no toca lo copiado.
	c.lienzo.capa.(*capaConRaton).Tapped(&fyne.PointEvent{Position: l.punto(desde, 2)})
	if azules(hasta) != 0 || c.seleccionado() != "" || l.copiado() != quiere {
		t.Error("un clic no quita la selección, o copiar sin ella vacía el portapapeles")
	}
}

func TestLaSeleccionPasaDePagina(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9})
	c := l.leer()
	fin := c.hacer(1).leidas[2]
	principio := c.hacer(2).leidas[0]
	c.seleccionar(posicion{1, fin.orden, len(fin.texto.runas) - 9}, posicion{2, principio.orden, 8})
	if got := c.seleccionado(); got != "alabras. \nPágina 2" {
		t.Errorf("se copia %q", got)
	}
	// De la página de en medio va todo, también el párrafo que está en el mismo puesto.
	c.seleccionar(posicion{1, 1, 5}, posicion{3, 1, 5})
	if got, medio := c.seleccionado(), c.hacer(2).leidas; !strings.Contains(got, "\n"+string(medio[0].texto.runas)+"\n"+string(medio[1].texto.runas)+"\n") {
		t.Errorf("de la página de en medio se copia %q", got)
	}
	c.seleccionar(posicion{1, fin.orden, len(fin.texto.runas) - 9}, posicion{2, principio.orden, 8})
	// Sigue ahí aunque se vaya lejos y se vuelva, y con otra letra.
	l.p.IrA(9)
	c.ponerLetra(1.5)
	l.quieto()
	if got := l.copiado(); got != "alabras. \nPágina 2" {
		t.Errorf("de lejos se copia %q", got)
	}
}

// El doble clic marca la palabra y el triple, el párrafo.
func TestElDobleClicMarcaLaPalabra(t *testing.T) {
	l, c := unaPagina(t, motor.BloqueRefluido{Tipo: "P", Trozos: trozos("Dice «palabra», y nada más.")})
	z, k := l.buscarEn("palabra")
	capa := c.lienzo.capa.(*capaConRaton)
	en := &fyne.PointEvent{Position: l.punto(z, k+3)}
	capa.DoubleTapped(en)
	if got := c.seleccionado(); got != "palabra" {
		t.Errorf("el doble marca %q", got)
	}
	capa.Tapped(en)
	if got := c.seleccionado(); got != "Dice «palabra», y nada más." {
		t.Errorf("el triple marca %q", got)
	}
	capa.doble = time.Time{}
	capa.Tapped(en)
	if got := c.seleccionado(); got != "" {
		t.Errorf("el siguiente deja %q", got)
	}
	// Justo al final de la palabra es la palabra, y no el espacio.
	z, k = l.buscarEn(" nada")
	capa.DoubleTapped(&fyne.PointEvent{Position: l.punto(z, k)})
	if got := c.seleccionado(); got != "y" {
		t.Errorf("al final de una palabra marca %q", got)
	}
}

// El hueco entre dos letras se encuentra también en lo que se lee al revés.
func TestElHuecoMasCercano(t *testing.T) {
	l, c := unaPagina(t,
		motor.BloqueRefluido{Tipo: "P", Trozos: trozos("Una línea en latín")},
		motor.BloqueRefluido{Tipo: "P", Trozos: trozos("הטקסט הזה נקרא מימין")},
		motor.BloqueRefluido{Tipo: "P", Trozos: trozos("la palabra הטקסט en medio")},
	)
	for _, z := range c.hacer(1).leidas {
		for k := range len(z.texto.runas) + 1 {
			en := l.punto(z, k)
			got, _ := c.posicionEn(en)
			// Donde cambia el sentido hay dos huecos en el mismo sitio.
			if w := l.punto(z, got.runa); got.orden != z.orden || abs32(w.X-en.X) > 0.6 {
				t.Errorf("en %q, el hueco %d sale como el %d", string(z.texto.runas), k, got.runa)
			}
		}
	}
	// Fuera del texto, el del borde que esté más cerca.
	z := c.hacer(1).leidas[0]
	if p, _ := c.posicionEn(fyne.NewPos(0, l.punto(z, 0).Y)); p.runa != 0 {
		t.Errorf("en el margen izquierdo es el %d", p.runa)
	}
	if p, _ := c.posicionEn(fyne.NewPos(9999, l.punto(z, 0).Y)); p.runa != len(z.texto.runas) {
		t.Errorf("en el margen derecho es el %d", p.runa)
	}
}

// Arrastrar más allá de la ventana la corre.
func TestAlSeleccionarSeCorreLaColumna(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9})
	c := l.leer()
	l.arrastrar(fyne.NewPos(500, 60), fyne.NewPos(500, c.vista.Height+200))
	if y := c.desplazar.Offset.Y; y < 190 {
		t.Errorf("se corre %v", y)
	}
	if s := c.seleccionado(); !strings.Contains(s, "\nPágina 1, párrafo 2.") {
		t.Errorf("se marca %q", s)
	}
	y := c.desplazar.Offset.Y
	l.arrastrar(fyne.NewPos(500, y+60), fyne.NewPos(500, y-100))
	if y -= c.desplazar.Offset.Y; y < 90 {
		t.Errorf("hacia arriba se corre %v", y)
	}
}

// ---- El menú ----

func (l *lectorEnColumna) menu(en fyne.Position) map[string]*ui.ElementoMenu {
	l.Helper()
	l.p.columna.lienzo.capa.(fyne.SecondaryTappable).TappedSecondary(&fyne.PointEvent{Position: en})
	out := map[string]*ui.ElementoMenu{}
	if top := l.w.Canvas().Overlays().Top(); top != nil {
		todos(top, func(o fyne.CanvasObject) {
			if e, ok := o.(*ui.ElementoMenu); ok {
				out[e.Texto] = e
			}
		})
	}
	return out
}

// Con el dedo, arrastrar corre la columna: se marca con dos toques y el menú sale al mantener.
func TestConElDedoNoSeSeleccionaArrastrando(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	l := abrirLector(t, &motorDeColumna{total: 9})
	c := l.leer()
	if _, arrastra := c.lienzo.capa.(fyne.Draggable); arrastra {
		t.Error("la capa se queda con lo que se arrastra")
	}
	z := c.hacer(1).leidas[1]
	c.lienzo.capa.(fyne.DoubleTappable).DoubleTapped(&fyne.PointEvent{Position: l.punto(z, 2)})
	if got := l.copiado(); got != "Página" {
		t.Errorf("con dos toques se marca %q", got)
	}
	if ms := l.menu(l.punto(z, 2)); len(ms) != 2 {
		t.Errorf("al mantener sale %v", ms)
	}
}

func TestElMenuDeUnBloque(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9})
	p := l.p
	c := l.leer()
	z := c.hacer(1).leidas[1]
	copiar, ver := p.t("cmd.copy"), p.t("pdf.view.reflow.onPage")
	m := l.menu(l.punto(z, 5))
	if len(m) != 2 || m[copiar] == nil || m[ver] == nil {
		t.Fatalf("ofrece %v", m)
	}
	m[copiar].Tapped(nil)
	if got := fyne.CurrentApp().Clipboard().Content(); got != string(z.texto.runas) {
		t.Errorf("copia %q", got)
	}
	// Encima de lo marcado, copia lo marcado.
	c.seleccionar(posicion{1, 1, 0}, posicion{1, 1, 8})
	l.menu(l.punto(z, 5))[copiar].Tapped(nil)
	if got := fyne.CurrentApp().Clipboard().Content(); got != "Página 1" {
		t.Errorf("de lo marcado copia %q", got)
	}
	// Y antes o después de lo marcado, el párrafo.
	c.seleccionar(posicion{1, 1, 20}, posicion{1, 1, 28})
	for _, k := range []int{5, 40} {
		l.menu(l.punto(z, k))[copiar].Tapped(nil)
		if got := fyne.CurrentApp().Clipboard().Content(); got != string(z.texto.runas) {
			t.Errorf("fuera de lo marcado copia %q", got)
		}
	}
	l.menu(l.punto(z, 5))[ver].Tapped(nil)
	if p.enColumna() != nil || p.PaginaActual != 1 {
		t.Error("«Ver en la página» no vuelve a ella")
	}
}

// ---- Los enlaces ----

func TestLosEnlacesDeLaColumna(t *testing.T) {
	largo := strings.Repeat("un enlace que ocupa varios renglones ", 5)
	bs := []motor.BloqueRefluido{{Tipo: "P", Trozos: []motor.TrozoRefluido{
		{Texto: "Antes "},
		{Texto: "el ", Enlace: &motor.AdondeLleva{Destino: 6}},
		{Texto: "índice", Negrita: true, Enlace: &motor.AdondeLleva{Destino: 6}},
		{Texto: " y "},
		{Texto: largo, Enlace: &motor.AdondeLleva{URL: "https://ejemplo.eu/"}},
	}}}
	l := abrirLector(t, &motorDeColumna{total: 9, bloques: func(n int) []motor.BloqueRefluido {
		if n == 1 {
			return bs
		}
		return parrafos(n)
	}})
	p := l.p
	c := l.leer()
	texto := c.montadas[c.hacer(1).leidas[0]].(*textoDeColumna)
	if len(texto.enlaces) != 2 {
		t.Fatalf("hay %d enlaces", len(texto.enlaces))
	}
	interno, externo := texto.enlaces[0], texto.enlaces[1]
	if n := interno.AccessibilityLabel(); !strings.HasPrefix(n, "el índice. ") || !strings.Contains(n, "7") || interno.AccessibilityRole() != fyne.AccessibleRoleLink {
		t.Errorf("el interno se llama %q", n)
	}
	if n := externo.AccessibilityLabel(); !strings.Contains(n, "https://ejemplo.eu/") || len(externo.resto) < 1 {
		t.Errorf("el externo se llama %q y ocupa %d renglones", n, len(externo.resto)+1)
	}
	if en := l.punto(texto.z, 6); abs32(texto.Position().X+interno.Position().X-en.X) > 1 {
		t.Errorf("el enlace está en %v y sus letras en %v", texto.Position().X+interno.Position().X, en.X)
	}
	for i, o := range append([]fyne.CanvasObject{externo}, externo.resto...) {
		if q := externo.cajas[i]; o.Position() != q.en || o.Size() != q.tam {
			t.Errorf("el renglón %d del externo se pulsa en %v, y está en %v", i, o.Position(), q.en)
		}
	}
	for i, o := range test.WidgetRenderer(externo).Objects() {
		if q := externo.cajas[i]; o.Position() != q.en.Subtract(externo.cajas[0].en) || o.Size() != q.tam {
			t.Errorf("el renglón %d del externo se resalta en %v", i, o.Position())
		}
	}
	// Cada trozo de enlace va subrayado a lo largo, al pie de su renglón.
	rayas, enlazados := 0, 0
	for _, r := range texto.z.renglones {
		for _, x := range r.trazos {
			if x.enlace == nil {
				continue
			}
			enlazados++
			for _, o := range texto.objs {
				en, tam := o.Position(), o.Size()
				if _, ok := o.(*canvas.Rectangle); ok && en.X == x.x && tam.Width == x.ancho && en.Y > r.y+texto.z.linea/2 && en.Y < r.y+texto.z.linea {
					rayas++
				}
			}
		}
	}
	if rayas != enlazados || enlazados < 4 {
		t.Errorf("hay %d trozos de enlace y %d subrayados", enlazados, rayas)
	}
	interno.Tapped(&fyne.PointEvent{})
	l.quieto()
	if s, _, _ := l.arriba(); p.PaginaActual != 7 || s.pagina != 7 || len(p.rastro.atras) != 1 {
		t.Errorf("lleva a la %d, y atrás hay %v", p.PaginaActual, p.rastro.atras)
	}
}

// El teclado llega a los enlaces, los trae a la vista y no se pierden al moverse.
func TestElTecladoLlegaALosEnlaces(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 30, bloques: func(n int) []motor.BloqueRefluido {
		return append(parrafos(n), motor.BloqueRefluido{Tipo: "P", Trozos: []motor.TrozoRefluido{{Texto: "enlace", Enlace: &motor.AdondeLleva{Destino: 2}}}})
	}})
	c := l.leer()
	l.w.Resize(fyne.NewSize(1280, 500))
	l.quieto()
	z := c.hacer(1).leidas[3]
	e := c.montadas[z].(*textoDeColumna).enlaces[0]
	aro := test.WidgetRenderer(e).Objects()[0].(*canvas.Rectangle)
	if aro.StrokeWidth != 0 {
		t.Error("lleva el aro sin tener el teclado")
	}
	l.w.Canvas().Focus(e)
	if aro.StrokeWidth != 2 || aro.Size() != e.Size() {
		t.Errorf("con el teclado, el aro mide %v y es de %v", aro.Size(), aro.StrokeWidth)
	}
	y := c.arribas[0] + z.y - c.desplazar.Offset.Y
	if y < 0 || y+z.alto > c.vista.Height {
		t.Errorf("al enfocarlo está a %v de una ventana de %v", y, c.vista.Height)
	}
	l.p.mover(c.arribas[0] + z.y + 5 - c.desplazar.Offset.Y)
	l.w.Canvas().Focus(nil)
	l.w.Canvas().Focus(e)
	if y := c.arribas[0] + z.y - c.desplazar.Offset.Y; y < 0 {
		t.Errorf("enfocado por arriba, está a %v", y)
	}
	l.p.mover(1e6)
	l.quieto()
	if c.montadas[z] == nil || l.w.Canvas().Focused() != e {
		t.Error("al alejarse se quita el que tiene el teclado")
	}
}

// ---- Buscar ----

func TestLoBuscadoSeVeEnLaColumna(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 40})
	p := l.p
	c := l.leer()
	caja := func(i int) []Rect {
		b := parrafos(1)[i].Caja
		return []Rect{{b[0] + 5, b[1] + 5, b[0] + 50, b[1] + 15}}
	}
	p.halla.lista = []ZonaEncontrada{
		{Pagina: 24, Zonas: caja(2), Texto: "PALABRAS"},
		{Pagina: 24, Zonas: caja(2), Texto: "palabras"},
		{Pagina: 0, Zonas: caja(0), Texto: "nada de esto"},
	}
	p.halla.cual = 1
	p.verHallazgo(true)
	l.quieto()
	z := c.hacer(25).leidas[2]
	hs := c.halladosDe(25)[z]
	if len(hs) != 2 || string(z.texto.runas[hs[1].desde:hs[1].hasta]) != "palabras" || hs[1].desde <= hs[0].desde {
		t.Fatalf("se marca %+v", hs)
	}
	y := l.punto(z, hs[1].desde).Y - c.desplazar.Offset.Y
	if p.PaginaActual != 25 || y < 0 || y > c.vista.Height {
		t.Errorf("va a la página %d y lo deja a %v", p.PaginaActual, y)
	}
	pintados := 0
	for _, o := range c.montadas[z].(*textoDeColumna).objs {
		if _, ok := o.(*canvas.Rectangle); ok {
			pintados++
		}
	}
	if pintados != 2 {
		t.Errorf("se pintan %d", pintados)
	}
	// Ya a la vista, no se mueve nada.
	antes := c.desplazar.Offset.Y
	p.halla.cual = 0
	p.verHallazgo(false)
	if c.desplazar.Offset.Y != antes {
		t.Error("lo que ya se ve se mueve")
	}
	// Un comentario no está en el texto que tiene debajo.
	uno := 1
	p.halla.lista[1].Comentario = &uno
	p.remarcar(p.halla.lista)
	if hs := c.halladosDe(25)[z]; len(hs) != 1 || hs[0].cual != 0 {
		t.Errorf("con un comentario se marca %+v", hs)
	}
	// Lo que la columna no dice igual lleva a su bloque.
	p.halla.cual = 2
	p.verHallazgo(false)
	l.quieto()
	if s, _, _ := l.arriba(); s.pagina != 1 || p.PaginaActual != 1 {
		t.Errorf("lleva a la %d", s.pagina)
	}
}

// De dos columnas, es la que contiene lo encontrado, aunque la otra sea más pequeña.
func TestLoBuscadoEsDeSuColumna(t *testing.T) {
	estrecha := motor.BloqueRefluido{Tipo: "P", Caja: [4]float64{50, 100, 150, 700}, Trozos: trozos("palabra")}
	ancha := estrecha
	ancha.Caja = [4]float64{200, 100, 550, 700}
	_, c := unaPagina(t, estrecha, ancha)
	for i, x := range []float64{60, 300} {
		if z := c.piezaDeLaZona(1, ZonaEncontrada{Zonas: []Rect{{x, 300, x + 40, 310}}}); z != c.hacer(1).leidas[i] {
			t.Errorf("lo de la columna %d se busca en %+v", i+1, z)
		}
	}
}

// Lo encontrado es de la pieza en la que está, no de la más pequeña de su mismo renglón.
func TestLaPiezaDeLoEncontrado(t *testing.T) {
	caja := func(x0, y0, x1, y1 float64) *pieza {
		return &pieza{bloque: &motor.BloqueRefluido{Caja: [4]float64{x0, y0, x1, y1}}}
	}
	suya := caja(100, 100, 300, 300)
	c := &columna{hechas: map[int]*paginaHecha{1: {leidas: []*pieza{
		caja(40, 190, 60, 210), caja(340, 190, 360, 210), caja(190, 40, 210, 60), caja(190, 340, 210, 360),
		caja(0, 0, 400, 400), suya, caja(0, 0, 500, 500),
	}}}}
	if z := c.piezaDeLaZona(1, ZonaEncontrada{Zonas: []Rect{{190, 195, 210, 205}}}); z != suya {
		t.Errorf("es de %+v", z.bloque.Caja)
	}
}

func TestLaVezQueToca(t *testing.T) {
	for _, x := range []struct {
		en, que  string
		cual     int
		ini, fin int
	}{
		{"uno dos uno", "UNO", 0, 0, 3},
		{"uno dos uno", "uno", 1, 8, 11},
		{"uno dos uno", "uno", 5, 8, 11}, // no hay tantas: la última
		{"uno, uno y uno", "uno", 1, 5, 8},
		{"norte\u2010sur", "norte-sur", 0, 0, 9},
		{"la electro-\nencefalografía", "electroencefalografía", 0, 3, 26},
		{"dos  palabras", "dos palabras", 0, 0, 13},
		{"nada", "otra cosa", 0, 0, 0},
		{"nada", " - ", 0, 0, 0},
	} {
		if ini, fin := aparicion([]rune(x.en), []rune(x.que), x.cual); ini != x.ini || fin != x.fin {
			t.Errorf("%q en %q: [%d,%d)", x.que, x.en, ini, fin)
		}
	}
}

// ---- Cómo se ve ----

// Lo que se lee de derecha a izquierda lleva su punto final a la izquierda.
func TestElPuntoFinalVaASuLado(t *testing.T) {
	l, c := unaPagina(t, motor.BloqueRefluido{Tipo: "P", Trozos: trozos("הזה.")})
	im := l.w.Canvas().Capture()
	z := c.hacer(1).leidas[0]
	en := fyne.CurrentApp().Driver().AbsolutePositionForObject(c.montadas[z])
	escala := float32(im.Bounds().Dx()) / l.w.Canvas().Size().Width
	x0, y0 := int((en.X+z.renglones[0].trazos[0].x)*escala), int(en.Y*escala)
	// alta es lo que mide lo pintado en la primera columna de píxeles con tinta.
	alta := 0
	for x := x0 - 2; alta == 0 && x < x0+40; x++ {
		for y := range int(z.alto * escala) {
			if r, _, _, _ := im.At(x, y0+y).RGBA(); r < 0xc000 {
				alta++
			}
		}
	}
	if alta == 0 || alta > 4 {
		t.Errorf("lo primero por la izquierda mide %d de alto: no es el punto", alta)
	}
}

// Se escribe con la tinta que se lee sobre el papel elegido, sea cual sea el tema.
func TestLaTintaDeLaColumnaVaConElPapel(t *testing.T) {
	l, c := unaPagina(t, motor.BloqueRefluido{Tipo: "P", Trozos: trozos("texto")})
	for _, m := range []papel{papelSepia, papelNoche, papelBlanco} {
		l.p.ponerPapel(m)
		l.quieto()
		var letra *canvas.Text
		for _, o := range c.montadas[c.hacer(1).leidas[0]].(*textoDeColumna).objs {
			if x, ok := o.(*canvas.Text); ok {
				letra = x
			}
		}
		if claro := letra.Color.(color.NRGBA).G > 128; claro != (m == papelNoche) {
			t.Errorf("sobre %v se escribe en %v", m.color(), letra.Color)
		}
		if f := c.fondo().Color(tema.Claro); f != m.color() {
			t.Errorf("el fondo es %v", f)
		}
	}
}

// Una tabla ancha se corre dentro de su caja y sus celdas se leen.
func TestLaTablaAnchaSeCorreSola(t *testing.T) {
	celdas := make([]string, 14)
	for i := range celdas {
		celdas[i] = "columna" + strings.Repeat("a", i)
	}
	l, c := unaPagina(t, motor.BloqueRefluido{Tipo: "Table", Bloques: []motor.BloqueRefluido{fila("TD", celdas...)}})
	l.w.Resize(fyne.NewSize(390, 700))
	l.quieto()
	tabla := c.hacer(1).piezas[0]
	d := c.montadas[tabla].(*ui.DesplazaLado)
	if d.Size().Width != c.anchoTexto() || d.AnchoContenido() < 2*d.Size().Width {
		t.Fatalf("la caja mide %v y lo de dentro %v", d.Size().Width, d.AnchoContenido())
	}
	ultima := tabla.dentro[len(tabla.dentro)-1]
	c.asomarPieza(ultima, ultima.cajas(0, 3))
	if x := l.punto(ultima, 0).X - c.izquierda(); x < 0 || x > d.Size().Width-10 {
		t.Errorf("al ir a la última celda, está en %v de %v", x, d.Size().Width)
	}
	d.Mostrar(700, 50)
	if tabla.corrida == 0 || tabla.corrida != d.X() {
		t.Error("no se apunta lo que se ha corrido")
	}
	z := tabla.dentro[len(tabla.dentro)-1]
	if en := l.punto(z, 0); en.X < 0 || z.enSuPagina().X != z.x-tabla.corrida {
		t.Errorf("la última celda está en %v", en.X)
	}
	if en := c.montadas[z].Position(); en != fyne.NewPos(z.x, z.y) {
		t.Errorf("la última celda se pinta en %v", en)
	}
	if a, b := c.adorno(&pieza{clase: piezaCabecera}).(*canvas.Rectangle), c.adorno(&pieza{clase: piezaCelda}).(*canvas.Rectangle); a.FillColor == b.FillColor || b.FillColor != color.Transparent {
		t.Errorf("la cabecera va sobre %v y una celda, sobre %v", a.FillColor, b.FillColor)
	}
	if o := c.montadas[z].(*textoDeColumna); o.AccessibilityLabel() != celdas[13] || o.AccessibilityRole() != fyne.AccessibleRoleText {
		t.Errorf("se lee %q", o.AccessibilityLabel())
	}
}

// TestLasLetrasDeReservaVanEnSuRenglon: un trozo escrito entero con la letra de reserva se apoya
// donde los demás.
func TestLasLetrasDeReservaVanEnSuRenglon(t *testing.T) {
	l, c := unaPagina(t,
		motor.BloqueRefluido{Tipo: "P", Trozos: []motor.TrozoRefluido{{Texto: "A"}, {Texto: "∈", Cursiva: true}}},
		motor.BloqueRefluido{Tipo: "P", Trozos: trozos("A∈")})
	im := l.w.Canvas().Capture()
	escala := float32(im.Bounds().Dx()) / l.w.Canvas().Size().Width
	// abajo es el último píxel con tinta de la segunda letra, desde el borde de la pieza.
	abajo := func(z *pieza) (ultimo int) {
		en := fyne.CurrentApp().Driver().AbsolutePositionForObject(c.montadas[z])
		x0 := int((en.X + z.renglones[0].trazos[0].hueco(z, 0) + 12) * escala)
		for y := range int(z.alto * escala) {
			for x := range int(12 * escala) {
				if r, _, _, _ := im.At(x0+x, int(en.Y*escala)+y).RGBA(); r < 0x8000 {
					ultimo = y
				}
			}
		}
		return ultimo
	}
	a, b := abajo(c.hacer(1).leidas[0]), abajo(c.hacer(1).leidas[1])
	if a != b || a == 0 {
		t.Errorf("suelto acaba en %d y con los demás, en %d", a, b)
	}
}
