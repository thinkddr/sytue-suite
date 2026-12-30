// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"maps"
	"slices"
	"unicode/utf8"
)

// # Formas y curvas
//
// Un [PasoTrazado] es una forma con su relleno y su línea. Se coloca como una imagen de un píxel
// ([PasoImagen]): su centro, su ancho en partes del lado largo del marco, y `estirar` para el alto. La
// forma es una de las que se dibujan solas, que dice Figura, con sus parámetros, o, sin ella, las curvas
// de Curvas. La dibuja `photos/trazado`.
//
// Lo que se calla vale cero, menos lo que se cuenta en veces o en lo que tapa (`tapa`, `ltapa`, `talla1`,
// `talla2`, `estirar` y los `grueso`), que vale uno, e `inglete`, [IngleteDeSiempre].
const PasoTrazado TipoPaso = "trazado"

// Las figuras que se dibujan solas.
const (
	FiguraRectangulo       = "rectangulo"
	FiguraElipse           = "elipse"
	FiguraTriangulo        = "triangulo"
	FiguraRombo            = "rombo"
	FiguraTrapecio         = "trapecio"
	FiguraPoligono         = "poligono"
	FiguraEstrella         = "estrella"
	FiguraEstrellaDoble    = "estrelladoble"
	FiguraEstrellaCuadrada = "estrellacuadrada"
	FiguraFlecha           = "flecha"
	FiguraRosquilla        = "rosquilla"
	FiguraTarta            = "tarta"
	FiguraSegmento         = "segmento"
	FiguraLuna             = "luna"
	FiguraEngranaje        = "engranaje"
	FiguraNube             = "nube"
	FiguraBocadillo        = "bocadillo"
	FiguraBocadilloElipse  = "bocadilloelipse"
	FiguraGota             = "gota"
	FiguraCorazon          = "corazon"
	FiguraEspiral          = "espiral"
	FiguraQR               = "qr"
	FiguraGato             = "gato"
)

// FiguraCompuesta no se dibuja sola: es lo que sale de juntar las formas que lleva dentro, en Pasos, de abajo
// arriba y cada una como diga su `op`. Su caja solo dice dónde se coge y por dónde van sus degradados.
const FiguraCompuesta = "compuesta"

// Lo que hace una forma con las de debajo, en una compuesta: el parámetro `op`.
const (
	JuntaSuma = iota
	JuntaResta
	JuntaCruza
	JuntaExcluye
	numJuntas
)

// Cómo se pinta el relleno (`tinta`) o la línea (`lineatinta`).
const (
	TintaNinguna = iota
	TintaLisa
	TintaLineal
	TintaEliptica
	TintaRadial
	TintaConica
)

// Las clases de esquina de un rectángulo.
const (
	EsquinaRedonda = iota
	EsquinaRecta
	EsquinaConcava
	EsquinaCortada
)

// Los remates de una [FiguraFlecha].
const (
	ExtremoLlano = iota
	ExtremoFlecha
	ExtremoCola
	ExtremoCirculo
	ExtremoCuadrado
	ExtremoRombo
	ExtremoRedondo
	numExtremos
)

// Los estilos de una [FiguraEspiral].
const (
	EspiralLineal = iota
	EspiralDecreciente
	EspiralSemicirculos
	EspiralDoble
	EspiralAurea
	EspiralExacta
	numEspirales
)

// Los remates de una línea (`remate`), sus esquinas (`union`) y por dónde va (`lado`).
const (
	RemateLlano = iota
	RemateRedondo
	RemateCuadrado
)

const (
	UnionInglete = iota
	UnionRedonda
	UnionBisel
)

// IngleteDeSiempre es hasta cuántas veces lo que mide la línea sale la punta de una esquina.
const IngleteDeSiempre = 4

const (
	LadoCentro = iota
	LadoDentro
	LadoFuera
)

// Las puntas de una línea (`punta1` y `punta2`).
const (
	PuntaNinguna = iota
	PuntaFlecha
	PuntaAbierta
	PuntaAfilada
	PuntaDoble
	PuntaCirculo
	PuntaCuadrada
	PuntaRombo
	PuntaBarra
	PuntaFlechaHueca
	PuntaCirculoHueco
	PuntaCuadradaHueca
	PuntaRomboHueco
	PuntaCola
	NumPuntas
)

const (
	// MaxLados son los de una figura que los tiene: puntas, dientes, burbujas.
	MaxLados = 100
	// MaxVueltas son las de una espiral.
	MaxVueltas = 50
	// MaxCurvas son las de un trazado, y MaxNudosDeCurva, los nudos de toda la receta.
	MaxCurvas       = 512
	MaxNudosDeCurva = 4000
	// MaxAncla es lo lejos de su caja que puede estar un nudo, en veces lo que mide.
	MaxAncla = 1000
	// NumerosPorNudoDeCurva son los de cada uno: su clase, su sitio y sus dos asas, la de llegar y la
	// de salir, medidas desde él. Todo en partes de la caja.
	NumerosPorNudoDeCurva = 7
)

