// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/codigos"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Asa es el mando de una figura que se arrastra encima de ella. Las hay de dos clases: la que va por una
// recta, y vale V0 en Desde y V1 en Hasta, y la que da vueltas, que vale los grados que hay, como en un
// reloj, desde lo alto de la elipse de centro Desde y radios Hasta.
type Asa struct {
	Param string  `json:"param"`
	En    Punto   `json:"en"`
	Desde Punto   `json:"desde"`
	Hasta Punto   `json:"hasta"`
	V0    float64 `json:"v0"`
	V1    float64 `json:"v1"`
	Gira  bool    `json:"gira,omitempty"`
}

// Vale es lo que toma el parámetro al llevarla a ese punto.
func (a Asa) Vale(p Punto) float64 {
	d := menos(p, a.Desde)
	if a.Gira {
		grados := math.Atan2(d[0]*a.Hasta[1], -d[1]*a.Hasta[0]) * 180 / math.Pi
		if grados < 0 {
			grados += 360
		}
		return grados
	}
	l := menos(a.Hasta, a.Desde)
	largo := l[0]*l[0] + l[1]*l[1]
	if largo == 0 {
		return a.V0
	}
	t := max(0, min(1, (d[0]*l[0]+d[1]*l[1])/largo))
	return a.V0 + t*(a.V1-a.V0)
}

// figura es una a medio hacer: su camino y sus asas, en una caja de w×h píxeles. `lado` es el largo del
// marco, con el que se miden las cosas que no crecen con la forma.
type figura struct {
	lapiz
	q          map[string]float64
	w, h, lado float64
	texto      string
	asas       []Asa
	err        error
}

// asa añade una que va por una recta. Lo que vale ahora dice dónde está.
func (f *figura) asa(param string, desde, hasta Punto, v0, v1 float64) {
	t := 0.0
	if v1 != v0 {
		t = max(0, min(1, (f.q[param]-v0)/(v1-v0)))
	}
	f.asas = append(f.asas, Asa{Param: param, En: entre(desde, hasta, t), Desde: desde, Hasta: hasta, V0: v0, V1: v1})
}

func (f *figura) asaDeGiro(param string, e elipse, radio float64) {
	f.asas = append(f.asas, Asa{
		Param: param, En: e.a(f.q[param]*math.Pi/180, radio),
		Desde: Punto{e.cx, e.cy}, Hasta: Punto{e.rx, e.ry}, V1: 360, Gira: true,
	})
}

func (f *figura) toda() elipse { return elipse{f.w / 2, f.h / 2, f.w / 2, f.h / 2} }

func (f *figura) lados() int { return int(max(3, f.q["lados"])) }

// enteroDe es lo que vale el alto de la caja: uno, o sus lados del marco si se mide así.
func (f *figura) enteroDe(fijas string) float64 {
	if f.hay(fijas) {
		return f.h / f.lado
	}
	return 1
}

func (f *figura) hay(param string) bool { return f.q[param] == 1 }

// De es el camino de la forma de una capa, en una caja de w×h píxeles: su esquina de arriba a la izquierda
// es el cero. `lado` es el largo del marco.
func De(p *model.Paso, w, h, lado float64) (Camino, error) {
	f := figurar(p, w, h, lado)
	return f.hecho, f.err
}

// AsasDe son sus mandos, también en píxeles de su caja.
func AsasDe(p *model.Paso, w, h, lado float64) []Asa { return figurar(p, w, h, lado).asas }

func figurar(p *model.Paso, w, h, lado float64) *figura {
	f := &figura{q: p.Params, w: w, h: h, lado: lado, texto: p.Texto}
	if p.Figura == "" {
		f.hecho = deCurvas(p.Curvas, w, h)
		return f
	}
	if hacer := figuras[p.Figura]; hacer != nil {
		hacer(f)
	}
	f.acabar(false)
	return f
}

var figuras = map[string]func(*figura){
	model.FiguraRectangulo:       (*figura).rectangulo,
	model.FiguraElipse:           func(f *figura) { f.vueltaEntera(f.toda(), 1, false) },
	model.FiguraTriangulo:        (*figura).triangulo,
	model.FiguraRombo:            (*figura).rombo,
	model.FiguraTrapecio:         (*figura).trapecio,
	model.FiguraPoligono:         (*figura).poligono,
	model.FiguraEstrella:         (*figura).estrella,
	model.FiguraEstrellaDoble:    (*figura).estrellaDoble,
	model.FiguraEstrellaCuadrada: (*figura).estrellaCuadrada,
	model.FiguraFlecha:           (*figura).flecha,
	model.FiguraRosquilla:        (*figura).tarta,
	model.FiguraTarta:            (*figura).tarta,
	model.FiguraSegmento:         (*figura).segmento,
	model.FiguraLuna:             (*figura).luna,
	model.FiguraEngranaje:        (*figura).engranaje,
	model.FiguraNube:             (*figura).nube,
	model.FiguraBocadillo:        (*figura).bocadillo,
	model.FiguraBocadilloElipse:  (*figura).bocadilloElipse,
	model.FiguraGota:             (*figura).gota,
	model.FiguraCorazon:          (*figura).corazon,
	model.FiguraEspiral:          (*figura).espiral,
	model.FiguraQR:               (*figura).qr,
	model.FiguraGato:             (*figura).gato,
}

