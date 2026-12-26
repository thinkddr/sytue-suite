// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// «Leer en una columna»: el documento como texto seguido, al ancho de la ventana y con la letra
// del tamaño que se quiera. Lo que dice cada página lo lee el motor (`op: refluido`) por tandas;
// aquí se coloca (refluidomaqueta.go), se monta solo lo que está cerca de lo que se ve y se
// guarda el sitio: qué es lo primero que se está leyendo, y no a qué altura cae, que cambia con
// la letra, con el ancho y con cada página que llega.

// columna es la vista. Existe desde la primera vez que se pone y hasta que cambia el documento:
// quitarla y volver a ponerla no lee nada dos veces.
type columna struct {
	p      *Pantalla
	puesta bool

	// leidas son las páginas que ha dado el motor, por su número, y fallidas, las que no: de
	// esas se enseña el dibujo. vez cambia con el documento: lo que llega del de antes no vale.
	leidas             map[int]*motor.PaginaRefluida
	pidiendo, fallidas map[int]bool
	pedidas, vez       int

	// reconoce: hay con qué sacar el texto de un escaneo. Se pregunta al ver el primero.
	preguntado, reconoce bool

	medidor medidor
	// hechas son las páginas colocadas a la letra y el ancho de ahora; altos, lo que miden las
	// que se han llegado a colocar, y arribas, dónde empieza cada una y dónde acaba la última.
	hechas         map[int]*paginaHecha
	altos, arribas []float32

	desplazar *container.Scroll
	lienzo    *lienzoDeColumna
	// vista es la ventana con la que se ha colocado, y papel, con el que se ha pintado.
	vista fyne.Size
	papel papel
	// poniendo: el desplazamiento que llega es de aquí y no de quien lee.
	poniendo bool

	ancla ancla
	// entrada es dónde estaba la página al entrar: sin haberse movido, se vuelve ahí mismo.
	entrada fyne.Position
	movida  bool

	montadas map[*pieza]fyne.CanvasObject
	enfocada *pieza
	// desde y hasta son los extremos de lo seleccionado, en el orden en que se marcaron.
	desde, hasta posicion
	dibujos      dibujosDeColumna
	// hallados es lo buscado que hay en cada página, por piezas.
	hallados map[int]map[*pieza][]hallado
}

// paginaHecha es una página colocada. Si es provisional, está por leer y su alto es estimado.
type paginaHecha struct {
	piezas, leidas []*pieza
	alto           float32
	provisional    bool
}

// ancla es lo primero que se ve de la columna.
type ancla struct {
	pagina int
	// orden es la pieza y runa, la primera del renglón; parte, lo que queda por encima de él o
	// de la pieza, si no es texto, y aire, lo que se deja encima. Con orden -1 es una altura de
	// la página: parte de su alto.
	orden, runa int
	parte, aire float32
	// hoja es lo que se veía de la página dibujada; suya, la caja de la pieza que se leía antes de
	// cambiar el documento, y hallazgo, lo buscado que se quiere ver: se sabrá qué pieza es cuando
	// se lea.
	hoja     *CajaSVG
	suya     *Rect
	hallazgo int // su turno en la búsqueda, más uno
}

// principioDe es el de una página, con lo que la separa de la anterior.
func principioDe(pagina int) ancla {
	return ancla{pagina: pagina, orden: -1, aire: margenColumna * cuerpoColumna}
}

const (
	margenColumna = 1.25 // en em; en una ventana estrecha, lo que mida un em al 100 %
	entrePaginas  = 1.5
	// Lo que se puede agrandar la letra.
	letraMinima = 0.5
	letraMaxima = 4
	// paginasLejanas: a partir de ahí se tira lo colocado, que ocupa más que lo leído.
	paginasLejanas = 8
	// Las que se piden de una vez: primero lo que se ve, y después, alrededor.
	paginasTras, paginasDelante = 2, 5
	tandasALaVez                = 2
	topePorTanda                = 50 // el del motor
	// aireAlSaltar es lo que se deja encima de lo que se va a mirar.
	aireAlSaltar = 24
)

