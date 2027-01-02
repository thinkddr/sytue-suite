// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// ladoCampo son las casillas del lado largo de la foto en las que se apunta cuánto se ha
// movido cada sitio al licuar: el mismo campo para la previa y para el original.
const ladoCampo = 200

// maxLadoDelCampo es el de uno que cubre también un lienzo más grande que la foto.
const maxLadoDelCampo = 1200

// campo dice de dónde sale lo que hay en cada nudo de una rejilla, como un desplazamiento
// medido en el lado largo de la foto. La misma cuenta que `editor/licuar.ts`.
type campo struct {
	nx, ny int
	ow, oh int     // la foto de partida
	lado   float64 // las casillas que ocupa su lado largo
	x0, y0 float64 // y en cuál empieza
	d      [][2]float64
	antes  [][2]float64 // para leer mientras se escribe
	// hielo es lo que no se mueve en cada nudo, de 0 a 1; nil si no se ha congelado nada.
	hielo []float64
	// toca son los nudos que ha movido algún toque.
	toca image.Rectangle
}

func campoDe(w, h int, lejos tramo) *campo {
	largo := float64(max(w, h))
	kx, ky := float64(w)/largo, float64(h)/largo
	c := &campo{ow: w, oh: h, lado: ladoCampo}
	if lejos != laFoto {
		c.lado *= min(1, maxLadoDelCampo/(ladoCampo*max((lejos.x1-lejos.x0)*kx, (lejos.y1-lejos.y0)*ky)))
		c.x0, c.y0 = math.Ceil(-lejos.x0*kx*c.lado), math.Ceil(-lejos.y0*ky*c.lado)
	}
	c.nx, c.ny = int(c.x0+math.Ceil(lejos.x1*kx*c.lado))+1, int(c.y0+math.Ceil(lejos.y1*ky*c.lado))+1
	c.d, c.antes = make([][2]float64, c.nx*c.ny), make([][2]float64, c.nx*c.ny)
	return c
}

// en lee el campo entre nudos; las coordenadas, en casillas.
func (c *campo) en(d [][2]float64, x, y float64) (float64, float64) {
	x, y = min(max(x, 0), float64(c.nx-1)), min(max(y, 0), float64(c.ny-1))
	i, j := min(int(x), c.nx-2), min(int(y), c.ny-2)
	fx, fy := x-float64(i), y-float64(j)
	k := j*c.nx + i
	a, b, e, f := &d[k], &d[k+1], &d[k+c.nx], &d[k+c.nx+1]
	mezcla := func(n int) float64 {
		arriba := a[n] + (b[n]-a[n])*fx
		abajo := e[n] + (f[n]-e[n])*fx
		return arriba + (abajo-arriba)*fy
	}
	return mezcla(0), mezcla(1)
}

// cadaNudo llama a uno con cada nudo que alcanza el pincel, a (dx, dy) de su centro, y con lo que
// pesa en él. Todo en casillas.
func (c *campo) cadaNudo(cx, cy, r float64, peso func(l float64) float64, uno func(k int, dx, dy, peso float64)) {
	caja := image.Rect(int(math.Ceil(cx-r)), int(math.Ceil(cy-r)), int(math.Floor(cx+r))+1, int(math.Floor(cy+r))+1).
		Intersect(image.Rect(0, 0, c.nx, c.ny))
	if caja.Empty() {
		return
	}
	c.toca = c.toca.Union(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		for x := caja.Min.X; x < caja.Max.X; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			if l := math.Sqrt(dx*dx+dy*dy) / r; l < 1 {
				uno(y*c.nx+x, dx, dy, peso(l))
			}
		}
	}
}

// toque deforma alrededor de (cx, cy): `de` dice de dónde sale un punto que está a (dx, dy)
// del centro, con lo que pesa ahí el pincel. Todo en casillas.
func (c *campo) toque(cx, cy, r float64, peso func(l float64) float64, suelto []float64, de func(dx, dy, peso float64) (float64, float64)) {
	// Lo que se lee queda como mucho a un toque de distancia.
	lejos := 2*int(r) + 3
	x0, x1 := min(c.nx, max(0, int(cx)-lejos)), max(0, min(c.nx, int(cx)+lejos))
	if x0 >= x1 {
		return
	}
	for y := max(0, int(cy)-lejos); y < min(c.ny, int(cy)+lejos); y++ {
		copy(c.antes[y*c.nx+x0:y*c.nx+x1], c.d[y*c.nx+x0:y*c.nx+x1])
	}
	c.cadaNudo(cx, cy, r, peso, func(k int, dx, dy, w float64) {
		if suelto != nil {
			w *= suelto[k]
		}
		sx, sy := de(dx, dy, w)
		ax, ay := c.en(c.antes, cx+sx, cy+sy)
		c.d[k] = [2]float64{ax + (sx-dx)/c.lado, ay + (sy-dy)/c.lado}
	})
}