func deCurvas(curvas []model.Curva, w, h float64) Camino {
	c := make(Camino, len(curvas))
	for i, k := range curvas {
		c[i] = Curva{Cerrada: k.Cerrada, Nudos: make([]Nudo, len(k.Nudos)/model.NumerosPorNudoDeCurva)}
		for j := range c[i].Nudos {
			n := k.Nudos[j*model.NumerosPorNudoDeCurva:]
			p := Punto{n[1] * w, n[2] * h}
			c[i].Nudos[j] = Nudo{
				Clase: int(n[0]), P: p,
				Antes: Punto{p[0] + n[3]*w, p[1] + n[4]*h}, Despues: Punto{p[0] + n[5]*w, p[1] + n[6]*h},
			}
		}
	}
	return c
}

// deRectas cierra una figura de lados rectos.
func (f *figura) deRectas(puntos ...Punto) {
	f.empezar(puntos[0])
	for _, p := range puntos[1:] {
		f.recta(p)
	}
	f.acabar(true)
}

// # Con esquinas

// esquina es una de las cuatro de un rectángulo: de qué clase es y cuánto ocupa de sus lados.
type esquina struct {
	clase int
	mide  float64
}

// esquinas son las de un rectángulo de w×h, desde la de arriba a la izquierda y como un reloj.
func (f *figura) esquinas(w, h float64) (e [4]esquina) {
	tope := min(w, h) / 2
	for i := range e {
		n := "1"
		if f.hay("sueltas") {
			n = strconv.Itoa(i + 1)
		}
		e[i] = esquina{int(f.q["clase"+n]), f.q["esquina"+n] * tope}
		if f.hay("fijas") {
			e[i].mide = min(tope, f.q["esquina"+n]*f.lado)
		}
	}
	return e
}

// doblarEsquina llega a una esquina, la da y sale de ella. `de` y `a` son los lados: por dónde se viene y
// por dónde se va.
func (f *figura) doblarEsquina(e esquina, p, de, a Punto) {
	entra, sale := mas(p, por(de, -e.mide)), mas(p, por(a, e.mide))
	if len(f.va.Nudos) == 0 {
		f.empezar(entra)
	} else {
		f.recta(entra)
	}
	if e.mide < 1e-9 {
		return
	}
	const k = 0.5522847498307936 // el asa de un cuarto de círculo
	switch e.clase {
	case model.EsquinaRedonda:
		f.curva(mas(entra, por(de, e.mide*k)), mas(sale, por(a, -e.mide*k)), sale)
	case model.EsquinaConcava:
		f.curva(mas(entra, por(a, e.mide*k)), mas(sale, por(de, -e.mide*k)), sale)
	case model.EsquinaCortada:
		f.recta(mas(entra, por(a, e.mide)))
		f.recta(sale)
	default:
		f.recta(sale)
	}
}

// asasDeEsquinas van por el lado de arriba y el de abajo.
func (f *figura) asasDeEsquinas(w, h float64) {
	tope, vale := min(w, h)/2, 1.0
	if f.hay("fijas") {
		vale = tope / f.lado
	}
	f.asa("esquina1", Punto{0, 0}, Punto{tope, 0}, 0, vale)
	if f.hay("sueltas") {
		f.asa("esquina2", Punto{w, 0}, Punto{w - tope, 0}, 0, vale)
		f.asa("esquina3", Punto{w, h}, Punto{w - tope, h}, 0, vale)
		f.asa("esquina4", Punto{0, h}, Punto{tope, h}, 0, vale)
	}
}

var este, sur, oeste, norte = Punto{1, 0}, Punto{0, 1}, Punto{-1, 0}, Punto{0, -1}

