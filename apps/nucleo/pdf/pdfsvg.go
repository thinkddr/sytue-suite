// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"strconv"
	"strings"
)

/*
Lo que el SVG de una página necesita para verse como el PNG del mismo motor, que es el que
está contrastado con PDFium:

  - los modos de fusión. Un <g clip-path> aísla lo que lleva dentro, y casi todo en un PDF va
    recortado: un resaltado «Multiply» tapaba el texto que marcaba. Lo que se funde sale de
    sus recortes, que van dentro de su propio grupo (conModo);
  - las líneas finas, que en un visor de PDF no bajan de un píxel. Cuánto es un píxel depende
    de la ampliación, y lo dice quien enseña la página en --sypdf-px (claseDeTrazo);
  - y lo que SVG no sabe hacer (pedirMapa). Esa página va pintada por el motor, con su texto
    seleccionable encima.
*/

// grupoSVG es un <g> abierto. aisla dice si es un grupo de transparencia, donde acaba lo que
// ve por debajo un modo de fusión; dentro de uno no aislado tendría que ver también lo de
// fuera, y eso SVG no lo hace.
type grupoSVG struct {
	etiqueta string
	aisla    bool
	ve       bool // no aislado: lo de dentro se funde con lo de fuera
}

func (l *lienzo) abrirG(g grupoSVG) {
	l.escribir(g.etiqueta)
	l.grupos = append(l.grupos, g)
}

func (l *lienzo) cerrarG() {
	if n := len(l.grupos); n > 0 {
		l.grupos = l.grupos[:n-1]
		l.escribir("</g>")
	}
}

// salirDeRecortes cierra los recortes abiertos desde el último grupo de transparencia y los
// devuelve, para abrirlos dentro de lo que se funde y otra vez detrás.
func (l *lienzo) salirDeRecortes() []grupoSVG {
	i := len(l.grupos)
	for i > 0 && !l.grupos[i-1].aisla {
		i--
	}
	if i > 0 && l.grupos[i-1].ve {
		l.pedirMapa()
	}
	recortes := append([]grupoSVG(nil), l.grupos[i:]...)
	for range recortes {
		l.cerrarG()
	}
	l.mezclado = true
	return recortes
}

func (l *lienzo) volverARecortes(recortes []grupoSVG) {
	for _, g := range recortes {
		l.abrirG(g)
	}
}

// conModo escribe algo fundido con lo de debajo.
func (l *lienzo) conModo(modo string, escribir func()) {
	if l.letra == nil || !modoConocido(modo) {
		escribir()
		return
	}
	recortes := l.salirDeRecortes()
	l.escribir(`<g style="mix-blend-mode:` + modo + `">`)
	for _, g := range recortes {
		l.escribir(g.etiqueta)
	}
	escribir()
	l.escribir(strings.Repeat("</g>", len(recortes)+1) + "\n")
	l.volverARecortes(recortes)
}

// pedirMapa apunta que la página lleva algo que SVG no sabe pintar igual.
func (l *lienzo) pedirMapa() { *l.quiereMapa() = true }

func (l *lienzo) quiereMapa() *bool {
	if l.mapa == nil {
		l.mapa = new(bool)
	}
	return l.mapa
}

const (
	// densidadDelMapa son los píxeles por punto de una página que va pintada, por la escala
	// que se pida.
	densidadDelMapa = 2
	// maxSVGEnElDOM es a partir de cuánto dibujo deja de compensar el SVG: un plano de
	// decenas de miles de trazos deja el navegador sin responder.
	maxSVGEnElDOM = 6 << 20
	// maxPNGDelMapa es a partir de cuánto se prueba el JPEG para una página pintada.
	maxPNGDelMapa = 3 << 19
)

// paginaPintada es la página como imagen, para el SVG.
func (d *PDFDoc) paginaPintada(i int, p PDFPagina, opts OpcionesRender) (string, error) {
	opts.Escala = densidadDelMapa * opts.escala()
	img, err := d.RenderizarPaginaRGBA(i, opts)
	if err != nil {
		return "", err
	}
	tipo, datos, err := comoImagenLigera(img)
	if err != nil {
		return "", err
	}
	return `<image data-mapa="` + num(opts.escala()) + `" width="` + num(p.Ancho) + `" height="` + num(p.Alto) + `" preserveAspectRatio="none" xlink:href="data:image/` + tipo + `;base64,` +
		base64.StdEncoding.EncodeToString(datos) + `"/>` + "\n", nil
}

