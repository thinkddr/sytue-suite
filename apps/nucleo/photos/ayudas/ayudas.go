// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ayudas hace las cuentas de lo que se dibuja encima de una foto para colocar lo demás —reglas,
// guías, columnas, márgenes y cuadrícula—, a qué se pega lo que se mueve y lo que mide.
//
// El navegador hace las mismas en `apps/frontend/apps/photos/src/editor/{cuadriculas,iman,medir}.ts`,
// y los dos pasan los casos de `testdata`: son para cada movimiento del puntero, y no pueden esperar a
// que conteste el núcleo. Todo va en píxeles del marco.
package ayudas

import (
	"math"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Punto son dos coordenadas, en píxeles.
type Punto [2]float64

// Tramo es una línea de un punto a otro.
type Tramo [2]Punto

// Hoja es lo que mide el marco, y Largo, su lado largo.
type Hoja struct{ W, H float64 }

// Largo es el lado con el que se miden las distancias de una receta.
func (h Hoja) Largo() float64 { return max(h.W, h.H) }

// lado es lo que mide a lo ancho (0) o a lo alto (1).
func (h Hoja) lado(eje int) float64 { return [2]float64{h.W, h.H}[eje] }

func o(q map[string]float64, nombre string, si float64) float64 {
	if v, hay := q[nombre]; hay {
		return v
	}
	return si
}

// Compas es cada cuánto va una marca, y en cuántas partes se divide lo que hay entre dos.
type Compas struct {
	Cada   float64 `json:"cada"`
	Partes int     `json:"partes"`
}

// anchoDeMarca es lo menos que hay entre dos marcas con número, y minimaMarca, entre dos cualesquiera,
// en píxeles de la pantalla.
const (
	anchoDeMarca = 64
	minimaMarca  = 4
)

// CompasDe es el de una regla: `unidad` son los píxeles del marco que hay en una de las suyas, y
// `escala`, los de la pantalla que ocupa cada uno. Las marcas con número van de 1, 2 o 5 en 1, 2 o 5, y
// en píxeles nunca hay menos de uno. La cuadrícula automática es la de las dos reglas.
func CompasDe(unidad, escala float64, enteras bool) Compas {
	cabe := anchoDeMarca / (unidad * escala)
	diez := math.Pow(10, math.Floor(math.Log10(cabe)))
	c := Compas{10 * diez, 10}
	for _, n := range [...]Compas{{1, 10}, {2, 4}, {5, 5}} {
		if n.Cada*diez >= cabe*(1-1e-9) {
			c = Compas{n.Cada * diez, n.Partes}
			break
		}
	}
	if enteras && c.Cada < float64(c.Partes) {
		c.Cada = max(1, entero(c.Cada))
		c.Partes = int(c.Cada)
	}
	return c
}

// Familia son unas líneas paralelas: hacia dónde van, en radianes, por dónde pasa una de ellas y lo que
// hay de una a la siguiente.
type Familia struct {
	Rumbo  float64
	Origen Punto
	Compas
}

// normal es hacia dónde se separan.
func (f Familia) normal() Punto {
	sen, cos := math.Sincos(f.Rumbo)
	return Punto{limpio(-sen), limpio(cos)}
}

// limpio quita el ruido de un seno que tenía que ser cero.
func limpio(v float64) float64 {
	if r := math.Round(v); math.Abs(v-r) < 1e-12 {
		return r
	}
	return v
}

// lejos es a cuánto queda un punto de la que pasa por el origen.
func (f Familia) lejos(p Punto) float64 {
	n := f.normal()
	return (p[0]-f.Origen[0])*n[0] + (p[1]-f.Origen[1])*n[1]
}

// Fina es la familia con las que se ven: `minimo` es lo menos que puede haber entre dos.
func (f Familia) Fina(minimo float64) Familia {
	if f.Cada/float64(f.Partes) < minimo {
		f.Partes = 1
	}
	for f.Cada < minimo {
		f.Cada *= 2
	}
	return f
}

// Ejes son los de una cuadrícula de dos o de tres ejes, en píxeles: hacia dónde va cada uno y cuánto.
func Ejes(q map[string]float64, hoja Hoja) [3]Punto {
	largo := hoja.Largo()
	cada := o(q, "cada1", CadaDeOficio) * largo
	if q["rejilla"] == model.RejillaCubo {
		return deCubo(q, cada)
	}
	var ejes [3]Punto
	for i, si := range EjesDeOficio {
		n := string(rune('1' + i))
		sen, cos := math.Sincos(o(q, "angulo"+n, si) * math.Pi / 180)
		k := cada
		if v, hay := q["cada"+n]; hay {
			k = v * largo
		}
		ejes[i] = Punto{limpio(cos) * k, limpio(sen) * k}
	}
	return ejes
}

// CadaDeOficio es lo que mide una casilla mientras no se diga otra cosa, y PartesDeOficio, en cuántas
// se divide.
const (
	CadaDeOficio   = 0.05
	PartesDeOficio = 4
)

// EjesDeOficio son hacia dónde va cada uno mientras no se diga otra cosa: los de una isométrica.
var EjesDeOficio = [3]float64{30, 150, -90}

// deCubo son las tres aristas de un cubo de ese lado, como se ve girado.
func deCubo(q map[string]float64, lado float64) (ejes [3]Punto) {
	en := func(nombre string, si float64) (float64, float64) {
		return math.Sincos(o(q, nombre, si) * math.Pi / 180)
	}
	senE, cosE := en("elevacion", IsometricaE)
	senO, cosO := en("orientacion", 45)
	senA, cosA := en("alabeo", 0)
	for i, p := range [...]Punto{{cosO, senO * senE}, {-senO, cosO * senE}, {0, -cosE}} {
		ejes[i] = Punto{lado * (p[0]*cosA - p[1]*senA), lado * (p[0]*senA + p[1]*cosA)}
	}
	return ejes
}

// IsometricaE es la elevación con la que las tres aristas de un cubo se ven iguales.
const IsometricaE = 35.264389682754654

// Familias son las líneas de la cuadrícula de unas ayudas; `reglas` son los compases de las dos reglas,
// en píxeles, para la automática.
func Familias(q map[string]float64, hoja Hoja, reglas [2]Compas) []Familia {
	centro := Punto{q["centrox"] * hoja.W, q["centroy"] * hoja.H}
	partes := func(n string) int { return int(o(q, "partes"+n, o(q, "partes1", PartesDeOficio))) }
	clase := q["rejilla"]
	if clase < model.RejillaDosEjes {
		c := reglas
		if clase != model.RejillaAutomatica {
			cada := o(q, "cada1", CadaDeOficio)
			c[0] = Compas{cada * hoja.Largo(), partes("1")}
			c[1] = c[0]
			if clase == model.RejillaRectangular {
				c[1] = Compas{o(q, "cada2", cada) * hoja.Largo(), partes("2")}
			}
		} else {
			centro = Punto{q["origenx"] * hoja.W, q["origeny"] * hoja.H} // la de las reglas
		}
		return []Familia{{math.Pi / 2, centro, c[0]}, {0, centro, c[1]}}
	}
	ejes := Ejes(q, hoja)
	// La que va con el eje `de` se repite siguiendo el eje `por`.
	con := func(de, por int) (Familia, bool) {
		a, b := ejes[de], ejes[por]
		f := Familia{Rumbo: math.Atan2(a[1], a[0]), Origen: centro}
		f.Compas = Compas{math.Abs(f.normal()[0]*b[0] + f.normal()[1]*b[1]), partes(strconv.Itoa(por + 1))}
		return f, f.Cada > 1e-6*hoja.Largo()
	}
	pares := [][2]int{{0, 1}, {1, 0}}
	if clase >= model.RejillaTresEjes {
		pares = [][][2]int{{{0, 1}, {1, 0}, {2, 0}}, {{0, 1}, {1, 0}}, {{0, 2}, {2, 0}}, {{1, 2}, {2, 1}}}[int(q["plano"])]
	}
	var familias []Familia
	for _, p := range pares {
		if f, vale := con(p[0], p[1]); vale {
			familias = append(familias, f)
		}
	}
	return familias
}

// Lineas son las de una familia que cruzan la hoja: las que van entre casillas y las que las dividen.
func (f Familia) Lineas(hoja Hoja) (gruesas, finas []Tramo) {
	n := f.normal()
	desde, hasta := math.Inf(1), math.Inf(-1)
	for _, p := range [...]Punto{{0, 0}, {hoja.W, 0}, {0, hoja.H}, {hoja.W, hoja.H}} {
		d := f.lejos(p)
		desde, hasta = min(desde, d), max(hasta, d)
	}
	cada := f.Cada / float64(f.Partes)
	for i := int(math.Ceil(desde/cada - 1e-6)); float64(i)*cada <= hasta+1e-6; i++ {
		d := float64(i) * cada
		t := cruzando(Punto{f.Origen[0] + n[0]*d, f.Origen[1] + n[1]*d}, Punto{n[1], -n[0]}, hoja)
		if i%f.Partes == 0 {
			gruesas = append(gruesas, t)
		} else {
			finas = append(finas, t)
		}
	}
	return gruesas, finas
}

// cruzando es lo que se ve en la hoja de la recta que pasa por `p` hacia `d`.
func cruzando(p, d Punto, hoja Hoja) Tramo {
	desde, hasta := math.Inf(-1), math.Inf(1)
	for eje := range 2 {
		lado := hoja.lado(eje)
		if d[eje] == 0 { // va por dentro de la hoja: solo se piden las suyas
			continue
		}
		a, b := -p[eje]/d[eje], (lado-p[eje])/d[eje]
		desde, hasta = max(desde, min(a, b)), min(hasta, max(a, b))
	}
	en := func(t float64) Punto { return Punto{p[0] + d[0]*t, p[1] + d[1]*t} }
	return Tramo{en(desde), en(hasta)}
}

// Margenes es lo que queda dentro de ellos, y si hay alguno.
func Margenes(q map[string]float64, hoja Hoja) (Caja, bool) {
	l := hoja.Largo()
	c := Caja{q["izquierda"] * l, q["arriba"] * l, hoja.W - q["derecha"]*l, hoja.H - q["abajo"]*l}
	return c, c != Caja{0, 0, hoja.W, hoja.H} && c[2] > c[0] && c[3] > c[1]
}

// Casillas son las de las columnas y las filas, entre los márgenes; ninguna si solo hay una.
func Casillas(q map[string]float64, hoja Hoja) []Caja {
	c, hay := Margenes(q, hoja)
	if !hay {
		c = Caja{0, 0, hoja.W, hoja.H}
	}
	nx, ny := int(o(q, "columnas", 1)), int(o(q, "filas", 1))
	if nx*ny <= 1 {
		return nil
	}
	medianil := q["medianil"] * hoja.Largo()
	ancho, alto := (c[2]-c[0]-float64(nx-1)*medianil)/float64(nx), (c[3]-c[1]-float64(ny-1)*medianil)/float64(ny)
	if ancho <= 0 || alto <= 0 {
		return nil
	}
	casillas := make([]Caja, 0, nx*ny)
	for j := range ny {
		for i := range nx {
			x, y := c[0]+float64(i)*(ancho+medianil), c[1]+float64(j)*(alto+medianil)
			casillas = append(casillas, Caja{x, y, x + ancho, y + alto})
		}
	}
	return casillas
}

// Marca es una de una regla: dónde cae, y si lleva número, cuál.
type Marca struct {
	En    float64 `json:"en"`
	Valor float64 `json:"valor"`
	Conta bool    `json:"conta"`
}

// Marcas son las de una regla de `desde` a `hasta`, con el cero en `origen`.
func Marcas(desde, hasta, origen, unidad float64, c Compas) []Marca {
	cada := c.Cada / float64(c.Partes)
	paso := cada * unidad
	var marcas []Marca
	for i := math.Ceil((desde-origen)/paso - 1e-9); origen+i*paso <= hasta+1e-9*paso; i++ {
		marcas = append(marcas, Marca{origen + i*paso, redondo(i * cada), math.Mod(i, float64(c.Partes)) == 0})
	}
	return marcas
}

// ALaMarca es la más cercana a un sitio.
func ALaMarca(v, origen, unidad float64, c Compas) float64 {
	paso := c.Cada / float64(c.Partes) * unidad
	return origen + entero((v-origen)/paso)*paso
}

// entero redondea como el navegador: las mitades, hacia arriba.
func entero(v float64) float64 { return math.Floor(v + 0.5) }

// redondo deja seis decimales.
func redondo(v float64) float64 { return entero(v*1e6)/1e6 + 0 }

// Rumbos son hacia dónde se deja ir una línea con la tecla de ir recto, en grados de 0 a 180: a nivel,
// a plomo, en diagonal y siguiendo los ejes de la cuadrícula, y entre dos seguidos de ellos, en tantas
// partes como diga `medios`.
func Rumbos(q map[string]float64, hoja Hoja) []float64 {
	rumbos := []float64{0, 45, 90, 135}
	if clase := q["rejilla"]; clase >= model.RejillaDosEjes {
		ejes := Ejes(q, hoja)
		cuantos := min(len(ejes), 2+int(clase)-model.RejillaDosEjes)
		suyos := make([]float64, 0, cuantos)
		for _, e := range ejes[:cuantos] {
			g := math.Mod(math.Atan2(e[1], e[0])*180/math.Pi+360, 180)
			suyos = append(suyos, redondo(g))
		}
		slices.Sort(suyos)
		medios := int(o(q, "medios", 1))
		for i, a := range suyos {
			b := suyos[(i+1)%len(suyos)]
			if b <= a {
				b += 180
			}
			for k := range medios {
				rumbos = append(rumbos, math.Mod(redondo(a+(b-a)*float64(k)/float64(medios)), 180))
			}
		}
	}
	slices.Sort(rumbos)
	return slices.Compact(rumbos)
}
