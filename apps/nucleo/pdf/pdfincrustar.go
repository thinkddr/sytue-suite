// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

/*
LAS LETRAS QUE FALTAN. Un PDF puede nombrar una fuente sin llevarla dentro, y cada equipo pone
entonces la suya. PDF/A y PDF/X no lo admiten, y con eso bastaba una Helvetica, la de casi
cualquier formulario, para no poder archivar un documento ni mandarlo a la imprenta.

Aquí se mete en el fichero la letra con la que ya se está viendo: los contornos que pinta el
lector, estrechados si toca, con las anchuras que dice el PDF. Salen de las fuentes que Sytue
reparte; de una del sistema no, que no es nuestra para repartirla. La fuente que no se puede
completar así (un chino, una de símbolos que no se conoce) se queda como estaba y se apunta, y
quien escribe se niega.
*/

// letrasQueFaltan completa las fuentes de lo que copia un ensamblador.
type letrasQueFaltan struct {
	taller    map[*PDFDoc]*ejecucion
	letra     *letraDeSVG
	programas map[[sha256.Size]byte]pdfRef
	// faltan son las que no se han podido completar, por su /BaseFont.
	faltan map[string]bool
	// queCasen: también se rehacen las que van pero no casan (pdfrehacerfuente.go).
	queCasen bool
	usos     map[*PDFDoc]usosDeFuentes
}

func nuevasLetrasQueFaltan() *letrasQueFaltan {
	return &letrasQueFaltan{
		taller: map[*PDFDoc]*ejecucion{}, letra: nuevaLetraDeSVG(""),
		programas: map[[sha256.Size]byte]pdfRef{}, faltan: map[string]bool{}, usos: map[*PDFDoc]usosDeFuentes{},
	}
}

// etiquetaDeCompletada es la de subconjunto que llevan: dice que la fuente no va entera.
const etiquetaDeCompletada = "SYTUEL+"

// fuenteQueFalta da el nombre de una fuente, y si es de las que tenían que llevar su fichero y
// no lo llevan.
func (d *PDFDoc) fuenteQueFalta(fd pdfDict) (string, bool) {
	nombre, ok := d.resolver(fd["BaseFont"]).(pdfName)
	if !ok || d.fuenteTieneFichero(fd) {
		return string(nombre), false
	}
	switch sub, _ := d.resolver(fd["Subtype"]).(pdfName); sub {
	case "Type1", "MMType1", "TrueType", "Type0":
		return string(nombre), true
	}
	return string(nombre), false
}

// cadaFuente pasa por las que faltan, también entre las que el formulario del documento guarda
// para rellenarlo.
func (d *PDFDoc) cadaFuente(f func(fd pdfDict)) {
	d.fuentesUsadas(func(fd pdfDict) {
		if _, falta := d.fuenteQueFalta(fd); falta {
			f(fd)
		}
	}, d.catalogo()["AcroForm"])
}

// fuentesUsadas pasa por las de las páginas, sus formularios y sus anotaciones, y por las que
// haya en esos otros sitios.
func (d *PDFDoc) fuentesUsadas(f func(fd pdfDict), otros ...pdfObj) {
	pendientes, vistos := otros, map[int]bool{}
	for _, p := range d.paginas {
		pendientes = append(pendientes, p.dict)
	}
	for len(pendientes) > 0 {
		v := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		if r, ok := v.(pdfRef); ok {
			if vistos[r.Num] {
				continue
			}
			vistos[r.Num] = true
			v = d.resolver(r)
		}
		if st, ok := v.(*pdfStream); ok {
			v = st.Dict
		}
		switch v := v.(type) {
		case pdfArray:
			pendientes = append(pendientes, v...)
		case pdfDict:
			if d.esFuente(v) {
				f(v)
				v = pdfDict{"R": v["Resources"], "D": v["CharProcs"]} // las que use una de tipo 3
			}
			pendientes = slices.AppendSeq(pendientes, maps.Values(v))
		}
	}
}

func (d *PDFDoc) esFuente(v pdfDict) bool {
	switch sub, _ := d.resolver(v["Subtype"]).(pdfName); sub {
	case "Type1", "MMType1", "TrueType", "Type0", "Type3":
		return true
	}
	return false
}

// ajustar completa la copia de un diccionario si es el de una fuente simple sin su fichero.
func (x *letrasQueFaltan) ajustar(e *PDFEnsamblador, doc *PDFDoc, origen, copia pdfDict) {
	if _, falta := doc.fuenteQueFalta(origen); !falta || doc.resolver(origen["Subtype"]) == pdfName("Type0") {
		return
	}
	if f, letras, ok := x.leer(doc, origen); ok {
		x.escribir(e, f, letras, copia)
	}
}

