// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// ErrVacio: con esas opciones no queda nada que escribir, como al pedir solo las tablas de un
// documento sin ninguna.
var ErrVacio = errors.New("pdfoficina: no hay nada que escribir")

// Lo que admite Excel. Con más, da el fichero por dañado.
const (
	maxNombreDeHoja  = 31
	maxTextoDeCelda  = 32767
	maxAltoDeFila    = 409
	maxAnchoColumna  = 255  // en cifras de la letra corriente
	anchoDeUnaCifra  = 5.25 // en puntos, la de Calibri 11
	anchoDeLosTextos = 500  // el de la primera columna de la hoja de textos, en puntos
	anchoDelResto    = 100
)

// libro es un XLSX que se va escribiendo.
type libro struct {
	op      Opciones
	cifras  *lectorDeCifras
	hojas   []*hojaDeCalculo
	usados  map[string]bool // los nombres de las hojas, en minúsculas
	estilos estilos
	p       *paquete
}

// hojaDeCalculo es una hoja por escribir.
type hojaDeCalculo struct {
	nombre        string
	rtl, apaisada bool
	anchos        []float64 // en puntos
	altos         []float64 // en puntos; cero, el que le dé quien la abra
	// celdas es, de cada sitio, la celda que lo ocupa: una combinada está en todos los suyos.
	celdas     map[sitio]*celdaDeCalculo
	congeladas int // las filas de arriba que no se mueven
	figuras    []figuraDeCalculo
}

type sitio struct{ f, c int }

type celdaDeCalculo struct {
	sitio
	filas, columnas int
	tramos          []Tramo
	dato            dato
	fondo           string
	bordes          [4]Borde
	alinear         Alineacion
	vertical        Alineacion
	ajusta          bool    // en varios renglones
	giro            float64 // en el sentido de las agujas del reloj
}

type figuraDeCalculo struct {
	sitio
	dx, dy, ancho, alto float64 // en puntos
	imagen              *Imagen
	alt                 string
}

func escribirXLSX(d Documento, op Opciones) ([]byte, error) {
	n := &op.Nombres
	n.Tabla, n.Pagina = cmp.Or(n.Tabla, "Tabla"), cmp.Or(n.Pagina, "Página")
	n.Texto, n.Documento = cmp.Or(n.Texto, "Texto"), cmp.Or(n.Documento, "Documento")
	// Excel se guarda «History» para él.
	l := &libro{op: op, cifras: lectorDe(d), usados: map[string]bool{"history": true}, p: nuevoPaquete()}
	switch op.Hojas {
	case "pagina":
		for _, h := range d.Hojas {
			l.trama(conNumero(op.Nombres.Pagina, h.Numero), []Hoja{h})
		}
	case "una":
		l.trama(cmp.Or(d.Titulo, op.Nombres.Documento), conSusTablas(d))
	default:
		l.porTablas(d)
	}
	if len(l.hojas) == 0 {
		return nil, ErrVacio
	}
	return l.escribir(d)
}

func (l *libro) hoja(nombre string, de Hoja) *hojaDeCalculo {
	h := &hojaDeCalculo{
		nombre: l.nombre(nombre), rtl: de.RTL, apaisada: de.Ancho > de.Alto,
		celdas: map[sitio]*celdaDeCalculo{},
	}
	l.hojas = append(l.hojas, h)
	return h
}

// nombre deja uno que valga para una hoja y que no lleve otra.
func (l *libro) nombre(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`:\/?*[]`, r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Trim(strings.Join(strings.Fields(s), " "), "' ")
	for i := 1; ; i++ {
		cola := ""
		if i > 1 || s == "" {
			cola = " " + strconv.Itoa(i)
		}
		n := strings.TrimSpace(strings.TrimRight(recortar(s, maxNombreDeHoja-len(cola)), "' ") + cola)
		if clave := strings.ToLower(n); !l.usados[clave] {
			l.usados[clave] = true
			return n
		}
	}
}