func (f *figura) rectangulo() {
	e := f.esquinas(f.w, f.h)
	f.doblarEsquina(e[0], Punto{0, 0}, norte, este)
	f.doblarEsquina(e[1], Punto{f.w, 0}, este, sur)
	f.doblarEsquina(e[2], Punto{f.w, f.h}, sur, oeste)
	f.doblarEsquina(e[3], Punto{0, f.h}, oeste, norte)
	f.acabar(true)
	f.asasDeEsquinas(f.w, f.h)
}

func (f *figura) bocadillo() {
	alto := f.h * (1 - f.q["cola"])
	e := f.esquinas(f.w, alto)
	f.doblarEsquina(e[0], Punto{0, 0}, norte, este)
	f.doblarEsquina(e[1], Punto{f.w, 0}, este, sur)
	f.doblarEsquina(e[2], Punto{f.w, alto}, sur, oeste)
	// La cola sale de lo que queda recto entre las dos esquinas de abajo.
	izq, der := e[3].mide, f.w-e[2].mide
	ancho := min(f.q["colaancho"]*f.w, der-izq)
	x := max(izq+ancho/2, min(der-ancho/2, f.q["colax"]*f.w))
	if f.q["cola"] > 0 && ancho > 0 {
		f.recta(Punto{x + ancho/2, alto})
		f.recta(Punto{f.q["colafin"] * f.w, f.h})
		f.recta(Punto{x - ancho/2, alto})
	}
	f.doblarEsquina(e[3], Punto{0, alto}, oeste, norte)
	f.acabar(true)
	f.asasDeEsquinas(f.w, alto)
	f.asa("cola", Punto{f.w, f.h}, Punto{f.w, 0}, 0, 1)
	f.asa("colax", Punto{0, alto}, Punto{f.w, alto}, 0, 1)
	f.asa("colafin", Punto{0, f.h}, Punto{f.w, f.h}, 0, 1)
	f.asas = append(f.asas, Asa{
		Param: "colaancho", En: Punto{x + ancho/2, alto}, Desde: Punto{x, alto}, Hasta: Punto{x + f.w/2, alto}, V1: 1,
	})
}

func (f *figura) bocadilloElipse() {
	cola := f.q["cola"] * f.h
	if f.hay("fijas") {
		cola = min(f.h, f.q["cola"]*f.lado)
	}
	e := elipse{f.w / 2, (f.h - cola) / 2, f.w / 2, (f.h - cola) / 2}
	abre, giro := f.q["colaancho"]*math.Pi/180, math.Pi-f.q["colagiro"]*math.Pi/180
	if cola > 0 && abre > 0 {
		f.arco(e, 1, giro+abre/2, giro+2*math.Pi-abre/2)
		f.recta(Punto{f.q["colafin"] * f.w, f.h})
		f.acabar(true)
	} else {
		f.vueltaEntera(e, 1, false)
	}
	f.asa("cola", Punto{f.w, f.h}, Punto{f.w, 0}, 0, f.enteroDe("fijas"))
	f.asa("colafin", Punto{0, f.h}, Punto{f.w, f.h}, 0, 1)
}

func (f *figura) triangulo() {
	f.deRectas(Punto{f.q["punta"] * f.w, 0}, Punto{f.w, f.h}, Punto{0, f.h})
	f.asa("punta", Punto{0, 0}, Punto{f.w, 0}, 0, 1)
}

func (f *figura) rombo() {
	y := f.q["medio"] * f.h
	f.deRectas(Punto{f.w / 2, 0}, Punto{f.w, y}, Punto{f.w / 2, f.h}, Punto{0, y})
	f.asa("medio", Punto{f.w, 0}, Punto{f.w, f.h}, 0, 1)
}

func (f *figura) trapecio() {
	izq := min(f.q["izquierda"], f.q["derecha"])
	f.deRectas(Punto{izq * f.w, 0}, Punto{f.q["derecha"] * f.w, 0}, Punto{f.w, f.h}, Punto{0, f.h})
	f.asa("izquierda", Punto{0, 0}, Punto{f.w, 0}, 0, 1)
	f.asa("derecha", Punto{0, 0}, Punto{f.w, 0}, 0, 1)
}

// # Con puntas

func (f *figura) poligono() {
	n, e, curva := f.lados(), f.toda(), f.q["curva"]
	paso := 2 * math.Pi / float64(n)
	f.empezar(e.a(0, 1))
	for i := 1; i <= n; i++ {
		f.abombada(e.a(paso*float64(i), 1), curva)
	}
	f.acabar(true)
	if f.hay("suave") {
		f.hecho[0] = f.hecho[0].redondear(func(int) float64 { return 1 })
	}
	f.asaDeCurva("curva", e.a(0, 1), e.a(paso, 1))
}

