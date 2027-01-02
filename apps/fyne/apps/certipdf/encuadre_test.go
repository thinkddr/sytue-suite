// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// enLaVentana es por dónde se ve esa hoja: lo que hay desde el borde de la ventana hasta ella por
// cada lado, y por arriba.
func enLaVentana(p *Pantalla, n int) (izq, der, arriba float32) {
	h, d := p.hojas[n-1], p.desplazar
	izq = h.Position().X - d.Offset.X
	return izq, d.Size().Width - izq - h.Size().Width, h.Position().Y - d.Offset.Y
}

// El zoom se ajusta a la página que se está viendo, no a la primera, y pasar páginas no lo cambia.
func TestElZoomSeAjustaALaPaginaQueSeVe(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 5, veces: map[int]float64{3: 2}})
	p := l.p
	cabe := func(cuando string, n int) {
		t.Helper()
		if izq, der, _ := enLaVentana(p, n); lejosDe(izq, rellenoVisor) || lejosDe(der, rellenoVisor) {
			t.Errorf("%s, la página %d queda a %v y %v de los bordes; quiero %v", cuando, n, izq, der, rellenoVisor)
		}
	}
	cabe("al abrir", 1)
	p.IrA(3)
	p.pararSalto()
	p.desplazar.ScrollToOffset(fyne.NewPos(0, p.arriba(3)))
	p.PonerAjuste(AjusteAncho)
	cabe("al ajustarla", 3)
	if _, _, arriba := enLaVentana(p, 3); lejosDe(arriba, 0) {
		t.Errorf("se veía desde su principio y ahora queda a %v", arriba)
	}
	zoom := p.Zoom
	p.mover(p.arriba(4) - p.desplazar.Offset.Y)
	if p.PaginaActual != 4 || p.Zoom != zoom {
		t.Errorf("en la página %d el zoom pasa de %v a %v", p.PaginaActual, zoom, p.Zoom)
	}
	l.w.Resize(fyne.NewSize(900, 900))
	cabe("al estrechar la ventana", 3)
	p.PonerAjuste(AjustePagina)
	if _, alto := MedidaPapel(p.Contenido.Paginas[3], p.Zoom); lejosDe(alto, p.desplazar.Size().Height-margenAjuste) {
		t.Errorf("la página 4, entera, mide %v en una ventana de %v", alto, p.desplazar.Size().Height)
	}
	p.irSinApuntar(1)
	p.pararSalto()
	p.PonerAjuste(AjusteAncho)
	p.ponerGiro(90)
	cabe("girada", 1)
	p.ponerGiro(0)
	p.DosPaginas = true
	p.encuadrar()
	izq, _, _ := enLaVentana(p, 1)
	_, der, _ := enLaVentana(p, 2)
	if lejosDe(izq, rellenoVisor) || lejosDe(der, rellenoVisor) {
		t.Errorf("de dos en dos, quedan a %v y %v de los bordes; quiero %v", izq, der, rellenoVisor)
	}
	p.PaginaActual = 4 // va con la 3, que es la grande
	p.encuadrar()
	if izq, _, _ := enLaVentana(p, 3); lejosDe(izq, rellenoVisor) {
		t.Errorf("con una más grande al lado, esa queda a %v del borde; quiero %v", izq, rellenoVisor)
	}
}

// Al volver a un documento se ajusta a la página en la que se dejó.
func TestAlVolverSeAjustaALaPaginaDondeSeDejo(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 5, veces: map[int]float64{3: 2, 5: 3}})
	p := l.p
	p.Almacen = memoriaDePrueba{}
	p.IrA(3)
	p.pararSalto()
	p.encuadrar()
	doc := p.doc
	p.Abrir(doc)
	if p.ajustada != 0 {
		t.Errorf("empieza ajustado a la página %d", p.ajustada)
	}
	esperarQue(t, l.listo, "el sitio", func() bool { return p.sitioPuesto.Pagina == 3 })
	if izq, der, _ := enLaVentana(p, 3); p.PaginaActual != 3 || lejosDe(izq, rellenoVisor) || lejosDe(der, rellenoVisor) {
		t.Errorf("vuelve a la página %d, a %v y %v de los bordes; quiero %v", p.PaginaActual, izq, der, rellenoVisor)
	}
}

