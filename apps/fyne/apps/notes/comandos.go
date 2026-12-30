// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los comandos de «/» (client/comandos.ts de la web, con la misma lista en el mismo
// orden): al escribir una barra al principio de una línea o tras un blanco sale un menú
// con los bloques que se pueden poner ahí, y lo que se sigue escribiendo lo filtra. El
// texto se queda en la nota mientras tanto; si no se elige nada, «/» es una barra.
//
// Y sus dos vecinos, que abren el MISMO menú con otra cosa (RichText.tsx): «[[», una nota
// que enlazar —con la búsqueda de la herramienta de enlaces—, y «@», alguien de la
// organización a quien mencionar (las reglas de `ui`, menciones.go). Las tres se llevan
// con el mismo teclado y se colocan igual.
//
// El menú NO es una capa: una capa se queda con el teclado, y aquí hay que seguir
// escribiendo en el cuerpo para filtrar (ver `flotante`).

// comando es una entrada del menú: su orden, su rótulo, los alias que valen en
// cualquier idioma («/h1», «/todo», «/---») y la pista de la derecha: el atajo de
// Markdown que hace lo mismo al escribir («#», «- », «[ ]»…), si lo hay.
type comando struct {
	id, clave string
	alias     []string
	pista     string
	glifo     string
	icono     iconos.Icono
	// puntos añade «…» al rótulo: el comando abre algo más (el selector de símbolos).
	puntos bool
	// desc es la clave de la línea que dice qué hace, bajo el nombre.
	desc string
	// tinte es el color del dibujo, en los paneles: el del panel que ponen.
	tinte string
	// propio: `clave` y `desc` son de textosDibujo y no del catálogo de la web, que no lo tiene.
	propio bool
	// dato es el que escribe en una plantilla (plantillas.go): «date» pone `{{date}}`.
	dato string
}

// comandos son los de «/», en el orden del menú: el párrafo y los bloques, y luego lo
// que se inserta.
var comandos = []comando{
	{id: "p", clave: "editor.paragraph", desc: "editor.paragraphDesc", alias: []string{"p", "text"}, icono: iconos.Texto},
	{id: "h1", clave: "editor.heading1", desc: "editor.h1Desc", alias: []string{"h1", "#"}, pista: "#", glifo: TituloD},
	{id: "h2", clave: "editor.heading2", desc: "editor.h2Desc", alias: []string{"h2", "##"}, pista: "##", glifo: TituloD},
	{id: "h3", clave: "editor.heading3", desc: "editor.h3Desc", alias: []string{"h3", "###"}, pista: "###", glifo: TituloD},
	{id: "vinetas", clave: "editor.bulletList", desc: "editor.bulletListDesc", alias: []string{"ul", "list", "-"}, pista: "-", glifo: VinetasD},
	{id: "numeros", clave: "editor.numberedList", desc: "editor.numberedListDesc", alias: []string{"ol", "1."}, pista: "1.", glifo: NumerosD},
	{id: "tarea", clave: "editor.taskList", desc: "editor.taskListDesc", alias: []string{"todo", "task", "[]"}, pista: "[ ]", glifo: TareaD},
	{id: "decision", clave: "editor.decision", desc: "editor.decisionDesc", alias: []string{"decision", "<>"}, glifo: DecisionD},
	{id: "cita", clave: "editor.quote", desc: "editor.quoteDesc", alias: []string{"quote", ">"}, pista: ">", glifo: CitaD},
	{id: "codigo", clave: "editor.codeBlock", desc: "editor.codeBlockDesc", alias: []string{"code", "```"}, pista: "```", icono: iconos.Codigo},
	{id: "panel_info", clave: "editor.panelInfo", desc: "editor.panelDesc", alias: []string{"info", "panel"}, icono: iconos.Informacion, tinte: "info-text"},
	{id: "panel_nota", clave: "editor.panelNote", desc: "editor.panelDesc", alias: []string{"note", "panel"}, icono: iconos.Lapiz, tinte: "violet-text"},
	{id: "panel_exito", clave: "editor.panelSuccess", desc: "editor.panelDesc", alias: []string{"success", "panel"}, icono: iconos.Tic, tinte: "success-text"},
	{id: "panel_aviso", clave: "editor.panelWarning", desc: "editor.panelDesc", alias: []string{"warning", "panel"}, icono: iconos.Aviso, tinte: "warning-text"},
	{id: "panel_error", clave: "editor.panelError", desc: "editor.panelDesc", alias: []string{"error", "panel"}, icono: iconos.Peligro, tinte: "danger-text"},
	{id: "expandir", clave: "editor.expand", desc: "editor.expandDesc", alias: []string{"expand", "details", "toggle"}, icono: iconos.ChevronAbajo},
	{id: "tabla", clave: "editor.table", desc: "editor.tableDesc", alias: []string{"table"}, glifo: TablaD},
	{id: "columnas2", clave: "editor.columns2", desc: "editor.columnsDesc", alias: []string{"columns", "layout", "2"}, glifo: ColumnasD},
	{id: "columnas3", clave: "editor.columns3", desc: "editor.columnsDesc", alias: []string{"columns", "layout", "3"}, glifo: ColumnasD},
	{id: "imagen", clave: "editor.image", desc: "editor.imageDesc", alias: []string{"image", "img", "picture"}, icono: iconos.Imagen, puntos: true},
	{id: "dibujo", clave: textoDibujo, desc: textoQueHace, propio: true, alias: []string{"draw", "sketch", "ink"}, icono: iconos.Lapiz, puntos: true},
	{id: "archivo", clave: "editor.file", desc: "editor.fileDesc", alias: []string{"file", "attach"}, glifo: FicheroD, puntos: true},
	{id: "regla", clave: "editor.divider", desc: "editor.hrDesc", alias: []string{"hr", "divider", "---"}, pista: "---", icono: iconos.Menos},
	{id: "estado", clave: "editor.status", desc: "editor.statusDesc", alias: []string{"status", "lozenge"}, glifo: EstadoD, puntos: true},
	{id: "fecha", clave: "editor.date", desc: "editor.dateDesc", alias: []string{"date", "time"}, icono: iconos.Calendario, puntos: true},
	{id: "hoy", clave: "editor.today", desc: "editor.todayDesc", alias: []string{"today", "now"}, icono: iconos.Reloj},
	{id: "enlace", clave: "editor.linkNote", desc: "editor.linkNoteDesc", alias: []string{"link", "note", "[["}, pista: "[[", glifo: NotaD},
	{id: "indice", clave: "note.outline", desc: "editor.tocDesc", alias: []string{"toc", "outline", "index"}, glifo: VinetasD},
	{id: "mencion", clave: "editor.mention", desc: "editor.mentionDesc", alias: []string{"mention", "@"}, pista: "@", glifo: ArrobaD},
	{id: "simbolo", clave: "editor.symbols", desc: "editor.symbolsDesc", alias: []string{"symbol", "char"}, glifo: SimboloD, puntos: true},
	{id: "emoji", clave: "editor.emoji", desc: "editor.emojiDesc", alias: []string{"emoji", ":"}, pista: ":", glifo: CaritaD, puntos: true},
	{id: "dato", clave: "template.varDate", desc: "template.varDesc", alias: []string{"date", "{{"}, dato: "date", pista: "{{date}}", icono: iconos.Calendario},
	{id: "dato", clave: "template.varTime", desc: "template.varDesc", alias: []string{"time", "{{"}, dato: "time", pista: "{{time}}", icono: iconos.Reloj},
	{id: "dato", clave: "template.varWeekday", desc: "template.varDesc", alias: []string{"weekday", "{{"}, dato: "weekday", pista: "{{weekday}}", icono: iconos.Calendario},
	{id: "dato", clave: "template.varNotebook", desc: "template.varDesc", alias: []string{"notebook", "{{"}, dato: "notebook", pista: "{{notebook}}", glifo: NotaD},
}

