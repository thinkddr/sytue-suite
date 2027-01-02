// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// El PDF de un documento de Docus con sus páginas: el papel, los márgenes, los encabezados y las notas
// de cada sección, y el texto con el aspecto que le da la hoja de estilo del editor (editor.css). Dónde
// se corta lo dice pdfdoc.Flujo, con las reglas de la web.

const (
	ptPorPx         = 0.75
	cuerpoDocus     = 12.0
	interlineaDocus = 1.5
	margenDocus     = 0.5 // en partes del cuerpo, debajo de un párrafo, una lista o una tabla
	sangriaLista    = 1.5 // ídem, por nivel
	sangriaCasilla  = 1.75

	cuerpoBanda   = 9.0
	tintaBanda    = "475569"
	tintaCita     = "43555A"
	tintaHecha    = "6E7379"
	tintaTabla    = "0F172A"
	opacidadTabla = 0.16
)

// titularDocus es un nivel de título: su cuerpo, en partes de lo que mide el texto, y sus márgenes, del suyo.
type titularDocus struct {
	tam, antes, despues float64
	tinta               string
}

var titularesDocus = map[string]titularDocus{
	"Heading1": {tam: 2, antes: 0.67, despues: 0.35},
	"Heading2": {tam: 1.5, antes: 0.83, despues: 0.35},
	"Heading3": {tam: 1.17, antes: 1, despues: 0.35},
	"Heading4": {tam: 1, antes: 1, despues: 0.35},
	"Heading5": {tam: 0.92, antes: 1, despues: 0.35},
	"Heading6": {tam: 0.85, antes: 1, despues: 0.35, tinta: tintaBanda},
}

// documentoPDF es el documento como lo quiere el PDF.
func documentoPDF(s *State) *xdoc {
	var doc xdoc
	if h := strings.TrimSpace(s.DocumentHTML()); h != "" {
		doc = parseHTMLDocDe(h, &rtBuilder{office: true, vista: true, imagenes: true})
	}
	if len(doc.hojas) == 0 {
		doc.hojas = []xhoja{{desde: -1}}
	}
	if len(doc.blocks) == 0 {
		doc.blocks = documentBlocks(s)
	}
	doc.conPaginaDePieza()
	return &doc
}

// pintorDocus escribe un documento.
type pintorDocus struct {
	d        *pdfdoc.Doc
	doc      *xdoc
	inf      *InformePDF
	hoja     int // la primera del flujo en curso
	notas    []pdfdoc.NotaFlujo
	deNota   map[*xnote]int            // su sitio en notas, desde el 1
	imagenes map[*ximage]pdfdoc.Imagen // sin datos, la que no se puede incrustar
	anclas   map[string]bool           // los párrafos a los que se puede ir
	guiones  string                    // el idioma en el que se dividen las palabras; "", no se dividen
}

// uaDocumento escribe el documento en d. Un sobre o una hoja de etiquetas va en su propia página, a su
// medida, y lo demás fluye en las suyas.
func uaDocumento(d *pdfdoc.Doc, doc *xdoc, inf *InformePDF) {
	p := &pintorDocus{d: d, doc: doc, inf: inf, imagenes: map[*ximage]pdfdoc.Imagen{}, anclas: anclasDe(doc.blocks)}
	if pagina := doc.hojas[0].papel(); pagina.guiones {
		p.guiones = pagina.idioma
	}
	desde, piezas := 0, 0
	for i, b := range doc.blocks {
		if b.table != nil && b.table.pieza != nil {
			p.fluir(doc.blocks[desde:i], piezas, true)
			d.TablaFija(uaPieza(b.table, inf))
			desde, piezas = i+1, piezas+1
		}
	}
	p.fluir(doc.blocks[desde:], piezas, piezas > 0)
}

// anclasDe son los nombres de los párrafos de un documento.
func anclasDe(bloques []xblock) map[string]bool {
	out := map[string]bool{}
	for _, x := range parrafosDe(nil, bloques) {
		out[x.id] = true
	}
	delete(out, "")
	return out
}

