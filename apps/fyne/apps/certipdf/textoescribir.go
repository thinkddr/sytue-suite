// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"maps"
	"math"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

/*
Escribir en un texto de la página, en su sitio y con una letra como la suya.

ponytail: el editor de Fyne tiene una sola letra, sin separar ni estirar, y alinea a la izquierda
sin girar; el subrayado, el tachado y la sangría de una lista sí se ven mientras se escribe. Un
texto centrado, justificado, girado, espaciado o con varias letras se ve así; al guardarlo, el
motor lo deja como estaba.
*/

// emDeLista es la sangría visual de una lista mientras se escribe, en cuerpos (`emDeLista` del motor).
const emDeLista = 2

// escritura es el texto que se está escribiendo sobre su hoja. Vive en la pantalla: guardar vuelve
// a leer el documento y rehace las hojas.
type escritura struct {
	p *Pantalla
	// de es el texto como está guardado; sin ID, uno que se añade.
	de     TextoPuesto
	editor *ui.EditorPlano
	// tapa esconde el de debajo, y caja enseña hasta dónde se escribe. Las dos son del color que
	// tiene ahí la página. rayas dibuja el subrayado y el tachado en vivo sobre el editor.
	tapa, caja *canvas.Rectangle
	rayas      *fyne.Container
	fondo      color.NRGBA
	opciones   fyne.CanvasObject
	como       comoVa
	// mandado es lo último que se guardó, y saliendo, que se cierra en cuanto se lea si no se ha
	// tecleado más.
	mandado  string
	saliendo bool
	// cola es lo que espera a que acabe lo que se está guardando.
	cola []func(bien bool)
}

// comoVa es lo que dicen las opciones de lo seleccionado, o del párrafo del cursor si no hay nada.
type comoVa struct {
	letra
	lista string
	// parte: hay algo seleccionado.
	parte bool
}

// escribirElElegido abre el texto elegido, con eso detrás.
func (p *Pantalla) escribirElElegido(h *Hoja, anadir string) {
	suyos, _ := p.bloques.ahora(p.bloques.elegidas)
	if p.Trabajando || p.escribe != nil || len(suyos) != 1 || suyos[0].SoloMover != "" {
		return
	}
	p.escribir(h, suyos[0], anadir)
}

// anadirTexto abre un texto vacío donde se ha pulsado o en lo que se ha arrastrado.
func (p *Pantalla) anadirTexto(h *Hoja, g Gesto) {
	t := *p.ultimaLetra()
	t.Pagina, t.Alto = h.pagina.Numero-1, 1.15*t.Tamano
	x, y, ancho, _ := cajaDe(g.Desde[0], g.Desde[1], g.Hasta[0], g.Hasta[1])
	if ancho < t.Tamano {
		y = g.Desde[1] - t.Alto/2 // un clic: el renglón, donde se ha pulsado, y hasta el borde
	}
	t.Ancho = ancho
	t.Rect = rectPDF(h.pagina, Gesto{Desde: [2]float64{x, y}, Hasta: [2]float64{x + ancho, y + t.Alto}})
	p.escribir(h, t, "")
}

// anadirTextoSinDecirDonde lo abre hacia el centro de la página que se mira.
func (p *Pantalla) anadirTextoSinDecirDonde() {
	if p.escribe != nil {
		p.escribe.salir(nil)
		return
	}
	for _, h := range p.hojas {
		if h.pagina.Numero == p.PaginaActual && !p.Trabajando {
			p.elegirTextos(elegidos{})
			p.anadirTexto(h, Gesto{Desde: [2]float64{h.pagina.Ancho / 4, h.pagina.Alto / 3}, Hasta: [2]float64{h.pagina.Ancho * 3 / 4, h.pagina.Alto / 3}})
		}
	}
}

