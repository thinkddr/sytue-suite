// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"errors"
	"image"
	"math"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func figuraEnMarco(cual string, q Params) model.Paso {
	p := model.Paso{Tipo: model.PasoTrazado, Figura: cual, Params: Params{"x": 0.5, "y": 0.5, "ancho": 0.25, "opacidad": 1, "tinta": 1}}
	for n, v := range q {
		p.Params[n] = v
	}
	if cual == model.FiguraQR {
		p.Texto = "https://sytue.eu"
	}
	return p
}

// tapaDe es cuánto tapa una forma en cada píxel del marco.
func tapaDe(p *model.Paso) []float32 {
	_, d, _ := EnMarco(p, marcoW, marcoH)
	sale := make([]float32, int(marcoW*marcoH))
	todo := d.Caja().Intersect(image.Rect(0, 0, int(marcoW), int(marcoH)))
	pintor := d.Pintor(todo)
	for y := todo.Min.Y; y < todo.Max.Y; y++ {
		if fila, hay := pintor.Fila(y); hay {
			for i, v := range fila.Relleno {
				sale[y*int(marcoW)+todo.Min.X+i] = v
			}
		}
	}
	return sale
}

// Hecha curvas se ve igual, y ya no lleva nada de su figura.
func TestEnCurvas(t *testing.T) {
	for _, cual := range model.Figuras() {
		q := Params{"estirar": 0.8, "angulo": 25, "inclinar": 10, "espejov": 1}
		for n, v := range map[string]map[string]float64{
			model.FiguraRectangulo: {"esquina1": 0.4, "clase1": 1}, model.FiguraEstrella: {"lados": 5, "radio": 0.5},
			model.FiguraPoligono: {"lados": 7}, model.FiguraEngranaje: {"lados": 8, "radio": 0.8, "agujero": 0.3, "diente": 0.4, "base": 0.6},
			model.FiguraNube: {"lados": 9, "radio": 0.8}, model.FiguraEspiral: {"vueltas": 3}, model.FiguraRosquilla: {"radio": 0.5, "fin": 360},
			model.FiguraEstrellaDoble: {"lados": 5, "radio": 0.5, "radio2": 0.7}, model.FiguraEstrellaCuadrada: {"lados": 5, "corte": 0.5},
			model.FiguraFlecha: {"cuerpo": 0.4, "extremo2": 1, "largo2": 0.75}, model.FiguraCorazon: {"lobulos": 0.8},
			model.FiguraSegmento: {"arriba": 0.2, "abajo": 0.3}, model.FiguraLuna: {"izquierda": -1, "derecha": 0.4},
			model.FiguraTarta: {"inicio": 30, "fin": 200}, model.FiguraGota: {"bola": 0.5, "punta": 0.5},
		} {
			if n == cual {
				for p, x := range v {
					q[p] = x
				}
			}
		}
		p := figuraEnMarco(cual, q)
		sale, err := EnCurvas(p, marcoW, marcoH)
		if err != nil {
			t.Errorf("%s: %v", cual, err)
			continue
		}
		if sale.Figura != "" || sale.Texto != "" || len(sale.Curvas) == 0 {
			t.Errorf("%s: sigue siendo una figura", cual)
		}
		a, b := tapaDe(&p), tapaDe(&sale)
		for i := range a {
			if math.Abs(float64(a[i]-b[i])) > 0.02 {
				t.Errorf("%s: en %d,%d tapaba %g y tapa %g", cual, i%int(marcoW), i/int(marcoW), a[i], b[i])
				break
			}
		}
		for n := range sale.Params {
			if model.EsDeFigura(cual, n) {
				t.Errorf("%s: aún lleva %q", cual, n)
			}
		}
	}
	// Una que ya lo es se queda como está, y lo que no es una forma no se puede.
	c := cuadroDe(t, false)
	if sale, err := EnCurvas(c, marcoW, marcoH); err != nil || &sale.Curvas[0] != &c.Curvas[0] {
		t.Errorf("unas curvas: %v", err)
	}
	if _, err := EnCurvas(model.Paso{Tipo: model.PasoTexto}, marcoW, marcoH); !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("un texto: %v", err)
	}
	// Un código enorme son demasiados nudos.
	qr := figuraEnMarco(model.FiguraQR, nil)
	qr.Texto = strings.Repeat("Sytue One ", 200)
	if _, err := EnCurvas(qr, marcoW, marcoH); !errors.Is(err, ErrNoCabe) {
		t.Errorf("un código enorme: %v", err)
	}
}

