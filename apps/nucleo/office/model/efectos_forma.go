// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"image"
	"image/draw"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// Los efectos de una forma o de una imagen: la sombra, por fuera o por dentro, el resplandor, los bordes
// suaves, el reflejo y el bisel. En los ficheros de Office van juntos en un `a:effectLst`, menos el bisel, que
// es de tres dimensiones; en los de LibreOffice, desde la 7.0, en atributos de su extensión, que no tiene
// reflejo, sombra interior ni bisel.

// alfaResplandor es la opacidad con la que se escribe: la que deja como el de la pantalla el de
// PowerPoint, que es más macizo.
const alfaResplandor = 0.6

// efectosDML son el `a:effectLst` de una caja, en el orden que manda su esquema, y su bisel; "" si no lleva
// nada.
func efectosDML(b slideBox) string {
	s := ""
	if r, ok := escena.LeerResplandor(b.Glow); ok && seVoltea(b) {
		s += `<a:glow rad="` + emuPx(float64(r.Radio)) + `">` + colorHexDML(r.Color[1:], alfaResplandor) + `</a:glow>`
	}
	if i, ok := escena.LeerInterior(b.Inner); ok && seVoltea(b) {
		s += `<a:innerShdw blurRad="` + emuPx(float64(i.Difuminado)) + `" dist="` + emuPx(float64(i.Distancia)) + `" dir="` + strconv.Itoa(i.Grados*60000) +
			`"><a:srgbClr val="000000"><a:alpha val="50000"/></a:srgbClr></a:innerShdw>`
	}
	if b.Shadow {
		s += `<a:outerShdw blurRad="101600" dist="50800" dir="5400000" algn="t" rotWithShape="1">` +
			`<a:srgbClr val="0A0A0A"><a:alpha val="35000"/></a:srgbClr></a:outerShdw>`
	}
	if r, ok := escena.LeerReflejo(b.Reflect); ok && seVoltea(b) {
		s += `<a:reflection blurRad="6350" stA="` + strconv.Itoa(escena.AlfaReflejo*100000) + `" endA="300" endPos="` + strconv.Itoa(r.Parte*1000) +
			`" dist="` + emuPx(float64(r.Distancia)) + `" dir="5400000" sy="-100000" algn="bl" rotWithShape="1"/>`
	}
	if n := escena.BordesSuaves(b.Soft); n > 0 && seVoltea(b) {
		s += `<a:softEdge rad="` + emuPx(n) + `"/>`
	}
	if s != "" {
		s = `<a:effectLst>` + s + `</a:effectLst>`
	}
	if v, ok := escena.LeerBisel(b.Bevel); ok && seVoltea(b) {
		clase, _, _ := strings.Cut(v.String(), " ")
		s += `<a:scene3d><a:camera prst="orthographicFront"/><a:lightRig rig="threePt" dir="t"/></a:scene3d>` +
			`<a:sp3d><a:bevelT w="` + emuPx(float64(v.Ancho)) + `" h="` + emuPx(float64(v.Ancho)) + `" prst="` + clase + `"/></a:sp3d>`
	}
	return s
}

// biselesRectos son los de Office que se ven con una cara plana; los demás entran redondos.
var biselesRectos = []string{"angle", "artDeco", "coolSlant", "cross", "hardEdge", "riblet", "slope"}

// efectosLeidos son los de un `a:effectLst` y un `a:sp3d`.
type efectosLeidos struct {
	sombra                         bool
	glow, reflejo, interior, bisel string
	soft                           float64
}

