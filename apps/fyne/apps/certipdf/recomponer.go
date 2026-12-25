// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Dividir en varios ficheros y recomponer las hojas: el `DialogosDePaginas.tsx` de la web.
// Todo sale en copias; el original no se toca.

// ---- Dividir ----

type trozo struct{ paginas, titulo string }

type dialogoDividir struct {
	dialogoDePaginas
	modos                 []string // los de rotulosDeDividir, en su orden; «capitulos», si los hay
	modo                  string
	cada, megas, escritos *ui.Entrada
	capitulos             []tramo
	van, de               int // cuál se está guardando, y de cuántos; 0 si ninguno
	fallidos              []string

	// Por tamaño y por las páginas en blanco, los trozos los dice el motor.
	pedida      string // lo último que se le ha preguntado
	propuesta   *motor.DivisionPropuesta
	sinDivision string // por qué no ha podido decirlo
	reloj       *time.Timer
}

const (
	// unMega es un megabyte, como los cuenta ui.FormatBytes.
	unMega = 1 << 20
	// minimoPorFichero: por debajo no cabe ni una página vacía.
	minimoPorFichero = 0.01
	// esperaDeLaDivision es lo que se espera a que se acabe de escribir el tamaño.
	esperaDeLaDivision = 600 * time.Millisecond
)

var rotulosDeDividir = map[string]string{
	"cada": "pdf.split.every", "tamano": "pdf.split.size", "blancas": "pdf.split.blank",
	"capitulos": "pdf.split.chapters", "escritos": "pdf.split.ranges",
}

func nuevoDialogoDividir(a *dialogoAbierto) *dialogoDividir {
	c := a.p.Contenido
	d := &dialogoDividir{
		dialogoDePaginas: dialogoDePaginas{a: a}, modos: []string{"cada", "tamano", "blancas", "escritos"}, modo: "cada",
		cada: entradaDialogo("", 0), megas: entradaDialogo("", 0), escritos: entradaDialogo("1-3, 4-10, 11", 0),
		capitulos: tramosDelIndice(c.Indice, c.Total),
	}
	if len(d.capitulos) > 1 {
		d.modos, d.modo = slices.Insert(d.modos, 3, "capitulos"), "capitulos"
	}
	d.cada.Rotulo, d.megas.Rotulo, d.escritos.Rotulo = a.t("pdf.split.pagesPerFile"), a.t("pdf.split.maxSize"), a.t("pdf.dialog.organizar.pages")
	d.cada.PonerTexto("10")
	d.megas.PonerTexto("10")
	for _, e := range []*ui.Entrada{d.cada, d.megas, d.escritos} {
		e.AlCambiar(func(string) { d.preguntar(); a.rehacer() })
	}
	return d
}

func (d *dialogoDividir) loDiceElMotor() bool { return d.modo == "tamano" || d.modo == "blancas" }

// maximo son los bytes escritos; 0 si no puede ser.
func (d *dialogoDividir) maximo() int {
	n := numeroEscrito(d.megas.Texto())
	if n < minimoPorFichero || n > 1<<20 {
		return 0
	}
	return int(n*unMega + 0.5)
}

// preguntar le pide al motor los trozos, si no son los que ya ha dicho.
func (d *dialogoDividir) preguntar() {
	que, espera := motor.DivisionPedida{Por: d.modo, Maximo: d.maximo()}, esperaDeLaDivision
	pedida := ""
	if d.modo == "blancas" {
		que.Maximo, espera = 0, 0
	}
	if d.modo == "blancas" || d.modo == "tamano" && que.Maximo > 0 {
		b, _ := json.Marshal(que)
		pedida = string(b)
	}
	if pedida == d.pedida {
		return
	}
	if d.reloj != nil {
		d.reloj.Stop()
	}
	d.pedida, d.propuesta, d.sinDivision = pedida, nil, ""
	if pedida == "" {
		return
	}
	p, doc := d.a.p, d.a.p.doc
	d.reloj = time.AfterFunc(espera, func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var hay motor.DivisionPropuesta
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "proponer-division", "division": pedida}, &hay)
		fyne.Do(func() {
			defer p.avisarRed()
			if !d.a.abierto() || d.pedida != pedida {
				return
			}
			if err != nil {
				d.sinDivision = p.mensajeDeError(err, "pdf.error.open")
			} else {
				d.propuesta = &hay
			}
			d.a.rehacer()
		})
	})
}

