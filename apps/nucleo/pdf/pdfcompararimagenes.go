// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/sha256"
	"image"
	"image/draw"
	"math"
	"slices"
	"sync"
	"time"
)

// Lo que cambia y no es texto: las imágenes y lo rellenado en los campos.

const (
	// casiElMismoSitio es cuánto de lo que ocupan entre las dos es de ambas.
	casiElMismoSitio = 0.5
	// escalaDeImagenes es a la que se dibujan las páginas para ver si dos imágenes se ven igual.
	escalaDeImagenes = 1.5
	// muchoCambia: con tanto cambiado, es otra imagen y no la misma retocada.
	muchoCambia = 0.4
)

// plazoDeImagenes: pasado, las que no son la misma se dan por cambiadas sin mirarlas.
var plazoDeImagenes = 8 * time.Second

func (d *PDFDoc) imagenesQueSeComparan(i int) (out []imagenComparada) {
	p, err := d.Pagina(i)
	if err != nil {
		return nil
	}
	contenido, err := d.contenidoDePagina(p)
	if err != nil {
		return nil
	}
	hoja := areaDeCaja(p.Caja)
	for _, o := range d.objetosColocados(p, contenido, i, false) {
		if o.Rect[2]-o.Rect[0] < ladoDeImagen || o.Rect[3]-o.Rect[1] < ladoDeImagen {
			continue
		}
		im := imagenComparada{pagina: i, caja: cajaComun(o.Rect, p.Caja), huella: o.huella, pareja: -1}
		if o.objeto != 0 && o.st != nil {
			datos, err := d.cuerpoEnClaro(o.st)
			if err != nil {
				continue
			}
			im.huella = sha256.Sum256(datos)
		}
		if hoja > 0 {
			im.parte = areaDeCaja(o.Rect) / hoja
		}
		out = append(out, im)
	}
	return out
}

func areaDeCaja(c [4]float64) float64 {
	if cajaVacia(c) {
		return 0
	}
	return (c[2] - c[0]) * (c[3] - c[1])
}

// imagenesUnicas son las que están una sola vez en cada documento.
func (c *cotejo) imagenesUnicas() (pares [][2]int) {
	veces := func(ims []imagenComparada) map[[32]byte][]int {
		out := map[[32]byte][]int{}
		for i, im := range ims {
			out[im.huella] = append(out[im.huella], i)
		}
		return out
	}
	enB := veces(c.b.imagenes)
	for h, suyas := range veces(c.a.imagenes) {
		if len(suyas) == 1 && len(enB[h]) == 1 {
			pares = append(pares, [2]int{suyas[0], enB[h][0]})
		}
	}
	return pares
}

// cambiosDeImagenes empareja las que son la misma y dice las demás. Las que están en el mismo
// sitio de dos páginas que van juntas se comparan como se ven: pueden ser la misma, guardada otra vez.
func (c *cotejo) cambiosDeImagenes() {
	mismaPagina := func(x, y *imagenComparada) bool { return c.a.pareja[x.pagina] == y.pagina }
	misma := func(x, y *imagenComparada) bool { return x.huella == y.huella }
	c.emparejarImagenes(func(x, y *imagenComparada) bool { return misma(x, y) && mismaPagina(x, y) })
	c.emparejarImagenes(misma)
	sueltas := slices.Clone(c.a.imagenes)
	c.emparejarImagenes(func(x, y *imagenComparada) bool {
		comun := areaDeCaja(cajaComun(x.caja, y.caja))
		return mismaPagina(x, y) && comun > casiElMismoSitio*(areaDeCaja(x.caja)+areaDeCaja(y.caja)-comun)
	})
	v := &c.vistas
	for i, x := range c.a.imagenes {
		sitioA := []SitioDelCambio{{x.pagina + 1, [][4]float64{enCentesimas(x.caja)}}}
		orden := [2]int{c.filaA[x.pagina], math.MaxInt - 1}
		switch {
		case x.pareja < 0:
			if c.leidas > 0 && c.a.pareja[x.pagina] < 0 { // puede estar en lo que no se ha leído
				continue
			}
			c.cambios = append(c.cambios, CambioComparado{Tipo: "imagen", Hace: "quitado", A: LadoDelCambio{Sitios: sitioA}, orden: orden})
		case sueltas[i].pareja < 0:
			y := c.b.imagenes[x.pareja]
			zonas, distintas := v.comparar(c.a.d, c.b.d, x, y)
			if !distintas {
				continue
			}
			cambio := CambioComparado{Tipo: "imagen", Hace: "cambiado", orden: orden}
			if len(zonas) == 0 {
				cambio.A.Sitios = sitioA
				cambio.B.Sitios = []SitioDelCambio{{y.pagina + 1, [][4]float64{enCentesimas(y.caja)}}}
			} else {
				cambio.A.Sitios = []SitioDelCambio{{x.pagina + 1, enLaCaja(zonas, x.caja)}}
				cambio.B.Sitios = []SitioDelCambio{{y.pagina + 1, enLaCaja(zonas, y.caja)}}
			}
			c.cambios = append(c.cambios, cambio)
		}
	}
	for _, y := range c.b.imagenes {
		if y.pareja < 0 && (c.leidas == 0 || c.b.pareja[y.pagina] >= 0) {
			c.cambios = append(c.cambios, CambioComparado{
				Tipo: "imagen", Hace: "anadido", orden: [2]int{c.filaB[y.pagina], math.MaxInt - 1},
				B: LadoDelCambio{Sitios: []SitioDelCambio{{y.pagina + 1, [][4]float64{enCentesimas(y.caja)}}}},
			})
		}
	}
}

