// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Texto con varios formatos (/RC, §12.7.3.4) dentro de un comentario /FreeText.
// Acrobat y Foxit guardan un XHTML con estilos por tramo (negrita, cursiva,
// subrayado, tachado, color, tamaño, familia y alineación por párrafo); antes
// solo se leía el tamaño y el color del primer elemento y todo el cuadro se
// pintaba igual.

type claveFuenteRica struct {
	familia byte // 'H' palo seco, 'T' remate, 'C' ancho fijo
	negrita bool
	cursiva bool
}

type estiloRicoAnot struct {
	tam       float64
	color     [3]float64
	fuente    claveFuenteRica
	subrayado bool
	tachado   bool
	subida    float64
}

type tramoRicoAnot struct {
	texto  string
	estilo estiloRicoAnot
}

type parrafoRicoAnot struct {
	tramos []tramoRicoAnot
	estilo estiloRicoAnot // para la altura de un párrafo vacío
	alinea int            // 0 izquierda, 1 centro, 2 derecha
}

type piezaLineaRica struct {
	texto  string
	estilo estiloRicoAnot
	ancho  float64
}

type lineaRicaAnot struct {
	piezas []piezaLineaRica
	ancho  float64
	maxTam float64
	alinea int
}

// leerTextoRicoAnot lee el XHTML de /RC (partiendo de /DS y del /DA) en párrafos
// con el estilo de cada tramo. Devuelve false si no hay /RC válido o no trae texto.
func (d *PDFDoc) leerTextoRicoAnot(ad pdfDict, tamDef float64, colorDef [3]float64, alineaDef int) ([]parrafoRicoAnot, bool) {
	rc := d.textoDe(ad["RC"])
	if rc == "" {
		return nil, false
	}
	raiz, err := leerXML([]byte(rc))
	if err != nil {
		return nil, false
	}
	base := estiloRicoAnot{
		tam:    tamDef,
		color:  colorDef,
		fuente: claveFuenteRica{familia: 'H'},
	}
	alinea := alineaDef
	aplicarCSSRico(d.textoDe(ad["DS"]), &base, &alinea)

	cuerpo := raiz.primero("body")
	if cuerpo == nil {
		cuerpo = raiz
	}
	lector := &lectorRicoAnot{
		actual: parrafoRicoAnot{estilo: base, alinea: alinea},
	}
	if cuerpo.local() == "body" {
		lector.elemento(cuerpo, base, 0)
	} else {
		lector.recorrer(cuerpo, base, 0)
	}
	if len(lector.actual.tramos) > 0 || len(lector.parrafos) == 0 {
		lector.cerrar()
	}

	hayTexto := false
	for i := range lector.parrafos {
		ts := lector.parrafos[i].tramos
		for len(ts) > 0 {
			ts[0].texto = strings.TrimLeft(ts[0].texto, " ")
			if ts[0].texto != "" {
				break
			}
			ts = ts[1:]
		}
		for len(ts) > 0 {
			last := len(ts) - 1
			ts[last].texto = strings.TrimRight(ts[last].texto, " ")
			if ts[last].texto != "" {
				break
			}
			ts = ts[:last]
		}
		lector.parrafos[i].tramos = ts
		if len(ts) > 0 {
			hayTexto = true
		}
	}
	if !hayTexto {
		return nil, false
	}
	return lector.parrafos, true
}

type lectorRicoAnot struct {
	parrafos []parrafoRicoAnot
	actual   parrafoRicoAnot
	runas    int
}

func (r *lectorRicoAnot) cerrar() {
	r.parrafos = append(r.parrafos, r.actual)
	r.actual = parrafoRicoAnot{estilo: r.actual.estilo, alinea: r.actual.alinea}
}