// asaDeCurva es la que abomba un lado: está en su medio, y va hacia fuera.
func (f *figura) asaDeCurva(param string, a, b Punto) {
	medio, fuera := entre(a, b, 0.5), por(deLado(menos(b, a)), -0.375)
	f.asa(param, menos(medio, fuera), mas(medio, fuera), -1, 1)
}

func (f *figura) estrella() {
	n, e, radio := f.lados(), f.toda(), f.q["radio"]
	paso := math.Pi / float64(n)
	f.empezar(e.a(0, 1))
	for i := range n {
		f.abombada(e.a(paso*float64(2*i+1), radio), f.q["derecha"])
		f.abombada(e.a(paso*float64(2*i+2), 1), f.q["izquierda"])
	}
	f.acabar(true)
	punta, dentro := e.a(0, 1), e.a(paso, radio)
	if f.q["redondeo"] > 0 || f.q["redondeo2"] > 0 {
		f.hecho[0] = f.hecho[0].redondear(func(i int) float64 {
			if i%2 == 0 {
				return f.q["redondeo"]
			}
			return f.q["redondeo2"]
		})
	}
	f.asa("radio", e.a(paso, 0), e.a(paso, 1), 0, 1)
	f.asa("redondeo", punta, entre(punta, dentro, 0.5), 0, 1)
	f.asa("redondeo2", dentro, entre(dentro, e.a(2*paso, 1), 0.5), 0, 1)
	if f.q["derecha"] != 0 || f.q["izquierda"] != 0 {
		f.asaDeCurva("derecha", punta, dentro)
		f.asaDeCurva("izquierda", e.a(-paso, radio), punta)
	}
}

func (f *figura) estrellaDoble() {
	n, e, radio := 2*f.lados(), f.toda(), f.q["radio"]
	paso := math.Pi / float64(n)
	puntos := make([]Punto, 0, 2*n)
	for i := range n {
		fuera := 1.0
		if i%2 == 1 {
			fuera = f.q["radio2"]
		}
		puntos = append(puntos, e.a(paso*float64(2*i), fuera), e.a(paso*float64(2*i+1), radio))
	}
	f.deRectas(puntos...)
	f.asa("radio", e.a(paso, 0), e.a(paso, 1), 0, 1)
	f.asa("radio2", e.a(2*paso, 0), e.a(2*paso, 1), 0, 1)
}

// estrellaCuadrada tiene brazos de punta plana: de cada lado de un polígono queda un trozo, que entra
// derecho hasta encontrarse con el de al lado.
func (f *figura) estrellaCuadrada() {
	n := f.lados()
	paso := 2 * math.Pi / float64(n)
	medio := (1 - f.q["corte"]) * math.Sin(paso/2)
	pon := func(i int, u, v float64) Punto { // u, de lado; v, hacia fuera
		s, c := math.Sincos(paso * float64(i))
		return Punto{c*u + s*v, s*u - c*v}
	}
	puntos := make([]Punto, 0, 3*n)
	hondo := medio / math.Tan(paso/2)
	for i := range n {
		puntos = append(puntos, pon(i, -medio, math.Cos(paso/2)), pon(i, medio, math.Cos(paso/2)), pon(i, medio, hondo))
	}
	sitio := encajar(puntos, f.w, f.h)
	for i := range puntos {
		puntos[i] = sitio(puntos[i])
	}
	f.deRectas(puntos...)
	lado := math.Sin(paso / 2)
	f.asa("corte", sitio(pon(0, lado, math.Cos(paso/2))), sitio(pon(0, 0, math.Cos(paso/2))), 0, 1)
}

// encajar lleva unos puntos a una caja, estirándolos para que la llenen.
func encajar(puntos []Punto, w, h float64) func(Punto) Punto {
	a, b := Punto{math.Inf(1), math.Inf(1)}, Punto{math.Inf(-1), math.Inf(-1)}
	for _, p := range puntos {
		for i := range p {
			a[i], b[i] = min(a[i], p[i]), max(b[i], p[i])
		}
	}
	return func(p Punto) Punto {
		return Punto{(p[0] - a[0]) / max(1e-12, b[0]-a[0]) * w, (p[1] - a[1]) / max(1e-12, b[1]-a[1]) * h}
	}
}

// # Redondas

// vueltas son los radianes desde donde empieza hasta donde acaba, que es una vuelta entera si es el mismo
// sitio.
func (f *figura) desdeHasta() (de, a float64) {
	total := math.Mod(f.q["fin"]-f.q["inicio"], 360)
	if total <= 0 {
		total += 360
	}
	de = f.q["inicio"] * math.Pi / 180
	return de, de + total*math.Pi/180
}