// dondeAcaba es en qué punto del marco cae uno de los dos extremos de un degradado.
func dondeAcaba(p *model.Paso, l, n string) Punto {
	c := marco.De(p.Params, marcoW, marcoH, 1, 1)
	return Sitio(c, p.Params)(Punto{p.Params[l+"x"+n] * c.W, p.Params[l+"y"+n] * c.H})
}

// Al cambiar de caja, los degradados se quedan donde se veían.
func TestLosDegradadosNoSeMueven(t *testing.T) {
	p := figuraEnMarco(model.FiguraElipse, Params{
		"angulo": 25, "estirar": 0.5, "tinta": 2, "x0": 0, "y0": 0.5, "x1": 1, "y1": 0.5, "lineatinta": 3, "lx0": 0.5, "ly0": 0.5, "lx1": 1, "ly1": 0.2, "grosor": 0.01,
	})
	p.Paradas, p.ParadasLinea = []float64{0, 1, 0, 0, 1, 1, 0, 0, 1, 1}, []float64{0, 1, 0, 0, 1, 1, 0, 0, 1, 1}
	igual := func(nombre string, q model.Paso) {
		t.Helper()
		for _, l := range []string{"", "l"} {
			for _, n := range []string{"0", "1"} {
				if a, b := dondeAcaba(&p, l, n), dondeAcaba(&q, l, n); !casi(a, b, 0.01) {
					t.Errorf("%s: %s%s estaba en %v y está en %v", nombre, l, n, a, b)
				}
			}
		}
	}
	curvas, err := EnCurvas(p, marcoW, marcoH)
	if err != nil {
		t.Fatal(err)
	}
	igual("hecha curvas", curvas)
	h := ordenada(t, Orden{Que: "mover", Cuales: []int{1}, Va: Punto{60, 30}}, curvas)
	if h.Pasos[0].Params["ancho"] == curvas.Params["ancho"] {
		t.Error("la caja no ha cambiado, y así no se prueba nada")
	}
	igual("con un nudo movido", h.Pasos[0])
	otra := figuraEnMarco(model.FiguraRectangulo, Params{"x": 0.65})
	for _, que := range []string{"sumar", "componer"} {
		sale, err := Juntar([]model.Paso{p, otra}, marcoW, marcoH, Junta{Que: que})
		if err != nil {
			t.Fatal(err)
		}
		igual(que, sale[0])
	}
}

func juntadas(t *testing.T, j Junta, ps ...model.Paso) []model.Paso {
	t.Helper()
	sale, err := Juntar(ps, marcoW, marcoH, j)
	if err != nil {
		t.Fatalf("%s: %v", j.Que, err)
	}
	for i := range sale {
		if err := sale[i].Valida(); err != nil {
			t.Fatalf("%s: %v", j.Que, err)
		}
	}
	return sale
}

