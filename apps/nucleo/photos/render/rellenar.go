// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"crypto/sha256"
	"encoding/binary"
	"image"
	"math"
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Rellenar según lo de alrededor, como la síntesis de Wexler, Shechtman e Irani («Space-Time
// Completion of Video») con la búsqueda de Barnes et al. («PatchMatch»): cada trocito del hueco se
// parece a alguno de fuera, y todos a la vez.
//
// Se resuelve en una rejilla cuyo tamaño se mide en partes de la foto, y no en píxeles, así que la
// previa y el original eligen lo mismo. Lo que sale es DE DÓNDE viene cada casilla; los píxeles se
// copian después de la foto de verdad, con todo su detalle.

const (
	// ladoDeRejilla son las casillas que caben, como mucho, en el lado largo de la foto: menos de las
	// que tiene una previa.
	ladoDeRejilla = 1400
	// maxHueco, las de un hueco, al cuadrado, y maxVentana, las del lado largo de lo que se mira a su
	// alrededor. Cuesta el hueco: el de un cable es largo y ocupa poco, y basto dejaría su rastro.
	maxHueco, maxVentana = 112, 800
	// medioParche: los trocitos que se comparan son de 7×7.
	medioParche = 3
	// porCasilla son los números que se comparan: el color, y cuánto cambia la luz a lo ancho y a lo alto. Sin los
	// dos últimos, en pequeño una pared lisa y una de ladrillo son la misma, y gana siempre la lisa.
	porCasilla  = 5
	pesoTextura = 6
)

// unPoco es lo que se quita, como mucho, de una casilla con la que se cuenta.
const unPoco = 0.25

type punto5 = [porCasilla]float32

func (z *taller) rellenar(p domain.Paso) {
	m, hay := z.manchaDe(p.Mascara)
	if !hay {
		return
	}
	v := ventanaDe(z.img, m, z.largo)
	r := v.rejillaDe(z.img, m)
	de := resueltas.de(r, uint32(p.Params["semilla"]), z.q.parar)
	if de == nil {
		return
	}
	v.copiar(z.img, m, de, opacidadDe(p))
}

// ventana es lo que se mira para rellenar un hueco, y a qué tamaño. Se mide en la foto: contando
// píxeles, la de la previa y la del original no caerían en el mismo sitio.
type ventana struct {
	tramo
	// paso son los píxeles de la imagen que hay en cada casilla.
	paso   float64
	nx, ny int
}

func ventanaDe(img *image.NRGBA, m mancha, largo float64) ventana {
	sitio := m.sitio.en(img.Rect)
	lado := max(sitio.x1-sitio.x0, sitio.y1-sitio.y0)
	lejos := max(0.8*lado, 0.05*largo)
	v := ventana{tramo: tramo{sitio.x0 - lejos, sitio.y0 - lejos, sitio.x1 + lejos, sitio.y1 + lejos}.en(img.Rect)}
	ancho, alto := v.x1-v.x0, v.y1-v.y0
	v.paso = max(1, largo/ladoDeRejilla, math.Sqrt(m.lleno*sitio.area())/maxHueco, max(ancho, alto)/maxVentana)
	v.nx, v.ny = max(1, int(math.Ceil(ancho/v.paso-1e-6))), max(1, int(math.Ceil(alto/v.paso-1e-6)))
	return v
}

// agujero es una foto pequeña con un hueco.
type agujero struct {
	nx, ny int
	c      []punto5
	hueco  []bool
}

func nuevoAgujero(nx, ny int) *agujero {
	return &agujero{nx: nx, ny: ny, c: make([]punto5, nx*ny), hueco: make([]bool, nx*ny)}
}

// rejillaDe reduce la ventana. Una casilla de la que se quita más que un poco es hueco entera; la
// otra se va a ver casi como está, y por eso se sigue desde ella.
func (v ventana) rejillaDe(img *image.NRGBA, m mancha) *agujero {
	r := nuevoAgujero(v.nx, v.ny)
	columnas, filas := repartoDe(v.nx, v.x0, v.paso, img.Rect.Max.X), repartoDe(v.ny, v.y0, v.paso, img.Rect.Max.Y)
	porFilas(v.ny, func(j int) {
		for i := range v.nx {
			var suma [3]float64
			n, dentro := 0.0, 0.0
			for _, f := range filas[j] {
				for _, c := range columnas[i] {
					p, w := img.Pix[img.PixOffset(c.en, f.en):], c.peso*f.peso
					if a := m.en(c.en, f.en); p[3] == 0 {
						dentro += w
					} else {
						dentro += a * w
					}
					for q := range suma {
						suma[q] += w * float64(p[q])
					}
					n += w
				}
			}
			k := j*v.nx + i
			for q := range suma {
				// A medio nivel: lo que cambie al reducir de otra manera no cambia lo que se elige.
				r.c[k][q] = float32(math.Floor(2*suma[q]/max(n, 1e-9)+0.5) / 2)
			}
			r.hueco[k] = dentro > unPoco*n || n == 0
		}
	})
	r.texturar()
	return r
}

// porcion es un píxel de los que caen en una casilla, y cuánto de él.
type porcion struct {
	en   int
	peso float64
}

// repartoDe reparte los píxeles de un lado entre las casillas: el que cae entre dos, un poco a cada
// una. Si fuera entero a una, en la previa y en el original no saldría el mismo color.
func repartoDe(n int, desde, paso float64, hasta int) [][]porcion {
	s := make([][]porcion, n)
	for i := range s {
		a, b := desde+float64(i)*paso, desde+float64(i+1)*paso
		for x := int(a); float64(x) < b-1e-9 && x < hasta; x++ {
			s[i] = append(s[i], porcion{x, min(b, float64(x+1)) - max(a, float64(x))})
		}
	}
	return s
}

// texturar pone en cada casilla lo que cambia la luz a su alrededor, sin contar lo del hueco.
func (r *agujero) texturar() {
	luz := func(k int) float32 { return 0.2126*r.c[k][0] + 0.7152*r.c[k][1] + 0.0722*r.c[k][2] }
	cambia := make([][3]float32, len(r.c)) // a lo ancho, a lo alto, y si se sabe
	for k := range r.c {
		i, j := k%r.nx, k/r.nx
		if i+1 < r.nx && j+1 < r.ny && !r.hueco[k] && !r.hueco[k+1] && !r.hueco[k+r.nx] {
			cambia[k] = [3]float32{float32(math.Abs(float64(luz(k+1) - luz(k)))), float32(math.Abs(float64(luz(k+r.nx) - luz(k)))), 1}
		}
	}
	const lejos = 3
	porFilas(r.ny, func(j int) {
		for i := range r.nx {
			var s [3]float32
			for y := max(0, j-lejos); y <= min(r.ny-1, j+lejos); y++ {
				for x := max(0, i-lejos); x <= min(r.nx-1, i+lejos); x++ {
					for q, v := range cambia[y*r.nx+x] {
						s[q] += v
					}
				}
			}
			if s[2] > 0 {
				r.c[j*r.nx+i][3], r.c[j*r.nx+i][4] = pesoTextura*s[0]/s[2], pesoTextura*s[1]/s[2]
			}
		}
	})
}

// solucion dice de qué casilla sale cada una del hueco, y lo que le falta a su color.
type solucion struct {
	nx, ny int
	de     []int32 // la casilla, o -1 si no es del hueco
	falta  [][3]float32
}

// copiar rellena el hueco con los píxeles de la imagen que dice la solución. Entre casilla y
// casilla se funden: si las dos salen del mismo sitio, son la misma copia.
func (v ventana) copiar(img *image.NRGBA, m mancha, s *solucion, op float64) {
	caja := m.Rect
	// Lo que se copia está siempre fuera del hueco, que es lo único que se cambia: no hace falta
	// copia de la imagen más que del borde de la mancha.
	src := image.NewNRGBA(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		copy(src.Pix[src.PixOffset(caja.Min.X, y):][:4*caja.Dx()], img.Pix[img.PixOffset(caja.Min.X, y):])
	}
	hasta := img.Rect.Max
	leer := lectura(func(x, y int) []uint8 {
		x, y = min(hasta.X-1, max(0, x)), min(hasta.Y-1, max(0, y))
		if (image.Point{X: x, Y: y}).In(caja) {
			return src.Pix[src.PixOffset(x, y):]
		}
		return img.Pix[img.PixOffset(x, y):]
	})
	porFilas(caja.Dy(), func(fila int) {
		y := caja.Min.Y + fila
		for x := caja.Min.X; x < caja.Max.X; x++ {
			a := m.en(x, y) * op
			if a <= 0 {
				continue
			}
			c, hay := v.color(s, leer, x, y)
			if !hay {
				continue
			}
			o := img.PixOffset(x, y)
			for k := range 3 {
				era := float64(img.Pix[o+k])
				img.Pix[o+k] = uint8(math.Floor(era + (min(255, max(0, c[k]))-era)*a + 0.5))
			}
		}
	})
}

// color es el de un píxel del hueco: el que le dan las casillas de alrededor, cada una con el suyo.
func (v ventana) color(s *solucion, leer lectura, x, y int) (c rgb, hay bool) {
	gx, gy := (float64(x)+0.5-v.x0)/v.paso-0.5, (float64(y)+0.5-v.y0)/v.paso-0.5
	i0, j0 := int(math.Floor(gx)), int(math.Floor(gy))
	fx, fy := suave(gx-float64(i0)), suave(gy-float64(j0))
	total := 0.0
	for e := range 4 {
		i, j := i0+e%2, j0+e/2
		w := (1 - fx + float64(e%2)*(2*fx-1)) * (1 - fy + float64(e/2)*(2*fy-1))
		if w <= 0 || i < 0 || j < 0 || i >= s.nx || j >= s.ny {
			continue
		}
		k := j*s.nx + i
		if s.de[k] < 0 {
			continue
		}
		di, dj := int(s.de[k])%s.nx-i, int(s.de[k])/s.nx-j
		// Al píxel: copiar entre píxeles desenfocaría.
		p := leer(x+int(math.Floor(float64(di)*v.paso+0.5)), y+int(math.Floor(float64(dj)*v.paso+0.5)))
		for q := range c {
			c[q] += w * (float64(p[q]) + float64(s.falta[k][q]))
		}
		total += w
	}
	if total <= 0 {
		return c, false
	}
	escalar(&c, 1/total)
	return c, true
}

// memoria guarda las últimas soluciones: resolver un hueco cuesta medio segundo, y la receta se
// pinta otra vez con cada paso que se le añade.
type memoria struct {
	mu     sync.Mutex
	son    map[[32]byte]*solucion
	orden  [][32]byte
	cuanto int
}

var resueltas = memoria{son: map[[32]byte]*solucion{}, cuanto: 24}

func (m *memoria) de(r *agujero, semilla uint32, parar parada) *solucion {
	clave := r.clave(semilla)
	m.mu.Lock()
	s := m.son[clave]
	m.mu.Unlock()
	if s != nil {
		return s
	}
	if s = r.resolver(semilla, parar); s == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.son[clave] == nil {
		if len(m.orden) >= m.cuanto {
			delete(m.son, m.orden[0])
			m.orden = m.orden[1:]
		}
		m.son[clave], m.orden = s, append(m.orden, clave)
	}
	return s
}

func (r *agujero) clave(semilla uint32) [32]byte {
	b := make([]byte, 0, 12+len(r.c)*7)
	for _, n := range []uint32{uint32(r.nx), uint32(r.ny), semilla} { //nolint:gosec // cientos
		b = binary.LittleEndian.AppendUint32(b, n)
	}
	for k, c := range r.c {
		if r.hueco[k] {
			b = append(b, 1)
			continue
		}
		b = append(b, 0)
		for _, v := range c[:3] {
			b = binary.LittleEndian.AppendUint16(b, uint16(2*v))
		}
	}
	return sha256.Sum256(b)
}

// mitad es la rejilla a la mitad: una casilla es hueco si lo son las cuatro suyas.
func (r *agujero) mitad() *agujero {
	m := nuevoAgujero((r.nx+1)/2, (r.ny+1)/2)
	for k := range m.c {
		n := float32(0)
		for e := range 4 {
			i, j := 2*(k%m.nx)+e%2, 2*(k/m.nx)+e/2
			if i >= r.nx || j >= r.ny || r.hueco[j*r.nx+i] {
				continue
			}
			for q, v := range r.c[j*r.nx+i] {
				m.c[k][q] += v
			}
			n++
		}
		if m.hueco[k] = n == 0; !m.hueco[k] {
			for q := range m.c[k] {
				m.c[k][q] /= n
			}
		}
	}
	return m
}

// resolver va de lo grande a lo pequeño: en cada tamaño parte de lo que dio el anterior.
func (r *agujero) resolver(semilla uint32, parar parada) *solucion {
	pisos := []*agujero{r}
	for {
		u := pisos[len(pisos)-1]
		if min(u.nx, u.ny) < minPiso || u.hondo() <= medioParche {
			break
		}
		pisos = append(pisos, u.mitad())
	}
	// Arriba del todo el hueco es fino: se rellena de fuera adentro, y de ahí baja.
	var c *cosido
	for n := len(pisos) - 1; n >= 0; n-- {
		c = cosidoDe(pisos[n], c, azar.Semilla(semilla, n))
		for v := range min(10, 4+2*n) {
			if parar() != nil {
				return nil
			}
			c.buscar(v)
			c.votar()
		}
	}
	return c.solucion()
}

// minPiso es el lado del piso más pequeño: con menos no hay de dónde elegir.
const minPiso = 40

// maxCandidatos son los trocitos que se prueban para el primer color de cada casilla.
const maxCandidatos = 1024

// hondo es lo lejos que queda del borde la casilla del hueco que más lejos está, hasta diez.
func (r *agujero) hondo() int { return int(slices.Max(r.honduras(10))) }

// honduras son las casillas que hay hasta salir del hueco, por el camino más corto.
func (r *agujero) honduras(tope int) []uint8 {
	h := make([]uint8, len(r.c))
	var orilla []int
	for k, hueco := range r.hueco {
		if hueco {
			h[k] = uint8(tope) //nolint:gosec // cabe
		} else {
			orilla = append(orilla, k)
		}
	}
	for d := 1; d < tope && len(orilla) > 0; d++ {
		var otra []int
		for _, k := range orilla {
			for e := range 9 {
				i, j := k%r.nx+e%3-1, k/r.nx+e/3-1
				if i < 0 || j < 0 || i >= r.nx || j >= r.ny {
					continue
				}
				if u := j*r.nx + i; int(h[u]) > d {
					h[u] = uint8(d) //nolint:gosec // cabe
					otra = append(otra, u)
				}
			}
		}
		orilla = otra
	}
	return h
}

// cosido es un piso a medio resolver.
type cosido struct {
	*agujero
	// valen son los centros de los trocitos que se pueden copiar: los que están enteros fuera.
	valen []bool
	todos []int32
	// faltan son las casillas cuyos trocitos tocan el hueco, y cerca, a cuál se parece cada uno.
	faltan []int32
	cerca  []int32
	cuesta []float32
	// fia es cuánto se fía uno de cada casilla: de lo que está lejos del borde, menos.
	fia     []float32
	semilla uint32
}

func cosidoDe(r *agujero, arriba *cosido, semilla uint32) *cosido {
	c := &cosido{agujero: r, semilla: semilla}
	c.valen, c.cerca, c.cuesta = make([]bool, len(r.c)), make([]int32, len(r.c)), make([]float32, len(r.c))
	toca := r.engordado()
	for k := range r.c {
		i, j := k%r.nx, k/r.nx
		entero := i >= medioParche && j >= medioParche && i < r.nx-medioParche && j < r.ny-medioParche
		c.valen[k] = entero && !toca[k]
		if c.valen[k] {
			c.todos = append(c.todos, int32(k)) //nolint:gosec // ni medio millón
		}
		if toca[k] {
			c.faltan = append(c.faltan, int32(k)) //nolint:gosec // ni medio millón
		}
		c.cerca[k] = -1
	}
	c.fia = make([]float32, len(r.c))
	for k, h := range r.honduras(40) {
		c.fia[k] = float32(math.Pow(1.3, -float64(h)))
	}
	if arriba == nil {
		c.pelar()
	} else {
		c.bajar(arriba)
	}
	return c
}

// engordado son las casillas cuyo trocito toca el hueco.
func (r *agujero) engordado() []bool {
	pasar := func(v []bool, n, salto, lineas, entre int) []bool {
		s := make([]bool, len(v))
		for l := range lineas {
			for i := range n {
				for d := max(0, i-medioParche); d <= min(n-1, i+medioParche) && !s[l*entre+i*salto]; d++ {
					s[l*entre+i*salto] = v[l*entre+d*salto]
				}
			}
		}
		return s
	}
	return pasar(pasar(r.hueco, r.nx, 1, r.ny, r.nx), r.ny, r.nx, r.nx, 1)
}

// pelar da un primer color al piso de arriba, de fuera adentro: a cada casilla del borde, el del
// trocito que más se parece en lo que ya se sabe.
func (c *cosido) pelar() {
	if len(c.todos) == 0 {
		return
	}
	saben := make([]bool, len(c.hueco))
	// Un hueco fino —un cable— no tiene piso de arriba, y aquí llega con la foto entera para elegir:
	// con uno de cada tantos basta, que luego se busca mejor.
	salto := (len(c.todos) + maxCandidatos - 1) / maxCandidatos
	quedan := 0
	for k, h := range c.hueco {
		if saben[k] = !h; h {
			quedan++
		}
	}
	for quedan > 0 {
		var piel []int
		for k, si := range saben {
			i, j := k%c.nx, k/c.nx
			if !si && (i > 0 && saben[k-1] || i+1 < c.nx && saben[k+1] || j > 0 && saben[k-c.nx] || j+1 < c.ny && saben[k+c.nx]) {
				piel = append(piel, k)
			}
		}
		if len(piel) == 0 {
			return
		}
		repartir(len(piel), 1, func(n int) {
			k, mejor, tope := piel[n], c.todos[0], float32(math.MaxFloat32)
			for e := k % salto; e < len(c.todos); e += salto {
				de := c.todos[e]
				if d := c.enLoSabido(k, int(de), saben, tope); d < tope {
					mejor, tope = de, d
				}
			}
			c.cerca[k] = mejor
		})
		for _, k := range piel {
			c.c[k], saben[k] = c.c[c.cerca[k]], true
		}
		quedan -= len(piel)
	}
}

// enLoSabido es la distancia entre dos trocitos mirando solo lo que ya tiene color.
func (c *cosido) enLoSabido(k, de int, saben []bool, tope float32) (s float32) {
	i, j := k%c.nx, k/c.nx
	for v := -medioParche; v <= medioParche; v++ {
		for u := max(-medioParche, -i); u <= min(medioParche, c.nx-1-i); u++ {
			if j+v < 0 || j+v >= c.ny || !saben[k+v*c.nx+u] {
				continue
			}
			a, b := &c.c[k+v*c.nx+u], &c.c[de+v*c.nx+u]
			for q := range a {
				s += (a[q] - b[q]) * (a[q] - b[q])
			}
		}
		if s >= tope {
			return s
		}
	}
	return s
}

// bajar parte de lo que dio el piso de arriba: su color, y el mismo sitio de donde salía.
func (c *cosido) bajar(a *cosido) {
	for k, h := range c.hueco {
		i, j := k%c.nx, k/c.nx
		u := min(j/2, a.ny-1)*a.nx + min(i/2, a.nx-1)
		if h {
			c.c[k] = a.entre(float64(i)/2-0.25, float64(j)/2-0.25)
		}
		if de := a.cerca[u]; de >= 0 {
			x, y := 2*(int(de)%a.nx)+i%2, 2*(int(de)/a.nx)+j%2
			if x < c.nx && y < c.ny && c.valen[y*c.nx+x] {
				c.cerca[k] = int32(y*c.nx + x) //nolint:gosec // ni medio millón
			}
		}
	}
}

func (r *agujero) entre(x, y float64) (s punto5) {
	x, y = min(max(x, 0), float64(r.nx-1)), min(max(y, 0), float64(r.ny-1))
	i, j := int(x), int(y)
	fx, fy := float32(x-float64(i)), float32(y-float64(j))
	d, b := min(1, r.nx-1-i), r.nx*min(1, r.ny-1-j)
	k := j*r.nx + i
	for q := range s {
		arriba := r.c[k][q] + (r.c[k+d][q]-r.c[k][q])*fx
		abajo := r.c[k+b][q] + (r.c[k+b+d][q]-r.c[k+b][q])*fx
		s[q] = arriba + (abajo-arriba)*fy
	}
	return s
}

// distancia es lo distintos que son dos trocitos; en cuanto pasa de `tope` da igual cuánto.
func (c *cosido) distancia(k, de int32, tope float32) float32 {
	i, j := int(k)%c.nx, int(k)/c.nx
	x, y := int(de)%c.nx, int(de)/c.nx
	var s float32
	for v := -medioParche; v <= medioParche; v++ {
		if j+v < 0 || j+v >= c.ny {
			continue
		}
		a0, a1 := max(0, i-medioParche), min(c.nx-1, i+medioParche)
		aqui := c.c[(j+v)*c.nx+a0 : (j+v)*c.nx+a1+1]
		alli := c.c[(y+v)*c.nx+x+a0-i:][:len(aqui)]
		for n := range aqui {
			a, b := &aqui[n], &alli[n]
			d0, d1, d2, d3, d4 := a[0]-b[0], a[1]-b[1], a[2]-b[2], a[3]-b[3], a[4]-b[4]
			s += d0*d0 + d1*d1 + d2*d2 + d3*d3 + d4*d4
		}
		if s >= tope {
			return s
		}
	}
	return s
}

// buscar mejora de dónde sale cada trocito: probando lo de los de al lado, y al azar cada vez más
// cerca.
func (c *cosido) buscar(vuelta int) {
	if len(c.todos) == 0 {
		return
	}
	for n, k := range c.faltan {
		if c.cerca[k] < 0 {
			c.cerca[k] = c.todos[min(len(c.todos)-1, int(azar.En(n, vuelta, c.semilla)*float64(len(c.todos))))]
		}
		c.cuesta[k] = c.distancia(k, c.cerca[k], math.MaxFloat32)
	}
	const pasadas = 4
	for q := range pasadas {
		sentido := 1 - 2*(q%2)
		for n := range c.faltan {
			if sentido < 0 {
				n = len(c.faltan) - 1 - n
			}
			c.mejorar(c.faltan[n], -sentido, azar.Semilla(c.semilla, vuelta*pasadas+q))
		}
	}
}

func (c *cosido) mejorar(k int32, vecino int, semilla uint32) {
	i, j := int(k)%c.nx, int(k)/c.nx
	probar := func(x, y int) {
		if x < 0 || y < 0 || x >= c.nx || y >= c.ny || !c.valen[y*c.nx+x] {
			return
		}
		de := int32(y*c.nx + x) //nolint:gosec // ni medio millón
		if de == c.cerca[k] {
			return
		}
		if d := c.distancia(k, de, c.cuesta[k]); d < c.cuesta[k] {
			c.cerca[k], c.cuesta[k] = de, d
		}
	}
	if a := i + vecino; a >= 0 && a < c.nx {
		if de := int(c.cerca[int(k)+vecino]); de >= 0 {
			probar(de%c.nx-vecino, de/c.nx)
		}
	}
	if a := j + vecino; a >= 0 && a < c.ny {
		if de := int(c.cerca[int(k)+vecino*c.nx]); de >= 0 {
			probar(de%c.nx, de/c.nx-vecino)
		}
	}
	for n, r := 0, float64(max(c.nx, c.ny)); r >= 1; n, r = n+1, r/2 {
		x, y := int(c.cerca[k])%c.nx, int(c.cerca[k])/c.nx
		probar(x+int(math.Round(r*(2*azar.En(int(k), 2*n, semilla)-1))), y+int(math.Round(r*(2*azar.En(int(k), 2*n+1, semilla)-1))))
	}
}

// votar da a cada casilla del hueco el color que le ponen los trocitos que la tapan. Cuenta más el
// que más se parece a lo que hay, y el que está más cerca del borde.
func (c *cosido) votar() {
	if len(c.todos) == 0 {
		return
	}
	suma := make([][porCasilla + 1]float32, len(c.c))
	sigma := c.lejosDeOficio()
	for _, k := range c.faltan {
		i, j := int(k)%c.nx, int(k)/c.nx
		de := int(c.cerca[k])
		peso := c.fia[k] * float32(math.Exp(-float64(c.cuesta[k]/sigma)))
		for v := max(-medioParche, -j); v <= min(medioParche, c.ny-1-j); v++ {
			for u := max(-medioParche, -i); u <= min(medioParche, c.nx-1-i); u++ {
				a := int(k) + v*c.nx + u
				if !c.hueco[a] {
					continue
				}
				s, p := &suma[a], &c.c[de+v*c.nx+u]
				for q, w := range p {
					s[q] += peso * w
				}
				s[porCasilla] += peso
			}
		}
	}
	for k, s := range suma {
		if s[porCasilla] > 0 {
			for q := range c.c[k] {
				c.c[k][q] = s[q] / s[porCasilla]
			}
		}
	}
}

// lejosDeOficio es el doble de lo que se diferencian tres de cada cuatro trocitos de los suyos.
func (c *cosido) lejosDeOficio() float32 {
	d := make([]float32, len(c.faltan))
	for n, k := range c.faltan {
		d[n] = c.cuesta[k]
	}
	slices.Sort(d)
	return max(2*d[len(d)*3/4], 1)
}

// solucion es de dónde sale cada casilla del hueco, y lo que hay que sumarle a su color para que no
// se note dónde se junta con las de al lado.
func (c *cosido) solucion() *solucion {
	s := &solucion{nx: c.nx, ny: c.ny, de: make([]int32, len(c.c)), falta: make([][3]float32, len(c.c))}
	for k, h := range c.hueco {
		s.de[k] = -1
		if h {
			s.de[k] = c.cerca[k]
		}
	}
	c.igualar(s)
	return s
}

// union es lo que tienen que diferenciarse dos casillas vecinas en lo que se les suma, y cuánto
// importa. Con la de fuera, que ya tiene su color, lo que se le suma a la de dentro.
type union struct {
	con   int32
	peso  float32
	salto [3]float32
}

// igualar reparte por dentro los saltos de luz que hay entre un trozo copiado y otro, y entre ellos y
// lo de fuera: un cielo copiado de dos sitios sale seguido (Pérez, Gangnet y Blake, «Poisson Image
// Editing»). Un salto grande es un borde de verdad, y se queda.
func (c *cosido) igualar(s *solucion) {
	var uniones [][]union
	var dentro []int32
	for k, de := range s.de {
		if de >= 0 {
			uniones, dentro = append(uniones, c.unidas(s, k)), append(dentro, int32(k)) //nolint:gosec // ni medio millón
		}
	}
	for range 240 {
		for n, k := range dentro {
			var suma [3]float32
			total := float32(1e-4)
			for _, u := range uniones[n] {
				for q := range suma {
					v := u.salto[q]
					if u.con >= 0 {
						v += s.falta[u.con][q]
					}
					suma[q] += u.peso * v
				}
				total += u.peso
			}
			for q := range suma {
				s.falta[k][q] += 1.85 * (suma[q]/total - s.falta[k][q])
			}
		}
	}
}

// unidas son las uniones de una casilla del hueco con las cuatro de al lado.
func (c *cosido) unidas(s *solucion, k int) (suyas []union) {
	de := int(s.de[k])
	for e, d := range [4]int{-1, 1, -c.nx, c.nx} {
		if i := k % c.nx; e == 0 && i == 0 || e == 1 && i == c.nx-1 || k+d < 0 || k+d >= len(c.c) {
			continue
		}
		l, u := k+d, union{con: -1}
		switch {
		case !c.hueco[l]:
			for q := range u.salto {
				u.salto[q] = c.c[l][q] - c.c[de+d][q]
			}
		case s.de[l] >= 0:
			u.con = int32(l) //nolint:gosec // ni medio millón
			otra := int(s.de[l])
			for q := range u.salto {
				u.salto[q] = (c.c[otra][q] - c.c[de+d][q] + c.c[otra-d][q] - c.c[de][q]) / 2
			}
		default:
			continue
		}
		lejos := (u.salto[0]*u.salto[0] + u.salto[1]*u.salto[1] + u.salto[2]*u.salto[2]) / (16 * 16)
		u.peso = 1 / (1 + lejos*lejos)
		suyas = append(suyas, u)
	}
	return suyas
}
