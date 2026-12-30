// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Cambiar de tamaño
//
// Cada píxel nuevo es la suma de los de antes que le caen cerca, cada uno con lo que pesa según el
// método. Al reducir, «cerca» se ensancha otro tanto: se cuentan todos los que caben y no salen
// dientes ni aguas. Los colores van multiplicados por lo que tapan, para que lo transparente no
// ensucie el borde.

// nucleo es cuánto pesa un píxel según lo lejos que queda, y desde dónde ya nada.
type nucleo struct {
	peso   func(d float64) float64
	alcanz float64
}

func lanczos(d float64) float64 {
	switch {
	case d < 1e-9:
		return 1
	case d >= 3:
		return 0
	}
	x := math.Pi * d
	return 3 * math.Sin(x) * math.Sin(x/3) / (x * x)
}

var nucleos = map[int]nucleo{
	domain.RemuestreoBilineal: {func(d float64) float64 { return max(0, 1-d) }, 1},
	// La cúbica que pasa por los puntos (a = -0,5).
	domain.RemuestreoBicubico: {func(d float64) float64 {
		switch {
		case d < 1:
			return (1.5*d-2.5)*d*d + 1
		case d < 2:
			return ((-0.5*d+2.5)*d-4)*d + 2
		}
		return 0
	}, 2},
	domain.RemuestreoLanczos:        {lanczos, 3},
	domain.RemuestreoLanczosRedondo: {lanczos, 3},
}