// noVale dice por qué no sirve lo que ha propuesto el motor; vacío si sirve.
func (d *dialogoDividir) noVale() string {
	switch {
	case d.propuesta == nil:
		return ""
	case d.propuesta.HayMas:
		return d.a.p.tv("pdf.split.tooMany", i18n.Vars{"max": topeDeTrozos})
	case d.modo == "blancas" && len(d.propuesta.Blancas) == 0:
		return d.a.t("pdf.split.noBlank")
	}
	return ""
}

// aparte es lo que hay que saber de lo propuesto: lo que no cabe y lo que se queda fuera.
func (d *dialogoDividir) aparte(ancho float32) []fyne.CanvasObject {
	if d.propuesta == nil || !d.loDiceElMotor() {
		return nil
	}
	var out []fyne.CanvasObject
	var grandes []string
	for _, x := range d.propuesta.Partes {
		if d.modo == "tamano" && x.Bytes > d.maximo() {
			grandes = append(grandes, rango(x.Desde+1, x.Hasta+1))
		}
	}
	if len(grandes) > 0 {
		out = append(out, avisoDeColor(d.a.p.tv("pdf.split.over", i18n.Vars{"pages": strings.Join(grandes, ", ")}), "warning-text", "warning-bg", ancho))
	}
	if len(d.propuesta.Blancas) > 0 {
		blancas := make([]int, len(d.propuesta.Blancas))
		for i, n := range d.propuesta.Blancas {
			blancas[i] = n + 1
		}
		out = append(out, textoDeDialogo(d.a.p.tv("pdf.split.skipped", i18n.Vars{"pages": strings.ReplaceAll(comoRangos(blancas), ",", ", ")}), ancho))
	}
	return out
}

// trozos son los ficheros que saldrían; ninguno si no puede ser.
func (d *dialogoDividir) trozos() []trozo {
	total := d.a.p.Contenido.Total
	var out []trozo
	var paginas []string
	switch d.modo {
	case "capitulos":
		if len(d.capitulos) > topeDeTrozos {
			return nil
		}
		for _, c := range d.capitulos {
			out = append(out, trozo{c.rango, c.titulo})
		}
		return out
	case "escritos":
		paginas = trozosEscritos(d.escritos.Texto(), total)
	case "tamano", "blancas":
		if d.propuesta != nil && d.noVale() == "" {
			for _, x := range d.propuesta.Partes {
				paginas = append(paginas, rango(x.Desde+1, x.Hasta+1))
			}
		}
	default:
		n, _ := strconv.Atoi(strings.TrimSpace(d.cada.Texto()))
		paginas = trozosCada(n, total)
	}
	for _, x := range paginas {
		out = append(out, trozo{x, d.a.t("pdf.suffix.part")})
	}
	return out
}