// caidas son cómo pierde fuerza el pincel de licuar hacia su borde.
var caidas = [...]func(t float64) float64{
	suave,
	clamp01,
	func(t float64) float64 { t = clamp01(t); return 1 - math.Sqrt(1-t*t) },
	func(t float64) float64 { t = clamp01(t); return math.Sqrt(1 - (1-t)*(1-t)) },
}

// pasar da las pinceladas de un paso de licuar. `suelto` es lo que se puede mover en cada nudo; nil,
// todo.
func (c *campo) pasar(parar parada, p domain.Paso, suelto []float64) {
	modo, fuerza := int(p.Params["modo"]), p.Params["fuerza"]*opacidadDe(p)
	if modo >= domain.LicuarMalla {
		c.entero(p, modo)
		return
	}
	caida := caidas[int(p.Params["perfil"])]
	ax, ay := float64(c.ow)/float64(max(c.ow, c.oh))*c.lado, float64(c.oh)/float64(max(c.ow, c.oh))*c.lado
	for i, t := range p.Pinceladas() {
		if parar() != nil {
			return
		}
		r := max(t.Radio*c.lado, 1)
		b := brochaDeLicuar{c: c, modo: modo, fuerza: fuerza, r: r, suelto: suelto, semilla: uint32(i)} //nolint:gosec // hay menos de dos mil
		b.peso = func(l float64) float64 { return 1 - caida((l-t.Dureza)/(1-t.Dureza+1e-6)) }
		if modo == domain.LicuarClonar {
			b.dx, b.dy = p.Params["dx"]*ax, p.Params["dy"]*ay
			b.molde = slices.Clone(c.d)
		}
		b.trazo(t, ax, ay)
	}
}

// brochaDeLicuar es un pincel de los de licuar con una pincelada por dar.
type brochaDeLicuar struct {
	c         *campo
	modo      int
	fuerza, r float64
	peso      func(l float64) float64
	suelto    []float64
	semilla   uint32
	dx, dy    float64      // de dónde copia la malla
	molde     [][2]float64 // como estaba antes de copiarla
}

func (b *brochaDeLicuar) trazo(t domain.Trazo, ax, ay float64) {
	puntos, n, entero := t.Puntos, len(t.Puntos)/2, b.r
	radioEn := func(i int) float64 { return max(entero*t.EnPunto(i), 1) }
	b.r = radioEn(0)
	arrastra := b.modo == domain.LicuarEmpujar || b.modo == domain.LicuarIzquierda || b.modo == domain.LicuarDerecha
	if !arrastra {
		// Un clic son cinco toques en el sitio, que es lo que se nota.
		for range 5 {
			b.dar(puntos[0]*ax+b.c.x0, puntos[1]*ay+b.c.y0, 0, 0)
		}
	}
	for i := range n - 1 {
		r0, r1 := radioEn(i), radioEn(i+1)
		paso := max(min(r0, r1)/4, 0.5)
		x0, y0 := puntos[2*i]*ax+b.c.x0, puntos[2*i+1]*ay+b.c.y0
		dx, dy := puntos[2*i+2]*ax+b.c.x0-x0, puntos[2*i+3]*ay+b.c.y0-y0
		toques := int(math.Ceil(math.Hypot(dx, dy) / paso))
		for k := range toques {
			s := (float64(k) + 1) / float64(toques)
			b.r = r0 + (r1-r0)*s
			b.dar(x0+dx*s, y0+dy*s, dx/float64(toques), dy/float64(toques))
		}
	}
}