// remuestrear deja la imagen de ese tamaño justo.
func remuestrear(parar parada, m *image.NRGBA, w, h, modo int) *image.NRGBA {
	if m.Rect.Dx() == w && m.Rect.Dy() == h {
		return m
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	switch modo {
	case domain.RemuestreoVecino:
		alVecino(m, dst)
	case domain.RemuestreoLanczosRedondo:
		enRedondo(parar, m, dst, nucleos[modo])
	default:
		porEjes(parar, m, dst, nucleos[modo])
	}
	return dst
}

func alVecino(m, dst *image.NRGBA) {
	w, h, ow, oh := dst.Rect.Dx(), dst.Rect.Dy(), m.Rect.Dx(), m.Rect.Dy()
	porFilas(h, func(y int) {
		de := m.Pix[m.PixOffset(0, (2*y+1)*oh/(2*h)):]
		a := dst.Pix[dst.PixOffset(0, y):][:4*w]
		for x := range w {
			copy(a[4*x:4*x+4], de[4*((2*x+1)*ow/(2*w)):])
		}
	})
}

// suma es de qué píxeles sale uno nuevo en un eje, y con cuánto peso cada uno.
type suma struct {
	desde int
	pesos []float32
}

// sumasDe son las de un eje que pasa de `de` píxeles a `a`. Los de más allá del borde cuentan como
// el del borde.
func sumasDe(de, a int, n nucleo) []suma {
	k := float64(de) / float64(a)
	ancho := max(1, k)
	s := make([]suma, a)
	for i := range s {
		centro := (float64(i) + 0.5) * k
		x0, x1 := int(math.Floor(centro-n.alcanz*ancho)), int(math.Ceil(centro+n.alcanz*ancho))
		desde, hasta := min(de-1, max(0, x0)), max(1, min(de, x1))
		pesos, total := make([]float64, hasta-desde), 0.0
		for x := x0; x < x1; x++ {
			p := n.peso(math.Abs(float64(x)+0.5-centro) / ancho)
			pesos[min(hasta-1, max(desde, x))-desde] += p
			total += p
		}
		s[i] = suma{desde, make([]float32, len(pesos))}
		for j, p := range pesos {
			s[i].pesos[j] = float32(p / total)
		}
	}
	return s
}

// porEjes suma primero por filas y luego por columnas, por franjas: cada una solo tiene en la mano
// las filas que está juntando, y no una copia de la foto en coma flotante.
func porEjes(parar parada, m, dst *image.NRGBA, n nucleo) {
	w, h := dst.Rect.Dx(), dst.Rect.Dy()
	deX, deY := sumasDe(m.Rect.Dx(), w, n), sumasDe(m.Rect.Dy(), h, n)
	const franja = 64
	porFilas((h+franja-1)/franja, func(cual int) {
		if parar() != nil {
			return
		}
		hechas := filasHechas{de: map[int][]float32{}, ancho: w, suma: func(y int, sale []float32) { enFila(m.Pix[m.PixOffset(0, y):], deX, sale) }}
		junta := make([]float32, 4*w)
		for y := cual * franja; y < min(h, (cual+1)*franja); y++ {
			s := deY[y]
			hechas.olvidar(s.desde)
			clear(junta)
			for j, peso := range s.pesos {
				for i, v := range hechas.dame(s.desde + j) {
					junta[i] += v * peso
				}
			}
			a := dst.Pix[dst.PixOffset(0, y):][:4*w]
			for x := range w {
				gota(junta[4*x : 4*x+4]).poner(a[4*x : 4*x+4])
			}
		}
	})
}

// filasHechas son las que ya están sumadas a lo ancho y las que se pueden volver a usar.
type filasHechas struct {
	de     map[int][]float32
	libres [][]float32
	ancho  int
	suma   func(y int, sale []float32)
}

// olvidar suelta las de antes de esa.
func (f *filasHechas) olvidar(antes int) {
	for y, fila := range f.de {
		if y < antes {
			f.libres = append(f.libres, fila)
			delete(f.de, y)
		}
	}
}

func (f *filasHechas) dame(y int) []float32 {
	fila := f.de[y]
	if fila != nil {
		return fila
	}
	if u := len(f.libres); u > 0 {
		fila, f.libres = f.libres[u-1], f.libres[:u-1]
	} else {
		fila = make([]float32, 4*f.ancho)
	}
	f.suma(y, fila)
	f.de[y] = fila
	return fila
}

// enFila suma una fila a lo ancho, con los colores por lo que tapan.
func enFila(pix []uint8, de []suma, sale []float32) {
	for x, s := range de {
		var r, g, b, a float32
		q := pix[4*s.desde:]
		for j, peso := range s.pesos {
			p := q[4*j : 4*j+4 : 4*j+4]
			tapa := float32(p[3]) * peso / 255
			r += float32(p[0]) / 255 * tapa
			g += float32(p[1]) / 255 * tapa
			b += float32(p[2]) / 255 * tapa
			a += tapa
		}
		o := sale[4*x : 4*x+4 : 4*x+4]
		o[0], o[1], o[2], o[3] = r, g, b, a
	}
}

// poner la deja en un píxel. Un método que se pasa de largo puede dar más de uno o menos de cero.
func (c gota) poner(q []uint8) {
	if c[3] <= 0 {
		q[0], q[1], q[2], q[3] = 0, 0, 0, 0
		return
	}
	for j := range 3 {
		q[j] = a8(float64(c[j] / c[3]))
	}
	q[3] = a8(float64(c[3]))
}

// enRedondo pesa por la distancia de verdad, y no por la de cada eje: una diagonal sale igual de
// nítida que una vertical, y cuesta más.
func enRedondo(parar parada, m, dst *image.NRGBA, n nucleo) {
	w, h, ow, oh := dst.Rect.Dx(), dst.Rect.Dy(), m.Rect.Dx(), m.Rect.Dy()
	kx, ky := float64(ow)/float64(w), float64(oh)/float64(h)
	ax, ay := max(1, kx), max(1, ky)
	// El peso, por el cuadrado de la distancia: así no hay que hacer ninguna raíz.
	const pasos = 4096
	tabla := make([]float32, pasos+1)
	for i := range tabla {
		tabla[i] = float32(n.peso(math.Sqrt(float64(i)/pasos) * n.alcanz))
	}
	porFilas(h, func(y int) {
		if parar() != nil {
			return
		}
		cy := (float64(y) + 0.5) * ky
		y0, y1 := int(math.Floor(cy-n.alcanz*ay)), int(math.Ceil(cy+n.alcanz*ay))
		for x := range w {
			cx := (float64(x) + 0.5) * kx
			x0, x1 := int(math.Floor(cx-n.alcanz*ax)), int(math.Ceil(cx+n.alcanz*ax))
			var c gota
			var total float32
			for v := y0; v < y1; v++ {
				dy := (float64(v) + 0.5 - cy) / ay
				fila := m.Pix[m.PixOffset(0, min(oh-1, max(0, v))):]
				for u := x0; u < x1; u++ {
					dx := (float64(u) + 0.5 - cx) / ax
					d := (dx*dx + dy*dy) / (n.alcanz * n.alcanz)
					if d >= 1 {
						continue
					}
					peso := tabla[int(d*pasos)]
					total += peso
					este := gotaDe(fila[4*min(ow-1, max(0, u)):])
					for j := range c {
						c[j] += este[j] * peso
					}
				}
			}
			for j := range c {
				c[j] /= total
			}
			c.poner(dst.Pix[dst.PixOffset(x, y):][:4])
		}
	})
}

// # Agrandar un dibujo hecho a píxeles
//
// Un dibujo pequeño, agrandado como una foto, sale borroso, y al vecino, a escalones. Estos dos
// miran por dónde va el borde alrededor de cada píxel: uno lo corta en diagonal y lo suaviza, y el
// otro solo elige entre los colores que ya había.

// enCuadros agranda n veces: `uno` pinta los n×n en los que se convierte cada píxel.
func enCuadros(m *image.NRGBA, n int, uno func(cerca func(dx, dy int) []uint8, pon func(x, y int) []uint8)) *image.NRGBA {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, n*w, n*h))
	porFilas(h, func(y int) {
		for x := range w {
			uno(func(dx, dy int) []uint8 {
				return m.Pix[m.PixOffset(min(w-1, max(0, x+dx)), min(h-1, max(0, y+dy))):][:4:4]
			}, func(i, j int) []uint8 {
				return dst.Pix[dst.PixOffset(n*x+i, n*y+j):][:4:4]
			})
		}
	})
	return dst
}

