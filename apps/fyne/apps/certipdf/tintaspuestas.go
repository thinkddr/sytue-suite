// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Ver las páginas como saldrán de la imprenta (`TintasEnPagina.tsx`): separadas en sus tintas, con
la sobreimpresión hecha y en el papel del panel «Imprenta». Las que se ven se separan de una en
una y su dibujo sustituye al de siempre en la hoja; quitar una tinta, marcar lo que se pasa o
medir un punto ya no vuelve al motor. Nada se guarda.
*/

type tintasPuestas struct {
	a *panelImprenta
	// sobreimprime es de fábrica: sin ella se ve qué pasa si la imprenta no la hace.
	sobreimprime, marca bool
	// quitadas son las que no se ven, por su nombre: valen en todas las páginas.
	quitadas map[string]bool
	hojas    map[int]*hojaSeparada
	// de es el documento del que son.
	de *Contenido
	// enVuelo es la que se está separando, o cero; lo de otra tanda ya no vale.
	enVuelo, tanda int
	turno          int
	parar          context.CancelFunc
	// bajo es el punto que se señala, y fijo, el que se deja puesto y se mueve con las flechas.
	bajo, fijo *puntoDeTintas
}

// puntoDeTintas es un sitio de una página, en partes de su ancho y de su alto desde arriba a la
// izquierda.
type puntoDeTintas struct {
	pagina int
	x, y   float64
}

type hojaSeparada struct {
	tintas *motor.PaginaEnTintas
	fallo  string
	// escala y tanda son con las que se pidió: con otras, se pide otra vez y esta se ve mientras.
	escala float64
	tanda  int
	dibujo *image.RGBA
	// pintando es el turno del que viene de camino, o cero.
	pintando int
	// maxima es la mayor suma de tinta y pasa, la parte de la página que supera el límite.
	maxima, pasa float64
}

// tintas es la vista puesta, o nil.
func (p *Pantalla) tintas() *tintasPuestas {
	if p.panel == nil || p.panel.imprentaP == nil {
		return nil
	}
	return p.panel.imprentaP.enTintas
}

// verEnTintas la pone o la quita.
func (a *panelImprenta) verEnTintas(si bool) {
	p := a.l.pant
	if si {
		a.enTintas = &tintasPuestas{a: a, sobreimprime: true, quitadas: map[string]bool{}, hojas: map[int]*hojaSeparada{}}
		// Hace falta la hoja, sin nada a medio hacer encima.
		p.barra.Herramienta = Mano
		if p.enColumna() != nil {
			p.dejarColumna(nil)
		}
	} else {
		p.dejarTintas()
	}
	p.Recomponer()
	a.rehacer()
	p.seguirTintas()
}

// dejarTintas vuelve al dibujo de siempre.
func (p *Pantalla) dejarTintas() {
	v := p.tintas()
	if v == nil {
		return
	}
	v.olvidar()
	v.a.enTintas = nil
	for h := range p.todasLasHojas() {
		p.entintar(h)
	}
}

// tintasAlDia la quita al coger otra herramienta o al leer en una columna: lo de la imprenta tapa
// el dibujo, y para cambiarlo hay que verlo.
func (p *Pantalla) tintasAlDia() {
	if v := p.tintas(); v != nil && (p.barra.Herramienta != Mano || p.enColumna() != nil) {
		p.dejarTintas()
		v.a.l.Recomponer()
	}
}

// olvidar da por viejo lo que hay, que sigue a la vista hasta que llegue lo nuevo.
func (v *tintasPuestas) olvidar() {
	v.tanda++
	v.enVuelo = 0
	if v.parar != nil {
		v.parar()
	}
}

// otroPapel vuelve a pedirlas todas: es otro el papel, el documento o la sobreimpresión.
func (a *panelImprenta) otroPapel() {
	if v := a.enTintas; v != nil {
		v.olvidar()
		v.seguir()
	}
}

// aLaVista son las páginas de las que se ve algo, en cualquiera de las ventanas.
func (p *Pantalla) aLaVista() (ns []int) {
	p.enCada(func() {
		if p.desplazar == nil {
			return
		}
		for _, h := range p.hojas {
			y := h.Position().Y - p.desplazar.Offset.Y
			if y+h.Size().Height > 0 && y < p.desplazar.Size().Height && !slices.Contains(ns, h.Numero()) {
				ns = append(ns, h.Numero())
			}
		}
	})
	return ns
}

