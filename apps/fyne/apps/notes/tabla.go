// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// LAS TABLAS DEL CUERPO de una nota, pintadas como las pinta la web. `.sytue-prose` no
// tiene reglas de tabla, así que lo que se ve allí es la tabla del navegador con el
// `preflight` (`border-collapse: collapse`):
//
//   - a todo el ancho de la nota y con las columnas a partes iguales (`w-full` y
//     `table-layout: fixed` de `.sytue-prose table`), lleve lo que lleve;
//   - `<th>` en negrita, sobre `bg-subtle` y a la izquierda (`text-left`), y cada celda
//     centrada en vertical en su caja;
//   - sin margen propio: el `mb-2` del párrafo de antes es lo único que la separa;
//   - `colspan` y `rowspan` ocupan sus ranuras, y el fondo, el color y la alineación de
//     la celda, la fila, la sección o la tabla se heredan en ese orden (el saneador
//     deja pasar los tres).
//
// Y dos estados, porque la web también los tiene. La tabla GUARDADA no lleva bordes ni
// relleno: el saneador del servicio los quita del `style` (medido: celdas de 19,9, justo
// la línea). La RECIÉN INSERTADA, mientras se escribe, sí: la barra la mete con
// `width: 100%` y cada celda con `border: 1px solid #d4d0c8; padding: 6px 8px`, y
// Chromium la pinta así hasta que se guarda y se vuelve a abrir. Aquí igual: se pinta lo
// que dice su `style`, sea cual sea.

// estiloCelda es lo que una celda pinta además de su texto.
type estiloCelda struct {
	fondo, tinta   string // colores CSS heredados; vacío, ninguno
	fuente, tamano string
	negrita        bool
	cursiva        bool
	alinear        string
	cabecera       bool
	borde          float32
	colorBorde     color.NRGBA
	relleno        [4]float32 // arriba, derecha, abajo, izquierda
	// fondoToken y bordeToken son el fondo y la rejilla que pone el tema (no el `style`):
	// el `data-fondo` de la celda, el `bg-subtle` de la cabecera y el pelo `border`.
	fondoToken string
	bordeToken bool
}

// Las medidas de una celda sin estilo propio: `px-2 py-1` con su pelo de `border`.
var (
	pxCeldaTabla = tema.Espacio(2)
	pyCeldaTabla = tema.Espacio(1)
)

// celdaPuesta es una celda ya colocada en la rejilla.
type celdaPuesta struct {
	fila, col, filas, cols int
	desde, hasta           int // sus bloques en la lista que se maqueta
	estilo                 estiloCelda
	doc                    *Documento
}

// heredado busca una propiedad en el `style` de la celda y, si no la trae, en los de su
// fila, su sección y la tabla, que es como se heredan en CSS.
func heredado(t *Tabla, f, c int, prop string) string {
	fila := t.Filas[f]
	for _, as := range [][]html.Attribute{fila.Celdas[c].Atributos, fila.Atributos, fila.AtributosSeccion, t.Atributos} {
		if v := propiedad(attr(as, "style"), prop); v != "" {
			return v
		}
	}
	return ""
}

func attr(as []html.Attribute, k string) string {
	for _, a := range as {
		if a.Key == k {
			return a.Val
		}
	}
	return ""
}

// px lee una longitud en píxeles («6px»); cero si no lo es.
func px(s string) float32 {
	v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(s), "px"), 32)
	if err != nil || v < 0 {
		return 0
	}
	return float32(v)
}

// estiloCeldaDe resuelve lo que pinta una celda.
func estiloCeldaDe(t *Tabla, f, c int) estiloCelda {
	celda := t.Filas[f].Celdas[c]
	e := estiloCelda{
		fondo: heredado(t, f, c, "background-color"), tinta: heredado(t, f, c, "color"),
		fuente: heredado(t, f, c, "font-family"), tamano: heredado(t, f, c, "font-size"),
		alinear: heredado(t, f, c, "text-align"), cabecera: celda.Cabecera,
	}
	switch strings.ToLower(heredado(t, f, c, "font-weight")) {
	case "bold", "bolder", "600", "700", "800", "900":
		e.negrita = true
	}
	switch strings.ToLower(heredado(t, f, c, "font-style")) {
	case "italic", "oblique":
		e.cursiva = true
	}
	// La cabecera, a la izquierda salvo que ella misma diga otra cosa: la web la pinta
	// con `.sytue-prose th { text-left }`, que pisa lo que herede de la fila o la tabla.
	if e.cabecera {
		e.alinear = propiedad(attr(celda.Atributos, "style"), "text-align")
	}
	aplicarBordeYRellenoCelda(&e, t, attr(celda.Atributos, "style"))
	switch f := fondoDe(celda); {
	case f != "":
		e.fondoToken, _ = coloresEstado(f)
	case e.cabecera && e.fondo == "":
		e.fondoToken = "bg-subtle"
	}
	return e
}

