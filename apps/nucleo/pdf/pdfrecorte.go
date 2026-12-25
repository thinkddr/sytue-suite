// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MaxPaginasSinMargenes acota las páginas que se pintan de una vez para buscarles el blanco:
// un escaneado A4 a 300 ppp cuesta más de 0,1 s por página, y el servicio corta a los 30 s
// (`platform/pkg/httpx`). Es el TOPE_SIN_MARGENES de la web y de la app nativa.
const MaxPaginasSinMargenes = 100

// cajasQueSePonen son las cajas de una página por su nombre en «caja». Sin decir cuál es la de
// recorte, que es lo que se ve de ella; las otras las usan la imprenta (por dónde se corta y hasta
// dónde sangra) y quien coloca la página dentro de otra (dónde está lo que importa).
var cajasQueSePonen = map[string]pdfName{
	"": "CropBox", "recorte": "CropBox", "corte": "TrimBox", "sangrado": "BleedBox", "arte": "ArtBox",
}

// recortarDesdeCampos es `recortar`: pone en `paginas` (vacío, todas) la `caja` que dejan los
// márgenes en puntos, medidos desde lo que se ve; con «auto», la de lo que hay dibujado, y con
// «quitar» se la quita.
func recortarDesdeCampos(doc *PDFDoc, fields map[string]string) ([]byte, error) {
	paginas, err := optionalPages(fields["paginas"], doc)
	if err != nil {
		return nil, err
	}
	caja, ok := cajasQueSePonen[strings.TrimSpace(fields["caja"])]
	if !ok {
		return nil, inputError(fmt.Sprintf("%q is not a page box. Use recorte, corte, sangrado or arte.", fields["caja"]))
	}
	switch strings.TrimSpace(fields["margenes"]) {
	case "auto":
		return quitarMargenesBlancos(doc, caja, paginas)
	case "quitar":
		return quitarCaja(doc, caja, paginas)
	}
	margenes, err := ParseMargins(fields["margenes"])
	if err != nil {
		return nil, err
	}
	return recortarConMargenes(doc, caja, margenes, paginas)
}

// quitarCaja deja las páginas sin esa caja: sin la de recorte vuelve a verse el papel entero.
func quitarCaja(doc *PDFDoc, caja pdfName, paginas []int) ([]byte, error) {
	quitar := map[int]bool{}
	for _, i := range todasSiNada(doc, paginas) {
		if _, tiene := doc.cajaPuesta(doc.paginas[i], caja); tiene {
			quitar[i] = true
		}
	}
	if len(quitar) == 0 {
		return nil, &InputError{Code: "pdf_crop_none", Message: "Those pages do not have that box."}
	}
	e := NuevoEnsambladorPDF()
	for i := range doc.NumPaginas() {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
		if quitar[i] {
			pp := e.ultimaPendiente()
			delete(pp.dict, caja)
			e.reserializarPendiente(pp)
		}
	}
	return e.Bytes()
}

// cajaPuesta es esa caja de la página, sin lo que se salga del papel; falso si no la dice o es el
// papel entero, que es como no decirla.
func (d *PDFDoc) cajaPuesta(p PDFPagina, caja pdfName) ([4]float64, bool) {
	c, ok := d.cajaDe(p.dict[caja])
	if c = cajaComun(c, p.media); !ok || cajaVacia(c) || c == p.media {
		return c, false
	}
	return c, true
}

// QuitarMargenesBlancosPDF recorta cada página a lo que tiene dibujado, con un poco de aire.
// Una en blanco se queda como está. Las que no se piden no cambian.
func QuitarMargenesBlancosPDF(doc *PDFDoc, paginas []int) ([]byte, error) {
	return quitarMargenesBlancos(doc, "CropBox", paginas)
}

func quitarMargenesBlancos(doc *PDFDoc, caja pdfName, paginas []int) ([]byte, error) {
	paginas = todasSiNada(doc, paginas)
	if len(paginas) > MaxPaginasSinMargenes {
		return nil, &InputError{
			Code: "pdf_margins_too_many", Params: map[string]string{"max": strconv.Itoa(MaxPaginasSinMargenes)},
			Message: fmt.Sprintf("White margins can be removed from %d pages at once: give the pages.", MaxPaginasSinMargenes),
		}
	}
	cajas := map[int][4]float64{}
	for _, i := range paginas {
		if _, ya := cajas[i]; ya {
			continue
		}
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		if cajas[i], err = doc.cajaDeLoDibujado(i, p); err != nil {
			return nil, err
		}
	}
	return recortarPaginas(doc, caja, func(i int, _ PDFPagina) ([4]float64, bool) {
		c, ok := cajas[i]
		return c, ok
	})
}

// cajaDeLoDibujado es la parte de la página que no es papel en blanco, en su espacio. Se
// busca en el dibujo y no en el contenido: un escaneado es una imagen que ocupa la página
// entera, y sus márgenes solo se ven pintándola.
//
// ponytail: un borde negro de escáner o una mota lejos del texto cuentan como contenido;
// para esos se recorta dibujando. Habría que distinguir la suciedad del texto.
func (d *PDFDoc) cajaDeLoDibujado(i int, p PDFPagina) ([4]float64, error) {
	const lado, aire, blanco = 800.0, 6.0, 0xf0
	img, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: lado / max(p.Ancho, p.Alto, 1)})
	if err != nil {
		return p.Caja, err
	}
	b := img.Bounds()
	x0, y0, x1, y1 := b.Dx(), b.Dy(), 0, 0
	for y := range b.Dy() {
		fila := img.Pix[y*img.Stride:]
		for x := range b.Dx() {
			if fila[x*4] < blanco || fila[x*4+1] < blanco || fila[x*4+2] < blanco {
				x0, x1 = min(x0, x), max(x1, x+1)
				y0, y1 = min(y0, y), max(y1, y+1)
			}
		}
	}
	if x1 <= x0 || y1 <= y0 {
		return p.Caja, nil
	}
	aPagina, ok := matrizBase(p).inversa()
	if !ok {
		return p.Caja, errors.New("pdf: la caja de la página no se puede invertir")
	}
	ancho, alto := medidaVista(p)
	ex, ey := ancho/float64(b.Dx()), alto/float64(b.Dy())
	ax, ay := puntoEn(aPagina, float64(x0)*ex, float64(y0)*ey)
	bx, by := puntoEn(aPagina, float64(x1)*ex, float64(y1)*ey)
	return [4]float64{
		max(min(ax, bx)-aire, p.Caja[0]), max(min(ay, by)-aire, p.Caja[1]),
		min(max(ax, bx)+aire, p.Caja[2]), min(max(ay, by)+aire, p.Caja[3]),
	}, nil
}

// recortarPaginas pone esa caja en las páginas para las que `cual` da una.
func recortarPaginas(doc *PDFDoc, caja pdfName, cual func(i int, p PDFPagina) ([4]float64, bool)) ([]byte, error) {
	e := NuevoEnsambladorPDF()
	for i := range doc.NumPaginas() {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		c, toca := cual(i, p)
		if !toca {
			continue
		}
		if c[2]-c[0] < 1 || c[3]-c[1] < 1 {
			return nil, inputError(fmt.Sprintf("With those margins page %d is left without content.", i+1))
		}
		pp := e.ultimaPendiente()
		pp.dict[caja] = pdfArray{c[0], c[1], c[2], c[3]}
		e.reserializarPendiente(pp)
	}
	return e.Bytes()
}
