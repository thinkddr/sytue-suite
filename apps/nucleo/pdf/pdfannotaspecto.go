// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "slices"

/*
Las propiedades de un comentario más allá de su color y su grosor: cómo es su línea, en qué
acaba, de qué se rellena, cuánto deja ver de lo de debajo, y la letra de un texto. El dibujo ya
sabía hacer todo eso para los de otros programas (pdfannot_sinap.go); aquí se lee y se cambia.
*/

// AspectoDeComentario es cómo se ve un comentario. Vale para uno nuevo y para cambiar uno que ya
// está; lo que no se dice se queda como estaba.
type AspectoDeComentario struct {
	// Guiones son lo que mide cada trazo y cada hueco, en puntos; ninguno, línea continua.
	Guiones *[]float64 `json:"guiones,omitempty"`
	// Nube es lo que se riza el borde de una forma cerrada, de 0, recto, a 2.
	Nube *float64 `json:"nube,omitempty"`
	// Puntas son en qué empieza y en qué acaba una línea, con los nombres de la norma (ISO
	// 32000-2, tabla 179).
	Puntas *[2]string `json:"puntas,omitempty"`
	// Borde es el grosor del de una forma cerrada o un texto; aquí, a diferencia de Grosor, puede
	// no haberlo: 0.
	Borde *float64 `json:"borde,omitempty"`
	// Relleno es el color de dentro, el de las puntas de una línea o el fondo de un texto; sin
	// componentes, ninguno.
	Relleno *[]float64 `json:"relleno,omitempty"`
	// Alineacion es la de un texto libre: 0 izquierda, 1 centro, 2 derecha.
	Alineacion *int `json:"alineacion,omitempty"`
}

// PropiedadesDeComentario es todo lo que se cambia de uno que ya está. A uno nuevo la opacidad y
// el tamaño se le dicen siempre (Anotacion).
type PropiedadesDeComentario struct {
	AspectoDeComentario
	// Opacidad va de 0 a 1, sin llegar a 0.
	Opacidad *float64 `json:"opacidad,omitempty"`
	// Tamano es el de la letra de un texto libre.
	Tamano *float64 `json:"tamano,omitempty"`
	// Bloqueado no deja moverlo, cambiarlo ni borrarlo.
	Bloqueado *bool `json:"bloqueado,omitempty"`
}

const (
	maxGuiones       = 8
	maxGuion         = 1000
	maxGrosorDeLinea = 100
)

var (
	// formasCerradas son las que se rellenan y se rizan.
	formasCerradas = []pdfName{"Square", "Circle", "Polygon"}
	conPuntas      = []pdfName{"Line", "PolyLine"}
	puntasCerradas = []string{"Square", "Circle", "Diamond", "ClosedArrow", "RClosedArrow"}
	puntasAbiertas = []string{"None", "OpenArrow", "ROpenArrow", "Butt", "Slash"}
	// sinTransparencia no se redibujan: su aspecto no es el suyo (una censura).
	sinTransparencia = []pdfName{"Redact", "Watermark", "Screen", "Movie", "3D", "RichMedia"}
)

func puntaConocida(p string) bool {
	return slices.Contains(puntasCerradas, p) || slices.Contains(puntasAbiertas, p)
}

// redibuja dice si lo que cambia se ve.
func (x PropiedadesDeComentario) redibuja() bool {
	return x.Guiones != nil || x.Nube != nil || x.Puntas != nil || x.Borde != nil || x.Opacidad != nil ||
		x.Relleno != nil || x.Tamano != nil || x.Alineacion != nil
}

// ponerPropiedades las escribe en el diccionario. La opacidad de un sello, no: no está en él
// (opacarSello).
func (l *lienzo) ponerPropiedades(dict pdfDict, sub pdfName, x PropiedadesDeComentario) error {
	if err := l.ponerAspecto(dict, sub, x.AspectoDeComentario); err != nil {
		return err
	}
	if v := x.Opacidad; v != nil {
		if !(*v > 0 && *v <= 1) || slices.Contains(sinTransparencia, sub) {
			return inputError("This comment cannot have that opacity.")
		}
		if sub != "Stamp" {
			opacidadEn(dict, *v)
		}
	}
	if v := x.Tamano; v != nil {
		if sub != "FreeText" || !(*v >= minTamanoDeTexto && *v <= maxTamanoDeTexto) {
			return inputError("This comment cannot have that letter size.")
		}
		texto := l.d.loQueDice(dict)
		l.estiloEnDA(dict, nil, *v)
		dict["Contents"] = cadenaDeTexto(texto)
	}
	return nil
}