// seguir separa la siguiente de las que se ven y suelta las demás: cada una son decenas de megas.
func (v *tintasPuestas) seguir() {
	p := v.a.l.pant
	if v.a.enTintas != v || p.doc == nil || p.Contenido == nil {
		return
	}
	if v.de != p.Contenido {
		v.olvidar()
		v.de = p.Contenido
	}
	ven := p.aLaVista()
	if len(ven) == 0 { // recién montadas, aún no están en su sitio
		return
	}
	for n := range v.hojas {
		if !slices.Contains(ven, n) {
			delete(v.hojas, n)
			p.entintarPagina(n)
		}
	}
	if v.enVuelo != 0 {
		return
	}
	for _, n := range ven {
		if s := v.hojas[n]; s == nil || s.tanda != v.tanda || s.escala != p.escalaEnTintas(n) {
			v.separar(n)
			return
		}
	}
}

func (p *Pantalla) seguirTintas() {
	if v := p.tintas(); v != nil {
		v.seguir()
	}
}

// escalaEnTintas es la del dibujo de esa página.
func (p *Pantalla) escalaEnTintas(n int) float64 {
	if p.escala == 0 {
		p.escala = p.escalaDeDibujo()
	}
	return p.escalaDe(n)
}

// separar pide `op: tintas` de esa página.
func (v *tintasPuestas) separar(n int) {
	p, a := v.a.l.pant, v.a
	doc, tanda, escala := p.doc, v.tanda, p.escalaEnTintas(n)
	ctx, parar := context.WithTimeout(p.ctx, plazo)
	v.enVuelo, v.parar = n, parar
	campos := map[string]string{
		"op": "tintas", "pagina": strconv.Itoa(n), "escala": strconv.FormatFloat(escala, 'f', -1, 64),
		"anotaciones": string(motor.SinComentarios),
	}
	if !v.sobreimprime {
		campos["sobreimpresion"] = "0"
	}
	a.enCampos(campos)
	go func() {
		defer parar()
		var leido motor.TintasDeLaPagina
		var pagina *motor.PaginaEnTintas
		err := doc.Leer(ctx, "/pdf/tools", campos, &leido)
		if err == nil {
			pagina, err = leido.Pagina()
		}
		fyne.Do(func() { //nolint:contextcheck // la lupa que se repinta pide lo suyo, que no va con el plazo de esto
			defer p.avisarRed()
			if a.enTintas != v || p.doc != doc || v.tanda != tanda {
				return
			}
			v.enVuelo = 0
			s := &hojaSeparada{tintas: pagina, escala: escala, tanda: tanda}
			if err != nil {
				s.fallo = p.mensajeDeError(err, "pdf.page.failed")
			} else if antes := v.hojas[n]; antes != nil {
				s.dibujo, s.maxima, s.pasa = antes.dibujo, antes.maxima, antes.pasa
			}
			v.hojas[n] = s
			p.entintarPagina(n)
			v.pintar(n)
			a.rehacer()
			v.seguir()
		})
	}()
}

// tope es la suma de tinta desde la que se marca: la escrita, o la que aguanta el papel.
func (v *tintasPuestas) tope(pg *motor.PaginaEnTintas) float64 {
	if n, err := strconv.ParseFloat(v.a.limites[limiteDeTinta], 64); err == nil {
		return n
	}
	return pg.Tope
}

// pintar vuelve a juntar las planchas de esa página, sin parar la pantalla.
func (v *tintasPuestas) pintar(n int) {
	s := v.hojas[n]
	if s == nil || s.tintas == nil {
		return
	}
	v.turno++
	s.pintando = v.turno
	turno, tope := v.turno, v.tope(s.tintas)
	ver := motor.VistaDeTintas{Quitadas: v.indices(s.tintas), Marca: color.RGBA{R: 255, A: 255}}
	if v.marca {
		ver.Tope = tope
	}
	go func() {
		dibujo := s.tintas.Componer(ver)
		maxima, pasa := s.tintas.Carga(ver.Quitadas, tope)
		fyne.Do(func() {
			if v.a.enTintas != v || v.hojas[n] != s || s.pintando != turno {
				return
			}
			s.pintando, s.dibujo, s.maxima, s.pasa = 0, dibujo, maxima, pasa
			v.a.l.pant.entintarPagina(n)
			if v.marca {
				v.a.rehacer()
			}
		})
	}()
}

