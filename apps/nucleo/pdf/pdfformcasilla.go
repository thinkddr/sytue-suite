// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Casillas y botones de opción redibujados como PDFium (y Foxit, de donde
// viene). Con /NeedAppearances, PDFium no se queda con la apariencia que traen:
// las vuelve a dibujar todas desde /MK —fondo, borde y el símbolo de /CA— y
// enseña la suya. Sin /NeedAppearances solo dibuja las que no traen ninguna.
//
// Todo lo de aquí está medido guardando el documento después de que PDFium abra
// sus formularios: escribe en el fichero las apariencias que genera, y de ahí
// salen los grosores, los márgenes y los trazos de cada símbolo.
//
//   - El símbolo es el carácter de ZapfDingbats de /CA: «4» la uve, «l» el
//     círculo, «8» el aspa, «u» el rombo, «n» el cuadrado y «H» la estrella.
//     Cualquier otro, o ninguno, es la uve en una casilla y el círculo en un
//     botón de opción. No se escribe con la letra: son trazos fijos, del
//     color del /DA.
//   - Un botón de opción con el círculo es redondo: fondo, borde y bisel en
//     círculo, y un punto de un cuarto del hueco. Con otro símbolo es
//     cuadrado y se dibuja como una casilla.
//   - El hueco es el lado menor menos el borde, que cuenta doble biselado o
//     hundido; la uve, el círculo, el rombo, el cuadrado y la estrella ocupan
//     dos tercios del hueco, y el aspa, el hueco entero.
//   - Los estados son «Off» y el que no es «Off» en su /AP /N, o «Yes» si no
//     trae ninguno; con un /AS que no es ninguno de los dos no se ve nada.
package pdf

import (
	"fmt"
	"math"
	"strings"
)

// Los símbolos de /MK /CA que PDFium sabe dibujar, por su código de ZapfDingbats.
const (
	simboloUve      = '4'
	simboloCirculo  = 'l'
	simboloAspa     = '8'
	simboloRombo    = 'u'
	simboloCuadrado = 'n'
	simboloEstrella = 'H'
)

// uvePDFium es la uve de PDFium en una caja de lado 1: un punto de partida y
// ocho Bézier de tres puntos.
var uvePDFium = [...]float64{
	0.17, 0.53,
	0.161716, 0.496863, 0.191716, 0.30299, 0.2, 0.245,
	0.208284, 0.211863, 0.268726, 0.17, 0.335, 0.17,
	0.417843, 0.178284, 0.898284, 0.761716, 0.89, 0.77,
	0.906569, 0.778284, 0.89, 0.875, 0.89, 0.875,
	0.865147, 0.916421, 0.77, 0.868284, 0.77, 0.86,
	0.77, 0.86, 0.403284, 0.455, 0.395, 0.455,
	0.370147, 0.455, 0.358284, 0.633431, 0.35, 0.65,
	0.250589, 0.699706, 0.186569, 0.563137, 0.17, 0.53,
}

// kappaCirculo es la distancia de los puntos de control de un cuarto de
// círculo, en radios: la de PDFium.
const kappaCirculo = 0.55228475

// casillaRegenerada dibuja una casilla o un botón de opción como PDFium: sin
// /NeedAppearances solo si no trae /AP —uno vacío, o con /D y sin /N, ya cuenta
// como traerla—, y con ella siempre, salvo que /N sea un flujo suelto en vez de
// un diccionario de estados: ese no lo redibuja. Nil si no hay nada que dibujar,
// que con un /AS que no es ninguno de sus estados acaba en la línea de aviso
// (aparienciaDeCasilla).
func (l *lienzo) casillaRegenerada(ad pdfDict, rect [4]float64, radio bool, da string) *pdfStream {
	ap, conAP := l.d.resolver(ad["AP"]).(pdfDict)
	n := l.d.resolver(ap["N"])
	if _, suelto := n.(*pdfStream); conAP && (suelto || !l.d.necesitaApariencias()) {
		return nil
	}
	marcada, ok := l.estadoDeCasilla(ad, n)
	if !ok {
		return nil
	}
	obj, ok := dibujarCasilla(pdfDict{"MK": l.d.mkDeWidget(ad), "BS": l.bsComoPDFium(ad)}, rect, radio, marcada, da)
	if !ok {
		return nil
	}
	dict, _ := obj.valor.(pdfDict)
	return &pdfStream{Dict: dict, Raw: obj.flujo, sinCifrar: true}
}

