// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"image"
	"math"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// porPuntos es un camino que pasa por esos puntos.
func porPuntos(cerrada bool, p ...Punto) Camino {
	var l lapiz
	for i, x := range p {
		if i == 0 {
			l.empezar(x)
		} else {
			l.recta(x)
		}
	}
	l.acabar(cerrada)
	return l.hecho
}

func conLinea(mas func(*Linea)) *Linea {
	l := &Linea{Grosor: 10, Inglete: model.IngleteDeSiempre, Talla1: 1, Talla2: 1}
	if mas != nil {
		mas(l)
	}
	return l
}

func conFlecha(talla float64) *Linea {
	return conLinea(func(l *Linea) { l.Punta2, l.Talla2 = model.PuntaFlecha, talla })
}

func pintada(c Camino, mas func(*Linea)) float64 {
	_, l, _ := ocupa(Dibujar(c, false, conLinea(mas)))
	return l
}

var (
	tumbada  = porPuntos(false, Punto{20, 50}, Punto{120, 50})
	cuadrado = porPuntos(true, Punto{50, 50}, Punto{150, 50}, Punto{150, 150}, Punto{50, 150})
	codo     = porPuntos(false, Punto{50, 150}, Punto{50, 50}, Punto{150, 50})
	circulo  = func() Camino {
		var l lapiz
		l.vueltaEntera(elipse{200, 200, 100, 100}, 1, false)
		return l.hecho
	}()
)

// Lo que mide una línea es su largo por su grosor, más sus remates y sus esquinas.
func TestLoQueOcupaUnaLinea(t *testing.T) {
	remate := func(r int) func(*Linea) { return func(l *Linea) { l.Remate = r } }
	union := func(u int) func(*Linea) { return func(l *Linea) { l.Union = u } }
	agudo := porPuntos(false, Punto{50, 50}, Punto{150, 50}, Punto{50, 60})
	pico := math.Atan2(10, 100) // el ángulo que hace
	for _, c := range []struct {
		que    string
		c      Camino
		con    func(*Linea)
		es     float64
		margen float64
	}{
		{"recta", tumbada, nil, 1000, 0.5},
		{"con remates redondos", tumbada, remate(model.RemateRedondo), 1000 + math.Pi*25, 1},
		{"con remates cuadrados", tumbada, remate(model.RemateCuadrado), 1100, 0.5},
		{"cuadrado en inglete", cuadrado, nil, 4000, 0.5},
		{"cuadrado de esquinas redondas", cuadrado, union(model.UnionRedonda), 4000 - 4*(25-math.Pi*25/4), 0.7},
		{"cuadrado de esquinas en bisel", cuadrado, union(model.UnionBisel), 4000 - 4*12.5, 0.5},
		{"círculo", circulo, nil, 2 * math.Pi * 100 * 10, 5},
		{"inglete que se corta", agudo, nil, pintada(agudo, union(model.UnionBisel)), 0.1},
		{"inglete que cabe", agudo, func(l *Linea) { l.Inglete = 30 }, pintada(agudo, union(model.UnionBisel)) + 25*math.Cos(pico/2)*math.Cos(pico/2)/math.Tan(pico/2), 1},
	} {
		cerca(t, c.que, pintada(c.c, c.con), c.es, c.margen)
	}
}

// Los trozos de una línea se pisan, y no se nota: en el borde de una curva cada píxel tapa lo que es.
func TestElBordeDeUnaCurvaEsLiso(t *testing.T) {
	d := Dibujar(circulo, false, conLinea(nil))
	caja := d.Caja()
	if caja != image.Rect(95, 95, 305, 305) {
		t.Error("ocupa", caja)
	}
	p := d.Pintor(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		f, _ := p.Fila(y)
		for i, v := range f.Linea {
			r := math.Hypot(float64(caja.Min.X+i)+0.5-200, float64(y)+0.5-200)
			es := max(0, min(1, 105.5-r)) * max(0, min(1, r-94.5))
			if math.Abs(float64(v)-es) > 0.12 {
				t.Fatalf("en (%d, %d) tapa %g y es %g", caja.Min.X+i, y, v, es)
			}
		}
	}
}

