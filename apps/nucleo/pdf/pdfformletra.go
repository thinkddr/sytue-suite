// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La letra con la que se escribe un campo, al rellenarlo y al redibujarlo al pintar
// —sin apariencia o con /NeedAppearances—: la que nombra su /DA en el /DR del
// formulario, como hacen PDFium, Foxit y Poppler. Con la Helvetica de siempre,
// el «8» de un campo en Courier New (bug2055455.pdf de pdf.js) salía de palo
// seco, más alto y 3 puntos más abajo que en PDFium.
package pdf

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// letraDelDA es una letra del /DR del formulario lista para escribir un campo:
// codifica con su propia codificación, mide con sus anchuras y centra con su
// ascendente y su descendente.
type letraDelDA struct {
	de *PDFDoc
	f  *fuentePDF
	// recurso es el valor de /DR /Font tal cual, referencia o diccionario: el
	// flujo de la apariencia lo usa sin copiarlo.
	recurso   pdfObj
	asc, desc float64
}

// letraDelDA busca la letra del /DA en el /DR del formulario. Es nil si no
// está, si es una Type3, si no tiene alguna de las letras que hay que escribir o
// si es una compuesta de códigos propios (Identity) sin incrustar: esos códigos
// son los glifos de una fuente que quien lo abra puede no tener.
func (l *lienzo) letraDelDA(da string, campo CampoFormulario, valor string) *letraAnot {
	ref, fd := l.fuenteDelDA(da)
	if fd == nil {
		return nil
	}
	switch sub, _ := l.d.resolver(fd["Subtype"]).(pdfName); sub {
	case "Type1", "MMType1", "TrueType", "Type0":
	default:
		return nil
	}
	letra := &letraDelDA{de: l.d, f: l.fuenteDeDict(fd, refClave(ref)), recurso: ref}
	if letra.f.dosBytes && letra.f.cmap == nil && !letra.f.incrustada() {
		return nil
	}
	for _, t := range append(loQueEscribe(campo, valor), " ") {
		if _, err := letra.codigos(strings.ReplaceAll(strings.ReplaceAll(t, "\r", ""), "\n", "")); err != nil {
			return nil
		}
	}
	letra.asc, letra.desc = l.metricasVerticales(fd, letra.f.nombreBase)
	return &letraAnot{doc: letra}
}

// loQueEscribe son los textos que se ven en un campo con ese valor.
func loQueEscribe(campo CampoFormulario, valor string) []string {
	switch {
	case campo.Contrasena:
		valor = "•"
	case valor == listaSinEleccion:
		valor = ""
	}
	if campo.Tipo == CampoLista {
		return append([]string{valor}, campo.Opciones...)
	}
	if e := campo.elegidas(valor); campo.Tipo == CampoDesplegable && len(e) > 0 {
		valor = e[0]
	}
	return []string{valor}
}

// fuenteDelDA es la fuente que nombra el /DA en el /DR del formulario: lo que hay en
// /DR /Font y su diccionario, o nil si no está.
func (l *lienzo) fuenteDelDA(da string) (pdfObj, pdfDict) {
	return l.fuenteDelDAEn(da, l.d.formulario())
}

// fuenteDelDAEn busca la fuente del /DA en los /DR de los diccionarios dados (widget, campo,
// formulario), por orden de preferencia.
func (l *lienzo) fuenteDelDAEn(da string, dicts ...pdfDict) (pdfObj, pdfDict) {
	nombre := pdfName(nombreLetraDA(da))
	if nombre == "" {
		return nil, nil
	}
	for _, d := range dicts {
		if d == nil {
			continue
		}
		dr, _ := l.d.resolver(d["DR"]).(pdfDict)
		fuentes, _ := l.d.resolver(dr["Font"]).(pdfDict)
		if ref := fuentes[nombre]; ref != nil {
			if fd, ok := l.d.resolver(ref).(pdfDict); ok {
				return ref, fd
			}
		}
	}
	return nil, nil
}

// fuenteEstandarDelDA resuelve los alias estándar de Acrobat (/Helv, /TiRo, /Cour y sus
// variantes) cuando el formulario no incluye diccionario /DR.
func fuenteEstandarDelDA(nombre string) *fuentePDF {
	switch nombre {
	case "Helv", "Helvetica":
		return &fuentePDF{nombreBase: "Helvetica"}
	case "HeBo", "Helvetica-Bold":
		return &fuentePDF{nombreBase: "Helvetica-Bold", negrita: true}
	case "HeOb", "Helvetica-Oblique":
		return &fuentePDF{nombreBase: "Helvetica-Oblique", italica: true}
	case "HeBI", "Helvetica-BoldOblique":
		return &fuentePDF{nombreBase: "Helvetica-BoldOblique", negrita: true, italica: true}
	case "TiRo", "Times-Roman":
		return &fuentePDF{nombreBase: "Times-Roman", conRemate: true}
	case "TiBo", "Times-Bold":
		return &fuentePDF{nombreBase: "Times-Bold", negrita: true, conRemate: true}
	case "TiIt", "Times-Italic":
		return &fuentePDF{nombreBase: "Times-Italic", italica: true, conRemate: true}
	case "TiBI", "Times-BoldItalic":
		return &fuentePDF{nombreBase: "Times-BoldItalic", negrita: true, italica: true, conRemate: true}
	case "Cour", "Courier":
		return &fuentePDF{nombreBase: "Courier", deAnchoFijo: true}
	case "CoBo", "Courier-Bold":
		return &fuentePDF{nombreBase: "Courier-Bold", negrita: true, deAnchoFijo: true}
	case "CoOb", "Courier-Oblique":
		return &fuentePDF{nombreBase: "Courier-Oblique", italica: true, deAnchoFijo: true}
	case "CoBI", "Courier-BoldOblique":
		return &fuentePDF{nombreBase: "Courier-BoldOblique", negrita: true, italica: true, deAnchoFijo: true}
	}
	return nil
}