// enColumna es la vista si está puesta.
func (p *Pantalla) enColumna() *columna {
	if p.columna != nil && p.columna.puesta && p.Contenido != nil {
		return p.columna
	}
	return nil
}

// alternarColumna es el botón de la cinta.
func (p *Pantalla) alternarColumna() {
	if p.enColumna() != nil {
		p.dejarColumna(nil)
	} else {
		p.leerEnColumna()
	}
	p.Recomponer()
}

// leerEnColumna la pone por donde se estaba leyendo.
func (p *Pantalla) leerEnColumna() {
	if p.Contenido == nil || len(p.Contenido.Paginas) == 0 {
		return
	}
	p.pararBajada()
	p.pararSalto()
	p.juntar()
	p.barra.Herramienta = Mano
	p.dejarDibujo()
	p.elegirComentario(-1)
	c := p.columna
	if c == nil {
		c = nuevaColumna(p)
		p.columna = c
	}
	c.ancla = p.loQueSeVe()
	c.puesta, c.movida, c.vista = true, false, fyne.Size{}
	c.fallidas, c.dibujos.fallidos = map[int]bool{}, map[int]bool{} // quizá era la red
	if p.desplazar != nil {
		c.entrada = p.desplazar.Offset
	}
}

func nuevaColumna(p *Pantalla) *columna {
	c := &columna{p: p, montadas: map[*pieza]fyne.CanvasObject{}}
	c.olvidar()
	c.lienzo = nuevoLienzoDeColumna(c)
	c.desplazar = container.NewVScroll(c.lienzo)
	c.desplazar.OnScrolled = func(fyne.Position) { c.alDesplazar() }
	return c
}

// olvidar tira lo leído: el documento es otro.
func (c *columna) olvidar() {
	c.leidas, c.pidiendo, c.fallidas = map[int]*motor.PaginaRefluida{}, map[int]bool{}, map[int]bool{}
	c.pedidas = 0
	c.vez++
	c.desde, c.hasta = posicion{}, posicion{}
	c.dibujos.olvidar()
	c.rehacer()
}

// rehacer tira lo colocado: cambia la letra o el ancho.
func (c *columna) rehacer() {
	c.hechas, c.hallados = map[int]*paginaHecha{}, nil
	c.altos = make([]float32, len(c.p.Contenido.Paginas))
}

// loQueSeVe es por dónde va lo dibujado: lo que asoma de la primera página que se ve casi entera, o
// de la que se mira; si se ve su principio, desde él.
func (p *Pantalla) loQueSeVe() ancla {
	n := min(max(p.PaginaActual, 1), len(p.Contenido.Paginas))
	d := p.desplazar
	if d == nil || n > len(p.hojas) {
		return principioDe(n)
	}
	if i := slices.IndexFunc(p.hojas[:n], func(h *Hoja) bool {
		return h.Position().Y+float32(h.vista().Alto*h.zoom/2) > d.Offset.Y
	}); i >= 0 {
		n = i + 1
	}
	a := principioDe(n)
	h := p.hojas[a.pagina-1]
	y := float64(d.Offset.Y-h.Position().Y) / h.zoom
	if alto := float64(d.Size().Height) / h.zoom; y > 0 && alto > 0 {
		a.hoja = &CajaSVG{Y: y, Alto: alto}
		a.parte = float32(y / h.vista().Alto)
	}
	return a
}

// dejarColumna vuelve a la página: a esa caja o, sin ella, a lo que se estaba leyendo.
func (p *Pantalla) dejarColumna(caja *zonaDeHoja) {
	c := p.enColumna()
	if c == nil {
		return
	}
	p.pararBajada()
	p.pararSalto()
	if caja == nil && c.movida {
		caja = c.loQueSeLee()
	}
	c.puesta = false
	c.desmontar()
	if p.desplazar == nil {
		return
	}
	if tam := c.desplazar.Size(); tam.Width > 0 {
		p.desplazar.Resize(tam)
		p.alMedir(tam)
		p.rejilla.Refresh()
		p.desplazar.Refresh()
	}
	switch {
	case caja != nil:
		p.verEnLaHoja(*caja)
	case p.desplazar.Offset != c.entrada:
		p.desplazar.ScrollToOffset(c.entrada)
	}
	p.pedirLote(max(1, p.PaginaActual-1))
	p.pedirLote(min(p.Contenido.Total, p.PaginaActual+paginasAntes))
}