// comoImagenLigera es la página en PNG o, si pesa mucho y le compensa —la que lleva fotos—,
// en JPEG.
func comoImagenLigera(img image.Image) (tipo string, datos []byte, err error) {
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&b, img); err != nil {
		return "", nil, err
	}
	if b.Len() < maxPNGDelMapa {
		return "png", b.Bytes(), nil
	}
	var j bytes.Buffer
	if err := jpeg.Encode(&j, img, &jpeg.Options{Quality: 92}); err != nil || j.Len() > b.Len()/2 {
		return "png", b.Bytes(), nil //nolint:nilerr // el PNG ya vale
	}
	return "jpeg", j.Bytes(), nil
}

// trazoFino es lo ancho que puede ser un trazo, en puntos de la página, para que a alguna
// ampliación baje de un píxel.
const trazoFino = 1.5

// claseDeTrazo es la clase que da a un trazo su grosor sin bajar de un píxel de pantalla;
// vacía si no hace falta. escala lleva del espacio del trazo a la página.
func (l *lienzo) claseDeTrazo(grosor, escala float64) string {
	if l.letra == nil || escala <= 0 || math.IsInf(escala, 0) || grosor*escala >= trazoFino {
		return ""
	}
	regla := "stroke-width:max(" + numDecimales(max(grosor, 0), 5) + "px,calc(var(--sypdf-px,.5px)/" + numDecimales(escala, 7) + "))"
	return l.letra.clase(regla)
}

// clase es el nombre de la clase con esa regla en el CSS de la página.
func (l *letraDeSVG) clase(regla string) string {
	if n, ok := l.clases[regla]; ok {
		return n
	}
	n := l.familia + "f" + strconv.Itoa(len(l.clases)+1)
	l.clases[regla] = n
	l.reglasDeClase.WriteString("." + n + "{" + regla + "}")
	return n
}

// rectanguloFino es la línea que pinta un rectángulo relleno tan fino que se perdería: la
// raya de una tabla dibujada con `re f`. En coordenadas de la página. El PNG lo lleva a un
// píxel entero (rectanguloAlPixel).
func (e *ejecucion) rectanguloFino(cam []segCam, liso bool) (d string, grosor float64, ok bool) {
	if e.l.letra == nil || !liso || len(cam) > 6 || e.estado.patRelleno != nil {
		return "", 0, false
	}
	x0, y0, x1, y1, ok := cajaRecta(e.l.letra.r.aplanar(cam, e.estado.ctm))
	if !ok {
		return "", 0, false
	}
	corto := func(v float32) string { return num(float64(v)) }
	switch dx, dy := float64(x1-x0), float64(y1-y0); {
	case dy <= dx && dy < trazoFino:
		return "M" + corto(x0) + " " + numDecimales(float64(y0+y1)/2, 4) + "H" + corto(x1), dy, true
	case dx < dy && dx < trazoFino:
		return "M" + numDecimales(float64(x0+x1)/2, 4) + " " + corto(y0) + "V" + corto(y1), dx, true
	}
	return "", 0, false
}

// trazoSinPintar dice si el trazo es un punto que PDFium no pinta, como un subcamino que se
// cierra donde empieza. SVG pone ahí el remate redondo o cuadrado.
func (e *ejecucion) trazoSinPintar(cam []segCam) bool {
	if e.l.letra == nil || len(cam) == 0 || len(cam) > 6 {
		return false
	}
	r := e.l.letra.r
	subs := r.aplanar(cam, e.estado.ctm)
	for _, s := range subs {
		if !tramoDegenerado(s) {
			return false
		}
	}
	return len(r.poligonosDeTrazo(subs, e)) == 0
}

// imagenNitida dice si una imagen se amplía tanto que el PNG no la suaviza: un QR a un píxel
// por módulo se ve con sus bordes. Con dos píxeles por punto, que es lo corriente en
// pantalla.
func imagenNitida(ancho, alto int, m matriz) bool {
	if ancho <= 0 || alto <= 0 {
		return false
	}
	return max(math.Hypot(m[0], m[1])/float64(ancho), math.Hypot(m[2], m[3])/float64(alto))*densidadDelMapa > ampliacionNitida
}