// tarta es la rosquilla y la tarta: un trozo de disco, con su agujero.
func (f *figura) tarta() {
	e, radio := f.toda(), f.q["radio"]
	de, a := f.desdeHasta()
	switch entera := a-de > 2*math.Pi-1e-9; {
	case entera:
		f.vueltaEntera(e, 1, false)
		if radio > 0 {
			f.vueltaEntera(e, radio, true)
		}
	case radio > 0:
		f.arco(e, 1, de, a)
		f.arco(e, radio, a, de)
		f.acabar(true)
	default:
		f.arco(e, 1, de, a)
		f.recta(e.a(0, 0))
		f.acabar(true)
	}
	f.asa("radio", e.a((de+a)/2, 0), e.a((de+a)/2, 1), 0, 1)
	f.asaDeGiro("inicio", e, 1)
	f.asaDeGiro("fin", e, 1)
}

func (f *figura) segmento() {
	e, giro := f.toda(), f.q["giro"]*math.Pi/180
	arriba, abajo := f.q["arriba"], min(1-f.q["arriba"], f.q["abajo"])
	alta, baja := math.Acos(1-2*arriba), math.Acos(2*abajo-1)
	f.arco(e, 1, giro+alta, giro+baja)
	f.arco(e, 1, giro+2*math.Pi-baja, giro+2*math.Pi-alta)
	f.acabar(true)
	f.asa("arriba", e.a(giro, 1), e.a(giro+math.Pi, 1), 0, 1)
	f.asa("abajo", e.a(giro+math.Pi, 1), e.a(giro, 1), 0, 1)
	f.asaDeGiro("giro", e, 0.5)
}

func (f *figura) luna() {
	arco := func(curva, de, a float64) {
		f.arco(elipse{f.w / 2, f.h / 2, curva * f.w / 2, f.h / 2}, 1, de, a)
	}
	arco(f.q["derecha"], 0, math.Pi)
	arco(f.q["izquierda"], math.Pi, 0)
	f.acabar(true)
	f.asa("izquierda", Punto{0, f.h / 2}, Punto{f.w, f.h / 2}, -1, 1)
	f.asa("derecha", Punto{0, f.h / 2}, Punto{f.w, f.h / 2}, -1, 1)
}

func (f *figura) engranaje() {
	n, e, radio := f.lados(), f.toda(), f.q["radio"]
	paso := 2 * math.Pi / float64(n)
	arriba, abajo := f.q["diente"]*paso/2, f.q["base"]*paso/2
	for i := range n {
		en := paso * float64(i)
		f.arco(e, 1, en-arriba, en+arriba)
		f.abombada(e.a(en+abajo, radio), f.q["curva"])
		f.arco(e, radio, en+abajo, en+paso-abajo)
		f.abombada(e.a(en+paso-arriba, 1), f.q["curva"])
	}
	f.acabar(true)
	if f.q["agujero"] > 0 {
		f.vueltaEntera(e, f.q["agujero"], true)
	}
	// El ancho de un diente, a lo largo del arco, se sigue con una recta: con pocos dientes no es la misma.
	f.asa("radio", e.a(paso/2, 0), e.a(paso/2, 1), 0, 1)
	f.asa("agujero", e.a(math.Pi, 0), e.a(math.Pi, 1), 0, 1)
	f.asaDeAncho("diente", e, 1, paso/2, arriba)
	f.asaDeAncho("base", e, radio, paso/2, abajo)
}

// asaDeAncho está en el borde del primer diente, y va por la cuerda de lo que puede ocupar.
func (f *figura) asaDeAncho(param string, e elipse, radio, hasta, ahora float64) {
	f.asas = append(f.asas, Asa{Param: param, En: e.a(ahora, radio), Desde: e.a(0, radio), Hasta: e.a(hasta, radio), V1: 1})
}

func (f *figura) nube() {
	n, e, radio := f.lados(), f.toda(), f.q["radio"]
	medio := math.Pi / float64(n)
	cuerda, hondo := radio*math.Sin(medio), radio*math.Cos(medio)
	saca := 1 - hondo
	r := (cuerda*cuerda + saca*saca) / (2 * saca)
	abre := math.Atan2(cuerda, hondo-(1-r))
	for i := range n {
		hacia := 2 * medio * float64(i)
		c := e.a(hacia, 1-r)
		f.arco(elipse{c[0], c[1], e.rx * r, e.ry * r}, 1, hacia-abre, hacia+abre)
	}
	f.acabar(true)
	f.asa("radio", e.a(medio, 0), e.a(medio, 1), 0, 1)
}

