// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

// # Buscar y reemplazar en toda la presentación
//
// Es `slides/buscar.ts` de la web: el texto de las cajas (tablas incluidas), los elementos
// de los diagramas y las notas del ponente, diapositiva a diapositiva y en el orden en que
// se leen. Ni el patrón ni los datos de los gráficos.
//
// El HTML de una caja se recorre como texto —etiquetas por un lado, letras por otro—: así
// una palabra a medias en negrita se encuentra y reemplazar no toca más que esas letras.
// Las posiciones van en runas (en la web, en unidades de JavaScript: solo difieren en los
// emojis, y nunca se guardan).

var (
	// reCorte son las etiquetas que cortan el texto: lo de antes y lo de después no son la
	// misma línea.
	reCorte = expresion.Perezosa(`(?i)^</?(?:p|div|h[1-6]|li|ul|ol|table|thead|tbody|tfoot|tr|td|th|blockquote|pre|br|hr)\b`)
	reTrozo = expresion.Perezosa(`<(?:"[^"]*"|'[^']*'|[^>"'])*>|[^<]+|<`)
	// reEntidad son las que se entienden; las demás se quedan como están.
	reEntidad = expresion.Perezosa(`(?i)&(#x[0-9a-f]{1,6}|#\d{1,7}|[a-z]+);`)
)

var entidades = map[string]string{"amp": "&", "lt": "<", "gt": ">", "quot": `"`, "apos": "'", "nbsp": "\u00a0"}

// letrasDe son las letras de un trozo de HTML sin etiquetas.
func letrasDe(crudo string) string {
	return reEntidad.ReplaceAllStringFunc(crudo, func(todo string) string {
		e := strings.ToLower(todo[1 : len(todo)-1])
		if e[0] != '#' {
			if s, ok := entidades[e]; ok {
				return s
			}
			return todo
		}
		base, cifras := 10, e[1:]
		if cifras[0] == 'x' {
			base, cifras = 16, cifras[1:]
		}
		n, err := strconv.ParseInt(cifras, base, 32)
		if err != nil || n <= 0 || n > 0x10ffff || (n >= 0xd800 && n <= 0xdfff) {
			return todo
		}
		return string(rune(n))
	})
}

// escaparLetras las deja listas para volver al HTML.
var escaparLetras = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\u00a0", "&nbsp;").Replace

// trozoHTML es una etiqueta (letras nil) o un trozo de texto, con dónde empieza en el de la
// caja.
type trozoHTML struct {
	crudo  string
	letras []rune
	texto  bool
	en     int
}

func trocearHTML(h string) ([]trozoHTML, []rune) {
	var trozos []trozoHTML
	var texto []rune
	for _, crudo := range reTrozo.FindAllString(h, -1) {
		if len(crudo) > 1 && crudo[0] == '<' {
			if reCorte.MatchString(crudo) && len(texto) > 0 && texto[len(texto)-1] != '\n' {
				texto = append(texto, '\n')
			}
			trozos = append(trozos, trozoHTML{crudo: crudo, en: len(texto)})
			continue
		}
		l := []rune(letrasDe(crudo))
		trozos = append(trozos, trozoHTML{crudo: crudo, letras: l, texto: true, en: len(texto)})
		texto = append(texto, l...)
	}
	return trozos, texto
}

// sustituirEnHTML cambia `[desde, hasta)` del texto de un HTML por `por`, con el formato de
// su primera letra.
func sustituirEnHTML(h string, desde, hasta int, por string) string {
	var b strings.Builder
	puesto := false
	trozos, _ := trocearHTML(h)
	for i, t := range trozos {
		// Lo que se lee de una ecuación sale de su LaTeX: se queda como está.
		enEcuacion := i > 0 && strings.Contains(trozos[i-1].crudo, ecuacion.Atributo)
		if !t.texto || enEcuacion || t.en >= hasta || t.en+len(t.letras) <= desde {
			b.WriteString(t.crudo)
			continue
		}
		nuevo := string(t.letras[:max(0, desde-t.en)])
		if !puesto {
			nuevo += por
			puesto = true
		}
		nuevo += string(t.letras[min(hasta-t.en, len(t.letras)):])
		b.WriteString(escaparLetras(nuevo))
	}
	return b.String()
}

