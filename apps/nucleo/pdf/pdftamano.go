// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// TamanoDePagina dice cómo queda el papel de una página y qué se hace con lo que lleva.
type TamanoDePagina struct {
	// Paginas son las que cambian, desde 0; vacío, todas.
	Paginas []int
	// Papel es el ancho y el alto de la hoja en puntos, como se ve.
	Papel [2]float64
	// Fija deja la hoja como está escrita. Sin ella se pone de pie o tumbada según esté cada
	// página, que es lo que se espera al pasar a A4 un documento con alguna tabla apaisada.
	Fija bool
	// Contenido dice si se amplía o se reduce.
	Contenido ContenidoEnPapel
	// Margen, en puntos, es lo que queda libre por los cuatro lados.
	Margen float64
	// Posicion es dónde se pone lo que no llena la hoja; vacío, en el centro.
	Posicion PosicionCapa
}

// ContenidoEnPapel es qué se hace con el contenido de una página al cambiarla de papel.
type ContenidoEnPapel string

const (
	// ContenidoAjustado se amplía o se reduce hasta llenar la hoja sin deformarse.
	ContenidoAjustado ContenidoEnPapel = "ajustar"
	// ContenidoReducido solo cambia si no cabe.
	ContenidoReducido ContenidoEnPapel = "reducir"
	// ContenidoIgual no cambia nunca: lo que no quepa queda fuera de la hoja.
	ContenidoIgual ContenidoEnPapel = "igual"
)

// papelMaximo es el lado más largo que admite un PDF (§C.2), y papelMinimo el de una etiqueta.
const papelMinimo, papelMaximo = 10.0, 14400.0

// tamanoDesdeCampos lee lo que pide un formulario: «papel» es «ancho,alto» en puntos;
// «orientacion», «vertical» u «horizontal», o nada para la de cada página; «contenido»,
// «margen», «posicion» y «paginas», como en TamanoDePagina.
func tamanoDesdeCampos(doc *PDFDoc, fields map[string]string) ([]byte, error) {
	paginas, err := optionalPages(fields["paginas"], doc)
	if err != nil {
		return nil, err
	}
	o := TamanoDePagina{Paginas: paginas, Posicion: CapaCentro}
	ancho, alto, _ := strings.Cut(fields["papel"], ",")
	for i, lado := range []string{ancho, alto} {
		if o.Papel[i], err = porcentaje(cmp.Or(strings.TrimSpace(lado), "?"), 0, papelMinimo, papelMaximo); err != nil {
			return nil, err
		}
	}
	corto, largo := min(o.Papel[0], o.Papel[1]), max(o.Papel[0], o.Papel[1])
	switch strings.TrimSpace(fields["orientacion"]) {
	case "":
	case "vertical":
		o.Papel, o.Fija = [2]float64{corto, largo}, true
	case "horizontal":
		o.Papel, o.Fija = [2]float64{largo, corto}, true
	default:
		return nil, inputError("The orientation must be vertical or horizontal.")
	}
	switch o.Contenido = ContenidoEnPapel(cmp.Or(strings.TrimSpace(fields["contenido"]), string(ContenidoAjustado))); o.Contenido {
	case ContenidoAjustado, ContenidoReducido, ContenidoIgual:
	default:
		return nil, inputError("The content must be ajustar, reducir or igual.")
	}
	if o.Margen, err = porcentaje(fields["margen"], 0, 0, corto/2-1); err != nil {
		return nil, err
	}
	if s := strings.TrimSpace(fields["posicion"]); s != "" && s != string(CapaCentro) {
		if o.Posicion = LayerPosition(s); string(o.Posicion) != s {
			return nil, inputError(fmt.Sprintf("%q is not a position.", s))
		}
	}
	return CambiarTamanoPDF(doc, o)
}