// fluir escribe unos bloques, detrás de tantas piezas. Junto a una pieza, los párrafos en blanco que la
// rodean no hacen página.
func (p *pintorDocus) fluir(bloques []xblock, piezas int, junto bool) {
	if junto && !slices.ContainsFunc(bloques, conAlgo) {
		return
	}
	p.notas, p.deNota = nil, map[*xnote]int{}
	f := pdfdoc.Flujo{Papel: p.doc.hojas[0].papel().color, Detras: p.detras()}
	for k := p.hoja; k < len(p.doc.hojas); k++ {
		f.Secciones = append(f.Secciones, p.seccion(k))
	}
	if n := p.d.Paginas() + 1; piezas > 0 && f.Secciones[0].Desde == nil {
		f.Secciones[0].Desde = &n
	}
	seccion := 0
	var salto folio.Salto // el que pide el anterior detrás de él
	for i := 0; i < len(bloques); i++ {
		b := bloques[i]
		if b.hoja > 0 {
			seccion = b.hoja - p.hoja
		}
		q, ok := pdfdoc.BloqueFlujo{}, true
		if fin, n := finDeColumnas(bloques, i); n > 1 {
			q.Columnas = p.columnas(bloques[i+1:fin], n, f.Secciones[seccion])
			i, b = fin, xblock{}
		} else if b.marco != nil {
			fin := finDeMarco(bloques, i)
			q.Caja = p.caja(bloques[i:fin], f.Secciones[seccion])
			i = fin - 1
		} else {
			q, ok = p.bloque(b, &f.Secciones[seccion], cuerpo)
		}
		if !ok {
			continue
		}
		q.Salto, salto = cmp.Or(q.Salto, salto), ""
		if b.para != nil && b.marco == nil && saltaDetras(b.para.css) {
			salto = folio.EnPagina
		}
		f.Bloques = append(f.Bloques, q)
	}
	p.hoja += seccion
	f.Notas = p.notas
	p.d.Flujo(f)
}

// conAlgo dice si de un bloque se ve algo.
func conAlgo(b xblock) bool {
	return b.table != nil || b.hr || b.marco != nil || b.para != nil && slices.ContainsFunc(b.para.runs, func(r xrun) bool {
		return r.image != nil || strings.TrimSpace(r.text) != ""
	})
}

// seccion es la hoja k con su papel, su numeración y sus encabezados.
func (p *pintorDocus) seccion(k int) pdfdoc.SeccionFlujo {
	h := &p.doc.hojas[k]
	papel := h.papel()
	m := papel.margenes
	s := pdfdoc.SeccionFlujo{Folio: pdfdoc.Folio{
		Ancho: papel.ancho * ptPorPx, Alto: papel.alto * ptPorPx,
		Arriba: m[0] * ptPorPx, Derecha: m[1] * ptPorPx, Abajo: m[2] * ptPorPx, Izquierda: m[3] * ptPorPx,
	}}
	if n := p.doc.comienzoDe(k); n >= 0 {
		s.Desde = &n
	}
	s.Lineas = papel.lineas
	s.Banda = func(pie bool, numero, total int, primera bool) *pdfdoc.BloqueCuadro {
		clase := clEncabezado
		if pie {
			clase = clPie
		}
		if r := p.doc.regionDe(k, clase, primera, numero%2 == 0); r != nil {
			return p.banda(*r, numero, total)
		}
		return nil
	}
	return s
}

// banda es un encabezado o un pie en la página de ese número.
func (p *pintorDocus) banda(x xpara, numero, total int) *pdfdoc.BloqueCuadro {
	x.runs = slices.Clone(x.runs)
	campo := func(cual string) int {
		return slices.IndexFunc(x.runs, func(r xrun) bool { return r.field == cual })
	}
	if i, j := campo("PAGE"), campo("NUMPAGES"); numero > total && i >= 0 && i < j { // «7 de 4» no lo escribe nadie
		x.runs = slices.Delete(x.runs, i+1, j+1)
	}
	for i := range x.runs {
		switch r := &x.runs[i]; r.field {
		case "PAGE":
			f := numeracion.LeerPagina(r.pagina)
			f.Desde = 1
			r.text = f.Escrito(numero)
		case "NUMPAGES":
			r.text = strconv.Itoa(total)
		}
	}
	b := p.parrafo(x, estiloDocus{tam: cuerpoBanda, tinta: tintaBanda})
	return &b.BloqueCuadro
}