// La de dentro no se sale del relleno, y la de fuera no lo pisa.
func TestPorDentroYPorFuera(t *testing.T) {
	lado := func(l int) (relleno, linea, ambos float64) {
		return ocupa(Dibujar(cuadrado, false, conLinea(func(x *Linea) { x.Lado = l })))
	}
	r, l, a := lado(model.LadoCentro)
	cerca(t, "relleno", r, 10000, 0.5)
	cerca(t, "en el centro", l, 4000, 0.5)
	cerca(t, "la mitad está dentro", a, 10000-90*90, 0.5)
	_, l, a = lado(model.LadoDentro)
	cerca(t, "por dentro", l, 10000-80*80, 0.5)
	cerca(t, "toda está dentro", a, l, 0.01)
	_, l, a = lado(model.LadoFuera)
	cerca(t, "por fuera", l, 120*120-10000, 0.5)
	cerca(t, "ninguna está dentro", a, 0, 0.01)
	// En una abierta no hay dentro ni fuera.
	cerca(t, "abierta", pintada(tumbada, func(x *Linea) { x.Lado = model.LadoDentro }), 1000, 0.5)
}

// tramos son los trozos seguidos de lo pintado en una fila: dónde empieza y dónde acaba cada uno.
func tramosDe(d *Dibujo, y, x0, x1 int) (t [][2]int) {
	f, hay := d.Pintor(image.Rect(x0, y, x1, y+1)).Fila(y)
	if !hay {
		return nil
	}
	for i, v := range f.Linea {
		if v < 0.5 {
			continue
		}
		if n := len(t) - 1; n >= 0 && t[n][1] == x0+i {
			t[n][1]++
		} else {
			t = append(t, [2]int{x0 + i, x0 + i + 1})
		}
	}
	return t
}

func TestRayas(t *testing.T) {
	con := func(cuadra bool, fase float64, r ...float64) func(*Linea) {
		return func(l *Linea) { l.Rayas, l.Cuadra, l.Fase = r, cuadra, fase }
	}
	iguales := func(que string, sale [][2]int, son ...[2]int) {
		t.Helper()
		if len(sale) != len(son) {
			t.Errorf("%s: sale %v y es %v", que, sale, son)
			return
		}
		for i := range son {
			if sale[i] != son[i] {
				t.Errorf("%s: sale %v y es %v", que, sale, son)
				return
			}
		}
	}
	en := func(mas func(*Linea)) [][2]int { return tramosDe(Dibujar(tumbada, false, conLinea(mas)), 50, 0, 200) }
	iguales("raya y hueco", en(con(false, 0, 2, 1)), [2]int{20, 40}, [2]int{50, 70}, [2]int{80, 100}, [2]int{110, 120})
	iguales("corrida una", en(con(false, 1, 2, 1)), [2]int{20, 30}, [2]int{40, 60}, [2]int{70, 90}, [2]int{100, 120})
	iguales("corrida al revés", en(con(false, -1, 2, 1)), [2]int{30, 50}, [2]int{60, 80}, [2]int{90, 110})
	iguales("raya larga y corta", en(con(false, 0, 3, 1, 1, 1)), [2]int{20, 50}, [2]int{60, 70}, [2]int{80, 110})
	// Cuadrada, empieza y acaba con una raya entera: 2+1+2+1+2+1+2 = 11 en 10, un poco encogidas.
	cuadra := en(con(true, 0, 2, 1))
	if len(cuadra) != 4 || cuadra[0][0] != 20 || cuadra[3][1] != 120 || cuadra[0][1]-20 != 120-cuadra[3][0] {
		t.Error("cuadrada sale", cuadra)
	}
	// En un cuadrado, cada esquina tiene media raya a cada lado: arriba se ve igual del derecho y del revés.
	for y := 45; y < 55; y += 3 {
		arriba := tramosDe(Dibujar(cuadrado, false, conLinea(con(true, 0, 1.5, 1.2))), y, 0, 200)
		for i, a := range arriba {
			b := arriba[len(arriba)-1-i]
			if d := a[0] + b[1] - 200; len(arriba) < 3 || d < -1 || d > 1 {
				t.Errorf("a la altura %d no es simétrica: %v", y, arriba)
			}
		}
	}
	// Un punto es una raya que no mide nada con el remate redondo; en llano, no se ve.
	puntos := func(remate int) func(*Linea) {
		return func(l *Linea) { l.Rayas, l.Cuadra, l.Remate = []float64{0, 2}, true, remate }
	}
	cerca(t, "puntos", pintada(tumbada, puntos(model.RemateRedondo)), 6*math.Pi*25, 6)
	cerca(t, "puntos en las esquinas", pintada(cuadrado, puntos(model.RemateRedondo)), 20*math.Pi*25, 20)
	cerca(t, "puntos cuadrados", pintada(tumbada, puntos(model.RemateCuadrado)), 600, 1)
	cerca(t, "puntos sin remate", pintada(tumbada, puntos(model.RemateLlano)), 0, 0.01)
	cerca(t, "alrededor de un círculo", pintada(circulo, puntos(model.RemateRedondo)), 31*math.Pi*25, 30)
	// Tan menudas que no se verían: seguida.
	cerca(t, "menudas", pintada(tumbada, con(false, 0, 1e-5, 1e-5)), 1000, 0.5)
}

