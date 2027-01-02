// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

/*
Elegir un comentario en su página, moverlo, estirarlo y cambiarlo con la mano
(`ComentariosEnPagina.tsx` y `comentarios.ts` de la web). Con el ratón se coge a la
primera; con el dedo, el primer toque lo elige, que arrastrar desplaza el documento.

De una figura se coge el borde: dentro hay texto que se selecciona y enlaces que se siguen.
*/

// vaConSuTexto: lo que marca un texto va con él. No se mueve, y dejarlo coger impediría
// seleccionarlo.
func vaConSuTexto(a AnotacionLeida) bool {
	return slices.Contains([]string{"Highlight", "Underline", "StrikeOut", "Squiggly"}, a.Tipo)
}

// esRespuesta: lo que contesta a otro no se pinta; está en la lista.
func esRespuesta(a AnotacionLeida) bool { return a.RespuestaA != nil && !a.Grupo }

// seEligeEnLaPagina: una respuesta va en el sitio del comentario al que contesta.
func seEligeEnLaPagina(a AnotacionLeida) bool {
	return !esRespuesta(a) && !vaConSuTexto(a)
}

// principalDe es el que manda en su grupo: él mismo si no va con otro de su página.
func principalDe(anots []AnotacionLeida, i int) int {
	for anots[i].Grupo && anots[*anots[i].RespuestaA].Pagina == anots[i].Pagina {
		i = *anots[i].RespuestaA
	}
	return i
}

// grupoDe son los que van con ese, él incluido: elegir uno de un grupo es elegirlos todos. La otra
// mitad de un reemplazo no se cuenta, que va siempre con su texto.
func grupoDe(anots []AnotacionLeida, cual int) []int {
	principal := principalDe(anots, cual)
	var out []int
	for i, a := range anots {
		if principalDe(anots, i) == principal && !esOtraMitad(anots, a) {
			out = append(out, i)
		}
	}
	return out
}

// esOtraMitad: es el tachado de un texto que se reemplaza por el que dice el otro.
func esOtraMitad(anots []AnotacionLeida, a AnotacionLeida) bool {
	return a.Grupo && a.Tipo == "StrikeOut" && anots[*a.RespuestaA].Tipo == "Caret"
}

// alAgrupar es a cuáles hay que cambiar para que vayan todos juntos, y con quién van. Su principal
// es el primero que dice algo: es el que sale en la lista.
func alAgrupar(anots []AnotacionLeida, elegidos []int) (cuales []int, cambios []map[string]any) {
	principal := elegidos[max(slices.IndexFunc(elegidos, func(n int) bool { return anots[n].Texto != "" }), 0)]
	for _, n := range elegidos {
		va, ira := -1, principal
		if anots[n].Grupo {
			va = *anots[n].RespuestaA
		}
		if n == principal {
			ira = -1
		}
		if va != ira {
			cuales, cambios = append(cuales, n), append(cambios, map[string]any{"grupo": ira})
		}
	}
	return cuales, cambios
}

func tiradores(a AnotacionLeida) tiradoresDe {
	switch {
	case a.Bloqueado || vaConSuTexto(a):
		return sinTiradores
	case len(a.Puntos) > 50:
		return sinTiradores // no se podrían coger: se mueve entero
	case len(a.Puntos) > 1 && slices.Contains([]string{"Line", "PolyLine", "Polygon"}, a.Tipo):
		return porPuntos
	case slices.Contains([]string{"Square", "Circle", "FreeText", "Stamp", "Ink"}, a.Tipo):
		return porEsquinas
	}
	return sinTiradores
}

// distanciaASegmento es la de un punto al trozo de recta entre los otros dos.
func distanciaASegmento(q, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = min(max(((q[0]-a[0])*dx+(q[1]-a[1])*dy)/l, 0), 1)
	}
	return math.Hypot(q[0]-a[0]-t*dx, q[1]-a[1]-t*dy)
}

