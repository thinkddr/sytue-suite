// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los filtros que hacen una foto nueva mirando la de alrededor. La misma cuenta que
// `editor/filtros.ts`.

// cuerdas son las líneas con las que se rellena el disco del desenfoque de lente.
const cuerdas = 17

// enfocarLejos es el desenfoque de un objetivo abierto: la media de un disco, y no de una
// campana, así que un punto de luz se abre en un círculo. `brillo` hace que las luces pesen
// más que lo demás.
func enfocarLejos(src *image.NRGBA, radio, brillo float64) *image.NRGBA {
	if radio < 0.5 {
		return src
	}
	// Entre cuerda y cuerda hay varios píxeles: sin esto, un punto de luz saldría a rayas.
	src = desenfocar(src, max(0, radio/cuerdas-0.5))
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	porFilas(h, func(y int) {
		linea, suma, total := make([][4]float64, w), make([][4]float64, w+1), make([][4]float64, w)
		// hasta es la suma de la fila hasta `x`, que puede caer dentro de un píxel o fuera.
		hasta := func(x float64, c int) float64 {
			switch {
			case x <= 0:
				return x * linea[0][c]
			case x >= float64(w):
				return suma[w][c] + (x-float64(w))*linea[w-1][c]
			}
			i := int(x)
			return suma[i][c] + (x-float64(i))*linea[i][c]
		}
		for k := range cuerdas {
			dy := radio * (2*(float64(k)+0.5)/cuerdas - 1)
			ancho := math.Sqrt(radio*radio - dy*dy)
			fila := src.Pix[src.PixOffset(0, min(h-1, max(0, int(math.Floor(float64(y)+dy+0.5))))):]
			for x := range w {
				r, g, b := float64(fila[4*x]), float64(fila[4*x+1]), float64(fila[4*x+2])
				peso := 1 + 15*brillo*suave((luminancia(r, g, b)/255-0.7)/0.3)
				linea[x] = [4]float64{r * peso, g * peso, b * peso, peso}
				for c := range 4 {
					suma[x+1][c] = suma[x][c] + linea[x][c]
				}
			}
			for x := range w {
				a, b := float64(x)+0.5-ancho, float64(x)+0.5+ancho
				for c := range 4 {
					total[x][c] += hasta(b, c) - hasta(a, c)
				}
			}
		}
		o := dst.PixOffset(0, y)
		for x := range w {
			for c := range 3 {
				dst.Pix[o+4*x+c] = uint8(min(255, math.Floor(total[x][c]/total[x][3]+0.5)))
			}
			dst.Pix[o+4*x+3] = src.Pix[src.PixOffset(x, y)+3]
		}
	})
	return dst
}

// girarOAcercar es el desenfoque de una cámara que se acerca (modo 0) o que gira (1)
// alrededor de un punto del marco.
func girarOAcercar(src *image.NRGBA, modo int, cantidad, x, y float64) *image.NRGBA {
	w, h := float64(src.Rect.Dx()), float64(src.Rect.Dy())
	cx, cy := x*w, y*h
	// Lo más lejos del centro es donde más se mueve, y manda en cuántas pasadas hacen falta.
	lejos := math.Hypot(max(cx, w-cx), max(cy, h-cy))
	largo := cantidad * 0.4 * lejos
	cx, cy = cx-0.5, cy-0.5
	return barrer(src, largo, func(d float64) [6]float64 {
		if modo == 0 {
			k := math.Exp(d / lejos)
			return [6]float64{k, 0, cx - cx*k, 0, k, cy - cy*k}
		}
		sen, cos := math.Sincos(d / lejos)
		return [6]float64{cos, -sen, cx - cx*cos + cy*sen, sen, cos, cy - cx*sen - cy*cos}
	})
}

// luzEn es la luminancia entre píxeles, de 0 a 1.
func luzEn(src *image.NRGBA, x, y float64) float64 {
	var m [4]uint8
	bilineal(src, x, y, m[:])
	return luminancia(float64(m[0]), float64(m[1]), float64(m[2])) / 255
}

// enGris hace una foto gris con lo que valga cada píxel, de 0 a 1.
func enGris(src *image.NRGBA, valor func(x, y float64) float64) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, src.Rect.Dx(), src.Rect.Dy()))
	porFilas(dst.Rect.Dy(), func(y int) {
		for x := range dst.Rect.Dx() {
			o := dst.PixOffset(x, y)
			v := a8(valor(float64(x), float64(y)))
			dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = v, v, v, src.Pix[src.PixOffset(x, y)+3]
		}
	})
	return dst
}

// repujar da el relieve: gris donde no cambia la luz, y claro u oscuro según hacia dónde.
func repujar(src *image.NRGBA, lejos, angulo, cantidad float64) *image.NRGBA {
	sen, cos := math.Sincos(angulo * math.Pi / 180)
	dx, dy := lejos*cos, lejos*sen
	return enGris(src, func(x, y float64) float64 {
		return 0.5 + cantidad*(luzEn(src, x+dx, y+dy)-luzEn(src, x-dx, y-dy))
	})
}

// contornos deja en claro donde la luz cambia deprisa (Sobel).
func contornos(src *image.NRGBA, lejos, cantidad float64) *image.NRGBA {
	return enGris(src, func(x, y float64) float64 {
		en := func(i, j float64) float64 { return luzEn(src, x+i*lejos, y+j*lejos) }
		a, b, c, d := en(-1, -1), en(1, -1), en(-1, 1), en(1, 1)
		gx := b + 2*en(1, 0) + d - a - 2*en(-1, 0) - c
		gy := c + 2*en(0, 1) + d - a - 2*en(0, -1) - b
		return math.Sqrt(gx*gx+gy*gy) / 4 * cantidad
	})
}

