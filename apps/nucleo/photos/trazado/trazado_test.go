// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/codigos"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

type params = map[string]float64

func una(figura string, q params) *model.Paso {
	return &model.Paso{Tipo: model.PasoTrazado, Figura: figura, Params: q}
}

func camino(t *testing.T, p *model.Paso, w, h float64) Camino {
	t.Helper()
	c, err := De(p, w, h, 1000)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// ocupa es lo que mide lo pintado: el relleno, la línea y lo que hay de las dos a la vez.
func ocupa(d *Dibujo) (relleno, linea, ambos float64) {
	caja := d.Caja()
	p := d.Pintor(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		f, hay := p.Fila(y)
		if !hay {
			continue
		}
		for i := range f.Relleno {
			relleno, linea, ambos = relleno+float64(f.Relleno[i]), linea+float64(f.Linea[i]), ambos+float64(f.Ambos[i])
		}
	}
	return relleno, linea, ambos
}

func cerca(t *testing.T, que string, sale, tiene, margen float64) {
	t.Helper()
	if math.Abs(sale-tiene) > margen || math.IsNaN(sale) {
		t.Errorf("%s: sale %g y es %g", que, sale, tiene)
	}
}

// Lo que ocupa cada figura, en una caja de 200×120, por la cuenta de su geometría.
func TestLoQueOcupaCadaFigura(t *testing.T) {
	const w, h = 200.0, 120.0
	elipse := math.Pi * w * h / 4
	regular := func(n float64) float64 { return elipse * n / (2 * math.Pi) * math.Sin(2*math.Pi/n) }
	for _, c := range []struct {
		que    string
		figura string
		q      params
		es     float64
	}{
		{"rectángulo", model.FiguraRectangulo, nil, w * h},
		{"redondeado del todo", model.FiguraRectangulo, params{"esquina1": 1}, w*h - (4-math.Pi)*60*60},
		{"una esquina de cada", model.FiguraRectangulo, params{
			"sueltas": 1, "esquina1": 0.5, "esquina2": 0.5, "esquina3": 0.5, "esquina4": 0.5, "clase2": 1, "clase3": 2, "clase4": 3,
		}, w*h - 900*((1-math.Pi/4)+0.5+math.Pi/4+1)},
		{"esquinas de 30 px", model.FiguraRectangulo, params{"esquina1": 0.03, "fijas": 1, "clase1": 1}, w*h - 4*450},
		{"elipse", model.FiguraElipse, nil, elipse},
		{"triángulo", model.FiguraTriangulo, params{"punta": 0.2}, w * h / 2},
		{"rombo", model.FiguraRombo, params{"medio": 0.3}, w * h / 2},
		{"trapecio", model.FiguraTrapecio, params{"izquierda": 0.25, "derecha": 0.75}, w * h * 0.75},
		{"trapecio cruzado", model.FiguraTrapecio, params{"izquierda": 0.9, "derecha": 0.5}, w * h / 2},
		{"hexágono", model.FiguraPoligono, params{"lados": 6}, regular(6)},
		{"menos de tres lados no hay", model.FiguraPoligono, nil, regular(3)},
		{"estrella", model.FiguraEstrella, params{"lados": 5, "radio": 0.4}, elipse * 0.4 * 5 / math.Pi * math.Sin(math.Pi/5)},
		{"estrella doble", model.FiguraEstrellaDoble, params{"lados": 4, "radio": 0.5, "radio2": 0.7}, elipse / (2 * math.Pi) * 8 * 0.5 * (1 + 0.7) * math.Sin(math.Pi/8)},
		{"cruz", model.FiguraEstrellaCuadrada, params{"lados": 4, "corte": 0.5}, w * h * 0.75},
		{"rosquilla", model.FiguraRosquilla, params{"radio": 0.5}, elipse * 0.75},
		{"tres cuartos de rosquilla", model.FiguraRosquilla, params{"radio": 0.5, "inicio": 90, "fin": 0}, elipse * 0.75 * 0.75},
		{"cuarto de tarta", model.FiguraTarta, params{"inicio": -45, "fin": 45}, elipse / 4},
		{"tarta entera", model.FiguraTarta, params{"inicio": 30, "fin": 390}, elipse},
		{"media", model.FiguraSegmento, params{"arriba": 0.5, "giro": 70}, elipse / 2},
		{"segmento sin nada", model.FiguraSegmento, params{"arriba": 0.6, "abajo": 0.6}, 0},
		{"luna", model.FiguraLuna, params{"izquierda": -1, "derecha": -0.4}, elipse * 0.3},
		{"luna entera", model.FiguraLuna, params{"izquierda": -1, "derecha": 1}, elipse},
		{"engranaje", model.FiguraEngranaje, params{"lados": 10, "radio": 0.8, "agujero": 0.3, "diente": 0.5, "base": 0.5}, 0.0},
		{"bocadillo", model.FiguraBocadillo, params{"cola": 0.25, "colax": 0.5, "colaancho": 0.2, "colafin": 0}, w*h*0.75 + 40*30/2},
		{"bocadillo sin cola", model.FiguraBocadillo, params{"cola": 0.25, "colax": 0.5}, w * h * 0.75},
		{"gota de lados rectos", model.FiguraGota, params{"bola": 0.5, "punta": 0.5}, w*h/4 + math.Pi*w*(h/2)/4},
		{"flecha", model.FiguraFlecha, params{"cuerpo": 0.5, "extremo2": model.ExtremoFlecha, "largo2": 0.5}, 100*60 + 100*120/2},
		{"flecha con la punta entera", model.FiguraFlecha, params{"cuerpo": 0.5, "extremo2": model.ExtremoFlecha, "largo2": 0.5, "proporcion": 1}, 140*60 + 60*120/2},
	} {
		sale, _, _ := ocupa(Dibujar(camino(t, una(c.figura, c.q), w, h), false, nil))
		if c.figura == model.FiguraEngranaje { // los dientes por la mitad: lo que hay entre los dos radios
			c.es = elipse * ((0.64+1)/2 - 0.09)
			cerca(t, c.que, sale, c.es, 60)
			continue
		}
		cerca(t, c.que, sale, c.es, 0.0015*w*h)
	}
}

// Ninguna se sale de su caja, salvo las que lo piden, y ninguna se rompe con lo más raro que se admite.
func TestConCualquierParametro(t *testing.T) {
	azar := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // el mismo en cada pasada
	seSale := map[string]bool{
		model.FiguraBocadillo: true, model.FiguraBocadilloElipse: true, model.FiguraGota: true, model.FiguraPoligono: true,
		model.FiguraEstrella: true, model.FiguraEngranaje: true, model.FiguraNube: true,
	}
	for _, n := range model.Figuras() {
		for range 300 {
			p := una(n, params{})
			if n == model.FiguraQR {
				p.Texto = "a"
			}
			for _, param := range paramsDe(n) {
				l := model.LimiteDeTrazado(n, param)
				switch azar.IntN(4) {
				case 0:
					p.Params[param] = l[0]
				case 1:
					p.Params[param] = l[1]
				case 2:
					p.Params[param] = math.Trunc(l[0] + azar.Float64()*(l[1]-l[0]))
				}
			}
			w, h := math.Exp(azar.Float64()*8-1), math.Exp(azar.Float64()*8-1)
			f := figurar(p, w, h, 1000)
			if f.err != nil {
				t.Fatal(n, f.err)
			}
			for _, c := range f.hecho {
				for _, k := range c.Nudos {
					for _, q := range []Punto{k.P, k.Antes, k.Despues} {
						if math.IsNaN(q[0]+q[1]) || math.IsInf(q[0]+q[1], 0) {
							t.Fatalf("%s con %v: un nudo en %v", n, p.Params, q)
						}
					}
					if e := 1e-6 * (w + h); !seSale[n] && (k.P[0] < -e || k.P[1] < -e || k.P[0] > w+e || k.P[1] > h+e) {
						t.Fatalf("%s con %v: un nudo en %v, fuera de %g×%g", n, p.Params, k.P, w, h)
					}
				}
			}
			for _, a := range f.asas {
				if v := a.Vale(a.En); math.IsNaN(v + a.En[0] + a.En[1]) {
					t.Fatalf("%s con %v: el asa %+v vale %g", n, p.Params, a, v)
				}
			}
		}
	}
}

func paramsDe(figura string) (son []string) {
	for _, p := range []string{
		"esquina1", "esquina2", "esquina3", "esquina4", "clase1", "clase2", "clase3", "clase4", "sueltas", "fijas", "punta", "medio",
		"izquierda", "derecha", "lados", "curva", "suave", "radio", "radio2", "redondeo", "redondeo2", "corte", "cuerpo", "extremo1",
		"extremo2", "largo1", "largo2", "hondo1", "hondo2", "proporcion", "inicio", "fin", "giro", "arriba", "abajo", "agujero", "diente",
		"base", "cola", "colax", "colaancho", "colafin", "colagiro", "bola", "doblez", "lobulos", "estilo", "vueltas", "arco", "caida",
		"porarco", "tapon", "divisiones", "sesgo", "picos", "izquierdas", "nivel",
	} {
		if model.LimiteDeTrazado(figura, p) != [2]float64{} {
			son = append(son, p)
		}
	}
	return son
}

// El asa de un parámetro está donde dice lo que vale, y llevarla a otro sitio lo pone a eso.
func TestCadaAsaLlevaLoSuyo(t *testing.T) {
	const w, h = 300.0, 200.0
	azar := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // el mismo en cada pasada
	con := map[string]params{
		model.FiguraRectangulo: {"sueltas": 1}, model.FiguraPoligono: {"lados": 5}, model.FiguraEstrella: {"lados": 5, "radio": 0.5, "izquierda": 0.1, "derecha": 0.2},
		model.FiguraEstrellaDoble: {"lados": 5, "radio": 0.5, "radio2": 0.7}, model.FiguraEstrellaCuadrada: {"lados": 5},
		model.FiguraFlecha:    {"cuerpo": 0.4, "extremo1": model.ExtremoCola, "extremo2": model.ExtremoFlecha, "largo1": 0.2, "largo2": 0.3, "hondo1": 0.2, "hondo2": 0.1},
		model.FiguraEngranaje: {"lados": 8, "radio": 0.7, "diente": 0.4, "base": 0.5}, model.FiguraNube: {"lados": 8, "radio": 0.8},
		model.FiguraBocadillo: {"cola": 0.3, "colaancho": 0.2, "colax": 0.5}, model.FiguraBocadilloElipse: {"cola": 0.3, "colaancho": 30},
		model.FiguraEspiral: {"vueltas": 3, "arco": 90}, model.FiguraRosquilla: {"radio": 0.5, "inicio": 20, "fin": 200},
	}
	hayAsas := 0
	for _, n := range model.Figuras() {
		q := con[n]
		if q == nil {
			q = params{}
		}
		for i, a := range AsasDe(&model.Paso{Figura: n, Params: q, Texto: "a"}, w, h, 1000) {
			hayAsas++
			v := a.V0 + (0.2+0.6*azar.Float64())*(a.V1-a.V0)
			nuevo := params{}
			for k, x := range q {
				nuevo[k] = x
			}
			nuevo[a.Param] = v
			b := AsasDe(&model.Paso{Figura: n, Params: nuevo, Texto: "a"}, w, h, 1000)[i]
			if b.Param != a.Param {
				t.Fatalf("%s: al mover %s ha cambiado de sitio %s", n, a.Param, b.Param)
			}
			margen := 1e-9 * (math.Abs(a.V1) + 1)
			if a.Param == "diente" || a.Param == "base" { // va por la cuerda, y se mide por el arco
				margen = 0.03
			}
			cerca(t, n+"."+a.Param, b.Vale(b.En), v, margen)
		}
	}
	if hayAsas != 51 {
		t.Errorf("hay %d asas", hayAsas)
	}
}

// Una punta cruzada en una elipse da el ángulo que se ve en ella, no el del círculo del que sale.
func TestElAsaQueGira(t *testing.T) {
	a := AsasDe(una(model.FiguraTarta, params{}), 200, 100, 1000)[1]
	if a.Param != "inicio" || !a.Gira {
		t.Fatalf("no es la de girar: %+v", a)
	}
	for _, c := range []struct {
		en    Punto
		vale  float64
		donde string
	}{
		{Punto{100, -50}, 0, "arriba"},
		{Punto{500, 50}, 90, "a la derecha"},
		{Punto{100, 80}, 180, "abajo"},
		{Punto{0, 50}, 270, "a la izquierda"},
		{Punto{200, 0}, 45, "en la esquina"},
	} {
		cerca(t, c.donde, a.Vale(c.en), c.vale, 1e-9)
	}
}

// El código es el que hace el paquete de los códigos: cada cuadro, lleno o vacío.
func TestElCodigoSeLee(t *testing.T) {
	p := una(model.FiguraQR, params{"nivel": 2})
	p.Texto = "https://sytue.eu/ñ"
	es, err := codigos.QR(p.Texto, 2)
	if err != nil {
		t.Fatal(err)
	}
	lado := es.Ancho
	d := Dibujar(camino(t, p, float64(lado), float64(lado)), false, nil)
	pinta := d.Pintor(image.Rect(0, 0, lado, lado))
	for y := range lado {
		f, hay := pinta.Fila(y)
		for x := range lado {
			es := map[bool]float32{true: 1}[es.Oscuro(x, y)]
			if !hay && es > 0 || hay && math.Abs(float64(f.Relleno[x]-es)) > 0.01 {
				t.Fatalf("el cuadro (%d, %d) no es el suyo", x, y)
			}
		}
	}
	// Con la corrección más alta no cabe tanto: se queda en la que quepa.
	p.Params["nivel"], p.Texto = 3, strings.Repeat("a", 2000)
	pedido := camino(t, p, 900, 900).SVG(1, 1)
	p.Params["nivel"] = 1
	if suyo := camino(t, p, 900, 900).SVG(1, 1); pedido != suyo {
		t.Error("no baja a la corrección en la que cabe")
	}
	p.Texto = strings.Repeat("a", model.MaxTextoQR+1)
	if c, d, linea := EnMarco(p, 100, 100); c.W != 0 || !d.Caja().Empty() || linea {
		t.Error("el que no se puede dibujar no ocupa nada")
	}
}

// Las espirales de arcos pasan de uno a otro sin quiebros, y la doble sale por los dos lados.
func TestLasEspiralesNoSeQuiebran(t *testing.T) {
	for estilo := range 6 {
		p := una(model.FiguraEspiral, params{"estilo": float64(estilo), "vueltas": 3, "arco": 90, "divisiones": 12, "caida": 0.3, "radio": 0.1})
		c := camino(t, p, 400, 400)
		if len(c) != 1 || c[0].Cerrada {
			t.Fatalf("estilo %d: son %d curvas", estilo, len(c))
		}
		for i, m := range c[0].rectas() {
			if m.quiebro {
				t.Errorf("estilo %d: se quiebra en el punto %d", estilo, i)
			}
		}
		p.Params["picos"] = 1
		quiebros := 0
		for _, m := range camino(t, p, 400, 400)[0].rectas() {
			if m.quiebro {
				quiebros++
			}
		}
		if quiebros < 4 {
			t.Errorf("estilo %d: con picos tiene %d", estilo, quiebros)
		}
	}
	doble := camino(t, una(model.FiguraEspiral, params{"estilo": model.EspiralDoble, "vueltas": 2}), 400, 400)[0].Nudos
	a, b := doble[0].P, doble[len(doble)-1].P
	cerca(t, "los dos cabos, uno enfrente del otro", a[0]+b[0]+a[1]+b[1], 800, 1e-6)
	tapada := camino(t, una(model.FiguraEspiral, params{"estilo": model.EspiralDecreciente, "vueltas": 9, "arco": 90, "caida": 0.5, "radio": 0.2, "tapon": 1}), 400, 400)
	if len(tapada) != 2 || !tapada[0].Cerrada {
		t.Fatal("el tapón es un círculo aparte")
	}
	if n, _, _ := ocupa(Dibujar(tapada[:1], false, nil)); math.Abs(n-math.Pi*40*40) > 20 {
		t.Errorf("el tapón ocupa %g", n)
	}
	izquierda := camino(t, una(model.FiguraEspiral, params{"vueltas": 1.25, "arco": 90, "izquierdas": 1}), 400, 400)[0].Nudos
	derecha := camino(t, una(model.FiguraEspiral, params{"vueltas": 1.25, "arco": 90}), 400, 400)[0].Nudos
	for i := range izquierda {
		cerca(t, "de un lado y del otro", izquierda[i].P[0]+derecha[i].P[0], 400, 1e-6)
	}
	if len(camino(t, una(model.FiguraEspiral, params{}), 10, 10)) != 0 {
		t.Error("sin vueltas no hay espiral")
	}
}

// Las esquinas de un camino cerrado se redondean con arcos: no queda ninguna, y se gasta lo que se dice.
func TestRedondearUnaEstrella(t *testing.T) {
	quiebros := func(q params) (n int) {
		for _, m := range camino(t, una(model.FiguraEstrella, q), 400, 400)[0].rectas()[1:] {
			if m.quiebro {
				n++
			}
		}
		return n
	}
	for _, c := range []struct {
		q     params
		tiene int
	}{
		{params{"lados": 5, "radio": 0.5}, 10},
		{params{"lados": 5, "radio": 0.5, "redondeo": 0.4}, 5},
		{params{"lados": 5, "radio": 0.5, "redondeo2": 0.4}, 5},
		{params{"lados": 5, "radio": 0.5, "redondeo": 1, "redondeo2": 1}, 0},
	} {
		if n := quiebros(c.q); n != c.tiene {
			t.Errorf("con %v quedan %d esquinas de %d", c.q, n, c.tiene)
		}
	}
	suave := camino(t, una(model.FiguraPoligono, params{"lados": 4, "curva": 0.2, "suave": 1}), 400, 400)[0]
	if slices.ContainsFunc(suave.rectas(), func(m marca) bool { return m.quiebro }) {
		t.Error("un polígono suave no tiene esquinas")
	}
}

// Una curva guardada se lee en partes de su caja, con las asas medidas desde su nudo.
func TestCurvasGuardadas(t *testing.T) {
	p := una("", params{})
	p.Curvas = []model.Curva{{Cerrada: true, Nudos: []float64{0, 0, 0, 0, 0, 0.5, 0, 1, 1, 0.5, 0, -0.5, 0, 0.25}}}
	c := camino(t, p, 100, 40)
	if s := c.SVG(100, 40); s != "M0 0C0.5 0 1 0 1 0.5C1 0.75 0 0 0 0Z" {
		t.Error("el camino es", s)
	}
	if c[0].Nudos[1].Clase != model.NudoSuave {
		t.Error("se ha perdido la clase de un nudo")
	}
	if s := camino(t, una(model.FiguraTriangulo, params{"punta": 0.5}), 60, 30).SVG(60, 30); s != "M0.5 0L1 1L0 1L0.5 0Z" {
		t.Error("el triángulo es", s)
	}
}

// El contorno es lo que se ve encima: donde está la forma, girada y del revés como ella, y cerrado.
func TestElContorno(t *testing.T) {
	p := una(model.FiguraTriangulo, params{"x": 0.5, "y": 0.25, "ancho": 0.2, "estirar": 0.5, "angulo": 90, "punta": 0})
	c := Contorno(p, 1000, 800)
	if len(c) != 1 || len(c[0]) != 4 || c[0][0] != c[0][3] {
		t.Fatal("el del triángulo es", c)
	}
	for i, quiere := range []Punto{{550, 100}, {450, 300}, {450, 100}} {
		if largoDe(menos(c[0][i], quiere)) > 1e-6 {
			t.Errorf("su punto %d está en %v, y no en %v", i, c[0][i], quiere)
		}
	}
	if n := len(Contorno(una(model.FiguraElipse, params{"x": 0.5, "y": 0.5, "ancho": 0.5}), 1000, 800)[0]); n < 24 {
		t.Error("una elipse de", n, "lados")
	}
	codigo := una(model.FiguraQR, params{"x": 0.5, "y": 0.5, "ancho": 0.5})
	codigo.Texto = strings.Repeat("a", model.MaxTextoQR+1)
	if Contorno(codigo, 1000, 800) != nil {
		t.Error("uno que no se puede dibujar tiene contorno")
	}
}

// En el marco va donde su caja, girada, y del revés si está del revés.
func TestEnElMarco(t *testing.T) {
	q := params{"x": 0.5, "y": 0.25, "ancho": 0.2, "estirar": 0.5, "angulo": 90, "punta": 0}
	caja, d, linea := EnMarco(una(model.FiguraTriangulo, q), 1000, 800)
	if linea || caja.W != 200 || caja.H != 100 {
		t.Fatalf("la caja es %+v", caja)
	}
	if r := d.Caja(); r != image.Rect(450, 100, 550, 300) {
		t.Error("girada ocupa", r)
	}
	// Su ángulo recto está arriba a la izquierda; girado un cuarto, arriba a la derecha, y con espejo, abajo.
	hay := func(p *model.Paso, x, y int) bool {
		_, d, _ := EnMarco(p, 1000, 800)
		f, si := d.Pintor(image.Rect(x, y, x+1, y+1)).Fila(y)
		return si && f.Relleno[0] > 0.5
	}
	if !hay(una(model.FiguraTriangulo, q), 545, 105) || hay(una(model.FiguraTriangulo, q), 545, 295) {
		t.Error("no está girada como toca")
	}
	q["espejoh"] = 1
	if hay(una(model.FiguraTriangulo, q), 545, 105) || !hay(una(model.FiguraTriangulo, q), 545, 295) {
		t.Error("en el espejo sigue del derecho")
	}
	q["espejoh"], q["espejov"] = 0, 1
	alReves := hay(una(model.FiguraTriangulo, q), 525, 200)
	delete(q, "espejov")
	if !alReves || hay(una(model.FiguraTriangulo, q), 525, 200) {
		t.Error("de arriba abajo sigue del derecho")
	}
	m, err := MandosDe(una(model.FiguraTriangulo, q), 1000, 800)
	if err != nil || m.Camino != "M0 0L1 1L0 1L0 0Z" || len(m.Asas) != 1 || m.Asas[0].Hasta != (Punto{200, 0}) {
		t.Errorf("los mandos son %+v, %v", m, err)
	}
	if p := Sitio(marco.Caja{CX: 10, CY: 20, W: 4, H: 2, Cos: 1}, params{"espejoh": 1})(Punto{0, 0}); p != (Punto{12, 19}) {
		t.Error("la esquina va a", p)
	}
}