func aplicarBordeYRellenoCelda(e *estiloCelda, t *Tabla, propio string) {
	// `border: 1px solid #d4d0c8`: el grueso y el color, que es lo que escribe la barra.
	bordeCSS := propiedad(propio, "border")
	for tok := range strings.FieldsSeq(bordeCSS) {
		if strings.HasSuffix(tok, "px") {
			e.borde = px(tok)
		} else if col, ok := tokens.ParseColor(tok); ok {
			e.colorBorde = col
		}
	}
	// Sin borde ni relleno propios (toda tabla guardada: el saneador quita el `style`),
	// los del tema: la rejilla en `border` y `px-2 py-1`, para que las columnas se lean.
	// En correos HTML las tablas de maquetación vienen con `border="0"`, `cellpadding="0"`
	// o CSS `border: 0` / `border: none`: ahí no se añade la rejilla gris forzada.
	estiloTabla := attr(t.Atributos, "style")
	sinBordeTabla := strings.TrimSpace(attr(t.Atributos, "border")) == "0" || esBordeCero(estiloTabla) || esBordeCero(propio)
	if bordeCSS == "" && !sinBordeTabla {
		e.borde, e.bordeToken = tema.Borde, true
	}
	aplicarRellenoCelda(e, propio, strings.TrimSpace(attr(t.Atributos, "cellpadding")))
}

func aplicarRellenoCelda(e *estiloCelda, propio, cpRaw string) {
	lados := [4]string{"padding-top", "padding-right", "padding-bottom", "padding-left"}
	tieneRellenoCSS := propiedad(propio, "padding") != ""
	for _, lado := range lados {
		if propiedad(propio, lado) != "" {
			tieneRellenoCSS = true
		}
	}
	if !tieneRellenoCSS {
		switch {
		case cpRaw == "0":
		case cpRaw != "":
			if cp := px(cpRaw); cp > 0 {
				e.relleno = [4]float32{cp, cp, cp, cp}
			}
		default:
			e.relleno = [4]float32{pyCeldaTabla, pxCeldaTabla, pyCeldaTabla, pxCeldaTabla}
		}
		return
	}
	// `padding` con uno, dos, tres o cuatro valores, como en CSS, más los lados sueltos.
	if v := strings.Fields(propiedad(propio, "padding")); len(v) > 0 {
		e.relleno = expandirRellenoCSS(v)
	}
	for i, lado := range lados {
		if v := propiedad(propio, lado); v != "" {
			e.relleno[i] = px(v)
		}
	}
}

func expandirRellenoCSS(v []string) [4]float32 {
	var r [4]float32
	for i := range r {
		switch len(v) {
		case 1:
			r[i] = px(v[0])
		case 2:
			r[i] = px(v[i%2])
		case 3:
			r[i] = px(v[[]int{0, 1, 2, 1}[i]])
		default:
			r[i] = px(v[i])
		}
	}
	return r
}

func esBordeCero(estilo string) bool {
	if b := strings.ToLower(strings.TrimSpace(propiedad(estilo, "border"))); b == "0" || b == "0px" || b == "none" || strings.HasPrefix(b, "0 ") || strings.HasPrefix(b, "0px ") {
		return true
	}
	if bs := strings.ToLower(strings.TrimSpace(propiedad(estilo, "border-style"))); bs == "none" {
		return true
	}
	if bw := strings.ToLower(strings.TrimSpace(propiedad(estilo, "border-width"))); bw == "0" || bw == "0px" {
		return true
	}
	return false
}

// tramo es un atributo numérico de una celda (`colspan`, `rowspan`): 1 si no lo trae.
func tramo(c CeldaTabla, k string) int {
	n, err := strconv.Atoi(strings.TrimSpace(attr(c.Atributos, k)))
	if err != nil || n < 1 {
		return 1
	}
	return n
}

