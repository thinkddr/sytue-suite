// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LOS DATOS DE UNA TABLA del editor: ordenarla por la columna del cursor, ponerle una fila de
// totales, copiarla como CSV y pegar CSV como tabla. El cálculo está en tabla_datos.go; aquí,
// lo que cambia en el documento. En la web, `components/tabla-notas.ts`.
//
// Con celdas combinadas no hay columnas que ordenar ni sumar: el menú lo dice y no lo ofrece.
// Los totales son texto, no una fórmula: se ven igual exportados, en la web y sin la app. La
// fila se reconoce por su fondo gris para no ordenarla con las demás y sustituirla al volver a
// sumar.

// fondoDeTotal es el fondo de la fila de totales, que es también cómo se la reconoce.
const fondoDeTotal = "gris"

// textoDeCelda es lo escrito en una celda, en una línea.
func textoDeCelda(bs []Bloque) string {
	partes := make([]string, len(bs))
	for i, b := range bs {
		partes[i] = b.Texto()
	}
	return unBlanco(strings.ReplaceAll(strings.Join(partes, " "), string(Objeto), ""))
}

// combinada dice si la tabla tiene alguna celda que ocupe más de una.
func combinada(t *Tabla) bool {
	return slices.ContainsFunc(t.Filas, func(f FilaTabla) bool {
		return slices.ContainsFunc(f.Celdas, func(c CeldaTabla) bool {
			return tramo(c, "colspan") > 1 || tramo(c, "rowspan") > 1
		})
	})
}

// datosTabla es una tabla abierta para ordenarla o sumarla.
type datosTabla struct {
	t      *Tabla
	desde  int // sus bloques en el documento: [desde, hasta)
	hasta  int
	celdas [][][]Bloque
	textos [][]string
	// Las filas de datos son [cabeza, fin); detrás puede ir la de totales.
	cabeza, fin int
}

// datosDeTabla abre la tabla del bloque `b`; falso si no está en una (unas columnas no lo son).
func (d *Documento) datosDeTabla(b int) (datosTabla, bool) {
	if b < 0 || b >= len(d.Bloques) || !d.Bloques[b].Celda.EnTabla() || d.Bloques[b].Celda.Tabla.EsColumnas() {
		return datosTabla{}, false
	}
	x := datosTabla{t: d.Bloques[b].Celda.Tabla}
	x.desde, x.hasta = d.rangoTabla(b)
	x.celdas = d.desplegar(x.desde, x.hasta)
	x.textos = make([][]string, len(x.celdas))
	for f, fila := range x.celdas {
		for _, bs := range fila {
			x.textos[f] = append(x.textos[f], textoDeCelda(bs))
		}
	}
	for x.cabeza < len(x.t.Filas) && x.t.Filas[x.cabeza].Seccion == "thead" {
		x.cabeza++
	}
	x.fin = len(x.t.Filas)
	if x.fin-x.cabeza > 1 && x.esDeTotales(x.fin-1) {
		x.fin--
	}
	return x, true
}

func (x datosTabla) esDeTotales(f int) bool {
	celdas := x.t.Filas[f].Celdas
	return len(celdas) > 0 &&
		!slices.ContainsFunc(celdas, func(c CeldaTabla) bool { return fondoDe(c) != fondoDeTotal }) &&
		!slices.ContainsFunc(x.textos[f][1:], func(s string) bool { return s != "" && !strings.ContainsFunc(s, unicode.IsDigit) })
}

// rehacer pone la tabla con esas filas en el sitio de la que había y devuelve el cursor en la
// celda en que estaba, que puede haberse movido.
func (d *Documento) rehacer(x datosTabla, filas []FilaTabla, celdas [][][]Bloque, p Pos) Pos {
	en := d.Bloques[p.B].Celda
	k := p.B
	for k > x.desde && d.Bloques[k-1].Celda == en {
		k--
	}
	marca := primerBloque(x.celdas[en.Fila][en.Col])
	nuevos := aplanar(&Tabla{Atributos: x.t.Atributos, Filas: filas}, celdas)
	d.Bloques = slices.Concat(d.Bloques[:x.desde], nuevos, d.Bloques[x.hasta:])
	if f, c, esta := buscarCelda(celdas, marca); esta {
		for b := x.desde; b < x.desde+len(nuevos); b++ {
			if d.Bloques[b].Celda.Fila == f && d.Bloques[b].Celda.Col == c {
				return Pos{b + p.B - k, p.O}
			}
		}
	}
	return Pos{x.desde, 0}
}

