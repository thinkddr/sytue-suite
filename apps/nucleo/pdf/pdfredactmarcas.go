// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"maps"
	"slices"
)

// Marcas con texto al censurar.
//
// Una marca `/Span <</ActualText (Juan Pérez)>> BDC … EMC` dice qué texto es
// lo que pinta dentro, y quien lee la página —buscar, copiar, PDFium— lee ESE
// texto y no el de los glifos. Quitar los glifos de la zona dejaba la marca, y
// lo tapado se seguía copiando: en GlyphLayoutDIN91379Form_ActualText.pdf
// (PDFBox), censurar una franja dejaba 55 marcas con su /ActualText, y de ellas
// pdftotext sacaba siete letras de la zona y PDFium una (solo lee la de una
// marca a la que le queda algún glifo). Lo mismo vale para /Alt, que describe
// una imagen, y para /E, que dice lo que abrevia (§14.9.3 a §14.9.5).
//
// Así que la marca que envuelve algo censurado se queda sin esos textos. Solo
// esa: la que no toca la zona conserva el suyo, que sigue siendo verdad. Si sus
// propiedades van en línea, se reescribe su BDC; si son un nombre de
// /Properties, se reescribe esa entrada de los recursos, que si no viajaría
// con el texto aunque ya no la usara nadie. Las demás marcas que la nombren lo
// pierden también, que es lo prudente: dicen lo mismo que la tapada.

// textoDeMarca son las propiedades de una marca que repiten lo que pinta.
var textoDeMarca = []pdfName{"ActualText", "Alt", "E"}

// marcaCensura es una marca abierta en el flujo que se reescribe.
type marcaCensura struct {
	desde, hasta int     // dónde quedó escrito su BDC en la salida
	cambios      int     // censor.cambios al abrirla
	limpia       string  // el BDC en línea sin textoDeMarca; "" si no hace falta
	nombre       pdfName // el de /Properties con textoDeMarca; "" si no lo es
}

// abrirMarca apunta una marca recién copiada a la salida desde `antes`. Si
// lleva texto, se guarda cómo escribirla sin él por si dentro se censura algo.
func (c *censor) abrirMarca(s *salidaCensura, op string, pila []pdfObj, antes int) {
	m := marcaCensura{desde: antes, hasta: s.out.Len(), cambios: c.cambios}
	if n := len(pila); op == "BDC" && n >= 2 {
		_, props := c.doc.propiedadesDeMarca(c.recursos, pila)
		etiqueta, esEtiqueta := pila[n-2].(pdfName)
		nombre, esNombre := pila[n-1].(pdfName)
		switch {
		case !slices.ContainsFunc(textoDeMarca, func(k pdfName) bool { return props[k] != nil }):
		case esNombre:
			m.nombre = nombre
		case esEtiqueta:
			m.limpia = marcaEnLinea(etiqueta, propiedadesEnLinea(props, textoDeMarca...))
		}
	}
	if m.limpia != "" && c.cam != nil {
		// Una marca en mitad de un trazado (§8.2 no la admite, pero pasa) puede
		// acabar truncada y vuelta a escribir con lo intermedio: no hay sitio fijo
		// que limpiar después, así que se limpia ya.
		s.out.Truncate(antes)
		s.out.WriteString(m.limpia)
		m.limpia = ""
	}
	s.marcas = append(s.marcas, m)
}

// cerrarMarca cierra la marca más interior: si dentro se censuró algo y lleva
// texto, su BDC se cambiará por el limpio.
func (c *censor) cerrarMarca(s *salidaCensura) {
	n := len(s.marcas)
	if n == 0 {
		return
	}
	m := s.marcas[n-1]
	s.marcas = s.marcas[:n-1]
	if c.cambios == m.cambios {
		return
	}
	if m.limpia != "" {
		s.limpiar = append(s.limpiar, m)
	}
	if m.nombre != "" {
		c.nivel.limpiarMarca(m.nombre)
	}
}

// conMarcasLimpias es la salida con el BDC de cada marca censurada sin su
// texto. Se cambia al final, y no al cerrarla, porque lo escrito detrás tiene
// posiciones apuntadas (el principio del trazado en curso) que se moverían.
func (c *censor) conMarcasLimpias(s *salidaCensura) []byte {
	// Una marca sin EMC llega hasta el final del flujo.
	for len(s.marcas) > 0 {
		c.cerrarMarca(s)
	}
	if len(s.limpiar) == 0 {
		return s.out.Bytes()
	}
	slices.SortFunc(s.limpiar, func(a, b marcaCensura) int { return a.desde - b.desde })
	escrito := s.out.Bytes()
	var out bytes.Buffer
	out.Grow(len(escrito))
	prev := 0
	for _, m := range s.limpiar {
		out.Write(escrito[prev:m.desde])
		out.WriteString(m.limpia)
		prev = m.hasta
	}
	out.Write(escrito[prev:])
	return out.Bytes()
}

func (n *nivelCensura) limpiarMarca(nombre pdfName) {
	if n.marcasLimpias == nil {
		n.marcasLimpias = map[pdfName]bool{}
	}
	n.marcasLimpias[nombre] = true
}

// marcasConTextoQuitado son los nombres de /Properties que se escriben sin su
// texto: los de este nivel y, en la copia de un formulario que comparte los
// recursos de su padre, los del padre, que son los mismos diccionarios.
func (n *nivelCensura) marcasConTextoQuitado() map[pdfName]bool {
	if n.padre == nil {
		return n.marcasLimpias
	}
	out := maps.Clone(n.padre.marcasConTextoQuitado())
	if out == nil {
		out = map[pdfName]bool{}
	}
	maps.Copy(out, n.marcasLimpias)
	return out
}

// propiedadesSinTexto copia las /Properties de unos recursos con las entradas
// `limpias` sin textoDeMarca.
func (e *PDFEnsamblador) propiedadesSinTexto(doc *PDFDoc, v pdfObj, limpias map[pdfName]bool) pdfDict {
	out := pdfDict{}
	orig, _ := doc.resolver(v).(pdfDict)
	for _, nombre := range clavesOrdenadas(orig) {
		props, esDict := doc.resolver(orig[nombre]).(pdfDict)
		if !limpias[nombre] || !esDict {
			out[nombre] = e.copiarValor(doc, orig[nombre])
			continue
		}
		limpio := pdfDict{}
		for k, x := range props {
			if !slices.Contains(textoDeMarca, k) {
				limpio[k] = x
			}
		}
		out[nombre] = e.copiarValor(doc, limpio)
	}
	return out
}
