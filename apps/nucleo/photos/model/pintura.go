// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/base64"
	"encoding/binary"
	"maps"
	"math"
	"slices"
)

// # Pintar
//
// Una capa de pintura son sus trazos, en su orden, y las puntas con las que se dieron. No guarda
// ni un píxel: así se deshace un trazo de hace cien, se le cambia el color a otro y la foto de 40
// Mpx sale con la misma pintura que la previa.
//
// Una punta es lo que otros programas llaman un pincel: su forma, cada cuánto se posa, qué cambia
// con la presión y sobre qué papel. Las de serie se dibujan solas ([Dibujo.Serie]) y en la receta
// ocupan su nombre; las que salen de una imagen van enteras, porque la foto se tiene que poder
// pintar donde esa biblioteca de pinceles no está.
const (
	// PasoPintura lleva Trazos y Puntas. Es una capa que pone algo, con su silueta.
	PasoPintura TipoPaso = "pintura"
	// PasoAntes es la foto como estaba con los pasos de Edicion, geometría incluida: lo que pinta el
	// pincel de volver atrás.
	PasoAntes TipoPaso = "antes"
)

// Los canales de un trazo: lo que hacía la mano en cada punto, de 0 a 1.
const (
	CanalPresion     = "presion"
	CanalVelocidad   = "velocidad"
	CanalInclinacion = "inclinacion"
	CanalAngulo      = "angulo"   // hacia dónde se inclina el lápiz: de 0 a 1, la vuelta entera
	CanalRotacion    = "rotacion" // la del lápiz sobre sí mismo, igual
	CanalRueda       = "rueda"
)

// CanalesDeTrazo son los que puede llevar.
var CanalesDeTrazo = []string{CanalPresion, CanalVelocidad, CanalInclinacion, CanalAngulo, CanalRotacion, CanalRueda}

// Lo que puede cambiar a lo largo de un trazo, y con qué.
var (
	// CambiaDePunta es el `Que` de una [Variacion].
	CambiaDePunta = []string{
		"tamanyo", "acumula", "dureza", "flujo", "redondez", "angulo", "x", "y", "tono", "saturacion", "luz", "dibujo",
	}
	// MandanEnPunta es su `Con`: los canales, y lo que se sabe sin ellos.
	MandanEnPunta = []string{
		"azar", CanalPresion, CanalVelocidad, "lentitud", CanalInclinacion, CanalAngulo, CanalRotacion, CanalRueda,
		"direccion", "ciclo", "distancia",
	}
)

// Topes de una punta.
const (
	MaxPuntas     = 24 // de una capa o de una máscara
	MaxDibujos    = 12
	MaxOtras      = 4 // las que lleva una punta dentro
	MaxLadoPunta  = 128
	MaxBytesPunta = MaxLadoPunta * MaxLadoPunta / 2
	maxSerie      = 32
)

// Cómo se cuenta lo que ocupa la pintura en los puntos de pincel de la receta, que son de unos
// catorce caracteres: los bytes van en base64.
const (
	bytesPorPunto  = 10
	puntosPorTrazo = 6
	puntosPorPunta = 8
)

// Punta es con qué se pinta. Lo que falta de Params vale lo que [Punta.Param] diga.
type Punta struct {
	Params map[string]float64 `json:"params,omitempty"`
	// Dibujos son las formas que posa; sin ninguna, un círculo o un cuadrado.
	Dibujos []Dibujo    `json:"dibujos,omitempty"`
	Varia   []Variacion `json:"varia,omitempty"`
	// Mojado es la curva del borde: de lo que tapa el trazo a lo que se ve.
	Mojado  []float64 `json:"mojado,omitempty"`
	Textura *Dibujo   `json:"textura,omitempty"`
	// Mezcla es cómo cae una punta de las de dentro sobre la que la lleva.
	Mezcla string  `json:"mezcla,omitempty"`
	Otras  []Punta `json:"otras,omitempty"`
}

// Dibujo es la forma de una punta, o el papel. O es de serie, o lleva sus píxeles: cuatro bits de
// lo que tapa cada uno, por filas; con Color, cuatro de cada canal y cuatro de lo que tapa.
type Dibujo struct {
	Serie string `json:"serie,omitempty"`
	Ancho int    `json:"ancho,omitempty"`
	Alto  int    `json:"alto,omitempty"`
	Pix   []byte `json:"pix,omitempty"`
	Color bool   `json:"color,omitempty"`
}

