// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Las páginas de los dos documentos, cada una al lado de la suya, con lo que cambia marcado encima.
// Es el `PaginasComparadas.tsx` de la web: solo existen las filas que se ven, y hay un solo
// desplazamiento para los dos. A lo ancho, las columnas se quedan quietas y son las hojas las que se
// corren, las dos lo mismo: si no, al ampliar se vería un documento o el otro.

const (
	altoDelNombre float32 = 1.75 * tema.Rem
	huecoDeFilas  float32 = 20
	// margenComparado es el de los lados y el de entre las dos columnas.
	margenComparado float32 = 12
	// cabenDos: por debajo, un documento cada vez.
	cabenDos float32 = 640
	// aireDeLaRaya es lo que hay alrededor de una raya para atinar.
	aireDeLaRaya float32 = 5
)

type paginasComparadas struct {
	v         *vistaComparada
	desplazar *container.Scroll
	suelo     *sueloComparado
	caja      fyne.Size
	medidas   medidasComparadas
	filas     map[int][]*celdaComparada
	// dibujos son los del abierto y los del otro: al cambiarlos de lado no se vuelven a pedir.
	dibujos [2]*dibujosComparados
}

func nuevasPaginasComparadas(v *vistaComparada) *paginasComparadas {
	g := &paginasComparadas{v: v, filas: map[int][]*celdaComparada{}}
	x := v.x
	g.dibujos[0] = nuevosDibujos(v, v.p.Contenido.Paginas, func(ctx context.Context, desde, hasta int, escala float64) (map[int]image.Image, error) {
		return x.abierto.dibujar(ctx, desde, hasta, escala, x.abierto.pdf.RenderPNG)
	})
	g.dibujos[1] = nuevosDibujos(v, v.otro.Paginas, x.dibujar)
	g.suelo = &sueloComparado{g: g, dentro: container.NewWithoutLayout()}
	g.suelo.ExtendBaseWidget(g.suelo)
	g.desplazar = container.NewScroll(g.suelo)
	g.desplazar.OnScrolled = func(fyne.Position) { g.mirar() }
	return g
}

func (g *paginasComparadas) objeto() fyne.CanvasObject {
	return container.New(cajaDePaginas{g}, ui.NuevoLiso("bg-subtle"), container.NewThemeOverride(g.desplazar, temaVisor{}))
}

// cajaDePaginas se entera de lo que mide.
type cajaDePaginas struct{ g *paginasComparadas }