// CambiarTamanoPDF devuelve una copia con esas páginas en otro papel. Lo que llevan encima va
// con ellas: comentarios, campos, enlaces, y los marcadores y enlaces que apuntan a un sitio
// de la página. Lo que un recorte escondía sigue sin verse.
func CambiarTamanoPDF(doc *PDFDoc, o TamanoDePagina) ([]byte, error) {
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: changing the page size rewrites the document", ErrInvalidaFirmas)
	}
	c := cambioDeTamano{porPagina: map[int]matriz{}, porObjeto: map[int]matriz{}, mosaicos: map[mosaicoLlevado]int{}}
	hojas := map[int][4]float64{}
	for _, i := range todasSiNada(doc, o.Paginas) {
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		if m, hoja, cambia := o.enSuHoja(p); cambia {
			c.porPagina[i], hojas[i] = m, hoja
			if p.num != 0 {
				c.porObjeto[p.num] = m
			}
		}
	}
	if len(hojas) == 0 {
		return nil, &OperationFailure{Status: 422, Code: "pdf_size_same", Message: "These pages are already that size."}
	}
	e := NuevoEnsambladorPDF()
	e.tamano = &c
	movidas := map[int]bool{}
	for i, p := range doc.paginas {
		if err := e.anadirPagina(doc, i, 0, opcionesPagina{}); err != nil {
			return nil, err
		}
		if m, hay := c.porPagina[i]; hay {
			e.ponerEnHoja(p, m, hojas[i])
			e.llevarAnotaciones(e.ultimaPendiente(), m, movidas)
		}
	}
	e.ConservarFormulario(doc)
	return e.Bytes()
}

// enSuHoja es la matriz que lleva lo de la página a su hoja nueva, y la /MediaBox de esta. No
// cambia la que ya está así.
func (o TamanoDePagina) enSuHoja(p PDFPagina) (m matriz, hoja [4]float64, cambia bool) {
	ancho, alto := medidaVista(p)
	papel := o.Papel
	if !o.Fija && ancho != alto && (ancho > alto) != (papel[0] > papel[1]) {
		papel[0], papel[1] = papel[1], papel[0]
	}
	unidad := comoReal(p.dict["UserUnit"])
	if unidad <= 0 {
		unidad = 1
	}
	libre := [2]float64{papel[0] - 2*o.Margen, papel[1] - 2*o.Margen}
	s := min(libre[0]/ancho, libre[1]/alto)
	if o.Contenido == ContenidoIgual || o.Contenido == ContenidoReducido && s > unidad {
		s = unidad
	}
	sobra := [2]float64{libre[0] - s*ancho, libre[1] - s*alto}
	x, y := sobra[0]/2, sobra[1]/2
	switch pos := string(o.Posicion); {
	case strings.HasSuffix(pos, "-izquierda"):
		x = 0
	case strings.HasSuffix(pos, "-derecha"):
		x = sobra[0]
	}
	switch pos := string(o.Posicion); {
	case strings.HasPrefix(pos, "superior-"):
		y = 0
	case strings.HasPrefix(pos, "inferior-"):
		y = sobra[1]
	}
	nueva := PDFPagina{Rotacion: p.Rotacion, Caja: [4]float64{0, 0, papel[0], papel[1]}}
	if p.Rotacion%180 != 0 {
		nueva.Caja = [4]float64{0, 0, papel[1], papel[0]}
	}
	deVuelta, _ := matrizBase(nueva).inversa()
	m = matrizBase(p).por(matriz{s, 0, 0, s, x + o.Margen, y + o.Margen}).por(deVuelta)
	igual := unidad == 1 && p.media == p.Caja && math.Abs(s-1) < 1e-4 &&
		math.Abs(papel[0]-ancho) < 0.01 && math.Abs(papel[1]-alto) < 0.01
	return m, nueva.Caja, !igual
}