// recortar lo deja en n unidades de UTF-16, que es como cuenta Excel.
func recortar(s string, n int) string {
	u := utf16.Encode([]rune(s))
	if len(u) <= n {
		return s
	}
	if n > 0 && utf16.IsSurrogate(rune(u[n-1])) && u[n-1] < 0xDC00 {
		n--
	}
	return string(utf16.Decode(u[:n]))
}

func (l *libro) porTablas(d Documento) {
	ps, giradas := seguidas(d)
	var encima Pieza
	var textos []*puesta
	tablas := 0
	for i, suyas := range deCorrido(d, ps, giradas) {
		for _, p := range suyas {
			switch {
			case p.Clase == Tabla:
				tablas++
				l.hojaDeTabla(l.rotulo(encima, tablas), d.Hojas[i], p.Pieza)
			case !l.op.SoloTablas && l.seEscribe(p.Pieza):
				textos = append(textos, p)
			}
			if p.Papel == "" && p.Giro == 0 {
				encima = p.Pieza
			}
		}
	}
	if len(textos) > 0 {
		l.hojaDeTextos(d.Hojas[textos[0].hoja], textos)
	}
}

func (l *libro) hojaDeTabla(nombre string, de Hoja, t Pieza) {
	h := l.hoja(nombre, de)
	t = enOrden(t, de.RTL)
	h.anchos = slices.Clone(t.Anchos)
	for f, fila := range t.Filas {
		h.altos = append(h.altos, max(fila.Alto, 1))
		if fila.Titulo && h.congeladas == f && f < len(t.Filas)-1 {
			h.congeladas++
		}
	}
	l.tabla(h, t, func(f, c int) sitio { return sitio{f, c} })
}

// hojaDeTextos pone cada uno en su fila, y lo que en su renglón va a la derecha, en la columna
// siguiente.
func (l *libro) hojaDeTextos(de Hoja, textos []*puesta) {
	h := l.hoja(l.op.Nombres.Texto, de)
	h.anchos = []float64{anchoDeLosTextos}
	for _, t := range textos {
		fila, alto := len(h.altos), 0.0
		if t.Clase == Figura {
			alto = min(t.Caja.Alto(), maxAltoDeFila)
			h.figuras = append(h.figuras, figuraDeCalculo{sitio: sitio{fila, 0}, ancho: t.Caja.Ancho() * alto / t.Caja.Alto(), alto: alto, imagen: t.Imagen, alt: t.Alt})
		} else {
			for c, ts := range partir(tramosDe(t.Pieza), "\t") {
				if c >= len(h.anchos) {
					h.anchos = append(h.anchos, anchoDelResto)
				}
				h.poner(celdaDeCalculo{sitio: sitio{fila, c}, tramos: ts, dato: l.cifras.suelta(textoDe(ts)), fondo: t.Relleno, ajusta: true})
			}
		}
		h.altos = append(h.altos, alto)
	}
}

// soloTexto es el formato de un dato que se queda en texto.
func (d dato) soloTexto() string {
	if d.valor != "" {
		return formatoTexto
	}
	return d.formato
}

// seEscribe: es un texto que dice algo o una imagen que se quiere.
func (l *libro) seEscribe(p Pieza) bool {
	if p.Clase == Figura {
		return !l.op.SinImagenes && p.Imagen != nil && p.Caja.Ancho() > 0 && p.Caja.Alto() > 0
	}
	return strings.TrimSpace(p.Texto()) != ""
}

// rotulo es el nombre de la hoja de una tabla: lo que lleva encima, si es un título, un renglón en
// negrita o el pie que la numera («Tabla 3. Ventas»); si no, «Tabla 1».
func (l *libro) rotulo(encima Pieza, n int) string {
	t := strings.TrimSpace(encima.Texto())
	negrita := t != "" && !slices.ContainsFunc(encima.Tramos, func(t Tramo) bool { return strings.TrimSpace(t.Texto) != "" && !t.Letra.Negrita })
	palabra, _, _ := strings.Cut(l.op.Nombres.Tabla, "{n}")
	numerada := strings.HasPrefix(strings.ToLower(t), strings.ToLower(strings.TrimSpace(palabra))+" ")
	if encima.Clase == Titulo || encima.Clase == Parrafo && encima.Renglones == 1 && (negrita || numerada) {
		if strings.Trim(t, `:\/?*[]' `) != "" {
			return t
		}
	}
	return conNumero(l.op.Nombres.Tabla, n)
}