// Las clases de nudo de una curva.
const (
	NudoPico  = iota // cada asa por su lado
	NudoSuave        // las dos en la misma recta
	NudoListo        // las pone el editor, para que la curva pase por él sin quiebros
	numNudos
)

// Curva es una línea de nudos, abierta o cerrada.
type Curva struct {
	Nudos   []float64 `json:"nudos"`
	Cerrada bool      `json:"cerrada,omitempty"`
}

func (c Curva) canonica() map[string]any {
	m := map[string]any{"nudos": fijosDe(c.Nudos)}
	if c.Cerrada {
		m["cerrada"] = true
	}
	return m
}

func clonarCurvas(c []Curva) []Curva {
	c = slices.Clone(c)
	for i := range c {
		c[i].Nudos = slices.Clone(c[i].Nudos)
	}
	return c
}

var (
	deCero = [2]float64{0, 1}
	signo  = [2]float64{-1, 1}
	vuelta = [2]float64{-360, 360}
	opcion = func(cuantas int) [2]float64 { return [2]float64{0, float64(cuantas - 1)} }
	lados  = [2]float64{3, MaxLados}

	esquinas = limites{
		"esquina1": deCero, "esquina2": deCero, "esquina3": deCero, "esquina4": deCero,
		"clase1": opcion(4), "clase2": opcion(4), "clase3": opcion(4), "clase4": opcion(4), "sueltas": opcion(2), "fijas": opcion(2),
	}
	// Dónde empieza y acaba un degradado, en partes de la caja, y cuánto se ensancha el elíptico.
	degradado = func(antes string) limites {
		fuera := [2]float64{-10, 11}
		return limites{antes + "x0": fuera, antes + "y0": fuera, antes + "x1": fuera, antes + "y1": fuera, antes + "grueso": {0.01, 100}}
	}
)

// figuras son los parámetros de cada una. Todos se pueden callar, y entonces valen cero.
var figuras = map[string]limites{
	"":                     {"parimpar": opcion(2)},
	FiguraCompuesta:        {},
	FiguraRectangulo:       esquinas,
	FiguraElipse:           {},
	FiguraTriangulo:        {"punta": deCero},
	FiguraRombo:            {"medio": deCero},
	FiguraTrapecio:         {"izquierda": deCero, "derecha": deCero},
	FiguraPoligono:         {"lados": lados, "curva": signo, "suave": opcion(2)},
	FiguraEstrella:         {"lados": lados, "radio": deCero, "izquierda": signo, "derecha": signo, "redondeo": deCero, "redondeo2": deCero},
	FiguraEstrellaDoble:    {"lados": lados, "radio": deCero, "radio2": deCero},
	FiguraEstrellaCuadrada: {"lados": lados, "corte": deCero},
	FiguraFlecha: {
		"cuerpo": deCero, "extremo1": opcion(numExtremos), "extremo2": opcion(numExtremos), "largo1": {0, 4}, "largo2": {0, 4},
		"hondo1": signo, "hondo2": signo, "proporcion": opcion(2),
	},
	FiguraRosquilla:       {"radio": deCero, "inicio": vuelta, "fin": vuelta},
	FiguraTarta:           {"radio": deCero, "inicio": vuelta, "fin": vuelta},
	FiguraSegmento:        {"giro": {-180, 180}, "arriba": deCero, "abajo": deCero},
	FiguraLuna:            {"izquierda": signo, "derecha": signo},
	FiguraEngranaje:       {"lados": lados, "radio": deCero, "agujero": deCero, "diente": deCero, "base": deCero, "curva": signo},
	FiguraNube:            {"lados": lados, "radio": deCero},
	FiguraBocadillo:       con(esquinas, limites{"cola": deCero, "colax": deCero, "colaancho": deCero, "colafin": {-1, 2}}),
	FiguraBocadilloElipse: {"cola": deCero, "colafin": {-1, 2}, "colaancho": {0, 180}, "colagiro": {-90, 90}, "fijas": opcion(2)},
	FiguraGota:            {"bola": deCero, "curva": deCero, "punta": deCero, "doblez": signo, "fijas": opcion(2)},
	FiguraCorazon:         {"lobulos": deCero},
	FiguraEspiral: {
		"estilo": opcion(numEspirales), "vueltas": {0, MaxVueltas}, "arco": {5, 270}, "radio": deCero, "caida": {0, 0.95},
		"porarco": opcion(2), "tapon": opcion(2), "divisiones": {3, 100}, "sesgo": signo, "picos": opcion(2), "izquierdas": opcion(2),
	},
	FiguraQR:   {"nivel": opcion(4)},
	FiguraGato: {},
}

