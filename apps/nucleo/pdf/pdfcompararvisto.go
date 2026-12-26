// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"maps"
	"math"
	"slices"
)

// Lo que cambia y no es texto ni una imagen: una raya, un color, el tipo de letra. Se ve
// dibujando las dos páginas, y solo si las palabras siguen en su sitio: en una maquetada de otra
// manera cambiaría todo.

const (
	// loQueNoSeNota es lo que se mueve una palabra que sigue donde estaba, en puntos.
	loQueNoSeNota = 1.0
	// muchasMovidas es de cuántas palabras que ya no están en su sitio en adelante la página se
	// ha maquetado otra vez.
	muchasMovidas = 0.3
	// alrededor es lo que se tapa de más en torno a lo que ya se ha dicho.
	alrededor = 2.0
	// nivelesDeDibujo es cuántas veces se entra en un dibujo que va dentro de otro.
	nivelesDeDibujo = 4
)

// huellaDeDibujo resume lo que pinta la página: la hoja, su contenido y el de los formularios que usa.
// Es cero si no se puede leer.
func (d *PDFDoc) huellaDeDibujo(p PDFPagina) (out [sha256.Size]byte) {
	contenido, err := d.contenidoDePagina(p)
	if err != nil {
		return out
	}
	h := sha256.New()
	_, _ = fmt.Fprintln(h, p.Caja, p.Rotacion)
	_, _ = h.Write(contenido)
	var dentro func(recursos pdfDict, nivel int)
	dentro = func(recursos pdfDict, nivel int) {
		xs, _ := d.resolver(recursos["XObject"]).(pdfDict)
		for _, nombre := range slices.Sorted(maps.Keys(xs)) {
			s, ok := d.resolver(xs[nombre]).(*pdfStream)
			if !ok || d.resolver(s.Dict["Subtype"]) != pdfName("Form") {
				continue
			}
			if datos, err := d.datosDeFlujo(s); err == nil {
				_, _ = h.Write([]byte(nombre))
				_, _ = h.Write(datos)
			}
			if r, ok := d.resolver(s.Dict["Resources"]).(pdfDict); ok && nivel < nivelesDeDibujo {
				dentro(r, nivel+1)
			}
		}
	}
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	dentro(recursos, 1)
	h.Sum(out[:0])
	return out
}

// cambiosDeDibujos mira cada dos páginas que van juntas.
func (c *cotejo) cambiosDeDibujos() {
	for i, j := range c.a.pareja {
		if j < 0 || c.a.paginas[i].dibujo == c.b.paginas[j].dibujo && c.a.paginas[i].dibujo != [sha256.Size]byte{} {
			continue
		}
		tapadas, sirve := c.loQueYaSeSabe(i, j)
		zonas, mirada := [][4]float64(nil), false
		if sirve {
			zonas, mirada = c.vistas.dibujos(c.a.d, c.b.d, i, j, tapadas)
		}
		switch {
		case !mirada:
			c.sinMirar++
		case len(zonas) > 0:
			c.cambios = append(c.cambios, CambioComparado{
				Tipo: "dibujo", Hace: "cambiado", orden: [2]int{c.filaA[i], math.MaxInt - 1},
				A: LadoDelCambio{Sitios: []SitioDelCambio{{i + 1, zonas}}},
				B: LadoDelCambio{Sitios: []SitioDelCambio{{j + 1, slices.Clone(zonas)}}},
			})
		}
	}
}