// zonaDeHoja es un trozo de una página; parte, cuánto de su alto queda por encima.
type zonaDeHoja struct {
	pagina int
	caja   *Rect
	parte  float64
}

// verEnLaHoja lleva ahí la página dibujada.
func (p *Pantalla) verEnLaHoja(z zonaDeHoja) {
	n := min(max(z.pagina, 1), len(p.hojas))
	if n == 0 {
		return
	}
	h, d := p.hojas[n-1], p.desplazar
	p.PaginaActual = n
	x, y := d.Offset.X, h.Position().Y-margenIrA
	if z.caja != nil {
		v := h.cajaVista(*z.caja)
		y = h.Position().Y + float32((v.Y+z.parte*v.Alto)*h.zoom)
		if z.parte == 0 {
			y -= aireAlSaltar
		}
		izq, der := h.Position().X+float32(v.X*h.zoom), h.Position().X+float32((v.X+v.Ancho)*h.zoom)
		if izq < x || der > x+d.Size().Width {
			x = max(izq-aireAlSaltar, 0)
		}
	}
	tope := p.rejilla.MinSize().Subtract(d.Size())
	d.ScrollToOffset(fyne.NewPos(min(x, max(tope.Width, 0)), min(max(y, 0), max(tope.Height, 0))))
}

// verEnLaPagina es «Ver en la página» de una pieza.
func (c *columna) verEnLaPagina(z *pieza) {
	c.p.dejarColumna(&zonaDeHoja{pagina: z.pagina, caja: z.sitio()})
	c.p.Recomponer()
}

// loQueSeLee es dónde está en la página lo primero que se ve.
func (c *columna) loQueSeLee() *zonaDeHoja {
	z := &zonaDeHoja{pagina: c.ancla.pagina}
	h := c.hechas[c.ancla.pagina]
	if h == nil || c.ancla.orden < 0 || c.ancla.orden >= len(h.leidas) {
		return z
	}
	if c.ancla.orden == 0 && c.ancla.aire > 0 {
		return z // se ve su principio
	}
	siguen := h.leidas[c.ancla.orden:]
	k := slices.IndexFunc(siguen, func(q *pieza) bool { return q.sitio() != nil })
	if k < 0 {
		return z
	}
	q := siguen[k]
	z.caja = q.sitio()
	if k > 0 {
		return z // lo primero no tiene sitio en la página: lo que va detrás
	}
	if n := len(q.renglones); n > 0 {
		z.parte = (float64(q.renglonDe(c.ancla.runa)) + float64(c.ancla.parte)) / float64(n)
	} else {
		z.parte = float64(c.ancla.parte)
	}
	return z
}

// sitio es la caja de una pieza en su página; nil si no la tiene: la de un elemento sin nada
// dibujado llega a cero.
func (z *pieza) sitio() *Rect {
	if z.bloque == nil || z.bloque.Caja[2] <= z.bloque.Caja[0] || z.bloque.Caja[3] <= z.bloque.Caja[1] {
		return nil
	}
	return &z.bloque.Caja
}

// ---- Colocar ----

// cuerpo es lo que mide la letra, y anchoTexto, la columna.
func (c *columna) cuerpo() float32 { return cuerpoColumna * float32(c.p.letra()) }

func (c *columna) anchoTexto() float32 {
	return max(min(c.vista.Width-2*margenColumna*cuerpoColumna, anchoColumna*c.cuerpo()), 1)
}

func (c *columna) izquierda() float32 { return (c.vista.Width - c.anchoTexto()) / 2 }

// medir es el tamaño de la ventana que le toca.
func (c *columna) medir(t fyne.Size) {
	if t.Width <= 0 || t.Height <= 0 || t == c.vista && c.papel == c.p.papel {
		return
	}
	if c.papel != c.p.papel {
		c.papel = c.p.papel
		c.desmontar()
	}
	if t.Width != c.vista.Width {
		// Con otro ancho las hojas miden otra cosa: donde estaban ya no es el mismo sitio.
		c.movida = c.movida || c.vista.Width > 0
		c.rehacer()
	}
	c.vista = t
	c.colocar()
}