// colocarCeldas reparte las celdas en la rejilla —cada una en la primera ranura libre de
// su fila, ocupando las que pidan su `colspan` y su `rowspan`— y les asigna sus bloques.
// Devuelve las celdas y el número de columnas.
func colocarCeldas(bloques []Bloque) ([]celdaPuesta, int) {
	t := bloques[0].Celda.Tabla
	rango := map[[2]int][2]int{}
	for k, b := range bloques {
		clave := [2]int{b.Celda.Fila, b.Celda.Col}
		if r, ok := rango[clave]; ok {
			rango[clave] = [2]int{r[0], k + 1}
		} else {
			rango[clave] = [2]int{k, k + 1}
		}
	}
	ocupada := map[[2]int]bool{}
	var puestas []celdaPuesta
	columnas := 0
	for f, fila := range t.Filas {
		col := 0
		for c, celda := range fila.Celdas {
			for ocupada[[2]int{f, col}] {
				col++
			}
			p := celdaPuesta{
				fila: f, col: col, cols: tramo(celda, "colspan"),
				filas:  min(tramo(celda, "rowspan"), len(t.Filas)-f),
				estilo: estiloCeldaDe(t, f, c),
			}
			for df := range p.filas {
				for dc := range p.cols {
					ocupada[[2]int{f + df, col + dc}] = true
				}
			}
			r, ok := rango[[2]int{f, c}]
			if !ok {
				r = [2]int{-1, -1}
			}
			p.desde, p.hasta = r[0], r[1]
			p.doc = docDeCelda(bloques, p)
			puestas = append(puestas, p)
			col += p.cols
			columnas = max(columnas, col)
		}
	}
	return puestas, columnas
}

// tintaContrasteSobreFondo devuelve una tinta legible por defecto cuando una celda trae
// un fondo CSS explícito (p. ej. `bgcolor="#ffffff"` de un correo comercial visto en modo
// oscuro) y ni la celda ni el tramo declararon color propio.
func tintaContrasteSobreFondo(fondo string) (tinta, enlace string) {
	if fondo == "" {
		return "", ""
	}
	c, ok := tokens.ParseColor(fondo)
	if !ok || c.A < 128 {
		return "", ""
	}
	lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	if lum >= 150 {
		return "#1f2328", ""
	}
	if lum <= 90 {
		return "#ffffff", "#8cc8ff"
	}
	return "", ""
}

// docDeCelda son los bloques de una celda como un documento aparte, con lo que heredan
// ya puesto: la alineación, el color y la negrita de la cabecera. Son COPIAS —el
// documento no cambia— y sin su `Celda`, para que el maquetador no vuelva a ver una
// tabla dentro.
func docDeCelda(bloques []Bloque, p celdaPuesta) *Documento {
	d := &Documento{}
	if p.desde < 0 {
		return d
	}
	tintaBase := p.estilo.tinta
	tintaEnlace := ""
	if tintaBase == "" {
		tintaBase, tintaEnlace = tintaContrasteSobreFondo(p.estilo.fondo)
	}
	for _, b := range bloques[p.desde:p.hasta] {
		b.Celda = Celda{}
		if b.Alineacion == "" {
			b.Alineacion = p.estilo.alinear
		}
		b.Tramos = slices.Clone(b.Tramos)
		for k := range b.Tramos {
			heredarEstiloTramo(&b.Tramos[k], p.estilo, tintaBase, tintaEnlace)
		}
		d.Bloques = append(d.Bloques, b)
	}
	return d
}

func heredarEstiloTramo(tr *Tramo, e estiloCelda, tintaBase, tintaEnlace string) {
	if e.cabecera {
		tr.Marcas = slices.Concat([]string{"b"}, tr.Marcas)
	}
	if tr.Color == "" {
		if tr.Enlace == "" {
			tr.Color = tintaBase
		} else if tintaEnlace != "" {
			tr.Color = tintaEnlace
		}
	}
	if tr.Tamano == "" && e.tamano != "" {
		tr.Tamano = e.tamano
	}
	if tr.Fuente == "" && e.fuente != "" {
		tr.Fuente = e.fuente
	}
	if e.negrita {
		tr.NegritaCSS = true
	}
	if e.cursiva {
		tr.CursivaCSS = true
	}
}

// horizontal es lo que el borde y el relleno de una celda le quitan de ancho.
func (e estiloCelda) horizontal() float32 { return e.relleno[1] + e.relleno[3] }