// dar es un toque en (x, y), viniendo de (mx, my).
//
//nolint:gocyclo // una rama por modo: la ramificación ES la tabla
func (b *brochaDeLicuar) dar(x, y, mx, my float64) {
	c, fuerza := b.c, b.fuerza
	mover := func(de func(dx, dy, peso float64) (float64, float64)) { c.toque(x, y, b.r, b.peso, b.suelto, de) }
	empuja := func(mx, my float64) {
		mx, my = mx*fuerza, my*fuerza
		mover(func(dx, dy, peso float64) (float64, float64) { return dx - mx*peso, dy - my*peso })
	}
	gira := func(vuelta float64) {
		mover(func(dx, dy, peso float64) (float64, float64) {
			sen, cos := math.Sincos(vuelta * fuerza * peso)
			return dx*cos - dy*sen, dx*sen + dy*cos
		})
	}
	estira := func(cuanto float64) {
		mover(func(dx, dy, peso float64) (float64, float64) {
			k := 1 + cuanto*fuerza*peso
			return dx * k, dy * k
		})
	}
	switch b.modo {
	case domain.LicuarEmpujar:
		empuja(mx, my)
	case domain.LicuarIzquierda:
		empuja(my, -mx)
	case domain.LicuarDerecha:
		empuja(-my, mx)
	case domain.LicuarInflar:
		estira(-0.06)
	case domain.LicuarEncoger:
		estira(0.06)
	case domain.LicuarGirar:
		gira(-0.1)
	case domain.LicuarGirarAlReves:
		gira(0.1)
	case domain.LicuarTurbulencia:
		grano := max(b.r/2.5, 1)
		mover(func(dx, dy, peso float64) (float64, float64) {
			u, v, k := (x-c.x0+dx)/grano, (y-c.y0+dy)/grano, 0.12*b.r*fuerza*peso
			return dx + k*azar.Perlin(u, v, b.semilla), dy + k*azar.Perlin(u+31.7, v+17.3, b.semilla)
		})
	default:
		c.cadaNudo(x, y, b.r, b.peso, func(k int, _, _, peso float64) { b.enSuSitio(k, peso*fuerza) })
	}
}

// enSuSitio son los modos que no mueven nada de sitio: cambian lo que ya había en cada nudo.
func (b *brochaDeLicuar) enSuSitio(k int, cuanto float64) {
	c := b.c
	mueve := 1.0
	if b.suelto != nil {
		mueve = b.suelto[k]
	}
	switch b.modo {
	case domain.LicuarDeshacer:
		queda := 1 - 0.35*cuanto*mueve
		c.d[k] = [2]float64{c.d[k][0] * queda, c.d[k][1] * queda}
	case domain.LicuarClonar:
		dx, dy := c.en(b.molde, float64(k%c.nx)+b.dx, float64(k/c.nx)+b.dy)
		a := 0.5 * cuanto * mueve
		c.d[k] = [2]float64{c.d[k][0] + (dx-c.d[k][0])*a, c.d[k][1] + (dy-c.d[k][1])*a}
	case domain.LicuarCongelar:
		c.helar()
		c.hielo[k] = max(c.hielo[k], cuanto)
	case domain.LicuarDescongelar:
		c.helar()
		c.hielo[k] = min(c.hielo[k], 1-cuanto)
	}
}

func (c *campo) helar() {
	if c.hielo == nil {
		c.hielo = make([]float64, len(c.d))
	}
}

// entero son los modos de toda la foto.
func (c *campo) entero(p domain.Paso, modo int) {
	if modo == domain.LicuarMalla {
		for k := range c.d {
			c.d[k] = [2]float64{c.d[k][0] * p.Params["malla"], c.d[k][1] * p.Params["malla"]}
		}
		return
	}
	c.helar()
	for k, h := range c.hielo {
		if modo == domain.LicuarCongelarTodo {
			h = 0
		}
		c.hielo[k] = 1 - h
	}
}