func (l *lienzo) ponerAspecto(dict pdfDict, sub pdfName, x AspectoDeComentario) error {
	if x.Relleno != nil {
		if err := l.ponerRelleno(dict, sub, *x.Relleno); err != nil {
			return err
		}
	}
	if x.Borde != nil {
		if err := l.ponerBorde(dict, sub, *x.Borde); err != nil {
			return err
		}
	}
	if v := x.Alineacion; v != nil {
		if sub != "FreeText" || *v < 0 || *v > 2 {
			return inputError("This comment cannot have that alignment.")
		}
		dict["Q"] = int64(*v)
	}
	return l.ponerLinea(dict, sub, x)
}

func opacidadEn(dict pdfDict, v float64) {
	delete(dict, "ca")
	delete(dict, "CA")
	if v < 1 {
		dict["CA"] = v
	}
}

func (l *lienzo) ponerRelleno(dict pdfDict, sub pdfName, c []float64) error {
	clave := pdfName("IC")
	switch {
	case sub == "FreeText":
		clave = "C"
	case !slices.Contains(formasCerradas, sub) && !slices.Contains(conPuntas, sub):
		return inputError("This comment has no fill.")
	}
	if len(c) == 0 {
		delete(dict, clave)
		return l.quedaAlgo(dict, sub)
	}
	if len(c) != 3 || slices.ContainsFunc(c, func(v float64) bool { return !(v >= 0 && v <= 1) }) {
		return inputError("That is not a color.")
	}
	dict[clave] = colorPDF([3]float64(c))
	return nil
}

func (l *lienzo) ponerBorde(dict pdfDict, sub pdfName, g float64) error {
	if sub != "FreeText" && !slices.Contains(formasCerradas, sub) || !(g >= 0 && g <= maxGrosorDeLinea) {
		return inputError("This comment cannot have that line width.")
	}
	l.grosorEn(dict, g)
	return l.quedaAlgo(dict, sub)
}

// grosorEn cambia el de la línea y, con él, lo que miden sus guiones: los de una fina no se
// distinguen en una gruesa.
func (l *lienzo) grosorEn(dict pdfDict, g float64) {
	antes, estilo, guiones := l.bordeDeAnotacion(dict)
	if antes > 0 && g > 0 {
		for i := range guiones {
			guiones[i] *= g / antes
		}
	}
	bordeEn(dict, g, estilo, guiones)
}

// quedaAlgo no deja una forma sin borde ni relleno, que no se vería ni se podría volver a elegir.
func (l *lienzo) quedaAlgo(dict pdfDict, sub pdfName) error {
	g, _, _ := l.bordeDeAnotacion(dict)
	if _, hay := rgbDeMK(l.d.resolver(dict["IC"])); g > 0 || hay || !slices.Contains(formasCerradas, sub) {
		return nil
	}
	return inputError("A shape needs a border or a fill.")
}

// bordeEn escribe el /BS, que es el que manda.
func bordeEn(dict pdfDict, grosor float64, estilo pdfName, guiones []float64) {
	bs := pdfDict{"W": grosor, "S": estilo}
	if len(guiones) > 0 {
		lista := make(pdfArray, len(guiones))
		for i, v := range guiones {
			lista[i] = v
		}
		bs["S"], bs["D"] = pdfName("D"), lista
	}
	dict["BS"] = bs
	delete(dict, "Border")
}

// ponerLinea cambia los guiones, la nube y las puntas.
func (l *lienzo) ponerLinea(dict pdfDict, sub pdfName, x AspectoDeComentario) error {
	if x.Guiones != nil {
		g := *x.Guiones
		if sub != "FreeText" && !slices.Contains(tiposConTrazo, sub) || !guionesValidos(g) {
			return inputError("This comment cannot have those dashes.")
		}
		grosor, _, _ := l.bordeDeAnotacion(dict)
		bordeEn(dict, grosor, "S", g)
	}
	if x.Nube != nil {
		if !slices.Contains(formasCerradas, sub) || !(*x.Nube >= 0 && *x.Nube <= 2) {
			return inputError("This comment cannot have a cloudy border.")
		}
		nubeEn(dict, sub, *x.Nube)
	}
	if x.Puntas != nil {
		p := *x.Puntas
		if !slices.Contains(conPuntas, sub) || !puntaConocida(p[0]) || !puntaConocida(p[1]) {
			return inputError("This comment cannot have those line endings.")
		}
		l.puntasEn(dict, p, x.Relleno == nil)
	}
	return nil
}

