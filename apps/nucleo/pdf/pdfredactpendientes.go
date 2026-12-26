// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Censura pendiente: las zonas que alguien marcó y todavía no se han tapado.
//
// Viajan en el fichero como anotaciones /Redact (§12.5.6.23), que es como las guardan Acrobat
// y Foxit: uno marca, otro repasa y un tercero aplica. Una anotación así no tapa nada, solo
// dice dónde; el texto sigue debajo hasta que se censura con RedactarPDF.

// MarcaDeCensura es una zona pendiente.
type MarcaDeCensura struct {
	// Indice es el del comentario en la lista de AnotacionesDelDocumento. Las zonas de una
	// misma anotación —un nombre partido entre dos renglones— llevan el mismo; en una marca
	// que todavía no está en el fichero, nil.
	Indice *int       `json:"indice,omitempty"`
	Pagina int        `json:"pagina"` // 0-based
	Rect   [4]float64 `json:"rect"`
	// Encima es lo que se verá en la zona; nil, un recuadro negro.
	Encima *EncimaRedaccion `json:"encima,omitempty"`
	Autor  string           `json:"autor,omitempty"`
}

// MarcasDeCensura son las zonas pendientes del documento, en el orden de sus comentarios.
func (d *PDFDoc) MarcasDeCensura() []MarcaDeCensura {
	out := []MarcaDeCensura{}
	for i, c := range d.comentariosEnumerados() {
		if d.resolver(c.dict["Subtype"]) != pdfName("Redact") {
			continue
		}
		encima, autor := d.encimaDeMarca(c.dict), d.textoDe(c.dict["T"])
		for _, r := range d.zonasDeMarca(c.dict) {
			if out = append(out, MarcaDeCensura{Indice: &i, Pagina: c.pagina, Rect: r, Encima: encima, Autor: autor}); len(out) == maxAreasRedaccion {
				return out
			}
		}
	}
	return out
}

// zonasDeMarca son los rectángulos de sus /QuadPoints o, sin ellos, el suyo.
func (d *PDFDoc) zonasDeMarca(ad pdfDict) (out [][4]float64) {
	l := &lienzo{d: d}
	q := l.reales(ad["QuadPoints"])
	for ; len(q) >= 8; q = q[8:] {
		if r := [4]float64{
			min(q[0], q[2], q[4], q[6]), min(q[1], q[3], q[5], q[7]),
			max(q[0], q[2], q[4], q[6]), max(q[1], q[3], q[5], q[7]),
		}; conSuperficie(r) {
			out = append(out, r)
		}
	}
	if len(out) > 0 {
		return out
	}
	if r, ok := l.rectangulo(ad["Rect"]); ok && conSuperficie(r) {
		return [][4]float64{r}
	}
	return nil
}

func conSuperficie(r [4]float64) bool { return finitos(r[:]...) && r[2] > r[0] && r[3] > r[1] }

// encimaDeMarca es lo que la anotación pide que se vea al censurar. Sin /IC la zona queda sin
// relleno, como dice la norma. Un /RO trae su propio dibujo, que no se copia de un fichero
// ajeno a la página: recuadro negro.
func (d *PDFDoc) encimaDeMarca(ad pdfDict) *EncimaRedaccion {
	if d.resolver(ad["RO"]) != nil {
		return nil
	}
	x := EncimaRedaccion{Relleno: sinRelleno}
	if c := (&lienzo{d: d}).reales(ad["IC"]); len(c) == 1 || len(c) == 3 || len(c) == 4 {
		x.Relleno = colorHex(rgbDeAnotacion(c))
	}
	x.Texto = recortarRunas(strings.TrimSpace(d.textoDe(ad["OverlayText"])), maxTextoEncima)
	if x.Texto == "" {
		return &x
	}
	da := d.textoDe(ad["DA"])
	tam, color := interpretarDA(da)
	if finitos(tam) && tam >= 1 {
		x.Tamano = min(tam, maxTamanoEncima)
	}
	x.Color = colorHex(color)
	nombre := strings.ToLower(nombreLetraDA(da))
	x.Remates = strings.HasPrefix(nombre, "ti") || strings.Contains(nombre, "serif") && !strings.Contains(nombre, "sans")
	x.Negrita = strings.Contains(nombre, "bold") || slices.Contains([]string{"hebo", "tibo"}, nombre)
	x.Alineacion = "izquierda"
	switch q, _ := comoEntero(d.resolver(ad["Q"])); q {
	case 1:
		x.Alineacion = "centro"
	case 2:
		x.Alineacion = "derecha"
	}
	x.Repetir, _ = d.resolver(ad["Repeat"]).(bool)
	return &x
}