func (d *dialogoDividir) vista(ancho float32) fyne.CanvasObject {
	a, p := d.a, d.a.p
	rotulos := make([]string, len(d.modos))
	for i, m := range d.modos {
		rotulos[i] = a.t(rotulosDeDividir[m])
	}
	como := selectorDialogo(rotulos, slices.Index(d.modos, d.modo), ancho, func(i int) {
		d.modo = d.modos[i]
		d.preguntar()
		a.rehacer()
	})
	como.Rotulo = a.t("pdf.split.how")
	partes := []fyne.CanvasObject{etiquetado(como.Rotulo, ancho, como)}
	switch d.modo {
	case "cada":
		d.cada.Ancho = ancho
		partes = append(partes, etiquetado(d.cada.Rotulo, ancho, d.cada))
	case "tamano":
		d.megas.Ancho = ancho
		partes = append(partes, etiquetado(d.megas.Rotulo, ancho, d.megas))
	case "escritos":
		d.escritos.Ancho = ancho
		partes = append(partes, etiquetado(d.escritos.Rotulo, ancho, d.escritos, notaDialogo(a.t("pdf.split.rangesHint"), ancho)))
	}
	trozos := d.trozos()
	cuenta := p.tv("pdf.split.count", i18n.Vars{"n": len(trozos)})
	switch {
	case d.van > 0:
		cuenta = p.tv("pdf.split.progress", i18n.Vars{"n": d.van, "total": d.de})
	case len(trozos) == 0 && d.loDiceElMotor():
		if cuenta = d.noVale(); cuenta == "" && d.pedida != "" && d.propuesta == nil && d.sinDivision == "" {
			cuenta = a.t("pdf.working")
		}
	case len(trozos) == 0 && d.modo == "escritos" && strings.TrimSpace(d.escritos.Texto()) == "":
		cuenta = ""
	case len(trozos) == 0:
		cuenta = p.tv("pdf.split.invalid", i18n.Vars{"total": p.Contenido.Total, "max": topeDeTrozos})
	}
	a.fallo = ""
	if d.loDiceElMotor() {
		a.fallo = d.sinDivision
	}
	if len(d.fallidos) > 0 && d.van == 0 {
		a.fallo = p.tv("pdf.split.failed", i18n.Vars{"pages": strings.Join(d.fallidos, " · ")})
	}
	d.pie(a.t("pdf.apply"), d.van > 0 || len(trozos) == 0, d.dividir)
	partes = append(append(partes, textoDeDialogo(cuenta, ancho)), d.aparte(ancho)...)
	return d.montar(append(partes, notaDialogo(a.t("pdf.dialog.copyNote"), ancho))...)
}

// dividir guarda un fichero por trozo, uno detrás de otro. Si está firmado se pregunta una
// vez para todos, y no una por trozo.
func (d *dialogoDividir) dividir() {
	p, trozos := d.a.p, d.trozos()
	if len(trozos) == 0 || d.van > 0 {
		return
	}
	d.fallidos = nil
	if len(p.Contenido.Firmas) == 0 {
		d.guardar(trozos, 0, false)
		return
	}
	p.confirmar(p.t("pdf.signatures.invalidate.confirm"), p.t("pdf.signatures.invalidate.apply"), func() {
		d.guardar(trozos, 0, true)
	})
}

func (d *dialogoDividir) guardar(trozos []trozo, i int, firmado bool) {
	a, p := d.a, d.a.p
	if i == len(trozos) || !a.abierto() { // cerrar el diálogo es parar: lo ya guardado se queda
		d.acabar(i)
		return
	}
	d.van, d.de = i+1, len(trozos)
	t := trozos[i]
	campos := map[string]string{"op": "extraer", "paginas": t.paginas}
	if firmado {
		campos["invalidar_firmas"] = "1"
	}
	p.Aplicar(api.PDFCambio{Op: "paginas", Campos: campos, Sufijo: sufijoDeTrozo(i+1, len(trozos), t.titulo)}, "", func(bien bool) {
		if !bien {
			d.fallidos = append(d.fallidos, t.paginas)
		}
		d.guardar(trozos, i+1, firmado)
	})
	a.rehacer()
}

// acabar resume: cada trozo pone su aviso y solo se vería el último.
func (d *dialogoDividir) acabar(hechos int) {
	p := d.a.p
	d.van = 0
	p.Error, p.Aviso, p.Copia = "", "", ""
	if n := hechos - len(d.fallidos); n > 0 {
		p.Aviso = p.tv("pdf.split.done", i18n.Vars{"n": n})
	}
	switch {
	case !d.a.abierto():
	case len(d.fallidos) == 0:
		d.a.cerrar()
	default:
		d.a.rehacer()
	}
	p.Recomponer()
}

// ---- Recomponer ----

// recomposicion es lo que se puede hacer con las hojas.
type recomposicion struct{ op, rotulo, nota, sufijo string }

// trozosPorLado es en cuántas columnas, y en cuántas filas, se puede partir una página.
const trozosPorLado = 10

var recomposiciones = []recomposicion{
	{"intercalar", "pdf.recompose.interleave", "pdf.recompose.interleave.note", "pdf.suffix.interleaved"},
	{"partir", "pdf.recompose.split", "pdf.recompose.split.note", "pdf.suffix.halved"},
	{"cuadricula", "pdf.recompose.grid", "pdf.recompose.grid.note", "pdf.suffix.halved"},
	{"varias", "pdf.recompose.sheets", "", "pdf.suffix.sheets"},
	{"folleto", "pdf.recompose.booklet", "pdf.recompose.booklet.note", "pdf.suffix.booklet"},
	{motor.PagePoster, "pdf.recompose.poster", "pdf.recompose.poster.note", "pdf.suffix.poster"},
}

