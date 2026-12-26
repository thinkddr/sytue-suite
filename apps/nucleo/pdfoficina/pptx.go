// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Un PPTX: una diapositiva por hoja, con cada cosa donde estaba (ECMA-376, PresentationML). El
// orden de los elementos es el del esquema: PowerPoint no abre un fichero que los lleve en otro.

const (
	espaciosPML = ` xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="` + relaciones +
		`" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`
	tipoPML = "application/vnd.openxmlformats-officedocument.presentationml."

	// Lo que puede medir una diapositiva, de una pulgada a 56, en puntos.
	minDiapositiva = 72
	maxDiapositiva = 56 * 72
)

func escribirPPTX(d Documento, op Opciones) ([]byte, error) {
	p := nuevoPaquete()
	ancho, alto := 960.0, 540.0
	if len(d.Hojas) > 0 {
		ancho, alto = medidaDeDiapositiva(d.Hojas[0].Ancho), medidaDeDiapositiva(d.Hojas[0].Alto)
	}
	var raiz, pres enlaces
	raiz.a("officeDocument", "ppt/presentation.xml", false)
	raiz.a("http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties", "docProps/core.xml", false)
	p.parte("_rels/.rels", "", raiz.parte())
	p.propiedades(d)

	patron := pres.a("slideMaster", "slideMasters/slideMaster1.xml", false)
	pres.a("theme", "theme/theme1.xml", false)
	numeros := map[int]int{}
	for i, h := range d.Hojas {
		numeros[h.Numero] = i + 1
	}
	var ids strings.Builder
	for i, h := range d.Hojas {
		s := &diapositiva{p: p, h: h, numeros: numeros, idioma: idiomaValido(d.Idioma), sinImagenes: op.SinImagenes, contadas: map[int]int{}}
		s.k = min(ancho/max(h.Ancho, 1), alto/max(h.Alto, 1))
		s.dx, s.dy = (ancho-h.Ancho*s.k)/2, (alto-h.Alto*s.k)/2
		n := strconv.Itoa(i + 1)
		p.parte("ppt/slides/slide"+n+".xml", tipoPML+"slide+xml", s.xml())
		p.parte("ppt/slides/_rels/slide"+n+".xml.rels", "", s.rels.parte())
		ids.WriteString(`<p:sldId id="` + strconv.Itoa(256+i) + `" r:id="` + pres.a("slide", "slides/slide"+n+".xml", false) + `"/>`)
	}
	lista := ""
	if len(d.Hojas) > 0 {
		lista = `<p:sldIdLst>` + ids.String() + `</p:sldIdLst>`
	}
	p.parte("ppt/presentation.xml", tipoPML+"presentation.main+xml", `<p:presentation`+espaciosPML+`>`+
		`<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="`+patron+`"/></p:sldMasterIdLst>`+lista+
		`<p:sldSz cx="`+emu(ancho)+`" cy="`+emu(alto)+`"/><p:notesSz cx="6858000" cy="9144000"/></p:presentation>`)
	p.parte("ppt/_rels/presentation.xml.rels", "", pres.parte())
	p.patronDeDiapositivas(ancho, alto)
	return p.cerrar()
}

func medidaDeDiapositiva(pt float64) float64 {
	return min(max(pt, minDiapositiva), maxDiapositiva)
}

