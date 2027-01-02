// SPDX-License-Identifier: Apache-2.0
package notes

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/validation"
)

var (
	filtrosRevision = []string{"filter.all", "notebook.titles", "notebook.bodies", "notebook.untagged", "note.untitled", "note.protected", "template.own", "note.wordGoal", "note.wordGoalReached", "note.attachments", "noteInfo.links", "search.hashtags", "focus.pinned", "filter.unchecked", "filter.checked", "tasks.cancelled"}
	ordenRevision   = []string{"orden.updated", "orden.created", "orden.title", "noteInfo.words", "noteInfo.characters", "note.attachments", "noteInfo.links", "note.wordGoal"}
)

type fichaRevision struct {
	n                                  Nota
	titulo, texto, busca               string
	palabras, caracteres, meta, faltan int
	cumple                             []bool
}

func revisarNotas(notas []Nota) []fichaRevision {
	titulos, cuerpos := map[string]int{}, map[string]int{}
	filas := make([]fichaRevision, 0, len(notas))
	for _, n := range notas {
		titulo := buscar.Plegar(strings.TrimSpace(n.Titulo))
		texto := htmltext.Flat(n.Contenido)
		titulos[titulo]++
		cuerpos[texto]++
		e := htmltext.Stats(texto)
		meta := objetivoPalabras(n.Datos)
		datos := []string{titulo, texto}
		for _, a := range n.Adjuntos {
			datos = append(datos, a.Name)
		}
		filas = append(filas, fichaRevision{n: n, titulo: titulo, texto: texto, busca: buscar.Plegar(strings.Join(datos, " ")), palabras: e.Palabras, caracteres: e.Caracteres, meta: meta, faltan: max(0, meta-e.Palabras)})
	}
	for i := range filas {
		f := &filas[i]
		n := f.n
		tags := len(hashtagsDe([]Nota{n})) > 0
		tarea := n.Tipo == "todo"
		f.cumple = []bool{true, f.titulo != "" && titulos[f.titulo] > 1, f.texto != "" && cuerpos[f.texto] > 1, len(n.Estados) == 0 && !tags, f.titulo == "", n.Protegida(), marcada(n.Datos, clavePlantilla), f.faltan > 0, f.meta > 0 && f.faltan == 0, len(n.Adjuntos) > 0, len(n.Enlaces) > 0, tags, n.Fijada, tarea && !n.Cancelada && !n.Marcada, tarea && !n.Cancelada && n.Marcada, tarea && n.Cancelada}
	}
	return filas
}

func cribarRevision(filas []fichaRevision, q string, filtro, orden int, invertir bool) []fichaRevision {
	palabras := strings.Fields(buscar.Plegar(q))
	vistos := slices.DeleteFunc(slices.Clone(filas), func(f fichaRevision) bool {
		return !f.cumple[filtro] || slices.ContainsFunc(palabras, func(w string) bool { return !strings.Contains(f.busca, w) })
	})
	slices.SortStableFunc(vistos, func(a, b fichaRevision) int {
		if invertir {
			a, b = b, a
		}
		switch orden {
		case 0:
			return b.n.Tocada.Compare(a.n.Tocada)
		case 1:
			return b.n.Creada.Compare(a.n.Creada)
		case 2:
			return cmp.Compare(a.titulo, b.titulo)
		case 3:
			return b.palabras - a.palabras
		case 4:
			return b.caracteres - a.caracteres
		case 5:
			return len(b.n.Adjuntos) - len(a.n.Adjuntos)
		case 6:
			return len(b.n.Enlaces) - len(a.n.Enlaces)
		default:
			return b.faltan - a.faltan
		}
	})
	return vistos
}