func guionesValidos(g []float64) bool {
	return len(g) == 0 || len(g) <= maxGuiones && guionesDibujables(g) != nil && slices.Max(g) <= maxGuion
}

// nubeEn riza o alisa el borde. Un polígono rizado lo dice además en su /IT, que es por donde
// Acrobat lo reconoce.
func nubeEn(dict pdfDict, sub pdfName, nube float64) {
	it, _ := dict["IT"].(pdfName)
	delete(dict, "BE")
	if it == "PolygonCloud" {
		delete(dict, "IT")
		it = ""
	}
	if nube == 0 {
		return
	}
	dict["BE"] = pdfDict{"S": pdfName("C"), "I": nube}
	if sub == "Polygon" && it == "" {
		dict["IT"] = pdfName("PolygonCloud")
	}
}

// puntasEn pone las puntas. `llenas`: si estrena una cerrada, va llena, como la de una flecha.
func (l *lienzo) puntasEn(dict pdfDict, p [2]string, llenas bool) {
	cerrada := func(p [2]string) bool {
		return slices.Contains(puntasCerradas, p[0]) || slices.Contains(puntasCerradas, p[1])
	}
	if llenas && dict["IC"] == nil && cerrada(p) && !cerrada(l.puntasDe(dict)) {
		c, _ := rgbDeMK(l.d.resolver(dict["C"]))
		dict["IC"] = colorPDF(c)
	}
	dict["LE"] = pdfArray{pdfName(p[0]), pdfName(p[1])}
}

func (l *lienzo) puntasDe(dict pdfDict) (out [2]string) {
	for i, p := range (&marcado{l: l, ad: dict}).terminaciones() {
		out[i] = alMenos(string(p), "None")
	}
	return out
}

// candadoEn lo suelta o lo bloquea del todo, si se pide, y dice si se deja cambiar: se suelta antes
// de lo demás y se bloquea después. Uno de solo lectura no se suelta.
func (l *lienzo) candadoEn(dict pdfDict, x ComentarioCambiado) error {
	const candado = anotBloqueada | anotTextoBloqueado
	f, _ := comoEntero(l.d.resolver(dict["F"]))
	if si := x.Bloqueado; si != nil {
		if f&anotSoloLectura != 0 {
			return ErrComentarioBloqueado
		}
		if !*si {
			f &^= candado
		}
		dict["F"] = f
		if *si {
			dict["F"] = f | candado
		}
	}
	if x.bloqueado(f) {
		return ErrComentarioBloqueado
	}
	return nil
}

// crecerParaElTexto alarga hacia abajo el cuadro de un texto libre en el que no cabe lo que dice
// ahora: lo que se sale no se ve.
func (l *lienzo) crecerParaElTexto(dict pdfDict, giro int) {
	r, ok := l.rectangulo(dict["Rect"])
	letra, texto := nuevaLetraAnot(), l.d.loQueDice(dict)
	if !ok || !letra.escribe(texto) {
		return
	}
	cuadro, conLlamada := r, dict["CL"] != nil
	if rd := l.reales(dict["RD"]); conLlamada && len(rd) == 4 {
		cuadro = [4]float64{r[0] + rd[0], r[1] + rd[1], r[2] - rd[2], r[3] - rd[3]}
	}
	da, _ := l.d.resolver(dict["DA"]).(pdfString)
	a := Anotacion{Texto: texto, letra: letra, ajena: !esTextoLibrePropio(string(da))}
	a.Rect, _ = cajaDerecha(cuadro, giro)
	a.Tamano, _ = l.estiloDelTexto(dict)
	falta := a.altoDelTexto() - a.Rect[3]
	if falta <= 0 {
		return
	}
	abajo := desdeVisto(giro, [2]float64{}, 0, -falta)
	nuevo := unirCajas(cuadro, [4]float64{cuadro[0] + abajo[0], cuadro[1] + abajo[1], cuadro[2] + abajo[0], cuadro[3] + abajo[1]})
	caja := unirCajas(r, nuevo)
	if conLlamada {
		dict["RD"] = pdfArray{nuevo[0] - caja[0], nuevo[1] - caja[1], caja[2] - nuevo[2], caja[3] - nuevo[3]}
	}
	dict["Rect"] = rectPDF(caja)
}

