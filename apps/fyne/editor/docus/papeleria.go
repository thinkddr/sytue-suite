// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
)

// «SOBRES Y ETIQUETAS» (`PapeleriaDialog.tsx` y `ponerPieza` de `canvas/combinacion.ts`): hace del
// documento un sobre, con su remite y su destinatario, o una hoja de etiquetas, de las medidas que se
// ofrecen o de otras. En un documento que ya lo es, lo cambia: el texto que no se toque conserva su
// formato. Los campos del origen de datos se ponen con su nombre entre «»; combinar hace luego uno por
// registro.

// ---- en el folio ----

// tieneContenido dice si hay en el documento algo que se perdería al sustituirlo.
func (f *Folio) tieneContenido() bool {
	return f.doc.MarcaAguaDe() != nil || slices.ContainsFunc(f.bloques, func(b rico.Bloque) bool {
		return b.Celda != nil || b.Tipo == rico.Regla || b.Tipo == rico.Figura || strings.TrimSpace(b.Texto()) != ""
	})
}

// ordenPieza es el valor de [editor.SobresEtiquetas]: las medidas y el HTML de cada celda.
type ordenPieza struct {
	Pieza  string   `json:"pieza"`
	Celdas []string `json:"celdas"`
}

// ponerPieza hace del documento esa pieza, en un paso de deshacer. No con una sección que solo cambian
// otros, y entonces lo dice.
func (f *Folio) ponerPieza(valor string) {
	var o ordenPieza
	if json.Unmarshal([]byte(valor), &o) != nil {
		return
	}
	p, ok := papeleria.Leer(o.Pieza)
	if !ok || !rico.Parse(p.Tabla(o.Celdas)).Editable() {
		return
	}
	if slices.ContainsFunc(f.doc.Protegidas(), f.esAjena) {
		if f.AvisarAjena != nil {
			f.AvisarAjena()
		}
		return
	}
	f.antesDeCambiar(false)
	f.doc.PonerPieza(p, o.Celdas)
	f.cur, f.anc = punto{}, punto{}
	f.PonerPagina(paginaDe(f.doc.PaginaDe(), f.pagina))
	f.reestructurado()
}

// botonSobres es el de la cinta.
func botonSobres(c *editor.Contexto, f *Folio) fyne.CanvasObject {
	b := editor.NuevoBotonCinta(iconos.EdSobre, c.Traducir("mail.envelopesLabels"), func() { abrirPieza(c, f) })
	b.Inerte = c.SoloLectura || !f.doc.Editable()
	return b
}

// ---- el cuadro ----

const (
	enSobre = iota
	enEtiquetas
)

// textoMaximo es el `maxLength` de sus dos cuadros de texto.
const textoMaximo = 2000

// Los campos de cada pieza a medida, en el orden en que se ven. Del sobre, los dos últimos (dónde va
// el destinatario) se ven siempre.
var camposDePieza = [2][]struct {
	clave string
	sinMM bool
}{
	{{clave: "slides.size.width"}, {clave: "slides.size.height"}, {clave: "drawing.prop.x"}, {clave: "drawing.prop.y"}},
	{
		{clave: "slides.size.width"},
		{clave: "slides.size.height"},
		{clave: "layout.columns", sinMM: true},
		{clave: "common.rows", sinMM: true},
		{clave: "mail.label.gapX"},
		{clave: "mail.label.gapY"},
		{clave: "mail.label.left"},
		{clave: "mail.label.top"},
		{clave: "mail.paper.width"},
		{clave: "mail.paper.height"},
	},
}

// valoresDePieza son los de sus campos, y piezaDeValores, la vuelta: false si algo no es un número o la
// pieza no cabe en su papel.
func valoresDePieza(p papeleria.Pieza) []float64 {
	if p.Sobre {
		return []float64{p.PapelAncho, p.PapelAlto, p.X, p.Y}
	}
	return []float64{p.Ancho, p.Alto, float64(p.Columnas), float64(p.Filas), p.HuecoX, p.HuecoY, p.Izquierda, p.Arriba, p.PapelAncho, p.PapelAlto}
}