func acotarLetra(tam float64) float64 { return min(max(tam, letraMinima), letraMaxima) }

// ponerLetra cambia su tamaño; lo que se leía se queda donde estaba.
func (c *columna) ponerLetra(tam float64) {
	if tam = acotarLetra(tam); tam == c.p.letra() {
		return
	}
	c.p.letraDeColumna = tam
	c.rehacer()
	c.colocar()
}

// letra es el tamaño de la de la columna: 1 es el 100 %.
func (p *Pantalla) letra() float64 {
	if p.letraDeColumna == 0 {
		return 1
	}
	return p.letraDeColumna
}

// hacer coloca una página, si no lo está ya.
func (c *columna) hacer(n int) *paginaHecha {
	if h := c.hechas[n]; h != nil && !h.provisional {
		return h
	} else if h != nil && !c.sabida(n) {
		h.alto = c.estimado()
		return h
	}
	pag, _ := c.p.paginaDe(n)
	leida := c.leidas[n]
	if leida == nil {
		leida = &motor.PaginaRefluida{Pagina: n - 1}
		if c.fallidas[n] {
			leida.Bloques = []motor.BloqueRefluido{{Tipo: "Figure", Caja: pag.Caja}}
		}
	}
	q := maqueta{
		m: &c.medidor, cuerpo: c.cuerpo(), numero: n, alReves: leida.RTL,
		deLaHoja: func(caja [4]float64) CajaSVG { return RectEnSVG(pag, caja) },
	}
	rotulo := ""
	if n > 1 {
		rotulo = c.p.tv("pdf.page.n", i18n.Vars{"n": c.p.Contenido.NombreDePagina(n)})
	}
	h := &paginaHecha{provisional: !c.sabida(n)}
	ancho := c.anchoTexto()
	h.piezas, h.alto = q.pagina(leida, ancho, rotulo)
	if h.provisional {
		q.nota(c.p.t("pdf.page.loading"), contexto{ancho: ancho, tam: 1})
		h.piezas, _ = q.terminar()
		h.alto = c.estimado()
	} else {
		if c.leidas[n] != nil && esEscaneo(pag, leida) && c.seReconoce() {
			q.dejar(entreBloques * q.cuerpo)
			tam := nuevoBotonDeReconocer(c.p).MinSize()
			q.poner(&pieza{clase: piezaReconocer, ancho: min(tam.Width, ancho), alto: tam.Height})
			h.piezas, h.alto = q.terminar()
		}
		h.leidas = lasQueSeLeen(h.piezas)
		c.altos[n-1] = h.alto
	}
	c.hechas[n] = h
	delete(c.hallados, n)
	return h
}

// sabida: ya se sabe qué dice, o que no se puede leer.
func (c *columna) sabida(n int) bool { return c.leidas[n] != nil || c.fallidas[n] }

// seReconoce dice si se puede ofrecer el reconocimiento de texto.
func (c *columna) seReconoce() bool {
	if !c.preguntado {
		c.preguntado = true
		c.p.estadoDelOCR(func(e EstadoOCR) {
			if c.reconoce = e.Disponible; c.reconoce && c.p.columna == c {
				c.rehacer()
				c.colocar()
			}
		})
	}
	return c.reconoce
}

// esEscaneo: la página es una foto, y no hay ni una letra que leer.
func esEscaneo(pag Pagina, l *motor.PaginaRefluida) bool {
	if len(l.Bloques) != 1 || l.Bloques[0].Tipo != "Figure" {
		return false
	}
	c := l.Bloques[0].Caja
	const casiToda = 0.7
	return (c[2]-c[0])*(c[3]-c[1]) >= casiToda*(pag.Caja[2]-pag.Caja[0])*(pag.Caja[3]-pag.Caja[1])
}