// maxSinResultados es lo que se deja escribir tras «/» sin que nada case antes de cerrar
// el menú: «/xyz» todavía puede estar buscando un comando; una palabra entera, no.
const maxSinResultados = 6

// filasMenuCmd son las filas que se ven a la vez de los menús de una línea por fila; el de
// los bloques lleva dos y va por alto (`max-h-80`).
const filasMenuCmd = 8

// maxConsultaBarra es el tope de lo que se escribe tras la barra: más ya no es un comando.
const maxConsultaBarra = 20

var reBarra = expresion.Perezosa(`(?:^|\s)/((?:[^\s/](?:[^\s/]| [^\s/])* ?)?)$`)

// consultaDeBarra es `consultaDeBarra` de la web: si el texto antes del cursor acaba en
// una barra que abre el menú, lo escrito tras ella (quizá nada). Admite espacios simples
// en medio («/título 1», «/lista numerada») y cierra tras «/ », dos espacios, otra barra
// o un salto.
func consultaDeBarra(antes string) (string, bool) {
	m := reBarra.FindStringSubmatch(strings.ReplaceAll(antes, "\u00a0", " "))
	if len(m) < 2 || len([]rune(m[1])) > maxConsultaBarra {
		return "", false
	}
	return m[1], true
}

// filtrarComandos son los que deja la consulta: por el rótulo o la descripción en el idioma
// de la app, o por el principio de un alias, con la regla de búsqueda de la suite.
func filtrarComandos(q string, rotulo, desc func(comando) string) []comando {
	q = strings.TrimSpace(q)
	if q == "" {
		return comandos
	}
	pq := buscar.Plegar(q)
	var out []comando
	for _, c := range comandos {
		ok := buscar.Contiene(rotulo(c), q) || buscar.Contiene(desc(c), q)
		for _, a := range c.alias {
			ok = ok || strings.HasPrefix(buscar.Plegar(a), pq)
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}

// maxConsultaEnlace es el tope de lo que se escribe tras `[[`: el nombre de una nota
// cabe; más largo ya no es buscarla.
const maxConsultaEnlace = 60

var reEnlace = expresion.Perezosa(`\[\[([^\[\]\n]*)$`)

// consultaDeEnlace es `consultaDeEnlace` de la web: si el texto antes del cursor acaba en
// un `[[` sin cerrar, lo escrito tras los corchetes (quizá nada). Vale en cualquier sitio
// de la línea —«ver [[Presupuesto»— y la consulta admite espacios, que es como se llaman
// las notas. Un corchete la cierra: `[[x]]` ya no está buscando nada.
func consultaDeEnlace(antes string) (string, bool) {
	m := reEnlace.FindStringSubmatch(strings.ReplaceAll(antes, "\u00a0", " "))
	if len(m) < 2 || len([]rune(m[1])) > maxConsultaEnlace {
		return "", false
	}
	return m[1], true
}

// reHashtagAntes es el `reHashtag` que se está escribiendo: hace falta una letra detrás del
// `#`, así que «# » de un título no abre nada.
var reHashtagAntes = expresion.Perezosa(`(?:^|[^\p{L}\p{N}_&/#])#(\p{L}[\p{L}\p{N}_-]*)$`)

// maxHashtagsMenu son los que ofrece «#».
const maxHashtagsMenu = 10

// consultaDeHashtag es, si el texto antes del cursor acaba en `#palabra`, la palabra.
func consultaDeHashtag(antes string) (string, bool) {
	m := reHashtagAntes.FindStringSubmatch(strings.ReplaceAll(antes, "\u00a0", " "))
	if len(m) < 2 {
		return "", false
	}
	return m[1], true
}

// tipoMenu es cuál de los menús que se abren al teclear: un bloque, una nota que enlazar,
// alguien a quien mencionar, un emoji, un hashtag que ya existe.
type tipoMenu int

const (
	menuCmd tipoMenu = iota
	menuNota
	menuPersona
	menuEmoji
	menuHashtag
)

// disparos es lo que abre cada menú y cómo se lee lo escrito tras ello (`DISPAROS` de
// RichText.tsx). `[[` va primero: el nombre de una nota puede llevar « /», y mientras no
// se cierre se está buscando una nota.
var disparos = []struct {
	tipo     tipoMenu
	marca    string
	consulta func(string) (string, bool)
}{
	{menuNota, "[[", consultaDeEnlace},
	{menuPersona, "@", ui.ConsultaMencion},
	{menuCmd, "/", consultaDeBarra},
	{menuEmoji, ":", consultaDeEmoji},
	{menuHashtag, "#", consultaDeHashtag},
}

// rotulosMenu son los nombres de las tres listas (`ROTULO_MENU`).
var rotulosMenu = map[tipoMenu]string{menuCmd: "editor.slashMenu", menuNota: "editor.linkNote", menuPersona: "editor.mention", menuEmoji: "editor.emoji", menuHashtag: "search.hashtags"}

// menuComandos es el menú abierto: de qué tipo es, dónde está su disparador, qué se ha
// escrito tras él y cuál de las filas está activa.
type menuComandos struct {
	tipo   tipoMenu
	inicio Pos
	q      string
	idx    int
	panel  *flotante
	// desplazado es lo que la lista ha bajado dentro del panel cuando no cabe entera.
	desplazado float32
}

// sugerencia es una fila de cualquiera de los tres menús (`Sugerencia` de RichText.tsx).
type sugerencia struct {
	glifo string
	icono iconos.Icono
	// emoji, si lo hay, es el dibujo de la fila: el emoji en su cara de color.
	emoji string
	// rotulo es lo que se lee; dentro, el título dentro de la nota, tras «›»; detalle, a
	// la derecha y en gris: el atajo del comando, el cuaderno, el correo.
	rotulo, dentro, detalle string
	// desc va debajo del rótulo, en gris: qué hace el comando.
	desc string
	// tinte es el color del dibujo; vacío, el de siempre.
	tinte string
	// grupo es al que pertenece (este cuaderno, otros cuadernos).
	grupo  string
	elegir func()
}

func (e *EditorNota) rotuloComando(c comando) string {
	if c.puntos {
		return e.textoComando(c, c.clave) + "…"
	}
	return e.textoComando(c, c.clave)
}

func (e *EditorNota) textoComando(c comando, clave string) string {
	if c.propio {
		return textosDibujo.En(e.tr.Locale(), clave)
	}
	return e.tr.T(clave, nil)
}

// descComando es la línea que dice qué hace.
func (e *EditorNota) descComando(c comando) string { return e.textoComando(c, c.desc) }

// filaComando es su fila en los dos menús, el de «/» y el de «+».
func (e *EditorNota) filaComando(c comando, elegir func()) sugerencia {
	return sugerencia{
		glifo: c.glifo, icono: c.icono, tinte: c.tinte, rotulo: e.rotuloComando(c),
		detalle: c.pista, desc: e.descComando(c), elegir: elegir,
	}
}

// comandoDisponible dice si un comando tiene sentido en este editor: «Enlazar una nota»
// necesita con qué enlazar.
func (e *EditorNota) comandoDisponible(c comando) bool {
	switch c.id {
	case "enlace":
		return e.enlaces != nil || e.AlEnlazar != nil
	case "mencion":
		return e.gente != nil
	case "imagen", "archivo":
		return e.AlAdjuntar != nil
	case "dibujo":
		return e.AlDibujar != nil
	case "indice":
		return e.URLPropia != nil
	case "dato":
		return e.EsPlantilla != nil && e.EsPlantilla()
	}
	return true
}

// disparo es el disparador que hay justo antes del cursor: qué abre, dónde empieza y lo
// escrito tras él.
type disparo struct {
	tipo   tipoMenu
	inicio Pos
	q      string
}

// disparoEnCursor es el disparador («/», «[[» o «@») que hay justo antes del cursor.
func (e *EditorNota) disparoEnCursor() (disparo, bool) {
	if e.DeCorreo || e.haySeleccion() || len(e.doc.Bloques) == 0 {
		return disparo{}, false
	}
	b := e.bloqueActual()
	if b.Tipo == Codigo || !editable(b) {
		return disparo{}, false
	}
	r := []rune(b.Texto())
	o := min(e.cur.O, len(r))
	texto := string(r[:o])
	for _, d := range disparos {
		// Sin cuaderno no hay notas que ofrecer, y sin gente (un cuaderno cifrado) a nadie.
		if d.tipo == menuNota && e.enlaces == nil || d.tipo == menuPersona && e.gente == nil || d.tipo == menuHashtag && e.hashtags == nil {
			continue
		}
		q, ok := d.consulta(texto)
		if !ok {
			continue
		}
		// La consulta no lleva su marca dentro: la última es la que abre.
		largo := utf8.RuneCountInString(texto[max(strings.LastIndex(texto, d.marca), 0):])
		inicio := o - largo
		if inicio < 0 || !strings.HasPrefix(string(r[inicio:o]), d.marca) {
			continue
		}
		// Un hashtag no se pinta dentro de un código en línea: tampoco se ofrece.
		if d.tipo == menuHashtag && tieneMarca(estiloEn(b, o), "code") {
			continue
		}
		return disparo{tipo: d.tipo, inicio: Pos{e.cur.B, inicio}, q: q}, true
	}
	return disparo{}, false
}

// mirarMenu abre, filtra o cierra el menú tras cada cambio o movimiento del cursor.
func (e *EditorNota) mirarMenu() {
	d, ok := e.disparoEnCursor()
	if !ok {
		e.descartada = nil
	}
	ok = ok && (e.descartada == nil || *e.descartada != d.inicio)
	// `[[`: la búsqueda de la herramienta de enlaces, la misma, sin Drive.
	if e.enlaces != nil {
		e.enlaces.buscar(d.q, ok && d.tipo == menuNota)
	}
	if !ok {
		e.cerrarMenu()
		return
	}
	idx := 0
	if m := e.menu; m != nil && m.tipo == d.tipo && m.q == d.q && m.inicio == d.inicio {
		idx = m.idx
	}
	m := &menuComandos{tipo: d.tipo, inicio: d.inicio, q: d.q, idx: idx}
	// `[[` se ve aunque aún no haya nada: dice que busca, o que nada casa. «/» dice
	// «Sin resultados» mientras lo escrito todavía puede ser un comando. «@» y «#», solo con
	// algo que ofrecer.
	if len(e.sugerencias(m)) == 0 && (d.tipo == menuPersona || d.tipo == menuEmoji || d.tipo == menuHashtag ||
		d.tipo == menuCmd && utf8.RuneCountInString(d.q) > maxSinResultados) {
		e.cerrarMenu()
		return
	}
	e.menu = m
	e.armarMenu()
	e.Refresh()
}

func (e *EditorNota) cerrarMenu() {
	if e.menu != nil {
		e.menu = nil
		e.Refresh()
	}
}

// refrescarMenu vuelve a pintar el menú abierto: ha llegado lo que se buscaba fuera.
func (e *EditorNota) refrescarMenu() {
	if e.menu != nil {
		e.armarMenu()
		e.Refresh()
	}
}

// sugerencias son las filas del menú `m`.
//
//nolint:gocognit // un caso por clase de menú, cada uno con sus filas.
func (e *EditorNota) sugerencias(m *menuComandos) []sugerencia {
	var out []sugerencia
	switch m.tipo {
	case menuCmd:
		for _, c := range filtrarComandos(m.q, e.rotuloComando, e.descComando) {
			if e.comandoDisponible(c) {
				out = append(out, e.filaComando(c, func() { e.ejecutarComando(c) }))
			}
		}
	case menuNota:
		for _, o := range e.enlaces.opciones() {
			s := sugerencia{glifo: NotaD, rotulo: o.nota, dentro: o.titulo, detalle: o.cuaderno, elegir: func() { e.enlazarNota(o) }}
			if o.titulo != "" {
				s.glifo = TituloD
			}
			s.grupo = e.tr.T("editor.linkOtherNotebooks", nil)
			if o.tipo == enlaceLocal {
				s.grupo = e.tr.T("editor.linkThisNotebook", nil)
			}
			out = append(out, s)
		}
	case menuPersona:
		// La gente se pide a la primera arroba; cuando llega, se vuelve a mirar.
		gente := e.gente(e.mirarMenu)
		// Sin nada tras la arroba no se ofrece a nadie: una «@» suelta es una arroba.
		if m.q == "" {
			return nil
		}
		for _, p := range ui.CandidatosMencion(gente, m.q) {
			s := sugerencia{icono: iconos.Usuario, rotulo: cmp.Or(p.Nombre, p.Email), elegir: func() { e.mencionar(p) }}
			if p.Nombre != "" {
				s.detalle = p.Email
			}
			out = append(out, s)
		}
	case menuHashtag:
		pq := buscar.Plegar(m.q)
		for _, h := range e.hashtags(e.mirarMenu) {
			if len(out) == maxHashtagsMenu {
				break
			}
			if strings.HasPrefix(buscar.Plegar(h.Tag), pq) {
				out = append(out, sugerencia{icono: iconos.Etiqueta, rotulo: "#" + h.Tag, detalle: strconv.Itoa(h.Count), elegir: func() { e.ponerHashtag(h.Tag) }})
			}
		}
	case menuEmoji:
		// `:son` ofrece los emoji cuyas palabras empiezan así, con su primera palabra.
		for _, x := range buscarEmoji(m.q) {
			palabra, _, _ := strings.Cut(x.claves, " ")
			out = append(out, sugerencia{emoji: x.s, rotulo: ":" + palabra, elegir: func() { e.ponerEmoji(x.s) }})
		}
	}
	return out
}

// armarMenu rehace las filas del menú con la activa marcada: `p-1`, `w-80` el de los
// bloques —con lo que hace cada uno debajo— y `w-72` los otros dos; filas `px-2.5 py-1.5 text-sm gap-2` con el dibujo de 15
// en su caja de 20 y el detalle en `sytue-meta`; el rótulo de cada grupo sobre su primera
// fila; y en `[[`, «buscando…» o «ninguna coincide» al pie.
func (e *EditorNota) armarMenu() {
	m := e.menu
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	sug := e.sugerencias(m)
	m.idx = min(m.idx, max(len(sug)-1, 0))
	ancho := anchoMenuCmd
	if m.tipo != menuCmd {
		ancho = anchoMenuSug
	}
	// `max-w-[calc(100vw-16px)]`: en un teléfono estrecho no se sale de la pantalla.
	if a := anchoVentana([]fyne.CanvasObject{e.zona}); a > 0 {
		ancho = min(ancho, a-tema.Espacio(4)-2*(tema.Espacio(1)+tema.Borde))
	}
	// Todas las filas, con el rótulo de cada grupo sobre la primera de él; se ven como
	// mucho ocho (`altoMenuCmd` en el de los bloques) y el resto se alcanza desplazando la lista —con
	// el dedo, con la rueda o con las flechas, que la llevan hasta la activa—.
	filas := make([]fyne.CanvasObject, 0, len(sug)+3)
	var y, yActiva, altoActiva, altoFila float32
	for i, s := range sug {
		if s.grupo != "" && (i == 0 || s.grupo != sug[i-1].grupo) {
			g := container.New(ui.Margen{Izq: pxFilaCmd, Der: pxFilaCmd, Arr: tema.Espacio(1), Abj: tema.Espacio(0.5)},
				lineaTok(s.grupo, tema.TextoXS, ui.Normal, "text-subtle", v))
			filas = append(filas, g)
			y += g.MinSize().Height
		}
		f := nuevaFilaSugerencia(e, s, i, i == m.idx, ancho, v)
		altoFila = f.MinSize().Height
		if i == m.idx {
			yActiva, altoActiva = y, altoFila
		}
		filas = append(filas, f)
		y += altoFila
	}
	if m.tipo == menuCmd && len(sug) == 0 {
		filas = append(filas, container.New(ui.Margen{Izq: pxFilaCmd, Der: pxFilaCmd, Arr: pyFilaCmd, Abj: pyFilaCmd},
			lineaTok(e.tr.T("editor.slashNoResults", nil), tema.TextoSM, ui.Normal, "text-muted", v)))
	}
	if m.tipo == menuNota && (len(sug) == 0 || e.enlaces.buscando) {
		estado := []fyne.CanvasObject{lineaTok(e.tr.T("editor.linkNoResults", nil), tema.TextoSM, ui.Normal, "text-muted", v)}
		if e.enlaces.buscando {
			estado = []fyne.CanvasObject{
				ui.NuevaRueda(GlifoAccion, "text-muted", v),
				lineaTok(e.tr.T("editor.linkSearching", nil), tema.TextoSM, ui.Normal, "text-muted", v),
			}
		}
		filas = append(filas, container.New(ui.Margen{Izq: pxFilaCmd, Der: pxFilaCmd, Arr: pyFilaCmd, Abj: pyFilaCmd},
			container.New(filaCentro{hueco: huecoFilaCmd}, estado...)))
	}
	// El ancho de la lista aunque no haya filas (`w-72`).
	tope := canvas.NewRectangle(color.NRGBA{})
	tope.SetMinSize(fyne.NewSize(ancho, 0))
	var lista fyne.CanvasObject = container.New(ui.Columna{}, append(filas, tope)...)
	visible, desborda := float32(filasMenuCmd)*altoFila, len(sug) > filasMenuCmd
	if m.tipo == menuCmd {
		visible, desborda = altoMenuCmd, y > altoMenuCmd
	}
	if desborda {
		total := lista.MinSize().Height
		m.desplazado = min(max(m.desplazado, yActiva+altoActiva-visible), yActiva, max(total-visible, 0))
		m.desplazado = max(m.desplazado, 0)
		d := container.NewVScroll(lista)
		d.SetMinSize(fyne.NewSize(ancho, visible))
		d.Offset = fyne.NewPos(0, m.desplazado)
		d.OnScrolled = func(p fyne.Position) { m.desplazado = p.Y }
		lista = d
	}
	m.panel = nuevoFlotante(lista, tema.Espacio(1))
	m.panel.rotulo = e.tr.T(rotulosMenu[m.tipo], nil)
}

// teclaMenu atiende las flechas, Intro, Tab y Escape mientras el menú está abierto. Sin
// filas que elegir (`[[` buscando), solo Escape: lo demás sigue escribiendo.
func (e *EditorNota) teclaMenu(k fyne.KeyName) bool {
	if e.menu == nil {
		return false
	}
	sug := e.sugerencias(e.menu)
	n := len(sug)
	activa := min(e.menu.idx, max(n-1, 0))
	switch k {
	case fyne.KeyDown, fyne.KeyUp:
		if n == 0 {
			return false
		}
		e.menu.idx = ui.MoverActiva(activa, n, k)
		e.armarMenu()
		e.Refresh()
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeyTab:
		if n == 0 {
			return false
		}
		sug[activa].elegir()
	case fyne.KeyEscape:
		inicio := e.menu.inicio
		e.descartada = &inicio
		e.menu = nil
		e.Refresh()
	default:
		return false
	}
	return true
}

// tomarDisparo borra lo escrito desde el disparador («/h», «[[pla», «@an») y, en el mismo
// paso de deshacer, hace `luego` donde estaba.
func (e *EditorNota) tomarDisparo(luego func()) bool {
	d, ok := e.disparoEnCursor()
	e.menu = nil
	if !ok {
		e.Refresh()
		return false
	}
	e.hacer(func() {
		e.cur = e.doc.Borrar(d.inicio, e.cur)
		e.ancla = e.cur
		if luego != nil {
			luego()
		}
	})
	return true
}

// ejecutarComando borra «/consulta» y aplica la orden de su botón de la barra.
func (e *EditorNota) ejecutarComando(c comando) {
	if !e.tomarDisparo(nil) {
		return
	}
	e.aplicarComando(c)
}

// aplicarComando hace lo del comando donde está el cursor: es lo que comparten «/» y el
// menú «+» de la barra.
func (e *EditorNota) aplicarComando(c comando) {
	a, b := e.seleccion()
	switch c.id {
	case "p", "h1", "h2", "h3":
		e.Orden("bloque", c.id)
	case "cita":
		e.Orden("bloque", "blockquote")
	case "codigo":
		e.Orden("bloque", "pre")
	case "hoy":
		e.insertarHoy()
	case "fecha":
		e.desplegar(func() { e.abrirFecha(e.anclaCursor()) })
	case "estado":
		e.desplegar(func() { e.abrirEstado(e.anclaCursor()) })
	case "decision":
		e.hacer(func() { e.doc.AlternarDecisiones(a, b) })
	case "panel_info", "panel_nota", "panel_exito", "panel_aviso", "panel_error":
		e.hacer(func() { e.doc.PonerCaja(a, b, CajaPanel, strings.TrimPrefix(c.id, "panel_")) })
	case "expandir":
		e.hacer(func() { e.doc.PonerCaja(a, b, CajaExpandir, "") })
	case "enlace":
		e.empezarEnlace()
	case "mencion":
		e.empezarCon("@")
	case "indice":
		e.ponerIndice()
	case "dato":
		e.escribiendo = false
		e.escribir("{{" + c.dato + "}}")
		e.escribiendo = false
	case "simbolo":
		e.desplegar(func() { e.abrirSimbolos(e.anclaCursor()) })
	case "emoji":
		e.desplegar(func() { e.abrirEmoji(e.anclaCursor()) })
	case "columnas2":
		e.insertarColumnas(2)
	case "columnas3":
		e.insertarColumnas(3)
	case "imagen", "archivo":
		llamar1(e.AlAdjuntar, c.id == "imagen")
	case "dibujo":
		llamar0(e.AlDibujar)
	default: // tarea, vinetas, numeros, regla y tabla se llaman igual que su orden
		e.Orden(c.id, "")
	}
	e.Refresh()
}

// insertarColumnas pone ese número de columnas, pisando lo seleccionado.
func (e *EditorNota) insertarColumnas(n int) {
	a, b := e.seleccion()
	e.hacer(func() {
		if e.haySeleccion() {
			e.cur = e.doc.Borrar(a, b)
		}
		e.cur = e.doc.InsertarColumnas(e.cur, n)
		e.ancla = e.cur
	})
}

// ahoraEditor es el reloj de «Fecha de hoy»; las pruebas lo fijan.
var ahoraEditor = time.Now

// insertarHoy pone la fecha de hoy (`<time>`), en el idioma de la app, donde estaba
// «/hoy», en su propio paso de deshacer.
func (e *EditorNota) insertarHoy() { e.insertarFecha(ahoraEditor()) }

// insertarFecha pone una fecha (`<time datetime="AAAA-MM-DD">`) con su texto en el idioma
// de la app («24 nov 2026»), pisando lo seleccionado.
func (e *EditorNota) insertarFecha(f time.Time) {
	e.insertarEspecial(fechaTexto(e, f), Tramo{Fecha: f.Format(time.DateOnly)})
}

// insertarEspecial pone una etiqueta de estado o una fecha en su paso de deshacer.
func (e *EditorNota) insertarEspecial(texto string, especial Tramo) {
	a, b := e.seleccion()
	e.hacer(func() {
		if a != b {
			e.cur = e.doc.Borrar(a, b)
		}
		e.cur = e.doc.InsertarEtiqueta(e.cur, texto, especial)
		e.ancla = e.cur
	})
}

// empezarEnlace es «Enlazar una nota»: escribe «[[», que abre la lista de notas que
// enlazar en el mismo sitio; sin cuaderno que la ofrezca, abre la herramienta de
// enlaces.
func (e *EditorNota) empezarEnlace() {
	if e.enlaces == nil {
		e.desplegar(func() { llamar1(e.AlEnlazar, e.disparadorDe("enlace")) })
		return
	}
	e.escribiendo = false
	e.escribir("[[")
	e.escribiendo = false
}

// enlazarNota cambia `[[consulta` por el enlace a la nota: el mismo que pone la
// herramienta de enlaces sin selección.
func (e *EditorNota) enlazarNota(o opcionEnlace) {
	e.tomarDisparo(func() { e.escribirEnlace(o.url, o.rotulo) })
}

// mencionar cambia «@an» por `@ana@empresa.es `, la forma con que el servicio avisa: texto
// sin más, con el formato de donde se escribe.
func (e *EditorNota) mencionar(p api.Miembro) {
	e.tomarDisparo(func() {
		e.cur = e.doc.Insertar(e.cur, "@"+p.Email+" ", estiloEn(e.bloqueActual(), e.cur.O))
		e.ancla = e.cur
	})
}

// ponerHashtag termina la palabra que se estaba escribiendo y pone el espacio.
func (e *EditorNota) ponerHashtag(tag string) {
	e.tomarDisparo(func() {
		e.cur = e.doc.Insertar(e.cur, "#"+tag+" ", estiloEn(e.bloqueActual(), e.cur.O))
		e.ancla = e.cur
	})
}

// filaSugerencia es una fila del menú. Se pulsa y se resalta al pasar por encima, pero NO
// toma el foco: el teclado sigue en el cuerpo, que es donde se filtra.
type filaSugerencia struct {
	widget.BaseWidget
	// alEncima, si lo hay, es lo que hace pasar por encima (el menú «+»); si no, la fila
	// se marca activa en el menú del cuerpo.
	alEncima func()
	e        *EditorNota
	s        sugerencia
	i        int
	activa   bool
	ancho    float32
	v        tema.Variante
	// conMarco es la fila de «+»: el dibujo en su recuadro de 32, el nombre en negrita
	// media y el atajo a la altura del nombre.
	conMarco bool
}

var (
	_ fyne.Tappable     = (*filaSugerencia)(nil)
	_ desktop.Hoverable = (*filaSugerencia)(nil)
)

func nuevaFilaSugerencia(e *EditorNota, s sugerencia, i int, activa bool, ancho float32, v tema.Variante) *filaSugerencia {
	f := &filaSugerencia{e: e, s: s, i: i, activa: activa, ancho: ancho, v: v}
	f.ExtendBaseWidget(f)
	return f
}

func (f *filaSugerencia) AccessibilityLabel() string {
	return strings.Join(slices.DeleteFunc([]string{f.s.rotulo, f.s.dentro, f.s.detalle, f.s.desc}, func(x string) bool { return x == "" }), ", ")
}

func (f *filaSugerencia) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (f *filaSugerencia) Tapped(*fyne.PointEvent) {
	if f.e != nil && f.e.zona != nil {
		f.e.zona.pararSalidaMovil()
	}
	f.s.elegir()
	if f.e != nil && f.e.zona != nil {
		f.e.reenfocar()
	}
}

func (f *filaSugerencia) MouseIn(*desktop.MouseEvent) {
	if f.alEncima != nil {
		f.alEncima()
		return
	}
	if f.e.menu != nil && f.e.menu.idx != f.i {
		f.e.menu.idx = f.i
		f.e.armarMenu()
		f.e.Refresh()
	}
}
func (f *filaSugerencia) MouseMoved(*desktop.MouseEvent) {}
func (f *filaSugerencia) MouseOut()                      {}

// Medidas de la fila (`px-2.5 py-1.5 gap-2`, caja del dibujo `h-5 w-5`; `h-8 w-8` la de
// «+»), el ancho de las listas —`w-80` la de los bloques y `w-72` las otras dos— y el alto
// de la de los bloques (`max-h-80`), sin su `p-1` ni su borde.
var (
	pxFilaCmd    = tema.Espacio(2.5)
	pyFilaCmd    = tema.Espacio(1.5)
	huecoFilaCmd = tema.Espacio(2)
	cajaDibCmd   = tema.Espacio(5)
	marcoDibCmd  = tema.Espacio(8)
	anchoMenuCmd = tema.Espacio(80) - 2*(tema.Espacio(1)+tema.Borde)
	altoMenuCmd  = tema.Espacio(80) - 2*(tema.Espacio(1)+tema.Borde)
	anchoMenuSug = tema.Espacio(72) - 2*(tema.Espacio(1)+tema.Borde)
)

func (f *filaSugerencia) CreateRenderer() fyne.WidgetRenderer {
	fondo := canvas.NewRectangle(color.NRGBA{})
	fondo.CornerRadius = tema.RadioMD
	if f.activa {
		fondo.FillColor = tema.Color("menu-selected", f.v)
	}
	tinte, peso := cmp.Or(f.s.tinte, "text-muted"), ui.Normal
	marco := canvas.NewRectangle(color.NRGBA{})
	if f.conMarco {
		peso = ui.Medio
		marco.FillColor, marco.StrokeColor = tema.Color("surface", f.v), tema.Color("border", f.v)
		marco.StrokeWidth, marco.CornerRadius = tema.Borde, tema.RadioMD
	}
	var dib fyne.CanvasObject
	switch {
	case f.s.emoji != "":
		dib = ui.TextoConCara(f.s.emoji, tema.TextoBase, caraEmoji(), tema.Color("text", f.v))
	case f.s.glifo != "":
		dib = Glifo(f.s.glifo, GlifoAccion, tinte, f.v)
	default:
		dib = Icono(f.s.icono, GlifoAccion, tinte, f.v)
	}
	return &filaSugerenciaRenderer{
		f: f, fondo: fondo, marco: marco, dib: dib, peso: peso,
		texto:   ui.Texto(f.s.rotulo, tema.TextoSM, peso, tema.Color("text", f.v)),
		dentro:  ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-muted", f.v)),
		detalle: ui.Texto(f.s.detalle, tema.TextoXS, ui.Normal, tema.Color("text-subtle", f.v)),
		desc:    ui.Texto(f.s.desc, tema.TextoXS, ui.Normal, tema.Color("text-muted", f.v)),
	}
}

type filaSugerenciaRenderer struct {
	f                            *filaSugerencia
	fondo, marco                 *canvas.Rectangle
	dib                          fyne.CanvasObject
	peso                         ui.Peso
	texto, dentro, detalle, desc *canvas.Text
}

// caja es el lado de la caja del dibujo.
func (r *filaSugerenciaRenderer) caja() float32 {
	if r.f.conMarco {
		return marcoDibCmd
	}
	return cajaDibCmd
}

// altoTexto es el del rótulo y, debajo, lo que hace.
func (r *filaSugerenciaRenderer) altoTexto() float32 {
	if r.f.s.desc == "" {
		return tema.TextoSM.Linea
	}
	return tema.TextoSM.Linea + tema.TextoXS.Linea
}

// MinSize: `py-1.5` alrededor de lo más alto, el texto o el dibujo; con el dedo, 44 de alto.
func (r *filaSugerenciaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.f.ancho, ui.SueloTactil(max(r.altoTexto(), r.caja())+2*pyFilaCmd))
}

func (r *filaSugerenciaRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.marco, r.dib, r.texto, r.dentro, r.detalle, r.desc}
}
func (r *filaSugerenciaRenderer) Destroy() {}
func (r *filaSugerenciaRenderer) Refresh() {}