func (p *Pantalla) escribir(h *Hoja, t TextoPuesto, anadir string) {
	e := &escritura{
		p: p, de: t, mandado: t.Texto,
		tapa: canvas.NewRectangle(color.Transparent), caja: canvas.NewRectangle(color.Transparent),
		rayas: container.NewWithoutLayout(),
	}
	e.fondo = h.colorDelFondo(e.ocupa(h.pagina), e.tinta())
	e.editor = ui.NuevoEditorPlanoMultilinea(tema.TextoBase, nil)
	e.editor.Tecla, e.editor.Atajo = e.tecla, e.atajo
	e.editor.PonerTexto(t.Texto + anadir)
	e.editor.RevisarOrtografia(p.revision())
	p.escribe = e
	e.ponerOpciones()
	p.ponerMarcos()
	e.editor.AlCambiar(func(string) { e.alEscribir() })
	e.editor.OnCursorChanged = e.alMoverElCursor
	e.tomarFoco()
	e.asomar()
}

func (e *escritura) tomarFoco() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(e.editor); c != nil {
		c.Focus(e.editor)
	}
}

// ponerCursorEn lo lleva a la letra que hay en ese punto de la hoja.
func (e *escritura) ponerCursorEn(h *Hoja, q [2]float64) {
	if e == nil || e.de.Giro != 0 {
		return
	}
	en := fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(e.editor.Objeto().Position())
	ev := &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: en}, Button: desktop.MouseButtonPrimary}
	e.editor.MouseDown(ev)
	e.editor.MouseUp(ev)
}

// hoja es la que lo enseña ahora; nil si aún no la hay.
func (e *escritura) hoja() *Hoja {
	for _, h := range e.p.hojas {
		if h.escribe == e {
			return h
		}
	}
	return nil
}

// escrituraDe es la de esa hoja; nil si no se escribe en ella.
func (p *Pantalla) escrituraDe(h *Hoja) *escritura {
	if p.escribe == nil || p.escribe.de.Pagina != h.pagina.Numero-1 {
		return nil
	}
	return p.escribe
}

func (e *escritura) alEscribir() {
	if h := e.hoja(); h != nil {
		e.colocar(h)
	}
	e.asomar()
}

// asomar deja a la vista el renglón en el que se escribe.
func (e *escritura) asomar() {
	en := fyne.CurrentApp().Driver().AbsolutePositionForObject(e.editor.Objeto()).Add(e.editor.CursorPosition())
	e.p.asomarCaja(en, fyne.NewSize(1, float32(e.de.Interlineado*e.p.Zoom)))
}

// alMoverElCursor pone las opciones al día de lo que se acaba de seleccionar.
func (e *escritura) alMoverElCursor() {
	if e.comoVaAhora() != e.como {
		e.ponerOpciones()
		if h := e.hoja(); h != nil {
			h.Refresh()
		}
	}
}

// enLoGuardado es a qué runa de lo guardado corresponde una de lo escrito.
func (e *escritura) enLoGuardado(i int) int {
	antes, ahora := []rune(e.de.Texto), []rune(e.editor.Texto())
	igual, cola := loIgual(antes, ahora)
	switch {
	case i <= igual:
		return i
	case i >= len(ahora)-cola:
		return i + len(antes) - len(ahora)
	}
	return igual
}

// loIgual son las runas en las que empiezan igual, y en las que acaban.
func loIgual(antes, ahora []rune) (igual, cola int) {
	corto := min(len(antes), len(ahora))
	for igual < corto && antes[igual] == ahora[igual] {
		igual++
	}
	for cola < corto-igual && antes[len(antes)-1-cola] == ahora[len(ahora)-1-cola] {
		cola++
	}
	return igual, cola
}

func (e *escritura) comoVaAhora() comoVa {
	desde, hasta := e.editor.Seleccion()
	out := comoVa{lista: pdf.ListaDelTexto(e.editor.Texto(), desde, max(hasta, desde+1)), parte: desde < hasta}
	if out.parte {
		out.letra = e.de.letraDe(e.enLoGuardado(desde), e.enLoGuardado(hasta))
	} else {
		out.letra = e.de.letraDe(0, math.MaxInt)
	}
	return out
}

func (e *escritura) ponerOpciones() {
	e.como = e.comoVaAhora()
	t := e.de
	t.letra, t.Lista = e.como.letra, e.como.lista
	e.opciones = e.p.opcionesDeTexto(t, []TextoPuesto{e.de}, func(cambio map[string]any) {
		e.cambiar(cambio)
		e.tomarFoco()
	}, nil, e.p.menuDeTextos(e.porElCursor, func(string) { e.partir() }))
}