// patronDeDiapositivas escribe el tema, el patrón y sus dos diseños: en blanco y con título.
func (p *paquete) patronDeDiapositivas(ancho, alto float64) {
	titulo := `<p:sp><p:nvSpPr><p:cNvPr id="2" name="Title 1"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr>` +
		`<p:spPr>` + marcoDML(ancho*0.05, alto*0.05, ancho*0.9, alto*0.15, 0) + rectangulo + `</p:spPr>` +
		`<p:txBody>` + cuerpoDML + `<a:lstStyle/><a:p><a:endParaRPr/></a:p></p:txBody></p:sp>`
	var delPatron enlaces
	var disenos strings.Builder
	for i, x := range []struct{ nombre, tipo, formas string }{{"Blank", "blank", ""}, {"Title Only", "titleOnly", titulo}} {
		n := strconv.Itoa(i + 1)
		var suyos enlaces
		suyos.a("slideMaster", "../slideMasters/slideMaster1.xml", false)
		p.parte("ppt/slideLayouts/slideLayout"+n+".xml", tipoPML+"slideLayout+xml", `<p:sldLayout`+espaciosPML+` type="`+x.tipo+`" preserve="1">`+
			`<p:cSld name="`+x.nombre+`">`+arbolDeFormas(x.formas)+`</p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`)
		p.parte("ppt/slideLayouts/_rels/slideLayout"+n+".xml.rels", "", suyos.parte())
		disenos.WriteString(`<p:sldLayoutId id="` + strconv.Itoa(2147483649+i) + `" r:id="` + delPatron.a("slideLayout", "../slideLayouts/slideLayout"+n+".xml", false) + `"/>`)
	}
	delPatron.a("theme", "../theme/theme1.xml", false)
	p.parte("ppt/slideMasters/slideMaster1.xml", tipoPML+"slideMaster+xml", `<p:sldMaster`+espaciosPML+`>`+
		`<p:cSld><p:bg><p:bgPr><a:solidFill><a:schemeClr val="bg1"/></a:solidFill><a:effectLst/></p:bgPr></p:bg>`+arbolDeFormas(titulo)+`</p:cSld>`+
		`<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>`+
		`<p:sldLayoutIdLst>`+disenos.String()+`</p:sldLayoutIdLst>`+
		`<p:txStyles><p:titleStyle><a:lvl1pPr><a:buNone/><a:defRPr sz="2400"><a:solidFill><a:schemeClr val="tx1"/></a:solidFill><a:latin typeface="+mj-lt"/></a:defRPr></a:lvl1pPr></p:titleStyle><p:bodyStyle/><p:otherStyle/></p:txStyles></p:sldMaster>`)
	p.parte("ppt/slideMasters/_rels/slideMaster1.xml.rels", "", delPatron.parte())
	p.parte("ppt/theme/theme1.xml", "application/vnd.openxmlformats-officedocument.theme+xml", temaDML())
}

func temaDML() string {
	var colores strings.Builder
	for _, c := range [][2]string{
		{"dk1", "000000"},
		{"lt1", "FFFFFF"},
		{"dk2", "44546A"},
		{"lt2", "E7E6E6"},
		{"accent1", "4472C4"},
		{"accent2", "ED7D31"},
		{"accent3", "A5A5A5"},
		{"accent4", "FFC000"},
		{"accent5", "5B9BD5"},
		{"accent6", "70AD47"},
		{"hlink", "0563C1"},
		{"folHlink", "954F72"},
	} {
		colores.WriteString(`<a:` + c[0] + `><a:srgbClr val="` + c[1] + `"/></a:` + c[0] + `>`)
	}
	letra := `<a:latin typeface="Arial"/><a:ea typeface=""/><a:cs typeface=""/>`
	const liso = `<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>`
	const tres = liso + liso + liso
	linea := `<a:ln w="6350">` + liso + `</a:ln>`
	efecto := `<a:effectStyle><a:effectLst/></a:effectStyle>`
	return `<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Sytue"><a:themeElements>` +
		`<a:clrScheme name="Sytue">` + colores.String() + `</a:clrScheme>` +
		`<a:fontScheme name="Sytue"><a:majorFont>` + letra + `</a:majorFont><a:minorFont>` + letra + `</a:minorFont></a:fontScheme>` +
		`<a:fmtScheme name="Sytue"><a:fillStyleLst>` + tres + `</a:fillStyleLst><a:lnStyleLst>` + strings.Repeat(linea, 3) + `</a:lnStyleLst>` +
		`<a:effectStyleLst>` + strings.Repeat(efecto, 3) + `</a:effectStyleLst><a:bgFillStyleLst>` + tres + `</a:bgFillStyleLst></a:fmtScheme></a:themeElements></a:theme>`
}

const (
	rectangulo = `<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`
	cuerpoDML  = `<a:bodyPr wrap="square" lIns="0" tIns="0" rIns="0" bIns="0" anchor="t"><a:noAutofit/></a:bodyPr>`
	// decorativa la salta un lector de pantalla.
	decorativa = `<a:extLst><a:ext uri="{C183D7F6-B498-43B3-948B-1728B52AA6E4}">` +
		`<adec:decorative xmlns:adec="http://schemas.microsoft.com/office/drawing/2017/decorative" val="1"/></a:ext></a:extLst>`
	// colorPropio deja a un enlace el color de su texto.
	colorPropio = `<a:extLst><a:ext uri="{A12FA001-AC4F-418D-AE19-62706E023703}">` +
		`<ahyp:hlinkClr xmlns:ahyp="http://schemas.microsoft.com/office/drawing/2018/hyperlinkcolor" val="tx"/></a:ext></a:extLst>`
)