// finDeColumnas es dónde se cierran las que abre un bloque, y cuántas son; 0 si no abre ninguna. Las que
// llevan dentro un cambio de página van seguidas.
func finDeColumnas(bloques []xblock, i int) (fin, n int) {
	if bloques[i].cols != 1 {
		return 0, 0
	}
	fin = i + 1 + slices.IndexFunc(bloques[i+1:], func(b xblock) bool { return b.cols > 0 || b.hoja > 0 || b.pagina })
	if fin == i {
		return 0, 0
	}
	return fin, bloques[fin].cols
}

// columnas son unos bloques en n columnas, con el hueco que les pone el editor.
func (p *pintorDocus) columnas(bloques []xblock, n int, s pdfdoc.SeccionFlujo) *pdfdoc.ColumnasFlujo {
	util, _ := s.Util()
	c := &pdfdoc.ColumnasFlujo{N: n, Hueco: 2 * cuerpoDocus}
	s.Folio = pdfdoc.Folio{Ancho: (util - c.Hueco*float64(n-1)) / float64(n)} // lo que miden sus tablas
	c.Bloques = p.seguidos(bloques, &s, cuerpo)
	return c
}

// seguidos son unos bloques uno debajo de otro, en un sitio que no es la página.
func (p *pintorDocus) seguidos(bloques []xblock, s *pdfdoc.SeccionFlujo, e estiloDocus) []pdfdoc.BloqueCuadro {
	var out []pdfdoc.BloqueCuadro
	for i := 0; i < len(bloques); i++ {
		if bloques[i].marco != nil {
			fin := finDeMarco(bloques, i)
			out = append(out, pdfdoc.BloqueCuadro{Caja: p.caja(bloques[i:fin], *s)})
			i = fin - 1
		} else if q, ok := p.bloque(bloques[i], s, e); ok {
			out = append(out, q.BloqueCuadro)
		}
	}
	return out
}

// bloque pasa uno a su forma en el PDF. ok es false si no sale nada de él: el cierre de una sección.
func (p *pintorDocus) bloque(b xblock, s *pdfdoc.SeccionFlujo, e estiloDocus) (q pdfdoc.BloqueFlujo, ok bool) {
	switch {
	case b.hoja > 0:
		return pdfdoc.BloqueFlujo{Solo: true, Salto: folio.Salto(p.doc.hojas[b.hoja].salto), Seccion: b.hoja - p.hoja}, true
	case b.pagina:
		return pdfdoc.BloqueFlujo{Solo: true, Salto: folio.EnPagina}, true
	case b.hr:
		return pdfdoc.BloqueFlujo{BloqueCuadro: reglaPDF}, true
	case b.para != nil:
		return p.parrafo(*b.para, e), true
	case b.table != nil && b.table.cols > 0:
		return p.tabla(b.table, s, e), true
	}
	return q, false
}

// reglaPDF es una raya de lado a lado.
var reglaPDF = pdfdoc.BloqueCuadro{Regla: true, Antes: cuerpoDocus, Despues: cuerpoDocus}

// caja es un cuadro de texto (cuadros_texto.go): sus bloques, y su sitio en la página.
func (p *pintorDocus) caja(bloques []xblock, s pdfdoc.SeccionFlujo) *pdfdoc.CajaTexto {
	m := leerMarco(bloques[0].marco.css)
	c := &pdfdoc.CajaTexto{Ancho: m.ancho * ptPorPx, Centrada: m.centrado, Flota: flotaPDF(m.flota)}
	c.Fondo = m.fondo
	for k, v := range [4]float64{m.arriba, m.der, m.bajo, m.izq} {
		c.Margen[k], c.Relleno[k] = v*ptPorPx, m.relleno[k]*ptPorPx
		c.Bordes[k] = bordePDF(map[string]string{"border": m.borde}, ladosCSS[k])
	}
	if m.ancho > 0 { // lo que miden sus tablas
		s.Folio = pdfdoc.Folio{Ancho: c.Ancho - c.Relleno[1] - c.Relleno[3] - 2*c.Bordes[0].Grosor}
	}
	dentro := slices.Clone(bloques)
	for k := range dentro {
		dentro[k].marco = nil
	}
	c.Bloques = p.seguidos(dentro, &s, cuerpo)
	if len(c.Bloques) == 0 {
		c.Bloques = []pdfdoc.BloqueCuadro{p.parrafo(xpara{}, cuerpo).BloqueCuadro}
	}
	c.Bloques[len(c.Bloques)-1].Despues = 0
	return c
}