// comentarioEn es el comentario que hay en ese punto del SVG de la hoja, el de encima si
// hay varios; -1 si ninguno.
func (p *Pantalla) comentarioEn(h *Hoja, q [2]float64) int {
	if p.sinComentarios {
		return -1
	}
	tolerancia := 6 / max(h.zoom, 0.1)
	for i, a := range slices.Backward(p.Contenido.Anotaciones) {
		if a.Pagina != h.pagina.Numero-1 || !seEligeEnLaPagina(a) {
			continue
		}
		c := RectEnSVG(h.pagina, a.Rect)
		dentro := func(m float64) bool {
			return q[0] >= c.X-m && q[0] <= c.X+c.Ancho+m && q[1] >= c.Y-m && q[1] <= c.Y+c.Alto+m
		}
		switch {
		case len(a.Puntos) > 1:
			pts := puntosEnSVG(h.pagina, a.Puntos)
			for k := 1; k < len(pts); k++ {
				if distanciaASegmento(q, pts[k-1], pts[k]) <= max(tolerancia, a.Grosor/2) {
					return i
				}
			}
		case a.Tipo == "Square" || a.Tipo == "Circle":
			if dentro(tolerancia) && !dentro(-tolerancia) {
				return i
			}
		case dentro(0):
			return i
		}
	}
	return -1
}

// elegirComentario lo elige en su página, con los de su grupo y nadie más; -1 suelta los que hubiera.
func (p *Pantalla) elegirComentario(cual int) {
	if cual < 0 || p.Contenido == nil || cual >= len(p.Contenido.Anotaciones) {
		p.elegirComentarios(nil)
		return
	}
	p.elegirComentarios(grupoDe(p.Contenido.Anotaciones, cual))
}

// pulsarComentario lo elige; con `sumar`, junto a los que hubiera en su página, o lo quita de
// ellos.
func (p *Pantalla) pulsarComentario(cual int, sumar bool) {
	pagina := func(n int) int { return p.Contenido.Anotaciones[n].Pagina }
	if !sumar || len(p.comentarios) == 0 || pagina(p.comentarios[0]) != pagina(cual) {
		p.elegirComentario(cual)
		return
	}
	suyos := grupoDe(p.Contenido.Anotaciones, cual)
	otros := slices.DeleteFunc(slices.Clone(p.comentarios), func(n int) bool { return slices.Contains(suyos, n) })
	if !slices.Contains(p.comentarios, cual) {
		otros = append(otros, suyos...)
	}
	p.elegirComentarios(otros)
}

func (p *Pantalla) elegirComentarios(cuales []int) {
	if len(cuales) > 0 && (p.Contenido == nil || slices.Max(cuales) >= len(p.Contenido.Anotaciones) || !p.barra.PuedeAnotar) {
		cuales = nil
	}
	if len(cuales) > 0 {
		p.verComentarios(true)
	}
	if slices.Equal(p.comentarios, cuales) {
		return
	}
	p.comentarios = cuales
	if len(cuales) > 0 && p.trabajarEnLaPagina() {
		p.Recomponer()
	}
	p.ponerMarcos()
}

// verComentarios los enseña o los oculta en las páginas. Solo cambia lo que se ve.
func (p *Pantalla) verComentarios(si bool) {
	if si != p.sinComentarios || p.Contenido == nil {
		return
	}
	p.sinComentarios = !si
	if !si {
		p.elegirComentario(-1)
		if p.barra.Herramienta == Goma {
			p.barra.Herramienta = Mano
		}
	}
	for h := range p.todasLasHojas() {
		h.comentables = p.comentablesDe(h.pagina)
	}
	p.refrescarMarcas()
	p.redibujar()
	p.Recomponer()
}

// comoSeVe es con qué se dibujan las páginas en la pantalla.
func (p *Pantalla) comoSeVe() api.PDFComoSeVe {
	return api.PDFComoSeVe{SinComentarios: p.sinComentarios, LineasFinas: p.medidas.Finas}
}

// avisoDeOculto dice, detrás del de ese cambio, que lo que ha puesto no se ve.
func (p *Pantalla) avisoDeOculto(c api.PDFCambio) string {
	if p.puestoOculto = p.sinComentarios && poneComentario(c); !p.puestoOculto {
		return ""
	}
	return " · " + p.t("pdf.comments.hidden")
}

// poneComentario es si ese cambio pone algo que con los comentarios ocultos no se ve.
func poneComentario(c api.PDFCambio) bool {
	return c.Op == "anotar" || c.Op == "importar-comentarios" || c.Op == "archivo" && c.Campos["pagina"] != ""
}

// comentablesDe son las zonas con las que el dedo elige los comentarios de esa página: con
// él la mano desplaza el documento y no hay tapa que los busque.
func (p *Pantalla) comentablesDe(pag Pagina) []fyne.CanvasObject {
	if !ui.EsTactil() || !p.barra.PuedeAnotar || p.sinComentarios {
		return nil
	}
	var out []fyne.CanvasObject
	for i, a := range p.Contenido.Anotaciones {
		if a.Pagina == pag.Numero-1 && seEligeEnLaPagina(a) {
			out = append(out, nuevoEnlaceHoja(Enlace{Pagina: a.Pagina, Rect: a.Rect}, p.nombreDeComentario(a), func() { p.pulsarComentario(i, p.sumando()) }))
		}
	}
	return out
}

