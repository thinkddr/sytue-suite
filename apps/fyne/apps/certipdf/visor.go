// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/color"
	"maps"
	"math"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	temafyne "fyne.io/fyne/v2/theme"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

/*
El VISOR: la rejilla de hojas, su zoom y cómo se navega por ella (`PdfApp.tsx`).

	<div class="relative flex-1 overflow-auto px-6 py-6">
	  <div class="mx-auto grid w-fit justify-center gap-6 grid-cols-1 items-center">

Con dos páginas por fila, `grid-cols-2 items-start`: las dos columnas miden lo que la
hoja más ancha (`1fr` en una rejilla de `w-fit`) y cada fila, lo que la más alta del par.
*/

// Lo que la web escribe en píxeles LITERALES y no en la escala: el 48 del ajuste (el
// `px-6` de los dos lados, redondeado por la web a 24 de raíz 16), el 24 entre las dos
// columnas en el ajuste de dos páginas y el 12 que `irAPagina` deja por encima de la hoja.
const (
	margenAjuste  = 48
	huecoAjuste2  = 24
	margenIrA     = 12
	zoomMinimo    = 0.15
	zoomMaximo    = 6400 * pixelesPorPunto / 100 // 6400 % (ZOOM_MAXIMO = zoomDe(6400))
	pasoZoom      = 10 * pixelesPorPunto / 100   // PASO_DE_ZOOM: un 10 %
	pasoDeLetra   = 0.15                         // PASO_DE_LETRA
	paginasLote   = 4                            // LOTE
	paginasAntes  = 2                            // ANTICIPO
	pixelesMaximo = 16 << 20
)

// rellenoVisor es el `px-6 py-6` del desplazador y huecoHojas el `gap-6` de la rejilla.
var (
	rellenoVisor = tema.Espacio(6)
	huecoHojas   = tema.Espacio(6)
)

// rejillaHojas coloca las hojas en una o dos columnas, centradas, con el relleno del
// desplazador alrededor.
type rejillaHojas struct {
	p *Pantalla
	v *ventana
}

// filas reparte las hojas en filas de una o de dos y devuelve, por fila, su alto; y el
// ancho de una columna.
func (r *rejillaHojas) medidas(objs []fyne.CanvasObject) (columna float32, altos []float32) {
	por := 1
	if r.v.DosPaginas {
		por = 2
	}
	for i, o := range objs {
		m := o.MinSize()
		columna = max(columna, m.Width)
		if i%por == 0 {
			altos = append(altos, 0)
		}
		altos[len(altos)-1] = max(altos[len(altos)-1], m.Height)
	}
	return columna, altos
}

func (r *rejillaHojas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	columna, altos := r.medidas(objs)
	cols := float32(1)
	if r.v.DosPaginas {
		cols = 2
	}
	alto := 2 * rellenoVisor
	for i, a := range altos {
		if i > 0 {
			alto += huecoHojas
		}
		alto += a
	}
	return fyne.NewSize(2*rellenoVisor+cols*columna+(cols-1)*huecoHojas, alto+r.p.bajoLaUltima())
}

func (r *rejillaHojas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	columna, altos := r.medidas(objs)
	por := 1
	if r.v.DosPaginas {
		por = 2
	}
	ancho := float32(por)*columna + float32(por-1)*huecoHojas
	// `mx-auto w-fit`: centrada si cabe; si no, pegada al relleno y se desplaza.
	x0 := max((t.Width-ancho)/2, rellenoVisor)
	y := rellenoVisor
	for i, o := range objs {
		fila, col := i/por, i%por
		if col == 0 && fila > 0 {
			y += altos[fila-1] + huecoHojas
		}
		m := o.MinSize()
		// La hoja va centrada en su celda; de dos en dos, cada una junto a la otra.
		x := x0 + (columna-m.Width)/2
		if r.v.DosPaginas {
			x = x0 + columna - m.Width
			if col == 1 {
				x = x0 + columna + huecoHojas
			}
		}
		o.Move(fyne.NewPos(x, y))
		o.Resize(m)
	}
	r.p.con(r.v, func() {
		r.p.refrescarReglas()
		r.p.refrescarLupa()
	})
}