func piezaDeValores(cual int, textos []string) (papeleria.Pieza, bool) {
	v := make([]float64, len(textos))
	for i, s := range textos {
		n, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
		if err != nil || camposDePieza[cual][i].sinMM && n != math.Trunc(n) {
			return papeleria.Pieza{}, false
		}
		v[i] = n
	}
	p := papeleria.Pieza{Sobre: true}
	if cual == enSobre {
		p.PapelAncho, p.PapelAlto, p.X, p.Y = v[0], v[1], v[2], v[3]
	} else {
		if max(v[2], v[3]) > math.MaxInt16 {
			return papeleria.Pieza{}, false
		}
		p = papeleria.Pieza{
			Ancho: v[0], Alto: v[1], Columnas: int(v[2]), Filas: int(v[3]), HuecoX: v[4], HuecoY: v[5],
			Izquierda: v[6], Arriba: v[7], PapelAncho: v[8], PapelAlto: v[9],
		}
	}
	return papeleria.Leer(p.String()) // con las decimales que se escriben
}

type dialogoPieza struct {
	c      *editor.Contexto
	f      *Folio
	antes  *rico.Pieza // la que hay al abrir, o nil
	campos []string    // los del origen de datos
	pieza  papeleria.Pieza
	vale   bool

	d       *ui.Dialogo
	tipo    *ui.Segmentado
	medida  [2]*ui.Selector
	numeros [2][]*ui.Entrada
	aviso   *fyne.Container
	zona    *fyne.Container // lo que cambia con el tipo y con la medida
	desde   *ui.Entrada     // en qué etiqueta de la hoja se empieza, desde 1
	hayEsa  bool
	remite  *ui.AreaTexto
	destino *ui.AreaTexto
	// recordar dice si el remite se queda para el próximo sobre.
	recordar *ui.Eleccion
	ultima   *ui.AreaTexto // en la que se ha escrito lo último: ahí van los campos
	campo    *ui.Selector
	guardar  *ui.Boton
	// Lo que decían al abrir.
	deQuien, aQuien string
}

func (x *dialogoPieza) tr(k string) string { return x.c.Traducir(k) }

func (x *dialogoPieza) numero(v float64) string {
	return strings.NewReplacer("\u00a0", "", "\u202f", "").Replace(i18n.FormatNumber(x.c.Loc, v))
}