// cambiar le cambia la letra a lo seleccionado, o a todo si no hay nada, y guarda a la vez lo que
// se lleve escrito. Uno que aún no está en el documento solo se viste de otra manera.
func (e *escritura) cambiar(cambio map[string]any) {
	if lista, ok := cambio["lista"].(string); ok {
		e.enLista(lista)
		return
	}
	e.p.ultimaLetra().con(cambio)
	desde, hasta := e.editor.Seleccion()
	texto := e.editor.Texto()
	// Un índice lo es siempre de una parte, aunque sea todo lo que hay.
	parte := desde < hasta && (hasta-desde < len([]rune(texto)) || cambio["posicion"] != nil) && cambio["alinear"] == nil
	if parte {
		entero, letras := porPartes(cambio)
		if len(entero) > 0 && len(letras) > 0 {
			e.cambiar(entero)
			e.cambiar(letras)
			return
		}
		parte = len(letras) > 0
	}
	switch {
	case cambio["quitar"] == true:
		e.editor.PonerTexto("")
		e.salir(nil)
	case e.de.ID == "" && (!parte || strings.TrimSpace(texto) == ""):
		e.de.con(cambio)
		e.de.espaciar(cambio)
		e.ponerOpciones()
		if h := e.hoja(); h != nil {
			h.Refresh()
		}
	default:
		if e.de.ID == "" {
			e.guardar(texto, nil, false, nil)
		}
		if parte {
			cambio = maps.Clone(cambio)
			cambio["desde"], cambio["hasta"] = desde, hasta
		}
		e.guardar(texto, cambio, false, nil)
	}
}

func (e *escritura) tecla(k *fyne.KeyEvent) bool {
	switch k.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		return e.otroPunto()
	case fyne.KeyEscape:
		if e.ocupada() {
			e.luego(e.cerrar, nil)
		} else {
			e.cerrar()
		}
		return true
	default:
		return false
	}
}

func (e *escritura) atajo(s fyne.Shortcut) bool {
	c, ok := s.(*desktop.CustomShortcut)
	if !ok || c.Modifier != fyne.KeyModifierShortcutDefault {
		return false
	}
	switch c.KeyName {
	case fyne.KeyReturn, fyne.KeyEnter:
		e.salir(nil)
	case fyne.KeyB:
		e.cambiar(map[string]any{"negrita": !e.como.Negrita})
	case fyne.KeyI:
		e.cambiar(map[string]any{"cursiva": !e.como.Cursiva})
	case fyne.KeyU:
		e.cambiar(map[string]any{"subrayado": !e.como.Subrayado})
	case fyne.KeyHome, fyne.KeyEnd:
		return false
	default:
		f := e.p.atajos[c.KeyName]
		if f == nil {
			return false
		}
		f()
	}
	return true
}

// ocupada: lo último que se cambió se está guardando, o aún no se ha vuelto a leer.
func (e *escritura) ocupada() bool { return e.p.Trabajando || e.p.bloques.alLeer != nil }

// sinGuardar dice si lo escrito no está aún en el documento.
func (e *escritura) sinGuardar() bool {
	texto := e.editor.Texto()
	if e.de.ID == "" && strings.TrimSpace(texto) == "" {
		return false
	}
	return texto != e.de.Texto && (texto != e.mandado || e.p.Trabajando)
}

// cerrar quita el editor de la hoja y deja elegido el texto, con el teclado.
func (e *escritura) cerrar() {
	p := e.p
	p.escribe = nil
	if e.de.ID != "" {
		p.bloques.elegidas = elegidos{pagina: e.de.Pagina, ids: []string{e.de.ID}}
	}
	p.ponerMarcos()
	p.volverALoElegido()
}

// salir deja de escribir, y antes guarda lo escrito si ha cambiado.
func (e *escritura) salir(hecho func(bool)) {
	switch {
	case e.ocupada():
		e.luego(func() { e.salir(hecho) }, hecho)
	case e.sinGuardar():
		e.guardar(e.editor.Texto(), nil, true, hecho)
	default:
		e.cerrar()
		responder(hecho, true)
	}
}