// arriba es la `offsetTop` de la hoja `n` (1-based) dentro del desplazador, o -1 si no
// hay hoja para ella (el motor manda las 500 primeras páginas y el total aparte).
func (p *Pantalla) arriba(n int) float32 {
	por := 1
	if p.DosPaginas {
		por = 2
	}
	y := rellenoVisor
	for i := 0; i < len(p.hojas); i += por {
		var alto float32
		for _, h := range p.hojas[i:min(i+por, len(p.hojas))] {
			if h.Numero() == n {
				return y
			}
			alto = max(alto, h.MinSize().Height)
		}
		y += alto + huecoHojas
	}
	return -1
}

// IrA lleva a la página `n` (1-based). Es la ÚNICA puerta —el número de la cinta, las
// flechas, las miniaturas, el índice y los enlaces internos pasan por aquí—, así que se
// acota AQUÍ: vaciar el campo o escribir «999» en un documento de doce no deja el visor
// quieto y callado.
func (p *Pantalla) IrA(n int) {
	if p.Contenido == nil {
		return
	}
	p.pararBajada()
	p.rastro = p.rastro.saltar(p.PaginaActual, min(max(n, 1), max(p.Contenido.Total, 1)))
	p.irSinApuntar(n)
}

// irSinApuntar es IrA sin que cuente como un salto: volver por el rastro, seguir la
// lectura o salir de la presentación.
func (p *Pantalla) irSinApuntar(n int) {
	if p.Contenido == nil {
		return
	}
	destino := min(max(n, 1), max(p.Contenido.Total, 1))
	if c := p.enColumna(); c != nil {
		c.irA(principioDe(destino))
		c.ponerPagina(destino)
		return
	}
	if y := p.arriba(destino); p.desplazar != nil && y >= 0 {
		p.desplazarA(max(y-margenIrA, 0))
	}
	p.PaginaActual = destino
	p.pedirLote(destino)
	p.refrescarPagina()
}

// bajarEnLaPagina deja arriba lo que está a esos puntos del borde de la página `n`.
func (p *Pantalla) bajarEnLaPagina(n int, puntos float64) {
	if y := p.arriba(n); p.desplazar != nil && y >= 0 && p.giro == 0 {
		p.desplazarA(max(y-margenIrA+float32(puntos*p.Zoom), 0))
	}
}

// desplazarA lleva el documento a `y` con el desplazamiento suave de Chromium
// (`ui.DesplazarSuave`).
func (p *Pantalla) desplazarA(y float32) {
	p.animDesplazar = ui.DesplazarSuave(p.desplazar, y, p.animDesplazar)
}

// loQueSeDesplaza es lo que mueven el teclado y la bajada sola, y cuánto mide.
func (p *Pantalla) loQueSeDesplaza() (*container.Scroll, float32) {
	if c := p.enColumna(); c != nil {
		return c.desplazar, c.alto()
	}
	if p.desplazar == nil || p.rejilla == nil {
		return nil, 0
	}
	return p.desplazar, p.rejilla.MinSize().Height
}

// mover lo desplaza y hace lo que toque al desplazarse, que `ScrollToOffset` no lo dice.
func (p *Pantalla) mover(dy float32) {
	d, alto := p.loQueSeDesplaza()
	if d == nil {
		return
	}
	if y := min(max(d.Offset.Y+dy, 0), max(alto-d.Size().Height, 0)); y != d.Offset.Y {
		d.ScrollToOffset(fyne.NewPos(d.Offset.X, y))
		d.OnScrolled(d.Offset)
	}
}

// correr es mover con el movimiento de siempre. Va por incrementos porque, leyendo en una
// columna, la página que llega a medio camino lo cambia todo de sitio.
func (p *Pantalla) correr(dy float32) {
	p.pararSalto()
	if ui.MenosMovimiento() {
		p.mover(dy)
		return
	}
	antes := float32(0)
	a := fyne.NewAnimation(ui.DuracionDesplazamiento(dy), func(f float32) {
		p.mover(dy*f - antes)
		antes = dy * f
	})
	a.Curve = ui.CurvaDesplazamiento
	p.animDesplazar = a
	a.Start()
}

// pararSalto deja el desplazamiento donde esté.
func (p *Pantalla) pararSalto() {
	if p.animDesplazar != nil {
		p.animDesplazar.Stop()
		p.animDesplazar = nil
	}
}