// agrandarDibujo lo hace dos, tres o cuatro veces mayor.
func agrandarDibujo(m *image.NRGBA, n, modo int) *image.NRGBA {
	switch {
	case modo == domain.RemuestreoXBR:
		return conXBR(m, n)
	case n == 4:
		return conEPX(conEPX(m, 2), 2)
	}
	return conEPX(m, n)
}

func igualesPix(a, b []uint8) bool {
	return a[3] == b[3] && (a[3] == 0 || a[0] == b[0] && a[1] == b[1] && a[2] == b[2])
}

// conEPX es la regla de Scale2x y Scale3x: una esquina se queda con el color de sus dos vecinos si
// son iguales y los de enfrente no.
func conEPX(m *image.NRGBA, n int) *image.NRGBA {
	return enCuadros(m, n, func(cerca func(dx, dy int) []uint8, pon func(x, y int) []uint8) {
		e := cerca(0, 0)
		for i := range n * n {
			copy(pon(i%n, i/n), e)
		}
		arriba, abajo, izda, dcha := cerca(0, -1), cerca(0, 1), cerca(-1, 0), cerca(1, 0)
		if igualesPix(arriba, abajo) || igualesPix(izda, dcha) {
			return
		}
		u := n - 1
		esquinas := [4]struct {
			a, b []uint8
			x, y int
		}{{izda, arriba, 0, 0}, {arriba, dcha, u, 0}, {dcha, abajo, u, u}, {abajo, izda, 0, u}}
		var corta [4]bool
		for i, k := range esquinas {
			if corta[i] = igualesPix(k.a, k.b); corta[i] {
				copy(pon(k.x, k.y), k.a)
			}
		}
		if n != 3 {
			return
		}
		// Los de en medio de cada lado: si una de sus dos esquinas se corta y el color sigue por allí.
		lados := [4]struct {
			una, otra int
			de        []uint8
			// lo que hay en la diagonal de la otra esquina: si es como el centro, la raya acaba ahí.
			dx1, dy1, dx2, dy2 int
			x, y               int
		}{
			{0, 1, arriba, 1, -1, -1, -1, 1, 0},
			{1, 2, dcha, 1, 1, 1, -1, 2, 1},
			{2, 3, abajo, -1, 1, 1, 1, 1, 2},
			{3, 0, izda, -1, -1, -1, 1, 0, 1},
		}
		for _, l := range lados {
			if corta[l.una] && !igualesPix(e, cerca(l.dx1, l.dy1)) || corta[l.otra] && !igualesPix(e, cerca(l.dx2, l.dy2)) {
				copy(pon(l.x, l.y), l.de)
			}
		}
	})
}

