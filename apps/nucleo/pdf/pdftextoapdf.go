// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	// maxTextoAPDF es lo que se escribe de una vez: un libro largo cabe.
	maxTextoAPDF = 1 << 20
	// maxHojasDeTexto: un texto de casi todo saltos de línea da muchas más hojas que letras.
	maxHojasDeTexto  = 2000
	cuerpoDeTexto    = 11.0
	interlineaDeEl   = 1.35 * cuerpoDeTexto
	maxSangriaDeEl   = 0.5 // de lo ancho: más adentro no cabría nada
	tabuladorDeTexto = "    "
)

// TextoAPDF escribe un texto sin formato en un PDF nuevo, en hojas A4 de pie: es «crear un PDF
// con lo copiado». Cada línea suya es un párrafo, también en las etiquetas de accesibilidad, y
// guarda la sangría que traiga. `completo` es falso si algún carácter no lo tiene ninguna de
// nuestras letras —un emoji, el árabe— y en su sitio va un «?»; si son la mayoría, no se hace.
//
// ponytail: los huecos de dentro de una línea quedan en uno; una tabla copiada de una hoja de
// cálculo sale sin columnas. Si hace falta, separarla por sus tabuladores.
func TextoAPDF(texto string) (datos []byte, completo bool, err error) {
	muyLargo := &OperationFailure{Status: 413, Code: "payload_too_large", Message: "The text is too long for one PDF."}
	if len(texto) > maxTextoAPDF {
		return nil, false, muyLargo
	}
	texto = strings.ToValidUTF8(strings.TrimPrefix(texto, "\ufeff"), "\ufffd")
	texto = strings.TrimRightFunc(strings.Trim(saltosDeLinea.Replace(texto), "\n"), unicode.IsSpace)
	if texto == "" {
		return nil, false, &OperationFailure{Status: 422, Code: "pdf_text_empty", Message: "There is no text to write."}
	}

	r := &resumen{e: NuevoEnsambladorPDF(), letras: nuevoLetrero(), ancho: anchoPortada - 2*margenPortada}
	if sin, letras := r.letras.lasQueFaltan(texto); 2*sin > letras {
		return nil, false, fmt.Errorf("%w: %d de %d", ErrLetraSinSustituto, sin, letras)
	}
	r.fuentes = r.e.reservar()
	var lineas []lineaDeTexto
	for i, parrafo := range strings.Split(texto, "\n") {
		for _, l := range r.lineasDeTexto(parrafo) {
			lineas = append(lineas, lineaDeTexto{l, i})
		}
	}
	alto := altoPortada - 2*margenPortada
	porHoja := int(alto / interlineaDeEl)
	if len(lineas) > porHoja*maxHojasDeTexto {
		return nil, false, muyLargo
	}
	et := etiquetasDeTexto{e: r.e, documento: r.e.reservar(), ultimo: -1}
	for hoja := range slices.Chunk(lineas, porHoja) {
		trazo := et.escribirHoja(r.letras, hoja)
		r.anadirHoja(anchoPortada, altoPortada, trazo, nil)
		et.enHoja(r.e.paginas[len(r.e.paginas)-1])
	}
	et.acabar()
	datos, err = r.acabar()
	return datos, !r.letras.faltan, err
}

// lineaDeTexto es una línea ya medida y de qué párrafo es.
type lineaDeTexto struct {
	renglonDelResumen
	parrafo int
}

// lineasDeTexto parte un párrafo, con su sangría en todas sus líneas.
func (r *resumen) lineasDeTexto(parrafo string) []renglonDelResumen {
	modelo := renglonDelResumen{rotulado: rotulado{tam: cuerpoDeTexto}}
	dicho := strings.TrimLeftFunc(parrafo, unicode.IsSpace)
	if sangria := strings.ReplaceAll(parrafo[:len(parrafo)-len(dicho)], "\t", tabuladorDeTexto); sangria != "" {
		modelo.x = min(r.letras.ancho(sangria, modelo.rotulado), maxSangriaDeEl*r.ancho)
	}
	return r.parrafo(dicho, modelo, 0)
}

// etiquetasDeTexto lleva la cuenta de los párrafos según se escriben: uno que sigue en otra hoja
// es el mismo.
type etiquetasDeTexto struct {
	e         *PDFEnsamblador
	documento int
	ultimo    int // el párrafo abierto, y su elemento
	elemento  int
	parrafos  pdfArray
	marcas    map[int]pdfArray // de cada elemento, lo que pinta
	duenos    pdfArray         // de cada marca de la hoja
	hojas     pdfArray         // el /Nums del /ParentTree
}

func (et *etiquetasDeTexto) escribirHoja(letras *letrero, lineas []lineaDeTexto) string {
	var b strings.Builder
	et.duenos = nil
	y, abierta := altoPortada-margenPortada-cuerpoDeTexto, -1
	for _, l := range lineas {
		if l.texto != "" {
			if abierta != l.parrafo {
				if abierta >= 0 {
					b.WriteString("EMC\n")
				}
				b.WriteString("/P <</MCID " + strconv.Itoa(len(et.duenos)) + ">> BDC\n")
				abierta = l.parrafo
				et.duenos = append(et.duenos, et.elementoDe(l.parrafo))
			}
			b.WriteString(letras.escribir(l.rotulado, margenPortada+l.x, y, 0))
		}
		y -= interlineaDeEl
	}
	if abierta >= 0 {
		b.WriteString("EMC\n")
	}
	return b.String()
}

func (et *etiquetasDeTexto) elementoDe(parrafo int) pdfRef {
	if et.ultimo != parrafo {
		et.ultimo, et.elemento = parrafo, et.e.reservar()
		et.parrafos = append(et.parrafos, pdfRef{Num: et.elemento})
	}
	return pdfRef{Num: et.elemento}
}

// enHoja apunta en la hoja recién escrita lo que se ha marcado en ella.
func (et *etiquetasDeTexto) enHoja(num int) {
	if et.marcas == nil {
		et.marcas = map[int]pdfArray{}
	}
	hoja, _ := et.e.cuerpos[num-1].valor.(pdfDict)
	clave := int64(len(et.hojas) / 2)
	hoja["StructParents"], hoja["Tabs"] = clave, pdfName("S")
	et.hojas = append(et.hojas, clave, et.duenos)
	for i, dueno := range et.duenos {
		ref, _ := dueno.(pdfRef)
		et.marcas[ref.Num] = append(et.marcas[ref.Num], pdfDict{
			"Type": pdfName("MCR"), "Pg": pdfRef{Num: num}, "MCID": int64(i),
		})
	}
}

func (et *etiquetasDeTexto) acabar() {
	raiz := pdfRef{Num: et.e.reservar()}
	documento := pdfRef{Num: et.documento}
	for _, p := range et.parrafos {
		ref, _ := p.(pdfRef)
		et.e.cuerpos[ref.Num-1] = objetoSalida{valor: pdfDict{
			"Type": pdfName("StructElem"), "S": pdfName("P"), "P": documento, "K": et.marcas[ref.Num],
		}}
	}
	et.e.cuerpos[et.documento-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("StructElem"), "S": pdfName(etDocumento), "P": raiz, "K": et.parrafos,
	}}
	et.e.cuerpos[raiz.Num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("StructTreeRoot"), "K": pdfArray{documento},
		"ParentTree": pdfDict{"Nums": et.hojas}, "ParentTreeNextKey": int64(len(et.hojas) / 2),
	}}
	et.e.extrasCatalogo = pdfDict{"StructTreeRoot": raiz, "MarkInfo": pdfDict{"Marked": true}}
}
