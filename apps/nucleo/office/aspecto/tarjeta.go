// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

// La tarjeta de un gráfico, en px de la hoja: un borde, una cabecera con su título y, debajo, la
// escena con su leyenda. Dónde cae cada cosa se decide aquí, para la app y para el papel.
const (
	Borde        = 1.0
	AltoCabecera = 28.0 // con su raya de abajo dentro
	AltoVacio    = 112.0

	MargenTarjeta = 8.0
	// La letra de la leyenda y la línea que ocupa.
	LetraLeyenda = 11.0
	LineaLeyenda = 16.0
	// La muestra de color, lo que la separa del nombre y hasta dónde llega este.
	LadoMuestra      = 8.0
	HuecoMuestra     = 4.0
	MaxNombreLeyenda = 96.0
	RellenoLeyenda   = 4.0 // por arriba y por abajo

	huecoLeyendaX, huecoLeyendaY = 12.0, 2.0
)

// Reparto es el cuerpo de una tarjeta, contado desde debajo de su cabecera y dentro del borde.
type Reparto struct {
	Ancho, Alto float64
	EscenaY     float64    // la escena va a la izquierda, a PxPorUnidad px por unidad
	Raya        [4]float64 // x, y, ancho y alto de la que separa la leyenda; sin leyenda, nada
	// Leyenda son las esquinas de cada fila de la leyenda: su muestra y, detrás, su nombre.
	Leyenda [][2]float64
}

// Repartir coloca la escena y la leyenda. `medir` es lo que ocupa un nombre con la letra de la
// leyenda.
func Repartir(g Grafico, v Vista, medir func(string) float64) Reparto {
	w, h := g.Area()
	r := Reparto{Ancho: w, Alto: h}
	if v.Vacio {
		r.Alto = AltoVacio
		return r
	}
	if !LeyendaVisible(g, len(v.Leyenda)) {
		return r
	}
	if g.Legend == "right" {
		x := v.Escena.W * PxPorUnidad
		r.Alto = max(h, 2*RellenoLeyenda+float64(len(v.Leyenda))*(LineaLeyenda+huecoLeyendaY)-huecoLeyendaY)
		r.Raya = [4]float64{x, 0, Borde, r.Alto}
		for i := range v.Leyenda {
			r.Leyenda = append(r.Leyenda, [2]float64{x + Borde + MargenTarjeta, RellenoLeyenda + float64(i)*(LineaLeyenda+huecoLeyendaY)})
		}
		return r
	}
	// En filas, como un `flex-wrap`.
	x, y := 0.0, RellenoLeyenda
	for i, it := range v.Leyenda {
		ancho := LadoMuestra + HuecoMuestra + min(medir(it.Nombre), MaxNombreLeyenda)
		switch {
		case i == 0:
		case x+huecoLeyendaX+ancho > w-2*MargenTarjeta:
			x, y = 0, y+LineaLeyenda+huecoLeyendaY
		default:
			x += huecoLeyendaX
		}
		r.Leyenda = append(r.Leyenda, [2]float64{MargenTarjeta + x, y})
		x += ancho
	}
	alto := y + LineaLeyenda + RellenoLeyenda + Borde
	r.Alto += alto
	if g.Legend == "top" {
		r.EscenaY, r.Raya = alto, [4]float64{0, alto - Borde, w, Borde}
		return r
	}
	r.Raya = [4]float64{0, h, w, Borde}
	for i := range r.Leyenda {
		r.Leyenda[i][1] += h + Borde
	}
	return r
}