func lasQueSeLeen(zs []*pieza) (out []*pieza) {
	for _, z := range zs {
		if z.orden >= 0 {
			out = append(out, z)
		}
		out = append(out, lasQueSeLeen(z.dentro)...)
	}
	return out
}

// estimado es lo que se cuenta que mide una página que no se ha leído: la media de las otras.
func (c *columna) estimado() float32 {
	suma, n := float32(0), 0
	for _, a := range c.altos {
		if a > 0 {
			suma += a
			n++
		}
	}
	if n == 0 {
		return 1.4 * c.anchoTexto()
	}
	return suma / float32(n)
}

// colocar pone cada página en su sitio, sin que se mueva lo que se está leyendo, y monta lo que
// se ve. Solo hace falta saber lo que miden las de alrededor.
func (c *columna) colocar() {
	if !c.puesta || c.vista.Width <= 0 {
		return // se hará cuando se sepa el sitio que hay
	}
	c.resolver()
	total, cerca := len(c.altos), 2*c.vista.Height
	sep := entrePaginas * c.cuerpo()
	en := c.alturaDe(c.ancla)
	for i, y := c.ancla.pagina, -en; i <= total && y < cerca; i++ {
		y += c.hacer(i).alto + sep
	}
	for i, y := c.ancla.pagina-1, -en; i >= 1 && y > -cerca; i-- {
		y -= c.hacer(i).alto + sep
	}
	for n := range c.hechas {
		if n < c.ancla.pagina-paginasLejanas || n > c.ancla.pagina+paginasLejanas {
			delete(c.hechas, n)
			c.dibujos.quitar(n)
		}
	}
	c.sumar()
	c.ponerEn(c.arribas[c.ancla.pagina-1] + en)
	c.montar()
	c.pedir()
}

// sumar dice dónde empieza cada página.
func (c *columna) sumar() {
	sep, estimado := entrePaginas*c.cuerpo(), c.estimado()
	c.arribas = append(c.arribas[:0], margenColumna*cuerpoColumna)
	for _, a := range c.altos {
		if a == 0 {
			a = estimado
		}
		c.arribas = append(c.arribas, c.arribas[len(c.arribas)-1]+a+sep)
	}
}

func (c *columna) alto() float32 { return c.arribas[len(c.arribas)-1] + c.p.bajoLaUltima() }

func (c *columna) tope() float32 { return max(c.alto()-c.vista.Height, 0) }

// ponerEn desplaza hasta ahí. Si es la bajada sola la que manda, sigue desde donde queda.
func (c *columna) ponerEn(y float32) {
	y = min(max(y, 0), c.tope())
	d := c.desplazar
	if y == d.Offset.Y && c.lienzo.Size().Height == max(c.alto(), c.vista.Height) {
		return
	}
	c.p.bajada.y += y - d.Offset.Y
	c.poniendo = true
	d.Offset.Y = y
	d.Refresh()
	c.poniendo = false
}

// alturaDe es a qué altura de su página cae la parte de arriba de la ventana.
func (c *columna) alturaDe(a ancla) float32 {
	h := c.hacer(a.pagina)
	if a.orden < 0 || a.orden >= len(h.leidas) {
		return a.parte*h.alto - a.aire
	}
	z := h.leidas[a.orden]
	y, alto := z.enSuPagina().Y, z.alto
	if len(z.renglones) > 0 {
		r := z.renglones[z.renglonDe(a.runa)]
		y, alto = y+r.y, z.linea
	}
	return y + a.parte*alto - a.aire
}

// enSuPagina es la esquina de la pieza, también si va dentro de una tabla.
func (z *pieza) enSuPagina() fyne.Position {
	if z.en != nil {
		return fyne.NewPos(z.en.x+z.x-z.en.corrida, z.en.y+z.y)
	}
	return fyne.NewPos(z.x, z.y)
}

// renglonDe es el que lleva esa runa.
func (z *pieza) renglonDe(runa int) int {
	i := slices.IndexFunc(z.renglones, func(r renglon) bool { return runa < r.hasta })
	if i < 0 {
		return max(len(z.renglones)-1, 0)
	}
	return i
}