// leer recoge uno, hasta su cierre; false si no es de los que se pintan.
func (e *efectosLeidos) leer(p *pptxDec, t xml.StartElement) bool {
	de := func(nombre string) float64 { return float64(atoiDefault(attrLocal(t, nombre), 0)) / emuPorPunto }
	px := func() float64 { return de("rad") }
	entero := func(v float64, tope int) int { return min(tope, max(0, int(math.Round(v)))) }
	switch t.Name.Local {
	case "outerShdw":
		e.sombra = true
	case "reflection":
		if strings.HasPrefix(attrLocal(t, "sy"), "-") { // del revés; lo demás es otra copia, y no un reflejo
			parte := int(math.Round(float64(atoiDefault(attrLocal(t, "endPos"), 100000)) / 1000))
			e.reflejo = escena.SanearReflejo(escena.Reflejo{Parte: min(parte, 100), Distancia: entero(de("dist"), 99)}.String())
		}
	case "innerShdw":
		grados := int(math.Round(float64(atoiDefault(attrLocal(t, "dir"), 0)) / 60000))
		e.interior = escena.SanearInterior(escena.Interior{
			Difuminado: entero(de("blurRad"), 60), Distancia: entero(de("dist"), 60), Grados: (grados%360 + 360) % 360,
		}.String())
	case "bevelT":
		ancho := cmp.Or(max(de("w"), de("h")), 6) // el de serie, 76200
		e.bisel = escena.Bisel{Recto: slices.Contains(biselesRectos, attrLocal(t, "prst")), Ancho: max(1, entero(ancho, 40))}.String()
	case "softEdge":
		e.soft = escena.BordesSuaves(px())
	case "glow":
		c, ok := colorHijo(p.dec, t, p.esquema)
		if n := int(math.Round(px())); ok && n > 0 {
			c.a = 1
			e.glow = escena.Resplandor{Radio: min(n, 60), Color: "#" + c.hex()}.String()
		}
		return true
	default:
		return false
	}
	_ = p.dec.Skip()
	return true
}

// en los pone en una caja; un texto no lleva más que la sombra.
func (e efectosLeidos) en(b *slideBox) {
	b.Shadow = e.sombra
	if seVoltea(*b) {
		b.Glow, b.Soft, b.Reflect, b.Inner, b.Bevel = e.glow, e.soft, e.reflejo, e.interior, e.bisel
	}
}

// --- LibreOffice ---

// halosODP son los atributos del estilo de una caja.
func halosODP(b slideBox) string {
	if !seVoltea(b) {
		return ""
	}
	s := ""
	if r, ok := escena.LeerResplandor(b.Glow); ok {
		s += `loext:glow-radius="` + cmPx(float64(r.Radio)) + `" loext:glow-color="` + r.Color + `" loext:glow-transparency="` + porcentaje(1-alfaResplandor) + `" `
	}
	if n := escena.BordesSuaves(b.Soft); n > 0 {
		s += `loext:softedge-radius="` + cmPx(n) + `" `
	}
	return s
}

// ponerHalosODP es lo contrario.
func (d *odfDec) ponerHalosODP(b *slideBox, s aspectoODF) {
	if !seVoltea(*b) {
		return
	}
	k := 1.0
	if d.paginaW == lienzoFiguraCm { // en una hoja un px es 1/96 de pulgada, y los radios van en puntos
		k = puntosPorPx
	}
	b.Soft = escena.BordesSuaves(d.pxODP(s.suave) * k)
	radio, color, _ := strings.Cut(s.resplandor, " ")
	if n := int(math.Round(d.pxODP(radio) * k)); n > 0 {
		b.Glow = escena.SanearResplandor(strconv.Itoa(min(n, 60)) + " #" + cmp.Or(normalizeColor(color), "-"))
	}
}

// --- PDF ---

// efectoPDF es un objeto pintado solo en un mapa, con aire alrededor: PDF no difumina, así que la sombra,
// el resplandor y los bordes suaves son imágenes. Falso si no se puede.
func (p *pintorDiapos) efectoPDF(b slideBox, mc marcoCaja, tinta string, aire, escala float64) (*image.RGBA, bool) {
	return p.enMapa(mc, aire, escala, func(solo *pintorDiapos, mc marcoCaja) { solo.objeto(b, mc, tinta) })
}

// enMapa es lo que se pinte en un marco, solo y con aire alrededor.
func (p *pintorDiapos) enMapa(mc marcoCaja, aire, escala float64, pintar func(solo *pintorDiapos, mc marcoCaja)) (*image.RGBA, bool) {
	w, h := mc.w+2*aire, mc.h+2*aire
	solo := nuevoPintorDiapos(pdfdoc.Nuevo(pdfdoc.Opciones{}), p.m, &InformePDF{})
	solo.d.Pagina(pdfdoc.Folio{Ancho: w, Alto: h}, false)
	pintar(solo, marcoCaja{x: aire, arriba: h - aire, w: mc.w, h: mc.h})
	datos, err := solo.d.Bytes()
	if err != nil {
		return nil, false
	}
	doc, err := LeerPDF(datos)
	if err != nil {
		return nil, false
	}
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: escala, SinPapel: true})
	return img, err == nil
}