// abrirPieza abre el cuadro: en un documento que ya es una pieza, para cambiarla.
func abrirPieza(c *editor.Contexto, f *Folio) *dialogoPieza {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(f)
	if lienzo == nil || c == nil || !f.editable() {
		return nil
	}
	x := &dialogoPieza{c: c, f: f, antes: f.doc.PiezaDe()}
	if o := f.doc.OrigenCombinacion(); o != nil {
		x.campos = o.Campos
	}
	accion := "action.insert"
	if x.antes != nil {
		accion = "pivot.refresh"
	}
	cuerpo := x.montar()
	x.guardar = ui.NuevoBoton(x.tr(accion), x.hacer)
	x.d = ui.NuevoDialogo(x.tr("mail.envelopesLabels"), cuerpo).
		Con(ui.DialogoLG, container.New(ui.PieAcciones{Hueco: tema.Espacio(2)},
			ui.NuevoBoton(x.tr("action.cancel"), func() { x.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD), x.guardar))
	x.d.RotuloCerrar = x.tr("ui.close")
	x.repasar()
	x.d.Mostrar(lienzo)
	return x
}

func (x *dialogoPieza) montar() fyne.CanvasObject {
	cual, gastadas := enSobre, 0
	piezas := [2]papeleria.Pieza{papeleria.SobreDe(papeleria.Sobres[0].Ancho, papeleria.Sobres[0].Alto), papeleria.Medidas[12]}
	if x.antes != nil {
		if !x.antes.Sobre {
			cual = enEtiquetas
		}
		piezas[cual] = x.antes.Pieza
		// El destinatario y el texto de la etiqueta son lo mismo: cambiar de una a otro no lo pierde.
		gastadas = x.antes.Gastadas
		x.aQuien = x.antes.Textos[gastadas]
		if x.antes.Sobre {
			x.deQuien, x.aQuien = x.antes.Textos[0], x.antes.Textos[1]
		}
	}
	x.desde = campoCuerpo("", strconv.Itoa(gastadas+1), func(string) { x.repasar() }, x.hacer).Con(ui.CampoMD)
	x.desde.Rotulo, x.hayEsa = x.tr("mail.label.start"), true
	x.tipo = ui.NuevoSegmentado(x.tr("mail.envelopesLabels"), []string{x.tr("mail.envelope"), x.tr("mail.labels")}, func(int) { x.pintar(); x.repasar() })
	x.tipo.Rejilla, x.tipo.Elegida = 2, cual

	mm := func(v float64) string { return i18n.FormatNumber(x.c.Loc, v) }
	nombres := [2][]string{make([]string, 0, len(papeleria.Sobres)+1), make([]string, 0, len(papeleria.Medidas)+1)}
	for _, s := range papeleria.Sobres {
		nombres[enSobre] = append(nombres[enSobre], strings.TrimSpace(s.Nombre+" "+mm(s.Ancho)+" × "+mm(s.Alto)+" mm"))
	}
	for _, m := range papeleria.Medidas {
		nombres[enEtiquetas] = append(nombres[enEtiquetas],
			x.c.Traducir("mail.label.perSheet", i18n.Vars{"w": mm(m.Ancho), "h": mm(m.Alto), "n": m.PorHoja()}))
	}
	for i, p := range piezas {
		x.medida[i] = ui.NuevoSelector(append(nombres[i], x.tr("pdf.tools.size.custom")), x.elegir)
		x.medida[i].Rotulo, x.medida[i].Elegida = x.tr("common.size"), opcionDe(p)
		for k, v := range valoresDePieza(p) {
			e := campoCuerpo("", x.numero(v), func(string) { x.repasar() }, x.hacer).Con(ui.CampoMD)
			e.Rotulo = x.tr(camposDePieza[i][k].clave)
			if !camposDePieza[i][k].sinMM {
				e.Rotulo += " (mm)"
			}
			x.numeros[i] = append(x.numeros[i], e)
		}
	}

	recordado := editor.Remite()
	x.recordar = ui.NuevaCasilla(x.tr("mail.sender.remember"), func(si bool) { x.recordar.Marcada = si; x.recordar.Refresh() })
	x.recordar.Marcada, x.recordar.Escalon = recordado != "", tema.TextoSM
	if x.antes != nil && x.antes.Sobre {
		recordado = x.deQuien
	}
	x.remite, x.destino = x.area(recordado), x.area(x.aQuien)
	x.remite.Rotulo, x.ultima = x.tr("mail.sender"), x.destino
	x.campo = ui.NuevoSelector(append([]string{x.tr("mail.mergeField.insert")}, x.campos...), x.meterCampo)
	x.campo.Rotulo = x.tr("mail.mergeField.insert")
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.aviso = container.New(ui.Columna{}, ui.NuevoParrafo(x.tr("mail.measures.invalid"), tema.TextoSM, ui.Normal, "danger-text", v))
	x.zona = container.New(ui.Columna{Hueco: tema.Espacio(4)})
	x.pintar()
	return container.New(ui.Columna{Hueco: tema.Espacio(4)}, x.tipo, x.zona)
}

func (x *dialogoPieza) area(texto string) *ui.AreaTexto {
	a := ui.NuevaAreaTexto("")
	a.PonerTextoAlFinal(texto)
	a.AlEnfocar = func(dentro bool) {
		if dentro {
			x.ultima = a
		}
	}
	a.AlCambiar(func(s string) {
		if r := []rune(s); len(r) > textoMaximo {
			a.PonerTextoAlFinal(string(r[:textoMaximo]))
		}
	})
	return a
}

// opcionDe es cuál de las de la lista es esa pieza; la última es «A medida».
func opcionDe(p papeleria.Pieza) int {
	if p.Sobre {
		for i, s := range papeleria.Sobres {
			if s.Ancho == p.PapelAncho && s.Alto == p.PapelAlto {
				return i
			}
		}
		return len(papeleria.Sobres)
	}
	if i := slices.Index(papeleria.Medidas, p); i >= 0 {
		return i
	}
	return len(papeleria.Medidas)
}

// elegir pone las medidas de la opción elegida.
func (x *dialogoPieza) elegir(i int) {
	cual := x.tipo.Elegida
	var p papeleria.Pieza
	switch {
	case cual == enSobre && i < len(papeleria.Sobres):
		p = papeleria.SobreDe(papeleria.Sobres[i].Ancho, papeleria.Sobres[i].Alto)
	case cual == enEtiquetas && i < len(papeleria.Medidas):
		p = papeleria.Medidas[i]
	default:
		x.pintar()
		x.repasar()
		return
	}
	for k, v := range valoresDePieza(p) {
		x.numeros[cual][k].PonerTexto(x.numero(v))
	}
	x.pintar()
	x.repasar()
}

// pintar monta los campos del tipo y de la medida elegidos.
func (x *dialogoPieza) pintar() {
	cual := x.tipo.Elegida
	deDosEnDos := func(es []*ui.Entrada) fyne.CanvasObject {
		col := container.New(ui.Columna{Hueco: tema.Espacio(3)})
		for par := range slices.Chunk(es, 2) {
			fila := container.New(repartoIgual{hueco: tema.Espacio(3)})
			for _, e := range par {
				fila.Add(ui.GrupoCampo(e.Rotulo, false, e, "", ""))
			}
			col.Add(fila)
		}
		return col
	}
	aMedida := x.medida[cual].Elegida == len(x.medida[cual].Opciones)-1
	objs := []fyne.CanvasObject{ui.GrupoCampo(x.tr("common.size"), false, x.medida[cual], "", "")}
	if cual == enSobre {
		if aMedida {
			objs = append(objs, deDosEnDos(x.numeros[cual][:2]))
		}
		objs = append(objs, ui.GrupoCampo(x.tr("mail.recipient.place"), false, deDosEnDos(x.numeros[cual][2:]), "", ""),
			x.aviso, ui.GrupoCampo(x.remite.Rotulo, false, x.remite, "", ""), x.recordar)
		x.destino.Rotulo = x.tr("mail.recipient")
		objs = append(objs, ui.GrupoCampo(x.destino.Rotulo, false, x.destino, x.tr("mail.envelope.hint"), ""))
	} else {
		if aMedida {
			objs = append(objs, deDosEnDos(x.numeros[cual]))
		}
		x.destino.Rotulo = x.tr("mail.label.content")
		x.ultima = x.destino
		malo := ""
		if !x.hayEsa {
			malo = x.c.Traducir("pdf.fields.invalid.range", i18n.Vars{"min": 1, "max": x.pieza.PorHoja()})
		}
		objs = append(objs, x.aviso, ui.GrupoCampo(x.desde.Rotulo, false, x.desde, x.tr("mail.label.start.hint"), malo),
			ui.GrupoCampo(x.destino.Rotulo, false, x.destino, x.tr("mail.labels.hint"), ""))
	}
	if len(x.campos) > 0 {
		objs = append(objs, x.campo)
	}
	x.zona.Objects = objs
	x.zona.Refresh()
}

// repasar lee lo escrito, dice si no cabe y si se puede guardar.
func (x *dialogoPieza) repasar() {
	cual := x.tipo.Elegida
	textos := make([]string, len(x.numeros[cual]))
	for i, e := range x.numeros[cual] {
		textos[i] = e.Texto()
	}
	x.pieza, x.vale = piezaDeValores(cual, textos)
	for _, e := range x.numeros[cual] {
		if e.Invalida == x.vale {
			e.Invalida = !x.vale
			e.Refresh()
		}
	}
	if x.aviso.Hidden != x.vale {
		x.aviso.Hidden = x.vale
		x.zona.Refresh()
	}
	// Con las medidas mal no se sabe cuántas caben: solo se dice lo de las medidas.
	hayEsa := cual == enSobre || !x.vale || x.empieza() > 0
	if hayEsa != x.hayEsa || !hayEsa { // y con otra medida caben otras
		x.hayEsa, x.desde.Invalida = hayEsa, !hayEsa
		x.desde.Refresh()
		x.pintar()
	}
	if x.guardar != nil {
		x.guardar.Inerte = !x.vale || !hayEsa
		x.guardar.Refresh()
	}
	if x.d != nil {
		x.d.Recolocar()
	}
}

// empieza es la etiqueta en la que se empieza, desde 1; 0 si en la hoja no la hay.
func (x *dialogoPieza) empieza() int {
	n, err := strconv.Atoi(strings.TrimSpace(x.desde.Texto()))
	if err != nil || n < 1 || n > x.pieza.PorHoja() {
		return 0
	}
	return n
}

// meterCampo pone la ficha de un campo donde estaba el cursor del último cuadro en el que se escribió.
func (x *dialogoPieza) meterCampo(i int) {
	if i > 0 && i <= len(x.campos) {
		x.ultima.Pegar("«" + x.campos[i-1] + "»")
		if c := fyne.CurrentApp().Driver().CanvasForObject(x.ultima); c != nil && !esMovil() {
			c.Focus(x.ultima)
		}
	}
	x.campo.Elegida = 0
	x.campo.Refresh()
}

// celdas es el HTML de cada una. Lo que no se ha tocado conserva el suyo.
func (x *dialogoPieza) celdas() []string {
	remite, destino := x.remite.Texto(), x.destino.Texto()
	lineas := func(s string) string { return papeleria.Lineas(s, x.campos) }
	// El destinatario, o la etiqueta, de lo que había.
	suyo := func() string {
		switch {
		case x.antes == nil || destino != x.aQuien:
			return lineas(destino)
		case x.antes.Sobre:
			return x.antes.HTML[1]
		default:
			return x.antes.HTML[x.antes.Gastadas]
		}
	}
	if x.pieza.Sobre {
		if x.antes == nil || !x.antes.Sobre {
			return []string{lineas(remite), suyo()}
		}
		// Varios sobres, de haber combinado: el remite es el de todos; el destinatario, el del primero.
		out := slices.Clone(x.antes.HTML)
		if remite != x.deQuien {
			for i := 0; i < len(out); i += 2 {
				out[i] = lineas(remite)
			}
		}
		out[1] = suyo()
		return out
	}
	gastadas := slices.Repeat([]string{""}, x.empieza()-1)
	// Unas etiquetas ya escritas de una en una se quedan como están si el texto no se toca.
	if x.antes != nil && !x.antes.Sobre && destino == x.aQuien &&
		slices.ContainsFunc(x.antes.Textos[x.antes.Gastadas:], func(s string) bool { return s != x.aQuien }) {
		fin := len(x.antes.HTML)
		for fin > x.antes.Gastadas && x.antes.EnBlanco(fin-1) {
			fin--
		}
		return slices.Concat(gastadas, x.antes.HTML[x.antes.Gastadas:fin])
	}
	return slices.Concat(gastadas, slices.Repeat([]string{suyo()}, x.pieza.PorHoja()-len(gastadas)))
}

// hacer pone la pieza. Lo que hubiera en el documento se sustituye, y antes se pregunta.
func (x *dialogoPieza) hacer() {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(x.f)
	if !x.vale || !x.hayEsa || lienzo == nil {
		return
	}
	if x.pieza.Sobre {
		remite := ""
		if x.recordar.Marcada {
			remite = x.remite.Texto()
		}
		editor.FijarRemite(remite)
	}
	valor, _ := json.Marshal(ordenPieza{x.pieza.String(), x.celdas()})
	x.d.Cerrar()
	poner := func() { x.c.Mandar(editor.SobresEtiquetas, string(valor)) }
	if x.antes != nil || !x.f.tieneContenido() {
		poner()
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(x.tr("mail.replace.confirm"), tema.TextoSM, ui.Normal, "text", v).A(320 - 2*tema.Espacio(6))
	var d *ui.Dialogo
	d = ui.Confirmacion(x.tr("mail.envelopesLabels"), x.tr("ui.cancel"), x.tr("merge.replaceDocument"), false, cuerpo,
		func() { d.Cerrar() }, func() { d.Cerrar(); poner() })
	d.Mostrar(lienzo)
}