// loQueYaSeSabe son las cajas de las dos páginas que no hay que volver a mirar: los cambios que
// se han dicho, las palabras que no están donde estaban y las cabeceras y los pies que no son
// iguales, que llevan el número de la página. No sirve compararlas si se ha movido casi todo.
func (c *cotejo) loQueYaSeSabe(i, j int) (tapadas [][4]float64, sirve bool) {
	p, q := &c.a.paginas[i], &c.b.paginas[j]
	tapadas = slices.Concat(p.deCampos, q.deCampos)
	tapa := func(ps ...palabraPuesta) {
		for _, x := range ps {
			for _, t := range x.partes {
				tapadas = append(tapadas, t.caja)
			}
		}
	}
	quietas := map[int]bool{}
	fuera := 0
	for k := p.ini; k < p.fin; k++ {
		if m := c.deA[k]; m >= q.ini && m < q.fin && enElMismoSitio(c.a.palabras[k], c.b.palabras[m]) {
			quietas[m] = true
			continue
		}
		fuera++
		tapa(c.a.palabras[k])
	}
	for m := q.ini; m < q.fin; m++ {
		if !quietas[m] {
			fuera++
			tapa(c.b.palabras[m])
		}
	}
	if float64(fuera) > muchasMovidas*float64(p.fin-p.ini+q.fin-q.ini) {
		return nil, false
	}
	if !slices.EqualFunc(p.adornos, q.adornos, func(x, y palabraPuesta) bool { return x.texto == y.texto && enElMismoSitio(x, y) }) {
		tapa(p.adornos...)
		tapa(q.adornos...)
	}
	for _, x := range c.cambios {
		for _, s := range x.A.Sitios {
			if s.Pagina == i+1 {
				tapadas = append(tapadas, s.Zonas...)
			}
		}
		for _, s := range x.B.Sitios {
			if s.Pagina == j+1 {
				tapadas = append(tapadas, s.Zonas...)
			}
		}
	}
	return tapadas, true
}

func enElMismoSitio(x, y palabraPuesta) bool {
	return len(x.partes) == len(y.partes) && cajasIguales(x.partes[0].caja, y.partes[0].caja)
}

func cajasIguales(a, b [4]float64) bool {
	for k := range a {
		if math.Abs(a[k]-b[k]) > loQueNoSeNota {
			return false
		}
	}
	return true
}

// dibujos son las zonas de la página en que se ven distintas. No está mirada si no ha dado
// tiempo, si no se pueden dibujar o si las hojas no son iguales.
func (v *vistasComparadas) dibujos(a, b *PDFDoc, i, j int, tapadas [][4]float64) (zonas [][4]float64, mirada bool) {
	p, errA := a.Pagina(i)
	q, errB := b.Pagina(j)
	if errA != nil || errB != nil || p.Rotacion != q.Rotacion || !cajasIguales(p.Caja, q.Caja) || !v.queda() {
		return nil, false
	}
	va, vb := v.dos(a, b, i, j)
	if va == nil || vb == nil || va.Rect != vb.Rect {
		return nil, false
	}
	v.paginas[0], v.paginas[1] = 0, 0 // se van a manchar
	base := matrizBase(p)
	inversa, ok := base.inversa()
	if !ok {
		return nil, false
	}
	e := float64(va.Rect.Dx()) / p.Ancho
	for _, t := range tapadas {
		c := rectEn(base, t)
		r := image.Rect(int((c[0]-alrededor)*e), int((c[1]-alrededor)*e), int(math.Ceil((c[2]+alrededor)*e)), int(math.Ceil((c[3]+alrededor)*e)))
		for _, img := range []*image.RGBA{va, vb} {
			draw.Draw(img, r, image.NewUniform(color.White), image.Point{}, draw.Src)
		}
	}
	r := compararImagenes(va, vb, OpcionesVisual{}.normalizadas(), e, false)
	if float64(r.diferentes) > muchoCambia*float64(r.total) {
		return [][4]float64{enCentesimas(p.Caja)}, true
	}
	for _, g := range r.regiones {
		zonas = append(zonas, enCentesimas(rectEn(inversa, [4]float64{g.X, g.Y, g.X + g.Ancho, g.Y + g.Alto})))
	}
	return zonas, true
}

// --- Comentarios -------------------------------------------------------------------------