func arbolDeFormas(formas string) string {
	return `<p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>` + formas + `</p:spTree>`
}

// marcoDML es dónde va algo, en puntos de la diapositiva.
func marcoDML(x, y, ancho, alto, giro float64) string {
	rot := ""
	if g := math.Mod(math.Mod(giro, 360)+360, 360); g != 0 {
		rot = ` rot="` + entero(g*60000) + `"`
	}
	return `<a:xfrm` + rot + `>` + sitioDML(x, y, ancho, alto) + `</a:xfrm>`
}

func sitioDML(x, y, ancho, alto float64) string {
	return `<a:off x="` + emu(x) + `" y="` + emu(y) + `"/><a:ext cx="` + emu(max(ancho, 0)) + `" cy="` + emu(max(alto, 0)) + `"/>`
}

func rellenoDML(color string) string {
	return `<a:solidFill><a:srgbClr val="` + cmp.Or(escapar(color), "000000") + `"/></a:solidFill>`
}

// diapositiva es una hoja escribiéndose.
type diapositiva struct {
	p    *paquete
	h    Hoja
	rels enlaces
	b    strings.Builder
	// k, dx y dy llevan de la hoja a la diapositiva.
	k, dx, dy float64
	// numeros es qué diapositiva es cada página del PDF.
	numeros     map[int]int
	idioma      string
	sinImagenes bool
	formas      int
	// contadas es por qué letra va la lista de cada nivel.
	contadas map[int]int
}

func (s *diapositiva) x(v float64) float64 { return v*s.k + s.dx }
func (s *diapositiva) y(v float64) float64 { return v*s.k + s.dy }

func (s *diapositiva) xml() string {
	titulo := s.titulo()
	diseno := "1"
	if titulo >= 0 {
		diseno = "2"
	}
	s.rels.a("slideLayout", "../slideLayouts/slideLayout"+diseno+".xml", false)
	for _, z := range s.h.Fondo {
		if z.Clase == Recuadro {
			s.recuadro(z)
		} else {
			s.figura(z, true)
		}
	}
	for i, z := range s.h.Piezas {
		s.pieza(z, i == titulo)
	}
	return `<p:sld` + espaciosPML + `><p:cSld>` + arbolDeFormas(s.b.String()) + `</p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`
}

// titulo es la pieza que da nombre a la diapositiva: de las de nivel más alto, la de más arriba.
// -1, si no hay ninguna.
func (s *diapositiva) titulo() int {
	en := -1
	for i, z := range s.h.Piezas {
		if z.Clase != Titulo || z.Papel != "" || strings.TrimSpace(z.Texto()) == "" {
			continue
		}
		if en < 0 || z.Nivel < s.h.Piezas[en].Nivel || z.Nivel == s.h.Piezas[en].Nivel && z.Caja[1] < s.h.Piezas[en].Caja[1] {
			en = i
		}
	}
	return en
}

func (s *diapositiva) pieza(z Pieza, titulo bool) {
	switch z.Clase {
	case Tabla:
		s.tabla(z)
	case Figura:
		s.figura(z, false)
	case Recuadro:
		s.recuadro(z)
	default:
		s.texto(z, titulo)
	}
}

// nombre es el identificador de una forma, con lo que se lee de ella; mas va dentro.
func (s *diapositiva) nombre(que, alt, mas string) string {
	s.formas++
	n := strconv.Itoa(s.formas)
	d := ""
	if alt != "" {
		d = ` descr="` + escapar(alt) + `"`
	}
	return `<p:cNvPr id="` + strconv.Itoa(s.formas+1) + `" name="` + que + ` ` + n + `"` + d + `>` + mas + `</p:cNvPr>`
}

func (s *diapositiva) recuadro(z Pieza) {
	relleno, borde := `<a:noFill/>`, `<a:ln><a:noFill/></a:ln>`
	if z.Relleno != "" {
		relleno = rellenoDML(z.Relleno)
	}
	if z.Borde.Grosor > 0 {
		borde = `<a:ln w="` + emu(z.Borde.Grosor*s.k) + `">` + rellenoDML(z.Borde.Color) + `<a:miter lim="800000"/></a:ln>`
	}
	s.b.WriteString(`<p:sp><p:nvSpPr>` + s.nombre("Rectangle", "", decorativa) + `<p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr>` +
		marcoDML(s.x(z.Caja[0]), s.y(z.Caja[1]), z.Caja.Ancho()*s.k, z.Caja.Alto()*s.k, 0) + rectangulo + relleno + borde + `</p:spPr></p:sp>`)
}