// repintar junta otra vez las que se ven.
func (v *tintasPuestas) repintar() {
	for n := range v.hojas {
		v.pintar(n)
	}
	v.decir()
	v.a.rehacer()
}

func (v *tintasPuestas) indices(pg *motor.PaginaEnTintas) (ks []int) {
	for k, x := range pg.Planchas {
		if v.quitadas[x.Nombre] {
			ks = append(ks, k)
		}
	}
	return ks
}

func (p *Pantalla) entintarPagina(n int) {
	for h := range p.todasLasHojas() {
		if h.Numero() == n {
			p.entintar(h)
		}
	}
	p.refrescarLupa()
}

// entintar lleva a una hoja lo que haya de su página.
func (p *Pantalla) entintar(h *Hoja) {
	var dibujo *image.RGBA
	if v := p.tintas(); v != nil && v.hojas[h.Numero()] != nil {
		dibujo = v.hojas[h.Numero()].dibujo
	}
	h.ponerTintas(dibujo, p.miraDe(h))
}

// ---- Un punto ----

// medir es cuánta hay de cada una en un punto, por su nombre, y lo que suman las que se ven.
func (v *tintasPuestas) medir(q *puntoDeTintas) (cuanto map[string]float64, suma float64) {
	if q == nil || v.hojas[q.pagina] == nil || v.hojas[q.pagina].tintas == nil {
		return nil, 0
	}
	pg := v.hojas[q.pagina].tintas
	i := int(q.y*float64(pg.Alto))*pg.Ancho + int(q.x*float64(pg.Ancho))
	cuanto = make(map[string]float64, len(pg.Planchas))
	for _, x := range pg.Planchas {
		n := float64(x.Puntos[i]) * 100 / 255
		cuanto[x.Nombre] = n
		if !v.quitadas[x.Nombre] {
			suma += n
		}
	}
	return cuanto, suma
}

// puntoEn es ese sitio de la hoja como se ve, en puntos del papel, en su página sin girar.
func puntoEn(h *Hoja, q [2]float64) *puntoDeTintas {
	vista := h.vista()
	x, y := q[0]/vista.Ancho, q[1]/vista.Alto
	switch h.giro {
	case 90:
		x, y = y, 1-x
	case 180:
		x, y = 1-x, 1-y
	case 270:
		x, y = 1-y, x
	}
	return &puntoDeTintas{pagina: h.Numero(), x: enLaPagina(x), y: enLaPagina(y)}
}

func enLaPagina(n float64) float64 { return min(max(n, 0), 0.9999) }

// pasarPorTintas dice en el panel lo que hay bajo el puntero.
func (p *Pantalla) pasarPorTintas(h *Hoja, q [2]float64, dentro bool) {
	v := p.tintas()
	if v == nil {
		return
	}
	v.bajo = nil
	if dentro {
		v.bajo = puntoEn(h, q)
	}
	v.decir()
}

// fijarPunto deja puesto el que se pulsa: con el dedo no se pasa por encima.
func (p *Pantalla) fijarPunto(h *Hoja, q [2]float64) {
	if v := p.tintas(); v != nil {
		v.fijar(puntoEn(h, q))
	}
}

func (v *tintasPuestas) fijar(q *puntoDeTintas) {
	v.fijo = q
	p := v.a.l.pant
	for h := range p.todasLasHojas() {
		if h.mira != nil {
			h.mira.colocar()
			h.mira.Refresh()
		}
	}
	v.decir()
	if p.enEstrecho() {
		p.Recomponer() // lo dice la franja
	}
}

func (v *tintasPuestas) porciento(n float64) string {
	return i18n.FormatPercent(i18n.Locale(v.a.l.pant.Idioma), math.Round(n)/100)
}