// Cambiar el zoom no mueve lo que se está viendo.
func TestAlCambiarElZoomSeSigueViendoLoMismo(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9})
	p := l.p
	p.Ajuste = AjusteLibre
	p.ponerZoom(3)
	h := p.hojas[4]
	donde := func() (x, y float32) {
		d := p.desplazar
		return (d.Offset.X + d.Size().Width/2 - h.Position().X) / h.Size().Width, (d.Offset.Y - h.Position().Y) / h.Size().Height
	}
	p.desplazar.ScrollToOffset(fyne.NewPos(h.Position().X+500, h.Position().Y+0.4*h.Size().Height))
	x, y := donde()
	for range 4 {
		p.CambiarZoom(0.15)
	}
	if x2, y2 := donde(); abs32(x-x2) > 0.005 || abs32(y-y2) > 0.005 || x < 0.55 {
		t.Errorf("se veía %v, %v de la página 5 y ahora %v, %v", x, y, x2, y2)
	}
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 0))
	p.CambiarZoom(0.15)
	if p.desplazar.Offset.Y != 0 {
		t.Errorf("desde el principio del documento baja a %v", p.desplazar.Offset.Y)
	}
}

// Una página que a ese zoom no admite el motor se dibuja a lo que admita, y las demás, al suyo.
func TestLaPaginaEnormeSeDibujaAOtraEscala(t *testing.T) {
	m := &motorDeColumna{total: 4, veces: map[int]float64{2: 5}}
	l := abrirLector(t, m)
	p := l.p
	p.Ajuste = AjusteLibre
	p.ponerZoom(3)
	p.redibujar()
	esperarQue(t, l.listo, "las cuatro", func() bool { return len(p.imagenes) == 4 })
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range []string{"1 a 3.00", "2 a 1.15", "3 a 3.00", "4 a 3.00"} {
		if !slices.Contains(m.dibujos, s) {
			t.Errorf("falta %q en %q", s, m.dibujos)
		}
	}
	if e := p.escalaDe(2); e < 1.15 || e > 1.16 {
		t.Errorf("de la segunda dice que es %v", e)
	}
}

// delMenuDeZoom abre el menú del tanto por ciento, y da sus elementos.
func delMenuDeZoom(t *testing.T, l *lectorEnColumna) (filas []*ui.ElementoMenu) {
	t.Helper()
	l.p.barra.Elegir(PestVer)
	l.w.Canvas().Focus(l.p.barra.porciento) // como lo deja un clic en la ventana
	test.Tap(l.p.barra.porciento)
	todos(l.w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, es := o.(*ui.ElementoMenu); es {
			filas = append(filas, e)
		}
	})
	if len(filas) != len(zoomsOfrecidos)+3 {
		t.Fatalf("el menú ofrece %d cosas", len(filas))
	}
	return filas
}

// pedirZoom elige esa del menú, y zoomElegido dice las que están marcadas.
func pedirZoom(t *testing.T, l *lectorEnColumna, texto string) {
	t.Helper()
	for _, e := range delMenuDeZoom(t, l) {
		if e.Texto == texto {
			test.Tap(e)
			return
		}
	}
	t.Fatalf("el menú no ofrece «%s»", texto)
}

func zoomElegido(t *testing.T, l *lectorEnColumna) (out []string) {
	t.Helper()
	for _, e := range delMenuDeZoom(t, l) {
		if e.Marcada {
			out = append(out, e.Texto)
		}
	}
	l.w.Canvas().Overlays().Remove(l.w.Canvas().Overlays().Top())
	if l.w.Canvas().Focused() != nil {
		t.Error("cerrado el menú, las teclas son del botón y no del documento")
	}
	return out
}

