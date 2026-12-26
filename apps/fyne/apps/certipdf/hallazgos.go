// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo buscado, marcado sobre la hoja, con siguiente y anterior: el `ResaltarHallazgos` de la
// web. Las zonas las da el motor (`buscar-zonas`), que recorre el documento entero: se piden
// cuando se deja de escribir y no en cada tecla.

// esperaAlEscribir es cuánto se espera a que se siga escribiendo.
var esperaAlEscribir = 500 * time.Millisecond

// busqueda es qué se busca y cómo.
type busqueda struct {
	consulta                string
	exacta, entera          bool
	comentarios, marcadores bool // también en ellos
}

// seBusca: con menos letras se encontraría casi todo.
func (b busqueda) seBusca() bool { return len([]rune(b.consulta)) >= 2 }

// peticion es como la pide el motor. El orden de lo que contesta es siempre el mismo.
func (b busqueda) peticion() map[string]string {
	pide, _ := json.Marshal(map[string]any{
		"textos": []string{b.consulta}, "palabra_entera": b.entera, "distinguir_mayusculas": b.exacta,
		"comentarios": b.comentarios, "marcadores": b.marcadores, "contexto": true,
	})
	return map[string]string{"op": "buscar-zonas", "busqueda": string(pide)}
}

// opciones son las casillas de cómo se busca.
func (b *busqueda) opciones(casilla func(clave string, marcada bool, f func(bool)) fyne.CanvasObject) []fyne.CanvasObject {
	return []fyne.CanvasObject{
		casilla("find.matchCase", b.exacta, func(v bool) { b.exacta = v }),
		casilla("pdf.redactSearch.word", b.entera, func(v bool) { b.entera = v }),
		casilla("pdf.search.comments", b.comentarios, func(v bool) { b.comentarios = v }),
		casilla("pdf.search.bookmarks", b.marcadores, func(v bool) { b.marcadores = v }),
	}
}

// hallazgos es lo que hay de lo buscado y por cuál se va.
type hallazgos struct {
	busqueda
	lista []ZonaEncontrada
	cual  int

	buscando, fallo, hayMas bool
	// turno cambia con cada búsqueda: lo que conteste una anterior ya no vale.
	turno int
	reloj *time.Timer
	parar context.CancelFunc
}

func (h *hallazgos) hay() bool { return len(h.lista) > 0 }

// marcas son las que caen en esa página. Un documento puede llevar texto fuera de lo que
// enseña, y lo que sobresale no se pinta: caería sobre la hoja de al lado.
func (h *hallazgos) marcas(pag Pagina, seVe func(ZonaEncontrada) bool) []Marca {
	var out []Marca
	for i, z := range h.lista {
		if z.Pagina != pag.Numero-1 || !seVe(z) {
			continue
		}
		clase := MarcaHallazgo
		if i == h.cual {
			clase = MarcaHallazgoActual
		}
		c := pag.Caja
		for _, r := range z.Zonas {
			r = Rect{max(r[0], c[0]), max(r[1], c[1]), min(r[2], c[2]), min(r[3], c[3])}
			if r[0] < r[2] && r[1] < r[3] {
				out = append(out, Marca{Rect: r, Clase: clase, Titulo: z.Texto})
			}
		}
	}
	return out
}

// rectanguloDeHallazgo es el subrayador de lo buscado, más fuerte y con su contorno en el
// que se mira.
func rectanguloDeHallazgo(actual bool, zoom float64, v tema.Variante) fyne.CanvasObject {
	q := canvas.NewRectangle(fondoDeHallazgo(v))
	if actual {
		a := tema.Color("warning", v)
		q.FillColor = color.NRGBA{R: a.R, G: a.G, B: a.B, A: 102}
		q.StrokeColor, q.StrokeWidth = tema.Color("warning-text", v), float32(1.5*zoom)
	}
	return q
}

func fondoDeHallazgo(v tema.Variante) color.NRGBA {
	a := tema.Color("warning", v)
	return color.NRGBA{R: a.R, G: a.G, B: a.B, A: 51}
}

// resaltar busca en las hojas lo que se escribe en el panel.
func (p *Pantalla) resaltar(q string) {
	if p == nil {
		return
	}
	p.halla.consulta = strings.TrimSpace(q)
	p.pedirHallazgos()
}

// olvidarBusqueda deja lo que haya en vuelo sin efecto y las hojas limpias.
func (p *Pantalla) olvidarBusqueda() {
	h := &p.halla
	h.turno++
	if h.reloj != nil {
		h.reloj.Stop()
	}
	if h.parar != nil {
		h.parar()
	}
	antes := h.lista
	h.lista, h.cual, h.buscando, h.fallo, h.hayMas, h.reloj, h.parar = nil, 0, false, false, false, nil, nil
	p.remarcar(antes)
}