// suelto es lo que se puede mover en cada nudo: lo que no está congelado y coge la selección.
func (z *taller) suelto(p domain.Paso, c *campo) []float64 {
	k := p.Mascara
	recortado := k != nil && k.Tipo == domain.MascaraCompuesta && len(k.Partes) > 1
	if c.hielo == nil && !recortado {
		return nil
	}
	s := make([]float64, len(c.d))
	for i := range s {
		s[i] = 1
	}
	if recortado {
		// La primera parte son las pinceladas; lo demás, por dónde se cortan.
		corte := *k
		corte.Partes = append([]domain.Mascara{{Tipo: domain.MascaraPincel, Invertida: true}}, k.Partes[1:]...)
		f, antes := z.q.mascaraDe(&corte)
		for _, prepara := range antes {
			prepara(z.img)
		}
		casilla := z.q.t.largo / c.lado
		for i := range s {
			x, y := z.vuelta.Aplicar((float64(i%c.nx)-c.x0)*casilla, (float64(i/c.nx)-c.y0)*casilla)
			if u, v := int(math.Floor(x)), int(math.Floor(y)); (image.Point{X: u, Y: v}).In(z.img.Rect) {
				q := z.img.Pix[z.img.PixOffset(u, v):]
				s[i] = f(&rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}, u, v)
			}
		}
	}
	for i, h := range c.hielo {
		s[i] *= 1 - h
	}
	return s
}

// mover cambia la imagen por la del campo. Solo se copia lo que se mueve.
func (z *taller) mover(c *campo) {
	if c.toca.Empty() {
		return
	}
	img, t := z.img, z.q.t
	casilla := t.largo / c.lado
	enFoto := func(x, y int) (float64, float64) { return (float64(x) - c.x0) * casilla, (float64(y) - c.y0) * casilla }
	x0, y0 := enFoto(c.toca.Min.X-1, c.toca.Min.Y-1)
	x1, y1 := enFoto(c.toca.Max.X, c.toca.Max.Y)
	zona := z.alMarco(x0, y0, x1, y1)
	if zona.Empty() {
		return
	}
	dst := image.NewNRGBA(zona)
	porFilas(zona.Dy(), func(fila int) {
		y := zona.Min.Y + fila
		for x := zona.Min.X; x < zona.Max.X; x++ {
			sx, sy := float64(x)+0.5, float64(y)+0.5
			if z.tal {
				dx, dy := c.en(c.d, sx/casilla, sy/casilla)
				sx, sy = sx+dx*t.largo, sy+dy*t.largo
			} else {
				u, v := t.aOrigen.Aplicar(sx, sy)
				dx, dy := c.en(c.d, u/casilla+c.x0, v/casilla+c.y0)
				sx, sy = z.vuelta.Aplicar(u+dx*t.largo, v+dy*t.largo)
			}
			bilineal(img, sx-0.5, sy-0.5, dst.Pix[dst.PixOffset(x, y):][:4])
		}
	})
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		copy(img.Pix[img.PixOffset(zona.Min.X, y):], dst.Pix[dst.PixOffset(zona.Min.X, y):][:4*zona.Dx()])
	}
}