// leer da la fuente y lo que dibuja cada código. false, y queda apuntada, si no se puede
// completar.
func (x *letrasQueFaltan) leer(doc *PDFDoc, fd pdfDict) (*fuentePDF, [256]letraCompletada, bool) {
	f := x.fuente(doc, fd)
	letras, ok := x.letras(doc, f)
	if nombre, falta := doc.fuenteQueFalta(fd); falta && !ok {
		x.faltan[nombre] = true
	}
	return f, letras, ok
}

// fuente la prepara para dibujar con ella, sin las del sistema.
func (x *letrasQueFaltan) fuente(doc *PDFDoc, fd pdfDict) *fuentePDF {
	if x.taller[doc] == nil {
		x.taller[doc] = (&lienzo{d: doc, fuentes: map[string]*fuentePDF{}}).nuevaEjecucion(nil, estadoInicial(identidad))
	}
	f := x.taller[doc].l.construir(fd)
	f.sinSistema = true
	return f
}

// forma es el contorno de una letra. false si le falta a la fuente.
func (x *letrasQueFaltan) forma(doc *PDFDoc, f *fuentePDF, g glifo) ([]segmentoT1, bool) {
	x.letra.r.deSistema = false
	forma := x.letra.contorno(x.taller[doc], f, g)
	if (len(forma) == 0 || x.letra.r.deSistema) && f.faltaLetra(g) {
		return nil, false
	}
	for i := range forma {
		for k := range forma[i].p {
			p := &forma[i].p[k]
			*p = puntoT1{math.Round(p.x*milesimas) / milesimas, math.Round(p.y*milesimas) / milesimas}
		}
	}
	return forma, true
}

// letraCompletada es lo que dibuja un código.
type letraCompletada struct {
	nombre string
	ancho  float64
	forma  []segmentoT1
}

// seSabeQueDibuja dice si se conocen las letras de una fuente sin incrustar. Las de una de
// símbolos como Wingdings no se saben por su carácter: salen otras.
func (f *fuentePDF) seSabeQueDibuja() bool {
	if esEstandarOAlias(f.nombreBase) {
		return true
	}
	return !strings.Contains(strings.ToLower(f.nombreBase), "dings") && (!f.simbolica || f.tieneBaseEncoding)
}

// letras son las de los 256 códigos. false si no se puede dibujar alguna de las que declara o, si
// su programa va dentro, de las que se usan.
func (x *letrasQueFaltan) letras(doc *PDFDoc, f *fuentePDF) (out [256]letraCompletada, ok bool) {
	f.caraSfnt()
	if f.dosBytes || f.type3 != nil || f.reserva && !f.seSabeQueDibuja() {
		return out, false
	}
	usadas := x.usadas(doc, f.origen)
	for c := range out {
		g := f.glifoSimple(byte(c))
		forma, hay := x.forma(doc, f, g)
		_, haceFalta := f.anchos[uint32(c)]
		if !f.reserva {
			_, haceFalta = usadas[uint32(c)]
		}
		if !hay && (haceFalta || len(f.anchos) == 0) {
			return out, false
		}
		out[c] = letraCompletada{nombre: f.nombreDeLetra(byte(c)), ancho: max(g.ancho, 0), forma: forma}
	}
	return out, true
}

// nombreDeLetra es el del glifo de un código, del que otro programa saca su texto: el que le
// da el documento o el de su carácter. Vacío si no tiene ninguno.
func (f *fuentePDF) nombreDeLetra(c byte) string {
	if n := f.nombresSimple[c]; n != "" && n != ".notdef" && !strings.ContainsFunc(n, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return n
	}
	if r := f.runaDeCodificacion(c); r >= ' ' && !f.sinLetra(c) {
		return nombreDeGlifoParaRuna(r)
	}
	return ""
}

// escribir deja la fuente con su programa dentro.
func (x *letrasQueFaltan) escribir(e *PDFEnsamblador, f *fuentePDF, letras [256]letraCompletada, copia pdfDict) {
	caja := cajaDeLetras{}
	orden, cs := []string{".notdef"}, [][]byte{{139, 14}}
	diferencias, anchos := append(make(pdfArray, 0, 1+len(letras)), int64(0)), make(pdfArray, 0, len(letras))
	puestas := map[string]string{} // el dibujo que lleva cada nombre
	for c := range letras {
		l := &letras[c]
		dibujo := string(charstringDeLetra(l.forma, l.ancho))
		nombre := l.nombre
		if nombre == "" {
			nombre = "vacio"
		}
		// Un nombre con otro dibujo o con otra anchura es otro glifo.
		if otro, ya := puestas[nombre]; ya && otro != dibujo {
			nombre += "." + strconv.Itoa(c)
		}
		if _, ya := puestas[nombre]; !ya {
			puestas[nombre] = dibujo
			orden, cs = append(orden, nombre), append(cs, []byte(dibujo))
		}
		diferencias, anchos = append(diferencias, pdfName(nombre)), append(anchos, l.ancho)
		caja.sumar(l.forma)
	}
	cajaPDF := caja.comoPDF()
	var enTop []byte
	for _, v := range cajaPDF {
		n, _ := v.(int64)
		enTop = binary.BigEndian.AppendUint32(append(enTop, 29), uint32(n)) //nolint:gosec // G115: complemento a dos, como lo pide CFF
	}
	nombre := f.nombreDeCompletada()
	programa := armarCFFSimple(nombreParaCFF(nombre), orden, cs, nil, append(enTop, 5))

	copia["Subtype"], copia["BaseFont"] = pdfName("Type1"), pdfName(nombre)
	copia["FirstChar"], copia["LastChar"], copia["Widths"] = int64(0), int64(len(letras)-1), anchos
	copia["Encoding"] = pdfDict{"Type": pdfName("Encoding"), "Differences": diferencias}
	desc, _ := e.deSalida(copia["FontDescriptor"]).(pdfDict)
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: f.descriptorCompletado(maps.Clone(desc), nombre, cajaPDF, x.programa(e, "Type1C", programa))}
	copia["FontDescriptor"] = pdfRef{Num: num}
}