func (c *cotejo) emparejarImagenes(sirve func(x, y *imagenComparada) bool) {
	for i := range c.a.imagenes {
		x := &c.a.imagenes[i]
		for j := range c.b.imagenes {
			y := &c.b.imagenes[j]
			if x.pareja < 0 && y.pareja < 0 && sirve(x, y) {
				x.pareja, y.pareja = j, i
			}
		}
	}
}

// enLaCaja pone en esa caja unas zonas que van de cero a uno, desde su esquina de abajo.
func enLaCaja(zonas [][4]float64, c [4]float64) [][4]float64 {
	out := make([][4]float64, len(zonas))
	w, h := c[2]-c[0], c[3]-c[1]
	for i, z := range zonas {
		out[i] = enCentesimas([4]float64{c[0] + z[0]*w, c[1] + z[1]*h, c[0] + z[2]*w, c[1] + z[3]*h})
	}
	return out
}

// conCampos se suma al lado para verlo con lo que hay en sus campos.
const conCampos = 2

// vistasComparadas guarda la última página dibujada de cada uno: las imágenes vienen por páginas.
type vistasComparadas struct {
	paginas [2 + conCampos]int // la que es, contada desde uno
	vistas  [2 + conCampos]*image.RGBA
	fin     plazo
}

func (v *vistasComparadas) queda() bool {
	if v.fin.fin.IsZero() {
		v.fin = plazoDe(plazoDeImagenes)
	}
	return v.fin.queda()
}

// dos dibuja una página de cada uno, a la vez.
func (v *vistasComparadas) dos(a, b *PDFDoc, i, j int) (va, vb *image.RGBA) {
	var espera sync.WaitGroup
	espera.Go(func() { va = v.vista(0, a, i) })
	espera.Go(func() { vb = v.vista(1, b, j) })
	espera.Wait()
	return va, vb
}

func (v *vistasComparadas) vista(lado int, d *PDFDoc, pagina int) *image.RGBA {
	if v.paginas[lado] == pagina+1 {
		return v.vistas[lado]
	}
	v.paginas[lado], v.vistas[lado] = pagina+1, nil
	p, err := d.Pagina(pagina)
	if err != nil || !finitoPositivo(p.Ancho) || !finitoPositivo(p.Alto) {
		return nil
	}
	escala := math.Min(escalaDeImagenes, math.Sqrt(maxPixelesVisual/(p.Ancho*p.Alto)))
	if escala < minEscalaEfectiva {
		return nil
	}
	ver := SoloPagina
	if lado >= conCampos {
		ver = SinComentarios
	}
	if img, err := d.RenderizarPaginaRGBA(pagina, OpcionesRender{Escala: escala, Ver: ver}); err == nil {
		v.vistas[lado] = img
	}
	return v.vistas[lado]
}

// comparar dice si se ven distintas y en qué zonas de la imagen, de cero a uno. Sin zonas es
// que es otra, o que no se ha podido mirar.
func (v *vistasComparadas) comparar(a, b *PDFDoc, x, y imagenComparada) (zonas [][4]float64, distintas bool) {
	if !v.queda() {
		return nil, true
	}
	va, vb := v.dos(a, b, x.pagina, y.pagina)
	va, vb = recorteDeVista(va, a, x), recorteDeVista(vb, b, y)
	if va == nil || vb == nil {
		return nil, true
	}
	w, h := va.Rect.Dx(), va.Rect.Dy()
	if absInt(w-vb.Rect.Dx()) > 2 || absInt(h-vb.Rect.Dy()) > 2 {
		return nil, true
	}
	r := compararImagenes(va, vb, OpcionesVisual{}.normalizadas(), escalaDeImagenes, false)
	if r.diferentes == 0 {
		return nil, false
	}
	if float64(r.diferentes) > muchoCambia*float64(r.total) {
		return nil, true
	}
	giro := matrizBase(PDFPagina{Rotacion: v.giro(a, x.pagina)})
	inversa, _ := giro.inversa()
	for _, g := range r.regiones {
		// De puntos de la imagen, desde arriba, a cero y uno; y sin el giro de la hoja.
		u := [4]float64{g.X, g.Y, g.X + g.Ancho, g.Y + g.Alto}
		for k := range u {
			u[k] = min(1, u[k]*escalaDeImagenes/float64([2]int{w, h}[k%2]))
		}
		z := rectEn(inversa, u)
		dx, dy := math.Floor(z[0]+1e-9), math.Floor(z[1]+1e-9)
		zonas = append(zonas, [4]float64{z[0] - dx, z[1] - dy, z[2] - dx, z[3] - dy})
	}
	return zonas, true
}

func (v *vistasComparadas) giro(d *PDFDoc, pagina int) int {
	p, _ := d.Pagina(pagina)
	return p.Rotacion
}

func recorteDeVista(img *image.RGBA, d *PDFDoc, x imagenComparada) *image.RGBA {
	if img == nil {
		return nil
	}
	p, err := d.Pagina(x.pagina)
	if err != nil || p.Ancho <= 0 {
		return nil
	}
	c := rectEn(matrizBase(p), x.caja)
	e := float64(img.Rect.Dx()) / p.Ancho
	r := image.Rect(int(math.Round(c[0]*e)), int(math.Round(c[1]*e)), int(math.Round(c[2]*e)), int(math.Round(c[3]*e))).Intersect(img.Rect)
	if r.Empty() {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Rect, img, r.Min, draw.Src)
	return out
}