// corregirLente quita lo que pone un objetivo: la barriga de las rectas, los bordes de color
// y las esquinas oscuras. La foto se estira hasta llenar el marco: no salen esquinas vacías.
func corregirLente(img *image.NRGBA, p domain.Paso) *image.NRGBA {
	op := opacidadDe(p)
	k, esquinas := -0.3*p.Params["distorsion"]*op, 0.8*p.Params["esquinas"]*op
	canal := [3]float64{1 + 0.005*p.Params["rojocian"]*op, 1, 1 + 0.005*p.Params["azulamarillo"]*op}
	if k == 0 && esquinas == 0 && canal[0] == 1 && canal[2] == 1 {
		return img
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	cx, cy := float64(w)/2, float64(h)/2
	lejos := cx*cx + cy*cy
	dst := image.NewNRGBA(img.Rect)
	porFilas(h, func(y int) {
		var m [4]uint8
		for x := range w {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			r2 := (dx*dx + dy*dy) / lejos
			f := (1 + k*r2) / (1 + max(k, 0))
			luz := 1 + esquinas*r2
			o := dst.PixOffset(x, y)
			for c := range 3 {
				if c == 0 || canal[c] != canal[c-1] {
					bilineal(img, cx+dx*f*canal[c]-0.5, cy+dy*f*canal[c]-0.5, m[:])
				}
				dst.Pix[o+c] = uint8(min(255, math.Floor(float64(m[c])*luz+0.5)))
			}
			dst.Pix[o+3] = m[3]
		}
	})
	return dst
}

// Malla es cómo quedan las líneas de una cuadrícula al licuar la foto: los nudos, de fila en fila,
// en fracciones de ella, y cuánto está congelado cada uno.
type Malla struct {
	NX, NY int
	Puntos [][2]float64
	Hielo  []float64
}

// MallaDe es la de los pasos de licuar de una lista, con `lado` casillas en el lado largo.
func MallaDe(foto *image.NRGBA, pasos []domain.Paso, lado int) Malla {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	c := campoDe(w, h, laFoto)
	z := tallerDe(pintorDeFoto(sinParar, enMemoria(), nil, transformacionDe(w, h, domain.Receta{}), foto.Rect), foto, true)
	for _, p := range pasos {
		if p.Tipo == domain.PasoLicuar && seVe(p) {
			c.pasar(sinParar, p, z.suelto(p, c))
		}
	}
	largo := float64(max(w, h))
	ax, ay := float64(w)/largo*ladoCampo, float64(h)/largo*ladoCampo
	m := Malla{NX: max(1, int(math.Round(float64(lado)*float64(w)/largo))) + 1, NY: max(1, int(math.Round(float64(lado)*float64(h)/largo))) + 1}
	px, py := ax/float64(m.NX-1), ay/float64(m.NY-1) // las casillas del campo que hay entre dos nudos
	for k := range m.NX * m.NY {
		x, y := float64(k%m.NX), float64(k/m.NX)
		m.Puntos = append(m.Puntos, [2]float64{x / float64(m.NX-1), y / float64(m.NY-1)})
		hielo := 0.0
		if c.hielo != nil {
			hielo = c.hielo[min(c.ny-1, int(y*py+0.5))*c.nx+min(c.nx-1, int(x*px+0.5))]
		}
		m.Hielo = append(m.Hielo, hielo)
	}
	// El campo dice de dónde viene lo de cada sitio, y aquí hace falta a dónde ha ido: se busca en qué
	// triángulo del campo cae cada nudo.
	nudo := func(k int) (a, de [2]float64) {
		a = [2]float64{float64(k % c.nx), float64(k / c.nx)}
		return a, [2]float64{(a[0] + c.d[k][0]*ladoCampo) / px, (a[1] + c.d[k][1]*ladoCampo) / py}
	}
	for k := range c.d {
		if k%c.nx == c.nx-1 || k/c.nx == c.ny-1 {
			continue
		}
		for _, t := range [][3]int{{k, k + 1, k + c.nx}, {k + 1, k + c.nx + 1, k + c.nx}} {
			var a, de [3][2]float64
			for i := range t {
				a[i], de[i] = nudo(t[i])
			}
			m.enTriangulo(de, func(i int, peso [3]float64) {
				m.Puntos[i] = [2]float64{
					(peso[0]*a[0][0] + peso[1]*a[1][0] + peso[2]*a[2][0]) / ax,
					(peso[0]*a[0][1] + peso[1]*a[1][1] + peso[2]*a[2][1]) / ay,
				}
			})
		}
	}
	return m
}

// enTriangulo llama a uno con los nudos de la malla sin deformar que caen en un triángulo, y con lo
// cerca que están de cada una de sus esquinas.
func (m *Malla) enTriangulo(t [3][2]float64, uno func(i int, peso [3]float64)) {
	area := (t[1][0]-t[0][0])*(t[2][1]-t[0][1]) - (t[2][0]-t[0][0])*(t[1][1]-t[0][1])
	if math.Abs(area) < 1e-12 {
		return
	}
	x0, x1 := min(t[0][0], t[1][0], t[2][0]), max(t[0][0], t[1][0], t[2][0])
	y0, y1 := min(t[0][1], t[1][1], t[2][1]), max(t[0][1], t[1][1], t[2][1])
	for y := max(0, int(math.Ceil(y0-1e-9))); y < m.NY && float64(y) <= y1+1e-9; y++ {
		for x := max(0, int(math.Ceil(x0-1e-9))); x < m.NX && float64(x) <= x1+1e-9; x++ {
			fx, fy := float64(x)-t[0][0], float64(y)-t[0][1]
			b := (fx*(t[2][1]-t[0][1]) - fy*(t[2][0]-t[0][0])) / area
			c := (fy*(t[1][0]-t[0][0]) - fx*(t[1][1]-t[0][1])) / area
			if b >= -1e-9 && c >= -1e-9 && b+c <= 1+1e-9 {
				uno(y*m.NX+x, [3]float64{1 - b - c, b, c})
			}
		}
	}
}