// halo pinta la silueta de un objeto por debajo de él: difuminada con esas desviaciones, una vez cada
// una, de un color, con una opacidad y bajada `dy`.
func (p *pintorDiapos) halo(b slideBox, mc marcoCaja, tinta, color string, alfa, dy float64, desvs ...float64) {
	aire := 0.0
	for _, d := range desvs {
		aire = max(aire, 3*d)
	}
	img, ok := p.efectoPDF(b, mc, tinta, aire, 1)
	if !ok {
		return
	}
	for _, d := range desvs {
		silueta := make([]float64, len(img.Pix)/4)
		for i := range silueta {
			silueta[i] = float64(img.Pix[4*i+3]) / 255
		}
		if mapa, ok := pdfdoc.MapaDeSombra(silueta, img.Rect.Dx(), d, color, alfa); ok {
			p.d.Adorno(func() {
				_ = p.d.ColocarImagen(pdfdoc.Imagen{Datos: mapa, Ancho: mc.w + 2*aire, Alto: mc.h + 2*aire}, mc.x-aire, mc.arriba+aire-dy) // sin ella, el objeto sin sombra
			})
		}
	}
}

// conEfectos pinta un objeto con los suyos.
func (p *pintorDiapos) conEfectos(b slideBox, mc marcoCaja, tinta string) {
	if b.Shadow {
		p.halo(b, mc, tinta, sombraTinta, sombraAlfa, sombraDY, sombraDesv)
	}
	if r, ok := escena.LeerResplandor(b.Glow); ok && seVoltea(b) {
		p.halo(b, mc, tinta, r.Color[1:], 1, 0, 0.7*float64(r.Radio), 0.5*float64(r.Radio))
	}
	if !seVoltea(b) || !p.retocada(b, mc, tinta) {
		p.objeto(b, mc, tinta)
	}
}

// escalaSuave son los píxeles por punto de un objeto que sale como imagen por sus efectos.
const escalaSuave = 2

// retocada pinta un objeto con la sombra interior, el bisel y los bordes suaves; falso si no lleva
// ninguno o no se puede.
func (p *pintorDiapos) retocada(b slideBox, mc marcoCaja, tinta string) bool {
	dentro, radio := escena.SombrasDentro(b.Inner, b.Bevel), escena.BordesSuaves(b.Soft)
	if len(dentro) == 0 && radio == 0 {
		return false
	}
	pintada, ok := p.efectoPDF(b, mc, tinta, 0, escalaSuave)
	if !ok {
		return false
	}
	img := image.NewNRGBA(image.Rectangle{Max: pintada.Rect.Size()})
	draw.Draw(img, img.Rect, pintada, pintada.Rect.Min, draw.Src)
	pdfdoc.SombrasDentro(img, dentro, escalaSuave)
	if radio > 0 {
		pdfdoc.BordesSuaves(img, radio/2*escalaSuave)
	}
	var mapa bytes.Buffer
	if png.Encode(&mapa, img) != nil {
		return false
	}
	puesta := false
	pintar := func() {
		puesta = p.d.ColocarImagen(pdfdoc.Imagen{Datos: mapa.Bytes(), Ancho: mc.w, Alto: mc.h, Alt: altDiapo(b.Alt)}, mc.x, mc.arriba) == nil
	}
	if altDiapo(b.Alt) == "" {
		p.d.Adorno(pintar)
	} else {
		pintar()
	}
	return puesta
}

// reflejo pinta el de un objeto debajo de él, con su texto y volteado como él.
func (p *pintorDiapos) reflejo(b slideBox, mc marcoCaja, tinta string) {
	r, ok := escena.LeerReflejo(b.Reflect)
	if !ok || !seVoltea(b) {
		return
	}
	b.Shadow, b.Glow, b.Reflect = false, "", ""
	img, ok := p.enMapa(mc, 0, escalaSuave, func(solo *pintorDiapos, mc marcoCaja) { solo.cuerpo(b, mc, tinta) })
	if !ok {
		return
	}
	copia := r.De(img)
	var datos bytes.Buffer
	if png.Encode(&datos, copia) != nil {
		return
	}
	p.d.Adorno(func() {
		_ = p.d.ColocarImagen(pdfdoc.Imagen{Datos: datos.Bytes(), Ancho: mc.w, Alto: float64(copia.Rect.Dy()) / escalaSuave}, mc.x, mc.arriba-mc.h-float64(r.Distancia)) // sin él, el objeto sin reflejo
	})
}
