// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Cómo se reconoce una capa ya puesta: la marca que lleva su XObject.
//
// Una marca de agua o un encabezado son dibujo de la página como cualquier otro. Para
// poder quitarlos o cambiarlos después, los programas que los ponen los dibujan en un
// XObject de formulario aparte y lo firman con un /PieceInfo (ISO 32000-2 §14.5) bajo
// «ADBE_CompoundType»: qué es —/Watermark, /Header, /Footer o /Background— y, en
// /DocSettings, un XML con los ajustes con que se puso. Así lo escriben Acrobat, WPS y
// Wondershare en los ficheros del corpus. Aquí se escribe igual, y al lado va lo nuestro,
// con los campos de `/pdf/pages` con que se pidió la capa, que es de donde se rellena el
// diálogo al cambiarla.
package pdf

import (
	"bytes"
	"encoding/xml"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	marcaCompuesta = "ADBE_CompoundType"
	marcaPropia    = "SytueCapa"
	// letraDeCapa y estadoDeCapa son los nombres de la letra y de la opacidad dentro del
	// XObject de la capa. Hasta diciembre de 2026 eran recursos de la PÁGINA, y la segunda
	// capa pisaba los de la primera: numerar un documento con marca de agua la borraba.
	letraDeCapa  = "SytueCapaF"
	estadoDeCapa = "SytueCapaGS"
)

// marcaDeCapa es el /PieceInfo de los XObjects de una capa: el mismo para todas las
// páginas salvo el número que lleva cada una.
type marcaDeCapa struct {
	fecha     pdfString
	compuesta pdfDict
	ajustes   int // el objeto con los campos con que se pidió; 0, ninguno
}

// nuevaMarcaDeCapa escribe los ajustes de la capa. p es la primera página que la lleva.
func (e *PDFEnsamblador) nuevaMarcaDeCapa(capa CapaTexto, p PDFPagina, letra *letraAnot, texto string) marcaDeCapa {
	m := marcaDeCapa{fecha: pdfString(fechaPDF(time.Now().UTC()))}
	if clase, ajustes := ajustesCompuestos(capa, p, letra, texto); clase != "" {
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: pdfDict{}, flujo: ajustes, esFlujo: true}
		m.compuesta = pdfDict{"LastModified": m.fecha, "Private": clase, "DocSettings": pdfRef{Num: num}}
	}
	if len(capa.campos) > 0 {
		campos := pdfDict{}
		for k, v := range capa.campos {
			campos[pdfName(k)] = cadenaUTF16(v)
		}
		m.ajustes = e.reservar()
		e.cuerpos[m.ajustes-1] = objetoSalida{valor: campos}
	}
	return m
}

// poner añade la marca al diccionario del XObject de una página, con su número.
func (m marcaDeCapa) poner(forma pdfDict, numero int) {
	piezas := pdfDict{}
	if m.compuesta != nil {
		piezas[marcaCompuesta] = m.compuesta
	}
	if m.ajustes != 0 {
		piezas[marcaPropia] = pdfDict{"LastModified": m.fecha, "Private": pdfDict{
			"Ajustes": pdfRef{Num: m.ajustes}, "Numero": int64(numero),
		}}
	}
	if len(piezas) > 0 {
		forma["PieceInfo"], forma["LastModified"] = piezas, m.fecha
	}
}

// ajustesCompuestos son la clase y los ajustes de la capa como los escribe Acrobat. Sin
// clase, los que no se han visto escritos en ningún fichero —el total de páginas, el
// relleno con ceros de Bates y una imagen con su margen— y que serían inventados.
//
// Un texto detrás del contenido es ahí una marca de agua con `ontop="0"`: un «Background»
// es un color o una imagen. El tamaño de una imagen, en negativo, es la parte de la página
// que ocuparía sin girar.
func ajustesCompuestos(capa CapaTexto, p PDFPagina, letra *letraAnot, texto string) (pdfName, []byte) {
	if strings.Contains(capa.Texto, "{total}") || capa.Digitos > 0 || capa.fichero != nil && capa.Posicion != CapaCentro {
		return "", nil
	}
	if capa.fichero != nil {
		s, _ := capa.fichero.enLaHoja(p.Ancho, p.Alto)
		parte := s / min(p.Ancho/capa.fichero.ancho, p.Alto/capa.fichero.alto)
		return "Watermark", ajustesDeMarcaDeAgua(capa, `<SourceFile name="CurrentImage"/>`, -parte, 0-capa.fichero.giro)
	}
	margen := margenDeCapa(capa, p.Ancho, p.Alto)
	tam := ftoa(tamanoDeCapa(capa, max(letra.ancho(texto, 1), 0.1), p.Ancho, p.Alto, margen))
	var b bytes.Buffer
	fuente := `<Font type="TrueType" size="` + tam + `" name="Arial"/>`
	if capa.Posicion == CapaDiagonal || capa.Posicion == CapaCentro {
		if strings.Contains(capa.Texto, "{pagina}") {
			return "", nil
		}
		giro := 0.0
		if capa.Posicion == CapaDiagonal {
			giro = math.Round(math.Atan2(p.Alto, p.Ancho) * 180 / math.Pi)
		}
		b.WriteString(fuente)
		_ = xml.EscapeText(&b, []byte(capa.Texto))
		return "Watermark", ajustesDeMarcaDeAgua(capa, b.String(), 1, giro)
	}
	numero := `<Page offset = "` + strconv.Itoa(max(capa.Desde, 1)-1) + `"><PageIndex format="1"/></Page>`
	m := ftoa(margen)
	b.WriteString(cabeceraDeAjustes + `<HeaderFooterSettings version = "8.0">` + fuente + colorDeAjustes(capa) +
		`<Margin right="` + m + `" left="` + m + `" bottom="` + m + `" top="` + m + `"/><Appearance fixedprint="0" shrink="0"/>` +
		todasLasPaginas + numero + `<Date><Month format="1"/>/<Day format="1"/><Year format="0"/></Date>`)
	for _, banda := range []struct{ nombre, prefijo string }{{"Header", "superior-"}, {"Footer", "inferior-"}} {
		b.WriteString("<" + banda.nombre + ">")
		for _, sitio := range []struct{ nombre, sufijo string }{{"Left", "izquierda"}, {"Center", "centro"}, {"Right", "derecha"}} {
			b.WriteString("<" + sitio.nombre + ">")
			if string(capa.Posicion) == banda.prefijo+sitio.sufijo {
				var t bytes.Buffer
				_ = xml.EscapeText(&t, []byte(capa.Texto))
				b.WriteString(strings.ReplaceAll(t.String(), "{pagina}", numero))
			}
			b.WriteString("</" + sitio.nombre + ">")
		}
		b.WriteString("</" + banda.nombre + ">")
	}
	b.WriteString("</HeaderFooterSettings>")
	if strings.HasPrefix(string(capa.Posicion), "superior-") {
		return "Header", b.Bytes()
	}
	return "Footer", b.Bytes()
}