// Variacion es algo que cambia a lo largo del trazo. Curva va de lo que marca Con a lo que se
// aplica; sin ella, tal cual.
type Variacion struct {
	Que    string    `json:"que"`
	Con    string    `json:"con"`
	Cuanto float64   `json:"cuanto"`
	Curva  []float64 `json:"curva,omitempty"`
}

var (
	// rangosDePunta. separa: cada cuánto se posa, en veces su tamaño; 0 es una línea sin huecos.
	// acumula es hasta dónde llega el trazo por mucho que se insista, y flujo, cuánto pone cada vez.
	// texmodo: 0 el papel no se nota, 1 en cada toque, 2 en el trazo entero.
	rangosDePunta = limites{
		"cuadrada": {0, 1}, "separa": {0, 10}, "acumula": {0, 1}, "flujo": {0, 1}, "redondez": {0.01, 1},
		"angulo": {-180, 180}, "pixel": {0, 1}, "mojado": {0, 1}, "texmodo": {0, 2}, "texescala": {0.05, 10},
		"texinvertida": {0, 1}, "interpola": {0, 1},
	}
	// rangosDePuntaDentro son los de las que van en otra: su tamaño, en veces el de ella, si se posa
	// cuando ella, y si va por delante o por detrás.
	rangosDePuntaDentro = con(rangosDePunta, limites{
		"escala": {0.05, 10}, "dureza": {0, 1}, "mismopaso": {0, 1}, "detras": {0, 1},
	})
	// siFaltaEnPunta es lo que vale lo que no se ha escrito, cuando no es cero.
	siFaltaEnPunta = map[string]float64{"acumula": 1, "flujo": 1, "redondez": 1, "texescala": 1, "escala": 1}

	// deTrazo son los que puede llevar una pincelada que decide dónde se nota algo. simetria son los
	// ejes, alrededor de (sx, sy). Con tolerancia solo coge lo que se parece a lo que hay bajo el
	// centro: al empezar, o donde vaya (continuo); suelto, aunque no se toque con él.
	deTrazo = limites{
		"opacidad": {0, 1}, "simetria": {0, MaxSimetria}, "espejo": {0, 1}, "sx": {-1, 2}, "sy": {-1, 2},
		"sangulo": {-180, 180}, "tolerancia": {0, 1}, "continuo": {0, 1}, "suelto": {0, 1},
	}
	// dePintura son los de una que pinta. protege: solo donde ya hay pintura. brocha: 1 mezcla lo
	// que toca con su color, 2 empieza limpia, 3 sigue con lo que llevaba de la anterior; y entonces
	// arrastra es cuánto se lleva, ryb mezcla como los pigmentos y debajo coge también de la foto.
	dePintura = con(con(deTrazo, rgb), limites{
		"protege": {0, 1}, "brocha": {0, 3}, "arrastra": {0, 1}, "ryb": {0, 1}, "debajo": {0, 1},
	})
)

// MaxSimetria son los ejes de una pincelada que se repite: el doble de copias.
const MaxSimetria = 16

func init() {
	rangos[PasoPintura] = limites{}
	rangos[PasoAntes] = limites{}
}

// Param es lo que vale uno de los números de la punta.
func (p Punta) Param(nombre string) float64 {
	if v, hay := p.Params[nombre]; hay {
		return v
	}
	return siFaltaEnPunta[nombre]
}

// SeriePropia dice si un dibujo es de los que se hacen solos.
func (d Dibujo) SeriePropia() bool { return d.Serie != "" }

