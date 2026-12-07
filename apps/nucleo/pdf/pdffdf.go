// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Datos de formulario en FDF (ISO 32000-1 §12.7.8), el hermano binario de XFDF.
//
// La nota de pdfxfdf.go decía que FDF ya no lo generaba nadie, y no es así: lo
// escriben pdftk (`generate_fdf`, y es como medio mundo rellena impresos desde
// un script), las librerías de PHP que rellenan PDF y muchos servidores de
// formularios de la administración. Acrobat y Foxit lo importan y lo exportan.
//
// Un FDF es sintaxis de PDF con otra cabecera: se lee con el mismo lector, que
// ya es robusto con lo que llega roto (y un FDF suele llegar sin tabla de
// referencias, que es justo lo que el lector reconstruye). Los mismos topes que
// XFDF: tamaño, número de campos y profundidad.
package pdf

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// EsFDF dice si los datos parecen un FDF (cabecera %FDF- en el primer kilobyte).
func EsFDF(datos []byte) bool {
	return bytes.Contains(datos[:min(len(datos), 1024)], []byte("%FDF-"))
}

// ImportarFDF lee los valores de un FDF, con los mismos nombres completos y el
// mismo formato que ImportarXFDF: lo que devuelve se aplica con
// RellenarFormularioPDF.
func ImportarFDF(datos []byte) (map[string]string, error) {
	if len(datos) == 0 {
		return nil, fmt.Errorf("pdf: el fichero de datos está vacío")
	}
	if len(datos) > maxXFDFBytes {
		return nil, fmt.Errorf("pdf: el fichero de datos es demasiado grande")
	}
	i := bytes.Index(datos[:min(len(datos), 1024)], []byte("%FDF-"))
	if i < 0 {
		return nil, fmt.Errorf("pdf: el fichero no es un FDF")
	}
	// El lector de siempre, sin el árbol de páginas (un FDF no tiene): la
	// tabla si la hay, y si no —lo normal— el barrido que la reconstruye.
	d := &PDFDoc{buf: datos[i:], objs: map[int]pdfObj{}, xref: map[int]xrefEntrada{}}
	if err := d.cargarXref(); err != nil && !d.reconstruirXref() {
		return nil, fmt.Errorf("pdf: el fichero no es un FDF válido: %w", err)
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	fdf, _ := d.resolver(raiz["FDF"]).(pdfDict)
	campos, _ := d.resolver(fdf["Fields"]).(pdfArray)
	out := map[string]string{}
	d.camposFDF(campos, "", out, 0, map[int]bool{})
	if len(out) == 0 {
		return nil, fmt.Errorf("pdf: el fichero no trae ningún campo con valor")
	}
	return out, nil
}

// camposFDF recorre /Fields y /Kids componiendo el nombre completo con puntos.
func (d *PDFDoc) camposFDF(arr pdfArray, prefijo string, out map[string]string, prof int, vistos map[int]bool) {
	if prof > maxProfundidadCampos {
		return
	}
	for _, x := range arr {
		if len(out) >= maxCamposXFDF {
			return
		}
		if r, ok := x.(pdfRef); ok {
			if vistos[r.Num] {
				continue // un /Kids que vuelve atrás no cuelga nada
			}
			vistos[r.Num] = true
		}
		c, ok := d.resolver(x).(pdfDict)
		if !ok {
			continue
		}
		nombre := prefijo
		if t, ok := d.resolver(c["T"]).(pdfString); ok {
			if parte := strings.TrimSpace(decodificarTextoPDF(t)); parte != "" {
				if nombre != "" {
					nombre += "."
				}
				nombre += parte
			}
		}
		if v, hay := c["V"]; hay && nombre != "" {
			out[nombre] = d.valorFDF(v)
		}
		if kids, ok := d.resolver(c["Kids"]).(pdfArray); ok {
			d.camposFDF(kids, nombre, out, prof+1, vistos)
		}
	}
}

// valorFDF es el /V como lo entiende RellenarFormularioPDF: un texto, el estado
// de una casilla («Off» la deja sin marcar) o las opciones de una lista, una por
// línea.
func (d *PDFDoc) valorFDF(v pdfObj) string {
	switch x := d.resolver(v).(type) {
	case pdfString:
		return decodificarTextoPDF(x)
	case pdfName:
		return string(x)
	case pdfArray:
		partes := make([]string, 0, len(x))
		for _, e := range x {
			if s, ok := d.resolver(e).(pdfString); ok {
				partes = append(partes, decodificarTextoPDF(s))
			}
		}
		return strings.Join(partes, "\n")
	case int64:
		return fmt.Sprint(x)
	case float64:
		return numPDF(x)
	}
	return ""
}

// nodoFDF es un nivel del árbol de nombres al exportar.
type nodoFDF struct {
	valor  pdfObj
	hijos  map[string]*nodoFDF
	nombre string
}

// ExportarFDF devuelve los valores del formulario en FDF, con los nombres
// partidos en /Kids como manda la norma («cliente.nombre» es /T (cliente) con un
// hijo /T (nombre)), que es como lo escriben Acrobat y pdftk.
func (d *PDFDoc) ExportarFDF(nombreFichero string) ([]byte, error) {
	campos := d.CamposDelFormulario()
	if len(campos) == 0 {
		return nil, fmt.Errorf("pdf: el documento no tiene campos de formulario")
	}
	raiz := &nodoFDF{hijos: map[string]*nodoFDF{}}
	for _, c := range campos {
		if c.Tipo == CampoBoton || c.Tipo == CampoFirma || c.Nombre == "" {
			continue
		}
		n := raiz
		for _, parte := range strings.Split(c.Nombre, ".") {
			hijo, ok := n.hijos[parte]
			if !ok {
				hijo = &nodoFDF{nombre: parte, hijos: map[string]*nodoFDF{}}
				n.hijos[parte] = hijo
			}
			n = hijo
		}
		n.valor = c.valorFDF()
	}
	fdf := pdfDict{"Fields": raiz.comoKids()}
	if nombreFichero != "" {
		fdf["F"] = cadenaUTF16(nombreFichero)
	}
	var b bytes.Buffer
	b.WriteString("%FDF-1.2\n%\xe2\xe3\xcf\xd3\n1 0 obj\n")
	b.Write(serializarObjetoPDF(pdfDict{"FDF": fdf}))
	b.WriteString("\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
	return b.Bytes(), nil
}

func (n *nodoFDF) comoKids() pdfArray {
	nombres := make([]string, 0, len(n.hijos))
	for k := range n.hijos {
		nombres = append(nombres, k)
	}
	sort.Strings(nombres)
	out := make(pdfArray, 0, len(nombres))
	for _, k := range nombres {
		h := n.hijos[k]
		c := pdfDict{"T": cadenaUTF16(h.nombre)}
		if h.valor != nil {
			c["V"] = h.valor
		}
		if len(h.hijos) > 0 {
			c["Kids"] = h.comoKids()
		}
		out = append(out, c)
	}
	return out
}

// valorFDF es el /V de un campo como lo guardaría el propio PDF: un nombre para
// casillas y radios, el valor exportado para las listas (un array si admite
// varias) y una cadena para lo demás.
func (c CampoFormulario) valorFDF() pdfObj {
	switch c.Tipo {
	case CampoCasilla, CampoOpcion:
		if c.Valor == "" {
			return pdfName("Off")
		}
		return pdfName(c.Valor)
	case CampoLista, CampoDesplegable:
		elegidas := c.exportadasDeLista()
		if c.Multiple {
			arr := make(pdfArray, 0, len(elegidas))
			for _, v := range elegidas {
				arr = append(arr, cadenaUTF16(v))
			}
			return arr
		}
		if len(elegidas) > 0 {
			return cadenaUTF16(elegidas[0])
		}
		return cadenaUTF16("")
	case CampoTexto, CampoBoton, CampoFirma:
	}
	return cadenaUTF16(c.Valor)
}

// exportadasDeLista son las opciones elegidas con su valor EXPORTADO, que es el
// que entiende quien importe los datos en otro lector.
func (c CampoFormulario) exportadasDeLista() []string {
	elegidas := c.elegidas(c.Valor)
	out := make([]string, 0, len(elegidas))
	for _, v := range elegidas {
		if exp, ok := c.exporta[v]; ok {
			v = exp
		}
		out = append(out, v)
	}
	return out
}