// mkDeWidget es el /MK de un widget con sus valores a la vista, vengan o no en otro objeto:
// quien lo dibuja no resuelve referencias.
func (d *PDFDoc) mkDeWidget(w pdfDict) pdfDict {
	mk, _ := d.resolver(w["MK"]).(pdfDict)
	if mk == nil {
		return nil
	}
	mk = copiaLlana(mk)
	for _, k := range []pdfName{"BC", "BG", "CA", "R"} {
		if _, hay := mk[k]; hay {
			mk[k] = d.resolver(mk[k])
		}
	}
	return mk
}

// dibujarCasilla dibuja un estado de una casilla o de un botón de opción con su recuadro
// (/MK y /BS, ya resueltos) y su símbolo.
func dibujarCasilla(dst pdfDict, rect [4]float64, radio, marcada bool, da string) (objetoSalida, bool) {
	matriz, ancho, alto := matrizDeGiro(giroDeWidget(dst), rect[2]-rect[0], rect[3]-rect[1])
	if ancho <= 0 || alto <= 0 {
		return objetoSalida{}, false
	}
	mk, _ := dst["MK"].(pdfDict)
	_, tinta := interpretarDA(da)
	c := casillaPDFium{
		ancho: ancho, alto: alto,
		marco:   marcoDeMK(dst),
		simbolo: simboloDeCasilla(mk["CA"], radio),
		tinta:   fmt.Sprintf("%s %s %s", numPDF(tinta[0]), numPDF(tinta[1]), numPDF(tinta[2])),
	}
	c.hueco = math.Min(ancho, alto) - 2*margenDeTexto(dst)
	var b strings.Builder
	if radio && c.simbolo == simboloCirculo {
		c.redonda(&b, mk, marcada)
	} else {
		dibujarMarcoCampo(&b, c.marco, ancho, alto)
		if marcada {
			c.simboloCuadrado(&b)
		}
	}
	forma := pdfDict{
		"Type":      pdfName("XObject"),
		"Subtype":   pdfName("Form"),
		"BBox":      pdfArray{0.0, 0.0, ancho, alto},
		"Resources": pdfDict{"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto()}},
	}
	if matriz != nil {
		forma["Matrix"] = matriz
	}
	return objetoSalida{valor: forma, flujo: []byte(b.String()), esFlujo: true}, true
}

// estadoDeCasilla dice si la casilla se dibuja marcada, y falso en el segundo
// valor si su /AS no es ninguno de sus dos estados: «Off» y el otro de su /AP /N
// (o «Yes» si no tiene). Sin /AS está en «Off».
func (l *lienzo) estadoDeCasilla(ad pdfDict, n pdfObj) (marcada, ok bool) {
	as, hay := l.d.resolver(ad["AS"]).(pdfName)
	if !hay || as == "Off" {
		return false, true
	}
	if estados, esDict := n.(pdfDict); esDict {
		if _, esta := estados[as]; esta {
			return true, true
		}
		for k := range estados {
			if k != "Off" {
				return false, false
			}
		}
	}
	return as == "Yes", as == "Yes"
}

// casillaDeFormulario dice si la anotación es el widget de una casilla o de un
// botón de opción de un formulario —con /AcroForm en el catálogo, esté o no en
// sus /Fields—, y si es de opción. Sin /AcroForm es una anotación más.
func (l *lienzo) casillaDeFormulario(ad pdfDict) (radio, ok bool) {
	if sub, _ := l.d.resolver(ad["Subtype"]).(pdfName); sub != "Widget" || l.d.formulario() == nil {
		return false, false
	}
	at := l.atributosDeCampo(ad)
	ft, _ := l.d.resolver(at["FT"]).(pdfName)
	ff, _ := comoEntero(l.d.resolver(at["Ff"]))
	t := tipoDeCampo(ft, ff)
	return t == CampoOpcion, t == CampoCasilla || t == CampoOpcion
}

// aparienciaDeCasilla es lo que enseña PDFium de una casilla o un botón de
// opción de un formulario. La redibujada, si toca (casillaRegenerada); si no,
// la de su estado en /AP /N, que tiene que ser un diccionario de estados con el
// de /AS —un nombre o una cadena, que PDFium lee igual—. No vale otra cosa: ni
// un flujo suelto en /N, ni el único estado del diccionario cuando falta /AS,
// que en otra anotación sí se usan (aparienciaNormal).
//
// Cuando no hay ninguna, PDFium no deja el hueco en blanco: traza el /Rect con
// una línea fina gris. Es un aviso de pantalla, como el resaltado de los
// campos, y por eso solo sale con enPantalla: censurar busca lo que se dibuja,
// no el aviso, y aplanar hace lo que FPDFPage_Flatten, que no lo funde y sí
// funde lo que el autor dejó en /AP aunque PDFium no lo enseñe
// (aparienciaQueSeAplana). Así aplanar no pierde lo que otro lector sí enseña:
// el flujo suelto, Poppler lo pinta. Medido contra pypdfium2 con casillas de
// una en una, sin que importen /MK, /Border, /BS, solo lectura ni el giro de la
// página: es la casilla en blanco de PdfFormCopyTest/fieldThreeWidgets.pdf de
// iText, /AS /OFF sin /AP.
func (l *lienzo) aparienciaDeCasilla(ad pdfDict, radio, enPantalla bool) (*pdfStream, [4]float64, bool) {
	rect, ok := l.rectangulo(ad["Rect"])
	if !ok {
		return nil, rect, false
	}
	if st := l.casillaRegenerada(ad, rect, radio, l.daDeCampo(l.atributosDeCampo(ad))); st != nil {
		return st, rect, true
	}
	if st := l.aparienciaDeEstado(ad); st != nil {
		return st, rect, true
	}
	if !enPantalla {
		st := l.aparienciaQueSeAplana(ad)
		return st, rect, st != nil
	}
	return lineaDeAviso(rect)
}

// aparienciaQueSeAplana es lo que FPDFPage_Flatten funde de una casilla que en
// pantalla solo enseña la línea de aviso: el flujo suelto de /N, salvo con
// /NeedAppearances, y sin /AS el estado «Off» del diccionario o, si no lo
// tiene, el primero por orden alfabético; /V no cuenta. Con un /AS que no está
// en el diccionario, nada.
func (l *lienzo) aparienciaQueSeAplana(ad pdfDict) *pdfStream {
	ap, _ := l.d.resolver(ad["AP"]).(pdfDict)
	switch n := l.d.resolver(ap["N"]).(type) {
	case *pdfStream:
		if l.d.necesitaApariencias() {
			return nil
		}
		return n
	case pdfDict:
		if l.d.resolver(ad["AS"]) != nil || len(n) == 0 {
			return nil
		}
		estado := pdfName("Off")
		if _, hay := n[estado]; !hay {
			estado = clavesOrdenadas(n)[0]
		}
		st, _ := l.d.resolver(n[estado]).(*pdfStream)
		return st
	}
	return nil
}

// aparienciaDeEstado es el flujo de /AP /N que corresponde a /AS, si /N es un
// diccionario de estados y /AS está en él.
func (l *lienzo) aparienciaDeEstado(ad pdfDict) *pdfStream {
	ap, _ := l.d.resolver(ad["AP"]).(pdfDict)
	estados, _ := l.d.resolver(ap["N"]).(pdfDict)
	var as pdfName
	switch v := l.d.resolver(ad["AS"]).(type) {
	case pdfName:
		as = v
	case pdfString:
		as = pdfName(v)
	default:
		return nil
	}
	st, _ := l.d.resolver(estados[as]).(*pdfStream)
	return st
}

// lineaDeAviso traza el /Rect con la línea fina de PDFium: grosor 0, un píxel
// a cualquier escala, en gris de dos tercios y centrada en el borde. La forma
// sobra un punto por cada lado para que el recorte a su /BBox no se coma la
// mitad de fuera de la línea.
func lineaDeAviso(rect [4]float64) (*pdfStream, [4]float64, bool) {
	const margen = 1
	ancho, alto := rect[2]-rect[0], rect[3]-rect[1]
	forma := pdfDict{
		"Type":      pdfName("XObject"),
		"Subtype":   pdfName("Form"),
		"BBox":      pdfArray{0.0, 0.0, ancho + 2*margen, alto + 2*margen},
		"Resources": pdfDict{},
	}
	dibujo := fmt.Sprintf("0 w 0.666667 G %s %s %s %s re S", numPDF(margen), numPDF(margen), numPDF(ancho), numPDF(alto))
	fuera := [4]float64{rect[0] - margen, rect[1] - margen, rect[2] + margen, rect[3] + margen}
	return &pdfStream{Dict: forma, Raw: []byte(dibujo), sinCifrar: true}, fuera, true
}

// bsComoPDFium es el /BS con el que PDFium redibuja un widget: el suyo, pero con
// el grosor de /Border si lo trae —en PDFium manda /Border, al revés que en la
// norma (§12.5.2)— y sin /D, porque los guiones los hace siempre de 3 en 3. Es
// solo para pintar: lo que se escribe al rellenar sigue la norma.
func (l *lienzo) bsComoPDFium(ad pdfDict) pdfDict {
	bs := pdfDict{}
	if propio, ok := l.d.resolver(ad["BS"]).(pdfDict); ok {
		for k, v := range propio {
			bs[k] = l.d.resolver(v)
		}
	}
	if borde, ok := l.d.resolver(ad["Border"]).(pdfArray); ok && len(borde) >= 3 {
		bs["W"] = comoReal(l.d.resolver(borde[2]))
	}
	delete(bs, "D")
	return bs
}

// simboloDeCasilla es el símbolo de /MK /CA: su primer carácter si PDFium lo
// sabe dibujar, y si no la uve de una casilla o el círculo de un botón de
// opción.
func simboloDeCasilla(ca pdfObj, radio bool) byte {
	if s, ok := ca.(pdfString); ok && len(s) > 0 {
		switch s[0] {
		case simboloUve, simboloCirculo, simboloAspa, simboloRombo, simboloCuadrado, simboloEstrella:
			return s[0]
		}
	}
	if radio {
		return simboloCirculo
	}
	return simboloUve
}

// casillaPDFium es lo que hace falta para dibujar una casilla en su /BBox.
type casillaPDFium struct {
	ancho, alto float64
	// hueco es el lado del cuadrado que queda dentro del borde.
	hueco   float64
	marco   *marcoCampo
	simbolo byte
	// tinta es el color del /DA, en RGB, con el que va el símbolo.
	tinta string
}

// simboloCuadrado dibuja el símbolo de una casilla, centrado: el aspa en el hueco
// entero y los demás en un cuadrado de dos tercios de él.
func (c casillaPDFium) simboloCuadrado(b *strings.Builder) {
	cx, cy := c.ancho/2, c.alto/2
	if c.simbolo == simboloAspa {
		m := c.hueco / 2
		fmt.Fprintf(b, "q %s RG %s %s m %s %s l %s %s m %s %s l S Q\n", c.tinta,
			numPDF(cx-m), numPDF(cy+m), numPDF(cx+m), numPDF(cy-m),
			numPDF(cx-m), numPDF(cy-m), numPDF(cx+m), numPDF(cy+m))
		return
	}
	lado := c.hueco * 2 / 3
	r := lado / 2
	fmt.Fprintf(b, "q %s rg\n", c.tinta)
	switch c.simbolo {
	case simboloCirculo:
		circuloPDFium(b, cx, cy, r)
	case simboloRombo:
		fmt.Fprintf(b, "%s %s m %s %s l %s %s l %s %s l h\n",
			numPDF(cx-r), numPDF(cy), numPDF(cx), numPDF(cy+r), numPDF(cx+r), numPDF(cy), numPDF(cx), numPDF(cy-r))
	case simboloCuadrado:
		fmt.Fprintf(b, "%s %s %s %s re\n", numPDF(cx-r), numPDF(cy-r), numPDF(lado), numPDF(lado))
	case simboloEstrella:
		// Los cinco picos, uno sí y otro no: la estrella entera con el
		// relleno de siempre. El radio es el que la deja con el mismo alto
		// que el pentágono que la contiene en PDFium.
		R := lado / (1 + math.Cos(math.Pi/5))
		for i, grados := range []float64{18, 162, -54, 90, -126} {
			a := grados * math.Pi / 180
			op := "l"
			if i == 0 {
				op = "m"
			}
			fmt.Fprintf(b, "%s %s %s\n", numPDF(cx+R*math.Cos(a)), numPDF(cy+R*math.Sin(a)), op)
		}
		b.WriteString("h\n")
	default:
		x0, y0 := cx-r, cy-r
		p := func(i int) string {
			return numPDFDecimales(x0+uvePDFium[i]*lado, 4) + " " + numPDFDecimales(y0+uvePDFium[i+1]*lado, 4)
		}
		fmt.Fprintf(b, "%s m\n", p(0))
		for i := 2; i < len(uvePDFium); i += 6 {
			fmt.Fprintf(b, "%s %s %s c\n", p(i), p(i+2), p(i+4))
		}
	}
	b.WriteString("f Q\n")
}

// redonda dibuja un botón de opción con el círculo: el fondo en un círculo un
// punto más pequeño que el lado menor, el borde dentro de él y, marcado, un
// punto de un cuarto del hueco.
func (c casillaPDFium) redonda(b *strings.Builder, mk pdfDict, marcada bool) {
	cx, cy := c.ancho/2, c.alto/2
	r := math.Min(c.ancho, c.alto)/2 - 1
	m := c.marco
	if m != nil && m.fondo != "" && r > 0 {
		fmt.Fprintf(b, "q %s rg\n", m.fondo)
		circuloPDFium(b, cx, cy, r)
		b.WriteString("f Q\n")
	}
	if m != nil && m.grosor > 0 && r > 0 {
		c.bordeRedondo(b, mk, cx, cy, r)
	}
	if marcada && c.hueco > 0 {
		fmt.Fprintf(b, "q %s rg\n", c.tinta)
		circuloPDFium(b, cx, cy, c.hueco/4)
		b.WriteString("f Q\n")
	}
}

// bordeRedondo es el borde de un botón de opción redondo. Liso, a trazos o
// subrayado, un círculo de su grosor por dentro del fondo; biselado o hundido,
// el círculo en el canto y dos medias lunas más adentro, la de arriba a la
// izquierda clara y la de abajo a la derecha oscura.
func (c casillaPDFium) bordeRedondo(b *strings.Builder, mk pdfDict, cx, cy, r float64) {
	m := c.marco
	g := m.grosor
	if m.estilo != "B" && m.estilo != "I" {
		if m.borde == "" {
			return
		}
		guiones := ""
		if m.estilo == "D" {
			guiones = "[3 3] 0 d "
		}
		fmt.Fprintf(b, "q %s w %s%s RG\n", numPDF(g), guiones, m.borde)
		circuloPDFium(b, cx, cy, r-g/2)
		b.WriteString("S Q\n")
		return
	}
	if m.borde != "" {
		fmt.Fprintf(b, "q %s w %s RG\n", numPDF(g), m.borde)
		circuloPDFium(b, cx, cy, r)
		b.WriteString("S Q\n")
	}
	claro, oscuro := "1 1 1", "0.75 0.75 0.75"
	if m.estilo == "I" {
		claro = "0.5 0.5 0.5"
	} else if s := colorDeMKCambiado(mk["BG"], func(v float64) float64 { return math.Max(0, v-0.25) }); s != "" {
		// Biselado, la sombra es el fondo con un cuarto menos de cada
		// componente, en su espacio: no la mitad, como en el cuadrado.
		oscuro = s
	}
	media := r - 0.75*g
	for _, luna := range []struct {
		color  string
		grados float64
	}{{claro, 45}, {oscuro, 225}} {
		a := luna.grados * math.Pi / 180
		cos, sen := math.Cos(a), math.Sin(a)
		k := media * kappaCirculo
		fmt.Fprintf(b, "q %s w %s RG %s %s %s %s %s %s cm\n", numPDF(g), luna.color,
			numPDFDecimales(cos, 6), numPDFDecimales(sen, 6), numPDFDecimales(-sen, 6), numPDFDecimales(cos, 6), numPDF(cx), numPDF(cy))
		fmt.Fprintf(b, "%s 0 m %s %s %s %s 0 %s c %s %s %s %s %s 0 c S Q\n",
			numPDF(-media), numPDF(-media), numPDF(k), numPDF(-k), numPDF(media), numPDF(media),
			numPDF(k), numPDF(media), numPDF(media), numPDF(k), numPDF(media))
	}
}

// circuloPDFium es el camino de un círculo con cuatro Bézier, como lo escribe
// PDFium: empieza a la izquierda y sube. El sentido importa en un borde a
// trazos, que es donde caen los guiones.
func circuloPDFium(b *strings.Builder, cx, cy, r float64) {
	k := r * kappaCirculo
	n := func(v float64) string { return numPDFDecimales(v, 4) }
	fmt.Fprintf(b, "%s %s m\n", n(cx-r), n(cy))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", n(cx-r), n(cy+k), n(cx-k), n(cy+r), n(cx), n(cy+r))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", n(cx+k), n(cy+r), n(cx+r), n(cy+k), n(cx+r), n(cy))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", n(cx+r), n(cy-k), n(cx+k), n(cy-r), n(cx), n(cy-r))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", n(cx-k), n(cy-r), n(cx-r), n(cy-k), n(cx-r), n(cy))
}

// matrizDeGiro es la /Matrix que lleva al /Rect lo dibujado en el sistema de un
// widget girado (/MK /R), y el ancho y el alto de ese sistema: cambiados con 90
// y 270 grados. Sin giro, la matriz es nil.
func matrizDeGiro(giro int, ancho, alto float64) (pdfArray, float64, float64) {
	switch giro {
	case 90:
		return pdfArray{0.0, 1.0, -1.0, 0.0, ancho, 0.0}, alto, ancho
	case 180:
		return pdfArray{-1.0, 0.0, 0.0, -1.0, ancho, alto}, ancho, alto
	case 270:
		return pdfArray{0.0, -1.0, 1.0, 0.0, 0.0, alto}, alto, ancho
	}
	return nil, ancho, alto
}