// rgbDeAnotacion pasa a RGB un color de anotación: gris, RGB o CMYK según cuántos números trae.
func rgbDeAnotacion(c []float64) [3]float64 {
	switch len(c) {
	case 1:
		return [3]float64{c[0], c[0], c[0]}
	case 4:
		r, g, b := rgbDeCMYK(c[0], c[1], c[2], c[3])
		return [3]float64{r, g, b}
	}
	return [3]float64{c[0], c[1], c[2]}
}

// GuardarMarcasDeCensuraPDF deja en el documento esas zonas pendientes y ninguna más: pone
// las nuevas, quita las que ya no están y no toca las que siguen igual. Va anexado; el texto
// de debajo sigue ahí. autor es quien pone las nuevas: el que venga en una marca no vale.
func GuardarMarcasDeCensuraPDF(doc *PDFDoc, marcas []MarcaDeCensura, autor string) ([]byte, error) {
	if len(marcas) > maxAreasRedaccion {
		return nil, inputError("Too many redaction marks in a single request.")
	}
	for i, m := range marcas {
		if m.Pagina < 0 || m.Pagina >= doc.NumPaginas() {
			return nil, inputError(fmt.Sprintf("Page %d does not exist.", m.Pagina+1))
		}
		marcas[i].Autor = autor
		r := m.Rect
		marcas[i].Rect = [4]float64{min(r[0], r[2]), min(r[1], r[3]), max(r[0], r[2]), max(r[1], r[3])}
		if !conSuperficie(marcas[i].Rect) {
			return nil, inputError("A redaction mark needs an area.")
		}
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return anexarMarcasDeCensura(d, marcas) })
}