// marcoDeComentarios es el marco de los elegidos si son de esa hoja; nil si no.
func (p *Pantalla) marcoDeComentarios(h *Hoja) *marcoMovil {
	cuales := p.comentarios
	if len(cuales) == 0 || p.Contenido == nil || slices.Max(cuales) >= len(p.Contenido.Anotaciones) {
		return nil
	}
	suyos, rects := make([]AnotacionLeida, len(cuales)), make([]Rect, len(cuales))
	for i, n := range cuales {
		suyos[i] = p.Contenido.Anotaciones[n]
		rects[i] = suyos[i].Rect
	}
	a := suyos[0]
	if a.Pagina != h.pagina.Numero-1 {
		return nil
	}
	c := cogible{
		rect: a.Rect, puntos: a.Puntos, cerrada: a.Tipo == "Polygon", asas: tiradores(a),
		quieto:    slices.ContainsFunc(suyos, vaConSuTexto),
		bloqueado: slices.ContainsFunc(suyos, func(x AnotacionLeida) bool { return x.Bloqueado }), proporcion: a.Tipo == "Stamp",
		nombre: p.nombreDeComentario(a), teclas: p.t("pdf.comment.keys"),
		borrar: func() { p.borrarComentarios(cuales) },
		abrir:  func() { p.corregirComentario(cuales[0]) },
		soltar: func() { p.elegirComentario(-1) },
		// El marco tapa lo que hay dentro.
		pulsar: func(g Gesto) {
			if otro := p.comentarioEn(h, g.Desde); otro >= 0 {
				p.pulsarComentario(otro, p.sumando())
			}
		},
		cambiar: func(cambio map[string]any, hecho func(bool)) {
			p.cambiarComentarios(cuales, []map[string]any{cambio}, hecho)
		},
	}
	if len(suyos) > 1 {
		c.puntos, c.abrir = nil, func() {} // se escribe en uno
		c.abarcar(h.pagina, rects)
		for _, x := range suyos[1:] {
			c.nombre += ", " + p.nombreDeComentario(x)
		}
		c.cambiar = func(cambio map[string]any, hecho func(bool)) {
			hasta, _ := cambio["rect"].(Rect)
			p.colocarComentarios(cuales, c.llevados(rects, hasta), hecho)
		}
	}
	return p.nuevoMarco(h, c, p.opcionesDeComentarios(cuales, suyos, c, func(como string) {
		p.colocarComentarios(cuales, acomodarRects(h.pagina, rects, como), nil)
	}))
}

// gestoSobreComentario coge con el ratón el comentario que hay donde empieza el gesto; con
// `sumar`, un clic lo suma a los elegidos o lo quita. Dice si se encargó: si no, el gesto es de
// seleccionar texto.
func (p *Pantalla) gestoSobreComentario(h *Hoja, g Gesto, fin, sumar bool) bool {
	if g.Clics > 1 || p.Contenido == nil || !p.barra.PuedeAnotar {
		return false
	}
	cual := p.comentarioEn(h, g.Desde)
	switch {
	case cual < 0:
		if !sumar && (fin || g.Desde != g.Hasta) {
			p.elegirComentario(-1)
		}
		return false
	case sumar:
		if fin {
			p.pulsarComentario(cual, true)
		}
		return true
	case !slices.Contains(p.comentarios, cual):
		p.elegirComentario(cual)
	}
	h.marco.seguir(g, fin)
	return true
}

func (p *Pantalla) nombreDeComentario(a AnotacionLeida) string {
	nombre := p.t(claveDeTipo(a.Tipo))
	if a.Texto != "" {
		nombre += ": " + a.Texto
	}
	return nombre
}

// cambiarComentarios cambia cada uno con lo suyo; con un solo cambio, todos con ese.
func (p *Pantalla) cambiarComentarios(cuales []int, cambios []map[string]any, hecho func(bool)) {
	datos := make([]any, len(cuales))
	for i, n := range cuales {
		cambio := maps.Clone(cambios[min(i, len(cambios)-1)])
		cambio["indice"] = n
		datos[i] = cambio
	}
	p.Aplicar(api.PDFCambio{Op: "cambiar-comentario", Datos: datos}, p.t("pdf.saved.annotated"), hecho)
}