// lectura es lo que se mide en un punto, dicho seguido: las que ponen algo y lo que suman.
func (v *tintasPuestas) lectura(q *puntoDeTintas) string {
	cuanto, suma := v.medir(q)
	if cuanto == nil {
		return ""
	}
	var partes []string
	for _, x := range v.hojas[q.pagina].tintas.Planchas {
		if n := cuanto[x.Nombre]; n > 0 {
			partes = append(partes, v.a.nombreDeTinta(x.Nombre)+" "+v.porciento(n))
		}
	}
	return strings.Join(append(partes, v.a.t("sheet.total")+" "+v.porciento(suma)), ", ")
}

// decir pone en el panel lo del punto señalado o, si no, lo del que se dejó puesto.
func (v *tintasPuestas) decir() {
	q := v.bajo
	if q == nil {
		q = v.fijo
	}
	cuanto, suma := v.medir(q)
	poner := func(nombre, texto string) {
		if x, hay := v.a.mandos.puestos[nombre].(*valorDeTinta); hay {
			x.poner(texto)
		}
	}
	for nombre := range v.planchas() {
		texto := ""
		if cuanto != nil {
			texto = v.porciento(cuanto[nombre])
		}
		poner("medida "+nombre, texto)
	}
	texto := ""
	if cuanto != nil {
		texto = v.porciento(suma)
	}
	poner("medida", texto)
}

// ---- El panel ----

// planchas son las de todas las hojas que se ven, por su nombre.
func (v *tintasPuestas) planchas() map[string]motor.PlanchaDeTinta {
	out := map[string]motor.PlanchaDeTinta{}
	for _, s := range v.hojas {
		if s.tintas != nil {
			for _, x := range s.tintas.Planchas {
				out[x.Nombre] = x
			}
		}
	}
	return out
}

// vistaEnTintas es la parte del panel de verlas como en la imprenta.
func (a *panelImprenta) vistaEnTintas(ancho float32) fyne.CanvasObject {
	v := a.enTintas
	partes := []fyne.CanvasObject{a.casilla("ver", "pdf.press.view", v != nil, ancho, a.verEnTintas)}
	if v == nil {
		return partes[0]
	}
	s := v.hojas[a.l.pant.PaginaActual]
	switch {
	case s != nil && s.fallo != "":
		otra := mandoDe(&a.mandos, "reseparar", func() *Accion {
			return paraElDedo(botonPanel(a.t("pdf.retry"), tema.TextoXS, tema.Espacio(1.5), func() { a.otroPapel() }))
		})
		partes = append(partes, ui.NuevoParrafo(s.fallo, tema.TextoXS, ui.Normal, "danger-text", varianteDeAhora()).A(ancho), container.New(alPrincipio{}, otra))
	case s == nil:
		partes = append(partes, textoDeDialogo(a.t("pdf.working"), ancho))
	}
	if filas := v.filas(ancho); len(filas) > 0 {
		partes = append(partes, apilar(tema.Espacio(1), filas...), textoDeDialogo(a.t("pdf.press.view.point"), ancho))
	}
	partes = append(partes,
		a.casilla("sobreimpresion", "pdf.press.view.overprint", v.sobreimprime, ancho, func(si bool) { v.sobreimprime = si; a.otroPapel() }),
		a.casilla("marcar", "pdf.press.view.limit", v.marca, ancho, func(si bool) { v.marca = si; v.repintar() }))
	if v.marca {
		partes = append(partes, v.carga(s, ancho)...)
	}
	return apilar(tema.Espacio(2), partes...)
}

func (a *panelImprenta) casilla(mando, clave string, puesta bool, ancho float32, f func(bool)) fyne.CanvasObject {
	c := mandoDe(&a.mandos, mando, func() *casillaNativa { return casillaDeFirma(a.t(clave), puesta, nil) })
	c.marcada, c.AlCambiar = puesta, f
	return enDialogo(c, ancho)
}