// Lugar es dónde está un texto: en una caja, en el elemento Elem de su diagrama (−1 si no)
// o, sin caja, en las notas.
type Lugar struct {
	Diapo int
	Caja  string
	Elem  int
}

// Hallazgo es una coincidencia: `[Desde, Hasta)` del texto de su lugar, en runas.
type Hallazgo struct {
	Lugar
	Desde, Hasta int
}

type textoEn struct {
	lugar Lugar
	texto []rune
}

func lugaresDe(d Diapo, i int) []textoEn {
	var out []textoEn
	for _, c := range d.Cajas {
		if c.HTML != "" {
			_, t := trocearHTML(c.HTML)
			out = append(out, textoEn{Lugar{i, c.ID, -1}, t})
		}
		if c.Diagrama != nil {
			for k, el := range c.Diagrama.Elementos {
				out = append(out, textoEn{Lugar{i, c.ID, k}, []rune(el.Texto)})
			}
		}
	}
	if d.Notas != "" {
		out = append(out, textoEn{Lugar{i, "", -1}, []rune(d.Notas)})
	}
	return out
}

// BuscarEnDiapos son las coincidencias de `q` en el orden en que se leen, hasta el tope
// común del panel «Buscar».
func BuscarEnDiapos(diapos []Diapo, q string, mayus, palabra bool) []Hallazgo {
	var out []Hallazgo
	for i, d := range diapos {
		for _, t := range lugaresDe(d, i) {
			for _, par := range editor.Casar(t.texto, []rune(q), mayus, palabra) {
				if len(out) == editor.MaxCoincidencias {
					return out
				}
				out = append(out, Hallazgo{t.lugar, par[0], par[1]})
			}
		}
	}
	return out
}

// ReemplazarEnDiapos reemplaza esos hallazgos, de atrás adelante: las posiciones de delante
// siguen valiendo.
func ReemplazarEnDiapos(m *Modelo, hallazgos []Hallazgo, por string) {
	for _, h := range slices.Backward(hallazgos) {
		if !m.valida(h.Diapo) {
			continue
		}
		if h.Caja == "" {
			d := &m.Diapos[h.Diapo]
			d.Notas = sustituirLetras(d.Notas, h, por)
			continue
		}
		c := m.caja(h.Diapo, h.Caja)
		switch {
		case c == nil:
		case h.Elem < 0:
			c.HTML = sustituirEnHTML(c.HTML, h.Desde, h.Hasta, por)
		case c.Diagrama != nil && h.Elem < len(c.Diagrama.Elementos):
			c.Diagrama.Elementos[h.Elem].Texto = sustituirLetras(c.Diagrama.Elementos[h.Elem].Texto, h, por)
		}
	}
}

func sustituirLetras(t string, h Hallazgo, por string) string {
	r := []rune(t)
	return string(r[:h.Desde]) + por + string(r[h.Hasta:])
}

// siguienteHallazgo es el que sigue a `h` después de cambiarlo por algo de `largo` letras; 0
// si no hay más (vuelta al principio). Lo recién escrito no se vuelve a encontrar.
func siguienteHallazgo(diapos []Diapo, hallazgos []Hallazgo, h Hallazgo, largo int) int {
	orden := map[Lugar]int{}
	for i, d := range diapos {
		for _, t := range lugaresDe(d, i) {
			orden[t.lugar] = len(orden)
		}
	}
	mio, ok := orden[h.Lugar]
	for i, x := range hallazgos {
		if x.Lugar == h.Lugar {
			if x.Desde >= h.Desde+largo {
				return i
			}
		} else if ok && orden[x.Lugar] > mio {
			return i
		}
	}
	return 0
}