// OrdenarTabla ordena las filas por la columna del cursor. La cabecera y los totales no se
// mueven.
func (d *Documento) OrdenarTabla(p Pos, desc bool, decimal string, comparar func(a, b string) int) Pos {
	x, ok := d.datosDeTabla(p.B)
	if !ok || combinada(x.t) || x.fin-x.cabeza < 2 {
		return p
	}
	col := d.Bloques[p.B].Celda.Col
	textos := make([]string, 0, x.fin-x.cabeza)
	for f := x.cabeza; f < x.fin; f++ {
		texto := ""
		if col < len(x.textos[f]) {
			texto = x.textos[f][col]
		}
		textos = append(textos, texto)
	}
	filas, celdas := slices.Clone(x.t.Filas), slices.Clone(x.celdas)
	for k, i := range ordenDeFilas(textos, desc, decimal, comparar) {
		f, sitio := x.t.Filas[x.cabeza+i], x.t.Filas[x.cabeza+k]
		// La sección es del sitio y no de la fila: quien pasa a ser la primera abre el `<tbody>`.
		f.Seccion, f.Nueva, f.AtributosSeccion = sitio.Seccion, sitio.Nueva, sitio.AtributosSeccion
		filas[x.cabeza+k], celdas[x.cabeza+k] = f, x.celdas[x.cabeza+i]
	}
	return d.rehacer(x, filas, celdas, p)
}

// totales son los de cada columna; falso si no hay nada que sumar.
func (x datosTabla) totales(op, rotulo, decimal string) ([]string, bool) {
	if combinada(x.t) {
		return nil, false
	}
	return filaDeTotales(x.textos[x.cabeza:x.fin], op, rotulo, decimal)
}

// PonerTotales pone la fila de totales de la tabla del cursor, o sustituye la que tenga.
func (d *Documento) PonerTotales(p Pos, op, rotulo, decimal string) Pos {
	x, ok := d.datosDeTabla(p.B)
	if !ok {
		return p
	}
	valores, ok := x.totales(op, rotulo, decimal)
	if !ok {
		return p
	}
	conCabecera := cabeceraDeColumna(x.t)
	modelo := x.fin - 1
	fila := FilaTabla{Seccion: "tbody", Nueva: x.t.Filas[modelo].Seccion != "tbody"}
	var bs [][]Bloque
	for k, valor := range valores {
		c := CeldaTabla{Atributos: []html.Attribute{{Key: "data-fondo", Val: fondoDeTotal}}}
		if k == 0 && conCabecera {
			c.Cabecera, c.Atributos = true, append(c.Atributos, html.Attribute{Key: "scope", Val: "row"})
		}
		b := Bloque{Tipo: Parrafo}
		if k < len(x.celdas[modelo]) {
			if lado := propiedad(attr(x.t.Filas[modelo].Celdas[k].Atributos, "style"), "text-align"); lado != "" {
				c.Atributos = append(c.Atributos, html.Attribute{Key: "style", Val: "text-align: " + lado})
			}
			// Aquí la alineación de una celda es la de su párrafo (`alinear` en una tabla).
			if de := x.celdas[modelo][k]; len(de) > 0 && de[0].Alineacion != "" {
				b.Alineacion, b.Etiqueta = de[0].Alineacion, "p"
			}
		}
		if valor != "" {
			b.Tramos = []Tramo{{Texto: valor, Marcas: []string{"b"}}}
		}
		fila.Celdas = append(fila.Celdas, c)
		bs = append(bs, []Bloque{b})
	}
	return d.rehacer(x, append(slices.Clone(x.t.Filas[:x.fin]), fila), append(slices.Clone(x.celdas[:x.fin]), bs), p)
}

// textosDeTabla son las celdas como texto, en su sitio de la rejilla: lo que tapa una
// combinada va vacío.
func (x datosTabla) textosDeTabla() [][]string {
	r := rejillaDe(x.t)
	out := make([][]string, len(x.t.Filas))
	for f := range out {
		out[f] = make([]string, r.ancho)
	}
	for _, e := range r.celdas {
		out[e.fila][e.col] = x.textos[e.fila][e.celda]
	}
	return out
}