// cajaDeLetras es el /FontBBox: lo que ocupan todas, en ems.
type cajaDeLetras struct {
	caja [4]float64
	hay  bool
}

func (c *cajaDeLetras) sumar(forma []segmentoT1) {
	for _, s := range forma {
		puntos := s.p[:1]
		if s.op == 'c' {
			puntos = s.p[:]
		}
		for _, p := range puntos {
			if !c.hay {
				c.caja, c.hay = [4]float64{p.x, p.y, p.x, p.y}, true
			}
			c.caja = [4]float64{min(c.caja[0], p.x), min(c.caja[1], p.y), max(c.caja[2], p.x), max(c.caja[3], p.y)}
		}
	}
}

func (c *cajaDeLetras) comoPDF() pdfArray {
	out := make(pdfArray, 4)
	for i, v := range c.caja {
		out[i] = int64(math.Round(max(-32000, min(v*milesimas, 32000))))
	}
	return out
}

func charstringDeLetra(forma []segmentoT1, ancho float64) []byte {
	in := interpreteType1{segs: forma, ancho: ancho / milesimas}
	return in.charstringT2([6]float64{milesimas, 0, 0, milesimas, 0, 0})
}

// nombreDeCompletada es el de la fuente en la copia.
func (f *fuentePDF) nombreDeCompletada() string {
	nombre := f.nombreBase
	if f.subconjunto {
		nombre = nombre[7:]
	}
	return etiquetaDeCompletada + nombre
}

// programa escribe el fichero de la fuente, una vez aunque lo usen varias iguales.
func (x *letrasQueFaltan) programa(e *PDFEnsamblador, tipo pdfName, cff []byte) pdfRef {
	huella := sha256.Sum256(cff)
	if r, ya := x.programas[huella]; ya {
		return r
	}
	r := pdfRef{Num: e.reservar()}
	e.cuerpos[r.Num-1] = objetoSalida{
		valor: pdfDict{"Subtype": tipo, "Filter": pdfName("FlateDecode")}, flujo: comprimirFlateAlMaximo(cff), esFlujo: true,
	}
	x.programas[huella] = r
	return r
}

// descriptorCompletado es el suyo, si lo tenía, con lo que le falte.
func (f *fuentePDF) descriptorCompletado(desc pdfDict, nombre string, caja pdfArray, programa pdfRef) pdfDict {
	if desc == nil {
		desc = pdfDict{}
	}
	clase := int64(32)
	if esSymbolNombre(f.nombreBase) || esZapfDingbatsNombre(f.nombreBase) {
		clase = 4
	}
	angulo, trazo := int64(0), int64(80)
	if f.deAnchoFijo {
		clase |= 1
	}
	if f.conRemate {
		clase |= 2
	}
	if f.italica {
		clase |= 64
		angulo = -12
	}
	if f.negrita {
		trazo = 140
	}
	for k, v := range map[pdfName]pdfObj{"Flags": clase, "ItalicAngle": angulo, "StemV": trazo, "Ascent": caja[3], "Descent": caja[1], "CapHeight": caja[3]} {
		if desc[k] == nil {
			desc[k] = v
		}
	}
	desc["Type"], desc["FontName"], desc["FontBBox"], desc["FontFile3"] = pdfName("FontDescriptor"), pdfName(nombre), caja, programa
	delete(desc, "CharSet")
	delete(desc, "MissingWidth")
	return desc
}

// nombreParaCFF es el nombre de la fuente en su programa, que solo admite unos caracteres.
func nombreParaCFF(n string) string {
	n = strings.Map(func(r rune) rune {
		if r <= ' ' || r > '~' || strings.ContainsRune("[](){}<>/%", r) {
			return -1
		}
		return r
	}, n)
	return n[:min(len(n), 127)]
}