// vertical es lo que le quitan de alto.
func (e estiloCelda) vertical() float32 { return e.relleno[0] + e.relleno[2] }

// anchosDeColumna es lo que pinta la web (`.sytue-prose table`: `w-full` y
// `table-layout: fixed`): la tabla ocupa todo el ancho de la nota y las columnas se
// lo reparten a partes iguales, salvo cuando las celdas declaran anchos explícitos
// (`width="20"` / `width="560"` / `width: 30%`, habitual en boletines con columnas
// espaciadoras), en cuyo caso se reparte proporcionalmente al ancho pedido.
func anchosDeColumna(t *Tabla, columnas int, ancho, lineas float32) []float32 {
	util := max(ancho-float32(columnas+1)*lineas, 0)
	out := make([]float32, columnas)
	if columnas <= 0 {
		return out
	}
	if pedidos, ok := anchosPedidosTabla(t, columnas, util); ok {
		return pedidos
	}
	cada := util / float32(columnas)
	for j := range out {
		out[j] = cada
	}
	return out
}

func anchosPedidosTabla(t *Tabla, columnas int, util float32) ([]float32, bool) {
	if t == nil || columnas <= 1 || util <= 0 {
		return nil, false
	}
	pedidos := make([]float32, columnas)
	alguno := false
	for _, fila := range t.Filas {
		if len(fila.Celdas) != columnas {
			continue
		}
		for c, celda := range fila.Celdas {
			if pedidos[c] > 0 || tramo(celda, "colspan") > 1 {
				continue
			}
			if w := anchoCeldaPedido(celda.Atributos, util); w > 0 {
				pedidos[c] = w
				alguno = true
			}
		}
	}
	if !alguno {
		return nil, false
	}
	return repartirAnchosPedidos(pedidos, util), true
}

func repartirAnchosPedidos(pedidos []float32, util float32) []float32 {
	var suma float32
	libres := 0
	for _, w := range pedidos {
		if w > 0 {
			suma += w
		} else {
			libres++
		}
	}
	out := make([]float32, len(pedidos))
	if libres == 0 {
		for i, w := range pedidos {
			out[i] = util * w / suma
		}
		return out
	}
	if suma >= util*0.85 {
		media := suma / float32(len(pedidos)-libres)
		total := suma + media*float32(libres)
		for i, w := range pedidos {
			if w <= 0 {
				w = media
			}
			out[i] = util * w / total
		}
		return out
	}
	resto := (util - suma) / float32(libres)
	for i, w := range pedidos {
		if w > 0 {
			out[i] = w
		} else {
			out[i] = resto
		}
	}
	return out
}

func anchoCeldaPedido(as []html.Attribute, util float32) float32 {
	raw := strings.TrimSpace(propiedad(attr(as, "style"), "width"))
	if raw == "" {
		raw = strings.TrimSpace(attr(as, "width"))
	}
	if raw == "" {
		return 0
	}
	if pct, ok := strings.CutSuffix(raw, "%"); ok {
		v, err := strconv.ParseFloat(strings.TrimSpace(pct), 32)
		if err != nil || v <= 0 || v > 100 {
			return 0
		}
		return util * float32(v) / 100
	}
	return px(raw)
}