func (f *figura) gota() {
	bola := f.q["bola"] * f.h
	if f.hay("fijas") {
		bola = min(f.h, f.q["bola"]*f.lado)
	}
	alto := f.h - bola
	punta, asa, dobla := Punto{f.q["punta"] * f.w, 0}, f.q["curva"]*alto, f.q["doblez"]
	// Los dos lados llegan a la punta por el mismo sitio: doblada, es una llama.
	llega := Punto{punta[0] + dobla*f.w/2, asa/2 + math.Abs(dobla)*alto/4}
	f.empezar(punta)
	f.curva(llega, Punto{f.w, alto - asa}, Punto{f.w, alto})
	f.arco(elipse{f.w / 2, alto, f.w / 2, bola}, 1, math.Pi/2, 3*math.Pi/2)
	f.curva(Punto{0, alto - asa}, llega, punta)
	f.acabar(true)
	f.asa("bola", Punto{f.w / 2, f.h}, Punto{f.w / 2, 0}, 0, f.enteroDe("fijas"))
	f.asa("punta", Punto{0, 0}, Punto{f.w, 0}, 0, 1)
	f.asa("curva", Punto{f.w, alto}, Punto{f.w, 0}, 0, 1)
	f.asa("doblez", Punto{0, alto / 2}, Punto{f.w, alto / 2}, -1, 1)
}

func (f *figura) corazon() {
	hondo := 0.5 * f.q["lobulos"]
	ancho := 0.2 + hondo*0.55
	en := func(x, y float64) Punto { return Punto{x * f.w, y * f.h} }
	f.empezar(en(0.5, hondo))
	f.curva(en(0.54, hondo*0.45), en(0.62, 0), en(0.755, 0))
	f.curva(en(0.89, 0), en(1, ancho*0.45), en(1, ancho))
	f.curva(en(1, ancho+(1-ancho)*0.36), en(0.68, 1-(1-ancho)*0.3), en(0.5, 1))
	f.curva(en(0.32, 1-(1-ancho)*0.3), en(0, ancho+(1-ancho)*0.36), en(0, ancho))
	f.curva(en(0, ancho*0.45), en(0.11, 0), en(0.245, 0))
	f.curva(en(0.38, 0), en(0.46, hondo*0.45), en(0.5, hondo))
	f.acabar(true)
	f.asa("lobulos", en(0.5, 0), en(0.5, 0.5), 0, 1)
}

// # Las que no son una forma

// espiral se hace en un círculo de radio uno, y sale del centro.
func (f *figura) espiral() {
	vueltas := f.q["vueltas"]
	if vueltas <= 0 {
		return
	}
	estilo := int(f.q["estilo"])
	switch estilo {
	case model.EspiralSemicirculos, model.EspiralDoble, model.EspiralAurea:
		f.deArcos(estilo, vueltas)
	case model.EspiralExacta:
		f.arquimedes(vueltas)
	default:
		f.porRadios(estilo == model.EspiralDecreciente, vueltas)
	}
	f.acabar(false)
	e := f.toda()
	giro := func(p Punto) Punto {
		if f.hay("izquierdas") {
			p[0] = -p[0]
		}
		return e.en(p)
	}
	f.hecho = f.hecho.a(giro)
	if estilo != model.EspiralSemicirculos && estilo != model.EspiralDoble && estilo != model.EspiralAurea {
		f.asa("radio", giro(Punto{}), giro(Punto{0, -1}), 0, 1)
	}
}

var unidad = elipse{0, 0, 1, 1}

// nudoPolar es uno de una espiral: su giro y su radio, y cuánto crece por radián.
type nudoPolar struct{ giro, radio, crece float64 }

func (f *figura) porNudos(n []nudoPolar, exacta bool) {
	for i, k := range n {
		p := unidad.a(k.giro, k.radio)
		if i == 0 {
			f.empezar(p)
			continue
		}
		if f.hay("picos") {
			f.recta(p)
			continue
		}
		a, abre := n[i-1], k.giro-n[i-1].giro
		asa := func(q nudoPolar, sentido float64) Punto {
			sen, cos := math.Sincos(q.giro)
			tangente, sale := Punto{cos, sen}, Punto{sen, -cos}
			en := unidad.a(q.giro, q.radio)
			if exacta { // la derivada de verdad
				return mas(en, por(mas(por(tangente, q.radio), por(sale, q.crece)), sentido*abre/3))
			}
			return mas(en, por(tangente, sentido*q.radio*4/3*math.Tan(abre/4)))
		}
		f.curva(asa(a, 1), asa(k, -1), p)
	}
}