func (s *diapositiva) figura(z Pieza, fondo bool) {
	if z.Imagen == nil || s.sinImagenes {
		return
	}
	id := s.rels.a("image", "../media/"+s.p.medio("ppt/media", z.Imagen), false)
	mas := ""
	if fondo {
		mas = decorativa
	}
	s.b.WriteString(`<p:pic><p:nvPicPr>` + s.nombre("Picture", z.Alt, mas) + `<p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>` +
		`<p:blipFill><a:blip r:embed="` + id + `"/><a:stretch><a:fillRect/></a:stretch></p:blipFill><p:spPr>` +
		marcoDML(s.x(z.Caja[0]), s.y(z.Caja[1]), z.Caja.Ancho()*s.k, z.Caja.Alto()*s.k, 0) + rectangulo + `</p:spPr></p:pic>`)
}

const (
	// bajo es lo que queda por debajo del renglón base, en partes del tamaño de la letra: lo que
	// tienen las de siempre, y casi todas las demás.
	bajo = 0.21
	// unRenglon es lo que ocupa el que va solo.
	unRenglon = 1.2
)

// tam es el de la letra más grande de la pieza.
func (z Pieza) tam() float64 {
	t := 0.0
	for _, x := range z.Tramos {
		t = max(t, x.Letra.Tam)
	}
	return cmp.Or(t, 12)
}

func (z Pieza) renglones() float64 { return float64(max(z.Renglones, 1)) }

// interlineado es lo que baja cada renglón de la pieza.
func (z Pieza) interlineado() float64 {
	if z.Renglones > 1 && z.Interlineado > 0 {
		return z.Interlineado
	}
	return unRenglon * z.tam()
}

// arriba es dónde empieza el cuadro para que el primer renglón base caiga en su sitio.
func (z Pieza) arriba() float64 {
	if z.Base == 0 {
		return z.Caja[1]
	}
	return z.Base - z.interlineado() + bajo*z.tam()
}

// deMas es lo que se ensancha el cuadro: sin la misma letra, un renglón que cabía justo saltaría.
func (z Pieza) deMas(ancho float64) float64 {
	switch {
	case z.renglones() == 1:
		return 0.15*ancho + z.tam()
	case z.Alinear == Justificado:
		return 1
	}
	return 0.02 * ancho
}

// texto pone la pieza en un cuadro, que se gira alrededor de su centro.
func (s *diapositiva) texto(z Pieza, titulo bool) {
	if strings.TrimSpace(z.Texto()) == "" {
		return
	}
	ancho, alto := z.Caja.Ancho(), z.renglones()*z.interlineado()
	x, y := z.Caja[0], z.arriba()
	sen, cos := math.Sincos(z.Giro * math.Pi / 180)
	if z.Giro != 0 {
		// La caja es la de lo girado: su ancho y su alto son los del cuadro, repartidos.
		if math.Abs(cos) > math.Abs(sen) {
			ancho = (z.Caja.Ancho() - alto*math.Abs(sen)) / math.Abs(cos)
		} else {
			ancho = (z.Caja.Alto() - alto*math.Abs(cos)) / math.Abs(sen)
		}
		ancho = max(ancho, 0)
		x, y = (z.Caja[0]+z.Caja[2]-ancho)/2, (z.Caja[1]+z.Caja[3]-alto)/2
	}
	mas := z.deMas(ancho)
	// El cuadro crece por donde el texto no empieza.
	corre := 0.0
	switch z.Alinear {
	case Izquierda, Justificado:
		corre = mas / 2
	case Derecha:
		corre = -mas / 2
	case Centro:
	}
	x, y = x-mas/2+corre*cos, y+corre*sen

	que, marca := `<p:cNvSpPr txBox="1"/><p:nvPr/>`, "TextBox"
	if titulo {
		que, marca = `<p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="title"/></p:nvPr>`, "Title"
	}
	s.b.WriteString(`<p:sp><p:nvSpPr>` + s.nombre(marca, "", "") + que + `</p:nvSpPr><p:spPr>` +
		marcoDML(s.x(x), s.y(y), (ancho+mas)*s.k, alto*s.k, z.Giro) + rectangulo + `<a:noFill/></p:spPr><p:txBody>` + cuerpoDML + `<a:lstStyle/>` +
		s.parrafo(z, hueco{interlineado: z.interlineado(), tope: ancho}) + `</p:txBody></p:sp>`)
}