// ponerEnHoja cambia el papel de la última página añadida y lleva a él su contenido.
func (e *PDFEnsamblador) ponerEnHoja(p PDFPagina, m matriz, hoja [4]float64) {
	pp := e.ultimaPendiente()
	// El recorte es lo que se veía: una hoja mayor enseñaría lo que la /CropBox escondía.
	e.prepararContenido(pp, matrizCM(m)+"\n"+rectanguloPDF(p.Caja)+" W n\n")
	e.llevarMosaicos(pp, m)
	l := &lienzo{d: pp.origen}
	for _, k := range []pdfName{"BleedBox", "TrimBox", "ArtBox"} {
		caja, ok := l.rectangulo(p.dict[k])
		delete(pp.dict, k)
		caja = cruce(caja, p.Caja)
		if !ok || caja[2]-caja[0] < 1 || caja[3]-caja[1] < 1 || caja[2]-caja[0] > p.Caja[2]-p.Caja[0]-0.5 && caja[3]-caja[1] > p.Caja[3]-p.Caja[1]-0.5 {
			continue // la de la página entera pasa a ser la de la hoja, que es la de por defecto
		}
		if caja = cruce(rectEn(m, caja), hoja); caja[2]-caja[0] >= 3 && caja[3]-caja[1] >= 3 {
			pp.dict[k] = rectPDF(caja)
		}
	}
	for _, k := range []pdfName{"CropBox", "UserUnit", "Thumb"} {
		delete(pp.dict, k)
	}
	pp.dict["MediaBox"] = rectPDF(hoja)
	if zonas, ok := e.directo(pp.dict["VP"], 6).(pdfArray); ok {
		for _, x := range zonas {
			if zona, ok := x.(pdfDict); ok {
				if caja, ok := l.rectangulo(zona["BBox"]); ok {
					zona["BBox"] = rectPDF(rectEn(m, caja))
				}
				escalarMedida(zona, escalaDe(m))
			}
		}
		pp.dict["VP"] = zonas
	}
}

func cruce(a, b [4]float64) [4]float64 {
	return [4]float64{max(a[0], b[0]), max(a[1], b[1]), min(a[2], b[2]), min(a[3], b[3])}
}

// llevarMosaicos mueve los mosaicos y degradados que usa la página: van en las coordenadas del
// papel y no en las del trazado (§8.7.3.1), así que un «cm» no los toca. Los suyos: un
// formulario que use el mismo ya se mueve entero.
func (e *PDFEnsamblador) llevarMosaicos(pp *paginaPendiente, m matriz) {
	recursos := e.copiaDeSalida(pp.dict["Resources"])
	mosaicos := e.copiaDeSalida(recursos["Pattern"])
	if len(mosaicos) == 0 {
		return
	}
	l := &lienzo{d: pp.origen}
	for _, k := range clavesOrdenadas(mosaicos) {
		o, llave := objetoSalida{valor: mosaicos[k]}, mosaicoLlevado{m: m}
		if r, ok := mosaicos[k].(pdfRef); ok && r.Num > 0 && r.Num <= len(e.cuerpos) {
			o, llave.num = e.cuerpos[r.Num-1], r.Num
		}
		if num, ya := e.tamano.mosaicos[llave]; ya && llave.num != 0 {
			mosaicos[k] = pdfRef{Num: num}
			continue
		}
		original, ok := o.valor.(pdfDict)
		if !ok {
			continue
		}
		suya := identidad
		if v := l.reales(e.directo(original["Matrix"], 2)); len(v) == 6 {
			suya = matriz(v)
		}
		nueva := pdfArray{}
		for _, v := range suya.por(m) {
			nueva = append(nueva, v)
		}
		dict := maps.Clone(original)
		dict["Matrix"] = nueva
		o.valor = dict
		num := e.reservar()
		e.cuerpos[num-1] = o
		mosaicos[k], e.tamano.mosaicos[llave] = pdfRef{Num: num}, num
	}
	recursos["Pattern"] = mosaicos
	pp.dict["Resources"] = recursos
}