// En las esquinas de una cerrada, la última raya y la primera son la misma: hay esquina, y no dos cabos.
func TestLaRayaDeLaPrimeraEsquina(t *testing.T) {
	d := Dibujar(cuadrado, false, conLinea(func(l *Linea) { l.Rayas, l.Cuadra = []float64{2, 2}, true }))
	for _, p := range []image.Point{{45, 45}, {154, 45}, {154, 154}, {45, 154}} {
		if f, hay := d.Pintor(image.Rect(p.X, p.Y, p.X+1, p.Y+1)).Fila(p.Y); !hay || f.Linea[0] < 0.99 {
			t.Error("falta el pico de la esquina", p)
		}
	}
}

func TestPuntas(t *testing.T) {
	const y = 50
	con := func(clase int, fuera bool) *Dibujo {
		return Dibujar(tumbada, false, conLinea(func(l *Linea) { l.Punta2, l.Talla2, l.PuntaFuera = clase, 1, fuera }))
	}
	for clase := model.PuntaFlecha; clase < model.NumPuntas; clase++ {
		// Un pico no llena su último píxel.
		seguidos := func(sale, es int) bool { return sale == es || sale == es-1 }
		dentro, fuera := tramosDe(con(clase, false), y, 0, 300), tramosDe(con(clase, true), y, 0, 300)
		if clase == model.PuntaCola {
			dentro[len(dentro)-1][1] -= 15 // lo que sale el pico de detrás de una cola
		}
		// Hueca, el agujero parte la fila; el principio y el final son los mismos.
		if dentro[0][0] != 20 || !seguidos(dentro[len(dentro)-1][1], 120) {
			t.Errorf("la %d, dentro, va por %v", clase, dentro)
		}
		if largo := int(puntas[clase].largo * 10); fuera[0][0] != 20 || clase != model.PuntaCola && !seguidos(fuera[len(fuera)-1][1], 120+largo) {
			t.Errorf("la %d, fuera, va por %v", clase, fuera)
		}
	}
	cerca(t, "una flecha", pintada(tumbada, func(l *Linea) { l.Punta2 = model.PuntaFlecha }), 720+30*35/2-2*10, 1)
	cerca(t, "el doble de grande", pintada(tumbada, func(l *Linea) { l.Punta2, l.Talla2 = model.PuntaCuadrada, 2 }), 700+3600-300, 1)
	// Las dos a la vez, y cada una a su lado.
	d := Dibujar(tumbada, false, conLinea(func(l *Linea) { l.Punta1, l.Punta2, l.Talla1 = model.PuntaCuadrada, model.PuntaBarra, 0.4 }))
	alto := func(x int) (n int) {
		for y := range 100 {
			if f, hay := d.Pintor(image.Rect(x, y, x+1, y+1)).Fila(y); hay && f.Linea[0] > 0.5 {
				n++
			}
		}
		return n
	}
	if a, b, c := alto(25), alto(70), alto(115); a != 12 || b != 10 || c != 40 {
		t.Errorf("miden %d, %d y %d", a, b, c)
	}
	// Las cerradas no tienen cabos donde ponerlas, y en una más corta que su punta solo queda ella.
	cerca(t, "cerrada", pintada(cuadrado, func(l *Linea) { l.Punta1, l.Punta2 = model.PuntaFlecha, model.PuntaFlecha }), 4000, 0.5)
	corta := porPuntos(false, Punto{20, 50}, Punto{25, 50})
	cerca(t, "corta", pintada(corta, func(l *Linea) { l.Punta2 = model.PuntaCuadrada }), 900, 0.5)
}