func flotaPDF(lado string) pdfdoc.Flota {
	return map[string]pdfdoc.Flota{"left": pdfdoc.FlotaIzquierda, "right": pdfdoc.FlotaDerecha}[lado]
}

// bordePDF es el borde de un lado que dice el CSS de un bloque.
func bordePDF(e map[string]string, lado string) pdfdoc.Borde {
	grosor, hex, dicho := bordeCSS(e, lado)
	if !dicho || grosor <= 0 || e["border-"+lado] == "" && e["border"] == "" {
		return pdfdoc.Borde{}
	}
	g := acotar(grosor, 0.25, grosorMax) * ptPorPx
	b := pdfdoc.Borde{Grosor: g, Color: cmp.Or(hex, "000000"), Opacidad: 1}
	switch v := cmp.Or(e["border-"+lado], e["border"]); {
	case strings.Contains(v, "double"):
		b.Doble = grosor >= 3 // más fino, el navegador pinta una
	case strings.Contains(v, "dashed"):
		b.Trazo = strconv.FormatFloat(3*g, 'f', 2, 64)
	case strings.Contains(v, "dotted"):
		b.Trazo = strconv.FormatFloat(g, 'f', 2, 64)
	}
	return b
}

func saltaDetras(css string) bool {
	e := estiloCSS(css)
	return e["page-break-after"] == "always" || e["break-after"] == "page"
}

// estiloDocus es lo que hereda el texto de donde está.
type estiloDocus struct {
	tam                       float64
	tinta, alinear            string
	negrita, cursiva, tachado bool
	anclas                    map[string]bool // a las que se puede enlazar
	guiones                   string          // el idioma en el que se dividen sus palabras; "", no se dividen
}

// cuerpo es el del texto que no está en una celda.
var cuerpo = estiloDocus{tam: cuerpoDocus}

// parrafo es un párrafo, un título, una cita o un elemento de lista.
func (p *pintorDocus) parrafo(x xpara, e estiloDocus) pdfdoc.BloqueFlujo {
	var b pdfdoc.BloqueFlujo
	css := estiloCSS(x.css)
	titular, esTitulo := titularesDocus[x.style]
	e.anclas = p.anclas
	b.Tam = e.tam
	if esTitulo {
		b.Tam *= titular.tam
	}
	if pt, ok := ptDeCSS(css["font-size"], b.Tam); ok && pt > 0 {
		b.Tam = pt
	}
	if x.margen {
		b.Despues = margenDocus * b.Tam
	}
	switch {
	case esTitulo:
		b.Rol = "H" + strings.TrimPrefix(x.style, "Heading")
		b.Antes, b.Despues = titular.antes*b.Tam, titular.despues*b.Tam
		b.Unido, b.Entero = true, true
		e.negrita, e.tinta = true, cmp.Or(titular.tinta, e.tinta)
	case x.style == "Quote":
		b.Cita, b.Sangria, b.Despues = true, pdfdoc.SangriaCita, margenDocus*b.Tam
		e.cursiva, e.tinta = true, tintaCita
	}
	b.Familia = familiaPDF(familiaDeCSS(css["font-family"]))
	b.Interlinea = interlineaDe(x.css, b.Tam, ptPorPx, interlineaDocus)
	if v := css["line-height"]; strings.HasSuffix(v, "pt") || strings.HasSuffix(v, "px") {
		b.Renglon = b.Interlinea * b.Tam
	}
	e.alinear = cmp.Or(x.align, e.alinear)
	b.Alinear, b.Justificar = uaAlineacion(e.alinear), e.alinear == "justify"
	b.Fondo = normalizeColor(cmp.Or(css["background-color"], css["background"]))
	b.Recuadro = recuadroPDF(css, b.Fondo, b.Tam)
	b.Destino = x.id
	e.enLista(&b, x)
	b.Tinta = cmp.Or(normalizeColor(css["color"]), e.tinta)
	margenesDeBloque(&b, x.css)
	reparto := leerReparto(css)
	if reparto.antes == "page" {
		b.Salto = folio.EnPagina
	}
	b.Unido = b.Unido && reparto.siguiente != "auto" || reparto.siguiente == "avoid"
	b.Entero = b.Entero && reparto.juntas != "auto" || reparto.juntas == "avoid"
	b.Sueltas = reparto.sueltas == "1"
	b.SinNumeros = css[numeracion.PropSinLineas] == "no"
	if e.guiones = p.guiones; noDivide(css) {
		e.guiones = ""
	}
	e.tam = b.Tam
	b.Fragmentos = p.fragmentos(x, e)
	return b
}