// alDesplazar es `alDesplazar` de la web: qué página cae en el centro de la vista y qué
// lotes hay que ir pidiendo alrededor.
func (p *Pantalla) alDesplazar() {
	if p.desplazar == nil || p.Contenido == nil || p.enColumna() != nil {
		return
	}
	en := p.desplazar.Offset
	movioY := !p.hayDesplazado || en.Y != p.ultimoDesplazado.Y
	p.ultimoDesplazado, p.hayDesplazado = en, true
	p.refrescarReglas()
	p.refrescarLupa()
	p.colocarGuias()
	p.marcosALaVista()
	if movioY {
		centro := en.Y + p.desplazar.Size().Height/2
		if h := hojaEn(p.hojas, centro, p.PaginaActual); h != nil {
			n := h.Numero()
			p.pedirLote(max(1, n-1))
			p.pedirLote(min(p.Contenido.Total, n+paginasAntes))
			if n != p.PaginaActual {
				p.PaginaActual = n
				p.refrescarPagina()
				p.soltarLoLejano(n)
			}
			if p.enLaActiva() {
				if marcaTexto(p.barra.Herramienta) {
					p.pedirTramos(n)
				}
				p.pedirLoPuesto()
			}
		}
	}
	p.llevar()
	if !p.llevando {
		p.seguirTintas()
	}
}

// hojaEn busca por bisección la página que cruza `centro` (como `hojaEn` de `ventanas.ts`),
// prefiriendo `actual` cuando dos hojas comparten fila en vista doble.
func hojaEn(hojas []*Hoja, centro float32, actual int) *Hoja {
	n := len(hojas)
	if n == 0 {
		return nil
	}
	cruza := func(h *Hoja) bool {
		arriba := h.Position().Y
		return arriba <= centro && arriba+h.Size().Height >= centro
	}
	lo, hi, hallada := 0, n-1, -1
	for lo <= hi {
		mid := (lo + hi) >> 1
		h := hojas[mid]
		arriba := h.Position().Y
		switch {
		case centro < arriba:
			hi = mid - 1
		case centro > arriba+h.Size().Height:
			lo = mid + 1
		default:
			hallada = mid
			lo = hi + 1
		}
	}
	// En vista doble con alturas distintas en la misma fila, una hoja más baja a la derecha
	// puede quedar por encima de `centro` mientras su pareja de la izquierda sí lo cruza.
	if hallada < 0 {
		for i := min(n-1, lo); i >= max(0, lo-2); i-- {
			if cruza(hojas[i]) {
				hallada = i
				break
			}
		}
	}
	if hallada < 0 {
		return nil
	}
	desde, hasta := hallada, hallada
	for desde > 0 && cruza(hojas[desde-1]) {
		desde--
	}
	for hasta+1 < n && cruza(hojas[hasta+1]) {
		hasta++
	}
	for i := desde; i <= hasta; i++ {
		if hojas[i].Numero() == actual {
			return hojas[i]
		}
	}
	return hojas[desde]
}

func (p *Pantalla) colocarGuias() {
	for _, h := range p.hojas {
		if len(h.guias) == 0 {
			continue
		}
		for _, g := range h.guias {
			g.colocar()
			g.Refresh()
		}
	}
}

func (p *Pantalla) marcosALaVista() {
	if !p.enLaActiva() {
		return
	}
	for _, h := range p.hojas {
		if h.marco != nil {
			h.marco.opcionesALaVista()
		}
	}
}

// soltarLoLejano tira lo pintado de las páginas que ya no están cerca: es una copia de su dibujo,
// y se vuelve a hacer al llegar a ellas.
func (p *Pantalla) soltarLoLejano(n int) {
	for _, h := range p.hojas {
		if d := h.Numero() - n; d > 2*paginasLote || -d > 2*paginasLote {
			h.mu.Lock()
			h.hecha = nil
			h.mu.Unlock()
		}
	}
}

// refrescarPagina pone la página actual en la cinta y en las miniaturas sin rehacer el
// documento.
func (p *Pantalla) refrescarPagina() {
	if !p.enLaActiva() {
		return
	}
	if p.panel != nil {
		p.panel.PaginaActual = p.PaginaActual
		p.panel.RefrescarActual()
	}
	if p.barra.Pagina != p.PaginaActual {
		p.alCambiarPaginaEscala()
		p.Recomponer()
	}
}