func (r *lectorRicoAnot) recorrer(n *nodoXML, est estiloRicoAnot, prof int) {
	if prof > maxFondoXFA {
		return
	}
	for _, h := range n.hijos {
		if r.runas >= maxRunasXFA {
			return
		}
		switch {
		case h.crudo:
		case h.nombre == "":
			texto := colapsarEspacios(h.texto)
			texto = recortarRunas(texto, maxRunasXFA-r.runas)
			r.runas += len(texto)
			if texto != "" {
				r.actual.tramos = append(r.actual.tramos, tramoRicoAnot{texto: texto, estilo: est})
			}
		default:
			r.elemento(h, est, prof)
		}
	}
}

func (r *lectorRicoAnot) elemento(h *nodoXML, est estiloRicoAnot, prof int) {
	hijo := est
	alinea := r.actual.alinea
	switch strings.ToLower(strings.TrimSpace(h.attr("dir"))) {
	case "rtl":
		alinea = 2
	case "ltr":
		alinea = 0
	}
	aplicarCSSRico(h.attr("style"), &hijo, &alinea)
	switch h.local() {
	case "br":
		r.cerrar()
		return
	case "b", "strong":
		hijo.fuente.negrita = true
	case "i", "em":
		hijo.fuente.cursiva = true
	case "u":
		hijo.subrayado = true
	case "s", "del", "strike":
		hijo.tachado = true
	case "sup":
		hijo.subida += hijo.tam * 0.35
		hijo.tam = math.Max(1, hijo.tam*0.65)
	case "sub":
		hijo.subida -= hijo.tam * 0.2
		hijo.tam = math.Max(1, hijo.tam*0.65)
	case "body":
		previa := r.actual.alinea
		r.actual.alinea, r.actual.estilo = alinea, hijo
		r.recorrer(h, hijo, prof+1)
		r.actual.alinea = previa
		return
	case "p", "div", "li", "h1", "h2", "h3", "h4", "h5", "h6":
		if len(r.actual.tramos) > 0 {
			r.cerrar()
		}
		previa := r.actual.alinea
		r.actual.alinea, r.actual.estilo = alinea, hijo
		r.recorrer(h, hijo, prof+1)
		r.cerrar()
		r.actual.alinea = previa
		return
	}
	r.recorrer(h, hijo, prof+1)
}

// aplicarCSSRico lee las propiedades CSS de un /DS o atributo style de /RC.
func aplicarCSSRico(style string, est *estiloRicoAnot, alinea *int) {
	if style == "" {
		return
	}
	var dir string
	vioAlinea := false
	for decl := range strings.SplitSeq(style, ";") {
		clave, valor, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		aplicarPropiedadCSSRico(strings.ToLower(strings.TrimSpace(clave)), strings.TrimSpace(valor), est, alinea, &vioAlinea, &dir)
	}
	if !vioAlinea {
		switch dir {
		case "rtl":
			*alinea = 2
		case "ltr":
			*alinea = 0
		}
	}
}

func aplicarPropiedadCSSRico(clave, valor string, est *estiloRicoAnot, alinea *int, vioAlinea *bool, dir *string) {
	switch clave {
	case "font":
		aplicarShorthandFontRico(valor, est)
	case "font-weight":
		aplicarPesoRico(valor, &est.fuente.negrita)
	case "font-style":
		aplicarCursivaRico(valor, &est.fuente.cursiva)
	case "font-size":
		if v, ok := tamanoCSSRico(valor, est.tam); ok {
			est.tam = v
		}
	case "font-family":
		est.fuente.familia = familiaCSSRico(valor)
	case "color":
		if c, ok := colorCSSRico(valor); ok {
			est.color = c
		}
	case "text-decoration":
		aplicarDecoracionRica(valor, est)
	case "text-align":
		aplicarAlineaRica(valor, alinea, vioAlinea)
	case "direction":
		*dir = strings.ToLower(valor)
	}
}

func aplicarDecoracionRica(valor string, est *estiloRicoAnot) {
	v := strings.ToLower(valor)
	if strings.Contains(v, "none") {
		est.subrayado, est.tachado = false, false
	}
	if strings.Contains(v, "underline") {
		est.subrayado = true
	}
	if strings.Contains(v, "line-through") {
		est.tachado = true
	}
}