// filas son las tintas, con su casilla, su muestra y cuánta hay en el punto, y lo que suman.
func (v *tintasPuestas) filas(ancho float32) []fyne.CanvasObject {
	a, planchas := v.a, v.planchas()
	if len(planchas) == 0 {
		return nil
	}
	orden := append(make([]string, 0, 4+len(planchas)), "Cyan", "Magenta", "Yellow", "Black")
	orden = append(orden, slices.Sorted(func(yield func(string) bool) {
		for nombre, x := range planchas {
			if x.Directa && !yield(nombre) {
				return
			}
		}
	})...)
	lado := tema.Espacio(3)
	filas := make([]fyne.CanvasObject, 0, len(orden)+1)
	valor := func(nombre string) *valorDeTinta {
		return mandoDe(&a.mandos, strings.TrimSpace("medida "+nombre), nuevoValorDeTinta)
	}
	for _, nombre := range orden {
		pasos := planchas[nombre].Pasos
		lleno := pasos[len(pasos)-1]
		muestra := canvas.NewRectangle(color.NRGBA{R: lleno[0], G: lleno[1], B: lleno[2], A: 255})
		muestra.CornerRadius, muestra.StrokeWidth, muestra.StrokeColor = 0.125*tema.Rem, tema.Borde, tema.Color("border", varianteDeAhora())
		medida := valor(nombre)
		c := mandoDe(&a.mandos, "tinta "+nombre, func() *casillaNativa { return casillaDeFirma(a.nombreDeTinta(nombre), true, nil) })
		c.marcada = !v.quitadas[nombre]
		c.AlCambiar = func(si bool) { v.quitadas[nombre] = !si; v.repintar() }
		derecha := container.New(filaCentrada{tema.Espacio(1.5)}, container.NewGridWrap(fyne.NewSquareSize(lado), muestra), medida)
		filas = append(filas, container.New(aLosLados{}, enDialogo(c, ancho-derecha.MinSize().Width-tema.Espacio(1)), derecha))
	}
	total := ui.NuevoRotulo(a.t("sheet.total"), tema.TextoXS, ui.SemiNegrita, "text")
	filas = append(filas, container.New(aLosLados{}, total, valor("")))
	v.decir()
	return filas
}

func (a *panelImprenta) nombreDeTinta(nombre string) string {
	if s, hay := tintasDeSiempre[nombre]; hay {
		return a.t(s.clave)
	}
	return nombre
}

// carga es el límite, y lo más cargado de la página que se mira.
func (v *tintasPuestas) carga(s *hojaSeparada, ancho float32) (partes []fyne.CanvasObject) {
	a := v.a
	if a.informe != nil {
		tinta := limitesDeImprenta[len(limitesDeImprenta)-1]
		partes = append(partes, etiquetado(a.t(tinta.clave), ancho, a.campoDeLimite(tinta, ancho)))
	}
	if s == nil || s.dibujo == nil || s.tintas == nil {
		return partes
	}
	partes = append(partes, ui.NuevoParrafo(a.l.t("pdf.press.view.max", i18n.Vars{"n": v.porciento(s.maxima)}), tema.TextoXS, ui.Normal, "text", varianteDeAhora()).A(ancho))
	if s.pasa > 0 {
		partes = append(partes, conGlifo(iconos.Aviso, "warning-text", a.l.t("pdf.press.view.over", i18n.Vars{"n": v.parte(s.pasa)}), "warning-text", ancho))
	}
	return partes
}

// parte es la de la página: una línea que se pasa no es el 0 %.
func (v *tintasPuestas) parte(n float64) string {
	const minimo = 0.01
	l := i18n.Locale(v.a.l.pant.Idioma)
	texto := i18n.FormatNumber(l, math.Round(max(n, minimo)*100)/100) + "\u00a0%"
	if n < minimo {
		return "< " + texto
	}
	return texto
}

// franjaTintas dice que se está viendo así, y cómo se deja. En un teléfono el panel está cerrado:
// también dice lo que se mide.
func (p *Pantalla) franjaTintas() fyne.CanvasObject {
	v := p.tintas()
	if v == nil {
		return nil
	}
	texto := p.tv("pdf.press.view.on", i18n.Vars{"name": v.a.nombreDelPapel()})
	if s := v.lectura(v.fijo); s != "" && p.enEstrecho() {
		texto = s // el panel, que es donde se lee, taparía la página
	}
	return p.franjaDeMandos(texto, p.mandoDeFranja(iconos.Cerrar, "pdf.press.view.stop", func() { v.a.verEnTintas(false) }))
}

// valorDeTinta es un tanto por ciento que cambia con el puntero, sin rehacer el panel.
type valorDeTinta struct {
	widget.BaseWidget
	texto *canvas.Text
}

func nuevoValorDeTinta() *valorDeTinta {
	x := &valorDeTinta{texto: ui.Texto("", tema.TextoXS, ui.Normal, tema.Color("text", varianteDeAhora()))}
	x.texto.Alignment = fyne.TextAlignTrailing
	x.ExtendBaseWidget(x)
	return x
}