func anexarMarcasDeCensura(doc *PDFDoc, marcas []MarcaDeCensura) ([]byte, error) {
	nuevas, sobran := doc.marcasQueCambian(marcas)
	if len(nuevas) == 0 && len(sobran) == 0 {
		return doc.buf, nil
	}
	if err := doc.admiteTocarComentarios(sobran, false); err != nil {
		return nil, err
	}
	if len(nuevas) > 0 {
		if err := admiteAnexo(doc, anexoAnotacionesQueTapan); err != nil {
			return nil, err
		}
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	areas := make([]AreaRedaccion, len(nuevas))
	for i, m := range nuevas {
		areas[i] = AreaRedaccion{Pagina: m.Pagina, X1: m.Rect[0], Y1: m.Rect[1], X2: m.Rect[2], Y2: m.Rect[3], Encima: m.Encima}
	}
	encima, err := e.nuevoEscritorEncima(areas)
	if err != nil {
		return nil, err
	}
	listas := listasDeAnotaciones{doc: doc, cambian: map[int]pdfArray{}}
	if len(sobran) > 0 {
		listas.quitar(sobran)
	}
	for i, m := range nuevas {
		num, err := encima.escribirMarca(doc, m, areas[i])
		if err != nil {
			return nil, err
		}
		listas.poner(m.Pagina, append(slices.Clip(listas.de(m.Pagina)), pdfRef{Num: num}))
	}
	cambiados := map[int]objetoSalida{}
	if err := listas.escribirEn(cambiados); err != nil {
		return nil, err
	}
	return anexar(doc, e, cambiados)
}

// marcasQueCambian compara las que se piden con las del fichero: las que hay que escribir y las
// anotaciones que sobran. Una anotación con una zona cambiada o de menos se escribe de nuevo.
func (d *PDFDoc) marcasQueCambian(marcas []MarcaDeCensura) (nuevas []MarcaDeCensura, sobran []comentarioPropio) {
	antes, ahora := map[int][]MarcaDeCensura{}, map[int][]MarcaDeCensura{}
	for _, m := range d.MarcasDeCensura() {
		antes[*m.Indice] = append(antes[*m.Indice], m)
	}
	for _, m := range marcas {
		if m.Indice == nil || antes[*m.Indice] == nil {
			nuevas = append(nuevas, m)
			continue
		}
		ahora[*m.Indice] = append(ahora[*m.Indice], m)
	}
	todos := d.comentariosEnumerados()
	for _, i := range slices.Sorted(maps.Keys(antes)) {
		if slices.EqualFunc(antes[i], ahora[i], MarcaDeCensura.igual) {
			continue
		}
		sobran = append(sobran, todos[i])
		for _, m := range ahora[i] {
			m.Autor = antes[i][0].Autor
			nuevas = append(nuevas, m)
		}
	}
	return nuevas, sobran
}

func (m MarcaDeCensura) igual(o MarcaDeCensura) bool {
	if m.Pagina != o.Pagina || (m.Encima == nil) != (o.Encima == nil) || m.Encima != nil && *m.Encima != *o.Encima {
		return false
	}
	for i := range m.Rect {
		if d := m.Rect[i] - o.Rect[i]; d > 0.01 || d < -0.01 {
			return false
		}
	}
	return true
}

// escribirMarca escribe una anotación /Redact: un contorno rojo y, al pasar el ratón por
// encima, cómo quedará.
func (w *escritorEncima) escribirMarca(doc *PDFDoc, m MarcaDeCensura, z AreaRedaccion) (int, error) {
	x := EncimaRedaccion{}
	if m.Encima != nil {
		x = *m.Encima
	}
	z.Encima = &x
	r := m.Rect
	dict := pdfDict{
		"Type": pdfName("Annot"), "Subtype": pdfName("Redact"), "Rect": rectPDF(r), "F": int64(4),
		"QuadPoints": pdfArray{r[0], r[3], r[2], r[3], r[0], r[1], r[2], r[1]},
		"C":          pdfArray{1.0, 0.0, 0.0},
		"P":          pdfRef{Num: doc.paginas[m.Pagina].num},
		"M":          pdfString(fechaPDF(time.Now().UTC())),
	}
	if c, ok := x.fondo(); ok {
		dict["IC"] = pdfArray{c[0], c[1], c[2]}
	}
	if m.Autor != "" {
		dict["T"] = cadenaDeTexto(m.Autor)
	}
	if texto := strings.TrimSpace(x.Texto); texto != "" {
		letra := "Helv"
		switch x.cara() {
		case caraEncima{negrita: true}:
			letra = "HeBo"
		case caraEncima{remates: true}:
			letra = "TiRo"
		case caraEncima{remates: true, negrita: true}:
			letra = "TiBo"
		}
		c := x.tinta()
		dict["OverlayText"] = cadenaDeTexto(texto)
		dict["DA"] = pdfString(fmt.Sprintf("/%s %s Tf %s %s %s rg", letra, numPDF(x.Tamano), numPDF(c[0]), numPDF(c[1]), numPDF(c[2])))
		dict["Repeat"] = x.Repetir
		dict["Q"] = int64(1)
		switch x.Alineacion {
		case "izquierda":
			dict["Q"] = int64(0)
		case "derecha":
			dict["Q"] = int64(2)
		}
	}
	quedara, err := w.dibujo([]AreaRedaccion{z}, doc.paginas[m.Pagina].Rotacion)
	if err != nil {
		return 0, err
	}
	var contorno bytes.Buffer
	grosor := min(1, (r[2]-r[0])/2, (r[3]-r[1])/2)
	fmt.Fprintf(&contorno, "1 0 0 RG %s w %s %s %s %s re S\n", numPDF(grosor),
		ftoa(r[0]+grosor/2), ftoa(r[1]+grosor/2), ftoa(r[2]-r[0]-grosor), ftoa(r[3]-r[1]-grosor))
	dict["AP"] = pdfDict{"N": w.formaDeMarca(r, contorno.Bytes()), "R": w.formaDeMarca(r, quedara)}
	num := w.e.reservar()
	dict["NM"] = nombreNuevo(num, dict)
	w.e.cuerpos[num-1] = objetoSalida{valor: dict}
	return num, nil
}

func (w *escritorEncima) formaDeMarca(r [4]float64, dibujo []byte) pdfRef {
	num := w.e.reservar()
	w.e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": rectPDF(r), "Resources": w.recursos(),
	}, flujo: dibujo, esFlujo: true}
	return pdfRef{Num: num}
}