// tabla maqueta los bloques de UNA tabla desde `y` y devuelve su alto y la caja de cada
// bloque. Las líneas y los adornos de cada celda entran en el maquetado de la nota,
// movidos a su sitio y con el índice de bloque que diga `indice` (el suyo, o el del
// bloque opaco que la contiene).
//
//nolint:gocognit,gocyclo // Las reglas de rejilla y celdas deben mantenerse juntas para conservar geometría.
func (m *Maquetado) tabla(bloques []Bloque, indice func(int) int, y, ancho float32, v tema.Variante) (float32, []CajaBloque) {
	t := bloques[0].Celda.Tabla
	celdas, columnas := colocarCeldas(bloques)
	for k := range celdas {
		celdas[k].doc.Imagenes = m.imagenes // las imágenes de una celda, como las de fuera
	}
	// Con bordes, la rejilla es de líneas de ese grueso (`border-collapse`): una entre
	// cada dos columnas y una a cada lado.
	var lineas float32
	for _, p := range celdas {
		lineas = max(lineas, p.estilo.borde)
	}
	// Las filas numeradas (`table[data-numerada]`) llevan delante una columna más, la
	// del número: `w-10`, como el `tr::before` de app.css.
	var gutter float32
	if numerada(t) {
		gutter = anchoNumeroFila + max(lineas, tema.Borde)
	}
	anchos := anchosDeColumna(t, columnas, ancho-gutter, lineas)
	xs := make([]float32, columnas+1)
	xs[0] = lineas + gutter
	for c := range columnas {
		xs[c+1] = xs[c] + anchos[c] + lineas
	}
	caja := func(p celdaPuesta) float32 { return xs[p.col+p.cols] - lineas - xs[p.col] }

	// Los altos: las de una fila deciden la suya; una que ocupa varias alarga la última.
	maq := make([]*Maquetado, len(celdas))
	altos := make([]float32, len(t.Filas))
	for _, varias := range []bool{false, true} {
		for k, p := range celdas {
			if (p.filas > 1) != varias {
				continue
			}
			maq[k] = maquetarEn(p.doc, max(caja(p)-p.estilo.horizontal(), 1), m.ventana, v)
			necesita := maq[k].Alto + p.estilo.vertical()
			var tiene float32
			for f := p.fila; f < p.fila+p.filas; f++ {
				tiene += altos[f]
			}
			tiene += float32(p.filas-1) * lineas
			if necesita > tiene {
				altos[p.fila+p.filas-1] += necesita - tiene
			}
		}
	}
	ys := make([]float32, len(t.Filas)+1)
	ys[0] = y + lineas
	for f := range altos {
		ys[f+1] = ys[f] + altos[f] + lineas
	}

	cajas := make([]CajaBloque, len(bloques))
	fondos := len(m.Adornos)
	if gutter > 0 {
		fondos = m.numerarFilas(t, ys, lineas, v)
	}
	for k, p := range celdas {
		x0, y0 := xs[p.col], ys[p.fila]
		w, h := caja(p), ys[p.fila+p.filas]-lineas-y0
		if c, ok := tokens.ParseColor(p.estilo.fondo); ok && p.estilo.fondo != "" {
			m.Adornos = slices.Insert(m.Adornos, fondos, Adorno{Tipo: adornoCaja, Bloque: indice(max(p.desde, 0)), X: x0, Y: y0, An: w, Al: h, color: c})
			fondos++
		} else if p.estilo.fondoToken != "" {
			c := tema.Color(p.estilo.fondoToken, v)
			m.Adornos = slices.Insert(m.Adornos, fondos, Adorno{Tipo: adornoCaja, Bloque: indice(max(p.desde, 0)), X: x0, Y: y0, An: w, Al: h, color: c})
			fondos++
		}
		cm := maq[k]
		dx := x0 + p.estilo.relleno[3]
		dy := y0 + p.estilo.relleno[0] + (h-p.estilo.vertical()-cm.Alto)/2 // `vertical-align: middle`
		primera := len(m.Lineas)
		for _, l := range cm.Lineas {
			l.Bloque = indice(p.desde + l.Bloque)
			l.Y, l.Base, l.X0, l.X1 = l.Y+dy, l.Base+dy, l.X0+dx, l.X1+dx
			l.ZonaX0, l.ZonaX1 = x0, x0+w
			l.ZonaY0, l.ZonaY1 = y0, y0+h
			l.Trozos = slices.Clone(l.Trozos)
			for i := range l.Trozos {
				l.Trozos[i].X += dx
			}
			m.Lineas = append(m.Lineas, l)
		}
		for _, a := range cm.Adornos {
			a.Bloque, a.X, a.Y = indice(p.desde+a.Bloque), a.X+dx, a.Y+dy
			m.Adornos = append(m.Adornos, a)
		}
		m.ponerLados(cm, primera, func(b int) int { return indice(p.desde + b) }, dx, dy)
		for i, cb := range cm.Bloques {
			cb.Y, cb.X = cb.Y+dy, cb.X+dx
			cajas[p.desde+i] = cb
		}
	}
	alto := ys[len(t.Filas)] - y
	if lineas > 0 {
		// La rejilla, por encima de los fondos y por debajo del texto: los cuatro bordes
		// de CADA celda con borde, y no rayas de lado a lado, para que una celda que
		// ocupa varias no salga cruzada por la raya de las que junta. Las celdas vecinas
		// comparten raya (`border-collapse`).
		rejilla := make([]Adorno, 0, 4*len(celdas))
		for _, p := range celdas {
			if p.estilo.borde <= 0 {
				continue
			}
			x0, y0 := xs[p.col]-lineas, ys[p.fila]-lineas
			an, al := xs[p.col+p.cols]-x0, ys[p.fila+p.filas]-y0
			c := p.estilo.colorBorde
			if p.estilo.bordeToken {
				c = tema.Color("border", v)
			}
			rejilla = append(rejilla,
				Adorno{Tipo: adornoCaja, X: x0, Y: y0, An: an, Al: lineas, color: c},
				Adorno{Tipo: adornoCaja, X: x0, Y: y0 + al - lineas, An: an, Al: lineas, color: c},
				Adorno{Tipo: adornoCaja, X: x0, Y: y0, An: lineas, Al: al, color: c},
				Adorno{Tipo: adornoCaja, X: x0 + an - lineas, Y: y0, An: lineas, Al: al, color: c})
		}
		m.Adornos = slices.Insert(m.Adornos, fondos, rejilla...)
	}
	return alto, cajas
}