// colocarComentarios lleva cada uno a su rectángulo.
func (p *Pantalla) colocarComentarios(cuales []int, rects []Rect, hecho func(bool)) {
	cambios := make([]map[string]any, len(rects))
	for i, r := range rects {
		cambios[i] = map[string]any{"rect": r}
	}
	p.cambiarComentarios(cuales, cambios, hecho)
}

func (p *Pantalla) borrarComentarios(cuales []int) {
	p.Aplicar(api.PDFCambio{Op: "borrar-anotacion", Campos: map[string]string{"indices": enComas(cuales)}},
		p.t("pdf.saved.annotated"), func(hecho bool) {
			if hecho {
				p.elegirComentario(-1)
			}
		})
}

// corregirComentario abre su texto en la lista: es donde cabe escribir más de una línea.
func (p *Pantalla) corregirComentario(cual int) {
	p.abrirPanel(PanelComentarios)
	if c := p.panel.comentariosP; c != nil {
		c.corregir(cual)
	}
}

var grosoresDeComentario = []float64{1, 2, 3, 4, 6, 8, 12}

// sumando dice si lo que se pulsa se suma a lo elegido, o se quita de ello.
func (p *Pantalla) sumando() bool { return p.elegirVarios || mayusculas() }

// conElegirVarios añade a lo que se puede hacer con lo elegido el botón de seguir eligiendo: con
// el dedo no hay Mayúsculas.
func (p *Pantalla) conElegirVarios(fila []fyne.CanvasObject) []fyne.CanvasObject {
	if !ui.EsTactil() {
		return fila
	}
	b := NuevaAccion(p.t("pdf.select.many"), nil)
	b.AlPulsar = func() {
		p.elegirVarios = !p.elegirVarios
		p.decirPuesto(b, p.elegirVarios)
	}
	b.Escalon, b.Peso, b.Tinta = tema.Texto2XS, ui.Normal, "primary-text"
	p.decirPuesto(b, p.elegirVarios)
	return append(fila, altoTactil(b))
}

// decirPuesto dice, con el fondo y con el nombre, si está puesto.
func (p *Pantalla) decirPuesto(b *Accion, si bool) {
	b.Fondo, b.Nombre = "", b.Texto
	if si {
		b.Fondo, b.Nombre = "selected", b.Texto+": "+p.t("pdf.fields.checked")
	}
	b.Refresh()
}

// opcionesDeComentarios es lo que se les puede hacer a los elegidos, junto a ellos.
func (p *Pantalla) opcionesDeComentarios(cuales []int, suyos []AnotacionLeida, c cogible, acomodar func(como string)) fyne.CanvasObject {
	accion := func(clave, tinta string, f func()) *Accion {
		return enlaceBoton(p.t(clave), tinta, func() {
			if !p.Trabajando {
				f()
			}
		})
	}
	cambiar := func(cambio map[string]any, hecho func(bool)) {
		if p.Trabajando {
			responder(hecho, false)
			return
		}
		p.cambiarComentarios(cuales, []map[string]any{cambio}, hecho)
	}
	var fila []fyne.CanvasObject
	if len(suyos) == 1 {
		fila = append(fila, accion("pdf.comment.edit", "primary-text", c.abrir))
	}
	if !c.quieto && !c.bloqueado {
		fila = append(fila, altoTactil(p.menuDeAcomodo(acomodosSinIgualar, len(suyos), acomodar)))
	}
	if b := p.botonDeAgrupar(cuales, accion); b != nil {
		b.Inerte = c.bloqueado
		fila = append(fila, b)
	}
	if !c.bloqueado {
		fila = append(fila, p.pinturaDeComentarios(suyos, cambiar)...)
	}
	fila = append(fila, p.botonDePropiedades(cuales, suyos))
	borrar := accion("pdf.comments.delete", "danger-text", c.borrar)
	borrar.Inerte = c.bloqueado
	return enCajaDeOpciones(p.enFlujo(tema.Espacio(1), append(p.conElegirVarios(fila), borrar)))
}

