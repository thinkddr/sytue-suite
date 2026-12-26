// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Mejorar las páginas escaneadas de un PDF: enderezarlas, blanquear el papel y quitar motas.
//
// Enderezar no toca la imagen: gira lo que dibuja la página, así que ni pierde calidad ni
// engorda, y el texto reconocido gira con ella. Blanquear y quitar motas sí la rehacen
// (pdflimpiar.go). Las páginas que no son un escaneo se quedan como están.
package pdf

import (
	"fmt"
	"image"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// MejoraDeEscaneos es lo que se pide.
type MejoraDeEscaneos struct {
	// Paginas son las que se miran, desde 0; ninguna, todas.
	Paginas   []int
	Enderezar bool
	// Papel blanquea el fondo y Motas quita los puntos sueltos: de 0, nada, a 3.
	Papel, Motas int
}

// EscaneosMejorados es lo que se ha hecho, con las páginas desde 0.
type EscaneosMejorados struct {
	Datos []byte
	// Escaneadas son las que lo son de las que se pedían.
	Escaneadas []int
	// Giradas son los grados que se ha girado cada una, en el sentido contrario al de las
	// agujas del reloj.
	Giradas map[int]float64
	// Limpias son las que tienen alguna imagen rehecha.
	Limpias []int
}

// MaxPaginasDeEscaneos son las que se miran de una vez: hay que dibujar cada una y rehacer su
// imagen.
const MaxPaginasDeEscaneos = 300

// mejorarEscaneosDesdeCampos lee lo que se pide y, si no hay nada que mejorar, lo dice en vez de
// dar una copia igual.
func mejorarEscaneosDesdeCampos(doc *PDFDoc, fields map[string]string) ([]byte, *ImprovedScans, error) {
	m := MejoraDeEscaneos{Enderezar: fields["enderezar"] == "1"}
	var err error
	if m.Paginas, err = optionalPages(fields["paginas"], doc); err != nil {
		return nil, nil, err
	}
	for campo, nivel := range map[string]*int{"papel": &m.Papel, "motas": &m.Motas} {
		if v := strings.TrimSpace(fields[campo]); v != "" {
			if *nivel, err = strconv.Atoi(v); err != nil || *nivel < 0 || *nivel > 3 {
				return nil, nil, inputError(fmt.Sprintf("The level of %q goes from 0 to 3.", campo))
			}
		}
	}
	out, err := MejorarEscaneosPDF(doc, m)
	switch {
	case err != nil:
		return nil, nil, err
	case len(out.Escaneadas) == 0:
		return nil, nil, &OperationFailure{Status: 422, Code: "pdf_scans_none", Message: "None of these pages is a scan."}
	case len(out.Giradas)+len(out.Limpias) == 0:
		return nil, nil, &OperationFailure{Status: 422, Code: "pdf_scans_fine", Message: "There is nothing to improve in the scanned pages."}
	}
	return out.Datos, &ImprovedScans{
		Scanned: tramosDePaginas(out.Escaneadas), Straightened: tramosDePaginas(slices.Sorted(maps.Keys(out.Giradas))), Cleaned: tramosDePaginas(out.Limpias),
	}, nil
}

// MejorarEscaneosPDF devuelve una copia con las páginas escaneadas mejoradas.
func MejorarEscaneosPDF(doc *PDFDoc, m MejoraDeEscaneos) (EscaneosMejorados, error) {
	out := EscaneosMejorados{Giradas: map[int]float64{}}
	if !m.Enderezar && m.Papel <= 0 && m.Motas <= 0 {
		return out, inputError("Choose what to improve in the scanned pages.")
	}
	if cuantas := len(todasSiNada(doc, m.Paginas)); cuantas > MaxPaginasDeEscaneos {
		return out, inputError(fmt.Sprintf("Scanned pages can be improved %d at a time: give the pages.", MaxPaginasDeEscaneos))
	}
	if doc.conservaFirmas() {
		return out, fmt.Errorf("%w: improving the scanned pages rewrites the document", ErrInvalidaFirmas)
	}
	e := NuevoEnsambladorPDF()
	papel := map[int]string{}
	for i, p := range doc.paginas {
		if len(m.Paginas) > 0 && !slices.Contains(m.Paginas, i) || !doc.esEscaneo(i) {
			continue
		}
		out.Escaneadas = append(out.Escaneadas, i)
		if !m.Enderezar {
			continue
		}
		img, err := doc.RenderizarPaginaRGBA(i, OpcionesRender{
			Escala: ladoParaEnderezar / max(p.Ancho, p.Alto), SinAnotaciones: true, SinTexto: true,
		})
		if err != nil {
			continue
		}
		gris, _ := aGris(img)
		if grados := inclinacion(gris); grados != 0 {
			out.Giradas[i], papel[i] = grados, colorDelPapel(img, p.media)
		}
	}
	out.Limpias = e.limpiarEscaneos(doc, out.Escaneadas, m)
	movidas := map[int]bool{}
	for i, p := range doc.paginas {
		if err := e.anadirPagina(doc, i, 0, opcionesPagina{}); err != nil {
			return out, err
		}
		if grados, hay := out.Giradas[i]; hay {
			pp := e.ultimaPendiente()
			giro := giroDePagina(p, grados)
			e.prepararContenido(pp, papel[i]+fmt.Sprintf("%.8f %.8f %.8f %.8f %.4f %.4f cm\n", giro[0], giro[1], giro[2], giro[3], giro[4], giro[5]))
			e.llevarAnotaciones(pp, giro, movidas)
		}
	}
	e.ConservarFormulario(doc)
	var err error
	out.Datos, err = e.Bytes()
	return out, err
}

// limpiarEscaneos cambia las imágenes de esas páginas por las suyas limpias, y dice cuáles
// tienen alguna. Solo cuentan las que ocupan un buen trozo: lo demás es una foto o un sello.
func (e *PDFEnsamblador) limpiarEscaneos(doc *PDFDoc, paginas []int, m MejoraDeEscaneos) (limpias []int) {
	if m.Papel <= 0 && m.Motas <= 0 {
		return nil
	}
	l := &lienzo{d: doc, fuentes: map[string]*fuentePDF{}}
	hechas := map[int]bool{} // con false, la que se queda como está
	e.reemplazos = map[int][]byte{}
	for _, i := range paginas {
		p, imagenes := doc.paginas[i], []ImagenColocada(nil)
		if ya, err := doc.ImagenesColocadas(i); err == nil {
			imagenes = ya
		}
		limpia := false
		for _, im := range imagenes {
			area := math.Abs(im.ctm[0]*im.ctm[3] - im.ctm[1]*im.ctm[2])
			if im.flujo == nil || im.flujo.Num == 0 || area < 0.25*p.Ancho*p.Alto || im.Ancho <= 0 || im.Alto <= 0 {
				continue
			}
			num := im.flujo.Num
			if _, ya := hechas[num]; !ya {
				ppp := 72 * math.Sqrt(float64(im.Ancho)*float64(im.Alto)/area)
				datos, cambios, ok := l.limpiarImagen(im.flujo, m, ppp)
				if hechas[num] = ok; ok {
					e.reemplazos[num] = datos
					e.Parchear(doc, num, func(_ *PDFEnsamblador, dict pdfDict) {
						delete(dict, "DecodeParms")
						if cambios["ColorSpace"] != nil {
							delete(dict, "Decode") // era para las muestras de antes
						}
						maps.Copy(dict, cambios)
					})
				}
			}
			limpia = limpia || hechas[num]
		}
		if limpia {
			limpias = append(limpias, i)
		}
	}
	return limpias
}

// giroDePagina gira alrededor del centro de lo que se ve.
func giroDePagina(p PDFPagina, grados float64) matriz {
	sen, cos := math.Sincos(grados * math.Pi / 180)
	x, y := (p.Caja[0]+p.Caja[2])/2, (p.Caja[1]+p.Caja[3])/2
	return matriz{cos, sen, -sen, cos, x - cos*x + sen*y, y - sen*x - cos*y}
}

// llevarAnotaciones mueve las de la página con lo que tienen debajo: el centro de cada una va
// a donde va ese punto del papel, y crecen o menguan con él. No se giran, que es como las
// dibuja quien las pone.
func (e *PDFEnsamblador) llevarAnotaciones(pp *paginaPendiente, m matriz, movidas map[int]bool) {
	l, s := &lienzo{d: pp.origen}, escalaDe(m)
	lista, _ := e.deSalida(pp.dict["Annots"]).(pdfArray)
	for _, x := range lista {
		if ref, ok := x.(pdfRef); ok {
			if movidas[ref.Num] {
				continue
			}
			movidas[ref.Num] = true
		}
		dict, _ := e.deSalida(x).(pdfDict)
		for _, k := range []pdfName{"Rect", "L", "Vertices", "CL", "QuadPoints", "InkList"} {
			if dict[k] != nil {
				dict[k] = e.directo(dict[k], 3)
			}
		}
		de, ok := l.rectangulo(dict["Rect"])
		if !ok {
			continue
		}
		cx, cy := puntoEn(m, (de[0]+de[2])/2, (de[1]+de[3])/2)
		w, h := s*(de[2]-de[0]), s*(de[3]-de[1])
		a := [4]float64{cx - w/2, cy - h/2, cx + w/2, cy + h/2}
		l.llevarGeometria(dict, de, a[0], a[1], s, s)
		dict["Rect"] = rectPDF(a)
		if math.Abs(s-1) > 1e-6 {
			e.escalarAnotacion(pp.origen, dict, s)
		}
	}
}

// colorDelPapel son los operadores que rellenan la hoja con el color de su margen, para que al
// girarla no asomen esquinas blancas. Nada si el papel ya es blanco o el margen no es papel.
func colorDelPapel(img *image.RGBA, caja [4]float64) string {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	ancho := max(w, h) / 50
	var canales [3][]uint8
	for y := 2; y < h-2; y += 2 {
		for x := 2; x < w-2; x += 2 {
			if x >= ancho && x < w-ancho && y >= ancho && y < h-ancho {
				x = w - ancho // al otro margen
			}
			for c := range canales {
				canales[c] = append(canales[c], img.Pix[y*img.Stride+4*x+c])
			}
		}
	}
	var rgb [3]float64
	for c := range canales {
		if len(canales[c]) == 0 {
			return ""
		}
		slices.Sort(canales[c])
		rgb[c] = float64(canales[c][len(canales[c])/2]) / 255
	}
	if min(rgb[0], rgb[1], rgb[2]) > 0.98 || max(rgb[0], rgb[1], rgb[2]) < 0.5 {
		return ""
	}
	color := fmt.Sprintf("%.3f %.3f %.3f rg", rgb[0], rgb[1], rgb[2])
	if max(rgb[0], rgb[1], rgb[2])-min(rgb[0], rgb[1], rgb[2]) < 0.02 {
		color = fmt.Sprintf("%.3f g", rgb[1])
	}
	return "/Artifact BMC q " + color + fmt.Sprintf(" %s %s %s %s re f Q EMC\n", numPDF(caja[0]), numPDF(caja[1]), numPDF(caja[2]-caja[0]), numPDF(caja[3]-caja[1]))
}

// esEscaneo dice si la página se ve como la foto de un papel: una o varias imágenes que ocupan
// media hoja o más, sin más texto a la vista que una numeración o un sello.
func (d *PDFDoc) esEscaneo(i int) bool {
	p, err := d.Pagina(i)
	if err != nil {
		return false
	}
	imagenes, err := d.ImagenesColocadas(i)
	if err != nil {
		return false
	}
	ocupan := 0.0
	for _, im := range imagenes {
		ocupan += math.Abs(im.ctm[0]*im.ctm[3] - im.ctm[1]*im.ctm[2])
	}
	if ocupan < 0.5*p.Ancho*p.Alto {
		return false
	}
	letras, err := d.letrasDe(i, false)
	if err != nil {
		return false
	}
	aLaVista := 0
	for _, l := range letras {
		if !l.invisible && strings.TrimSpace(l.texto) != "" {
			aLaVista++
		}
	}
	return aLaVista < letrasDeUnaPagina
}
