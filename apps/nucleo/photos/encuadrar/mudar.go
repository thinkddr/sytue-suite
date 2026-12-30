// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # Mudarse de marco
//
// Las máscaras, los trazos y el retoque se guardan en la foto de partida, y no se enteran de que el
// marco cambia. Los textos, las formas y lo demás que se pone encima va en partes del marco: hay que
// volver a decir dónde está cada cosa para que siga donde se veía.

// mudanza lleva los puntos del marco de antes al de ahora, en píxeles: x' = a·x + b·y + tx, y
// y' = c·x + d·y + ty.
type mudanza struct {
	a, b, c, d, tx, ty float64
	w0, h0, w1, h1     float64
	k                  float64 // cuántas veces crece lo que mide
	reves              bool
}

func mudanzaDe(antes, ahora render.Encuadre) mudanza {
	var m mudanza
	m.w0, m.h0 = antes.Medidas()
	m.w1, m.h1 = ahora.Medidas()
	en := func(x, y float64) (float64, float64) {
		x, y = ahora.AMarco(antes.AFoto(x, y))
		return x * m.w1, y * m.h1
	}
	// De los cuatro bordes y no de las esquinas: con la perspectiva corregida, se va menos.
	x0, y0 := en(0, 0.5)
	x1, y1 := en(1, 0.5)
	x2, y2 := en(0.5, 0)
	x3, y3 := en(0.5, 1)
	m.a, m.c = casiEntero((x1-x0)/m.w0), casiEntero((y1-y0)/m.w0)
	m.b, m.d = casiEntero((x3-x2)/m.h0), casiEntero((y3-y2)/m.h0)
	cx, cy := en(0.5, 0.5)
	m.tx, m.ty = cx-(m.a*m.w0+m.b*m.h0)/2, cy-(m.c*m.w0+m.d*m.h0)/2
	det := m.a*m.d - m.b*m.c
	m.k, m.reves = math.Sqrt(math.Abs(det)), det < 0
	return m
}

// casiEntero quita el ruido de haber ido a la foto y vuelto.
func casiEntero(v float64) float64 {
	if r := math.Round(v); math.Abs(v-r) < 1e-9 {
		return r
	}
	return v
}

func (m mudanza) quieta() bool {
	return m.a == 1 && m.d == 1 && m.b == 0 && m.c == 0 && math.Abs(m.tx) < 1e-6 && math.Abs(m.ty) < 1e-6 && m.w0 == m.w1 && m.h0 == m.h1
}

func (m mudanza) recta(x, y float64) (float64, float64) { return m.a*x + m.b*y, m.c*x + m.d*y }

// punto lleva uno en partes del marco.
func (m mudanza) punto(x, y float64) (float64, float64) {
	u, v := m.recta(x*m.w0, y*m.h0)
	return (u + m.tx) / m.w1, (v + m.ty) / m.h1
}

// largos es por cuánto se multiplica lo que va en partes del lado largo del marco.
func (m mudanza) largos() float64 { return m.k * max(m.w0, m.h0) / max(m.w1, m.h1) }

// rumbo lleva una dirección, en grados.
func (m mudanza) rumbo(grados float64) float64 {
	if m.b == 0 && m.c == 0 && m.a > 0 && m.d > 0 {
		return grados
	}
	sen, cos := math.Sincos(grados * math.Pi / 180)
	return enGrados(m.recta(cos, sen))
}

func enGrados(x, y float64) float64 {
	return casiEntero(math.Round(math.Atan2(y, x)*180/math.Pi*1e7) / 1e7)
}

func (m mudanza) todos(pasos []model.Paso) {
	for i := range pasos {
		m.uno(&pasos[i])
	}
}