// porRadios va de fuera adentro, un arco cada tantos grados, y cada uno con su radio.
func (f *figura) porRadios(decrece bool, vueltas float64) {
	arco := max(5, f.q["arco"]) * math.Pi / 180
	total := vueltas * 2 * math.Pi
	dentro := f.q["radio"]
	radio := func(giro float64) float64 {
		if !decrece {
			return dentro + (1-dentro)*(1-giro/total)
		}
		veces := giro / (2 * math.Pi)
		if f.hay("porarco") {
			veces = giro / arco
		}
		return max(dentro, math.Pow(1-f.q["caida"], veces))
	}
	var n []nudoPolar
	for giro := 0.0; ; giro += arco {
		giro = min(giro, total)
		n = append(n, nudoPolar{giro: -giro, radio: radio(giro)})
		if giro >= total-1e-9 || len(n) > 4*model.MaxVueltas*18 {
			break
		}
	}
	// Se dibuja hacia fuera, como un reloj, y acaba arriba.
	for i, j := 0, len(n)-1; i < j; i, j = i+1, j-1 {
		n[i], n[j] = n[j], n[i]
	}
	if decrece && f.hay("tapon") && n[0].radio > 0 {
		f.arco(unidad, n[0].radio, n[0].giro-2*math.Pi, n[0].giro)
		f.acabar(true)
	}
	f.porNudos(n, false)
}

// arquimedes es la espiral de verdad: crece lo mismo en cada grado, o más al principio o al final si está
// sesgada.
func (f *figura) arquimedes(vueltas float64) {
	porVuelta := max(3, f.q["divisiones"])
	total := vueltas * 2 * math.Pi
	cuantos := int(math.Ceil(vueltas*porVuelta - 1e-9))
	dentro, sesgo := f.q["radio"], math.Pow(4, f.q["sesgo"])
	n := make([]nudoPolar, 0, cuantos+1)
	for i := range cuantos + 1 {
		t := min(1, float64(i)/(vueltas*porVuelta))
		crece := 0.0
		if t > 0 || sesgo == 1 {
			crece = sesgo * math.Pow(t, sesgo-1)
		}
		n = append(n, nudoPolar{giro: t*total - total, radio: dentro + (1-dentro)*math.Pow(t, sesgo), crece: (1 - dentro) * crece / total})
	}
	f.porNudos(n, true)
}

// deArcos son las de arcos de círculo: los de media vuelta, que cada uno mide el doble que el de antes, y
// los de cuarto, que siguen a Fibonacci.
func (f *figura) deArcos(estilo int, vueltas float64) {
	arco := math.Pi
	if estilo == model.EspiralAurea {
		arco = math.Pi / 2
	}
	var centro Punto
	radio, antes := 0.5, 0.0
	giro, queda := 3*math.Pi/2, vueltas*2*math.Pi
	f.empezar(Punto{})
	centro = Punto{0.5, 0}
	if estilo == model.EspiralAurea {
		radio = 1
		centro = Punto{1, 0}
	}
	for queda > 1e-9 {
		if f.hay("picos") {
			f.recta(elipse{centro[0], centro[1], radio, radio}.a(giro+min(arco, queda), 1))
		} else {
			f.arco(elipse{centro[0], centro[1], radio, radio}, 1, giro, giro+min(arco, queda))
		}
		giro, queda = giro+arco, queda-arco
		// El centro del que viene está en la misma recta: la curva pasa de uno a otro sin quiebro.
		nuevo := 2 * radio
		if estilo == model.EspiralAurea {
			nuevo = radio + antes
			antes = radio
		} else if radio == 0.5 {
			nuevo = 1.5
		}
		fin := elipse{centro[0], centro[1], radio, radio}.a(giro, 1)
		centro = mas(fin, por(rumbo(menos(centro, fin)), nuevo))
		radio = nuevo
	}
	f.acabar(false)
	if estilo == model.EspiralDoble {
		f.conSuGemela()
	}
	f.enElCirculo()
}

// conSuGemela le pone delante la misma girada media vuelta: las dos salen del centro.
func (f *figura) conSuGemela() {
	n := f.hecho[0].Nudos
	todos := make([]Nudo, 0, 2*len(n)-1)
	for i := len(n) - 1; i > 0; i-- {
		todos = append(todos, Nudo{P: por(n[i].P, -1), Antes: por(n[i].Despues, -1), Despues: por(n[i].Antes, -1), Clase: n[i].Clase})
	}
	centro := n[0]
	centro.Antes = por(centro.Despues, -1)
	f.hecho[0].Nudos = append(append(todos, centro), n[1:]...)
}