func aplicarAlineaRica(valor string, alinea *int, vio *bool) {
	switch strings.ToLower(valor) {
	case "left", "justify":
		*alinea, *vio = 0, true
	case "center":
		*alinea, *vio = 1, true
	case "right":
		*alinea, *vio = 2, true
	}
}

func aplicarPesoRico(valor string, negrita *bool) {
	v := strings.ToLower(valor)
	switch {
	case v == "bold" || v == "bolder":
		*negrita = true
	case v == "normal" || v == "lighter":
		*negrita = false
	case len(v) == 3 && v[0] >= '1' && v[0] <= '9':
		*negrita = v >= "600"
	}
}

func aplicarCursivaRico(valor string, cursiva *bool) {
	switch strings.ToLower(valor) {
	case "italic", "oblique":
		*cursiva = true
	case "normal":
		*cursiva = false
	}
}

func aplicarShorthandFontRico(valor string, est *estiloRicoAnot) {
	campos := strings.Fields(valor)
	for i, tok := range campos {
		low := strings.ToLower(tok)
		if low == "bold" || low == "bolder" {
			est.fuente.negrita = true
			continue
		}
		if low == "italic" || low == "oblique" {
			est.fuente.cursiva = true
			continue
		}
		tamStr, _, _ := strings.Cut(tok, "/")
		if v, ok := tamanoCSSRico(tamStr, est.tam); ok {
			est.tam = v
			if i+1 < len(campos) {
				est.fuente.familia = familiaCSSRico(strings.Join(campos[i+1:], " "))
			}
			return
		}
	}
}

func tamanoCSSRico(valor string, actual float64) (float64, bool) {
	v := strings.ToLower(strings.TrimSpace(valor))
	var mul float64
	switch {
	case strings.HasSuffix(v, "pt"):
		v, mul = strings.TrimSuffix(v, "pt"), 1
	case strings.HasSuffix(v, "px"):
		v, mul = strings.TrimSuffix(v, "px"), 0.75
	case strings.HasSuffix(v, "em"):
		v, mul = strings.TrimSuffix(v, "em"), actual
	case strings.HasSuffix(v, "%"):
		v, mul = strings.TrimSuffix(v, "%"), actual/100
	default:
		return 0, false
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || math.IsNaN(n) || n*mul < 1 {
		return 0, false
	}
	return math.Min(n*mul, maxLetraXFA), true
}

func familiaCSSRico(valor string) byte {
	primera, _, _ := strings.Cut(valor, ",")
	primera = strings.Trim(strings.TrimSpace(primera), `'"`)
	return familiaXFA(primera)
}

var coloresCSSRico = map[string][3]float64{
	"black":   {0, 0, 0},
	"white":   {1, 1, 1},
	"red":     {1, 0, 0},
	"green":   {0, 0.5, 0},
	"lime":    {0, 1, 0},
	"blue":    {0, 0, 1},
	"yellow":  {1, 1, 0},
	"orange":  {1, 0.65, 0},
	"purple":  {0.5, 0, 0.5},
	"gray":    {0.5, 0.5, 0.5},
	"grey":    {0.5, 0.5, 0.5},
	"navy":    {0, 0, 0.5},
	"maroon":  {0.5, 0, 0},
	"teal":    {0, 0.5, 0.5},
	"cyan":    {0, 1, 1},
	"magenta": {1, 0, 1},
}

func colorCSSRico(valor string) ([3]float64, bool) {
	v := strings.ToLower(strings.TrimSpace(valor))
	if c, ok := coloresCSSRico[v]; ok {
		return c, true
	}
	if hex, ok := strings.CutPrefix(v, "#"); ok {
		return colorHexRico(hex)
	}
	if dentro, ok := strings.CutPrefix(v, "rgb("); ok {
		return colorRGBRico(strings.TrimSuffix(dentro, ")"))
	}
	if arr, ok := valorDeXFDF(valor, colorXFDF).(pdfArray); ok {
		return rgbDeMK(arr)
	}
	return [3]float64{}, false
}

func colorHexRico(hex string) ([3]float64, bool) {
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return [3]float64{}, false
	}
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return [3]float64{}, false
	}
	return [3]float64{float64(n>>16&0xFF) / 255, float64(n>>8&0xFF) / 255, float64(n&0xFF) / 255}, true
}