// NuevoDibujo aprieta una forma de w×h: `en` da el color y lo que tapa cada píxel, de 0 a 1. Lo que
// se pierde al quedarse en dieciséis pasos se lo lleva el píxel de al lado, y así un borde suave no
// sale a escalones.
func NuevoDibujo(w, h int, color bool, en func(x, y int) [4]float64) Dibujo {
	d := Dibujo{Ancho: w, Alto: h, Color: color, Pix: make([]byte, bytesDeDibujo(w, h, color))}
	resto := make([]float64, w+2)
	for y := range h {
		abajo, lleva := make([]float64, w+2), 0.0
		for x := range w {
			c := en(x, y)
			quiere := c[3]*15 + resto[x+1] + lleva
			a := math.Round(min(15, max(0, quiere)))
			if c[3] <= 0 || c[3] >= 1 {
				a = math.Round(c[3] * 15) // ni motas donde no hay nada, ni agujeros donde tapa del todo
				quiere = a
			}
			falta := quiere - a
			lleva = falta * 7 / 16
			abajo[x] += falta * 3 / 16
			abajo[x+1] += falta * 5 / 16
			abajo[x+2] += falta / 16
			i := y*w + x
			if color {
				cuatro := func(v float64) byte { return byte(math.Round(min(1, max(0, v)) * 15)) }
				d.Pix[2*i], d.Pix[2*i+1] = cuatro(c[0])<<4|cuatro(c[1]), cuatro(c[2])<<4|byte(a)
				continue
			}
			d.Pix[i/2] |= byte(a) << (4 * (1 - i%2))
		}
		resto = abajo
	}
	return d
}

func bytesDeDibujo(w, h int, color bool) int {
	if color {
		return 2 * w * h
	}
	return (w*h + 1) / 2
}

// En es el color y lo que tapa un píxel de un dibujo que lleva los suyos, de 0 a 1.
func (d Dibujo) En(x, y int) (c [4]float64) {
	i := y*d.Ancho + x
	if !d.Color {
		c[3] = float64(d.Pix[i/2]>>(4*(1-i%2))&15) / 15
		return c
	}
	a, b := d.Pix[2*i], d.Pix[2*i+1]
	return [4]float64{float64(a>>4) / 15, float64(a&15) / 15, float64(b>>4) / 15, float64(b&15) / 15}
}

func (d Dibujo) valida(que string) error {
	if d.Serie != "" {
		if len(d.Serie) > maxSerie || d.Ancho != 0 || d.Alto != 0 || d.Pix != nil || d.Color {
			return invalido("%s: uno de serie es solo su nombre", que)
		}
		for _, c := range d.Serie {
			if c < 'a' || c > 'z' {
				return invalido("%s: %q no es el nombre de uno de serie", que, d.Serie)
			}
		}
		return nil
	}
	if d.Ancho < 1 || d.Alto < 1 || d.Ancho > MaxLadoPunta || d.Alto > MaxLadoPunta {
		return invalido("%s: de 1 a %d píxeles de lado", que, MaxLadoPunta)
	}
	if n := bytesDeDibujo(d.Ancho, d.Alto, d.Color); n > MaxBytesPunta || len(d.Pix) != n {
		return invalido("%s: %d bytes no son los de un dibujo de %d×%d", que, len(d.Pix), d.Ancho, d.Alto)
	}
	return nil
}

func (d Dibujo) coste() int { return (len(d.Pix) + bytesPorPunto - 1) / bytesPorPunto }

func (d Dibujo) canonica() map[string]any {
	if d.Serie != "" {
		return map[string]any{"serie": d.Serie}
	}
	m := map[string]any{"ancho": d.Ancho, "alto": d.Alto, "pix": d.Pix}
	if d.Color {
		m["color"] = true
	}
	return m
}

func (d Dibujo) clonar() Dibujo {
	d.Pix = slices.Clone(d.Pix)
	return d
}

func (v Variacion) valida() error {
	if !slices.Contains(CambiaDePunta, v.Que) || !slices.Contains(MandanEnPunta, v.Con) {
		return invalido("una punta no cambia %q con %q", v.Que, v.Con)
	}
	if err := numero("punta."+v.Que, v.Cuanto, 0, 1); err != nil {
		return err
	}
	return curva("la curva de una punta", v.Curva)
}

func (v Variacion) canonica() map[string]any {
	m := map[string]any{"que": v.Que, "con": v.Con, "cuanto": fijo(v.Cuanto)}
	poner(m, "curva", fijosDe(v.Curva))
	return m
}

// Valida comprueba una punta suelta: la de una biblioteca, o la de un fichero.
func (p Punta) Valida() error { return p.valida(false) }