// deTrazado es lo que lleva cualquiera: su sitio, su relleno y su línea.
var deTrazado = func() limites {
	q := limites{
		"estirar": {1e-6, 1e6}, "tinta": opcion(TintaConica + 1), "r": deCero, "g": deCero, "b": deCero, "tapa": deCero,
		"lineatinta": opcion(TintaConica + 1), "lr": deCero, "lg": deCero, "lb": deCero, "ltapa": deCero,
		"grosor": {0, 4}, "conescala": opcion(2), "remate": opcion(3), "union": opcion(3), "inglete": {1, 100},
		"lado": opcion(3), "detras": opcion(2), "fase": {-1000, 1000}, "cuadra": opcion(2),
		"op": opcion(numJuntas), "punta1": opcion(NumPuntas), "punta2": opcion(NumPuntas), "talla1": {0.1, 10}, "talla2": {0.1, 10}, "puntafuera": opcion(2),
	}
	for _, n := range []string{"raya1", "hueco1", "raya2", "hueco2", "raya3", "hueco3"} {
		q[n] = [2]float64{0, 1000}
	}
	for _, mas := range []limites{deCapa, degradado(""), degradado("l")} {
		maps.Copy(q, mas)
	}
	for _, n := range []string{"angulo", "inclinar", "espejoh", "espejov"} {
		q[n] = deImagen[n]
	}
	return q
}()

func init() {
	rangos[PasoTrazado] = limites{"x": enElMarco, "y": enElMarco, "ancho": {1e-6, 100}}
}

// Figuras son los nombres de las que se dibujan solas.
func Figuras() []string {
	var nombres []string
	for n := range figuras {
		if n != "" && n != FiguraCompuesta {
			nombres = append(nombres, n)
		}
	}
	slices.Sort(nombres)
	return nombres
}

// LimiteDeTrazado es entre qué dos valores va un parámetro de esa figura.
func LimiteDeTrazado(figura, p string) [2]float64 {
	for _, l := range []limites{rangos[PasoTrazado], deTrazado, figuras[figura]} {
		if v, hay := l[p]; hay {
			return v
		}
	}
	return [2]float64{}
}

// EsDeEstilo dice si un parámetro es de las tintas o de la línea, que se llevan de una forma a otra; ni de su
// figura ni de su sitio.
func EsDeEstilo(p string) bool {
	switch p {
	case "angulo", "estirar", "inclinar", "espejoh", "espejov", "op":
		return false
	}
	_, si := deTrazado[p]
	_, deTodas := deCapa[p]
	return si && !deTodas
}

// EsDeFigura dice si un parámetro es solo de esa figura.
func EsDeFigura(figura, p string) bool {
	_, si := figuras[figura][p]
	return si
}

// EsCompuesta dice si es una forma hecha de otras.
func (p Paso) EsCompuesta() bool { return p.Tipo == PasoTrazado && p.Figura == FiguraCompuesta }

// NudosDeCurva son los que lleva.
func (p Paso) NudosDeCurva() (n int) {
	for _, c := range p.Curvas {
		n += len(c.Nudos) / NumerosPorNudoDeCurva
	}
	return n
}

func (c Curva) valida() error {
	n := len(c.Nudos)
	if n%NumerosPorNudoDeCurva != 0 || n < 2*NumerosPorNudoDeCurva {
		return invalido("una curva lleva dos nudos o más, de %d números", NumerosPorNudoDeCurva)
	}
	for i, v := range c.Nudos {
		hasta := [2]float64{-MaxAncla, MaxAncla}
		if i%NumerosPorNudoDeCurva == 0 {
			hasta = opcion(numNudos)
			if v != float64(int(v)) {
				return invalido("no hay nudos de la clase %g", v)
			}
		}
		if err := numero("nudos", v, hasta[0], hasta[1]); err != nil {
			return err
		}
	}
	return nil
}

func (p Paso) validaTrazado() error {
	if p.Tipo != PasoTrazado {
		if p.Figura != "" || p.Curvas != nil || p.ParadasLinea != nil {
			return invalido("%s no es una forma", p.Tipo)
		}
		return nil
	}
	if _, hay := figuras[p.Figura]; !hay {
		return invalido("figura desconocida %q", p.Figura)
	}
	if (p.Figura == "") != (len(p.Curvas) > 0) || len(p.Curvas) > MaxCurvas {
		return invalido("una forma es una figura o de 1 a %d curvas", MaxCurvas)
	}
	for _, c := range p.Curvas {
		if err := c.valida(); err != nil {
			return err
		}
	}
	if p.Figura == FiguraQR != (p.Texto != "") || len(p.Texto) > MaxTextoQR || !utf8.ValidString(p.Texto) {
		return invalido("un código QR lleva de 1 a %d bytes de texto", MaxTextoQR)
	}
	if p.Tabla != "" {
		return invalido("%s no lleva tabla", p.Tipo)
	}
	if err := validaParadas(p.ParadasLinea); err != nil {
		return err
	}
	return curva("lo que se aprieta la línea", p.Puntos)
}

// MaxTextoQR es lo que cabe en el código más grande, con la corrección más baja.
const MaxTextoQR = 2953