func colorRGBRico(dentro string) ([3]float64, bool) {
	partes := strings.Split(dentro, ",")
	if len(partes) != 3 {
		return [3]float64{}, false
	}
	var out [3]float64
	for i, p := range partes {
		c, ok := canalRGBRico(strings.TrimSpace(p))
		if !ok {
			return [3]float64{}, false
		}
		out[i] = c
	}
	return out, true
}

func canalRGBRico(p string) (float64, bool) {
	escala := 255.0
	if sin, pct := strings.CutSuffix(p, "%"); pct {
		p, escala = strings.TrimSpace(sin), 100
	}
	n, err := strconv.ParseFloat(p, 64)
	if err != nil {
		return 0, false
	}
	return math.Max(0, math.Min(1, n/escala)), true
}

func nombreBaseRico(c claveFuenteRica) string {
	v := 0
	if c.negrita {
		v |= 1
	}
	if c.cursiva {
		v |= 2
	}
	nombres, ok := nombresEstandarXFA[c.familia]
	if !ok {
		nombres = nombresEstandarXFA['H']
	}
	return nombres[v]
}

// bancoDeLetrasRicas gestiona una letraAnot por variante tipográfica usada en el /RC.
type bancoDeLetrasRicas struct {
	l        *lienzo
	incrusta bool
	textos   map[claveFuenteRica]string
	letras   map[claveFuenteRica]*letraAnot
	nombres  map[claveFuenteRica]string
	orden    []claveFuenteRica
}

func nuevoBancoRico(l *lienzo, muestra *letraAnot, parrafos []parrafoRicoAnot) *bancoDeLetrasRicas {
	incrusta := muestra != nil && muestra.sub != nil && muestra.visor == nil
	b := &bancoDeLetrasRicas{
		l:        l,
		incrusta: incrusta,
		textos:   map[claveFuenteRica]string{},
		letras:   map[claveFuenteRica]*letraAnot{},
		nombres:  map[claveFuenteRica]string{},
	}
	for _, p := range parrafos {
		for _, t := range p.tramos {
			b.textos[t.estilo.fuente] += t.texto
		}
	}
	return b
}

func (b *bancoDeLetrasRicas) letraDe(c claveFuenteRica) (*letraAnot, string) {
	if le, ok := b.letras[c]; ok {
		return le, b.nombres[c]
	}
	nombre := "SytueAnotF"
	if len(b.orden) > 0 {
		nombre = fmt.Sprintf("SytueAnotF%d", len(b.orden))
	}
	parecida := &fuentePDF{
		negrita:   c.negrita,
		italica:   c.cursiva,
		conRemate: c.familia == 'T',
	}
	var le *letraAnot
	if b.incrusta {
		le = letraParecida(parecida)
	} else {
		txt := b.textos[c]
		if !strings.ContainsFunc(txt, fueraDeWinAnsi) || b.l.aplanarSinIncrustar {
			le = &letraAnot{cod: &codificacionAnot{}, base: nombreBaseRico(c)}
		} else {
			le = b.l.letraParaRedibujarComo(txt, parecida)
		}
	}
	b.letras[c] = le
	b.nombres[c] = nombre
	b.orden = append(b.orden, c)
	return le, nombre
}

func (b *bancoDeLetrasRicas) medir(s string, est estiloRicoAnot) float64 {
	le, _ := b.letraDe(est.fuente)
	return le.ancho(s, est.tam)
}

func (b *bancoDeLetrasRicas) recursos() (pdfDict, map[string]*letraAnot) {
	fuentes := pdfDict{}
	porNombre := map[string]*letraAnot{}
	for _, c := range b.orden {
		n := b.nombres[c]
		le := b.letras[c]
		fuentes[pdfName(n)] = le.fuente()
		porNombre[n] = le
	}
	return fuentes, porNombre
}