func (p Punta) valida(dentro bool) error {
	suyos := rangosDePunta
	if dentro {
		suyos = rangosDePuntaDentro
	}
	if err := validaParams("punta", p.Params, nil, suyos); err != nil {
		return err
	}
	if len(p.Dibujos) > MaxDibujos || len(p.Varia) > len(CambiaDePunta) || len(p.Otras) > MaxOtras {
		return invalido("una punta lleva hasta %d dibujos y %d puntas dentro", MaxDibujos, MaxOtras)
	}
	if err := p.validaDibujos(); err != nil {
		return err
	}
	for i, v := range p.Varia {
		if err := v.valida(); err != nil {
			return err
		}
		if slices.ContainsFunc(p.Varia[:i], func(o Variacion) bool { return o.Que == v.Que }) {
			return invalido("una punta cambia %s de dos maneras", v.Que)
		}
	}
	if err := curva("el borde mojado", p.Mojado); err != nil {
		return err
	}
	if p.Mezcla != "" && (!dentro || !slices.Contains(Mezclas, p.Mezcla)) {
		return invalido("una punta no se funde con %q", p.Mezcla)
	}
	if dentro && p.Otras != nil {
		return invalido("una punta de las de dentro no lleva otras")
	}
	for _, o := range p.Otras {
		if err := o.valida(true); err != nil {
			return err
		}
	}
	return nil
}

func (p Punta) validaDibujos() error {
	for _, d := range p.Dibujos {
		if err := d.valida("el dibujo de una punta"); err != nil {
			return err
		}
	}
	if p.Textura == nil {
		return nil
	}
	if p.Textura.Color {
		return invalido("el papel no tiene color")
	}
	return p.Textura.valida("el papel de una punta")
}

// Coste es lo que ocupa una punta en los puntos de pincel de la receta.
func (p Punta) Coste() int {
	n := puntosPorPunta + 4*len(p.Varia) + (len(p.Mojado)+1)/2
	for _, v := range p.Varia {
		n += (len(v.Curva) + 1) / 2
	}
	for _, d := range p.Dibujos {
		n += 1 + d.coste()
	}
	if p.Textura != nil {
		n += 1 + p.Textura.coste()
	}
	for _, o := range p.Otras {
		n += o.Coste()
	}
	return n
}

func (p Punta) canonica() map[string]any {
	m := map[string]any{}
	poner(m, "params", fijos(p.Params))
	dibujos := make([]map[string]any, len(p.Dibujos))
	for i, d := range p.Dibujos {
		dibujos[i] = d.canonica()
	}
	poner(m, "dibujos", dibujos)
	varia := make([]map[string]any, len(p.Varia))
	for i, v := range p.Varia {
		varia[i] = v.canonica()
	}
	poner(m, "varia", varia)
	poner(m, "mojado", fijosDe(p.Mojado))
	if p.Textura != nil {
		m["textura"] = p.Textura.canonica()
	}
	if p.Mezcla != "" {
		m["mezcla"] = p.Mezcla
	}
	poner(m, "otras", puntasCanonicas(p.Otras))
	return m
}

func puntasCanonicas(puntas []Punta) []map[string]any {
	c := make([]map[string]any, len(puntas))
	for i, p := range puntas {
		c[i] = p.canonica()
	}
	return c
}

// Clonar copia la punta entera.
func (p Punta) Clonar() Punta {
	p.Params, p.Mojado = maps.Clone(p.Params), slices.Clone(p.Mojado)
	p.Dibujos, p.Varia, p.Otras = slices.Clone(p.Dibujos), slices.Clone(p.Varia), clonarPuntas(p.Otras)
	for i, d := range p.Dibujos {
		p.Dibujos[i] = d.clonar()
	}
	for i := range p.Varia {
		p.Varia[i].Curva = slices.Clone(p.Varia[i].Curva)
	}
	if p.Textura != nil {
		t := p.Textura.clonar()
		p.Textura = &t
	}
	return p
}

func clonarPuntas(puntas []Punta) []Punta {
	c := slices.Clone(puntas)
	for i, p := range c {
		c[i] = p.Clonar()
	}
	return c
}