// propiedadesLeidas añade a lo que se lee de un comentario lo que se le puede cambiar.
func (l *lienzo) propiedadesLeidas(ad pdfDict, leida *AnotacionLeida) {
	sub, relleno := pdfName(leida.Tipo), pdfName("IC")
	if v := l.opacidadDeAnotacion(ad); v < 1 {
		leida.Opacidad = v
	}
	if sub == "FreeText" {
		ad, relleno = copiaLlana(ad), "C"
		l.cuadroComoSeVe(ad) // el /C de los de antes no es su fondo
		if q, ok := comoEntero(l.d.resolver(ad["Q"])); ok && q >= 0 && q <= 2 {
			leida.Alineacion = int(q)
		}
	}
	cerrada, linea := slices.Contains(formasCerradas, sub), slices.Contains(conPuntas, sub)
	if sub == "FreeText" || cerrada || linea {
		if c, ok := rgbDeMK(l.d.resolver(ad[relleno])); ok {
			leida.Relleno = &c
		}
	}
	if sub == "FreeText" || slices.Contains(tiposConTrazo, sub) {
		leida.Grosor, _, leida.Guiones = l.bordeDeAnotacion(ad)
	}
	if cerrada {
		leida.Nube = (&marcado{l: l, ad: ad}).intensidadNube()
	}
	if p := l.puntasDe(ad); linea && p != [2]string{"None", "None"} {
		leida.Puntas = &p
	}
	f, _ := comoEntero(l.d.resolver(ad["F"]))
	leida.SoloLectura = f&anotSoloLectura != 0
}

// opacarSello deja ver a través de un sello. Su dibujo es de quien lo hizo y no se toca: se mete
// entero en un grupo, que es lo que se pinta con esa opacidad. El de los nuestros ya la trae.
func (e *PDFEnsamblador) opacarSello(doc *PDFDoc, dict pdfDict, v float64) error {
	l := &lienzo{d: doc}
	antes := l.opacidadDeAnotacion(dict)
	opacidadEn(dict, v)
	suyo, ok := l.refDeApariencia(dict)
	if !ok {
		return nil // sin dibujo, lo hace el lector, con su /CA
	}
	ap, _ := doc.resolver(suyo).(*pdfStream)
	recursos, _ := doc.resolver(ap.Dict["Resources"]).(pdfDict)
	estados, _ := doc.resolver(recursos["ExtGState"]).(pdfDict)
	if estados["SytueAnotGS"] != nil {
		datos, err := doc.datosDeFlujo(ap)
		if err != nil {
			return err
		}
		recursos = copiaLlana(recursos)
		recursos["ExtGState"] = pdfDict{"SytueAnotGS": estadoOpaco(v)}
		nuevo := copiaLlana(ap.Dict)
		nuevo["Resources"] = recursos
		for _, k := range []pdfName{"Filter", "DecodeParms", "Length"} {
			delete(nuevo, k)
		}
		e.ponerDibujo(dict, nuevo, datos)
		return nil
	}
	dentro, _ := doc.resolver(recursos["XObject"]).(pdfDict)
	if grupo, ok := dentro["SytueOpaco"].(pdfRef); ok {
		// Ya se le cambió: el suyo está dentro.
		if gs, _ := doc.resolver(estados["SytueOpacoGS"]).(pdfDict); gs != nil {
			antes /= max(0.01, comoReal(doc.resolver(gs["ca"])))
		}
		envuelto, _ := doc.resolver(grupo).(*pdfStream)
		if envuelto == nil {
			return inputError("This stamp cannot have that opacity.")
		}
		recursos, _ = doc.resolver(envuelto.Dict["Resources"]).(pdfDict)
		dentro, _ = doc.resolver(recursos["XObject"]).(pdfDict)
		suyo, _ = dentro["SytueSello"].(pdfRef)
		ap, _ = doc.resolver(suyo).(*pdfStream)
	}
	if ap == nil {
		return inputError("This stamp cannot have that opacity.")
	}
	delete(dict, "AS")
	if v >= antes {
		opacidadEn(dict, antes) // más de lo que trae su dibujo no puede ser
		dict["AP"] = pdfDict{"N": suyo}
		return nil
	}
	caja, ok := l.cajaDeDibujo(ap)
	if !ok {
		return inputError("This stamp cannot have that opacity.")
	}
	grupo := e.reservar()
	e.cuerpos[grupo-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": rectPDF(caja),
		"Group":     pdfDict{"S": pdfName("Transparency")},
		"Resources": pdfDict{"XObject": pdfDict{"SytueSello": suyo}},
	}, flujo: []byte("/SytueSello Do\n"), esFlujo: true}
	e.ponerDibujo(dict, pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": rectPDF(caja),
		"Resources": pdfDict{
			"ExtGState": pdfDict{"SytueOpacoGS": estadoOpaco(v / antes)},
			"XObject":   pdfDict{"SytueOpaco": pdfRef{Num: grupo}},
		},
	}, []byte("/SytueOpacoGS gs /SytueOpaco Do\n"))
	return nil
}