//nolint:gocyclo // una rama por clase de capa.
func (m mudanza) uno(p *model.Paso) {
	if p.EsDeGeometria() || p.EsDeRetoque() {
		return
	}
	m.siluetas(p.Mascara)
	for i := range p.Efectos {
		m.efecto(&p.Efectos[i])
	}
	if p.Tipo == model.PasoGrupo || p.EsCompuesta() {
		m.todos(p.Pasos)
	}
	q := p.Params
	switch p.Tipo {
	case model.PasoImagen:
		m.imagen(q)
	case model.PasoTrazado:
		m.trazado(p)
	case model.PasoForma:
		m.forma(q)
		m.bordeYSombra(q)
	case model.PasoTexto:
		m.texto(q)
		m.bordeYSombra(q)
	case model.PasoRampa:
		m.rampa(p)
	case model.PasoRadial, model.PasoProfundidad, model.PasoDeformar, model.PasoEspejos:
		q["x"], q["y"] = m.punto(q["x"], q["y"])
		m.girados(q, "angulo")
		if p.Tipo == model.PasoEspejos && !m.reves {
			m.girados(q, "giro")
		}
		if p.Tipo == model.PasoDeformar && q["modo"] == 0 && m.reves {
			q["cantidad"] = -q["cantidad"]
		}
	case model.PasoMovimiento, model.PasoSemitono, model.PasoRelieve:
		m.girados(q, "angulo")
	case model.PasoCampo:
		m.fichas(p.Puntos, model.NumerosPorCampo, 0)
	case model.PasoIluminacion:
		m.fichas(p.Puntos, model.NumerosPorLuz, 1, 3)
	case model.PasoMalla:
		m.malla(p.Puntos)
	case model.PasoPlanos:
		m.fichas(p.Puntos, 2, 0)
		m.vueltas(q)
	case model.PasoAnclas:
		m.fichas(p.Puntos, model.NumerosPorAncla, 0, 2)
	case model.PasoProyeccion: // lo de dentro va en partes de su vista, que sigue siendo la misma
		m.fichas(p.Puntos, 2, 0)
	}
	ajustar(p)
}

// malla lleva los nudos y sus asas, que se miden desde ellos.
func (m mudanza) malla(v []float64) {
	const mitad = (model.NumerosPorNudo - 1) / 2
	for i := 1; i < len(v); i += model.NumerosPorNudo {
		for _, n := range [][]float64{v[i:][:mitad], v[i+mitad:][:mitad]} {
			n[0], n[1] = m.punto(n[0], n[1])
			for a := 2; a < mitad; a += 2 {
				x, y := m.recta(n[a]*m.w0, n[a+1]*m.h0)
				n[a], n[a+1] = x/m.w1, y/m.h1
			}
		}
	}
}

// vueltas son las que se le dan a la foto dentro de unos planos: con el marco de lado, lo que era a lo
// ancho es a lo alto, y en un espejo se gira al revés.
func (m mudanza) vueltas(q map[string]float64) {
	if math.Abs(m.a) < math.Abs(m.b) {
		h, v := q["espejoh"], q["espejov"]
		poner(q, "espejoh", v, 0)
		poner(q, "espejov", h, 0)
	}
	if m.reves {
		poner(q, "cuartos", math.Mod(4-q["cuartos"], 4), 0)
	}
}

// fichas lleva los puntos que hay en unas de `cada` números, en esos sitios.
func (m mudanza) fichas(v []float64, cada int, sitios ...int) {
	for i := 0; i+cada <= len(v); i += cada {
		for _, s := range sitios {
			v[i+s], v[i+s+1] = m.punto(v[i+s], v[i+s+1])
		}
	}
}

// siluetas son las capas que se usan de máscara.
func (m mudanza) siluetas(k *model.Mascara) {
	if k == nil {
		return
	}
	m.todos(k.Pasos)
	for i := range k.Partes {
		m.siluetas(&k.Partes[i])
	}
}

// girados son ángulos de una dirección; el que falta sigue faltando.
func (m mudanza) girados(q map[string]float64, nombres ...string) {
	for _, n := range nombres {
		if v, hay := q[n]; hay {
			q[n] = m.rumbo(v)
		}
	}
}

// largo son distancias en partes del lado largo.
func (m mudanza) largo(q map[string]float64, nombres ...string) {
	for _, n := range nombres {
		if v, hay := q[n]; hay {
			q[n] = v * m.largos()
		}
	}
}

func (m mudanza) efecto(e *model.Efecto) {
	m.largo(e.Params, "radio", "distancia")
	m.girados(e.Params, "angulo", "angulo1", "angulo2")
}