// recuadroPDF es lo que rodea a un párrafo con borde o con relleno; nil si no tiene.
func recuadroPDF(css map[string]string, fondo string, tam float64) *pdfdoc.Recuadro {
	r := pdfdoc.Recuadro{Fondo: fondo}
	relleno := camposCSS(css["padding"])
	for k, lado := range ladosCSS {
		r.Bordes[k] = bordePDF(css, lado)
		v := css["padding-"+lado]
		if n := len(relleno); v == "" && n > 0 { // el que falta vale lo del de enfrente
			v = relleno[[4][4]int{{}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[min(n, 4)-1][k]]
		}
		if pt, ok := ptDeCSS(v, tam); ok {
			r.Relleno[k] = max(pt, 0)
		}
	}
	if r.Bordes == [4]pdfdoc.Borde{} && r.Relleno == [4]float64{} {
		return nil
	}
	return &r
}

// enLista pone en su sitio un elemento de lista, con su marca.
func (e *estiloDocus) enLista(b *pdfdoc.BloqueFlujo, x xpara) {
	if x.list == "" {
		return
	}
	b.Nivel, b.Ordenada = x.level+1, x.list == "number"
	b.Sangria += float64(b.Nivel) * sangriaLista * e.tam
	switch {
	case x.casilla != "":
		b.Sangria += (sangriaCasilla - sangriaLista) * e.tam
		b.Marca, b.Entero = marcaCasillaUA(x.casilla == "1"), true
		if x.casilla == "1" {
			e.tinta, e.tachado = tintaHecha, true
		}
	case b.Ordenada:
		b.Marca = x.rotulo()
	default:
		b.Marca = cmp.Or(x.vineta, [...]string{"•", "◦", "▪"}[min(x.level, 2)])
	}
}

// margenesDeBloque pone los que dice el CSS de un bloque, y la sangría de su primera línea.
func margenesDeBloque(b *pdfdoc.BloqueFlujo, css string) {
	izquierda := 0.0
	lados := [4]*float64{&b.Antes, &b.Derecha, &b.Despues, &izquierda}
	poner := func(sitio *float64, v string) {
		if pt, ok := ptDeCSS(v, b.Tam); ok {
			*sitio = pt
		}
	}
	for _, d := range declaracionesCSS(css) {
		switch d[0] {
		case "margin":
			f := strings.Fields(d[1])
			for k, sitio := range lados { // el que falta vale lo del de enfrente
				for k >= len(f) {
					k = max(k-2, 0)
				}
				poner(sitio, f[k])
			}
		case "margin-top":
			poner(lados[0], d[1])
		case "margin-right":
			poner(lados[1], d[1])
		case "margin-bottom":
			poner(lados[2], d[1])
		case "margin-left":
			poner(lados[3], d[1])
		case "text-indent":
			poner(&b.Primera, d[1])
		}
	}
	b.Sangria += izquierda
}

// fragmentos es el texto de un párrafo.
func (p *pintorDocus) fragmentos(x xpara, e estiloDocus) []pdfdoc.Fragmento {
	var out []pdfdoc.Fragmento
	if soloEcuaciones(x.runs) { // cada una en su renglón, dibujada
		for _, r := range x.runs {
			if r.eq == "" {
				continue
			}
			if len(out) > 0 {
				out = append(out, pdfdoc.Fragmento{Texto: "\n"})
			}
			out = append(out, e.ecuacion(r))
		}
		return out
	}
	for _, r := range x.runs {
		switch {
		case r.oculto:
		case r.brk:
			out = append(out, pdfdoc.Fragmento{Texto: "\n"})
		case r.note != nil:
			out = append(out, p.llamada(r.note))
		case r.image != nil:
			out = append(out, p.imagen(r.image, e.tinta)...)
		case r.eq != "":
			out = append(out, e.ecuacion(r))
		case r.text != "":
			out = append(out, e.tramo(r))
		}
	}
	return out
}

// ecuacion es una dibujada, del tamaño y del color del texto y sobre su línea base.
func (e *estiloDocus) ecuacion(r xrun) pdfdoc.Fragmento {
	r.tamPt, r.color = cmp.Or(r.tamPt, e.tam), cmp.Or(r.color, e.tinta)
	datos, ancho, alto, baja := imagenEcuacion(r)
	return pdfdoc.Fragmento{Imagen: &pdfdoc.Imagen{Datos: datos, Ancho: ancho, Alto: alto, Baja: baja, Alt: r.text}}
}

func (e *estiloDocus) tramo(r xrun) pdfdoc.Fragmento {
	if r.mayus {
		r.text = strings.ToUpper(r.text)
	}
	destino := ""
	if id, ok := strings.CutPrefix(r.link, "#"); ok {
		r.link = ""
		if e.anclas[id] {
			destino = id
		}
	}
	if r.link == "" && destino == "" {
		r.color = cmp.Or(r.color, e.tinta)
	}
	guiones := e.guiones
	if guiones != "" && r.lang != "" { // en otro idioma
		guiones = r.lang
	}
	return pdfdoc.Fragmento{
		Texto: r.text, Negrita: r.b || e.negrita && !r.sinB, Cursiva: r.i || e.cursiva && !r.sinI,
		Subrayado: r.u || r.track != nil && r.track.kind == "ins",
		Tachado:   r.strike || e.tachado || r.track != nil && r.track.kind == "del",
		Raya:      r.raya, TachadoDoble: r.tachadoDoble,
		Color: r.color, Fondo: r.fondo, Borde: bordePDF(map[string]string{"border": r.borde}, "top"), Enlace: r.link, Idioma: r.lang,
		Destino: destino, Espaciado: r.espaciado, Versalitas: r.versalitas,
		Tam: r.tamPt, Familia: familiaPDF(r.fuente, r.generica), Indice: map[string]int{"sup": 1, "sub": -1}[r.vert],
		Guiones: guiones, Contorno: r.contorno.Por(ptPorPx), Sombra: r.sombra.Por(ptPorPx),
	}
}

// imagen es una imagen en su renglón o, si no se puede incrustar, lo que se dice de ella.
func (p *pintorDocus) imagen(img *ximage, tinta string) []pdfdoc.Fragmento {
	if img.lamina != nil {
		l := p.lamina(*img.lamina, cmp.Or(tinta, strings.TrimPrefix(figuras.Paleta[0], "#")))
		im := &pdfdoc.Imagen{Lamina: l, Ancho: l.Ancho * ptPorPx, Alto: l.Alto * ptPorPx, Alt: img.alt}
		if img.lamina.Smart != nil { // de lado a lado: se encoge hasta caber
			im.Ancho, im.Alto = im.Ancho*8, im.Alto*8
		}
		return []pdfdoc.Fragmento{{Imagen: im}}
	}
	im, vista := p.imagenes[img]
	if !vista {
		if emb := img.embedded(); emb != nil && p.d.AdmiteImagen(emb.data) {
			im = pdfdoc.Imagen{Datos: hornear(emb.data, img.tono, img.recorte), Ancho: float64(emb.width) * ptPorPx, Alto: float64(emb.height) * ptPorPx, Alt: img.alt}
		} else {
			p.inf.ImagenesPerdidas++
		}
		p.imagenes[img] = im
	}
	switch {
	case im.Datos != nil:
		im.Flota = flotaPDF(img.flota)
		return []pdfdoc.Fragmento{{Imagen: &im}}
	case img.alt != "":
		return []pdfdoc.Fragmento{{Texto: "[" + img.alt + "]", Cursiva: true}}
	}
	return nil
}

// llamada es la que hace el texto a una nota.
func (p *pintorDocus) llamada(n *xnote) pdfdoc.Fragmento {
	k := p.deNota[n]
	if k == 0 {
		k = len(p.notas) + 1
		p.deNota[n] = k
		b := p.parrafo(xpara{runs: n.runs}, estiloDocus{tam: cuerpoDocus})
		b.Etiqueta, b.Sangria = cmp.Or(n.rotulo, strconv.Itoa(k))+".", sangriaLista*cuerpoDocus
		p.notas = append(p.notas, pdfdoc.NotaFlujo{BloqueCuadro: b.BloqueCuadro, Final: n.class == "endnote"})
	}
	return pdfdoc.Fragmento{Texto: cmp.Or(n.rotulo, strconv.Itoa(k)), Indice: 1, Nota: k}
}

// tabla es una tabla, con el ancho que dice y donde la ponen sus márgenes.
func (p *pintorDocus) tabla(t *xtable, s *pdfdoc.SeccionFlujo, e estiloDocus) pdfdoc.BloqueFlujo {
	var b pdfdoc.BloqueFlujo
	b.Tam, b.Despues = cuerpoDocus, margenDocus*cuerpoDocus
	margenesDeBloque(&b, t.css)
	util, _ := s.Util()
	ancho := max(util-b.Sangria-b.Derecha, 1)
	if parte := anchoCSS(t.css, util/ptPorPx); parte > 0 && parte*util < ancho {
		sobra := ancho - parte*util
		css := estiloCSS(t.css)
		if css["margin-left"] == "auto" || strings.Contains(css["margin"], "auto") {
			b.Sangria += sobra
			if css["margin-right"] == "auto" || strings.Contains(css["margin"], "auto") { // centrada
				b.Sangria -= sobra / 2
			}
		}
		ancho = parte * util
		b.Derecha = util - b.Sangria - ancho
	}
	b.Tabla = &pdfdoc.TablaCuadro{}
	for _, w := range anchosDeTabla(t, 100000, ancho/ptPorPx) {
		b.Tabla.Columnas = append(b.Tabla.Columnas, float64(w))
	}
	todo := sumaDe(b.Tabla.Columnas)
	for _, fila := range t.rows {
		celdas := make([]pdfdoc.CeldaCuadro, len(fila))
		for k, c := range fila {
			cs, _ := c.span()
			desde := min(k, len(b.Tabla.Columnas))
			suyas := b.Tabla.Columnas[desde:min(desde+cs, len(b.Tabla.Columnas))]
			celdas[k] = p.celda(c, ancho*sumaDe(suyas)/max(todo, 1), e)
		}
		b.Tabla.Filas = append(b.Tabla.Filas, celdas)
	}
	return b
}

func sumaDe(v []float64) (s float64) {
	for _, x := range v {
		s += x
	}
	return s
}

// celda es una celda de ese ancho; e es lo que hereda de donde está su tabla.
func (p *pintorDocus) celda(c xcell, ancho float64, e estiloDocus) pdfdoc.CeldaCuadro {
	out, alinear, tinta := celdaPDF(c, e.tinta, pdfdoc.Borde{Grosor: 1, Color: tintaTabla, Opacidad: opacidadTabla})
	if out.Cubierta {
		return out
	}
	for k := range out.Bordes {
		out.Margen[k] *= ptPorPx
		out.Bordes[k].Grosor *= ptPorPx
		out.Bordes[k].Color = cmp.Or(out.Bordes[k].Color, "000000")
	}
	e.tinta, e.alinear, e.negrita = tinta, cmp.Or(alinear, e.alinear), e.negrita || c.header
	for _, x := range c.paras {
		out.Bloques = append(out.Bloques, p.parrafo(x, e).BloqueCuadro)
	}
	if len(c.bloques) > 0 { // lleva una tabla, una regla o un cuadro de texto
		for _, k := range [2]int{1, 3} {
			ancho -= out.Margen[k] + out.Bordes[k].Grosor/2
		}
		dentro := pdfdoc.SeccionFlujo{Folio: pdfdoc.Folio{Ancho: max(ancho, 1)}}
		out.Bloques = p.seguidos(c.bloques, &dentro, e)
	}
	return out
}

// --- lo que va detrás del texto (pagedecor.ts) ---

// marcaDeAgua es la de un documento: un texto o una imagen.
type marcaDeAgua struct {
	texto, color string
	imagen       *embeddedImage
	opacidad     float64
	tam          float64 // del texto, en px de una página A4; de la imagen, en partes de ella
	diagonal     bool
}

// bordeDePagina es el de todas las páginas, a media distancia del margen.
type bordeDePagina struct {
	trazo, color string
	ancho        float64 // px
}

// numeroAcotado lee un número de un atributo, entre esos topes; serie es el que no se entiende.
func numeroAcotado(v string, serie, minimo, maximo float64) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || math.IsNaN(n) {
		n = serie
	}
	return acotar(n, minimo, maximo)
}