func (r *filaSugerenciaRenderer) Layout(t fyne.Size) {
	s, caja := r.f.s, r.caja()
	r.fondo.Resize(t)
	y := (t.Height - r.altoTexto()) / 2
	// El dibujo y el atajo, centrados en la fila; en la de «+», arriba con el nombre.
	yCaja, yDetalle := (t.Height-caja)/2, (t.Height-tema.TextoXS.Linea)/2
	if r.f.conMarco {
		yCaja, yDetalle = y, y+tema.Espacio(0.5)
	}
	r.marco.Move(fyne.NewPos(pxFilaCmd, yCaja))
	r.marco.Resize(fyne.NewSquareSize(caja))
	r.dib.Move(fyne.NewPos(pxFilaCmd+(caja-GlifoAccion)/2, yCaja+(caja-GlifoAccion)/2))
	r.dib.Resize(fyne.NewSquareSize(GlifoAccion))
	// El detalle a la derecha, `max-w-[45%] truncate`.
	anchoDetalle := float32(0)
	if s.detalle != "" {
		anchoDetalle = ui.Truncar(r.detalle, s.detalle, tema.TextoXS, ui.Normal, 0.45*t.Width)
		ui.ColocarTexto(r.detalle, tema.TextoXS, t.Width-pxFilaCmd-anchoDetalle, yDetalle)
		anchoDetalle += huecoFilaCmd
	}
	// El rótulo y, en gris, « › título», recortados juntos (`dosTonos`).
	x := pxFilaCmd + caja + huecoFilaCmd
	cabe := max(t.Width-x-anchoDetalle-pxFilaCmd, 0)
	ancho := ui.Truncar(r.texto, s.rotulo, tema.TextoSM, r.peso, cabe)
	ui.ColocarTexto(r.texto, tema.TextoSM, x, y)
	r.dentro.Text = ""
	if s.dentro != "" && r.texto.Text == s.rotulo {
		ui.Truncar(r.dentro, " › "+s.dentro, tema.TextoSM, ui.Normal, cabe-ancho)
	}
	ui.ColocarTexto(r.dentro, tema.TextoSM, x+ancho, y)
	ui.Truncar(r.desc, s.desc, tema.TextoXS, ui.Normal, cabe)
	ui.ColocarTexto(r.desc, tema.TextoXS, x, y+tema.TextoSM.Linea)
}