type dialogoRecomponer struct {
	dialogoDePaginas
	cual              int
	ruta              *ui.Entrada
	invertir, derecha bool
	corte, porHoja    int
	columnas, filas   *ui.Entrada
	paginas           *campoDePaginas
	poster            *opcionesDePoster
	que               queSeImprime
}

func nuevoDialogoRecomponer(a *dialogoAbierto) *dialogoRecomponer {
	d := &dialogoRecomponer{
		dialogoDePaginas: dialogoDePaginas{a: a}, corte: 50, porHoja: paginasPorHoja[0],
		ruta: entradaDialogo("/Documentos/reversos.pdf", 0), paginas: nuevoCampoDePaginas(a.p.Contenido.Total, a.rehacer),
		poster: nuevasOpcionesDePoster(a), columnas: entradaDialogo("", 0), filas: entradaDialogo("", 0),
	}
	d.ruta.Rotulo, d.columnas.Rotulo, d.filas.Rotulo = a.t("pdf.recompose.backs"), a.t("pdf.recompose.columns"), a.t("pdf.recompose.rows")
	for _, e := range []*ui.Entrada{d.columnas, d.filas} {
		e.PonerTexto("2")
		e.AlCambiar(func(string) { a.rehacer() })
	}
	return d
}

func (d *dialogoRecomponer) op() string { return recomposiciones[d.cual].op }

// sinApaisadas dice que partir no tendría nada que partir. De las que no se enseñan (un
// documento larguísimo) no se sabe: decide el motor.
func (d *dialogoRecomponer) sinApaisadas() bool {
	c := d.a.p.Contenido
	return d.op() == "partir" && d.paginas.texto() == "" && c.Total == len(c.Paginas) &&
		!slices.ContainsFunc(c.Paginas, func(p Pagina) bool { return p.Ancho > p.Alto })
}

// sinCuadricula dice que con esas columnas y filas no se parte nada, o son demasiadas.
func (d *dialogoRecomponer) sinCuadricula() bool {
	columnas, _ := strconv.Atoi(strings.TrimSpace(d.columnas.Texto()))
	filas, _ := strconv.Atoi(strings.TrimSpace(d.filas.Texto()))
	return d.op() == "cuadricula" && (min(columnas, filas) < 1 || max(columnas, filas) > trozosPorLado || columnas*filas < 2)
}

func (d *dialogoRecomponer) vista(ancho float32) fyne.CanvasObject {
	a, p, que := d.a, d.a.p, recomposiciones[d.cual]
	rotulos := make([]string, len(recomposiciones))
	for i, r := range recomposiciones {
		rotulos[i] = a.t(r.rotulo)
	}
	elegir := selectorDialogo(rotulos, d.cual, ancho, func(i int) { d.cual = i; a.rehacer() })
	elegir.Rotulo = a.t("pdf.recompose.what")
	partes := []fyne.CanvasObject{etiquetado(elegir.Rotulo, ancho, elegir)}
	if que.nota != "" {
		partes = append(partes, textoDeDialogo(a.t(que.nota), ancho))
	}
	vacio, bien, nada := "", true, d.sinApaisadas() || d.sinCuadricula()
	switch que.op {
	case "intercalar":
		d.ruta.Ancho = ancho
		partes = append(partes, etiquetado(d.ruta.Rotulo, ancho, d.ruta),
			casillaDeDialogo(a.t("pdf.recompose.reverse"), d.invertir, ancho, func(v bool) { d.invertir = v }))
	case "partir":
		partes = append(partes, d.dondeSeCorta(ancho),
			casillaDeDialogo(a.t("pdf.recompose.rightFirst"), d.derecha, ancho, func(v bool) { d.derecha = v }))
		vacio = a.t("pdf.recompose.split.pages")
		if nada {
			vacio = a.t("pdf.recompose.split.none")
		}
	case "cuadricula":
		medio := (ancho - tema.Espacio(3)) / 2
		d.columnas.Ancho, d.filas.Ancho = medio, medio
		partes = append(partes, container.New(ui.Fila{Hueco: tema.Espacio(3)},
			etiquetado(d.columnas.Rotulo, medio, d.columnas), etiquetado(d.filas.Rotulo, medio, d.filas)),
			casillaDeDialogo(a.t("pdf.recompose.fromRight"), d.derecha, ancho, func(v bool) { d.derecha = v }))
	case "varias":
		cuantas := make([]string, len(paginasPorHoja))
		for i, n := range paginasPorHoja {
			cuantas[i] = strconv.Itoa(n)
		}
		s := selectorDialogo(cuantas, slices.Index(paginasPorHoja, d.porHoja), ancho, func(i int) { d.porHoja = paginasPorHoja[i] })
		s.Rotulo = a.t("pdf.recompose.perSheet")
		partes = append(partes, etiquetado(s.Rotulo, ancho, s))
	case motor.PagePoster:
		partes = append(partes, d.poster.vista(a, d.paginas.elegidas(), ancho)...)
	}
	if que.op != "intercalar" {
		_, bien = d.paginas.cuantas()
		partes = append(partes, d.paginas.vista(p.tv, vacio, ancho))
	}
	if que.op == "varias" || que.op == "folleto" || que.op == motor.PagePoster {
		// Se pierde algo del documento: se dice antes, siempre.
		partes = append(partes, d.que.vista(a, ancho), avisoDeColor(a.t("pdf.recompose.flattens"), "warning-text", "warning-bg", ancho))
	}
	d.pie(a.t("pdf.apply"), nada || !bien, d.recomponer)
	return d.montar(append(partes, notaDialogo(a.t("pdf.dialog.copyNote"), ancho))...)
}