// anchoNumeroFila es el `w-10` de la columna de los números de una tabla numerada.
var anchoNumeroFila = tema.Espacio(10)

// numerada dice si una tabla lleva las filas numeradas.
func numerada(t *Tabla) bool {
	return slices.ContainsFunc(t.Atributos, func(a html.Attribute) bool { return a.Key == "data-numerada" })
}

// numerarFilas pone la columna de los números de una tabla numerada: cada fila, su caja
// en `bg-subtle` con su rejilla y, en las del cuerpo, su número (el contador de app.css
// cuenta solo las de `tbody`). Devuelve dónde siguen los fondos.
func (m *Maquetado) numerarFilas(t *Tabla, ys []float32, lineas float32, v tema.Variante) int {
	grueso := max(lineas, tema.Borde)
	x0 := lineas
	n := 0
	rejilla, numeros := make([]Adorno, 0, 4*len(t.Filas)), make([]Adorno, 0, len(t.Filas))
	for f, fila := range t.Filas {
		y0, h := ys[f], ys[f+1]-lineas-ys[f]
		m.Adornos = append(m.Adornos, Adorno{Tipo: adornoCaja, X: x0, Y: y0, An: anchoNumeroFila, Al: h, color: tema.Color("bg-subtle", v)})
		c := tema.Color("border", v)
		rejilla = append(rejilla,
			Adorno{Tipo: adornoCaja, X: x0 - grueso, Y: y0 - grueso, An: anchoNumeroFila + 2*grueso, Al: grueso, color: c},
			Adorno{Tipo: adornoCaja, X: x0 - grueso, Y: y0 + h, An: anchoNumeroFila + 2*grueso, Al: grueso, color: c},
			Adorno{Tipo: adornoCaja, X: x0 - grueso, Y: y0 - grueso, An: grueso, Al: h + 2*grueso, color: c},
			Adorno{Tipo: adornoCaja, X: x0 + anchoNumeroFila, Y: y0 - grueso, An: grueso, Al: h + 2*grueso, color: c})
		if fila.Seccion == "tbody" || fila.Seccion == "" {
			n++
			numeros = append(numeros, Adorno{
				Tipo: adornoNumeroFila, X: x0, Y: y0 + pyCeldaTabla, An: anchoNumeroFila,
				Texto: strconv.Itoa(n), escalon: m.letra.Escalon,
			})
		}
	}
	m.Adornos = append(m.Adornos, rejilla...)
	m.Adornos = append(m.Adornos, numeros...)
	return len(m.Adornos)
}

// tablaOpaca maqueta una tabla guardada entera en un bloque (la de dentro de una celda):
// se lee aparte y todo lo suyo cuenta como del bloque `i`.
func (m *Maquetado) tablaOpaca(i int, b Bloque, y, ancho float32, v tema.Variante) float32 {
	d := Leer(b.Crudo)
	if len(d.Bloques) == 0 || !d.Bloques[0].Celda.EnTabla() {
		return 0
	}
	j := 1
	for j < len(d.Bloques) && d.Bloques[j].Celda.Tabla == d.Bloques[0].Celda.Tabla {
		j++
	}
	alto, _ := m.tabla(d.Bloques[:j], func(int) int { return i }, y, ancho, v)
	return alto
}