// Al contenido, lo que tiene la página llena la ventana y queda en medio.
func TestElZoomSeAjustaAlContenido(t *testing.T) {
	m := &motorDeColumna{total: 5, veces: map[int]float64{3: 2}, tinta: map[int]CajaSVG{
		1: {X: 100, Y: 200, Ancho: 300, Alto: 40}, 2: {X: 90, Y: 10, Ancho: 450, Alto: 700},
		3: {X: 200, Y: 100, Ancho: 800, Alto: 100}, 4: {},
	}}
	l := abrirLector(t, m)
	p := l.p
	alContenido := p.t("pdf.zoom.visible")
	// llena dice si va de `desde`, en la hoja n, a `hasta`, en la m.
	llena := func(cuando string, n int, desde float64, m int, hasta float64) {
		t.Helper()
		d := p.desplazar
		x0 := p.hojas[n-1].Position().X + float32(desde*p.Zoom) - d.Offset.X
		x1 := p.hojas[m-1].Position().X + float32(hasta*p.Zoom) - d.Offset.X
		if abs32(x0-margenAjuste/2) > 3 || abs32(d.Size().Width-x1-margenAjuste/2) > 3 {
			t.Errorf("%s, queda a %v y %v de los bordes; quiero %v (zoom %v)", cuando, x0, d.Size().Width-x1, margenAjuste/2, p.Zoom)
		}
	}
	hasta := func(que string, n int) {
		t.Helper()
		p.IrA(n)
		p.pararSalto()
		p.desplazar.ScrollToOffset(fyne.NewPos(p.desplazar.Offset.X, p.arriba(n)))
		p.alDesplazar()
		esperarQue(t, l.listo, que, func() bool { return p.imagenes[n] != nil })
	}
	esperarQue(t, l.listo, "la primera", func() bool { return p.imagenes[1] != nil })
	if q := zoomElegido(t, l); !slices.Equal(q, []string{p.t("pdf.zoom.width")}) {
		t.Errorf("nace con %q", q)
	}
	pedirZoom(t, l, alContenido)
	llena("al pedirlo", 1, 100, 1, 400)
	if q := zoomElegido(t, l); !slices.Equal(q, []string{alContenido}) || p.Ajuste != AjusteContenido {
		t.Errorf("queda puesto %q", q)
	}
	l.w.Resize(fyne.NewSize(1000, 900))
	llena("al estrechar la ventana", 1, 100, 1, 400)
	zoom := p.Zoom

	// Lo que se añada después en el margen no lo mueve hasta que se vuelva a pedir.
	m.mu.Lock()
	m.tinta[1] = CajaSVG{X: 10, Y: 200, Ancho: 390, Alto: 40}
	m.mu.Unlock()
	p.redibujar()
	esperarQue(t, l.listo, "la primera otra vez", func() bool { return p.imagenes[1] != nil })
	if p.Zoom != zoom {
		t.Errorf("con algo más en el margen, el zoom pasa de %v a %v", zoom, p.Zoom)
	}
	pedirZoom(t, l, alContenido)
	llena("al pedirlo otra vez", 1, 10, 1, 400)

	zoom = p.Zoom
	hasta("la tercera", 3)
	if p.Zoom != zoom {
		t.Errorf("al pasar de página, el zoom pasa de %v a %v", zoom, p.Zoom)
	}
	pedirZoom(t, l, alContenido)
	llena("en una más grande", 3, 200, 3, 1000)
	hasta("la cuarta", 4)
	pedirZoom(t, l, alContenido)
	if quiero := float64(p.desplazar.Size().Width-margenAjuste) / 600; math.Abs(p.Zoom-quiero) > 0.001 {
		t.Errorf("una en blanco va al %v; quiero %v, su ancho", p.Zoom, quiero)
	}

	// Y una que no se deja dibujar, tampoco con lo que viniera de camino.
	p.olvidarDibujos()
	delete(p.viejas, 3)
	p.fallidas[3] = true
	p.irSinApuntar(3)
	p.pararSalto()
	pedirZoom(t, l, alContenido)
	if quiero := float64(p.desplazar.Size().Width-margenAjuste) / 1200; math.Abs(p.Zoom-quiero) > 0.001 {
		t.Errorf("una que no se puede dibujar va al %v; quiero %v, su ancho", p.Zoom, quiero)
	}

	// Girada, lo que ocupa a lo ancho es lo que ocupaba a lo alto.
	hasta("la segunda", 2)
	pedirZoom(t, l, alContenido)
	llena("derecha", 2, 90, 2, 540)
	p.ponerGiro(90)
	llena("girada", 2, 800-710, 2, 800-10)
	p.ponerGiro(0)

	hasta("la primera", 1)
	p.barra.AlDosPaginas(true)
	llena("de dos en dos", 1, 10, 2, 540)
	p.barra.AlDosPaginas(false)
	if p.PaginaActual != 1 || lejosDe(p.hojas[0].Position().Y-p.desplazar.Offset.Y, 0) {
		t.Errorf("de vuelta a una, se ve la %d, a %v de su principio", p.PaginaActual, p.hojas[0].Position().Y-p.desplazar.Offset.Y)
	}
	llena("de vuelta a una", 1, 10, 1, 400)
	p.barra.AlDosPaginas(true)
	hasta("la quinta", 5) // va sola, y de su color entera
	pedirZoom(t, l, alContenido)
	llena("la última, sin pareja", 5, 0, 5, 600)
	hasta("las dos primeras", 1)
	pedirZoom(t, l, alContenido)
	p.ponerGiro(90)
	llena("de dos en dos y giradas", 1, 800-240, 2, 800-10)
}