// ondular tuerce, abomba u ondula lo que hay alrededor de un punto del marco.
func ondular(src *image.NRGBA, modo int, x, y, radio, cantidad float64) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	cx, cy := x*float64(w), y*float64(h)
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	porFilas(h, func(j int) {
		for i := range w {
			dx, dy := float64(i)+0.5-cx, float64(j)+0.5-cy
			d := math.Sqrt(dx*dx+dy*dy) / radio
			switch {
			case modo == 2:
				k := 1 + 0.25*cantidad*math.Sin(2*math.Pi*d)/max(d, 1e-6)
				dx, dy = dx*k, dy*k
			case d >= 1:
			case modo == 0:
				sen, cos := math.Sincos(2 * math.Pi * cantidad * (1 - d) * (1 - d))
				dx, dy = dx*cos-dy*sen, dx*sen+dy*cos
			default:
				e := cantidad
				if e < 0 {
					e *= 0.7
				}
				k := math.Pow(max(d, 1e-6), e)
				dx, dy = dx*k, dy*k
			}
			bilineal(src, cx+dx-0.5, cy+dy-0.5, dst.Pix[dst.PixOffset(i, j):][:4])
		}
	})
	return dst
}

// tintaDe es cuánto le toca a un color el cambio de una gama: los seis tonos, los blancos,
// los grises y los negros.
func tintaDe(c *rgb, gama int) float64 {
	hi, lo := max(c[0], c[1], c[2]), min(c[0], c[1], c[2])
	medio := c[0] + c[1] + c[2] - hi - lo
	switch gama {
	case 6:
		return max(0, lo-0.5) * 2
	case 7:
		return max(0, 1-math.Abs(hi-0.5)-math.Abs(lo-0.5))
	case 8:
		return max(0, 0.5-hi) * 2
	case 0, 2, 4: // rojos, verdes y azules: el canal que manda
		if c[gama/2] == hi {
			return hi - medio
		}
	case 1, 3, 5: // amarillos, cianes y magentas: el que falta
		if c[[3]int{2, 0, 1}[gama/2]] == lo {
			return medio - lo
		}
	}
	return 0
}

// tablaDeColor lee un LUT entre sus nudos.
func tablaDeColor(p domain.Paso) func(c *rgb) {
	const n = domain.LadoTabla
	t := p.Colores()
	if len(t) != 3*n*n*n { // Valida no la deja pasar; así, sin validar, no revienta.
		return func(*rgb) {}
	}
	return func(c *rgb) {
		var i [3]int
		var f rgb
		for k := range 3 {
			z := clamp01(c[k]) * (n - 1)
			i[k] = min(int(z), n-2)
			f[k] = z - float64(i[k])
		}
		var s rgb
		for v := range 8 {
			peso, o := 1.0, 0
			for k, salto := range [3]int{1, n, n * n} {
				if v>>k&1 == 1 {
					peso *= f[k]
					o += (i[k] + 1) * salto
				} else {
					peso *= 1 - f[k]
					o += i[k] * salto
				}
			}
			for k := range 3 {
				s[k] += peso * float64(t[3*o+k]) / 255
			}
		}
		*c = s
	}
}

// rampaDe es el degradado que se pone encima: en qué punto de él cae cada píxel. Se puede
// llevar a otro sitio (dx, dy) y estirar a lo largo (escala) y a lo ancho (escalay).
func rampaDe(q map[string]float64, w, h int) func(x, y int) float64 {
	fw, fh := float64(w), float64(h)
	sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
	medio := (math.Abs(cos)*fw + math.Abs(sen)*fh) / 2
	largo := q["fin"] - q["inicio"]
	if math.Abs(largo) < 1e-4 {
		largo = 1e-4
	}
	cx, cy := fw/2+q["dx"]*fw, fh/2+q["dy"]*fh
	sx, sy := oUno(q, "escala"), oUno(q, "escalay")
	return func(x, y int) float64 {
		dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
		u, v := (dx*cos+dy*sen)/sx, (dy*cos-dx*sen)/sy
		var s float64
		switch q["modo"] {
		case 0:
			s = u/medio/2 + 0.5
		case 1:
			s = math.Sqrt(u*u+v*v) / (math.Hypot(fw, fh) / 2)
		case 2:
			s = math.Atan2(v, u)/(2*math.Pi) + 0.5
		default:
			s = max(math.Abs(u), math.Abs(v)) / (max(fw, fh) / 2)
		}
		return clamp01((s - q["inicio"]) / largo)
	}
}

func oUno(q map[string]float64, nombre string) float64 {
	if v, ok := q[nombre]; ok {
		return v
	}
	return 1
}

// paradasDe lee un degradado de varios colores: el que toca en cada punto, y su opacidad.
func paradasDe(p []float64) func(t float64) (rgb, float64) {
	n := len(p) / domain.NumerosPorParada
	en := func(i int) []float64 { return p[i*domain.NumerosPorParada:][:domain.NumerosPorParada] }
	return func(t float64) (rgb, float64) {
		i := 1
		for i < n-1 && t > en(i)[0] {
			i++
		}
		a, b := en(i-1), en(i)
		k := clamp01((t - a[0]) / max(b[0]-a[0], 1e-6))
		if t >= b[0] {
			k = 1
		}
		m := func(j int) float64 { return a[j] + (b[j]-a[j])*k }
		return rgb{m(1), m(2), m(3)}, m(4)
	}
}