// CambiarZoom es `cambiarZoom`. Leyendo en una columna, cada [pasoZoom] es uno de su letra.
func (p *Pantalla) CambiarZoom(delta float64) {
	if c := p.enColumna(); c != nil {
		c.ponerLetra(p.letra() + delta/pasoZoom*pasoDeLetra)
		p.Recomponer()
		return
	}
	p.PonerZoom(p.Zoom + delta)
}

// PonerZoom pone ese, que ya no sale de ningún ajuste. En una columna no hay página a la que ponérselo.
func (p *Pantalla) PonerZoom(z float64) {
	if p.enColumna() != nil {
		return
	}
	p.Ajuste = AjusteLibre
	p.ponerZoom(acotarZoom(z))
	p.alDesplazar()
	p.Recomponer()
}

// PonerAjuste elige uno de los tres. Una columna ya va al ancho que hay.
func (p *Pantalla) PonerAjuste(a Ajuste) {
	if p.enColumna() != nil {
		return
	}
	p.Ajuste = a
	p.encuadrar()
}

// encuadrar ajusta el zoom a la página que se está viendo, que no tiene por qué medir lo que las
// demás. Se queda con ella hasta que se vuelva a pedir: ir pasando páginas no cambia el zoom.
func (p *Pantalla) encuadrar() {
	volver := p.anclar()
	p.ajustada, p.tinta = p.PaginaActual, nil
	p.encajar(volver)
}

// encajar pone el zoom del ajuste y deja la vista donde estaba. En cuatro el zoom es de todas, y se suelta.
func (p *Pantalla) encajar(volver func()) {
	como := p.Ajuste
	p.relayout()
	if como == AjusteContenido && p.Contenido != nil && len(p.Contenido.Paginas) > 0 {
		if _, sabe := p.filaDibujada(); !sabe {
			return // hasta que llegue el dibujo
		}
	}
	p.Ajuste = como
	volver()
	if p.division == enCuatro {
		p.aTodas()
		p.Recomponer()
	}
}

// anclar apunta qué hay arriba y en medio de la ventana, y lo que devuelve lo deja otra vez ahí con
// las hojas ya cambiadas, como `anclaZoom.ts`. Con un ajuste, la página va siempre en medio.
func (p *Pantalla) anclar() (volver func()) {
	if p.desplazar == nil {
		return func() {}
	}
	arriba := fyne.NewPos(p.desplazar.Size().Width/2, 0)
	return p.anclarEn(arriba, arriba)
}

// anclarEn apunta lo que hay en ese punto de la ventana, y lo que devuelve lo lleva a `al`.
func (p *Pantalla) anclarEn(en, al fyne.Position) (volver func()) {
	d := p.desplazar
	var hoja *Hoja
	var enX, enY parteDeHoja
	cerca := float32(math.Inf(1))
	for _, h := range p.hojas {
		x := situar(d.Offset.X+en.X-h.Position().X, h.Size().Width)
		y := situar(d.Offset.Y+en.Y-h.Position().Y, h.Size().Height)
		lejos := fyne.NewPos(max(x.fuera, -x.fuera), max(y.fuera, -y.fuera))
		if a := lejos.Y*1e4 + lejos.X; h.Size().Height > 0 && a < cerca {
			hoja, enX, enY, cerca = h, x, y, a
		}
	}
	return func() {
		tam, ve := p.rejilla.MinSize().Max(d.Size()), d.Size()
		p.rejilla.Layout.Layout(p.rejilla.Objects, tam)
		a := d.Offset
		if hoja != nil {
			a.X = hoja.Position().X + enX.parte*hoja.Size().Width + enX.fuera - al.X
			a.Y = hoja.Position().Y + enY.parte*hoja.Size().Height + enY.fuera - al.Y
		}
		if p.Ajuste != AjusteLibre {
			a.X = p.enMedio()
		}
		d.Offset = fyne.NewPos(min(max(a.X, 0), tam.Width-ve.Width), min(max(a.Y, 0), tam.Height-ve.Height))
		d.Refresh()
	}
}