func (x *valorDeTinta) poner(s string) {
	if x.texto.Text != s {
		x.texto.Text = s
		x.texto.Refresh()
	}
}

// MinSize es la de «400 %»: la fila no se mueve con lo que diga.
func (x *valorDeTinta) MinSize() fyne.Size {
	return fyne.NewSize(ui.Medir("400\u00a0%", tema.TextoXS, ui.Normal).Width, tema.TextoXS.Linea)
}

// AccessibilityLabel es lo que se lee.
func (x *valorDeTinta) AccessibilityLabel() string { return x.texto.Text }

func (x *valorDeTinta) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(x.texto)
}

// ---- En la hoja ----

// ponerTintas pone, en vez del de la página, el dibujo de sus tintas; nil, el de siempre.
func (h *Hoja) ponerTintas(dibujo *image.RGBA, m *miraDeTintas) {
	var img image.Image
	if dibujo != nil {
		img = dibujo
	}
	h.mu.Lock()
	igual := h.entintada == img
	h.entintada, h.hecha, h.girada = img, nil, nil
	h.mu.Unlock()
	if igual && h.mira == m {
		return
	}
	antes := h.mira
	h.mira = m
	h.Refresh()
	if antes != nil && antes != m && antes.enfocada {
		if c := fyne.CurrentApp().Driver().CanvasForObject(antes.v.a.l.pant.raiz); c != nil {
			c.Unfocus() // las teclas vuelven a ser del documento
		}
	}
}

// miraDe es la de esa hoja, si se están viendo sus tintas.
func (p *Pantalla) miraDe(h *Hoja) *miraDeTintas {
	v := p.tintas()
	if v == nil || v.hojas[h.Numero()] == nil || v.hojas[h.Numero()].tintas == nil {
		return nil
	}
	if h.mira != nil && h.mira.v == v {
		return h.mira
	}
	m := &miraDeTintas{v: v, h: h, sobre: canvas.NewCircle(color.Transparent), aro: canvas.NewCircle(color.Transparent)}
	m.ExtendBaseWidget(m)
	m.tapa = &tapaDeTintas{v: v, h: h}
	m.tapa.ExtendBaseWidget(m.tapa)
	return m
}

// miraDeTintas es el punto que se mide y se deja puesto. Sin él no se ve: está para el tabulador,
// que lo pone en el centro.
type miraDeTintas struct {
	widget.BaseWidget
	v          *tintasPuestas
	h          *Hoja
	enfocada   bool
	sobre, aro *canvas.Circle
	// tapa es por donde pasa el puntero con la vista girada, que no lleva la de elegir texto.
	tapa *tapaDeTintas
}

var ladoDeMira = tema.Espacio(6)

// punto es dónde está: el que se dejó puesto, si es de esta página, o el centro.
func (m *miraDeTintas) punto() (q puntoDeTintas, puesto bool) {
	if f := m.v.fijo; f != nil && f.pagina == m.h.Numero() {
		return *f, true
	}
	return puntoDeTintas{pagina: m.h.Numero(), x: 0.5, y: 0.5}, false
}

// colocar la lleva a su sitio en la hoja como se ve.
func (m *miraDeTintas) colocar() {
	q, _ := m.punto()
	x, y := q.x, q.y
	switch m.h.giro {
	case 90:
		x, y = 1-y, x
	case 180:
		x, y = 1-x, 1-y
	case 270:
		x, y = y, 1-x
	}
	ancho, alto := MedidaPapel(m.h.vista(), m.h.zoom)
	m.Resize(fyne.NewSquareSize(ladoDeMira))
	m.Move(fyne.NewPos(float32(x)*ancho-ladoDeMira/2, float32(y)*alto-ladoDeMira/2))
	m.tapa.Resize(fyne.NewSize(ancho, alto))
}

// FocusGained la pone.
func (m *miraDeTintas) FocusGained() {
	m.enfocada = true
	if q, puesto := m.punto(); !puesto {
		m.v.fijar(&q)
	}
	m.Refresh()
}

// FocusLost deja solo el círculo.
func (m *miraDeTintas) FocusLost() { m.enfocada = false; m.Refresh() }