const (
	cabeceraDeAjustes = `<?xml version = "1.0" encoding = "UTF-8" ?>`
	todasLasPaginas   = `<PageRange end="-1" start="-1" even="1" odd="1"/>`
)

func colorDeAjustes(capa CapaTexto) string {
	gris := ftoa(min(max(capa.Gris, 0), 1))
	return `<Color r="` + gris + `" g="` + gris + `" b="` + gris + `"/>`
}

// ajustesDeMarcaDeAgua son los de una centrada. que es el texto con su letra o el fichero, y
// giro va en contra del reloj.
func ajustesDeMarcaDeAgua(capa CapaTexto, que string, escala, giro float64) []byte {
	opacidad, encima := capa.Opacidad, "1"
	if opacidad <= 0 {
		opacidad = 1
	}
	if capa.Debajo {
		encima = "0"
	}
	return []byte(cabeceraDeAjustes + `<WatermarkSettings version = "8.0">` + que +
		`<Scale value="` + ftoa(escala) + `"/><Rotation value="` + ftoa(giro) + `"/><Opacity value="` + ftoa(opacidad) +
		`"/><Location ontop="` + encima + `"/>` + colorDeAjustes(capa) +
		`<Alignment vertalign="1" horizalign="1" vertvalue="0.0" horizvalue="0.0" unit="1" textalign="0"/>` +
		`<Appearance fixedprint="0" onprint="1" onscreen="1"/>` + todasLasPaginas + `</WatermarkSettings>`)
}

// claseCompuesta es lo que dice ser un XObject por su marca compuesta: vacío si no es una de
// las cuatro capas. Otras que se han visto —la de prueba de un editor sin licencia— no se
// ofrecen.
func (d *PDFDoc) claseCompuesta(dato pdfDict) pdfName {
	switch clase, _ := d.resolver(dato["Private"]).(pdfName); clase {
	case "Watermark", "Header", "Footer", "Background":
		return clase
	}
	return ""
}

// copiarMarcaDeCapa deja viajar la marca de una capa al copiar su XObject. El resto de
// /PieceInfo no viaja (claveQueNoViaja): son datos privados del programa que hizo el
// fichero, y a veces el documento original entero. Tampoco viaja al censurar ni al limpiar
// los metadatos: los ajustes repiten el texto de la capa, que puede ser lo que se tapa.
func (e *PDFEnsamblador) copiarMarcaDeCapa(doc *PDFDoc, origen, copia pdfDict) {
	piezas, _ := doc.resolver(origen["PieceInfo"]).(pdfDict)
	if piezas == nil || e.sinMarcasDeCapa {
		return
	}
	nuevas := pdfDict{}
	for _, quien := range []pdfName{marcaCompuesta, marcaPropia} {
		dato, _ := doc.resolver(piezas[quien]).(pdfDict)
		if dato == nil || quien == marcaCompuesta && doc.claseCompuesta(dato) == "" {
			continue
		}
		nuevo := pdfDict{}
		for _, k := range []pdfName{"DocSettings", "LastModified", "Private"} {
			if v, hay := dato[k]; hay {
				nuevo[k] = e.copiarValor(doc, v)
			}
		}
		nuevas[quien] = nuevo
		if f, hay := nuevo["LastModified"]; hay {
			copia["LastModified"] = f
		}
	}
	if len(nuevas) > 0 {
		copia["PieceInfo"] = nuevas
	}
}
