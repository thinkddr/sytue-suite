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

// abrirFDF lee la estructura de un FDF y su diccionario /FDF.
func abrirFDF(datos []byte) (*PDFDoc, pdfDict, error) {
	i := bytes.Index(datos[:min(len(datos), 1024)], []byte("%FDF-"))
	if i < 0 {
		return nil, nil, fmt.Errorf("pdf: el fichero no es un FDF")
	}
	// El lector de siempre, sin el árbol de páginas (un FDF no tiene): la
	// tabla si la hay, y si no —lo normal— el barrido que la reconstruye.
	d := &PDFDoc{buf: datos[i:], objs: map[int]pdfObj{}, xref: map[int]xrefEntrada{}}
	if err := d.cargarXref(); err != nil && !d.reconstruirXref() {
		return nil, nil, fmt.Errorf("pdf: el fichero no es un FDF válido: %w", err)
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	fdf, _ := d.resolver(raiz["FDF"]).(pdfDict)
	return d, fdf, nil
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
	d, fdf, err := abrirFDF(datos)
	if err != nil {
		return nil, err
	}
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
		for parte := range strings.SplitSeq(c.Nombre, ".") {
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

// --- Comentarios ------------------------------------------------------------------

// ExportarComentariosFDF devuelve los comentarios en FDF: los mismos diccionarios del
// documento, con su página en /Page y sus respuestas por nombre (ISO 32000-1, tabla 170).
func (d *PDFDoc) ExportarComentariosFDF(nombreFichero string) ([]byte, error) {
	propios := d.comentariosQueViajan()
	if len(propios) == 0 {
		return nil, inputError("The document has no comments.")
	}
	nombreDe := map[int]string{}
	for _, c := range propios {
		nombreDe[c.num] = c.nombre
	}
	delete(nombreDe, 0)
	e := NuevoEnsambladorPDF()
	raiz := e.reservar()
	annots := make(pdfArray, 0, len(propios))
	for _, c := range propios {
		suyo := pdfDict{}
		for _, k := range clavesDeComentario {
			if v, hay := c.dict[k]; hay {
				suyo[k] = v
			}
		}
		dict, _ := e.copiarValor(d, suyo).(pdfDict)
		dict["Type"], dict["Page"], dict["NM"] = pdfName("Annot"), int64(c.pagina), cadenaDeTexto(c.nombre)
		if r, ok := c.dict["IRT"].(pdfRef); ok && nombreDe[r.Num] != "" {
			dict["IRT"] = cadenaDeTexto(nombreDe[r.Num])
		} else {
			delete(dict, "RT")
		}
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: dict}
		annots = append(annots, pdfRef{Num: num})
	}
	if e.fallo != nil {
		return nil, e.fallo
	}
	fdf := pdfDict{"Annots": annots}
	if nombreFichero != "" {
		fdf["F"] = cadenaUTF16(nombreFichero)
	}
	e.cuerpos[raiz-1] = objetoSalida{valor: pdfDict{"FDF": fdf}}
	var b bytes.Buffer
	b.WriteString("%FDF-1.2\n%\xe2\xe3\xcf\xd3\n")
	for i, o := range e.cuerpos {
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, e.serializar(i+1, o))
	}
	fmt.Fprintf(&b, "trailer\n<< /Root %d 0 R >>\n%%%%EOF\n", raiz)
	return b.Bytes(), nil
}

func leerComentariosFDF(datos []byte) (lecturaDeComentarios, error) {
	d, fdf, err := abrirFDF(datos)
	if err != nil {
		return lecturaDeComentarios{}, inputError("The file is not valid XFDF or FDF.")
	}
	out := lecturaDeComentarios{fuente: d}
	annots, _ := d.resolver(fdf["Annots"]).(pdfArray)
	// /IRT debería traer el nombre, pero hay quien deja la referencia.
	nombreDe := map[int]string{}
	for i, a := range annots {
		ad, ok := d.resolver(a).(pdfDict)
		pagina, hay := comoEntero(d.resolver(ad["Page"]))
		if ok {
			ad = copiaLlana(ad)
			conCaja(d, ad)
		}
		if !ok || !hay || !valeComoComentario(d, ad) {
			out.omitidos++
			continue
		}
		c := comentarioAjeno{pagina: int(min(max(pagina, -1), maxPaginasArbol)), dict: ad, nombre: strings.TrimSpace(d.textoDe(ad["NM"]))}
		if c.nombre == "" {
			c.nombre = d.nombreDeComentario(c.pagina+i<<20, ad)
		}
		if r, ok := a.(pdfRef); ok {
			nombreDe[r.Num] = c.nombre
		}
		out.lista = append(out.lista, c)
	}
	for i := range out.lista {
		c := &out.lista[i]
		if r, ok := c.dict["IRT"].(pdfRef); ok && nombreDe[r.Num] != "" {
			c.padre = nombreDe[r.Num]
		} else if s, ok := d.resolver(c.dict["IRT"]).(pdfString); ok {
			c.padre = decodificarTextoPDF(s)
		}
	}
	return out, nil
}