// Sin el dibujo no se sabe qué tiene: se ajusta cuando llega.
func TestSeAjustaAlContenidoCuandoLlegaElDibujo(t *testing.T) {
	m := &motorDeColumna{total: 12, tinta: map[int]CajaSVG{9: {X: 100, Y: 200, Ancho: 300, Alto: 40}}}
	l := abrirLector(t, m)
	p := l.p
	p.Almacen = memoriaDePrueba{claveSitios: `[{"documento":"a","pagina":9,"ajuste":"contenido","zoom":1}]`}
	p.Abrir(p.doc)
	esperarQue(t, l.listo, "el sitio", func() bool { return p.sitioPuesto.Pagina == 9 })
	esperarQue(t, l.listo, "su dibujo", func() bool { return p.imagenes[9] != nil })
	if quiero := float64(p.desplazar.Size().Width-margenAjuste) / 300; p.Ajuste != AjusteContenido || math.Abs(p.Zoom-quiero) > 0.02 || p.PaginaActual != 9 {
		t.Errorf("en la %d va al %v; quiero %v", p.PaginaActual, p.Zoom, quiero)
	}
	if s := p.sitioDeAhora(); s.Ajuste != "contenido" {
		t.Errorf("se recuerda %+v", s)
	}
}

// En cuatro el zoom es de todas y se suelta, pero la que se mira queda con lo suyo en medio.
func TestEnCuatroSeAjustaAlContenidoDeLaQueSeMira(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 3, tinta: map[int]CajaSVG{1: {X: 300, Y: 200, Ancho: 200, Alto: 40}}})
	p := l.p
	esperarQue(t, l.listo, "la primera", func() bool { return p.imagenes[1] != nil })
	p.dividir(enCuatro)
	pedirZoom(t, l, p.t("pdf.zoom.visible"))
	d := p.desplazar
	if quiero := float64(d.Size().Width-margenAjuste) / 200; math.Abs(p.Zoom-quiero) > 0.02 || p.Ajuste != AjusteLibre {
		t.Fatalf("va al %v con el ajuste %v; quiero %v", p.Zoom, p.Ajuste, quiero)
	}
	if x := p.hojas[0].Position().X + float32(300*p.Zoom) - d.Offset.X; abs32(x-margenAjuste/2) > 3 {
		t.Errorf("empieza a %v del borde", x)
	}
	for i, v := range p.ventanas {
		if v.Zoom != p.Zoom {
			t.Errorf("la %d va al %v", i, v.Zoom)
		}
	}
}