// enElCirculo la reduce, sin deformarla, hasta que quepa en el de radio uno.
func (f *figura) enElCirculo() {
	// Las rectas están hechas a píxeles, y aquí aún no los hay: sirven de sobra para lo que mide.
	a, b := Punto{math.Inf(1), math.Inf(1)}, Punto{math.Inf(-1), math.Inf(-1)}
	for _, c := range f.hecho {
		for _, p := range c.rectas() {
			for i, v := range p.Punto {
				a[i], b[i] = min(a[i], v), max(b[i], v)
			}
		}
	}
	medio, mide := entre(a, b, 0.5), max(1e-12, max(b[0]-a[0], b[1]-a[1])/2)
	f.hecho = f.hecho.a(func(p Punto) Punto { return por(menos(p, medio), 1/mide) })
}

func (f *figura) gato() {
	en := func(x, y float64) Punto { return Punto{x * f.w, y * f.h} }
	f.empezar(en(0.06, 0.02))
	f.curva(en(0.08, 0), en(0.28, 0.12), en(0.36, 0.2))
	f.curva(en(0.45, 0.17), en(0.55, 0.17), en(0.64, 0.2))
	f.curva(en(0.72, 0.12), en(0.92, 0), en(0.94, 0.02))
	f.curva(en(0.98, 0.12), en(1, 0.35), en(1, 0.55))
	f.curva(en(1, 0.85), en(0.75, 1), en(0.5, 1))
	f.curva(en(0.25, 1), en(0, 0.85), en(0, 0.55))
	f.curva(en(0, 0.35), en(0.02, 0.12), en(0.06, 0.02))
	f.acabar(true)
	for _, x := range []float64{0.28, 0.72} {
		f.vueltaEntera(elipse{x * f.w, 0.54 * f.h, 0.055 * f.w, 0.085 * f.h}, 1, true)
	}
	f.empezar(en(0.44, 0.7))
	f.curva(en(0.46, 0.78), en(0.54, 0.78), en(0.56, 0.7))
	f.curva(en(0.54, 0.68), en(0.46, 0.68), en(0.44, 0.7))
	f.acabar(true)
}

func (f *figura) qr() {
	nivel := int(f.q["nivel"])
	c, err := codigos.QR(f.texto, nivel)
	// Lo que no cabe resistiendo tanto cabe resistiendo menos: una receta que vale se puede pintar siempre.
	for ; err != nil && nivel > 0; nivel-- {
		c, err = codigos.QR(f.texto, nivel-1)
	}
	if err != nil {
		f.err = err
		return
	}
	dentro := func(x, y int) bool { return x >= 0 && y >= 0 && x < c.Ancho && y < c.Alto && c.Oscuro(x, y) }
	f.hecho = bordear(c.Ancho, c.Alto, dentro).a(func(p Punto) Punto {
		return Punto{p[0] * f.w / float64(c.Ancho), p[1] * f.h / float64(c.Alto)}
	})
}

// bordear son las líneas que rodean unos cuadros: los de fuera como un reloj, y los agujeros al revés.
func bordear(ancho, alto int, dentro func(x, y int) bool) Camino {
	type lado struct{ x, y, hacia int } // sale de la esquina (x, y): 0 este, 1 sur, 2 oeste, 3 norte
	pasos := [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	// es dice si ese lado es borde: a su derecha hay y a su izquierda no.
	es := func(l lado) bool {
		d := [4][2]int{{0, 0}, {-1, 0}, {-1, -1}, {0, -1}}[l.hacia]
		i := [4][2]int{{0, -1}, {0, 0}, {-1, 0}, {-1, -1}}[l.hacia]
		return dentro(l.x+d[0], l.y+d[1]) && !dentro(l.x+i[0], l.y+i[1])
	}
	visto := map[lado]bool{}
	var l lapiz
	for y := range alto {
		for x := range ancho {
			empieza := lado{x, y, 0}
			if !es(empieza) || visto[empieza] {
				continue
			}
			for va, antes := empieza, -1; !visto[va]; {
				visto[va] = true
				p := Punto{float64(va.x), float64(va.y)}
				switch {
				case antes < 0:
					l.empezar(p)
				case antes != va.hacia:
					l.recta(p)
				}
				antes = va.hacia
				va.x, va.y = va.x+pasos[va.hacia][0], va.y+pasos[va.hacia][1]
				for _, gira := range []int{1, 0, 3} { // primero, hacia dentro: dos cuadros de esquina van sueltos
					if s := (lado{va.x, va.y, (antes + gira) % 4}); es(s) {
						va = s
						break
					}
				}
			}
			l.acabar(true)
		}
	}
	return l.hecho
}