func TestJuntarCapas(t *testing.T) {
	cuadro := func(x, y, rojo float64) model.Paso {
		p := enCapa(t, false, picos(true, Punto{x, y}, Punto{x + 100, y}, Punto{x + 100, y + 100}, Punto{x, y + 100}))
		p.Params["r"], p.Nombre, p.Enlace = rojo, "suyo", "a"
		return p
	}
	abajo, arriba := cuadro(100, 100, 0.1), cuadro(150, 150, 0.9)
	for _, c := range []struct {
		j      Junta
		quiere string
		rojo   float64
	}{
		{Junta{Que: "sumar"}, "100,100 200,100 200,150 250,150 250,250 150,250 150,200 100,200", 0.1},
		{Junta{Que: "restar"}, "100,100 200,100 200,150 150,150 150,200 100,200", 0.1},
		{Junta{Que: "restar", Clave: 2}, "200,150 250,150 250,250 150,250 150,200 200,200", 0.9},
		{Junta{Que: "cruzar"}, "200,150 200,200 150,200 150,150", 0.1},
		{Junta{Que: "excluir"}, "100,100 200,100 200,150 150,150 150,200 100,200 · 200,200 200,150 250,150 250,250 150,250 150,200", 0.1},
	} {
		sale := juntadas(t, c.j, abajo, arriba)
		if len(sale) != 1 || dichoDe(sale[0]) != c.quiere {
			t.Errorf("%+v: %s; se quería %s", c.j, dichoDe(sale[0]), c.quiere)
		} else if sale[0].Params["r"] != c.rojo || sale[0].Nombre != "suyo" {
			t.Errorf("%+v: no lleva lo de la suya", c.j)
		}
	}
	// Dividida, cada trozo con lo de la de más arriba, y sin enlazar con las que había.
	sale := juntadas(t, Junta{Que: "dividir"}, abajo, arriba)
	if len(sale) != 3 || sale[0].Params["r"] != 0.1 || sale[1].Params["r"] != 0.9 || sale[2].Params["r"] != 0.9 || sale[0].Enlace != "" {
		t.Errorf("dividida: %+v", sale)
	}
	linea := enCapa(t, false, picos(false, Punto{150, 50}, Punto{150, 250}))
	if n := len(juntadas(t, Junta{Que: "dividir"}, abajo, linea)); n != 2 {
		t.Errorf("por una línea salen %d", n)
	}
	if n := len(juntadas(t, Junta{Que: "dividir", Lineas: true}, abajo, linea)); n != 5 {
		t.Errorf("por una línea que se guarda salen %d", n)
	}
	// Lo que no deja nada se dice, y no se hace.
	if _, err := Juntar([]model.Paso{abajo, cuadro(300, 0, 0)}, marcoW, marcoH, Junta{Que: "cruzar"}); !errors.Is(err, ErrNadaQueda) {
		t.Errorf("dos que no se tocan: %v", err)
	}
	for _, j := range []Junta{{Que: "restar", Clave: 3}, {Que: "volar"}, {Que: "componer", Op: 4}} {
		if _, err := Juntar([]model.Paso{abajo, arriba}, marcoW, marcoH, j); !errors.Is(err, model.ErrInvalidInput) {
			t.Errorf("%+v: %v", j, err)
		}
	}
}

func TestSepararYFundir(t *testing.T) {
	agujero := juntadas(t, Junta{Que: "restar"}, cuadroDe(t, false),
		enCapa(t, false, picos(true, Punto{120, 120}, Punto{150, 120}, Punto{150, 150}, Punto{120, 150})))
	sueltas := juntadas(t, Junta{Que: "separar"}, agujero...)
	if len(sueltas) != 2 {
		t.Fatalf("salen %d", len(sueltas))
	}
	for i := range sueltas {
		if c := curvasEnMarco(&sueltas[i], marcoW, marcoH); len(c) != 1 || c[0].area() < 0 {
			t.Errorf("la %d: %s", i, dichoDe(sueltas[i]))
		}
	}
	junta := juntadas(t, Junta{Que: "fundir"}, sueltas...)
	if len(junta) != 1 || len(junta[0].Curvas) != 2 {
		t.Errorf("fundidas: %+v", junta)
	}
	// Las figuras y las de una curva sola se quedan como estaban.
	una := figuraEnMarco(model.FiguraElipse, nil)
	if sale := juntadas(t, Junta{Que: "separar"}, una); len(sale) != 1 || sale[0].Figura != model.FiguraElipse {
		t.Errorf("una figura: %+v", sale)
	}
}