// partirParrafosRicos parte cada párrafo en líneas sin separar palabras partidas
// entre varios <span> de distinto formato (p. ej. <span>Conf</span><span>orme</span>).
func (b *bancoDeLetrasRicas) partirParrafosRicos(parrafos []parrafoRicoAnot, corte float64) []lineaRicaAnot {
	lineas := make([]lineaRicaAnot, 0, len(parrafos))
	for _, p := range parrafos {
		pr := partidorRico{banco: b, corte: corte, parrafo: p, actual: lineaRicaAnot{alinea: p.alinea}}
		lineas = append(lineas, pr.partir()...)
	}
	return lineas
}

type partidorRico struct {
	banco        *bancoDeLetrasRicas
	corte        float64
	parrafo      parrafoRicoAnot
	lineas       []lineaRicaAnot
	actual       lineaRicaAnot
	espPendiente *estiloRicoAnot
	palabra      []piezaLineaRica
	anchoPalabra float64
}

func (pr *partidorRico) partir() []lineaRicaAnot {
	for _, t := range pr.parrafo.tramos {
		pr.tramo(t)
	}
	pr.volcarPalabra()
	pr.cerrarLinea()
	return pr.lineas
}

func (pr *partidorRico) tramo(t tramoRicoAnot) {
	inicio := -1
	for i, r := range t.texto {
		if r == ' ' {
			if inicio >= 0 {
				pr.sumarTrozoPalabra(t.texto[inicio:i], t.estilo)
				inicio = -1
			}
			pr.volcarPalabra()
			est := t.estilo
			pr.espPendiente = &est
			continue
		}
		if inicio < 0 {
			inicio = i
		}
	}
	if inicio >= 0 {
		pr.sumarTrozoPalabra(t.texto[inicio:], t.estilo)
	}
}

func (pr *partidorRico) sumarTrozoPalabra(s string, est estiloRicoAnot) {
	w := pr.banco.medir(s, est)
	pr.palabra = append(pr.palabra, piezaLineaRica{texto: s, estilo: est, ancho: w})
	pr.anchoPalabra += w
}

func (pr *partidorRico) cerrarLinea() {
	maxTam := pr.parrafo.estilo.tam
	if len(pr.actual.piezas) > 0 {
		maxTam = 0
		for _, pz := range pr.actual.piezas {
			maxTam = math.Max(maxTam, pz.estilo.tam)
		}
	}
	pr.actual.maxTam = maxTam
	pr.lineas = append(pr.lineas, pr.actual)
	pr.actual = lineaRicaAnot{alinea: pr.parrafo.alinea}
	pr.espPendiente = nil
}

func (pr *partidorRico) anadirPieza(texto string, est estiloRicoAnot, w float64) {
	if n := len(pr.actual.piezas); n > 0 && pr.actual.piezas[n-1].estilo == est {
		pr.actual.piezas[n-1].texto += texto
		pr.actual.piezas[n-1].ancho += w
	} else {
		pr.actual.piezas = append(pr.actual.piezas, piezaLineaRica{texto: texto, estilo: est, ancho: w})
	}
	pr.actual.ancho += w
}

func (pr *partidorRico) volcarPalabra() {
	if len(pr.palabra) == 0 {
		return
	}
	espW := 0.0
	if pr.espPendiente != nil && len(pr.actual.piezas) > 0 {
		espW = pr.banco.medir(" ", *pr.espPendiente)
	}
	if pr.corte > 0 && len(pr.actual.piezas) > 0 && pr.actual.ancho+espW+pr.anchoPalabra > pr.corte+0.01 {
		pr.cerrarLinea()
		espW = 0
	}
	if espW > 0 {
		pr.anadirPieza(" ", *pr.espPendiente, espW)
	}
	pr.espPendiente = nil
	if pr.corte <= 0 || pr.anchoPalabra <= pr.corte+0.01 || len(pr.actual.piezas) > 0 && pr.actual.ancho+pr.anchoPalabra <= pr.corte+0.01 {
		for _, pz := range pr.palabra {
			pr.anadirPieza(pz.texto, pz.estilo, pz.ancho)
		}
	} else {
		pr.romperPalabra()
	}
	pr.palabra = pr.palabra[:0]
	pr.anchoPalabra = 0
}