// marcarEnHTML envuelve `[desde, hasta)` del texto de un HTML en un fondo de color: es solo
// para pintarlo, nunca se guarda.
func marcarEnHTML(h string, desde, hasta int, color string) string {
	var b strings.Builder
	trozos, _ := trocearHTML(h)
	for _, t := range trozos {
		if !t.texto || t.en >= hasta || t.en+len(t.letras) <= desde {
			b.WriteString(t.crudo)
			continue
		}
		i, j := max(0, desde-t.en), min(hasta-t.en, len(t.letras))
		b.WriteString(escaparLetras(string(t.letras[:i])) + `<span style="background-color:` + color + `">` +
			escaparLetras(string(t.letras[i:j])) + `</span>` + escaparLetras(string(t.letras[j:])))
	}
	return b.String()
}

// ---- el panel «Buscar» sobre el editor ----

// buscador es el [editor.Buscable] de la presentación: lo último buscado y la coincidencia
// activa.
type buscador struct {
	e         *Editor
	hallazgos []Hallazgo
	activa    int
	// q, mayus y palabra son la consulta, y pintada, que el panel está abierto: con ella lo
	// encontrado se pone al día cuando la presentación cambia.
	q              string
	mayus, palabra bool
	pintada        bool
}

var (
	_ editor.Buscable           = (*buscador)(nil)
	_ editor.ResaltesDeBusqueda = (*Editor)(nil)
)

// panelesDe es el `Paneles` del contexto: «Buscar» sobre la presentación —se monta una vez,
// para que lo tecleado se conserve al cerrar y abrir—, la accesibilidad y lo demás, de `otros`.
func panelesDe(e *Editor, otros func(editor.Panel) fyne.CanvasObject) func(editor.Panel) fyne.CanvasObject {
	var panel *editor.Buscador
	return func(p editor.Panel) fyne.CanvasObject {
		if p == editor.PanelAccesibilidad {
			return e.PanelAccesibilidad()
		}
		if p != editor.PanelBuscar {
			if otros == nil {
				return nil
			}
			return otros(p)
		}
		if panel == nil {
			panel = editor.NuevoBuscador(e.busca, e.ctx.T)
		}
		return panel.Objeto()
	}
}

// OcultarResaltes quita lo marcado al cerrar el panel «Buscar».
func (e *Editor) OcultarResaltes() {
	e.busca.pintada = false
	if len(e.busca.hallazgos) > 0 {
		e.escenario.Refresh()
	}
}

// MostrarResaltes lo vuelve a marcar al abrirlo, con la búsqueda al día.
func (e *Editor) MostrarResaltes() {
	e.busca.pintada = true
	if e.busca.q != "" {
		e.busca.alDia()
		e.escenario.Refresh()
	}
}

// alDia vuelve a buscar y dice si lo que había seguía valiendo: la presentación puede haber
// cambiado desde que se buscó, y reemplazar con los sitios de antes tocaría otras letras.
func (b *buscador) alDia() bool {
	frescos := BuscarEnDiapos(b.e.m.Diapos, b.q, b.mayus, b.palabra)
	if slices.Equal(frescos, b.hallazgos) {
		return true
	}
	b.hallazgos, b.activa = frescos, max(0, min(b.activa, len(frescos)-1))
	return false
}

// Buscar busca en toda la presentación. La activa es la primera de la diapositiva que se ve
// o de las que siguen: buscar no se lleva a nadie de donde estaba si no hace falta.
func (b *buscador) Buscar(q string, mayus, palabra bool) int {
	b.e.TerminarEscritura()
	habia := len(b.hallazgos) > 0
	b.q, b.mayus, b.palabra, b.pintada = q, mayus, palabra, true
	b.hallazgos, b.activa = BuscarEnDiapos(b.e.m.Diapos, q, mayus, palabra), 0
	if i := slices.IndexFunc(b.hallazgos, func(h Hallazgo) bool { return h.Diapo >= b.e.activa }); i > 0 {
		b.activa = i
	}
	if habia || len(b.hallazgos) > 0 {
		b.ver()
	}
	return len(b.hallazgos)
}

// IrACoincidencia activa la i-ésima, con vuelta, y va a su diapositiva.
func (b *buscador) IrACoincidencia(i int) {
	b.alDia()
	if n := len(b.hallazgos); n > 0 {
		b.activa = ((i % n) + n) % n
		b.ver()
	}
}

// Activa es el índice de la coincidencia activa.
func (b *buscador) Activa() int { return b.activa }