// cortesDe es cuánto ocupa de cada uno de los n×n trozos lo que hay al otro lado de un borde que
// corta la esquina de abajo a la derecha: en diagonal, tumbado, de pie, y de las dos maneras.
func cortesDe(n int) (v [4][]float32) {
	const fino = 16
	for k := range v {
		v[k] = make([]float32, n*n)
		for i := range n * n * fino * fino {
			px, py := i%(n*fino), i/(n*fino)
			x, y := (float64(px)+0.5)/float64(n*fino), (float64(py)+0.5)/float64(n*fino)
			tumbado, dePie := y > 1-x/2, x > 1-y/2
			if [4]bool{x+y > 1.5, tumbado, dePie, tumbado || dePie}[k] {
				v[k][py/fino*n+px/fino] += 1.0 / (fino * fino)
			}
		}
	}
	return v
}

// conXBR mira en cada esquina si el borde la cruza en diagonal, comparando lo que cambia a lo largo
// de una diagonal y de la otra, y la corta por donde pasa. Es la idea de xBR, de Hyllian.
func conXBR(m *image.NRGBA, n int) *image.NRGBA {
	cortes := cortesDe(n)
	return enCuadros(m, n, func(cerca func(dx, dy int) []uint8, pon func(x, y int) []uint8) {
		e := cerca(0, 0)
		var trozos [16]gota
		cuadro := trozos[:n*n]
		for i := range cuadro {
			cuadro[i] = gotaDe(e)
		}
		cambia := false
		for vuelta := range 4 {
			// La esquina de abajo a la derecha, girada.
			sen, cos := [4]int{0, 1, 0, -1}[vuelta], [4]int{1, 0, -1, 0}[vuelta]
			en := func(dx, dy int) []uint8 { return cerca(dx*cos-dy*sen, dx*sen+dy*cos) }
			corte, color := esquinaXBR(en)
			if corte < 0 {
				continue
			}
			cambia = true
			for i, tapa := range cortes[corte] {
				if tapa == 0 {
					continue
				}
				x, y := i%n, i/n
				for range vuelta {
					x, y = n-1-y, x
				}
				cuadro[y*n+x] = cuadro[y*n+x].hacia(gotaDe(color), tapa)
			}
		}
		for i, c := range cuadro {
			if q := pon(i%n, i/n); cambia {
				c.poner(q)
			} else {
				copy(q, e)
			}
		}
	})
}

// lejania es lo distintos que son dos colores, pesando más su luz.
func lejania(a, b []uint8) float64 {
	if a[3] == 0 && b[3] == 0 {
		return 0
	}
	r, g, z := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2])
	luz := 0.299*r + 0.587*g + 0.114*z
	return math.Abs(luz) + (math.Abs(0.5*(z-luz)/0.886)*7+math.Abs(0.5*(r-luz)/0.701)*6)/48 + math.Abs(float64(a[3])-float64(b[3]))
}

// esquinaXBR dice cómo se corta la esquina de abajo a la derecha de un píxel, y con qué color; -1 si
// no se corta.
func esquinaXBR(en func(dx, dy int) []uint8) (int, []uint8) {
	e, f, h := en(0, 0), en(1, 0), en(0, 1)
	if igualesPix(e, f) || igualesPix(e, h) {
		return -1, nil
	}
	b, c, d, g, i := en(0, -1), en(1, -1), en(-1, 0), en(-1, 1), en(1, 1)
	f4, i4, h5, i5 := en(2, 0), en(2, 1), en(0, 2), en(1, 2)
	cruza := lejania(e, c) + lejania(e, g) + lejania(i, h5) + lejania(i, f4) + 4*lejania(h, f)
	sigue := lejania(h, d) + lejania(h, i5) + lejania(f, i4) + lejania(f, b) + 4*lejania(e, i)
	if cruza >= sigue {
		return -1, nil
	}
	color := f
	if lejania(e, f) > lejania(e, h) {
		color = h
	}
	const casi = 15
	igual := func(a, b []uint8) bool { return lejania(a, b) < casi }
	if (igual(f, b) || igual(h, d)) && (!igual(e, i) || igual(f, i4) || igual(h, i5)) && !igual(e, g) && !igual(e, c) {
		return 0, color
	}
	tumbado := 2*lejania(f, g) <= lejania(h, c) && !igualesPix(e, g) && !igualesPix(d, g)
	dePie := lejania(f, g) >= 2*lejania(h, c) && !igualesPix(e, c) && !igualesPix(b, c)
	switch {
	case tumbado && dePie:
		return 3, color
	case tumbado:
		return 1, color
	case dePie:
		return 2, color
	}
	return 0, color
}