// parteDeHoja es dónde cae un punto respecto a una hoja: la parte de ella y, si cae fuera, lo que
// falta o sobra, que no crece con el zoom.
type parteDeHoja struct{ parte, fuera float32 }

func situar(d, largo float32) parteDeHoja {
	dentro := min(max(d, 0), largo)
	return parteDeHoja{dentro / max(largo, 1), d - dentro}
}

// enMedio es el desplazamiento que deja las hojas centradas, si alguna no cabe a lo ancho, o lo que
// tienen, si se ajusta a ello.
func (p *Pantalla) enMedio() float32 {
	if x, hay := p.enMedioDeLoDibujado(); hay {
		return x
	}
	return max((p.rejilla.MinSize().Width-p.desplazar.Size().Width)/2, 0)
}

// relayout recalcula el ajuste y recoloca, sin rehacer las hojas.
func (p *Pantalla) relayout() {
	if p.desplazar != nil {
		p.alMedir(p.desplazar.Size())
		p.rejilla.Refresh()
	}
	p.Recomponer()
}

// alMedir es el `ResizeObserver` del zoom: con ajuste al ancho o a la página, el zoom
// sale del hueco que hay. Lo llama el layout del visor con el tamaño del desplazador.
func (p *Pantalla) alMedir(t fyne.Size) {
	if c := p.enColumna(); c != nil {
		c.medir(t)
		return
	}
	if p.Contenido == nil || len(p.Contenido.Paginas) == 0 || p.Ajuste == AjusteLibre || t.Width <= 0 {
		return
	}
	pg := p.ajustadaDe()
	disponible := float64(t.Width) - margenAjuste
	util := disponible
	if p.DosPaginas {
		util = (disponible - huecoAjuste2) / 2
	}
	z := util / pg.Ancho
	switch p.Ajuste {
	case AjustePagina:
		z = min(z, (float64(t.Height)-margenAjuste)/pg.Alto)
	case AjusteContenido:
		fila, sabe := p.filaDibujada()
		if !sabe {
			return
		}
		if len(fila) > 0 {
			z = acotarZoom((disponible - huecoAjuste2*float64(len(fila)-1)) / anchoDeFila(fila))
		}
	case AjusteAncho, AjusteLibre:
	}
	if z > 0 && z != p.Zoom {
		p.ponerZoom(z)
	}
}

// ajustadaDe es la página a la que se ajusta el zoom, con lo que mida la mayor de las dos si van de
// dos en dos.
func (p *Pantalla) ajustadaDe() Pagina {
	ps := p.Contenido.Paginas
	i := min(max(p.ajustada, 1), len(ps)) - 1
	pg := girada(ps[i], p.giro)
	if par := i ^ 1; p.DosPaginas && par < len(ps) {
		otra := girada(ps[par], p.giro)
		pg.Ancho, pg.Alto = max(pg.Ancho, otra.Ancho), max(pg.Alto, otra.Alto)
	}
	return pg
}

// ponerZoom cambia el zoom de las hojas sin mover lo que se está viendo y, si la escala de dibujo
// se queda corta o sobra mucho, vuelve a pedir la vista.
func (p *Pantalla) ponerZoom(z float64) { p.ponerZoomY(z, p.anclar()) }

// ponerZoomY es ponerZoom, y luego eso.
func (p *Pantalla) ponerZoomY(z float64, volver func()) {
	p.Zoom = z
	p.hayDesplazado = false
	for _, h := range p.hojas {
		h.PonerZoom(z)
	}
	volver()
	p.aTodas()
	if p.barra.porciento != nil && p.enLaActiva() {
		p.barra.ponerPorciento(porCiento(z))
	}
	// ponytail: se vuelve a pedir solo si la escala cambia más de un 10 %: al arrastrar
	// el borde de la ventana el ajuste cambia el zoom en cada píxel, y pedir una tanda
	// por píxel es tirar trabajo. Mientras tanto, Catmull-Rom sobre lo que hay.
	if e := p.escalaDeDibujo(); p.escala > 0 && math.Abs(e-p.escala)/p.escala > 0.1 {
		p.redibujar()
	}
}

// redibujar vuelve a pedir la vista; lo que hay en las hojas se queda hasta que llega.
func (p *Pantalla) redibujar() {
	p.olvidarDibujos()
	p.enCada(func() {
		p.pedirLote(max(1, p.PaginaActual-1))
		p.pedirLote(min(p.Contenido.Total, p.PaginaActual+paginasAntes))
	})
	p.seguirTintas()
}