// Apretada son los puntos de un camino en la mitad de lo que ocupan escritos: dos bytes por número,
// repartidos entre `alcance` fotos antes de la de partida y otras tantas después. Una basta, y es un
// cero, salvo en un lienzo mucho mayor que la foto.
func Apretada(puntos []float64) (linea []byte, alcance int) {
	lejos := 1.0
	for _, v := range puntos {
		lejos = max(lejos, math.Ceil(-v), math.Ceil(v-1))
	}
	lejos = min(lejos, MaxAlcance)
	linea = make([]byte, 0, 2*len(puntos))
	for _, v := range puntos {
		linea = binary.BigEndian.AppendUint16(linea, uint16(math.Round(min(1, max(0, (v+lejos)/(1+2*lejos)))*math.MaxUint16)))
	}
	if lejos == 1 {
		return linea, 0
	}
	return linea, int(lejos)
}

// Camino son los puntos por los que pasa el trazo, por parejas, se hayan guardado como se hayan
// guardado. No es para cambiarlos.
func (t Trazo) Camino() []float64 {
	if t.Linea == nil {
		return t.Puntos
	}
	p, lejos := make([]float64, len(t.Linea)/2), float64(max(1, t.Alcance))
	for i := range p {
		p[i] = -lejos + (1+2*lejos)*float64(binary.BigEndian.Uint16(t.Linea[2*i:]))/math.MaxUint16
	}
	return p
}

// Param es uno de los números del trazo; sin él, `si`.
func (t Trazo) Param(nombre string, si float64) float64 {
	if v, hay := t.Params[nombre]; hay {
		return v
	}
	return si
}

// Llano dice si es una pincelada de las de siempre, sin nada de lo que solo sabe hacer este motor.
func (t Trazo) Llano() bool {
	return t.Linea == nil && t.Alcance == 0 && t.Canales == nil && t.Punta == 0 && t.Params == nil && t.Mezcla == ""
}

// Redondo dice si la da el pincel redondo de siempre, el único que hay para retocar: sus puntos y, si
// se pintó con un lápiz que la mide, la presión.
func (t Trazo) Redondo() bool {
	if len(t.Canales) == 1 && t.Canales[CanalPresion] != nil {
		t.Canales = nil
	}
	return t.Llano()
}

// MinPresion es lo más fino que deja la presión una pincelada redonda.
const MinPresion = 0.05

// EnPunto es la parte de su radio que tiene una pincelada redonda en su punto i: lo que se apretaba.
// Entre dos puntos cambia poco a poco. En una punta manda lo que diga ella.
func (t Trazo) EnPunto(i int) float64 {
	c := t.Canales[CanalPresion]
	if len(c) == 0 {
		return 1
	}
	return max(MinPresion, float64(c[i])/math.MaxUint8)
}

// ConPresion es la pincelada con lo que se apretaba en cada punto, de 0 a 1.
func (t Trazo) ConPresion(presion []float64) Trazo {
	c := make([]byte, len(presion))
	for i, v := range presion {
		c[i] = byte(math.Round(min(1, max(0, v)) * math.MaxUint8))
	}
	t.Canales = map[string][]byte{CanalPresion: c}
	return t
}

// Coste es lo que ocupa un trazo en los puntos de pincel de la receta.
func (t Trazo) Coste() int {
	n := len(t.Puntos) / 2
	if t.Llano() {
		return n
	}
	bytes := len(t.Linea)
	for _, c := range t.Canales {
		bytes += len(c)
	}
	return n + puntosPorTrazo + 2*len(t.Params) + (bytes+bytesPorPunto-1)/bytesPorPunto
}

// validaMas comprueba lo que un trazo lleva además de sus puntos. `puntas` son las que hay para
// elegir.
func (t Trazo) validaMas(params limites, puntas int) error {
	if t.Llano() {
		return nil
	}
	if err := validaParams("trazo", t.Params, nil, params); err != nil {
		return err
	}
	if t.EsZona() && (t.Linea != nil || t.Canales != nil || t.Punta != 0) {
		return invalido("una zona no se pinta con una punta")
	}
	if t.Punta < 0 || t.Punta > puntas {
		return invalido("un trazo con la punta %d, y hay %d", t.Punta, puntas)
	}
	if t.Mezcla != "" && !slices.Contains(Mezclas, t.Mezcla) {
		return invalido("modo de fusión desconocido %q", t.Mezcla)
	}
	for nombre, c := range t.Canales {
		if !slices.Contains(CanalesDeTrazo, nombre) || len(c) != len(t.Camino())/2 {
			return invalido("un trazo con %d de %q para %d puntos", len(c), nombre, len(t.Camino())/2)
		}
	}
	return nil
}