// luego hace eso cuando acabe lo que se está guardando, si va bien y se sigue escribiendo; si no,
// lo contesta.
func (e *escritura) luego(f func(), hecho func(bool)) {
	e.cola = append(e.cola, func(bien bool) {
		if bien && e.p.escribe == e {
			f()
		} else {
			responder(hecho, bien)
		}
	})
}

// seguirConLaCola hace lo que esperaba, de uno en uno: cada cosa puede volver a guardar.
func (e *escritura) seguirConLaCola(bien bool) {
	for len(e.cola) > 0 && (!bien || !e.ocupada()) {
		f := e.cola[0]
		e.cola = e.cola[1:]
		f(bien)
	}
}

// guardar manda ese texto, si ha cambiado, y ese cambio de letra, en una sola orden. Al salir, el
// editor se queda puesto hasta que se lee lo guardado: si falla no se pierde nada, y lo que se
// teclee mientras tanto, tampoco.
func (e *escritura) guardar(texto string, cambio map[string]any, salir bool, hecho func(bool)) {
	p := e.p
	if e.ocupada() {
		e.luego(func() { e.guardar(texto, cambio, salir, hecho) }, hecho)
		return
	}
	k := len(p.bloques.de[e.de.Pagina])
	x := porElegir{pagina: e.de.Pagina, total: k, donde: e.de.empiezaEn(p)}
	c := api.PDFCambio{Op: "editar-bloque"}
	datos := map[string]any{"pagina": e.de.Pagina, "texto": texto}
	if e.de.ID == "" {
		c.Op = "poner-texto"
		x.total++
		fuente := "sans"
		if e.de.Remate {
			fuente = "remate"
		}
		maps.Copy(datos, map[string]any{
			"rect": e.de.Rect, "tamano": e.de.Tamano, "color": e.de.Color, "negrita": e.de.Negrita,
			"cursiva": e.de.Cursiva, "fuente": fuente, "alinear": e.de.Alinear,
		})
		if e.de.Subrayado {
			datos["subrayado"] = true
		}
		if e.de.Tachado {
			datos["tachado"] = true
		}
		maps.Copy(datos, e.de.espaciado())
	} else {
		_, puestos := p.bloques.ahora(elegidos{pagina: e.de.Pagina, ids: []string{e.de.ID}})
		if len(puestos) == 1 {
			k = puestos[0]
		}
		datos["ids"] = []string{e.de.ID}
		if texto == e.de.Texto {
			delete(datos, "texto")
		}
		maps.Copy(datos, cambio)
	}
	if x.puestos = []int{k}; strings.TrimSpace(texto) == "" {
		x.total, x.puestos = x.total-1, nil
	}
	c.Datos = datos
	antes := e.mandado
	e.mandado, e.saliendo = texto, salir
	p.aplicarTextos(c, x, func(bien bool) {
		if !bien {
			e.mandado = antes
			e.noSeGuarda()
		}
		responder(hecho, bien)
	})
}

// noSeGuarda sigue como estaba, con lo escrito y su herramienta.
func (e *escritura) noSeGuarda() {
	p := e.p
	e.saliendo = false
	if p.barra.Herramienta != EditarTexto {
		p.barra.Herramienta = EditarTexto
		p.Recomponer()
	}
	e.seguirConLaCola(false)
	e.tomarFoco()
}

// alReleer sigue con el texto que hay ahora en su sitio, y con lo que estuviera esperando.
func (e *escritura) alReleer(x elegidos) {
	p := e.p
	suyos, _ := p.bloques.ahora(x)
	if len(suyos) == 1 {
		e.de = suyos[0]
	}
	if !e.sinGuardar() && (e.saliendo || len(suyos) == 0) {
		p.escribe, p.marcoEnfocado = nil, true
	} else {
		e.saliendo = false
		e.ponerOpciones()
	}
	e.seguirConLaCola(true)
}

// --- Cómo se ve --------------------------------------------------------------------

// tinta es la suya; un texto con trama o sin color se escribe en negro.
func (e *escritura) tinta() color.NRGBA { return colorDePapel(e.de.Color, color.NRGBA{A: 255}) }