func leerMarcaDeAgua(n *html.Node) *marcaDeAgua {
	m := &marcaDeAgua{
		texto: strings.TrimSpace(attr(n, "data-text")), color: cmp.Or(normalizeColor(attr(n, "data-color")), "94A3B8"),
		opacidad: numeroAcotado(attr(n, "data-opacity"), 0.15, 0.02, 1), diagonal: attr(n, "data-diagonal") == "1",
	}
	if attr(n, "data-kind") == "image" {
		m.imagen = (&ximage{src: attr(n, "data-image")}).embedded()
	}
	switch {
	case m.imagen != nil:
		m.tam = numeroAcotado(attr(n, "data-size"), 60, 10, 100) / 100
	case m.texto != "":
		m.tam = numeroAcotado(attr(n, "data-size"), 120, 24, 400)
	default:
		return nil
	}
	return m
}

func leerBordeDePagina(n *html.Node) *bordeDePagina {
	b := &bordeDePagina{
		trazo: attr(n, "data-style"), color: cmp.Or(normalizeColor(attr(n, "data-color")), tintaBanda),
		ancho: math.Round(numeroAcotado(attr(n, "data-width"), 0, 0, 12)),
	}
	if b.ancho == 0 {
		return nil
	}
	return b
}

// detras pinta la marca de agua y el borde de una página; nil si el documento no tiene.
func (p *pintorDocus) detras() func(pdfdoc.Folio) {
	marca, borde := p.doc.marca, p.doc.borde
	if marca == nil && borde == nil {
		return nil
	}
	return func(f pdfdoc.Folio) {
		if marca != nil {
			marca.pintar(p.d, f)
		}
		if borde != nil {
			borde.pintar(p.d, f)
		}
	}
}

