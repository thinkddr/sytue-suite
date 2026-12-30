// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"math"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Los números de línea, en el margen: solo los llevan los renglones de los párrafos del cuerpo y los de sus
// columnas.

// baseLinea es la línea base de un renglón que cuenta: lo que baja desde el borde de su paso y dónde empieza
// su columna.
type baseLinea struct{ baja, columna float64 }

// lineaPuesta es un renglón de los que cuentan en su página.
type lineaPuesta struct {
	numeracion.SitioDeLinea
	columna, base float64
}

const tintaLinea = "475569"

// apuntarLineas apunta las de un paso cuyo borde de arriba cae en y.
func (r *repartoFlujo) apuntarLineas(bases []baseLinea, y float64) {
	if len(bases) == 0 {
		return
	}
	k, arriba := r.sitio(y)
	seccion := r.Paginas[k].Hoja
	if r.Secciones[seccion].Lineas == (numeracion.Lineas{}) {
		return
	}
	for _, b := range bases {
		r.lineas = append(r.lineas, lineaPuesta{numeracion.SitioDeLinea{Seccion: seccion, Pagina: k}, b.columna, arriba - b.baja})
	}
}

// numerarLineas pinta los números de todo el documento.
func (r *repartoFlujo) numerarLineas() {
	secciones := make([]numeracion.Lineas, len(r.Secciones))
	for i := range r.Secciones {
		secciones[i] = r.Secciones[i].Lineas
	}
	sitios := make([]numeracion.SitioDeLinea, len(r.lineas))
	for i := range r.lineas {
		sitios[i] = r.lineas[i].SitioDeLinea
	}
	const tam = numeracion.CuerpoDeLinea / pxPorPt
	d := r.d
	for i, n := range numeracion.NumerarLineas(secciones, sitios) {
		if n == 0 {
			continue
		}
		p := &r.lineas[i]
		x, _ := r.caja(p.Seccion)
		if p.columna > 0 {
			x += p.columna - numeracion.SeparaLineaEntreColumna/pxPorPt
		} else {
			x -= numeracion.SeparaLinea / pxPorPt
		}
		d.irA(r.base + p.Pagina)
		d.Adorno(func() {
			frs := []Fragmento{{Texto: strconv.Itoa(n), Color: tintaLinea}}
			l := d.romper(d.piezas(frs, tam, &Elem{Tipo: "Document"}), tam, math.Inf(1))[0]
			d.pintar(l, x-l.ancho, p.base, tam)
		})
	}
}