// validaPuntos comprueba por dónde pasa: o sueltos, o apretados.
func (t Trazo) validaPuntos() error {
	if t.Alcance != 0 && (t.Linea == nil || t.Alcance < 2 || t.Alcance > MaxAlcance) {
		return invalido("un trazo no llega a %d fotos de la suya", t.Alcance)
	}
	if t.Linea != nil {
		if t.Puntos != nil || len(t.Linea) == 0 || len(t.Linea)%4 != 0 {
			return invalido("un trazo apretado son cuatro bytes por punto, y nada más")
		}
		return nil
	}
	minimo := 2
	if t.EsZona() {
		minimo = 6
	}
	if len(t.Puntos) < minimo || len(t.Puntos)%2 != 0 {
		return invalido("un trazo son parejas de números, y una zona, al menos tres")
	}
	for _, v := range t.Puntos {
		if err := numero("trazo.puntos", v, -MaxAlcance, MaxAlcance+1); err != nil {
			return err
		}
	}
	return nil
}

func (t Trazo) canonica() map[string]any {
	m := map[string]any{"radio": fijo(t.Radio), "dureza": fijo(t.Dureza)}
	if t.Linea == nil {
		m["puntos"] = fijosDe(t.Puntos)
	} else {
		m["linea"] = t.Linea
	}
	if t.Alcance != 0 {
		m["alcance"] = t.Alcance
	}
	if t.Borrar {
		m["borrar"] = true
	}
	if len(t.Canales) > 0 {
		m["canales"] = t.Canales
	}
	if t.Punta != 0 {
		m["punta"] = t.Punta
	}
	poner(m, "params", fijos(t.Params))
	if t.Mezcla != "" {
		m["mezcla"] = t.Mezcla
	}
	return m
}

func trazosCanonicos(trazos []Trazo) []map[string]any {
	c := make([]map[string]any, len(trazos))
	for i, t := range trazos {
		c[i] = t.canonica()
	}
	return c
}

func (t Trazo) clonar() Trazo {
	t.Puntos, t.Linea, t.Params = slices.Clone(t.Puntos), slices.Clone(t.Linea), maps.Clone(t.Params)
	t.Canales = maps.Clone(t.Canales)
	for n, c := range t.Canales {
		t.Canales[n] = slices.Clone(c)
	}
	return t
}

func clonarTrazos(trazos []Trazo) []Trazo {
	c := slices.Clone(trazos)
	for i, t := range c {
		c[i] = t.clonar()
	}
	return c
}

func validaPuntas(puntas []Punta) error {
	if len(puntas) > MaxPuntas {
		return invalido("%d puntas; el máximo es %d", len(puntas), MaxPuntas)
	}
	for _, p := range puntas {
		if err := p.Valida(); err != nil {
			return err
		}
	}
	return nil
}

// validaPintura comprueba los trazos y las puntas de un paso, que solo lleva la capa de pintura.
func (p Paso) validaPintura() error {
	if p.Tipo != PasoPintura {
		if p.Trazos != nil || p.Puntas != nil {
			return invalido("%s no es una capa de pintura", p.Tipo)
		}
		return nil
	}
	if err := validaPuntas(p.Puntas); err != nil {
		return err
	}
	for _, t := range p.Trazos {
		if err := t.valida(dePintura, len(p.Puntas)); err != nil {
			return err
		}
	}
	return nil
}

func costeDe(trazos []Trazo, puntas []Punta) (n int) {
	for _, t := range trazos {
		n += t.Coste()
	}
	for _, p := range puntas {
		n += p.Coste()
	}
	return n
}

// base64Estricto es la lectura de los bytes de una receta: la misma escrita de dos maneras serían
// dos huellas.
var base64Estricto = base64.StdEncoding.Strict()