func (cajaDePaginas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (c cajaDePaginas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
	if t != c.g.caja && t.Width > 0 && t.Height > 0 {
		c.g.medir(func() { c.g.caja = t }, nil)
	}
}

func (g *paginasComparadas) una() bool { return g.caja.Width < cabenDos }

// columna es lo que mide cada una.
func (g *paginasComparadas) columna() float32 {
	if g.una() {
		return max(0, g.caja.Width-2*margenComparado)
	}
	return max(0, (g.caja.Width-3*margenComparado)/2)
}

// ancho es lo que ocupa a lo ancho lo que se corre en cada columna.
func (g *paginasComparadas) ancho() float32 {
	return g.columna() * max(1, float32(g.v.aumento))
}

func (g *paginasComparadas) lados() []ladoComparado {
	if g.una() {
		return []ladoComparado{g.v.lado}
	}
	return losDosLados
}

// medir hace un cambio del tamaño dejando quieto lo que hay en ese punto de la ventana. Sin decir
// cuál, el cambio en que se está mientras se vea: al ampliar no se pierde.
func (g *paginasComparadas) medir(cambia func(), en *fyne.Position) {
	primera := g.caja.Width == 0
	off, columna := g.desplazar.Offset, g.columna()
	quieto := fyne.NewPos(columna/2, 0)
	aLoAncho := en != nil
	if en != nil {
		quieto = *en
	} else if p := g.elegidaALaVista(); p != nil {
		quieto, aLoAncho = *p, true
	}
	q := g.medidas.puntoEn(off.Y + quieto.Y)
	parte := float32(0.5)
	if a := g.ancho(); a > 0 {
		parte = (off.X + quieto.X) / a
	}
	cambia()
	var paginas [2][]Pagina
	for _, l := range losDosLados {
		paginas[l] = g.v.paginasDe(l)
	}
	g.medidas = medirFilas(g.v.k.Filas, paginas, g.columna()*float32(g.v.aumento))
	if !aLoAncho {
		quieto.X = g.columna() / 2
	}
	g.rehacer()
	if primera {
		g.llevar(g.v.actual, nil)
		return
	}
	g.irA(fyne.NewPos(parte*g.ancho()-quieto.X, g.medidas.alturaDe(q)-quieto.Y))
}

// rehacer vuelve a hacer lo que se ve: ha cambiado lo que hay en las filas, o lo que miden.
func (g *paginasComparadas) rehacer() {
	clear(g.filas)
	g.suelo.dentro.Objects = nil
	g.desplazar.Refresh()
	g.mirar()
}

func (g *paginasComparadas) irA(p fyne.Position) {
	m := g.suelo.MinSize()
	p.X = min(max(p.X, 0), max(m.Width-g.caja.Width, 0))
	p.Y = min(max(p.Y, 0), max(m.Height-g.caja.Height, 0))
	g.desplazar.ScrollToOffset(p)
	g.mirar()
}

// mirar pone las filas que asoman, con media ventana por delante y por detrás para que al llegar ya
// estén, y pide los dibujos que falten.
func (g *paginasComparadas) mirar() {
	if g.columna() == 0 || len(g.medidas.escalas) == 0 {
		return
	}
	y := g.desplazar.Offset.Y
	ini, fin := g.medidas.entre(y-g.caja.Height/2, y+g.caja.Height*1.5)
	cambia := false
	for i := range g.filas {
		if i < ini || i >= fin {
			delete(g.filas, i)
			cambia = true
		}
	}
	for i := ini; i < fin; i++ {
		if g.filas[i] == nil {
			for _, l := range g.lados() {
				g.filas[i] = append(g.filas[i], g.celda(i, l))
			}
			cambia = true
		}
	}
	if cambia {
		g.suelo.dentro.Objects = g.suelo.dentro.Objects[:0]
		for i := ini; i < fin; i++ {
			for _, c := range g.filas[i] {
				g.suelo.dentro.Add(c.recorte)
			}
		}
	}
	g.colocar()
	g.dibujar()
}

func (g *paginasComparadas) colocar() {
	off, columna, ancho := g.desplazar.Offset, g.columna(), g.ancho()
	for i, celdas := range g.filas {
		cima := g.medidas.cimas[i]
		alto := g.medidas.cimas[i+1] - cima - huecoDeFilas
		for k, c := range celdas {
			c.recorte.Move(fyne.NewPos(off.X+margenComparado+float32(k)*(columna+margenComparado), cima))
			c.recorte.Resize(fyne.NewSize(columna, alto))
			c.colocar(fyne.NewSize(columna, alto), off.X, max(off.Y-cima-altoDelNombre, 0), ancho)
		}
	}
}

// dibujar pide lo que se ve y falta, y suelta lo demás.
func (g *paginasComparadas) dibujar() {
	densidad := g.v.p.escalaDelLienzo()
	var quiero [2]map[int]float64
	for _, l := range losDosLados {
		quiero[l] = map[int]float64{}
	}
	for i, celdas := range g.filas {
		for _, c := range celdas {
			if c.hoja != nil {
				quiero[g.v.cual(c.lado)][c.hoja.Numero()] = acotarEscala(float64(g.medidas.escalas[i])*densidad, c.hoja.pagina)
			}
		}
	}
	for n, d := range g.dibujos {
		d.querer(quiero[n])
	}
}

// repintar pone los dibujos que han llegado.
func (g *paginasComparadas) repintar() {
	for _, celdas := range g.filas {
		for _, c := range celdas {
			c.pintar()
		}
	}
	g.colocar()
}

// elegir marca otro cambio.
func (g *paginasComparadas) elegir() {
	for _, celdas := range g.filas {
		for _, c := range celdas {
			cambia := false
			for _, m := range c.marcas {
				if es := m.cual == g.v.actual; m.elegida != es {
					m.elegida, cambia = es, true
					m.Refresh()
				}
			}
			if cambia {
				c.apilar()
				c.dentro.Refresh()
			}
		}
	}
}

// ---- Ir a un cambio ----

// llevar lo deja a la vista; con lado, donde está en ese documento.
func (g *paginasComparadas) llevar(cual int, lado *ladoComparado) {
	v := g.v
	if g.columna() == 0 || cual < 0 || cual >= len(v.k.cambios) {
		return
	}
	c := &v.k.cambios[cual]
	l := c.principal()
	if lado != nil {
		l = *lado
	}
	fila := c.filas[l]
	if fila < 0 {
		return
	}
	if v.lado != l {
		v.lado = l
		if g.una() {
			g.rehacer()
		}
	}
	cima := g.medidas.cimas[fila]
	a, suya, hay := g.cajaEnFila(c, fila, l)
	if !hay {
		g.irA(fyne.NewPos(g.desplazar.Offset.X, cima))
		return
	}
	off := g.desplazar.Offset
	arriba, abajo := a.Y, a.Y+a.Alto
	if alto := float64(g.caja.Height); arriba < float64(off.Y+altoDelNombre) || abajo > float64(off.Y+g.caja.Height-altoDelNombre) {
		if a.Alto < alto-2*float64(altoDelNombre) {
			off.Y = float32((arriba + abajo - alto) / 2)
		} else {
			off.Y = float32(suya.Y - alto/5)
		}
	}
	if izq, der := float32(suya.X), float32(suya.X+suya.Ancho); izq < off.X || der > off.X+g.columna() {
		off.X = min(izq-margenComparado, (izq+der-g.columna())/2)
	}
	g.irA(off)
}

// cajaEnFila es lo que se ve del cambio en esa fila, en los dos lados, y lo de ese: en píxeles desde
// donde empieza todo, y desde el borde de su columna.
func (g *paginasComparadas) cajaEnFila(c *cambioVisto, fila int, l ladoComparado) (todo, suya CajaSVG, hay bool) {
	escala, cima := float64(g.medidas.escalas[fila]), float64(g.medidas.cimas[fila]+altoDelNombre)
	for _, k := range g.lados() {
		n := paginaDe(g.v.k.Filas[fila], k)
		var zonas [][4]float64
		for _, s := range c.de(k).Sitios {
			if s.Pagina == n {
				zonas = append(zonas, s.Zonas...)
			}
		}
		if n == 0 || len(zonas) == 0 {
			continue
		}
		p := g.v.pagina(k, n)
		x := cajaDeZonas(p, zonas)
		x = CajaSVG{x.X*escala + float64(g.sangria(p, float32(escala))), x.Y*escala + cima, x.Ancho * escala, x.Alto * escala}
		if !hay {
			todo, suya, hay = x, x, true
			continue
		}
		if k == l {
			suya = x
		}
		abajo := max(todo.Y+todo.Alto, x.Y+x.Alto)
		todo.Y = min(todo.Y, x.Y)
		todo.Alto = abajo - todo.Y
	}
	return todo, suya, hay
}

// sangria centra una página más estrecha que lo que se corre.
func (g *paginasComparadas) sangria(p Pagina, escala float32) float32 {
	return max(0, (g.ancho()-float32(p.Ancho)*escala)/2)
}

// elegidaALaVista es en qué punto de la ventana está el centro del cambio en que se está, y nil si
// no se ve. A lo ancho, dentro de su columna.
func (g *paginasComparadas) elegidaALaVista() *fyne.Position {
	off := g.desplazar.Offset
	for i, celdas := range g.filas {
		for _, c := range celdas {
			for _, m := range c.marcas {
				if !m.elegida {
					continue
				}
				s := m.Size()
				p := c.dentro.Position().Add(m.Position()).AddXY(s.Width/2, s.Height/2+g.medidas.cimas[i]-off.Y)
				if p.Y > 0 && p.Y < g.caja.Height && p.X > 0 && p.X < g.columna() {
					return &p
				}
			}
		}
	}
	return nil
}

// ---- El suelo ----

// sueloComparado es lo que se desplaza. Con Ctrl, la rueda amplía.
type sueloComparado struct {
	widget.BaseWidget
	g      *paginasComparadas
	dentro *fyne.Container
}

func (s *sueloComparado) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(s.dentro)
}