// En una curva, la punta mira hacia donde llega la línea, y con rayas sigue entera.
func TestLaPuntaMiraHaciaDondeVa(t *testing.T) {
	d := Dibujar(codo, false, conLinea(func(l *Linea) { l.Punta1, l.Rayas = model.PuntaFlecha, []float64{1, 3} }))
	caja := d.Caja()
	if caja.Max.Y != 150 {
		t.Error("la de abajo no llega a su sitio:", caja)
	}
	f, _ := d.Pintor(image.Rect(0, 122, 200, 123)).Fila(122)
	ancho := 0.0
	for _, v := range f.Linea {
		ancho += float64(v)
	}
	cerca(t, "su base", ancho, 32, 1)

	// Mira hacia donde llega desde donde la corta, y no hacia donde va en su último trozo.
	rumbos := func(c Camino, talla float64) Punto {
		x := trazo{l: conFlecha(talla), medio: 5}
		rectas := c[0].rectas()
		p := make([]paso, 0, len(rectas))
		for i, m := range rectas {
			if i > 0 {
				x.total += largoDe(menos(m.Punto, p[i-1].Punto))
			}
			p = append(p, paso{Punto: m.Punto, va: x.total})
		}
		x.d = &Dibujo{}
		x.conPuntas(p)
		// De los tres vértices, cada uno está en dos lados: lo que hay de su centro al pico.
		pico, centro := c[0].Nudos[len(c[0].Nudos)-1].P, Punto{}
		for _, l := range x.d.lados {
			centro = mas(centro, por(mas(Punto{l.x, l.y}, Punto{l.x + (l.fin-l.y)*l.por, l.fin}), 1.0/6))
		}
		return rumbo(menos(pico, centro))
	}
	gancho := porPuntos(false, Punto{20, 50}, Punto{120, 50}, Punto{120, 60})
	es := rumbo(Punto{18, 10})
	if r := rumbos(gancho, 1); math.Abs(r[0]-es[0])+math.Abs(r[1]-es[1]) > 1e-9 {
		t.Errorf("la punta de un gancho mira a %v y es %v", r, es)
	}
	// Más larga que la línea, de su principio a su final.
	es = rumbo(Punto{100, 10})
	if r := rumbos(gancho, 9); math.Abs(r[0]-es[0])+math.Abs(r[1]-es[1]) > 1e-9 {
		t.Errorf("la de una más corta mira a %v y es %v", r, es)
	}
}

// Con lo que se aprieta, el grosor cambia a lo largo: en cuña ocupa la mitad.
func TestLoQueSeAprieta(t *testing.T) {
	p := una("", params{"lineatinta": 1, "grosor": 0.01})
	p.Puntos = []float64{0, 0, 1, 1}
	l, hay := LineaDe(p, 1000)
	if !hay || l.Grosor != 10 {
		t.Fatalf("la línea es %+v", l)
	}
	_, ocupada, _ := ocupa(Dibujar(tumbada, false, &l))
	cerca(t, "en cuña", ocupada, 500, 3)
	// También dentro de una recta: en huso, sale de nada, llega a todo y se queda en nada.
	huso := *p
	huso.Puntos = []float64{0, 0, 0.5, 1, 1, 0}
	otra, _ := LineaDe(&huso, 1000)
	_, ocupada, _ = ocupa(Dibujar(tumbada, false, &otra))
	cerca(t, "en huso", ocupada, 500, 6)
	d := Dibujar(tumbada, false, &l)
	for _, c := range []struct{ x, alto int }{{45, 3}, {70, 5}, {95, 8}} {
		n := 0
		for y := range 100 {
			if f, hay := d.Pintor(image.Rect(c.x, y, c.x+1, y+1)).Fila(y); hay && f.Linea[0] > 0.4 {
				n++
			}
		}
		if n < c.alto-1 || n > c.alto+1 {
			t.Errorf("en %d mide %d", c.x, n)
		}
	}
	for x, y := range map[float64]float64{-1: 0.2, 0: 0.2, 0.25: 0.6, 0.5: 1, 0.75: 0.5, 1: 0, 2: 0} {
		cerca(t, "en la curva", enLaCurva([]float64{0, 0.2, 0.5, 1, 1, 0}, x), y, 1e-12)
	}
}