// fuenteParecidaDelDA es esa fuente ya leída, para poner otra que se le parezca; si no está en
// /DR reconoce también los alias estándar del /DA (/Helv, /TiRo, /Cour, etc.).
func (l *lienzo) fuenteParecidaDelDA(da string, dicts ...pdfDict) *fuentePDF {
	todos := append(slices.Clone(dicts), l.d.formulario())
	if ref, fd := l.fuenteDelDAEn(da, todos...); fd != nil {
		return l.fuenteDeDict(fd, refClave(ref))
	}
	return fuenteEstandarDelDA(nombreLetraDA(da))
}

// letraParaRellenar es la letra con la que se escribe un campo al rellenarlo: la que pide
// el impreso, si tiene todas las letras, y si no la Liberation que más se le parece,
// incrustada, que además del latino tiene el griego y el cirílico. En un PDF/A, donde toda
// letra va incrustada, tampoco vale la del impreso si no lo está. Es nil si ninguna sabe
// escribirlo: un nombre en chino o en árabe.
func (l *lienzo) letraParaRellenar(da string, campo CampoFormulario, valor string) *letraAnot {
	if letra := l.letraDelDA(da, campo, valor); letra != nil {
		if _, archivo := l.d.declaraPDFA(); !archivo || letra.doc.f.incrustada() {
			return letra
		}
	}
	letra := letraParecida(l.fuenteParecidaDelDA(da))
	if slices.ContainsFunc(loQueEscribe(campo, valor), func(t string) bool { return !letra.escribe(t) }) {
		return nil
	}
	return letra
}

// codigos escribe un texto, que llega en orden de lectura, en la codificación de la letra y
// en el orden en que se ve; el árabe, con cada letra en la forma que le toca.
func (d *letraDelDA) codigos(texto string) (pdfString, error) {
	if necesitaModelado(texto) {
		return codificarArabe(texto, d.f, nil, true, [2]bool{})
	}
	return d.f.codificar(ordenLogico(texto))
}

// tj es el operando de Tj para el texto, en hexadecimal.
func (d *letraDelDA) tj(texto string) string {
	codigos, err := d.codigos(texto)
	if err != nil {
		return "()"
	}
	return "<" + fmt.Sprintf("%X", []byte(codigos)) + ">"
}

// ancho es el ancho del texto en milésimas de em.
func (d *letraDelDA) ancho(texto string) float64 {
	codigos, err := d.codigos(texto)
	if err != nil {
		return 0
	}
	total := 0.0
	for _, g := range d.f.decodificar(codigos) {
		total += g.ancho
	}
	return total
}

// nombreLetraDA es el nombre de la letra de un /DA («/Helv 0 Tf 0 g» da
// «Helv»), o "" si no la nombra.
func nombreLetraDA(da string) string {
	campos := strings.Fields(da)
	for i := len(campos) - 1; i >= 2; i-- {
		if campos[i] == "Tf" && strings.HasPrefix(campos[i-2], "/") {
			return campos[i-2][1:]
		}
	}
	return ""
}

// metricasVerticales son el ascendente y el descendente con los que PDFium
// coloca el texto de un campo: los del descriptor si dice /Ascent, con el
// descendente siempre hacia abajo (un /Descent 200 cuenta como −200), y si no,
// los de su letra estándar. Medido con campos de prueba: con /Ascent 1000 y
// /Descent −100 la primera base de un campo de varias líneas queda a 10
// puntos (de letra de 10) del borde y la segunda 11 más abajo.
func (l *lienzo) metricasVerticales(fd pdfDict, nombreBase string) (asc, desc float64) {
	if arr, ok := l.d.resolver(fd["DescendantFonts"]).(pdfArray); ok && len(arr) > 0 {
		fd, _ = l.d.resolver(arr[0]).(pdfDict) // en una compuesta, el de su descendiente
	}
	desc0, _ := l.d.resolver(fd["FontDescriptor"]).(pdfDict)
	if a := comoReal(l.d.resolver(desc0["Ascent"])); a != 0 {
		return a, -math.Abs(comoReal(l.d.resolver(desc0["Descent"])))
	}
	return metricasVerticalesEstandar(nombreBase)
}

// metricasVerticalesEstandar son el ascendente y el descendente que PDFium da a
// las catorce estándar y a sus nombres de Windows (Arial, Times New Roman,
// Courier New) cuando el PDF no trae descriptor, medidos a 100 puntos. Los de
// cualquier otro nombre son los de su letra de sustitución.
func metricasVerticalesEstandar(nombreBase string) (asc, desc float64) {
	if !esEstandarOAlias(nombreBase) {
		return 872, -255
	}
	if esSubconjunto(nombreBase) {
		nombreBase = nombreBase[7:]
	}
	clave := claveNombreFuente(nombreBase)
	negrita := strings.Contains(clave, "bold")
	inclinada := strings.Contains(clave, "italic") || strings.Contains(clave, "oblique")
	switch {
	case strings.Contains(clave, "courier"):
		if negrita {
			return 810, -250
		}
		return 802, -250
	case strings.Contains(clave, "times"):
		switch {
		case negrita && inclinada:
			return 870, -248
		case negrita:
			return 890, -248
		case inclinada:
			return 868, -250
		}
		return 878, -250
	case strings.Contains(clave, "symbol"):
		return 1010, -292
	case strings.Contains(clave, "zapf"):
		return 838, -152
	case negrita:
		return 962, -225
	case inclinada:
		return 950, -225
	}
	return 945, -225
}