// Una compuesta se ve como si se hubieran juntado, y lo de dentro sigue siendo lo que era.
func TestLasCompuestas(t *testing.T) {
	a, b := figuraEnMarco(model.FiguraElipse, Params{"r": 0.3}), figuraEnMarco(model.FiguraRectangulo, Params{"x": 0.6, "angulo": 20})
	for op, que := range map[int]string{model.JuntaSuma: "sumar", model.JuntaResta: "restar", model.JuntaCruza: "cruzar", model.JuntaExcluye: "excluir"} {
		una, otra := juntadas(t, Junta{Que: "componer", Op: op}, a, b)[0], juntadas(t, Junta{Que: que}, a, b)[0]
		x, y := tapaDe(&una), tapaDe(&otra)
		for i := range x {
			if math.Abs(float64(x[i]-y[i])) > 0.02 {
				t.Errorf("%s: en %d,%d tapa %g, y junta %g", que, i%int(marcoW), i/int(marcoW), x[i], y[i])
				break
			}
		}
		if len(una.Pasos) != 2 || una.Pasos[0].Figura != model.FiguraElipse || una.Pasos[1].Params["angulo"] != 20 || una.Params["r"] != 0.3 {
			t.Errorf("%s: por dentro es %+v", que, una.Pasos)
		}
		// La caja se ciñe a lo que se ve.
		c, d := marco.De(una.Params, marcoW, marcoH, 1, 1), marco.De(otra.Params, marcoW, marcoH, 1, 1)
		if math.Abs(c.W-d.W) > 0.01 || math.Abs(c.H-d.H) > 0.01 || math.Abs(c.CX-d.CX) > 0.01 {
			t.Errorf("%s: la caja es %+v; se quería %+v", que, c, d)
		}
		// Y hecha curvas es la otra.
		curvas, err := EnCurvas(una, marcoW, marcoH)
		if err != nil || dichoDe(curvas) != dichoDe(otra) || curvas.Pasos != nil {
			t.Errorf("%s: %v, %s", que, err, dichoDe(curvas))
		}
	}
	// Una escondida no cuenta, y una dentro de otra sí.
	una := juntadas(t, Junta{Que: "componer", Op: model.JuntaResta}, a, b)[0]
	una.Pasos[1].Oculto = true
	if _, sale, _ := enElMarco(&una, marcoW, marcoH); nudosDe(sale) != dichoDe(a) {
		t.Errorf("con la segunda escondida: %s", nudosDe(sale))
	}
	una.Pasos[1].Oculto = false
	dos := juntadas(t, Junta{Que: "componer", Op: model.JuntaResta}, b, una)[0]
	if hecha := juntadas(t, Junta{Que: "restar"}, b, juntadas(t, Junta{Que: "restar"}, a, b)[0]); dichoDe(dos) != dichoDe(hecha[0]) {
		t.Errorf("una dentro de otra: %s", dichoDe(dos))
	}
	// Aunque no quede nada a la vista, se hace: es lo que se irá moviendo.
	lejos := figuraEnMarco(model.FiguraElipse, Params{"x": 0.05, "ancho": 0.05})
	nada := juntadas(t, Junta{Que: "componer", Op: model.JuntaCruza}, a, lejos)[0]
	if c := marco.De(nada.Params, marcoW, marcoH, 1, 1); math.Abs(c.W-100) > 0.01 {
		t.Errorf("la caja es %+v", c)
	}
}

// Mover, girar o estirar una compuesta es hacérselo a todo lo que lleva dentro.
func TestLlevarUnaCompuesta(t *testing.T) {
	a := figuraEnMarco(model.FiguraRectangulo, Params{"angulo": 30, "estirar": 0.4, "espejoh": 1})
	b := figuraEnMarco(model.FiguraTriangulo, Params{"x": 0.6, "punta": 0.2, "inclinar": 15})
	una := juntadas(t, Junta{Que: "componer"}, a, b)[0]
	de := marco.De(una.Params, marcoW, marcoH, 1, 1)
	antes := curvasEnMarco(&una, marcoW, marcoH)
	for nombre, cambia := range map[string]Params{
		"movida":        {"x": 0.3, "y": 0.7},
		"girada":        {"angulo": -70},
		"estirada":      {"ancho": 0.4, "estirar": 0.3},
		"en un espejo":  {"espejoh": 1},
		"boca abajo":    {"espejov": 1, "angulo": 10},
		"y todo":        {"x": 0.4, "ancho": 0.2, "estirar": 1.4, "angulo": 40, "inclinar": 20, "espejoh": 1},
		"como si nada ": {},
	} {
		q := Params{}
		for n, v := range una.Params {
			q[n] = v
		}
		for n, v := range cambia {
			q[n] = v
		}
		sale := ConSitio(una, q, marcoW, marcoH)
		if err := sale.Valida(); err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		ahora := marco.De(q, marcoW, marcoH, 1, 1)
		dentro, fuera := EnFigura(de, una.Params), Sitio(ahora, q)
		quiere := antes.a(func(p Punto) Punto {
			x := dentro(p)
			return fuera(Punto{x[0] * ahora.W / de.W, x[1] * ahora.H / de.H})
		})
		_, hay, _ := enElMarco(&sale, marcoW, marcoH)
		x, _ := quiere.caja()
		y, _ := hay.caja()
		if !casi(x.Min, y.Min, 0.02) || !casi(x.Max, y.Max, 0.02) || len(hay) != len(quiere) || len(hay[0].Nudos) != len(quiere[0].Nudos) {
			t.Errorf("%s: ocupa %v; se quería %v", nombre, y, x)
		}
	}
}