// Coincidencias es cuántas hay ahora.
func (b *buscador) Coincidencias() int { return len(b.hallazgos) }

// Editable dice si se puede reemplazar.
func (b *buscador) Editable() bool { return !b.e.ctx.SoloLectura }

func (b *buscador) actual() (Hallazgo, bool) {
	if b.activa >= len(b.hallazgos) {
		return Hallazgo{}, false
	}
	return b.hallazgos[b.activa], true
}

// ver lleva a la vista la activa: su diapositiva, con su caja elegida; si está en las notas,
// con el panel de notas abierto.
func (b *buscador) ver() {
	e := b.e
	if h, ok := b.actual(); ok && e.m.valida(h.Diapo) {
		e.TerminarEscritura()
		e.patron, e.diseno = false, ""
		e.activa, e.sel, e.extra, e.selCon = h.Diapo, h.Caja, nil, ""
		if h.Caja == "" {
			e.abajo = abajoNotas
		}
	}
	e.recomponer()
	e.refrescarCinta()
}

// resaltes es el HTML de las cajas de la diapositiva `i` con lo encontrado marcado: la activa
// en naranja y las demás en amarillo, como en el folio y en la hoja.
func (b *buscador) resaltes(i int) map[string]string {
	fuera := map[string]string{}
	if !b.pintada {
		return fuera
	}
	for k, h := range slices.Backward(b.hallazgos) { // de atrás adelante: los sitios siguen valiendo
		if h.Diapo != i || h.Caja == "" || h.Elem >= 0 {
			continue
		}
		c := b.e.m.caja(i, h.Caja)
		if c == nil {
			continue
		}
		marcado, ok := fuera[h.Caja]
		if !ok {
			marcado = c.HTML
		}
		color := editor.ResalteBuscar
		if k == b.activa {
			color = editor.ResalteActivo
		}
		fuera[h.Caja] = marcarEnHTML(marcado, h.Desde, h.Hasta, hexDe(color))
	}
	return fuera
}

// fijo dice si el hallazgo está en algo bloqueado para quien edita.
func (b *buscador) fijo(h Hallazgo) bool {
	m := b.e.m
	if b.e.autorizado() || !m.valida(h.Diapo) {
		return false
	}
	return m.DiapoBloqueada(m.Diapos[h.Diapo].ID) || (h.Caja != "" && m.CajaBloqueada(h.Caja))
}

// Reemplazar cambia la coincidencia activa y deja activa la que sigue. Si la presentación ha
// cambiado entretanto, solo se pone al día: se reemplaza lo que se ve, no lo que había.
func (b *buscador) Reemplazar(por, q string, mayus, palabra bool) {
	if !b.Editable() {
		return
	}
	b.e.TerminarEscritura()
	b.q, b.mayus, b.palabra = q, mayus, palabra
	h, ok := b.actual()
	if !b.alDia() || !ok {
		b.ver()
		return
	}
	if b.fijo(h) {
		b.e.avisarProtegido()
		return
	}
	b.cambiar([]Hallazgo{h}, por)
	b.alDia()
	b.activa = siguienteHallazgo(b.e.m.Diapos, b.hallazgos, h, len([]rune(por)))
	b.ver()
}

// ReemplazarTodo las cambia todas en un paso de deshacer. Lo bloqueado se deja, y se dice.
func (b *buscador) ReemplazarTodo(por, q string, mayus, palabra bool) {
	if !b.Editable() {
		return
	}
	b.e.TerminarEscritura()
	b.q, b.mayus, b.palabra = q, mayus, palabra
	b.alDia()
	if len(b.hallazgos) == 0 {
		return
	}
	libres := slices.DeleteFunc(slices.Clone(b.hallazgos), b.fijo)
	if len(libres) < len(b.hallazgos) {
		b.e.avisar("slides.msg.protected", "slides.find.locked")
	}
	b.cambiar(libres, por)
	b.alDia()
	b.activa = 0
	b.ver()
}

func (b *buscador) cambiar(hs []Hallazgo, por string) {
	if len(hs) > 0 {
		b.e.cambiar(func() { ReemplazarEnDiapos(b.e.m, hs, por) }, false)
	}
}