func (m mudanza) bordeYSombra(q map[string]float64) {
	m.largo(q, "borde", "sombraradio", "sombradistancia")
	m.girados(q, "sombraangulo")
}

func (m mudanza) forma(q map[string]float64) {
	x0, y0 := m.punto(q["x"], q["y"])
	x1, y1 := m.punto(q["x"]+q["ancho"], q["y"]+q["alto"])
	if q["figura"] < 2 { // un rectángulo o una elipse: de dónde se empezó da igual
		x0, x1, y0, y1 = min(x0, x1), max(x0, x1), min(y0, y1), max(y0, y1)
	}
	q["x"], q["y"], q["ancho"], q["alto"] = x0, y0, x1-x0, y1-y0
	m.largo(q, "grosor")
}

// trazado va como una imagen; lo que no crece con la forma, por largos. Un código QR no se da la vuelta: del
// revés no se lee.
func (m mudanza) trazado(p *model.Paso) {
	q := p.Params
	m.imagen(q)
	m.largo(q, "grosor")
	if q["fijas"] == 1 {
		m.largo(q, "esquina1", "esquina2", "esquina3", "esquina4", "bola")
		if p.Figura == model.FiguraBocadilloElipse {
			m.largo(q, "cola")
		}
	}
	if m.reves && p.Figura == model.FiguraQR {
		poner(q, "espejoh", 1-q["espejoh"], 0)
	}
}

// texto: las letras no se dan la vuelta en un espejo, que no se podrían leer.
func (m mudanza) texto(q map[string]float64) {
	q["x"], q["y"] = m.punto(q["x"], q["y"])
	q["tamanyo"] *= m.k * m.h0 / m.h1
	if m.reves {
		q["angulo"] = -q["angulo"]
		return
	}
	m.girados(q, "angulo")
}

// imagen busca con qué ángulo, tamaño e inclinación cae igual que antes: los lados de su caja,
// llevados, y vueltos a leer.
func (m mudanza) imagen(q map[string]float64) {
	estirar := oUno(q, "estirar")
	signo := func(p string) float64 { return 1 - 2*q[p] }
	sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
	tan := math.Tan(q["inclinar"] * math.Pi / 180)
	ux, uy := m.recta(cos*signo("espejoh"), sen*signo("espejoh"))
	vx, vy := m.recta((tan*cos-sen)*signo("espejov"), (tan*sen+cos)*signo("espejov"))
	ancho := math.Hypot(ux, uy)
	// La caja se lee de dos maneras, con la imagen del derecho o del revés y media vuelta de más.
	leer := func(s float64) (angulo, alto, suTan float64) {
		c, z := s*ux/ancho, s*uy/ancho
		alto = vy*c - vx*z
		return enGrados(c, z), alto, (vx*c + vy*z) / alto
	}
	s := signo("espejoh")
	angulo, alto, suTan := leer(s)
	if otro, a, t := leer(-s); m.reves && math.Abs(otro) < math.Abs(angulo) {
		s, angulo, alto, suTan = -s, otro, a, t
	}
	poner(q, "angulo", angulo, 0)
	poner(q, "inclinar", casiEntero(math.Atan(suTan)*180/math.Pi), 0)
	poner(q, "estirar", casiEntero(estirar*math.Abs(alto)/ancho), 1)
	poner(q, "espejoh", (1-s)/2, 0)
	poner(q, "espejov", (1-math.Copysign(1, alto))/2, 0)
	q["x"], q["y"] = m.punto(q["x"], q["y"])
	q["ancho"] *= ancho * max(m.w0, m.h0) / max(m.w1, m.h1)
}

// poner deja un parámetro que puede faltar, sin escribir el que vale lo de siempre.
func poner(q map[string]float64, nombre string, v, si float64) {
	if math.Abs(v-si) < 1e-9 {
		delete(q, nombre)
		return
	}
	q[nombre] = v
}

func oUno(q map[string]float64, nombre string) float64 {
	if v, hay := q[nombre]; hay {
		return v
	}
	return 1
}