func conNumero(nombre string, n int) string {
	if !strings.Contains(nombre, "{n}") {
		nombre += " {n}"
	}
	return strings.ReplaceAll(nombre, "{n}", strconv.Itoa(n))
}

// enOrden deja la primera columna de una tabla donde se empieza a leer: en una hoja de derecha a
// izquierda, la de la derecha.
func enOrden(t Pieza, rtl bool) Pieza {
	if !rtl || !vaDeIzquierdaADerecha(t) {
		return t
	}
	t.Anchos = slices.Clone(t.Anchos)
	slices.Reverse(t.Anchos)
	t.Filas = slices.Clone(t.Filas)
	for i := range t.Filas {
		cs := slices.Clone(t.Filas[i].Celdas)
		slices.Reverse(cs)
		for k := range cs {
			cs[k].Columna = max(0, len(t.Anchos)-cs[k].Columna-max(1, cs[k].Columnas))
		}
		t.Filas[i].Celdas = cs
	}
	return t
}

func vaDeIzquierdaADerecha(t Pieza) bool {
	for _, f := range t.Filas {
		for i := 1; i < len(f.Celdas); i++ {
			a, b := f.Celdas[i-1], f.Celdas[i]
			if a.Caja[0] != b.Caja[0] && a.Columna != b.Columna {
				return (a.Caja[0] < b.Caja[0]) == (a.Columna < b.Columna)
			}
		}
	}
	return true
}

// color es el que lleva detrás: el suyo o, si es solo un texto con uno, el de su texto.
func (c Celda) color() string {
	if c.Fondo == "" && len(c.Piezas) == 1 {
		return c.Piezas[0].Relleno
	}
	return c.Fondo
}

func textoDeCelda(c Celda) string { return textoDe(tramosDe(c.Piezas...)) }

func textoDe(ts []Tramo) string { return Pieza{Tramos: ts}.Texto() }

// tramosDe es lo que dicen unas piezas, cada una en su línea y con el signo de su lista.
func tramosDe(ps ...Pieza) []Tramo {
	var out []Tramo
	for _, p := range ps {
		suyos := p.Tramos
		for _, f := range p.Filas {
			for _, c := range f.Celdas {
				suyos = append(suyos, tramosDe(c.Piezas...)...)
			}
		}
		if len(suyos) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, Tramo{Texto: "\n", Letra: suyos[0].Letra})
		}
		if p.Signo != "" {
			out = append(out, Tramo{Texto: p.Signo + " ", Letra: suyos[0].Letra})
		}
		out = append(out, suyos...)
	}
	return out
}

// tabla pone las celdas de una, cada una en el sitio que dice donde.
func (l *libro) tabla(h *hojaDeCalculo, t Pieza, donde func(f, c int) sitio) {
	datos := l.datos(t)
	for f, fila := range t.Filas {
		for k, c := range fila.Celdas {
			desde := donde(f, c.Columna)
			hasta := donde(f+max(1, c.Filas), c.Columna+max(1, c.Columnas))
			x := celdaDeCalculo{
				sitio: desde, filas: hasta.f - desde.f, columnas: hasta.c - desde.c,
				tramos: tramosDe(c.Piezas...), dato: datos[sitio{f, k}],
				fondo: c.color(), bordes: c.Bordes, vertical: c.Vertical,
			}
			renglones := 0
			for _, p := range c.Piezas {
				if p.Clase == Figura {
					if l.seEscribe(p) {
						h.figuras = append(h.figuras, figuraDeCalculo{
							sitio: desde, dx: max(0, p.Caja[0]-c.Caja[0]), dy: max(0, p.Caja[1]-c.Caja[1]),
							ancho: p.Caja.Ancho(), alto: p.Caja.Alto(), imagen: p.Imagen, alt: p.Alt,
						})
					}
					continue
				}
				if renglones == 0 {
					x.alinear, x.giro = p.Alinear, p.Giro
				}
				renglones += max(1, p.Renglones)
			}
			x.ajusta = renglones > 1
			h.poner(x)
		}
	}
}