// resolver pasa a una pieza lo que se dijo por su sitio en la página, en cuanto se ha leído.
func (c *columna) resolver() {
	a := &c.ancla
	a.pagina = min(max(a.pagina, 1), len(c.altos))
	h := c.hacer(a.pagina)
	if h.provisional || a.hoja == nil && a.hallazgo == 0 {
		return
	}
	if a.hallazgo > 0 {
		z, runa := c.sitioDe(a.pagina, a.hallazgo-1)
		a.hallazgo = 0
		if z != nil {
			a.orden, a.runa, a.aire = z.orden, runa, c.vista.Height/3
		}
		return
	}
	v, suya := *a.hoja, a.suya
	a.hoja, a.suya = nil, nil
	hoja := c.p.hojas[a.pagina-1]
	// La que se leía, si sigue ahí: a su altura puede haber otra al lado.
	k := slices.IndexFunc(h.leidas, func(z *pieza) bool { return suya != nil && z.bloque.Caja == *suya })
	if k < 0 {
		suya = nil
		k = slices.IndexFunc(h.leidas, func(z *pieza) bool {
			x := hoja.cajaVista(z.bloque.Caja)
			// Los renglones seguidos se pisan un poco: por asomar eso no es lo primero que se lee.
			return x.Alto > 0 && x.Y+x.Alto > v.Y+min(4, x.Alto/3) && x.Y < v.Y+v.Alto
		})
	}
	if k < 0 {
		return
	}
	z, x := h.leidas[k], hoja.cajaVista(h.leidas[k].bloque.Caja)
	arriba := float32(math.Max(v.Y-x.Y, 0) / x.Alto)
	a.orden, a.runa, a.parte = z.orden, 0, 0
	if n := len(z.renglones); n > 0 {
		a.runa = z.renglones[min(int(arriba*float32(n)), n-1)].desde
	} else {
		a.parte = arriba
	}
	switch {
	case suya != nil:
	case arriba == 0:
		a.aire = entreBloques * c.cuerpo()
	default:
		a.aire = 0
	}
}

// ---- Moverse ----

// alDesplazar es quien lee, moviéndose.
func (c *columna) alDesplazar() {
	if c.poniendo || !c.puesta || c.desplazar.Size() != c.vista {
		return
	}
	c.movida = true
	c.anclar()
	c.colocar()
	c.ponerPagina(c.paginaALaVista())
}

// anclar apunta lo primero que se ve.
func (c *columna) anclar() {
	arriba := c.desplazar.Offset.Y
	n := c.paginaEn(arriba)
	c.ancla = principioDe(n)
	h := c.hacer(n)
	y := arriba - c.arribas[n-1]
	c.ancla.parte = y / h.alto
	for _, z := range h.leidas {
		en := z.enSuPagina().Y
		if en+z.alto <= y {
			continue
		}
		c.ancla.orden, c.ancla.parte, c.ancla.aire = z.orden, 0, max(en-y, 0)
		if k := len(z.renglones); k > 0 {
			dentro := max(y-en, 0) / z.linea
			i := min(int(dentro), k-1)
			c.ancla.runa, c.ancla.parte = z.renglones[i].desde, dentro-float32(i)
		} else if z.alto > 0 {
			c.ancla.parte = max(y-en, 0) / z.alto
		}
		return
	}
}

// paginaEn es la que hay a esa altura.
func (c *columna) paginaEn(y float32) int {
	n, _ := slices.BinarySearch(c.arribas, y+0.5)
	return min(max(n, 1), len(c.altos))
}

// paginaALaVista es la que se está leyendo: la de arriba, y al final, la última.
func (c *columna) paginaALaVista() int {
	if y := c.desplazar.Offset.Y; y < c.tope()-0.5 || c.tope() == 0 {
		return c.paginaEn(y + aireAlSaltar)
	}
	return len(c.altos)
}

// ponerPagina dice cuál es. La miniatura del panel sale de la página dibujada: si está a la
// vista, se pide.
func (c *columna) ponerPagina(n int) {
	if c.p.ancho >= Estrecho {
		c.p.pedirLote(n)
	}
	if n != c.p.PaginaActual {
		c.p.PaginaActual = n
		c.p.refrescarPagina()
	}
}