// Del menú, un zoom puesto. Al 100 % la hoja mide lo que de verdad: 96 píxeles por pulgada.
func TestElMenuDelZoom(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 3})
	p := l.p
	deVerdad := "100 % · " + p.t("pdf.initial.actual")
	pedirZoom(t, l, deVerdad)
	if ancho, _ := MedidaPapel(p.Contenido.Paginas[0], p.Zoom); lejosDe(ancho, 800) || p.barra.porciento.Texto != "100%" {
		t.Errorf("a tamaño real, una de 600 puntos mide %v y dice %s", ancho, p.barra.porciento.Texto)
	}
	if q := zoomElegido(t, l); !slices.Equal(q, []string{deVerdad}) {
		t.Errorf("está puesto %q", q)
	}
	p.CambiarZoom(pasoZoom)
	if b := p.barra.porciento; b.Texto != "110%" || b.AccessibilityLabel() != p.t("pdf.ribbon.group.zoom")+": 110%" {
		t.Errorf("un paso más dice %q, y se llama %q", b.Texto, b.AccessibilityLabel())
	}
	if q := zoomElegido(t, l); len(q) != 0 {
		t.Errorf("al 110 %% está puesto %q", q)
	}
	// Leyendo en una columna es la letra, y no hay qué elegir.
	l.leer()
	if b := p.barra.porciento; !b.Inerte || b.Texto != "100%" {
		t.Errorf("en una columna dice %q", b.Texto)
	}
	p.PonerZoom(2)
	if p.letra() != 1 {
		t.Errorf("la letra pasa a %v", p.letra())
	}
}

// Los dos nuevos se encuentran por su nombre; el botón del tanto por ciento, no.
func TestElZoomEnLaPaleta(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 3, tinta: map[int]CajaSVG{1: {X: 100, Y: 200, Ancho: 300, Alto: 40}}})
	p := l.p
	esperarQue(t, l.listo, "la primera", func() bool { return p.imagenes[1] != nil })
	hacer := map[string]func(){}
	for _, c := range p.funciones() {
		if strings.HasSuffix(c.Rotulo, "%") {
			t.Errorf("se ofrece «%s»", c.Rotulo)
		}
		hacer[c.Rotulo] = c.Ejecutar
	}
	for clave, quiero := range map[string]float64{"pdf.initial.actual": zoomDe(100), "pdf.zoom.visible": float64(p.desplazar.Size().Width-margenAjuste) / 300} {
		f := hacer[p.t(clave)]
		if f == nil {
			t.Fatalf("no se encuentra «%s»", p.t(clave))
		}
		f()
		if math.Abs(p.Zoom-quiero) > 0.02 {
			t.Errorf("«%s» lo pone al %v; quiero %v", p.t(clave), p.Zoom, quiero)
		}
	}
}

// El zoom no se sale de sus límites, lo pida quien lo pida, y la barra dice el que hay.
func TestElZoomTieneTope(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 3, tinta: map[int]CajaSVG{1: {X: 100, Y: 200, Ancho: 10, Alto: 10}}})
	p := l.p
	esperarQue(t, l.listo, "la primera", func() bool { return p.imagenes[1] != nil })
	p.barra.Elegir(PestVer)
	va := func(que string, quiero float64) {
		t.Helper()
		if p.Zoom != quiero || p.barra.porciento.Texto != strconv.Itoa(porCiento(quiero))+"%" {
			t.Errorf("%s, va al %v y dice %s; quiero %v", que, p.Zoom, p.barra.porciento.Texto, quiero)
		}
	}
	p.PonerAjuste(AjusteContenido)
	va("al ajustar a una mancha", zoomMaximo)
	p.PonerZoom(1)
	p.PonerZoom(100)
	va("al pedir 100", zoomMaximo)
	p.PonerZoom(0.001)
	va("al pedir una milésima", zoomMinimo)
	medio := fyne.NewPos(200, 200)
	p.ampliarHasta(100, medio, medio)
	va("con un recuadro de nada", zoomMaximo)

	// Al cambiar la ventana, el ajuste cambia el zoom sin rehacer la barra.
	p.PonerAjuste(AjusteAncho)
	antes := p.Zoom
	l.w.Resize(fyne.NewSize(900, 800))
	if p.Zoom == antes {
		t.Fatal("la ventana cambia y el zoom no")
	}
	va("al estrechar la ventana", p.Zoom)
	// Un ajuste que da justo el 100 % sigue siendo ese ajuste, y el botón no se queda con el foco.
	p.barra.Zoom = zoomDe(100)
	if q := zoomElegido(t, l); !slices.Equal(q, []string{p.t("pdf.zoom.width")}) {
		t.Errorf("ajustado al ancho está puesto %q", q)
	}
	if f := l.w.Canvas().Focused(); f != nil {
		t.Errorf("tras el menú, el foco se queda en %T", f)
	}

	// En una columna no hay zoom que poner, ni en la paleta: al salir sigue el de antes.
	l.leer()
	antes = p.Zoom
	p.PonerZoom(2)
	if p.Ajuste != AjusteAncho || p.Zoom != antes {
		t.Errorf("leyendo en una columna pasa a %v, al %v", p.Ajuste, p.Zoom)
	}
	for _, c := range p.funciones() {
		if c.Rotulo == p.t("pdf.zoom.visible") || c.Rotulo == p.t("pdf.initial.actual") {
			t.Errorf("leyendo en una columna se ofrece «%s»", c.Rotulo)
		}
	}
}