// InsertarTablaDeTexto mete en el cursor una tabla con esas celdas y detrás un párrafo vacío,
// con el cursor en él (como `InsertarTabla`).
func (d *Documento) InsertarTablaDeTexto(p Pos, filas [][]string) Pos {
	t := &Tabla{}
	celdas := make([][][]Bloque, len(filas))
	for f, fila := range filas {
		ft := FilaTabla{Seccion: "tbody", Nueva: f == 0}
		for _, texto := range fila {
			b := Bloque{Tipo: Parrafo}
			for i, linea := range strings.Split(texto, "\n") {
				if i > 0 {
					b.Tramos = append(b.Tramos, Tramo{Salto: true})
				}
				if linea != "" {
					b.Tramos = append(b.Tramos, Tramo{Texto: linea})
				}
			}
			ft.Celdas = append(ft.Celdas, CeldaTabla{})
			celdas[f] = append(celdas[f], []Bloque{b})
		}
		t.Filas = append(t.Filas, ft)
	}
	nuevos := aplanar(t, celdas)
	return Pos{d.ponerConParrafo(p, nuevos) + len(nuevos), 0}
}

// ---- En el editor ----

// rotulosDeTotal son las tres operaciones, con lo que dicen el menú y la fila.
var rotulosDeTotal = []struct{ op, clave string }{
	{opSuma, "editor.totalSum"}, {opMedia, "editor.totalAverage"}, {opRecuento, "editor.totalCount"},
}

func (e *EditorNota) decimal() string {
	_, d := i18n.Separadores(e.tr.Locale())
	return d
}

// ordenarTabla y ponerTotales son las órdenes del menú «Datos de la tabla», cada una un paso
// de deshacer.
func (e *EditorNota) ordenarTabla(desc bool) {
	e.hacer(func() {
		e.cur = e.doc.OrdenarTabla(e.cur, desc, e.decimal(), comparadorDe(e.tr.Locale()))
		e.ancla = e.cur
	})
}

func (e *EditorNota) ponerTotales(op, clave string) {
	e.hacer(func() {
		e.cur = e.doc.PonerTotales(e.cur, op, e.tr.T(clave, nil), e.decimal())
		e.ancla = e.cur
	})
}

// copiarCSV lleva la tabla del cursor al portapapeles y lo dice (`AlCopiar`).
func (e *EditorNota) copiarCSV() {
	x, ok := e.doc.datosDeTabla(e.cur.B)
	if !ok {
		return
	}
	texto := csvDe(x.textosDeTabla())
	if e.AlCopiar != nil {
		e.AlCopiar(texto, "editor.csvCopied")
		return
	}
	ui.Copiar(fyne.CurrentApp().Clipboard(), texto)
}

// menuDatosTabla es «Datos de la tabla»: ordenar por la columna del cursor, los totales y
// copiar como CSV (`OpcionesDeDatos` de BarraDeBloque.tsx).
func (e *EditorNota) menuDatosTabla(disparador fyne.CanvasObject) {
	x, ok := e.doc.datosDeTabla(e.cur.B)
	if !ok {
		return
	}
	t := func(k string) string { return e.tr.T(k, nil) }
	juntas := combinada(x.t)
	_, hayNumeros := x.totales(opSuma, "", e.decimal())
	opciones := []*opcionMenu{
		{rotulo: t("editor.sortAsc"), inerte: juntas, hacer: func() { e.ordenarTabla(false) }},
		{rotulo: t("editor.sortDesc"), inerte: juntas, hacer: func() { e.ordenarTabla(true) }},
		nil,
	}
	for _, r := range rotulosDeTotal {
		// Contar vale para cualquier columna; sumar, solo si alguna es de números.
		inerte := juntas || r.op != opRecuento && !hayNumeros
		opciones = append(opciones, &opcionMenu{rotulo: t(r.clave), inerte: inerte, hacer: func() { e.ponerTotales(r.op, r.clave) }})
	}
	if juntas {
		opciones = append(opciones, &opcionMenu{rotulo: t("editor.tableMerged"), inerte: true, hacer: func() {}})
	}
	opciones = append(opciones, nil, &opcionMenu{rotulo: t("editor.copyCsv"), hacer: e.copiarCSV})
	e.mostrarMenu(disparador, t("editor.tableData"), opciones)
}