// hueco es cómo se separa un párrafo de lo que tiene alrededor en su cuadro.
type hueco struct {
	interlineado, antes, izquierda float64
	// tope es hasta dónde llega, para lo que va contra la derecha.
	tope float64
}

func (s *diapositiva) centesimas(pt float64) string {
	return entero(min(max(pt*s.k*100, 0), 158400))
}

func (s *diapositiva) parrafo(z Pieza, h hueco) string {
	marca, antes, saliente := s.signo(z)
	izquierda, primera := h.izquierda+max(0, -z.Primera), z.Primera
	if saliente > 0 {
		izquierda, primera = h.izquierda+saliente, -saliente
	}
	alinear := map[Alineacion]string{Centro: "ctr", Derecha: "r", Justificado: "just"}[z.Alinear]
	atributos := ` algn="` + cmp.Or(alinear, "l") + `"`
	// Sin sangría no se dice que es cero: LibreOffice dejaría de mirar los tabuladores.
	if izquierda > 0 || primera != 0 {
		atributos = ` marL="` + emu(max(izquierda, 0)*s.k) + `" indent="` + emu(primera*s.k) + `"` + atributos
	}
	if z.Clase == Elemento {
		atributos += ` lvl="` + strconv.Itoa(min(max(z.Nivel, 0), 8)) + `"`
	}
	if z.rtl(s.h.RTL) {
		atributos += ` rtl="1"`
	}
	var b strings.Builder
	b.WriteString(`<a:p><a:pPr` + atributos + `><a:lnSpc><a:spcPts val="` + s.centesimas(h.interlineado) + `"/></a:lnSpc>` +
		`<a:spcBef><a:spcPts val="` + s.centesimas(h.antes) + `"/></a:spcBef><a:spcAft><a:spcPts val="0"/></a:spcAft>` + marca)
	if z.Clase == Entrada {
		b.WriteString(`<a:tabLst><a:tab pos="` + emu(h.tope*s.k) + `" algn="r"/></a:tabLst>`)
	}
	b.WriteString(`</a:pPr>`)
	if antes != "" && len(z.Tramos) > 0 {
		s.tramo(&b, Tramo{Texto: antes, Letra: z.Tramos[0].Letra})
	}
	for _, t := range z.Tramos {
		s.tramo(&b, t)
	}
	b.WriteString(`</a:p>`)
	return b.String()
}

// rtl dice si se lee de derecha a izquierda: lo dice su primera letra y, si no tiene, la hoja.
func (z Pieza) rtl(hoja bool) bool {
	for _, r := range z.Texto() {
		if unicode.In(r, unicode.Hebrew, unicode.Arabic, unicode.Syriac, unicode.Thaana, unicode.Nko) {
			return true
		}
		if unicode.IsLetter(r) {
			return false
		}
	}
	return hoja
}

// signo es el de un elemento de una lista: como viñeta o número de verdad o, si no hay ninguno
// como él, escrito delante. Lo de detrás empieza a esa distancia.
func (s *diapositiva) signo(z Pieza) (marca, escrito string, saliente float64) {
	signo := strings.TrimSpace(z.Signo)
	if z.Clase != Elemento || signo == "" {
		return `<a:buNone/>`, "", 0
	}
	saliente = -z.Primera
	if saliente <= 0 {
		saliente = 1.5 * z.tam()
	}
	if tipo, n := numeracion(signo, s.contadas[z.Nivel]); tipo != "" {
		s.contadas[z.Nivel] = n
		return `<a:buFontTx/><a:buAutoNum type="` + tipo + `" startAt="` + strconv.Itoa(n) + `"/>`, "", saliente
	}
	if r := []rune(signo); len(r) == 1 && !unicode.IsLetter(r[0]) && !unicode.IsNumber(r[0]) {
		if unicode.Is(unicode.Co, r[0]) { // de una letra de símbolos, que quien lo abra no tiene
			signo = "•"
		}
		return `<a:buFont typeface="Arial"/><a:buChar char="` + escapar(signo) + `"/>`, "", saliente
	}
	return `<a:buNone/>`, signo + "\t", saliente
}