func (s *sueloComparado) MinSize() fyne.Size {
	s.ExtendBaseWidget(s)
	g := s.g
	if len(g.medidas.cimas) == 0 {
		return fyne.Size{}
	}
	return fyne.NewSize(g.caja.Width+g.ancho()-g.columna(), g.medidas.alto()+huecoDeFilas)
}

func (s *sueloComparado) Scrolled(e *fyne.ScrollEvent) {
	g := s.g
	if d, ok := fyne.CurrentApp().Driver().(desktop.Driver); !ok || d.CurrentKeyModifiers()&fyne.KeyModifierShortcutDefault == 0 || e.Scrolled.DY == 0 {
		g.desplazar.Scrolled(e)
		return
	}
	en := e.Position.Subtract(g.desplazar.Offset).SubtractXY(margenComparado, 0)
	if c := g.columna(); en.X > c && !g.una() {
		en.X -= c + margenComparado
	}
	// El panel táctil manda decenas de giros pequeños por gesto, y una rueda uno grande.
	g.v.acercar(g.v.aumento*min(1.25, max(0.8, math.Exp(float64(e.Scrolled.DY)/200))), &en)
}

// ---- Los dibujos ----

type dibujoComparado struct {
	img    image.Image
	escala float64
	fallo  bool
}