// TypedRune no hace nada.
func (m *miraDeTintas) TypedRune(rune) {}

// TypedKey la mueve con las flechas de dos en dos píxeles, y de veinte en veinte con Mayúsculas.
func (m *miraDeTintas) TypedKey(e *fyne.KeyEvent) {
	hacia, es := map[fyne.KeyName][2]float64{
		fyne.KeyLeft: {-1, 0}, fyne.KeyRight: {1, 0}, fyne.KeyUp: {0, -1}, fyne.KeyDown: {0, 1},
	}[e.Name]
	if !es {
		teclaAjena(m.v.a.l.pant, m, e)
		return
	}
	paso := 2 / m.h.zoom
	if mayusculas() {
		paso *= 10
	}
	dx, dy := hacia[0]*paso, hacia[1]*paso
	switch m.h.giro {
	case 90:
		dx, dy = dy, -dx
	case 180:
		dx, dy = -dx, -dy
	case 270:
		dx, dy = -dy, dx
	}
	q, _ := m.punto()
	q.x, q.y = enLaPagina(q.x+dx/m.h.pagina.Ancho), enLaPagina(q.y+dy/m.h.pagina.Alto)
	m.v.bajo = nil
	m.v.fijar(&q)
}

// AccessibilityLabel dice qué es y lo que mide.
func (m *miraDeTintas) AccessibilityLabel() string {
	q, _ := m.punto()
	return m.v.a.t("pdf.press.view.mark") + ", " + m.v.lectura(&q)
}

func (m *miraDeTintas) CreateRenderer() fyne.WidgetRenderer {
	r := &miraRenderer{m: m}
	r.Refresh()
	return r
}

type miraRenderer struct{ m *miraDeTintas }

func (r *miraRenderer) MinSize() fyne.Size { return fyne.NewSquareSize(ladoDeMira) }
func (r *miraRenderer) Destroy()           {}
func (r *miraRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.m.sobre, r.m.aro}
}

func (r *miraRenderer) Layout(t fyne.Size) {
	r.m.sobre.Resize(t)
	r.m.aro.Move(fyne.NewPos(1, 1))
	r.m.aro.Resize(t.SubtractWidthHeight(2, 2))
}

func (r *miraRenderer) Refresh() {
	// Blanco entre dos negros: se ve sobre cualquier color.
	m := r.m
	_, puesta := m.punto()
	m.sobre.StrokeWidth, m.aro.StrokeWidth = 4, 2
	m.sobre.StrokeColor, m.aro.StrokeColor = color.Black, color.White
	if m.enfocada {
		m.sobre.StrokeColor = tema.Color("focus-ring", varianteDeAhora())
	}
	for _, c := range []*canvas.Circle{m.sobre, m.aro} {
		c.Hidden = !puesta && !m.enfocada
		c.Refresh()
	}
}

// tapaDeTintas dice por dónde va el puntero y dónde se pulsa, con la vista girada.
type tapaDeTintas struct {
	widget.BaseWidget
	v *tintasPuestas
	h *Hoja
}

var (
	_ desktop.Hoverable = (*tapaDeTintas)(nil)
	_ fyne.Tappable     = (*tapaDeTintas)(nil)
	_ fyne.Focusable    = (*miraDeTintas)(nil)
)

func (t *tapaDeTintas) en(pos fyne.Position) [2]float64 {
	return [2]float64{float64(pos.X) / t.h.zoom, float64(pos.Y) / t.h.zoom}
}

// Tapped deja puesto el punto.
func (t *tapaDeTintas) Tapped(e *fyne.PointEvent) { t.v.a.l.pant.fijarPunto(t.h, t.en(e.Position)) }

// MouseIn no hace nada: lo que importa es por dónde se va moviendo.
func (t *tapaDeTintas) MouseIn(*desktop.MouseEvent) {}

// MouseMoved dice por dónde va.
func (t *tapaDeTintas) MouseMoved(e *desktop.MouseEvent) {
	t.v.a.l.pant.pasarPorTintas(t.h, t.en(e.Position), true)
}

// MouseOut deja de medir.
func (t *tapaDeTintas) MouseOut() { t.v.a.l.pant.pasarPorTintas(t.h, [2]float64{}, false) }

func (t *tapaDeTintas) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}