func (pr *partidorRico) romperPalabra() {
	for _, pz := range pr.palabra {
		for _, r := range pz.texto {
			s := string(r)
			wr := pr.banco.medir(s, pz.estilo)
			if len(pr.actual.piezas) > 0 && pr.actual.ancho+wr > pr.corte+0.01 {
				pr.cerrarLinea()
			}
			pr.anadirPieza(s, pz.estilo, wr)
		}
	}
}

type rayaRicaAnot struct {
	x0, x1, y, grosor float64
	color             [3]float64
}

// dibujarTextoRicoAnot dibuja los párrafos con varios formatos de un /FreeText
// en `a.Rect`, pintando cada tramo con su fuente, tamaño, color, subrayado y tachado.
func (l *lienzo) dibujarTextoRicoAnot(a Anotacion, parrafos []parrafoRicoAnot, muestra *letraAnot) ([]byte, pdfDict, map[string]*letraAnot) {
	var b strings.Builder
	recursos := pdfDict{"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto()}}
	b.WriteString(a.opaca(recursos))
	dibujarFondoRico(&b, a)

	margen, baseFactor := 4.0, 1.0
	if a.ajena {
		margen, baseFactor = 2, 0.8
	}
	ancho := a.Rect[2] - a.Rect[0] - 2*margen
	corte := ancho
	if a.ajena {
		corte *= 1.1
	}

	banco := nuevoBancoRico(l, muestra, parrafos)
	lineas := banco.partirParrafosRicos(parrafos, corte)
	if len(lineas) == 0 {
		return []byte(b.String()), recursos, nil
	}
	estrecha := factorEstrecharRico(lineas, ancho)
	y := a.Rect[3] - margen - baseFactor*lineas[0].maxTam
	var rayas []rayaRicaAnot
	for i, ln := range lineas {
		if i > 0 {
			y -= saltoDeRenglon * ln.maxTam
		}
		rayas = dibujarLineaRica(&b, banco, ln, a.Rect[0]+margen, y, ancho, estrecha, rayas)
	}
	trazarRayasRicas(&b, rayas)

	fuentes, porNombre := banco.recursos()
	if len(fuentes) > 0 {
		recursos["Font"] = fuentes
	}
	return []byte(b.String()), recursos, porNombre
}

func dibujarFondoRico(b *strings.Builder, a Anotacion) {
	if a.ColorInterior == nil {
		return
	}
	c := *a.ColorInterior
	fmt.Fprintf(b, "%s %s %s rg %s %s %s %s re f\n",
		numPDF(c[0]), numPDF(c[1]), numPDF(c[2]),
		numPDF(a.Rect[0]), numPDF(a.Rect[1]),
		numPDF(a.Rect[2]-a.Rect[0]), numPDF(a.Rect[3]-a.Rect[1]))
}

func factorEstrecharRico(lineas []lineaRicaAnot, ancho float64) float64 {
	masLarga := 0.0
	for _, ln := range lineas {
		masLarga = math.Max(masLarga, ln.ancho)
	}
	if ancho > 0 && masLarga > ancho {
		return ancho / masLarga
	}
	return 1
}

func dibujarLineaRica(b *strings.Builder, banco *bancoDeLetrasRicas, ln lineaRicaAnot, x0, y, ancho, estrecha float64, rayas []rayaRicaAnot) []rayaRicaAnot {
	if len(ln.piezas) == 0 {
		return rayas
	}
	x := x0 + float64(ln.alinea)/2*(ancho-estrecha*ln.ancho)
	b.WriteString("BT\n")
	if estrecha < 1 {
		b.WriteString(numPDF(100*estrecha) + " Tz\n")
	}
	var ultFuente string
	var ultTam float64
	var ultColor [3]float64
	tieneColor := false
	for _, pz := range ln.piezas {
		le, nomFuente := banco.letraDe(pz.estilo.fuente)
		if !tieneColor || pz.estilo.color != ultColor {
			fmt.Fprintf(b, "%s %s %s rg\n", numPDF(pz.estilo.color[0]), numPDF(pz.estilo.color[1]), numPDF(pz.estilo.color[2]))
			ultColor, tieneColor = pz.estilo.color, true
		}
		if nomFuente != ultFuente || pz.estilo.tam != ultTam {
			fmt.Fprintf(b, "/%s %s Tf\n", nomFuente, numPDF(pz.estilo.tam))
			ultFuente, ultTam = nomFuente, pz.estilo.tam
		}
		yPieza := y + pz.estilo.subida
		fmt.Fprintf(b, "1 0 0 1 %s %s Tm %s Tj\n", numPDF(x), numPDF(yPieza), le.tj(pz.texto))
		wDib := estrecha * pz.ancho
		grosor := math.Max(0.5, pz.estilo.tam*0.06)
		if pz.estilo.subrayado {
			rayas = append(rayas, rayaRicaAnot{x, x + wDib, yPieza - pz.estilo.tam*0.12, grosor, pz.estilo.color})
		}
		if pz.estilo.tachado {
			rayas = append(rayas, rayaRicaAnot{x, x + wDib, yPieza + pz.estilo.tam*0.30, grosor, pz.estilo.color})
		}
		x += wDib
	}
	if estrecha < 1 {
		b.WriteString("100 Tz\n")
	}
	b.WriteString("ET\n")
	return rayas
}

func trazarRayasRicas(b *strings.Builder, rayas []rayaRicaAnot) {
	if len(rayas) == 0 {
		return
	}
	b.WriteString("q [] 0 d 0 J\n")
	for _, r := range rayas {
		fmt.Fprintf(b, "%s %s %s RG %s w %s %s m %s %s l S\n",
			numPDF(r.color[0]), numPDF(r.color[1]), numPDF(r.color[2]),
			numPDF(r.grosor), numPDF(r.x0), numPDF(r.y), numPDF(r.x1), numPDF(r.y))
	}
	b.WriteString("Q\n")
}

// tieneVariosFormatos dice si /RC aporta más formato que un texto uniforme
// (negrita, cursiva, subrayado, tachado, distinta familia, varios estilos o alineaciones).
func tieneVariosFormatos(parrafos []parrafoRicoAnot, alineaDef int) bool {
	primero := true
	var ref estiloRicoAnot
	for _, p := range parrafos {
		if p.alinea != alineaDef {
			return true
		}
		for _, t := range p.tramos {
			e := t.estilo
			if e.fuente.negrita || e.fuente.cursiva || e.fuente.familia != 'H' || e.subrayado || e.tachado || e.subida != 0 {
				return true
			}
			if primero {
				ref, primero = e, false
			} else if e != ref {
				return true
			}
		}
	}
	return false
}

// escribirLetrasRicas incrusta en el ensamblador cada subconjunto de letras usado
// por un comentario con varios formatos.
func (e *PDFEnsamblador) escribirLetrasRicas(letras map[string]*letraAnot, recursos pdfDict) bool {
	if len(letras) == 0 {
		return true
	}
	fuentes, _ := recursos["Font"].(pdfDict)
	if fuentes == nil {
		fuentes = pdfDict{}
		recursos["Font"] = fuentes
	}
	nombres := make([]string, 0, len(letras))
	for k := range letras {
		nombres = append(nombres, k)
	}
	slices.Sort(nombres)
	for _, k := range nombres {
		le := letras[k]
		if le == nil || le.sub == nil || le.sub.Vacio() {
			continue
		}
		num, err := le.sub.Escribir(escritorDeFuente{e})
		if err != nil {
			return false
		}
		fuentes[pdfName(k)] = pdfRef{Num: num}
	}
	return true
}