func (p *Pantalla) dialogoRevision() {
	if p.bloqueado || p.activo.ID == "" {
		return
	}
	t, v := p.tr.T, p.variante()
	filas := revisarNotas(p.notas)
	q := ui.NuevaEntrada("")
	q.Rotulo = t("filter.placeholder", nil)
	var d *ui.Dialogo
	lista := container.New(ui.Columna{Hueco: tema.Espacio(2)})
	var pintar func()
	inicio := 0
	cambio := func(int) { inicio = 0; pintar() }
	filtro, orden := ui.NuevoSelector(p.rotulosRevision(filtrosRevision, filas), cambio), ui.NuevoSelector(p.rotulosRevision(ordenRevision, nil), cambio)
	filtro.Rotulo, orden.Rotulo = q.Rotulo, t("orden.label", nil)
	inverso := false
	boton := func(s string, f func()) *ui.Boton { return ui.NuevoBoton(s, f).Con(ui.Fantasma, ui.TallaSM) }
	pintar = func() {
		vistos := cribarRevision(filas, q.Texto(), filtro.Elegida, orden.Elegida, inverso)
		if inicio >= len(vistos) {
			inicio = 0
		}
		fin := min(inicio+20, len(vistos))
		resumen := p.resumenRevision(vistos, len(filas))
		sentido := " ↓"
		if inverso != (orden.Elegida == 2) {
			sentido = " ↑"
		}
		acciones := []fyne.CanvasObject{boton(t("orden.label", nil)+sentido, func() { inverso = !inverso; cambio(0) }), boton(t("filter.clear", nil), func() {
			filtro.Elegida, orden.Elegida, inverso = 0, 0, false
			filtro.Refresh()
			orden.Refresh()
			q.PonerTexto("")
			cambio(0)
		})}
		if len(vistos) > 0 {
			if p.puedeEscribir() {
				acciones = append(acciones, boton(t("select.all", nil), func() {
					d.Cerrar()
					p.seleccionarRevision(vistos)
				}))
			}
			for i, key := range []string{"note.outline", "note.copyText", "note.copyMarkdown", "editor.copyCsv"} {
				label := t(key, nil)
				if i == 0 {
					label = t("editor.copy", nil) + " · " + label
				}
				acciones = append(acciones, boton(label, func() {
					p.copiarRevision(i, vistos)
				}))
			}
		}
		if inicio > 0 {
			acciones = append(acciones, boton(t("find.previous", nil), func() { inicio -= 20; pintar() }))
		}
		if fin < len(vistos) {
			acciones = append(acciones, boton(t("find.next", nil), func() { inicio += 20; pintar() }))
		}
		cols := 2
		if p.anchoVentana() < ui.CorteSM {
			cols = 1
		}
		objetos := []fyne.CanvasObject{ui.NuevoParrafo(resumen, tema.TextoSM, ui.Normal, "text-muted", v), container.New(ui.Rejilla{Fijas: cols, Hueco: tema.Espacio(1)}, acciones...)}
		if len(vistos) == 0 {
			objetos = append(objetos, fraseVacia(t("filter.noMatches", nil), v))
		}
		objetos = append(objetos, p.filasRevision(vistos[inicio:fin], orden.Elegida, d)...)
		lista.Objects = objetos
		lista.Refresh()
		d.Refresh()
	}
	q.AlCambiar(func(string) { cambio(0) })
	d = ui.NuevoDialogo(t("notebook.review", nil), container.New(ui.Columna{Hueco: tema.Espacio(2)}, grupoCampo(q.Rotulo, q, v), filtro, orden, lista)).Con(ui.DialogoLG, nil)
	d.Foco = q
	pintar()
	p.mostrar(d)
}

// seleccionarRevision incluye todas las coincidencias, también las de otras páginas.
func (p *Pantalla) seleccionarRevision(vistos []fichaRevision) {
	p.ocultarTerminadas = false
	p.sinFiltros()
	p.empezarLote()
	if p.lote == nil {
		return
	}
	ui.MarcarRango(p.lote.marcadas, vistos, func(x fichaRevision) string { return x.n.ID }, 0, len(vistos)-1)
	p.Repintar()
}

func (p *Pantalla) rotulosRevision(keys []string, filas []fichaRevision) []string {
	t := p.tr.T
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = t(key, nil)
		if filas != nil {
			n := 0
			for _, x := range filas {
				if x.cumple[i] {
					n++
				}
			}
			out[i] += " · " + strconv.Itoa(n)
		}
	}
	return out
}

func (p *Pantalla) nombreRevision(x fichaRevision) string {
	t := p.tr.T
	r := []rune(x.texto)
	return cmp.Or(strings.TrimSpace(x.n.Titulo), string(r[:min(len(r), 80)]), t("note.untitled", nil))
}