// Ampliar hasta 6400 % funciona desde el menú y acota los rasters de pantalla y del motor sin OOM.
func TestAmpliarHasta6400SinDesbordarMemoria(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 2})
	p := l.p
	esperarQue(t, l.listo, "la primera", func() bool { return p.imagenes[1] != nil })

	// Elegir 6400 % desde el menú de zoom.
	pedirZoom(t, l, "6400 %")
	if porCiento(p.Zoom) != 6400 || p.barra.porciento.Texto != "6400%" {
		t.Fatalf("al pedir 6400 %%, zoom=%v (%d %%) y barra=%q", p.Zoom, porCiento(p.Zoom), p.barra.porciento.Texto)
	}
	if q := zoomElegido(t, l); !slices.Equal(q, []string{"6400 %"}) {
		t.Errorf("en el menú al 6400 %% está marcado %q", q)
	}

	// acotarEscala y acotarRaster mantienen las dimensiones de mapa de bits en límites seguros.
	pg := Pagina{Ancho: 595, Alto: 842}
	esc := acotarEscala(p.Zoom*2, pg)
	if esc > 16 || (pg.Ancho*esc)*(pg.Alto*esc) > pixelesMaximo {
		t.Errorf("acotarEscala al 6400 %% desborda: escala=%v, px=%v", esc, (pg.Ancho*esc)*(pg.Alto*esc))
	}
	rw, rh := acotarRaster(int(pg.Ancho*p.Zoom), int(pg.Alto*p.Zoom))
	if rw <= 0 || rh <= 0 || rw > 8192 || rh > 8192 || int64(rw)*int64(rh) > pixelesMaximo {
		t.Errorf("acotarRaster al 6400 %% desborda: %dx%d (%d px)", rw, rh, int64(rw)*int64(rh))
	}
	// La hoja a 6400 % genera el raster acotado sin desbordar memoria.
	img := p.hojas[0].generar(int(pg.Ancho*p.Zoom), int(pg.Alto*p.Zoom))
	if int64(img.Bounds().Dx())*int64(img.Bounds().Dy()) > pixelesMaximo {
		t.Errorf("Hoja.generar al 6400 %% devuelve %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
}

// Lo que se estaba dibujando y ya no se va a ver se deja de dibujar: al cambiar de escala y al salir
// del documento. Lo que se pide después llega igual.
//
// VISTO EN ROJO (2026-12-30): se acababan páginas de decenas de megas para tirarlas, y en ci-desktop
// CertiPDF se quedó sin memoria.
func TestLoQueYaNoValeSeDejaDeDibujar(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	p.redibujar()
	de := p.ctxTanda
	if de == nil || de.Err() != nil {
		t.Fatal("lo que se acaba de pedir no se está dibujando")
	}
	p.redibujar()
	if de.Err() == nil {
		t.Error("al volver a pedirlas, las de antes se siguen dibujando")
	}
	hasta(t, func() bool { return p.imagenes[1] != nil && p.imagenes[2] != nil && len(p.pidiendo) == 0 })
	if p.Error != "" || len(p.fallidas) > 0 {
		t.Errorf("dejarlo a medias se cuenta como un fallo: %q, %v", p.Error, p.fallidas)
	}

	p.redibujar()
	de = p.ctxTanda
	p.dejarDocumento()
	if de.Err() == nil {
		t.Error("al salir del documento se siguen dibujando sus páginas")
	}
}