// olvidarDibujos los da por viejos, y lo que venga de camino ya no vale.
func (p *Pantalla) olvidarDibujos() {
	if p.viejas == nil {
		p.viejas = map[int]image.Image{}
	}
	maps.Copy(p.viejas, p.imagenes)
	p.imagenes, p.fallidas, p.pidiendo = map[int]image.Image{}, map[int]bool{}, map[int]bool{}
	p.escala = 0
	p.tanda++
}

// escalaDeDibujo es a cuántos píxeles por punto se piden las páginas que lo admiten.
func (p *Pantalla) escalaDeDibujo() (e float64) {
	if p.Contenido != nil {
		for _, pg := range p.Contenido.Paginas {
			for _, v := range p.ventanas {
				e = max(e, p.escalaPara(pg, v.Zoom))
			}
		}
	}
	return e
}

// escalaDe es a la que se dibuja esa página: la de todas, salvo que así no la admita el motor.
func (p *Pantalla) escalaDe(n int) float64 {
	pg, _ := p.paginaDe(n)
	return acotarEscala(p.escala, pg)
}

// escalaPara es a cuántos píxeles por punto se pide esa página: el zoom por la escala
// del lienzo, para que el dibujo llegue ya a píxel de dispositivo. Se acota para que un A4
// quepa en el tope del motor (16 Mpx).
func (p *Pantalla) escalaPara(pg Pagina, zoom float64) float64 {
	return acotarEscala(zoom*p.escalaDelLienzo(), pg)
}

// acotarEscala la deja en lo que admite el motor para esa página.
func acotarEscala(e float64, pg Pagina) float64 {
	tope := math.Sqrt(pixelesMaximo * 0.95 / (pg.Ancho * pg.Alto))
	return math.Max(min(e, tope, 16), 0.1)
}

// acotarRaster acota un raster de pantalla (dibujo, cuadrícula o previa) al presupuesto de
// pixelesMaximo y a un lado máximo de 8192 px para que ampliar hasta 6400 % no desborde la memoria.
func acotarRaster(w, alto int) (int, int) {
	if w <= 0 || alto <= 0 {
		return max(w, 1), max(alto, 1)
	}
	const topeLado = 8192
	escala := 1.0
	if w > topeLado {
		escala = min(escala, float64(topeLado)/float64(w))
	}
	if alto > topeLado {
		escala = min(escala, float64(topeLado)/float64(alto))
	}
	if px := float64(w) * float64(alto) * escala * escala; px > pixelesMaximo {
		escala *= math.Sqrt(pixelesMaximo / px)
	}
	if escala >= 1 {
		return w, alto
	}
	return max(int(math.Floor(float64(w)*escala)), 1), max(int(math.Floor(float64(alto)*escala)), 1)
}

// escalaDelLienzo son los píxeles de dispositivo de cada uno de los de Fyne.
func (p *Pantalla) escalaDelLienzo() float64 {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
		return float64(c.Scale())
	}
	return 1
}

// temaVisor es el de la suite sin la sombra con que `container.Scroll` avisa de que hay
// más contenido: la web no la pinta. Los widgets propios no leen el tema de Fyne, así que
// esto solo apaga esa sombra.
type temaVisor struct{ tema.Sytue }

// Color devuelve transparente para la sombra y lo de la suite para todo lo demás.
func (t temaVisor) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if n == temafyne.ColorNameShadow {
		return color.Transparent
	}
	return t.Sytue.Color(n, v)
}

// abrirFuera abre una dirección externa en el navegador del sistema.
//
// Un `mailto:` de un PDF abre el correo con su destinatario y nada más: el asunto, el
// cuerpo y lo que traiga detrás lo ha escrito quien hizo el documento.
func abrirFuera(dir string) {
	if u, err := url.Parse(dir); err == nil && u.Scheme == "mailto" {
		para, _ := url.PathUnescape(u.Opaque)
		_ = api.AbrirCorreo(fyne.CurrentApp(), para, "", "")
		return
	}
	_ = api.AbrirFuera(fyne.CurrentApp(), dir)
}
