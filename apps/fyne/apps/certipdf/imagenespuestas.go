// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"os"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
)

/*
La herramienta de imágenes (`ImagenesEnPagina.tsx` de la web): se ven todas las de la página, se
eligen pulsándolas, varias con Mayúsculas, y arrastrando fuera de ellas se añade otra.
*/

// imagenesDeLaHoja son sus zonas. El ratón las coge la tapa, que está encima; con el
// tabulador se llega a ellas y con Intro se eligen.
func (p *Pantalla) imagenesDeLaHoja(h *Hoja) []fyne.CanvasObject {
	suyas := p.puestas.de[h.pagina.Numero-1]
	out := make([]fyne.CanvasObject, len(suyas))
	for i := range suyas {
		z := p.zonaDeObjeto(&p.puestas, h, suyas, i)
		z.editable = true
		out[i] = z
	}
	return out
}

// imagenEn es la que hay en ese punto del SVG de la hoja, la de encima si hay varias.
func (p *Pantalla) imagenEn(h *Hoja, q [2]float64) string {
	for _, im := range slices.Backward(p.puestas.de[h.pagina.Numero-1]) {
		c := RectEnSVG(h.pagina, im.Rect)
		if q[0] >= c.X && q[0] <= c.X+c.Ancho && q[1] >= c.Y && q[1] <= c.Y+c.Alto {
			return im.ID
		}
	}
	return ""
}

// gestoSobreImagen coge la imagen que hay donde empieza el gesto. Dice si se encargó: si no,
// el gesto dibuja dónde va otra.
func (p *Pantalla) gestoSobreImagen(h *Hoja, g Gesto, fin, sumar bool) bool {
	id := p.imagenEn(h, g.Desde)
	switch {
	case id == "":
		p.elegirObjetos(&p.puestas, elegidos{})
		return false
	case p.Trabajando:
		return true
	case sumar:
		if fin {
			p.pulsarObjeto(&p.puestas, h, id, true)
		}
		return true
	case p.puestas.elegidas.pagina != h.pagina.Numero-1 || !slices.Contains(p.puestas.elegidas.ids, id):
		p.elegirObjetos(&p.puestas, elegidos{pagina: h.pagina.Numero - 1, ids: []string{id}})
	}
	h.marco.seguir(g, fin)
	return true
}

// anadirImagen pide una imagen, la pone en esa caja y la deja elegida.
func (p *Pantalla) anadirImagen(pagina int, rect Rect) {
	elegirImagen(p.t("insert.image"), func(datos []byte) {
		total := len(p.puestas.de[pagina])
		p.aplicarObjetos(&p.puestas, api.PDFCambio{
			Op: "poner-imagen", Datos: rect, Campos: map[string]string{"paginas": strconv.Itoa(pagina + 1)},
			Partes: []api.PDFParte{{Campo: "imagen", Nombre: "imagen", Datos: datos}},
		}, "pdf.saved.imageAdded", porElegir{pagina: pagina, total: total + 1, puestos: []int{total}}, nil)
	})
}

// anadirImagenEnElCentro la pone, sin decir dónde, en el centro de la página que se mira, a
// la mitad de su tamaño.
func (p *Pantalla) anadirImagenEnElCentro() {
	if pag, ok := p.paginaDe(p.PaginaActual); ok {
		p.anadirImagen(pag.Numero-1, rectPDF(pag, Gesto{
			Desde: [2]float64{pag.Ancho / 4, pag.Alto / 4}, Hasta: [2]float64{pag.Ancho * 3 / 4, pag.Alto * 3 / 4},
		}))
	}
}

// extensionesDeImagen son las que el motor sabe leer (`TIPOS_DE_IMAGEN` de la web).
var extensionesDeImagen = []string{"png", "jpg", "jpeg", "webp", "gif", "bmp", "tif", "tiff"}

// elegirImagen pide una con el selector del sistema; las pruebas lo cambian.
var elegirImagen = func(titulo string, listo func(datos []byte)) {
	go func() {
		rutas, err := ficheros.ElegirConTipos(titulo, extensionesDeImagen...)
		if err != nil || len(rutas) == 0 {
			return
		}
		if datos, err := os.ReadFile(rutas[0]); err == nil {
			fyne.Do(func() { listo(datos) })
		}
	}()
}

func (p *Pantalla) conFranjaDeImagenes() bool {
	return p.barra.Herramienta == EditarImagenes && p.barra.PuedeAnotar
}

// franjaImagenes dice qué se puede hacer con la herramienta puesta, y deja añadir una.
func (p *Pantalla) franjaImagenes() fyne.CanvasObject {
	if !p.conFranjaDeImagenes() {
		return nil
	}
	return p.franjaParaAnadir("pdf.image.hint", "insert.image", p.anadirImagenEnElCentro)
}