// quitarHallazgos es cerrar el buscador.
func (p *Pantalla) quitarHallazgos() {
	p.halla.consulta = ""
	habia := p.halla.hay()
	p.olvidarBusqueda()
	if habia {
		p.Recomponer()
	}
}

// pedirHallazgos busca de nuevo, con un respiro por si se sigue escribiendo.
func (p *Pantalla) pedirHallazgos() { p.buscarHallazgos(-1, esperaAlEscribir) }

// buscarHallazgos busca, y al acabar va al de ese número; si es -1, se queda en el primero
// desde la página que se ve.
func (p *Pantalla) buscarHallazgos(ese int, espera time.Duration) {
	habia := p.halla.hay()
	p.olvidarBusqueda()
	if habia {
		p.Recomponer()
	}
	h, doc := &p.halla, p.doc
	if !h.seBusca() || doc == nil {
		return
	}
	h.buscando = true
	turno, pide := h.turno, h.peticion()
	ctx, parar := context.WithTimeout(p.ctx, plazo+espera)
	h.parar = parar
	h.reloj = time.AfterFunc(espera, func() {
		defer parar()
		var r zonasEncontradas
		err := doc.Leer(ctx, "/pdf/edit", pide, &r)
		//nolint:contextcheck // las páginas que se pidan al repintar viven lo que el visor, no lo que esta búsqueda.
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || h.turno != turno {
				return
			}
			h.buscando, h.fallo = false, err != nil
			if err == nil {
				paginas := make([]int, len(r.Coincidencias))
				for i, z := range r.Coincidencias {
					paginas[i] = z.Pagina
				}
				h.lista, h.hayMas, h.cual = r.Coincidencias, r.HayMas, primerHallazgo(paginas, p.PaginaActual)
				p.remarcar(h.lista)
				if ese >= 0 && ese < len(h.lista) {
					p.irAHallazgo(ese)
				} else {
					p.verHallazgo(false)
				}
			}
			p.panelDeBuscar()
			p.Recomponer()
		})
	})
}

// buscarEsto pone esa búsqueda en el buscador, como si se hubiera escrito, y va al hallazgo de
// ese número. En una ventana estrecha el buscador se cierra, que taparía el documento.
func (p *Pantalla) buscarEsto(b busqueda, ese int) {
	if p.panel == nil || p.Contenido == nil {
		return
	}
	if x := p.panel.buscarP; x != nil {
		x.campo.PonerTexto(b.consulta)
		x.consulta = b.consulta
	}
	p.halla.busqueda = b
	p.buscarHallazgos(ese, 0)
	p.PanelAbierto = p.anchoVentana() >= Estrecho
	p.panel.Abrir(PanelBuscar)
	p.Recomponer()
}

// panelDeBuscar vuelve a pintar el panel, si está.
func (p *Pantalla) panelDeBuscar() {
	if p.panel != nil && p.panel.buscarP != nil {
		p.panel.buscarP.rehacer()
	}
}

// remarcar vuelve a poner las marcas de las hojas de esos hallazgos, y solo de esas.
func (p *Pantalla) remarcar(zonas ...[]ZonaEncontrada) {
	if p.Contenido == nil {
		return
	}
	paginas := map[int]bool{}
	for _, lista := range zonas {
		for _, z := range lista {
			paginas[z.Pagina+1] = true
		}
	}
	for h := range p.todasLasHojas() {
		if paginas[h.Numero()] {
			h.PonerMarcas(p.marcasDe(h.pagina))
		}
	}
	if c := p.enColumna(); c != nil {
		c.remarcar()
	}
}

// moverHallazgo pasa al siguiente (1) o al anterior (-1), dando la vuelta.
func (p *Pantalla) moverHallazgo(paso int) {
	if h := &p.halla; h.hay() {
		p.irAHallazgo((h.cual + paso + len(h.lista)) % len(h.lista))
	}
}

func (p *Pantalla) irAHallazgo(cual int) {
	h := &p.halla
	if p.enUnComentario(h.lista[cual]) {
		p.verComentarios(true)
	}
	antes := h.lista[h.cual]
	h.cual = cual
	p.remarcar([]ZonaEncontrada{antes, h.lista[cual]})
	p.verHallazgo(true)
	if p.panel != nil && p.panel.buscarP != nil {
		p.panel.buscarP.alMover()
	}
	p.Recomponer()
}