func estadoOpaco(v float64) pdfDict {
	return pdfDict{"Type": pdfName("ExtGState"), "ca": v, "CA": v}
}

func (e *PDFEnsamblador) ponerDibujo(dict, forma pdfDict, datos []byte) {
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: forma, flujo: datos, esFlujo: true}
	dict["AP"] = pdfDict{"N": pdfRef{Num: num}}
}

// refDeApariencia es el objeto de aparienciaNormal.
func (l *lienzo) refDeApariencia(ad pdfDict) (pdfRef, bool) {
	busca := l.aparienciaNormal(ad)
	if busca == nil {
		return pdfRef{}, false
	}
	ap, _ := l.d.resolver(ad["AP"]).(pdfDict)
	if r, ok := ap["N"].(pdfRef); ok && l.d.resolver(r) == pdfObj(busca) {
		return r, true
	}
	estados, _ := l.d.resolver(ap["N"]).(pdfDict)
	for _, v := range estados {
		if r, ok := v.(pdfRef); ok && l.d.resolver(r) == pdfObj(busca) {
			return r, true
		}
	}
	return pdfRef{}, false
}

// cajaDeDibujo es lo que ocupa una apariencia pasada por su /Matrix: lo que se encaja en /Rect.
func (l *lienzo) cajaDeDibujo(ap *pdfStream) ([4]float64, bool) {
	caja, ok := l.rectangulo(ap.Dict["BBox"])
	if v := l.reales(ap.Dict["Matrix"]); len(v) == 6 {
		m := matriz(v)
		caja = unirCajas(rectEn(m, caja), rectEn(m, [4]float64{caja[0], caja[3], caja[2], caja[1]}))
	}
	return caja, ok && caja[2] > caja[0] && caja[3] > caja[1]
}

// grupoDePDFA es el /Group con el que una página puede llevar algo transparente sin dejar de ser
// PDF/A; nil si no hace falta, o si no puede de ninguna manera.
func (d *PDFDoc) grupoDePDFA() pdfDict {
	if dec, ok := d.declaraPDFA(); ok && dec.parte != "1" && componentesIntencion(d) == 0 {
		return grupoTransparenciaRGB()
	}
	return nil
}

// admitirTransparencia le pone el suyo a las páginas en las que algo deja ver lo de debajo.
func (d *PDFDoc) admitirTransparencia(paginas map[int]bool, cambiados map[int]objetoSalida) {
	grupo := d.grupoDePDFA()
	if grupo == nil {
		return
	}
	for i := range paginas {
		num := d.paginas[i].num
		pagina, ok := cambiados[num].valor.(pdfDict)
		if !ok {
			nodo, _ := d.resolver(pdfRef{Num: num}).(pdfDict)
			pagina = copiaLlana(nodo)
		}
		if num == 0 || len(pagina) == 0 || pagina["Group"] != nil {
			continue
		}
		pagina["Group"] = grupo
		cambiados[num] = objetoSalida{valor: pagina}
	}
}