// escalarAnotacion agranda lo que una anotación dice en puntos aparte de dónde está: bordes,
// letra, rabillos. Su dibujo no hace falta, porque se estira a su /Rect; pero quien la vuelva a
// dibujar parte de estos números.
func (e *PDFEnsamblador) escalarAnotacion(doc *PDFDoc, dict pdfDict, s float64) {
	por := func(v pdfObj) pdfObj {
		switch n := v.(type) {
		case int64, float64:
			return comoReal(n) * s
		}
		return v
	}
	todos := func(v pdfObj) pdfObj {
		lista, ok := v.(pdfArray)
		if !ok {
			return v
		}
		for i := range lista {
			if dentro, ok := lista[i].(pdfArray); ok {
				for j := range dentro {
					dentro[j] = por(dentro[j])
				}
				continue
			}
			lista[i] = por(lista[i])
		}
		return lista
	}
	for _, k := range []pdfName{"LL", "LLE", "LLO"} {
		dict[k] = por(e.deSalida(dict[k]))
	}
	for _, k := range []pdfName{"Border", "RD", "CO"} {
		dict[k] = todos(e.directo(dict[k], 3))
	}
	if borde, ok := e.directo(dict["BS"], 3).(pdfDict); ok {
		borde["W"], borde["D"] = por(borde["W"]), todos(borde["D"])
		if borde["W"] == nil {
			borde["W"] = s // sin decirlo es 1
		}
		dict["BS"] = borde
	}
	for _, k := range []pdfName{"DS", "RC"} {
		if t := e.deSalida(dict[k]); comoCadena(t) != "" {
			dict[k] = cadenaDeTexto(conLetraDe(doc.textoDe(t), s))
		}
	}
	if da, ok := e.letraDeAnotacion(doc, dict); ok {
		if nueva := conTamanoEnDA(string(da), s); nueva != string(da) {
			dict["DA"] = pdfString(nueva)
		}
	}
	escalarMedidaDe(e, dict, s)
	for k, v := range dict {
		if v == nil {
			delete(dict, k)
		}
	}
}

// letraDeAnotacion es el /DA de una anotación; el de un campo puede estar en quien la contiene
// o en el formulario entero.
func (e *PDFEnsamblador) letraDeAnotacion(doc *PDFDoc, dict pdfDict) (pdfString, bool) {
	if sub, _ := e.deSalida(dict["Subtype"]).(pdfName); sub != "Widget" {
		da, ok := e.deSalida(dict["DA"]).(pdfString)
		return da, ok
	}
	for nodo, salto := dict, 0; nodo != nil && salto < 32; salto++ {
		if da, ok := e.deSalida(nodo["DA"]).(pdfString); ok {
			return da, true
		}
		nodo, _ = e.deSalida(nodo["Parent"]).(pdfDict)
	}
	da, ok := doc.resolver(doc.formulario()["DA"]).(pdfString)
	return da, ok
}

// conTamanoEnDA cambia el tamaño de letra de un /DA; el automático, que es 0, se queda.
func conTamanoEnDA(da string, s float64) string {
	partes, cambia := strings.Fields(da), false
	for i, op := range partes {
		if op == "Tf" && i > 0 {
			if tam, err := strconv.ParseFloat(partes[i-1], 64); err == nil && tam != 0 {
				partes[i-1], cambia = numPDF(tam*s), true
			}
		}
	}
	if !cambia {
		return da
	}
	return strings.Join(partes, " ")
}

var tamanoEnEstilo = expresion.Perezosa(`(font-size:\s*|font:[^;"']*?)(\d+(?:\.\d+)?)(\s*pt)`)

// conLetraDe cambia los tamaños en puntos de un texto con estilos (§12.7.3.4).
func conLetraDe(estilo string, s float64) string {
	return tamanoEnEstilo.ReplaceAllStringFunc(estilo, func(t string) string {
		m := tamanoEnEstilo.FindStringSubmatch(t)
		tam, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return t
		}
		return m[1] + numPDF(tam*s) + m[3]
	})
}

func escalarMedidaDe(e *PDFEnsamblador, dict pdfDict, s float64) {
	if dict["Measure"] != nil {
		dict["Measure"] = e.directo(dict["Measure"], 5)
		escalarMedida(dict, s)
	}
}

