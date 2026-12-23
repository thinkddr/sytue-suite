// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Cuánto está torcida una hoja escaneada.
//
// Los renglones se ven como franjas: contando la tinta de cada fila, las franjas y los huecos
// se distinguen más cuanto más derecha está la hoja. Se prueban giros hasta dar con el que
// más las separa. Vale lo mismo para una tabla con rayas y para un papel que entró de lado,
// que tiene los renglones de arriba abajo.
package pdf

import (
	"image"
	"math"
)

const (
	// maxInclinacion es lo que se tuerce un papel en un escáner; con más, se ha puesto así.
	maxInclinacion = 12.0
	// minInclinacion es la que ya no se ve: 1 mm en el ancho de un folio.
	minInclinacion = 0.15
	// ladoParaEnderezar es el tamaño, en píxeles, al que se mide.
	ladoParaEnderezar = 1200
	// puntosParaEnderezar son los de tinta que se cuentan, y minPuntosParaEnderezar, con
	// menos de los cuales no hay renglones que medir.
	puntosParaEnderezar, minPuntosParaEnderezar = 60000, 400
	// franjasClaras es cuánto más se tienen que separar las franjas en el mejor giro que en
	// uno cualquiera para fiarse de él.
	franjasClaras = 4.0
)

// inclinacion son los grados que hay que girar la imagen, en el sentido contrario al de las
// agujas del reloj, para que sus renglones queden derechos. 0 si ya lo están o no se sabe.
func inclinacion(gris *image.Gray) float64 {
	mejor, claridad := 0.0, 0.0
	tinta, w, h := tintaFina(gris)
	for _, deLado := range []bool{false, true} {
		puntos := bordesDeTinta(tinta, w, h, deLado)
		if len(puntos) < minPuntosParaEnderezar {
			return 0
		}
		if g, c := mejorGiro(puntos, deLado); c > claridad {
			mejor, claridad = g, c
		}
	}
	if claridad < franjasClaras || math.Abs(mejor) < minInclinacion {
		return 0
	}
	return mejor
}

// mejorGiro es el que más separa las franjas, y cuántas veces más que la media de todos.
func mejorGiro(puntos [][2]float64, deLado bool) (grados, claridad float64) {
	const paso = 0.5
	suma, n, mejor := 0.0, 0, 0.0
	for g := -maxInclinacion; g <= maxInclinacion; g += paso {
		s := franjas(puntos, g, deLado)
		suma, n = suma+s, n+1
		if s > mejor {
			grados, mejor = g, s
		}
	}
	for p := paso / 2; p >= 0.01; p /= 2 {
		centro := grados
		for _, g := range []float64{centro - p, centro + p} {
			if s := franjas(puntos, g, deLado); s > mejor {
				grados, mejor = g, s
			}
		}
	}
	if suma == 0 || math.Abs(grados) > maxInclinacion-paso {
		return 0, 0
	}
	return grados, mejor * float64(n) / suma
}

// franjas mide lo distintas que son las filas de tinta seguidas con ese giro.
func franjas(puntos [][2]float64, grados float64, deLado bool) float64 {
	sen, cos := math.Sincos(grados * math.Pi / 180)
	const margen = ladoParaEnderezar
	var filas [3 * ladoParaEnderezar]float64
	for _, p := range puntos {
		// La y va hacia abajo: girar la hoja a la izquierda sube lo de la derecha.
		x := p[1]*cos - p[0]*sen
		if deLado {
			x = p[0]*cos + p[1]*sen
		}
		x += margen
		// Repartido entre las dos filas que toca: sin eso, el giro 0 gana siempre un poco
		// porque sus filas caen justas en los píxeles.
		k := int(x)
		filas[k] += float64(k+1) - x
		filas[k+1] += x - float64(k)
	}
	s := 0.0
	for i := 1; i < len(filas); i++ {
		s += (filas[i] - filas[i-1]) * (filas[i] - filas[i-1])
	}
	return s
}