// enUnComentario es si está en uno o escrito en la página por uno.
func (p *Pantalla) enUnComentario(z ZonaEncontrada) bool {
	return z.Comentario != nil || slices.ContainsFunc(p.Contenido.Anotaciones, func(a AnotacionLeida) bool {
		return a.Tipo == "FreeText" && a.Pagina == z.Pagina && slices.ContainsFunc(z.Zonas, func(r Rect) bool {
			return r[0] < a.Rect[2] && a.Rect[0] < r[2] && r[1] < a.Rect[3] && a.Rect[1] < r[3]
		})
	})
}

// verHallazgo lleva a la vista el que se mira: ir a su página no basta si está al pie. Si
// ya se ve, no se mueve nada.
func (p *Pantalla) verHallazgo(apuntar bool) {
	h := &p.halla
	if !h.hay() || p.desplazar == nil {
		return
	}
	z := h.lista[h.cual]
	if z.Pagina < 0 {
		return // un marcador que no lleva a ninguna página
	}
	var zona Rect
	if len(z.Zonas) > 0 {
		zona = z.Zonas[0]
	}
	if c := p.enColumna(); c != nil {
		p.pararBajada()
		if apuntar {
			p.rastro = p.rastro.saltar(p.PaginaActual, z.Pagina+1)
		}
		c.verHallazgo()
		c.ponerPagina(z.Pagina + 1)
		return
	}
	p.verZona(z.Pagina, zona, apuntar)
}

// verZona lleva a la vista esa zona de esa página (desde 0), o su página si está vacía.
// `apuntar`: cuenta como un salto.
func (p *Pantalla) verZona(pagina int, zona Rect, apuntar bool) {
	n := pagina + 1
	p.pararBajada()
	if apuntar {
		p.rastro = p.rastro.saltar(p.PaginaActual, n)
	}
	if pagina < 0 || pagina >= len(p.hojas) || p.desplazar == nil || zona == (Rect{}) || p.enColumna() != nil {
		p.irSinApuntar(n)
		return
	}
	hoja := p.hojas[pagina]
	c := hoja.cajaVista(zona)
	x, y := hoja.Position().X+float32(c.X*hoja.zoom), hoja.Position().Y+float32(c.Y*hoja.zoom)
	ancho, alto := float32(c.Ancho*hoja.zoom), float32(c.Alto*hoja.zoom)
	const aire = 24
	d := p.desplazar
	ve := d.Size()
	if p.animDesplazar != nil {
		p.animDesplazar.Stop() // un viaje al principio de su página lo escondería
		p.animDesplazar = nil
	}
	if x < d.Offset.X || x+ancho > d.Offset.X+ve.Width {
		d.ScrollToOffset(fyne.NewPos(max(x-ve.Width/3, 0), d.Offset.Y))
		p.alDesplazar()
	}
	if y < d.Offset.Y+aire || y+alto > d.Offset.Y+ve.Height-aire {
		tope := max(p.rejilla.MinSize().Height-ve.Height, 0)
		p.desplazarA(min(max(y-ve.Height/3, 0), tope))
	}
	p.PaginaActual = n
	p.pedirLote(n)
	p.refrescarPagina()
}

// mandosDeHallazgos es lo que va bajo el campo de buscar: cómo se busca, cuántos hay y ir
// de uno a otro.
func (b *panelBuscar) mandosDeHallazgos() []fyne.CanvasObject {
	p := b.l.pant
	if p == nil {
		return nil
	}
	h := &p.halla
	casilla := func(clave string, marcada bool, f func(bool)) fyne.CanvasObject {
		c := casillaDeFirma(b.t(clave), marcada, func(v bool) { f(v); p.pedirHallazgos(); b.rehacer() })
		c.esc, c.tinta, c.hueco, c.ancho = tema.Texto2XS, "text-muted", tema.Espacio(2), anchoUtil()
		return c
	}
	partes := h.opciones(casilla)
	b.posicion = nil
	if h.seBusca() {
		estado := container.New(ui.Fila{})
		poner := func(texto string) {
			estado.Objects = []fyne.CanvasObject{ui.NuevoRotulo(texto, tema.Texto2XS, ui.Normal, "text-muted")}
		}
		switch {
		case h.buscando:
			poner(b.t("pdf.search.working"))
		case h.fallo:
			poner(b.t("pdf.search.failed"))
		case h.hay():
			b.posicion = func() {
				poner(b.l.t("find.position", i18n.Vars{"index": h.cual + 1, "total": len(h.lista)}))
				estado.Refresh()
			}
			b.posicion()
		default:
			poner(b.t("find.noMatches"))
		}
		boton := func(icono iconos.Icono, clave string, paso int) fyne.CanvasObject {
			x := botonBarra(icono, b.t(clave), tema.Espacio(7), iconos.TallaSM, func() { p.moverHallazgo(paso) })
			x.Inerte = !h.hay()
			return x
		}
		partes = append(partes, container.New(aLosLados{}, estado,
			container.New(ui.Fila{}, boton(iconos.ChevronArriba, "find.previous", -1), boton(iconos.ChevronAbajo, "find.next", 1))))
	}
	if h.hayMas {
		partes = append(partes, notaDialogo(b.t("pdf.search.more"), anchoUtil()))
	}
	return []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, partes...)}
}