func (p *Pantalla) copiarRevision(i int, vistos []fichaRevision) {
	t := p.tr.T
	if i == 3 {
		csv := make([][]string, len(vistos)+1)
		csv[0] = []string{
			t("notebook.title", nil), t("noteInfo.words", nil), t("noteInfo.characters", nil),
			t("note.attachments", nil), t("noteInfo.links", nil), t("note.wordGoal", nil),
			t("noteInfo.created", nil), t("noteInfo.edited", nil),
		}
		for j, x := range vistos {
			csv[j+1] = []string{
				validation.CSVSafe(p.nombreRevision(x)), strconv.Itoa(x.palabras), strconv.Itoa(x.caracteres),
				strconv.Itoa(len(x.n.Adjuntos)), strconv.Itoa(len(x.n.Enlaces)), strconv.Itoa(x.meta),
				x.n.Creada.UTC().Format(time.RFC3339), x.n.Tocada.UTC().Format(time.RFC3339),
			}
		}
		p.copiarNota(csvDe(csv), "editor.csvCopied")
		return
	}
	trozos := make([]string, len(vistos))
	sep, ok := "\n\n---\n\n", "note.textCopied"
	for j, x := range vistos {
		switch i {
		case 0:
			sep = "\n"
			trozos[j] = p.nombreRevision(x)
		case 1:
			trozos[j] = TextoParaCopiar(x.n)
		case 2:
			ok = "note.markdownCopied"
			trozos[j] = MarkdownParaCopiar(x.n)
		}
	}
	p.copiarNota(strings.Join(trozos, sep), ok)
}

func (p *Pantalla) avanceRevision(a, b int) string {
	return p.tr.T("note.wordGoalProgress", i18n.Vars{"count": a, "goal": b})
}

func (p *Pantalla) detalleRevision(c, a, e int) string {
	t := p.tr.T
	cifra := func(k string, n int) string { return t(k, nil) + " " + strconv.Itoa(n) }

	return " · " + cifra("noteInfo.characters", c) + " · " + cifra("note.attachments", a) + " · " + cifra("noteInfo.links", e)
}

func (p *Pantalla) resumenRevision(vistos []fichaRevision, total int) string {
	t := p.tr.T
	var palabras, caracteres, archivos, enlaces, meta, faltan, tareas, hechas int
	for _, x := range vistos {
		palabras += x.palabras
		caracteres += x.caracteres
		archivos += len(x.n.Adjuntos)
		enlaces += len(x.n.Enlaces)
		meta += x.meta
		faltan += x.faltan
		if x.n.Tipo == "todo" && !x.n.Cancelada {
			tareas++
			if x.n.Marcada {
				hechas++
			}
		}
	}
	cifra := func(k string, n int) string { return t(k, nil) + " " + strconv.Itoa(n) }
	resumen := t("filter.shown", i18n.Vars{"count": len(vistos), "total": total}) + " · " + cifra("noteInfo.words", palabras) + p.detalleRevision(caracteres, archivos, enlaces) + " · " + t("noteInfo.readingValue", i18n.Vars{"count": (palabras + htmltext.PalabrasPorMinuto - 1) / htmltext.PalabrasPorMinuto})
	if meta > 0 {
		resumen += " · " + t("note.wordGoal", nil) + " · " + p.avanceRevision(meta-faltan, meta)
	}
	if tareas > 0 {
		resumen += " · " + cifra("tasks.title", hechas) + "/" + strconv.Itoa(tareas)
	}
	return resumen
}

func (p *Pantalla) filasRevision(vistos []fichaRevision, orden int, d *ui.Dialogo) []fyne.CanvasObject {
	t, v := p.tr.T, p.variante()
	objetos := make([]fyne.CanvasObject, 0, 2*len(vistos))
	boton := func(s string, f func()) *ui.Boton { return ui.NuevoBoton(s, f).Con(ui.Fantasma, ui.TallaSM) }
	cifra := func(k string, n int) string { return t(k, nil) + " " + strconv.Itoa(n) }
	for _, x := range vistos {
		fecha := x.n.Tocada
		if orden == 1 {
			fecha = x.n.Creada
		}
		texto := cifra("noteInfo.words", x.palabras)
		if x.meta > 0 {
			texto = p.avanceRevision(x.palabras, x.meta)
		}
		objetos = append(objetos, boton(p.nombreRevision(x), func() { d.Cerrar(); p.llegarA(x.n.ID); p.abrirNota(x.n.ID) }), ui.NuevoParrafo(i18n.FormatDateTime(p.loc, fecha)+" · "+texto+p.detalleRevision(x.caracteres, len(x.n.Adjuntos), len(x.n.Enlaces)), tema.TextoSM, ui.Normal, "text-muted", v))
	}
	return objetos
}