// rampa lleva un degradado: su centro, hacia dónde va, y lo que mide a lo largo y a lo ancho, que en
// la receta va en partes de lo que mide el marco.
func (m mudanza) rampa(p *model.Paso) {
	q, modo := p.Params, int(p.Params["modo"])
	x, y := m.punto(0.5+q["dx"], 0.5+q["dy"])
	sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
	sx, sy := oUno(q, "escala"), oUno(q, "escalay")
	mide := func(w, h, sen, cos float64) float64 {
		switch modo {
		case 0:
			return (math.Abs(cos)*w + math.Abs(sen)*h) / 2
		case 1:
			return math.Hypot(w, h) / 2
		case 2:
			return 1
		}
		return max(w, h) / 2
	}
	antes := mide(m.w0, m.h0, sen, cos)
	var angulo float64
	if modo == 0 {
		// Las rayas son rectas: lo que se lleva es hacia dónde cambia, y no a lo largo.
		det := m.a*m.d - m.b*m.c
		gx, gy := (m.d*cos-m.c*sen)/det, (m.a*sen-m.b*cos)/det
		angulo = enGrados(gx, gy)
		sen, cos = math.Sincos(angulo * math.Pi / 180)
		sx *= antes / (mide(m.w1, m.h1, sen, cos) * math.Hypot(gx, gy))
	} else {
		ux, uy := m.recta(cos*sx, sen*sx)
		vx, vy := m.recta(-sen*sy, cos*sy)
		if modo == 1 {
			ux, uy, vx, vy = ejes(ux, uy, vx, vy)
		}
		angulo = enGrados(ux, uy)
		k := antes / mide(m.w1, m.h1, 0, 1)
		sx, sy = math.Hypot(ux, uy)*k, math.Hypot(vx, vy)*k
		if modo == 2 {
			sx, sy = sx/m.k, sy/m.k
		}
	}
	q["angulo"] = angulo
	poner(q, "dx", x-0.5, 0)
	poner(q, "dy", y-0.5, 0)
	poner(q, "escala", casiEntero(sx), 1)
	poner(q, "escalay", casiEntero(sy), 1)
	if modo == 2 && m.reves {
		alReves(p)
	}
}

// ejes son los de la elipse que hacen dos lados que ya no van a escuadra; el primero, el que más se
// parece al que iba primero.
func ejes(ux, uy, vx, vy float64) (float64, float64, float64, float64) {
	if math.Abs(ux*vx+uy*vy) < 1e-9*(ux*ux+uy*uy+vx*vx+vy*vy) {
		return ux, uy, vx, vy
	}
	a, b, d := ux*ux+vx*vx, ux*uy+vx*vy, uy*uy+vy*vy
	medio, lejos := (a+d)/2, math.Hypot((a-d)/2, b)
	sen, cos := math.Sincos(math.Atan2(2*b, a-d) / 2)
	x, y := math.Sqrt(medio+lejos), math.Sqrt(max(0, medio-lejos))
	if math.Abs(ux*cos+uy*sen) < math.Abs(uy*cos-ux*sen) {
		sen, cos, x, y = cos, -sen, y, x
	}
	if ux*cos+uy*sen < 0 {
		sen, cos = -sen, -cos
	}
	return x * cos, x * sen, -y * sen, y * cos
}

// alReves da los colores de un degradado que gira en el orden contrario.
func alReves(p *model.Paso) {
	q := p.Params
	q["inicio"], q["fin"] = 1-q["fin"], 1-q["inicio"]
	for _, c := range []string{"r", "g", "b", "o"} {
		q[c+"0"], q[c+"1"] = q[c+"1"], q[c+"0"]
	}
	const cada = model.NumerosPorParada
	var paradas []float64
	for i := len(p.Paradas) - cada; i >= 0; i -= cada {
		paradas = append(paradas, 1-p.Paradas[i])
		paradas = append(paradas, p.Paradas[i+1:i+cada]...)
	}
	p.Paradas = slices.Clip(paradas)
}

// ajustar deja lo que se haya salido de lo que admite la receta en lo más que admite.
func ajustar(p *model.Paso) {
	p.Ajustar()
	for i := range p.Efectos {
		p.Efectos[i].Ajustar()
	}
}