// datos lee los números de una tabla, columna a columna: de cada fila y cada una de sus celdas.
func (l *libro) datos(t Pieza) map[sitio]dato {
	type deColumna struct {
		textos, etiquetas []string
		de                []sitio
	}
	columnas := map[int]*deColumna{}
	titulos := map[int]string{}
	out := map[sitio]dato{}
	for f, fila := range t.Filas {
		izquierda := ""
		for k, c := range fila.Celdas {
			ts := tramosDe(c.Piezas...)
			s := textoDe(ts)
			if fila.Titulo || f == 0 {
				for j := range max(1, c.Columnas) {
					titulos[c.Columna+j] += " " + s
				}
			}
			d := columnas[c.Columna]
			if d == nil {
				d = &deColumna{}
				columnas[c.Columna] = d
			}
			switch {
			case !deUnaVez(ts):
				out[sitio{f, k}] = dato{formato: l.cifras.suelta(s).soloTexto()}
			case fila.Titulo: // «2026» es el nombre de su columna
				out[sitio{f, k}] = l.cifras.suelta(s)
			default:
				d.textos, d.etiquetas, d.de = append(d.textos, s), append(d.etiquetas, izquierda), append(d.de, sitio{f, k})
			}
			izquierda = s
		}
	}
	for j, d := range columnas {
		for i := range d.etiquetas {
			d.etiquetas[i] += " " + titulos[j]
		}
		for i, v := range l.cifras.columna(d.textos, d.etiquetas) {
			out[d.de[i]] = v
		}
	}
	return out
}

// deUnaVez: el texto va todo a la misma altura y sin una parte tachada. En «1.234» con la llamada de
// una nota detrás, el número no es «1.2341».
func deUnaVez(ts []Tramo) bool {
	return !slices.ContainsFunc(ts, func(t Tramo) bool { return t.Letra.Sube != 0 || t.Letra.Tachada != ts[0].Letra.Tachada })
}

// poner coloca una celda. Dos combinadas que se pisan, o dos celdas en el mismo sitio, son un fichero
// dañado para Excel: la segunda se va a la primera columna libre.
func (h *hojaDeCalculo) poner(x celdaDeCalculo) {
	if h.celdas[x.sitio] != nil && len(x.tramos) == 0 {
		return
	}
	for h.celdas[x.sitio] != nil {
		x.c++
	}
	x.filas, x.columnas = max(1, x.filas), max(1, x.columnas)
	libre := func(f, desde, n int) bool {
		for c := range n {
			if h.celdas[sitio{f, desde + c}] != nil {
				return false
			}
		}
		return true
	}
	for !libre(x.f, x.c, x.columnas) {
		x.columnas--
	}
	for f := 1; f < x.filas; f++ {
		if !libre(x.f+f, x.c, x.columnas) {
			x.filas = f
		}
	}
	for f := range x.filas {
		for c := range x.columnas {
			h.celdas[sitio{x.f + f, x.c + c}] = &x
		}
	}
}

var reCodigoXML = expresion.Perezosa(`_x[0-9A-Fa-f]{4}_`)

// textoDeCalculo es un texto dentro de una celda: «_x0041_» sería una A.
func textoDeCalculo(s string) string {
	return `<t xml:space="preserve">` + escapar(reCodigoXML.ReplaceAllStringFunc(s, func(m string) string { return "_x005F" + m })) + `</t>`
}

func nombreDeColumna(c int) string {
	s := ""
	for c++; c > 0; c = (c - 1) / 26 {
		s = string(rune('A'+(c-1)%26)) + s
	}
	return s
}

func (s sitio) String() string { return nombreDeColumna(s.c) + strconv.Itoa(s.f+1) }

func numero(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }

const (
	espacioXLSX = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	tipoXLSX    = "application/vnd.openxmlformats-officedocument.spreadsheetml."
	paqueteRels = "http://schemas.openxmlformats.org/package/2006/relationships"
)

func (l *libro) escribir(d Documento) ([]byte, error) {
	var raiz, suyas enlaces
	raiz.a("officeDocument", "xl/workbook.xml", false)
	raiz.a(paqueteRels+"/metadata/core-properties", "docProps/core.xml", false)
	l.p.parte("_rels/.rels", "", raiz.parte())
	l.p.propiedades(d)
	var hojas strings.Builder
	for i, h := range l.hojas {
		n := strconv.Itoa(i + 1)
		id := suyas.a("worksheet", "worksheets/sheet"+n+".xml", false)
		hojas.WriteString(`<sheet name="` + escapar(h.nombre) + `" sheetId="` + n + `" r:id="` + id + `"/>`)
		l.escribirHoja(h, n)
	}
	suyas.a("styles", "styles.xml", false)
	l.p.parte("xl/styles.xml", tipoXLSX+"styles+xml", l.estilos.parte())
	l.p.parte("xl/workbook.xml", tipoXLSX+"sheet.main+xml",
		`<workbook xmlns="`+espacioXLSX+`" xmlns:r="`+relaciones+`"><bookViews><workbookView/></bookViews><sheets>`+hojas.String()+`</sheets></workbook>`)
	l.p.parte("xl/_rels/workbook.xml.rels", "", suyas.parte())
	return l.p.cerrar()
}

// escribirHoja escribe la suya, con sus elementos en el orden del esquema: en otro, Excel no la abre.
func (l *libro) escribirHoja(h *hojaDeCalculo, n string) {
	var suyas enlaces
	var filas, unidas, vinculos strings.Builder
	h.ensanchar()
	cuantas, combinadas := len(h.anchos), 0
	for s := range h.celdas {
		cuantas = max(cuantas, s.c+1)
	}
	for f, alto := range h.altos {
		filas.WriteString(`<row r="` + strconv.Itoa(f+1) + `"`)
		if alto > 0 {
			filas.WriteString(` ht="` + numero(min(alto, maxAltoDeFila)) + `" customHeight="1"`)
		}
		filas.WriteString(`>`)
		for c := range cuantas {
			s := sitio{f, c}
			x := h.celdas[s]
			filas.WriteString(l.celda(x, s, h.rtl))
			if x == nil || x.sitio != s {
				continue
			}
			if x.filas*x.columnas > 1 {
				unidas.WriteString(`<mergeCell ref="` + s.String() + `:` + sitio{f + x.filas - 1, c + x.columnas - 1}.String() + `"/>`)
				combinadas++
			}
			if i := slices.IndexFunc(x.tramos, func(t Tramo) bool { return direccionValida(t.URL) != "" }); i >= 0 {
				vinculos.WriteString(`<hyperlink ref="` + s.String() + `" r:id="` + suyas.a("hyperlink", direccionValida(x.tramos[i].URL), true) + `"/>`)
			}
		}
		filas.WriteString(`</row>`)
	}
	var b strings.Builder
	b.WriteString(`<worksheet xmlns="` + espacioXLSX + `" xmlns:r="` + relaciones + `"><sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>`)
	todo := sitio{}.String() + `:` + sitio{max(1, len(h.altos)) - 1, max(1, cuantas) - 1}.String()
	b.WriteString(`<dimension ref="` + todo + `"/><sheetViews><sheetView`)
	if h.rtl {
		b.WriteString(` rightToLeft="1"`)
	}
	if n == "1" {
		b.WriteString(` tabSelected="1"`)
	}
	b.WriteString(` workbookViewId="0">`)
	if h.congeladas > 0 {
		b.WriteString(`<pane ySplit="` + strconv.Itoa(h.congeladas) + `" topLeftCell="A` + strconv.Itoa(h.congeladas+1) + `" activePane="bottomLeft" state="frozen"/><selection pane="bottomLeft"/>`)
	}
	b.WriteString(`</sheetView></sheetViews><sheetFormatPr defaultRowHeight="15"/><cols>`)
	for c, ancho := range h.anchos {
		k := strconv.Itoa(c + 1)
		b.WriteString(`<col min="` + k + `" max="` + k + `" width="` + numero(min(ancho/anchoDeUnaCifra, maxAnchoColumna)) + `" customWidth="1"/>`)
	}
	b.WriteString(`</cols><sheetData>` + filas.String() + `</sheetData>`)
	if combinadas > 0 {
		b.WriteString(`<mergeCells count="` + strconv.Itoa(combinadas) + `">` + unidas.String() + `</mergeCells>`)
	}
	if vinculos.Len() > 0 {
		b.WriteString(`<hyperlinks>` + vinculos.String() + `</hyperlinks>`)
	}
	orientacion := "portrait"
	if h.apaisada {
		orientacion = "landscape"
	}
	b.WriteString(`<pageMargins left="0.5" right="0.5" top="0.5" bottom="0.5" header="0.3" footer="0.3"/><pageSetup paperSize="9" fitToHeight="0" orientation="` + orientacion + `"/>`)
	// Un código postal en texto no es un descuido.
	b.WriteString(`<ignoredErrors><ignoredError sqref="` + todo + `" numberStoredAsText="1"/></ignoredErrors>`)
	if len(h.figuras) > 0 {
		b.WriteString(`<drawing r:id="` + suyas.a("drawing", "../drawings/drawing"+n+".xml", false) + `"/>`)
		l.dibujo(h.figuras, n)
	}
	l.p.parte("xl/worksheets/sheet"+n+".xml", tipoXLSX+"worksheet+xml", b.String()+`</worksheet>`)
	if suyas.n > 0 {
		l.p.parte("xl/worksheets/_rels/sheet"+n+".xml.rels", "", suyas.parte())
	}
}