// cabe es lo ancho que puede ser un renglón, como lo reparte el motor: el de un texto de renglones
// sueltos crece hasta el borde de la hoja.
func (t TextoPuesto) cabe(pag Pagina) float64 {
	if t.ID == "" && t.Ancho >= t.Tamano || t.Alinear == "justificado" || t.seReparte() {
		return t.Ancho
	}
	q := t.esquinas(pag)[0]
	sen, cos := math.Sincos(t.Giro * math.Pi / 180)
	queda := math.Hypot(pag.Ancho, pag.Alto)
	for _, eje := range [][3]float64{{cos, q[0], pag.Ancho}, {sen, q[1], pag.Alto}} {
		if eje[0] > 1e-9 {
			queda = min(queda, (eje[2]-eje[1])/eje[0])
		} else if eje[0] < -1e-9 {
			queda = min(queda, -eje[1]/eje[0])
		}
	}
	return max(t.Ancho, queda-t.Tamano/2)
}

// seReparte dice si algún párrafo suyo ocupa más de un renglón.
func (t TextoPuesto) seReparte() bool {
	if t.Interlineado <= 0 {
		return false
	}
	saltos := strings.Count(t.Texto, "\n")
	return int(math.Round((t.Alto-1.15*t.Tamano-float64(saltos)*t.EntreParrafos)/t.Interlineado)) > saltos
}

// ocupa es dónde se escribe, en el SVG, sin contar lo que crezca hacia abajo: en su sitio o, si va
// girado, derecho y con el mismo centro, sin salirse de la hoja.
func (e *escritura) ocupa(pag Pagina) CajaSVG {
	t := e.de
	c := CajaSVG{Ancho: min(t.cabe(pag), pag.Ancho), Alto: t.Alto}
	if t.Giro == 0 {
		q := t.esquinas(pag)[0]
		c.X, c.Y = q[0], q[1]
		return c
	}
	if c.Ancho > t.Ancho {
		// Hasta el borde de la hoja, puesto derecho, la taparía de lado a lado.
		c.Ancho = min(c.Ancho, max(2*t.Ancho, 12*t.Tamano))
	}
	r := RectEnSVG(pag, t.Rect)
	c.X = max(0, min(r.X+r.Ancho/2-c.Ancho/2, pag.Ancho-c.Ancho))
	c.Y = max(0, min(r.Y+r.Alto/2-c.Alto/2, pag.Alto-c.Alto))
	return c
}

// sangriaLista es la sangría de una lista mientras se escribe, en puntos de la hoja: coincide con
// `sangriaDeLista` del motor y `EM_DE_LISTA` de la web para bloques alineados a la izquierda o
// justificados.
func (e *escritura) sangriaLista(ancho float64) float64 {
	if e.de.Alinear == "centro" || e.de.Alinear == "derecha" {
		return 0
	}
	if pdf.ListaDelTexto(e.editor.Texto(), 0, math.MaxInt) == "" {
		return 0
	}
	sangria := emDeLista * e.de.Tamano
	if ancho > 0 && ancho-sangria < 2.5*e.de.Tamano {
		sangria = max(0, min(sangria, ancho*0.35))
	}
	return sangria
}

// tramoDeRaya es una corrida contigua de runas con el mismo subrayado, tachado y color.
type tramoDeRaya struct {
	desde, hasta       int
	subrayado, tachado bool
	color              string
}

func (e *escritura) letraDeRuna(i, antes int) letra {
	if len(e.de.Tramos) == 0 {
		return e.de.letra
	}
	g := e.enLoGuardado(i)
	if g >= antes && antes > 0 {
		g = antes - 1
	}
	return e.de.letraDe(g, g+1)
}