func TestLineaDeUnaCapa(t *testing.T) {
	q := params{
		"lineatinta": 1, "grosor": 0.02, "remate": 1, "union": 2, "lado": 1, "fase": 0.5, "cuadra": 1, "punta1": 3, "punta2": 4,
		"talla2": 2, "puntafuera": 1, "raya1": 0, "hueco1": 2, "raya3": 1,
	}
	l, hay := LineaDe(una("", q), 500)
	if !hay || l.Grosor != 10 || l.Remate != 1 || l.Union != 2 || l.Lado != 1 || l.Fase != 0.5 || !l.Cuadra ||
		l.Punta1 != 3 || l.Punta2 != 4 || l.Talla1 != 1 || l.Talla2 != 2 || !l.PuntaFuera || l.Inglete != model.IngleteDeSiempre {
		t.Errorf("la línea es %+v", l)
	}
	if len(l.Rayas) != 4 || l.Rayas[0] != 0 || l.Rayas[1] != 2 || l.Rayas[2] != 1 || l.Rayas[3] != 0 {
		t.Error("sus rayas son", l.Rayas)
	}
	q["inglete"], q["hueco1"] = 9, 0
	if l, _ = LineaDe(una("", q), 500); l.Rayas != nil || l.Inglete != 9 {
		t.Errorf("sin huecos va seguida: %+v", l)
	}
	for que, q := range map[string]params{"sin color": {"grosor": 0.1}, "sin grosor": {"lineatinta": 1}} {
		if _, hay := LineaDe(una("", q), 500); hay {
			t.Error(que, "no hay línea")
		}
	}
}

// Un agujero lo es porque va al revés, o, si se pide, porque se cruza dos veces.
func TestReglaDeRelleno(t *testing.T) {
	var l lapiz
	l.vueltaEntera(elipse{100, 100, 80, 80}, 1, false)
	l.vueltaEntera(elipse{100, 100, 40, 40}, 1, false)
	igual, _, _ := ocupa(Dibujar(l.hecho, false, nil))
	par, _, _ := ocupa(Dibujar(l.hecho, true, nil))
	cerca(t, "los dos hacia el mismo lado", igual, math.Pi*6400, 25)
	cerca(t, "por pares", par, math.Pi*4800, 25)
}

// Medio píxel tapa medio, y lo que se sale del trozo que se pide no cuenta.
func TestLoQueTapaCadaPixel(t *testing.T) {
	d := Dibujar(porPuntos(true, Punto{1.5, 1.25}, Punto{4, 1.25}, Punto{4, 3}, Punto{1.5, 3}), false, nil)
	p := d.Pintor(image.Rect(0, 0, 3, 4))
	quiere := [][]float32{nil, {0, 0.375, 0.75}, {0, 0.5, 1}, nil}
	for y, es := range quiere {
		f, hay := p.Fila(y)
		if hay != (es != nil) {
			t.Fatalf("la fila %d: %v", y, hay)
		}
		for x := range es {
			if f.Relleno[x] != es[x] {
				t.Errorf("(%d, %d) tapa %g y es %g", x, y, f.Relleno[x], es[x])
			}
		}
	}
	if r := (&Dibujo{}).Caja(); !r.Empty() {
		t.Error("nada ocupa", r)
	}
}