// ensanchar deja sitio a los números: uno que no cabe se enseña como «####».
func (h *hojaDeCalculo) ensanchar() {
	for s, x := range h.celdas {
		if x.dato.valor != "" && x.columnas == 1 && s.c < len(h.anchos) {
			h.anchos[s.c] = max(h.anchos[s.c], float64(len([]rune(textoDe(x.tramos))))*x.tramos[0].Letra.Tam*0.56+8)
		}
	}
}

func (l *libro) dibujo(figuras []figuraDeCalculo, n string) {
	var suyas enlaces
	var b strings.Builder
	b.WriteString(`<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="` + relaciones + `">`)
	for i, g := range figuras {
		k := strconv.Itoa(i + 1)
		id := suyas.a("image", "../media/"+l.p.medio("xl/media", g.imagen), false)
		mide := ` cx="` + emu(g.ancho) + `" cy="` + emu(g.alto) + `"/>`
		b.WriteString(`<xdr:oneCellAnchor><xdr:from><xdr:col>` + strconv.Itoa(g.c) + `</xdr:col><xdr:colOff>` + emu(g.dx) + `</xdr:colOff><xdr:row>` + strconv.Itoa(g.f) + `</xdr:row><xdr:rowOff>` + emu(g.dy) + `</xdr:rowOff></xdr:from><xdr:ext` + mide +
			`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="` + k + `" name="` + k + `" descr="` + escapar(g.alt) + `"/><xdr:cNvPicPr><a:picLocks noChangeAspect="1"/></xdr:cNvPicPr></xdr:nvPicPr>` +
			`<xdr:blipFill><a:blip r:embed="` + id + `"/><a:stretch><a:fillRect/></a:stretch></xdr:blipFill>` +
			`<xdr:spPr><a:xfrm><a:off x="0" y="0"/><a:ext` + mide + `</a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>`)
	}
	l.p.parte("xl/drawings/drawing"+n+".xml", "application/vnd.openxmlformats-officedocument.drawing+xml", b.String()+`</xdr:wsDr>`)
	l.p.parte("xl/drawings/_rels/drawing"+n+".xml.rels", "", suyas.parte())
}