func (e *escritura) tramosConRayas(rs []rune) []tramoDeRaya {
	antes := utf8.RuneCountInString(e.de.Texto)
	var out []tramoDeRaya
	for i, r := range rs {
		if r == '\n' || r == '\r' {
			continue
		}
		l := e.letraDeRuna(i, antes)
		if !l.Subrayado && !l.Tachado {
			continue
		}
		if n := len(out); n > 0 && out[n-1].hasta == i &&
			out[n-1].subrayado == l.Subrayado && out[n-1].tachado == l.Tachado && out[n-1].color == l.Color {
			out[n-1].hasta = i + 1
			continue
		}
		out = append(out, tramoDeRaya{desde: i, hasta: i + 1, subrayado: l.Subrayado, tachado: l.Tachado, color: l.Color})
	}
	return out
}

// ponerRayas dibuja el subrayado y el tachado sobre cada renglón visual del editor.
func (e *escritura) ponerRayas(h *Hoja, cara fyne.Resource) {
	if e.rayas == nil {
		return
	}
	rs := []rune(e.editor.Texto())
	tramos := e.tramosConRayas(rs)
	if len(tramos) == 0 {
		if len(e.rayas.Objects) > 0 {
			e.rayas.Objects = nil
			e.rayas.Refresh()
		}
		return
	}
	fila, columna := e.editor.CursorRow, e.editor.CursorColumn
	defer func() { e.editor.CursorRow, e.editor.CursorColumn = fila, columna }()
	var objs []fyne.CanvasObject
	edPos := e.editor.Objeto().Position()
	base := e.editor.LineaBase()
	z, t := h.zoom, e.de
	grosor := max(float32(0.06*t.Tamano*z), 1)
	pend := tramos
	for f, inicio := 0, 0; len(pend) > 0; f++ {
		e.editor.CursorRow, e.editor.CursorColumn = f+1, 0
		sigue := e.editor.CursorTextOffset()
		ultima := sigue <= inicio
		if ultima {
			sigue = len(rs)
		}
		for len(pend) > 0 && pend[0].hasta <= inicio {
			pend = pend[1:]
		}
		for _, tr := range pend {
			if tr.desde >= sigue {
				break
			}
			objs = append(objs, e.rayasDeTramo(h, rs, tr, f, inicio, sigue, edPos, base, grosor, cara)...)
		}
		if ultima {
			break
		}
		inicio = sigue
	}
	e.rayas.Objects = objs
	e.rayas.Refresh()
}

func (e *escritura) rayasDeTramo(
	h *Hoja, rs []rune, tr tramoDeRaya, fila, inicio, sigue int,
	edPos fyne.Position, base, grosor float32, cara fyne.Resource,
) []fyne.CanvasObject {
	a, b := max(tr.desde, inicio), min(tr.hasta, sigue)
	for b > a && (rs[b-1] == '\n' || rs[b-1] == '\r') {
		b--
	}
	if b <= a {
		return nil
	}
	e.editor.CursorRow, e.editor.CursorColumn = fila, a-inicio
	p0 := e.editor.CursorPosition()
	e.editor.CursorColumn = b - inicio
	p1 := e.editor.CursorPosition()
	x0, x1 := p0.X+ui.AnchoCursor/2, p1.X+ui.AnchoCursor/2
	if p1.Y > p0.Y+0.5 || x1 <= x0 {
		m, _ := fyne.CurrentApp().Driver().RenderedTextSize(string(rs[a:b]), float32(e.de.Tamano*h.zoom), fyne.TextStyle{}, cara)
		x1 = x0 + m.Width
	}
	if x1 <= x0 {
		return nil
	}
	tinta := h.papel.tenir(colorDePapel(tr.color, e.tinta()))
	raya := func(y float32) *canvas.Rectangle {
		r := canvas.NewRectangle(tinta)
		r.Move(fyne.NewPos(edPos.X+x0, y))
		r.Resize(fyne.NewSize(x1-x0, grosor))
		return r
	}
	var out []fyne.CanvasObject
	yBase := edPos.Y + p0.Y + ui.AnchoCursor + base
	if tr.subrayado {
		out = append(out, raya(yBase+float32(0.1*e.de.Tamano*h.zoom)))
	}
	if tr.tachado {
		out = append(out, raya(yBase-float32(0.3*e.de.Tamano*h.zoom)))
	}
	return out
}