func (m *marcaDeAgua) pintar(d *pdfdoc.Doc, f pdfdoc.Folio) {
	serie := paginaSerie()
	k := min(f.Ancho/serie.ancho, f.Alto/serie.alto) // se pensó para esa página
	x, y := f.Ancho/2, f.Alto/2
	g := pdfdoc.Grupo{Opacidad: m.opacidad}
	if m.diagonal {
		g.Matriz = pdfdoc.Matriz{math.Sqrt2 / 2, math.Sqrt2 / 2, -math.Sqrt2 / 2, math.Sqrt2 / 2, 0, 0}.Sobre(x, y)
	}
	d.Grupo(g, func() {
		if m.imagen == nil {
			tam := m.tam * k
			d.Dibujo("", x, y, "", pdfdoc.Rotulo{
				Fragmento: pdfdoc.Fragmento{Texto: m.texto, Negrita: true, Color: m.color}, Base: 0.35 * tam, Tam: tam, Alinear: pdfdoc.Centro,
			})
			return
		}
		w, h := float64(m.imagen.width), float64(m.imagen.height)
		cabe := min(serie.ancho*m.tam*k/w, serie.alto*m.tam*k/h)
		w, h = w*cabe, h*cabe
		_ = d.ColocarImagen(pdfdoc.Imagen{Datos: m.imagen.data, Ancho: w, Alto: h}, x-w/2, y+h/2) // sin ella, sin marca
	})
}

func (b *bordeDePagina) pintar(d *pdfdoc.Doc, f pdfdoc.Folio) {
	ancho, dentro := b.ancho*ptPorPx, f.Izquierda/2
	linea := func(grosor, a float64, trazo string) {
		a += dentro
		d.Marco(a, f.Alto-a, f.Ancho-2*a, f.Alto-2*a, pdfdoc.Borde{Grosor: grosor, Color: b.color, Opacidad: 1, Trazo: trazo})
	}
	rayas := func(v float64) string { return strconv.FormatFloat(v*ancho, 'f', 2, 64) }
	switch b.trazo {
	case "double":
		linea(ancho/3, ancho/6, "")
		linea(ancho/3, ancho*5/6, "")
	case "dashed":
		linea(ancho, ancho/2, rayas(3))
	case "dotted":
		linea(ancho, ancho/2, rayas(1))
	default:
		linea(ancho, ancho/2, "")
	}
}