// dibujosComparados son los de las páginas de un documento que se ven. Se pide un lote cada vez.
type dibujosComparados struct {
	v       *vistaComparada
	paginas []Pagina
	pedir   func(ctx context.Context, desde, hasta int, escala float64) (map[int]image.Image, error)
	hechos  map[int]*dibujoComparado
	quiero  map[int]float64
	enVuelo bool
}

func nuevosDibujos(v *vistaComparada, paginas []Pagina, pedir func(context.Context, int, int, float64) (map[int]image.Image, error)) *dibujosComparados {
	return &dibujosComparados{v: v, paginas: paginas, pedir: pedir, hechos: map[int]*dibujoComparado{}}
}

func (d *dibujosComparados) falta(n int) bool {
	escala, ok := d.quiero[n]
	return ok && (d.hechos[n] == nil || d.hechos[n].escala != escala)
}

// querer dice qué páginas se ven y a qué escala.
func (d *dibujosComparados) querer(quiero map[int]float64) {
	d.quiero = quiero
	for n := range d.hechos {
		if _, ok := quiero[n]; !ok {
			delete(d.hechos, n)
		}
	}
	if d.enVuelo {
		return
	}
	desde := 0
	for n := range quiero {
		if d.falta(n) && (desde == 0 || n < desde) {
			desde = n
		}
	}
	if desde == 0 {
		return
	}
	escala, hasta := quiero[desde], desde
	for hasta-desde+1 < api.PDFMaxPNGPorLote && d.falta(hasta+1) && quiero[hasta+1] == escala {
		hasta++
	}
	d.enVuelo = true
	v := d.v
	go func() {
		ctx, parar := context.WithTimeout(v.ctx, plazo)
		defer parar()
		imagenes, err := d.pedir(ctx, desde, hasta, escala)
		fyne.Do(func() {
			defer v.p.avisarRed()
			if d.enVuelo = false; v.cerrada {
				return
			}
			for n := desde; n <= hasta; n++ {
				x := &dibujoComparado{img: imagenes[n], escala: escala}
				if antes := d.hechos[n]; (err != nil || x.img == nil) && antes != nil {
					x.img = antes.img // a otra escala, pero se lee
				}
				x.fallo = x.img == nil
				d.hechos[n] = x
			}
			v.paginas.repintar()
			v.paginas.dibujar()
		})
	}()
}

// ---- Una página ----