// colocar pone el editor sobre su texto, con su letra al zoom de la hoja.
func (e *escritura) colocar(h *Hoja) {
	z, t := h.zoom, e.de
	tinta := h.papel.tenir(e.tinta())
	cara := caraDe(t.letra)
	e.editor.Cara(cara, fyne.TextStyle{})
	e.editor.Escalon(tema.Escalon{Tam: float32(t.Tamano * z), Linea: float32(t.Interlineado * z)})
	e.editor.Tinta(tinta, tinta)

	c := e.ocupa(h.pagina)
	sangria := e.sangriaLista(c.Ancho)
	// La primera línea base cae a 0,9 em, que es donde la pone el motor. Un pelo más de ancho: lo
	// que cabe justo no puede saltar de renglón por el redondeo.
	const pelo, margen = 4, 3
	en := fyne.NewPos(float32((c.X+sangria)*z), float32((c.Y+0.9*t.Tamano)*z)-e.editor.LineaBase())
	tam := fyne.NewSize(max(float32((c.Ancho-sangria)*z)+pelo, float32(t.Tamano*z)), e.editor.Objeto().Size().Height)
	e.editor.Colocar(en, tam)
	tam.Height = e.editor.AltoTexto()
	e.editor.Colocar(en, tam)
	e.ponerRayas(h, cara)

	c.Alto = max(c.Alto, float64(en.Y+tam.Height)/z-c.Y)
	poner := func(o *canvas.Rectangle, c CajaSVG, margen float32) {
		if t.ID != "" { // si no, no hay nada que tapar
			o.FillColor = h.papel.tenir(e.fondo)
		}
		o.Move(fyne.NewPos(float32(c.X*z)-margen, float32(c.Y*z)-margen))
		o.Resize(fyne.NewSize(float32(c.Ancho*z)+pelo+2*margen, float32(c.Alto*z)+2*margen))
		o.Refresh()
	}
	poner(e.tapa, RectEnSVG(h.pagina, t.Rect), 1)
	e.caja.StrokeColor, e.caja.StrokeWidth = h.papel.acento(), 1.5
	poner(e.caja, c, margen)
	h.colocarOpciones(e.opciones, c)
}

// carasDeLetra son las que lleva el motor, que es con las que mide y escribe.
var carasDeLetra = map[letra]fyne.Resource{}

// caraDe es la letra más parecida: con remates, de ancho fijo o sin remates.
func caraDe(l letra) fyne.Resource {
	if l.AnchoFijo {
		return tema.Mono
	}
	l = letra{Negrita: l.Negrita, Cursiva: l.Cursiva, Remate: l.Remate}
	if carasDeLetra[l] == nil {
		f, nombre := pdffuente.Pila(l.Negrita, l.Cursiva)[1], "LiberationSans"
		if l.Remate {
			f, nombre = pdffuente.Serif(l.Negrita, l.Cursiva), "LiberationSerif"
		}
		if l.Negrita {
			nombre += "-Bold"
		}
		if l.Cursiva {
			nombre += "-Italic"
		}
		carasDeLetra[l] = fyne.NewStaticResource(nombre+".ttf", f.Datos())
	}
	return carasDeLetra[l]
}

// colorDelFondo es el que más se repite en esa caja del dibujo de la página, sin contar el de su
// texto: un título blanco va sobre algo que no es blanco.
func (h *Hoja) colorDelFondo(c CajaSVG, tinta color.NRGBA) color.NRGBA {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.imagen == nil {
		return ColorPapel
	}
	b := h.imagen.Bounds()
	kx, ky := float64(b.Dx())/h.pagina.Ancho, float64(b.Dy())/h.pagina.Alto
	const pasos = 48
	veces, mejor := map[color.NRGBA]int{}, ColorPapel
	for i := range pasos {
		for j := range pasos {
			x := b.Min.X + int((c.X+c.Ancho*float64(i)/(pasos-1))*kx)
			y := b.Min.Y + int((c.Y+c.Alto*float64(j)/(pasos-1))*ky)
			if q, ok := color.NRGBAModel.Convert(h.imagen.At(x, y)).(color.NRGBA); ok && q.A == 255 && q != tinta {
				veces[q]++
				if veces[q] > veces[mejor] {
					mejor = q
				}
			}
		}
	}
	return mejor
}