// maxResultados son los que se enseñan a la vez: el tramo de la lista donde está el que se mira.
const maxResultados = 300

// resultados es la lista de lo encontrado. Pulsar uno va a él.
func (b *panelBuscar) resultados() []fyne.CanvasObject {
	b.filas = nil
	p := b.l.pant
	if p == nil || !p.halla.hay() {
		return nil
	}
	h := &p.halla
	b.desde = h.cual / maxResultados * maxResultados
	tramo := h.lista[b.desde:min(b.desde+maxResultados, len(h.lista))]
	objs := make([]fyne.CanvasObject, 0, len(tramo)+1)
	for i, z := range tramo {
		f := nuevaFilaResultado(b.dondeEsta(z), z, anchoUtil(), func() { p.irAHallazgo(b.desde + i) })
		f.actual = b.desde+i == h.cual
		b.filas, objs = append(b.filas, f), append(objs, f)
	}
	if len(tramo) < len(h.lista) {
		objs = append(objs, notaDialogo(b.l.t("pdf.comments.showing", i18n.Vars{"n": len(tramo), "total": len(h.lista)}), anchoUtil()))
	}
	return []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(1)}, objs...)}
}

// dondeEsta es la página de uno y, si no está escrito en ella, en qué está.
func (b *panelBuscar) dondeEsta(z ZonaEncontrada) string {
	var partes []string
	if z.Pagina >= 0 {
		partes = append(partes, b.l.t("pdf.page.n", i18n.Vars{"n": b.l.c.NombreDePagina(z.Pagina + 1)}))
	}
	switch {
	case z.Marcador != nil:
		partes = append(partes, b.t("pdf.panel.outline"))
	case z.Comentario != nil && *z.Comentario < len(b.l.c.Anotaciones):
		partes = append(partes, b.t(claveDeTipo(b.l.c.Anotaciones[*z.Comentario].Tipo)))
	}
	return strings.Join(partes, " · ")
}

// alMover pone al día la cuenta y la fila que se mira, sin rehacer el panel: quien va por la
// lista con el teclado perdería el foco.
func (b *panelBuscar) alMover() {
	cual := b.l.pant.halla.cual - b.desde
	if b.posicion == nil || cual < 0 || cual >= len(b.filas) {
		b.rehacer()
		return
	}
	b.posicion()
	for i, f := range b.filas {
		if f.actual != (i == cual) {
			f.actual = i == cual
			f.Refresh()
		}
	}
}

// teclaDeBuscar atiende, dentro del campo, F3 y Mayús+F3, que ahí no llegan al lienzo.
func (b *panelBuscar) teclaDeBuscar(e *fyne.KeyEvent) bool {
	if e.Name != fyne.KeyF3 || b.l.pant == nil {
		return false
	}
	b.l.pant.teclaDeHallazgo()
	return true
}

// teclaDeHallazgo es F3, y con Mayúsculas el anterior.
func (p *Pantalla) teclaDeHallazgo() {
	paso := 1
	if mayusculas() {
		paso = -1
	}
	p.moverHallazgo(paso)
}

// franjaHallazgos: en una ventana estrecha el buscador tapa el documento, y sin esto habría
// que volver a abrirlo para pasar al siguiente.
func (p *Pantalla) franjaHallazgos() fyne.CanvasObject {
	if !p.halla.hay() || p.anchoVentana() >= Estrecho {
		return nil
	}
	mover := func(icono iconos.Icono, clave string, paso int) fyne.CanvasObject {
		return p.barra.conPista(p.mandoDeFranja(icono, clave, func() { p.moverHallazgo(paso) }))
	}
	return p.franjaDeMandos(p.tv("find.position", i18n.Vars{"index": p.halla.cual + 1, "total": len(p.halla.lista)}),
		mover(iconos.ChevronArriba, "find.previous", -1), mover(iconos.ChevronAbajo, "find.next", 1))
}