// numeracion es la de PowerPoint que da ese signo, y por qué número va; vacía, si no hay. Una «i»
// es un uno romano salvo que la de antes fuera una «h»: van es por cuál iba.
func numeracion(signo string, van int) (string, int) {
	dentro, abre := strings.CutPrefix(signo, "(")
	fin := "Period"
	if x, ok := strings.CutSuffix(dentro, ")"); ok {
		if dentro, fin = x, "ParenR"; abre {
			fin = "ParenBoth"
		}
	} else if dentro, ok = strings.CutSuffix(dentro, "."); !ok || abre {
		return "", 0
	}
	if n, err := strconv.ParseUint(dentro, 10, 15); err == nil && n > 0 && dentro[0] != '0' {
		return "arabic" + fin, int(n)
	}
	minuscula, como := strings.ToLower(dentro), "Uc"
	if minuscula == dentro {
		como = "Lc"
	} else if strings.ToUpper(dentro) != dentro {
		return "", 0
	}
	letra := 0
	if len(minuscula) == 1 && minuscula[0] >= 'a' && minuscula[0] <= 'z' {
		letra = int(minuscula[0]-'a') + 1
	}
	if n := deRomano(minuscula); n > 0 && n < 50 && (letra == 0 || letra != van+1) {
		return "roman" + como + fin, n
	}
	if letra == 0 {
		return "", 0
	}
	return "alpha" + como + fin, letra
}

// tramo escribe texto con su letra; un «\n» es un renglón que acaba ahí.
func (s *diapositiva) tramo(b *strings.Builder, t Tramo) {
	letra := s.letra(t)
	for i, x := range strings.Split(t.Texto, "\n") {
		if i > 0 {
			b.WriteString(`<a:br>` + letra + `</a:br>`)
		}
		if x != "" {
			b.WriteString(`<a:r>` + letra + `<a:t>` + escapar(x) + `</a:t></a:r>`)
		}
	}
}

// letraDeReserva es la de cada género, y cómo se pide otra de ese género si falta la suya.
var letraDeReserva = map[Genero][2]string{
	SinRemate: {"Arial", "34"}, ConRemate: {"Times New Roman", "18"}, Fija: {"Courier New", "49"},
}

func (s *diapositiva) letra(t Tramo) string {
	l := t.Letra
	var a strings.Builder
	if s.idioma != "" {
		a.WriteString(` lang="` + escapar(s.idioma) + `"`)
	}
	a.WriteString(` sz="` + entero(min(max(cmp.Or(l.Tam, 12)*s.k*100, 100), 400000)) + `"`)
	for _, x := range []struct {
		si  bool
		que string
	}{{l.Negrita, ` b="1"`}, {l.Cursiva, ` i="1"`}, {l.Subrayada, ` u="sng"`}, {l.Tachada, ` strike="sngStrike"`}, {l.Sube > 0, ` baseline="30000"`}, {l.Sube < 0, ` baseline="-25000"`}} {
		if x.si {
			a.WriteString(x.que)
		}
	}
	a.WriteString(`>` + rellenoDML(l.Color))
	if l.Resaltado != "" {
		a.WriteString(`<a:highlight><a:srgbClr val="` + escapar(l.Resaltado) + `"/></a:highlight>`)
	}
	reserva, ok := letraDeReserva[l.Genero]
	if !ok {
		reserva = letraDeReserva[SinRemate]
	}
	familia := ` typeface="` + escapar(cmp.Or(l.Familia, reserva[0])) + `" pitchFamily="` + reserva[1] + `" charset="0"/>`
	a.WriteString(`<a:latin` + familia + `<a:ea` + familia + `<a:cs` + familia)
	a.WriteString(s.enlace(t) + `</a:rPr>`)
	return `<a:rPr` + a.String()
}

// enlace es a dónde lleva un texto, si es a una web, a un correo o a otra diapositiva.
func (s *diapositiva) enlace(t Tramo) string {
	if n := s.numeros[t.Pagina]; n > 0 {
		return `<a:hlinkClick r:id="` + s.rels.a("slide", "slide"+strconv.Itoa(n)+".xml", false) + `" action="ppaction://hlinksldjump">` + colorPropio + `</a:hlinkClick>`
	}
	u := direccionValida(t.URL)
	if u == "" {
		return ""
	}
	return `<a:hlinkClick r:id="` + s.rels.a("hyperlink", u, true) + `">` + colorPropio + `</a:hlinkClick>`
}