// dondeSeCorta es el deslizador, con su rótulo al día sin rehacer el diálogo: rehacerlo
// soltaría el arrastre.
func (d *dialogoRecomponer) dondeSeCorta(ancho float32) fyne.CanvasObject {
	p := d.a.p
	texto := func() string { return p.tv("pdf.recompose.cut", i18n.Vars{"n": d.corte}) }
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	rotulo := ui.NuevoParrafo(texto(), tema.TextoXS, ui.Normal, "text-muted", v).A(ancho)
	var s *ui.Deslizador
	s = ui.NuevoDeslizador(10, 90, float64(d.corte), func(x float64) {
		d.corte = int(x + 0.5)
		rotulo.Texto, s.TextoValor = texto(), strconv.Itoa(d.corte)+" %"
		rotulo.Refresh()
	}).Con(texto())
	s.Paso, s.TextoValor = 1, strconv.Itoa(d.corte)+" %"
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, rotulo, s)
}

func (d *dialogoRecomponer) recomponer() {
	if d.op() == "intercalar" && !d.ruta.Requerida() || d.op() == motor.PagePoster && !d.poster.vale() {
		return
	}
	d.a.aplicar(d.cambio())
}

// cambio es lo que se manda.
func (d *dialogoRecomponer) cambio() api.PDFCambio {
	que := recomposiciones[d.cual]
	c := api.PDFCambio{Op: "paginas", Campos: map[string]string{"op": que.op}, Sufijo: d.a.t(que.sufijo)}
	si := func(campo string, v bool) {
		if v {
			c.Campos[campo] = "1"
		}
	}
	switch que.op {
	case "intercalar":
		si("invertir", d.invertir)
		c.Rutas = []string{strings.TrimSpace(d.ruta.Texto())}
		return c
	case "partir":
		c.Campos["corte"] = strconv.Itoa(d.corte)
		si("derecha", d.derecha)
	case "cuadricula":
		c.Campos["op"] = "partir"
		c.Campos["columnas"], c.Campos["filas"] = strings.TrimSpace(d.columnas.Texto()), strings.TrimSpace(d.filas.Texto())
		si("derecha", d.derecha)
	case "varias":
		c.Campos["porhoja"] = strconv.Itoa(d.porHoja)
		d.que.en(c.Campos)
	case "folleto":
		c.Campos["op"] = "varias"
		si("folleto", true)
		d.que.en(c.Campos)
	case motor.PagePoster:
		d.poster.en(c.Campos, d.a.p)
		d.que.en(c.Campos)
	}
	c.Campos = d.paginas.en(c.Campos)
	return c
}