// celdaComparada es una página con su nombre encima, o por qué ahí no hay ninguna.
type celdaComparada struct {
	g    *paginasComparadas
	lado ladoComparado
	fila int
	// recorte es la columna; dentro es lo que se corre a lo ancho.
	recorte *container.Clip
	dentro  *fyne.Container
	nombre  fyne.CanvasObject
	hoja    *Hoja
	marcas  []*marcaComparada
	otraVez *Accion
	// Sin página.
	hueco *ui.BordeDiscontinuo
	dice  *ui.Parrafo
}

func (g *paginasComparadas) celda(i int, l ladoComparado) *celdaComparada {
	v, f := g.v, g.v.k.Filas[i]
	c := &celdaComparada{g: g, lado: l, fila: i, dentro: container.NewWithoutLayout()}
	fijo := container.NewWithoutLayout()
	c.recorte = container.NewClip(fijo)
	n := paginaDe(f, l)
	if n == 0 {
		clave := "pdf.compare.pageLonger"
		if f.Nueva {
			clave = "pdf.compare.pageMissing"
		}
		c.hueco = ui.NuevoBordeDiscontinuo(tema.Borde, tema.RadioSM, "border-strong")
		c.dice = ui.NuevoParrafo(v.p.t(clave), tema.TextoXS, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		c.dice.Alineacion = fyne.TextAlignCenter
		fijo.Objects = []fyne.CanvasObject{c.hueco, c.dice}
		return c
	}
	pagina := v.pagina(l, n)
	c.nombre = c.rotulos(n, f)
	c.hoja = NuevaHoja(pagina, float64(g.medidas.escalas[i]), HojaCargando, v.p.t("pdf.page.loading"), nil)
	c.hoja.soloPapel, c.hoja.papel = true, v.p.papel
	c.hoja.nombre = v.p.tv("pdf.page.n", i18n.Vars{"n": v.nombrePagina(l, n)})
	c.otraVez = NuevaAccion(v.p.t("pdf.retry"), func() {
		delete(g.dibujos[v.cual(l)].hechos, n)
		c.pintar()
		g.dibujar()
	})
	c.otraVez.ConBorde().Fondo = "surface" // el papel no va con el tema
	paraElDedo(c.otraVez)
	for _, m := range v.k.enPagina[l][n] {
		if x := &v.k.cambios[m.cual]; !v.ocultas[x.filtro] {
			for _, z := range m.zonas {
				c.marcas = append(c.marcas, nuevaMarcaComparada(v, m.cual, RectEnSVG(pagina, z)))
			}
		}
	}
	c.apilar()
	fijo.Objects = []fyne.CanvasObject{c.nombre, c.dentro}
	c.pintar()
	return c
}

// apilar pone las marcas sobre la hoja, la elegida la última: que otra no la tape.
func (c *celdaComparada) apilar() {
	c.dentro.Objects = []fyne.CanvasObject{c.hoja}
	for _, elegida := range []bool{false, true} {
		for _, m := range c.marcas {
			if m.elegida == elegida {
				c.dentro.Objects = append(c.dentro.Objects, m)
			}
		}
	}
	c.dentro.Objects = append(c.dentro.Objects, c.otraVez)
}

func (c *celdaComparada) rotulos(n int, f motor.FilaComparada) fyne.CanvasObject {
	v := c.g.v
	objs := []fyne.CanvasObject{ui.NuevoRotulo(v.p.tv("pdf.page.n", i18n.Vars{"n": v.nombrePagina(c.lado, n)}), tema.TextoXS, ui.Normal, "text-muted")}
	if f.Nueva {
		hace := seAnade
		if c.lado == elPrimero {
			hace = seQuita
		}
		objs = append(objs, ui.NuevoRotulo(v.p.t(claveDeLaPagina(hace)), tema.TextoXS, ui.Medio, marcasDeCambio[hace].tinta))
	}
	sin := v.k.SinTextoB
	if c.lado == elPrimero {
		sin = v.k.SinTextoA
	}
	if slices.Contains(sin, n) {
		objs = append(objs, ui.NuevoRotulo(v.p.t("pdf.compare.noText"), tema.TextoXS, ui.Normal, "warning-text"))
	}
	return container.New(filaCentrada{tema.Espacio(2)}, objs...)
}

func (c *celdaComparada) pintar() {
	if c.hoja == nil {
		return
	}
	p := c.g.v.p
	d := c.g.dibujos[c.g.v.cual(c.lado)].hechos[c.hoja.Numero()]
	switch {
	case d == nil:
		c.hoja.PonerImagen(nil, "", p.t("pdf.page.loading"))
	case d.fallo:
		c.hoja.PonerImagen(nil, p.t("pdf.page.failed"), "")
	case c.hoja.imagen != d.img:
		c.hoja.PonerImagen(d.img, "", "")
	}
	c.otraVez.Hidden = d == nil || !d.fallo
}

// colocar reparte la celda: corrido es lo que se han corrido las hojas, y bajado, lo que ya no se ve
// de ella por arriba.
func (c *celdaComparada) colocar(t fyne.Size, corrido, bajado, ancho float32) {
	if c.hoja == nil {
		c.hueco.Move(fyne.NewPos(0, altoDelNombre))
		c.hueco.Resize(fyne.NewSize(t.Width, max(t.Height-altoDelNombre, 0)))
		c.dice.A(max(t.Width-2*tema.Espacio(4), 0))
		m := c.dice.MinSize()
		c.dice.Resize(m)
		tope := max(t.Height-m.Height-tema.Espacio(8), altoDelNombre)
		c.dice.Move(fyne.NewPos((t.Width-m.Width)/2, min(altoDelNombre+bajado+tema.Espacio(8), tope)))
		return
	}
	escala := c.g.medidas.escalas[c.fila]
	nombre := c.nombre.MinSize()
	c.nombre.Resize(nombre)
	c.nombre.Move(fyne.NewPos(0, (altoDelNombre-nombre.Height)/2))
	c.dentro.Move(fyne.NewPos(max(0, (ancho-float32(c.hoja.pagina.Ancho)*escala)/2)-corrido, altoDelNombre))
	papel := fyne.NewSize(float32(c.hoja.pagina.Ancho)*escala, float32(c.hoja.pagina.Alto)*escala)
	c.dentro.Resize(papel)
	c.hoja.Resize(papel)
	for _, m := range c.marcas {
		m.colocar(escala)
	}
	if b := c.otraVez.MinSize(); c.otraVez.Visible() {
		c.otraVez.Resize(b)
		c.otraVez.Move(fyne.NewPos((papel.Width-b.Width)/2, papel.Height/2+tema.TextoXS.Linea))
	}
}

// ---- Las marcas ----

// marcaComparada es lo que cambia, sobre la página. La lista es la que se recorre con el teclado.
type marcaComparada struct {
	widget.BaseWidget
	v       *vistaComparada
	cual    int
	caja    CajaSVG
	elegida bool
}

var (
	_ fyne.Tappable      = (*marcaComparada)(nil)
	_ fyne.Accessible    = (*marcaComparada)(nil)
	_ desktop.Cursorable = (*marcaComparada)(nil)
)

func nuevaMarcaComparada(v *vistaComparada, cual int, caja CajaSVG) *marcaComparada {
	m := &marcaComparada{v: v, cual: cual, caja: caja, elegida: cual == v.actual}
	m.ExtendBaseWidget(m)
	return m
}

func (m *marcaComparada) Tapped(*fyne.PointEvent) { m.v.elegir(m.cual) }
func (m *marcaComparada) Cursor() desktop.Cursor  { return desktop.PointerCursor }
func (m *marcaComparada) MinSize() fyne.Size      { return fyne.Size{} }

func (m *marcaComparada) AccessibilityLabel() string {
	return m.v.k.cambios[m.cual].enUnaFrase(m.v.p.t)
}

func (m *marcaComparada) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// raya es por donde iría algo, sin sitio que ocupar.
func (m *marcaComparada) raya() bool { return m.caja.Ancho == 0 || m.caja.Alto == 0 }

func (m *marcaComparada) colocar(escala float32) {
	pos := fyne.NewPos(float32(m.caja.X)*escala, float32(m.caja.Y)*escala)
	tam := fyne.NewSize(float32(m.caja.Ancho)*escala, float32(m.caja.Alto)*escala)
	if m.raya() {
		pos = pos.SubtractXY(aireDeLaRaya+1, aireDeLaRaya+1)
		tam = tam.Max(fyne.NewSize(2, 2)).AddWidthHeight(2*aireDeLaRaya, 2*aireDeLaRaya)
	}
	m.Move(pos)
	m.Resize(tam)
}

func (m *marcaComparada) CreateRenderer() fyne.WidgetRenderer {
	c := &m.v.k.cambios[m.cual]
	tinta := tema.Color(marcasDeCambio[c.Hace].color, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r := &marcaRenderer{m: m, fondo: canvas.NewRectangle(tinta), aro: canvas.NewRectangle(color.Transparent)}
	r.aro.StrokeColor, r.aro.StrokeWidth = tinta, 2
	if !m.raya() {
		r.deTexto = c.Tipo == "texto"
		lados := 4
		if r.deTexto {
			lados = 1
		}
		for range lados {
			r.lados = append(r.lados, trazoDeMarca(tinta, c.Hace))
		}
		if c.Hace == seQuita && !r.deTexto {
			r.cruza = canvas.NewLine(tinta)
			r.cruza.StrokeWidth = 2
		}
	}
	r.Refresh()
	return r
}

type marcaRenderer struct {
	m          *marcaComparada
	fondo, aro *canvas.Rectangle
	// lados son los de alrededor o, si es texto, la raya de debajo; tachado, la de en medio.
	lados   []*canvas.Raster
	cruza   *canvas.Line
	deTexto bool
}

func (r *marcaRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *marcaRenderer) Destroy()           {}

func (r *marcaRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.fondo}
	for _, l := range r.lados {
		objs = append(objs, l)
	}
	if r.cruza != nil {
		objs = append(objs, r.cruza)
	}
	return append(objs, r.aro)
}

func (r *marcaRenderer) Layout(t fyne.Size) {
	poner := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(w, h))
	}
	if r.m.raya() {
		poner(r.fondo, aireDeLaRaya, aireDeLaRaya, t.Width-2*aireDeLaRaya, t.Height-2*aireDeLaRaya)
	} else {
		poner(r.fondo, 0, 0, t.Width, t.Height)
	}
	poner(r.aro, -2, -2, t.Width+4, t.Height+4)
	switch {
	case r.deTexto && r.m.v.k.cambios[r.m.cual].Hace == seQuita:
		poner(r.lados[0], 0, t.Height/2-1, t.Width, 2)
	case r.deTexto:
		poner(r.lados[0], 0, t.Height, t.Width, 2)
	case len(r.lados) > 0:
		poner(r.lados[0], 0, 0, t.Width, 2)
		poner(r.lados[1], 0, t.Height-2, t.Width, 2)
		poner(r.lados[2], 0, 0, 2, t.Height)
		poner(r.lados[3], t.Width-2, 0, 2, t.Height)
	}
	if r.cruza != nil {
		r.cruza.Position1, r.cruza.Position2 = fyne.NewPos(0, t.Height), fyne.NewPos(t.Width, 0)
	}
}

func (r *marcaRenderer) Refresh() {
	tinta := r.aro.StrokeColor.(color.NRGBA) //nolint:errcheck,forcetypeassert // se la pone CreateRenderer
	if !r.m.raya() {
		tinta.A = 0x2e
		if r.m.elegida {
			tinta.A = 0x55
		}
	}
	r.fondo.FillColor = tinta
	r.aro.Hidden = !r.m.elegida
	r.Layout(r.m.Size())
	canvas.Refresh(r.m)
}

// trazoDeMarca es una raya de dos píxeles: seguida, a trazos lo que cambia y de puntos lo que se
// mueve.
func trazoDeMarca(tinta color.NRGBA, hace string) *canvas.Raster {
	trazo, periodo := 1, 1
	switch hace {
	case seCambia:
		trazo, periodo = 3, 5
	case seMueve:
		trazo, periodo = 1, 2
	}
	return canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		if grueso := max(min(w, h), 1); max(x, y)%(periodo*grueso) >= trazo*grueso {
			return color.NRGBA{}
		}
		return tinta
	})
}