// botonDeAgrupar los junta o, si son un grupo entero, los separa; nil si no son para eso: uno
// solo, o el reemplazo de un texto, que ya son dos que van juntos.
func (p *Pantalla) botonDeAgrupar(cuales []int, accion func(clave, tinta string, f func()) *Accion) *Accion {
	anots := p.Contenido.Anotaciones
	if len(cuales) < 2 {
		return nil
	}
	if suyos := grupoDe(anots, cuales[0]); len(suyos) == len(cuales) && !slices.ContainsFunc(cuales, func(n int) bool { return !slices.Contains(suyos, n) }) {
		return accion("slides.ungroup", "primary-text", func() {
			van := slices.DeleteFunc(suyos, func(n int) bool { return !anots[n].Grupo })
			p.cambiarComentarios(van, []map[string]any{{"grupo": -1}}, nil)
		})
	}
	if slices.ContainsFunc(anots, func(a AnotacionLeida) bool {
		return esOtraMitad(anots, a) && slices.Contains(cuales, *a.RespuestaA)
	}) {
		return nil
	}
	return accion("slides.group", "primary-text", func() {
		van, cambios := alAgrupar(anots, cuales)
		p.cambiarComentarios(van, cambios, nil)
	})
}

// pinturaDeComentarios son sus colores y su grosor: de varios, lo que tienen todos y como lo
// tienen todos.
func (p *Pantalla) pinturaDeComentarios(suyos []AnotacionLeida, cambiar func(map[string]any, func(bool))) []fyne.CanvasObject {
	alguno := func(f func(AnotacionLeida) bool) bool { return slices.ContainsFunc(suyos, f) }
	var fila []fyne.CanvasObject
	if !alguno(func(a AnotacionLeida) bool { return a.Tipo == "Stamp" }) {
		for _, c := range ColoresAnotacion {
			rgb := ColorARGB(c.Hex)
			m := ui.NuevaMuestraColor(color.NRGBA{R: uint8(math.Round(rgb[0] * 255)), G: uint8(math.Round(rgb[1] * 255)), B: uint8(math.Round(rgb[2] * 255)), A: 255}, p.t(c.Clave), func() { cambiar(map[string]any{"color": rgb}, nil) })
			m.Lado, m.Elegida = ladoMuestraBarra, !alguno(func(a AnotacionLeida) bool { return a.Color == nil || !mismoColor(*a.Color, rgb) })
			var o fyne.CanvasObject = m
			if ui.EsTactil() {
				o = nuevaDianaMuestra(m)
			}
			fila = append(fila, o)
		}
	}
	if alguno(func(a AnotacionLeida) bool { return a.Grosor <= 0 || esTexto(a) || !llevaLinea(a) }) {
		return fila
	}
	grosor := suyos[0].Grosor
	if alguno(func(a AnotacionLeida) bool { return a.Grosor != grosor }) {
		grosor = 0
	}
	return append(fila, p.selectorDeGrosor(grosor, cambiar))
}

// enCajaDeOpciones es la caja que va junto a lo elegido, con lo que se le puede hacer.
func enCajaDeOpciones(fila ...fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.Espacio(2))
	return container.New(sobreCaja{fondo}, append(fondo.Objetos(),
		container.New(ui.Margen{Izq: tema.Espacio(2), Arr: tema.Espacio(1), Der: tema.Espacio(2), Abj: tema.Espacio(1)}, container.New(filaCentrada{hueco: tema.Espacio(1)}, fila...)))...)
}

// selectorDeGrosor enseña ese; con cero, ninguno. Si falla el guardado vuelve al valor anterior.
func (p *Pantalla) selectorDeGrosor(actual float64, cambiar func(map[string]any, func(bool))) fyne.CanvasObject {
	valores := slices.Clone(grosoresDeComentario)
	if actual > 0 && !slices.Contains(valores, actual) {
		valores = append(valores, actual)
		slices.Sort(valores)
	}
	textos := make([]string, len(valores))
	for i, g := range valores {
		textos[i] = strconv.FormatFloat(math.Round(g*10)/10, 'f', -1, 64)
	}
	anterior := slices.Index(valores, actual)
	var s *ui.Selector
	s = ui.NuevoSelector(textos, func(k int) {
		cambiar(map[string]any{"grosor": valores[k]}, func(bien bool) {
			if !bien {
				s.Elegida = anterior
				s.Refresh()
			}
		})
	})
	s.Elegida, s.Propio, s.Rotulo = anterior, selectorPequeno(), p.t("pdf.thickness")
	return s
}

func mismoColor(a, b [3]float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1.0/255 {
			return false
		}
	}
	return true
}

// sobreCaja pone el contenido (el último) sobre una caja de su tamaño.
type sobreCaja struct{ caja *ui.Caja }

func (s sobreCaja) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[len(objs)-1].MinSize() }

func (s sobreCaja) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	s.caja.Redimensionar(t)
	objs[len(objs)-1].Move(fyne.NewPos(0, 0))
	objs[len(objs)-1].Resize(t)
}