// cambiosDeComentarios empareja los que son el mismo y dice los demás.
func (c *cotejo) cambiosDeComentarios() {
	as, bs := c.a.comentarios(), c.b.comentarios()
	deA, deB := c.parejasDeComentarios(as, bs)
	for i := range as {
		if c.leidas > 0 && deA[i] == 0 && c.a.pareja[as[i].Pagina] < 0 { // puede estar en lo que no se ha leído
			continue
		}
		var y *AnotacionLeida
		if j := deA[i]; j > 0 {
			if y = &bs[j-1]; mismoComentario(&as[i], y) && mismoAspecto(&as[i], y) {
				continue
			}
		}
		c.cambioDeComentario(&as[i], y)
	}
	for j := range bs {
		if deB[j] == 0 && (c.leidas == 0 || c.b.pareja[bs[j].Pagina] >= 0) {
			c.cambioDeComentario(nil, &bs[j])
		}
	}
}

// parejasDeComentarios dice de cada uno cuál es el suyo en el otro, contado desde uno.
func (c *cotejo) parejasDeComentarios(as, bs []AnotacionLeida) (deA, deB []int) {
	deA, deB = make([]int, len(as)), make([]int, len(bs))
	juntar := func(sirve func(x, y *AnotacionLeida) bool) {
		for i := range as {
			for j := range bs {
				if deA[i] == 0 && deB[j] == 0 && as[i].Tipo == bs[j].Tipo && sirve(&as[i], &bs[j]) {
					deA[i], deB[j] = j+1, i+1
				}
			}
		}
	}
	juntas := func(x, y *AnotacionLeida) bool { return c.a.pareja[x.Pagina] == y.Pagina }
	juntar(func(x, y *AnotacionLeida) bool { return juntas(x, y) && mismoComentario(x, y) })
	juntar(mismoComentario)
	juntar(func(x, y *AnotacionLeida) bool {
		comun := areaDeCaja(cajaComun(x.Rect, y.Rect))
		return juntas(x, y) && (x.Texto == y.Texto && x.Texto != "" || comun > casiElMismoSitio*(areaDeCaja(x.Rect)+areaDeCaja(y.Rect)-comun))
	})
	return deA, deB
}

func mismoComentario(x, y *AnotacionLeida) bool {
	return x.Texto == y.Texto && cajasIguales(x.Rect, y.Rect)
}

func (l *ladoComparado) comentarios() []AnotacionLeida {
	return slices.DeleteFunc(l.d.AnotacionesDelDocumento(), func(x AnotacionLeida) bool {
		return x.Pagina >= l.leidas || !comentariosDeRevision[pdfName(x.Tipo)]
	})
}

func mismoAspecto(x, y *AnotacionLeida) bool {
	tinta := func(a *AnotacionLeida) [3]float64 {
		if a.Color == nil {
			return [3]float64{-1}
		}
		return *a.Color
	}
	return tinta(x) == tinta(y) && x.Grosor == y.Grosor && x.Estado == y.Estado && x.Autor == y.Autor
}

func (c *cotejo) cambioDeComentario(x, y *AnotacionLeida) {
	out := CambioComparado{Tipo: "comentario", Hace: "cambiado"}
	lado := func(a *AnotacionLeida) LadoDelCambio {
		out.Clase = a.Tipo
		return LadoDelCambio{Texto: Excerpt(a.Texto, letrasDeUnCambio), Sitios: []SitioDelCambio{{a.Pagina + 1, [][4]float64{enCentesimas(a.Rect)}}}}
	}
	if x != nil {
		out.A, out.orden = lado(x), [2]int{c.filaA[x.Pagina], math.MaxInt - 3}
	}
	if y != nil {
		out.B, out.orden = lado(y), [2]int{c.filaB[y.Pagina], math.MaxInt - 3}
	}
	switch {
	case y == nil:
		out.Hace = "quitado"
	case x == nil:
		out.Hace = "anadido"
	}
	c.cambios = append(c.cambios, out)
}