// irA lleva a un sitio de golpe: lo que hay por medio no se sabe lo que mide.
func (c *columna) irA(a ancla) {
	c.p.pararSalto()
	c.movida = true
	c.ancla = a
	c.colocar()
}

// asomar deja a la vista lo que va de `y` a `y+alto` de la columna.
func (c *columna) asomar(y, alto float32) {
	arriba, ve := c.desplazar.Offset.Y, c.vista.Height
	switch {
	case y < arriba+aireAlSaltar:
		c.p.mover(y - aireAlSaltar - arriba)
	case y+alto > arriba+ve-aireAlSaltar:
		c.p.mover(min(y+alto+aireAlSaltar-ve, y-aireAlSaltar) - arriba)
	}
}

// otroDocumento conserva por dónde se iba: el documento ha cambiado, y lo leído ya no vale.
func (c *columna) otroDocumento() {
	z := c.loQueSeLee()
	a := principioDe(z.pagina)
	if z.caja != nil && z.pagina <= len(c.p.hojas) {
		v := c.p.hojas[z.pagina-1].cajaVista(*z.caja)
		v.Y += z.parte * v.Alto
		v.Alto = math.Max((1-z.parte)*v.Alto, 2)
		a.hoja, a.suya, a.aire = &v, z.caja, c.ancla.aire
	}
	c.ancla, c.movida, c.vista = a, true, fyne.Size{}
	c.desmontar()
	c.olvidar()
}

// ---- Leer las páginas ----

// pedir trae las que hacen falta: primero, las que se ven.
func (c *columna) pedir() {
	if c.pedidas >= tandasALaVez || c.p.doc == nil {
		return
	}
	a, b := c.paginaEn(c.desplazar.Offset.Y), c.paginaEn(c.desplazar.Offset.Y+c.vista.Height)
	faltan := c.faltan(a, b)
	if len(faltan) > 0 {
		faltan = c.faltan(a, b+1)
	} else if faltan = c.faltan(a-paginasTras, b+paginasDelante); len(faltan) == 0 {
		return
	}
	faltan = faltan[:min(len(faltan), topePorTanda)]
	for _, n := range faltan {
		c.pidiendo[n] = true
	}
	c.pedidas++
	p, doc, vez := c.p, c.p.doc, c.vez
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Paginas []motor.PaginaRefluida `json:"paginas"`
		}
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "refluido", "paginas": enComas(faltan)}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.columna == c && c.vez == vez {
				c.llegan(faltan, r.Paginas, err)
			}
		})
	}()
}

func (c *columna) faltan(desde, hasta int) (out []int) {
	for n := max(desde, 1); n <= min(hasta, len(c.altos)); n++ {
		if !c.sabida(n) && !c.pidiendo[n] {
			out = append(out, n)
		}
	}
	return out
}

func (c *columna) llegan(pedidas []int, paginas []motor.PaginaRefluida, err error) {
	c.pedidas--
	for i := range paginas {
		c.leidas[paginas[i].Pagina+1] = &paginas[i]
	}
	for _, n := range pedidas {
		delete(c.pidiendo, n)
		if err != nil || c.leidas[n] == nil {
			c.fallidas[n] = true
		}
	}
	for _, n := range pedidas {
		c.juntarPalabra(n - 1)
		c.juntarPalabra(n)
	}
	c.colocar()
}

// juntarPalabra deja entera en esa página la palabra que parte con la siguiente.
func (c *columna) juntarPalabra(n int) {
	a, b := c.leidas[n], c.leidas[n+1]
	if a != nil && b != nil && motor.JuntarLaPalabra(a, b) {
		delete(c.hechas, n)
		delete(c.hechas, n+1)
	}
}

// trabajarEnLaPagina la vuelve a poner, si no está, para lo que se hace sobre ella, y lo dice.
func (p *Pantalla) trabajarEnLaPagina() bool {
	if p.enColumna() == nil {
		return false
	}
	p.dejarColumna(nil)
	p.Aviso, p.Error = p.t("pdf.view.reflow.leave"), ""
	return true
}