// bordesDeTinta son los píxeles donde la tinta acaba por abajo, que es donde se alinean las
// letras, o por la derecha en una hoja de lado.
func bordesDeTinta(tinta []bool, w, h int, deLado bool) [][2]float64 {
	siguiente := w
	if deLado {
		siguiente = 1
	}
	var puntos [][2]float64
	for y := range h - 1 {
		for x := range w - 1 {
			if i := y*w + x; tinta[i] && !tinta[i+siguiente] {
				puntos = append(puntos, [2]float64{float64(x), float64(y)})
			}
		}
	}
	if salto := len(puntos) / puntosParaEnderezar; salto > 0 {
		quedan := puntos[:0]
		for i := 0; i < len(puntos); i += salto + 1 {
			quedan = append(quedan, puntos[i])
		}
		puntos = quedan
	}
	return puntos
}

// tintaFina separa la tinta del papel comparando cada píxel con lo que lo rodea, que es lo
// que aguanta una sombra o un papel de color, y deja fuera las manchas: lo que toca el borde
// de la imagen y lo que ocupa un buen trozo de la hoja en las dos direcciones.
func tintaFina(gris *image.Gray) (tinta []bool, w, h int) {
	w, h = gris.Rect.Dx(), gris.Rect.Dy()
	tinta = make([]bool, w*h)
	if w < 16 || h < 16 {
		return tinta, w, h
	}
	// suma[y][x] es lo que suman los píxeles de encima y a la izquierda.
	suma := make([]int64, (w+1)*(h+1))
	for y := range h {
		fila := int64(0)
		for x := range w {
			fila += int64(gris.Pix[y*gris.Stride+x])
			suma[(y+1)*(w+1)+x+1] = suma[y*(w+1)+x+1] + fila
		}
	}
	radio := max(w, h) / 40
	for y := range h {
		y0, y1 := max(0, y-radio), min(h, y+radio+1)
		for x := range w {
			x0, x1 := max(0, x-radio), min(w, x+radio+1)
			total := suma[y1*(w+1)+x1] - suma[y0*(w+1)+x1] - suma[y1*(w+1)+x0] + suma[y0*(w+1)+x0]
			cuantos := int64((x1 - x0) * (y1 - y0))
			// Tinta es lo que baja del 80 % de la media, y al menos 16 niveles.
			v := int64(gris.Pix[y*gris.Stride+x]) * cuantos
			tinta[y*w+x] = v*5 < total*4 && total-v > 16*cuantos
		}
	}
	quitarManchas(tinta, w, h)
	return tinta, w, h
}

// quitarManchas borra los trazos que tocan el borde y los que ocupan más de un cuarto de la
// hoja a lo ancho y a lo alto.
func quitarManchas(tinta []bool, w, h int) {
	visto := make([]bool, len(tinta))
	var pila, suyos []int
	for i := range tinta {
		if !tinta[i] || visto[i] {
			continue
		}
		visto[i] = true
		pila, suyos = append(pila[:0], i), suyos[:0]
		x0, y0, x1, y1 := w, h, 0, 0
		for len(pila) > 0 {
			j := pila[len(pila)-1]
			pila, suyos = pila[:len(pila)-1], append(suyos, j)
			x, y := j%w, j/w
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			for _, v := range [4][3]int{{x - 1, y, j - 1}, {x + 1, y, j + 1}, {x, y - 1, j - w}, {x, y + 1, j + w}} {
				if v[0] >= 0 && v[0] < w && v[1] >= 0 && v[1] < h && tinta[v[2]] && !visto[v[2]] {
					visto[v[2]] = true
					pila = append(pila, v[2])
				}
			}
		}
		if x0 > 0 && y0 > 0 && x1 < w-1 && y1 < h-1 && (x1-x0 < w/4 || y1-y0 < h/4) {
			continue
		}
		for _, j := range suyos {
			tinta[j] = false
		}
	}
}