// escalarMedida deja que lo medido siga midiendo lo mismo: si el plano se amplía, cada punto
// son menos metros. `dict` es quien lleva el /Measure, ya sin referencias.
func escalarMedida(dict pdfDict, s float64) {
	medida, _ := dict["Measure"].(pdfDict)
	for _, k := range []pdfName{"X", "Y"} {
		// El primero pasa de puntos a la unidad mayor; los demás, de una unidad a otra.
		if formatos, _ := medida[k].(pdfArray); len(formatos) > 0 {
			if f, ok := formatos[0].(pdfDict); ok && f["C"] != nil {
				f["C"] = comoReal(f["C"]) / s
			}
		}
	}
	if razon, ok := strings.CutPrefix(comoCadena(medida["R"]), "1:"); ok {
		if n, err := strconv.ParseFloat(strings.TrimSpace(razon), 64); err == nil {
			medida["R"] = cadenaDeTexto("1:" + numPDF(n/s))
		}
	}
}

// cambioDeTamano es a dónde va cada página que cambia de papel, por su lugar y por su objeto.
type cambioDeTamano struct {
	porPagina, porObjeto map[int]matriz
	// mosaicos son los ya movidos: el mismo en cien páginas se escribe una vez.
	mosaicos map[mosaicoLlevado]int
}

// caja es a dónde va una de esa página; sin cambio, se queda.
func (c *cambioDeTamano) caja(pagina int, r [4]float64) [4]float64 {
	if c != nil {
		if m, hay := c.porObjeto[pagina]; hay {
			return rectEn(m, r)
		}
	}
	return r
}

type mosaicoLlevado struct {
	num int
	m   matriz
}

// destino lleva un destino explícito (§12.3.2.2) al sitio nuevo de lo que enseñaba. `copia` es
// el array ya copiado.
func (c *cambioDeTamano) destino(doc *PDFDoc, origen, copia pdfArray) {
	if len(origen) < 2 || len(copia) != len(origen) {
		return
	}
	r, _ := origen[0].(pdfRef)
	m, hay := c.porObjeto[r.Num]
	modo, _ := doc.resolver(origen[1]).(pdfName)
	if !hay {
		return
	}
	// Qué es cada número: 0, una x; 1, una y.
	ejes := map[pdfName][]int{
		"XYZ": {0, 1}, "FitH": {1}, "FitBH": {1}, "FitV": {0}, "FitBV": {0}, "FitR": {0, 1, 0, 1},
	}[modo]
	for i, eje := range ejes {
		if i+2 >= len(origen) {
			return
		}
		switch v := doc.resolver(origen[i+2]).(type) {
		case int64, float64:
			copia[i+2] = m[3*eje]*comoReal(v) + m[4+eje]
		}
	}
}

// elemento lleva las cajas (/BBox) de un elemento del árbol de etiquetas, que están en las
// coordenadas de su página.
func (c *cambioDeTamano) elemento(e *PDFEnsamblador, doc *PDFDoc, origen, copia pdfDict) {
	if origen["A"] == nil || origen["S"] == nil || origen["P"] == nil {
		return
	}
	r, ok := origen["Pg"].(pdfRef)
	if !ok {
		hijos, _ := doc.resolver(origen["K"]).(pdfArray)
		if len(hijos) == 0 {
			hijos = pdfArray{origen["K"]}
		}
		hijo, _ := doc.resolver(hijos[0]).(pdfDict)
		r, _ = hijo["Pg"].(pdfRef)
	}
	m, hay := c.porObjeto[r.Num]
	if !hay {
		return
	}
	l := &lienzo{d: doc}
	atributos := e.directo(copia["A"], 6)
	lista, varios := atributos.(pdfArray)
	if !varios {
		lista = pdfArray{atributos}
	}
	for _, x := range lista {
		if a, ok := x.(pdfDict); ok {
			if caja, ok := l.rectangulo(a["BBox"]); ok {
				a["BBox"] = rectPDF(rectEn(m, caja))
				copia["A"] = atributos
			}
		}
	}
}
