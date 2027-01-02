// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// Lo que hace de una lista de ajustes un DOCUMENTO con capas: grupos, capas recortadas a la de
// debajo, efectos, rangos de fusión y máscaras hechas de otras. Todo son campos opcionales de
// [Paso]: una receta que no los lleva conserva su huella y su imagen.

// PasoGrupo lleva dentro otras capas, en Pasos. Sin Mezcla deja pasar: sus capas se ven como si
// estuvieran sueltas, con la opacidad y la máscara del grupo. Con ella se componen aparte y el
// resultado se funde de una vez.
const PasoGrupo TipoPaso = "grupo"

// MezclaNormal solo se le pone a un grupo: aislado, pero sin más fusión que tapar.
const MezclaNormal = "normal"

// Efecto se calcula de la silueta de la capa que lo lleva. Los radios y las distancias, en
// fracción del lado largo del marco.
type Efecto struct {
	Tipo   string             `json:"tipo"`
	Params map[string]float64 `json:"params,omitempty"`
	// Puntos es el perfil de un bisel, por parejas como los de una curva.
	Puntos []float64 `json:"puntos,omitempty"`
	// Paradas son las de un degradado, como las de [Paso].
	Paradas []float64 `json:"paradas,omitempty"`
	Mezcla  string    `json:"mezcla,omitempty"`
	Oculto  bool      `json:"oculto,omitempty"`
}

// Los tipos de efecto.
const (
	EfectoDesenfoque     = "desenfoque"
	EfectoColor          = "colorencima"
	EfectoDegradado      = "degradadoencima"
	EfectoContorno       = "contorno"
	EfectoSombra         = "sombra"
	EfectoSombraInterior = "sombrainterior"
	EfectoResplandor     = "resplandor"
	EfectoLuzInterior    = "resplandorinterior"
	EfectoBisel          = "bisel"
	EfectoRelieve        = "tresd"
)

// Fusion afina cómo se funde una capa: en qué gamma, con qué tonos y con qué bordes.
type Fusion struct {
	// Gamma en la que se mezcla; 0 es la de siempre (2,2). En 1 se mezcla en luz lineal.
	Gamma float64 `json:"gamma,omitempty"`
	// Cobertura cambia los bordes a medias: una curva de lo que tapan a lo que tapará.
	Cobertura []float64 `json:"cobertura,omitempty"`
	Rangos    []Rango   `json:"rangos,omitempty"`
}

// Rango dice cuánto se nota una capa según el tono: el suyo (Capa) y el de lo que tapa
// (Fondo), que son curvas de tono a opacidad. Canal 0 es la luminancia.
type Rango struct {
	Canal int       `json:"canal"`
	Capa  []float64 `json:"capa,omitempty"`
	Fondo []float64 `json:"fondo,omitempty"`
	// Suave une los puntos con una curva y no con rectas.
	Suave bool `json:"suave,omitempty"`
}

// Más tipos de máscara.
const (
	MascaraCanal     = "canal"     // lo que brilla un canal: 0 luminancia, 1 rojo, 2 verde, 3 azul (y los de selecciones.go)
	MascaraBanda     = "banda"     // el detalle de entre dos tamaños
	MascaraCompuesta = "compuesta" // las de Partes, unas con otras
)

// Las operaciones entre las partes de una máscara compuesta; vacía es sumar.
const (
	OpRestar = "restar"
	OpCortar = "cortar"
	OpXor    = "xor"
)

// Estado es una combinación guardada de capas visibles y ocultas; cada capa lleva en Vistas la
// suya. Con Consulta, son las que cumplen unas condiciones.
type Estado struct {
	Nombre   string    `json:"nombre"`
	Consulta *Consulta `json:"consulta,omitempty"`
}

// Consulta elige capas; lo que no se pone no cuenta.
type Consulta struct {
	Etiqueta *int   `json:"etiqueta,omitempty"`
	Tipo     string `json:"tipo,omitempty"`
	Nombre   string `json:"nombre,omitempty"`
	Bloqueo  *bool  `json:"bloqueo,omitempty"`
	// Resto hace lo contrario con las que no la cumplen.
	Resto bool `json:"resto,omitempty"`
}

// Topes de lo nuevo.
const (
	MaxNombre   = 80
	MaxEtiqueta = 7
	MaxNiveles  = 8
	MaxEfectos  = 24
	MaxPartes   = 16
	MaxParadas  = 24
	MaxEstados  = 32
	// NumerosPorParada son los de cada una: sitio, r, g, b y opacidad.
	NumerosPorParada = 5
)

var (
	luzDeEfecto = con(rgb, limites{"opacidad": {0, 1}})
	dosColores  = limites{
		"r0": {0, 1}, "g0": {0, 1}, "b0": {0, 1}, "o0": {0, 1},
		"r1": {0, 1}, "g1": {0, 1}, "b1": {0, 1}, "o1": {0, 1},
	}
	// Van en partes del lado largo del marco, que al recortarlo puede quedarse en muy poco.
	radioDeEfecto = [2]float64{0, 2}
	enSombra      = limites{"radio": radioDeEfecto, "distancia": {0, 4}, "angulo": {-180, 180}}
)

// rangosDeEfecto son los parámetros de cada efecto; los que pueden faltar van aparte.
var rangosDeEfecto = map[string]limites{
	EfectoDesenfoque:     {"radio": radioDeEfecto},
	EfectoColor:          luzDeEfecto,
	EfectoDegradado:      con(dosColores, limites{"modo": {0, 3}, "angulo": {-180, 180}, "opacidad": {0, 1}}),
	EfectoContorno:       con(luzDeEfecto, limites{"radio": radioDeEfecto, "alineacion": {0, 2}}),
	EfectoSombra:         con(luzDeEfecto, enSombra),
	EfectoSombraInterior: con(luzDeEfecto, enSombra),
	EfectoResplandor:     con(luzDeEfecto, limites{"radio": radioDeEfecto}),
	EfectoLuzInterior:    con(luzDeEfecto, limites{"radio": radioDeEfecto}),
	EfectoBisel: con(dosColores, limites{
		"modo": {0, 3}, "radio": radioDeEfecto, "profundidad": {0, 5}, "angulo": {-180, 180}, "elevacion": {0, 90},
		"opacidad": {0, 1},
	}),
	EfectoRelieve: con(rgb, limites{
		"radio": radioDeEfecto, "profundidad": {0, 5}, "angulo": {-180, 180}, "elevacion": {0, 90},
		"ambiente": {0, 1}, "difusa": {0, 2}, "especular": {0, 2}, "brillo": {1, 128}, "opacidad": {0, 1},
	}),
}

var opcionalesDeEfecto = map[string]limites{
	EfectoDesenfoque: {"conserva": {0, 1}},
	EfectoDegradado: {
		"escala": {0.05, 5}, "escalay": {0.05, 5}, "dx": {-1, 1}, "dy": {-1, 1},
	},
	EfectoContorno:       con(dosColores, limites{"relleno": {0, 2}, "angulo": {-180, 180}}),
	EfectoSombra:         {"intensidad": {0, 1}, "calado": {0, 1}},
	EfectoSombraInterior: {"intensidad": {0, 1}},
	EfectoResplandor:     {"intensidad": {0, 1}},
	EfectoLuzInterior:    {"intensidad": {0, 1}, "centro": {0, 1}},
	// mezcla0 y mezcla1: el sitio en Mezclas de cómo se funden la luz y la sombra; 0, normal.
	EfectoBisel: {"suavizado": {0, 1}, "invertir": {0, 1}, "mezcla0": {0, 40}, "mezcla1": {0, 40}},
	EfectoRelieve: {
		"suavizado": {0, 1},
		"ra":        {0, 1}, "ga": {0, 1}, "ba": {0, 1}, // el color del ambiente
		"rs": {0, 1}, "gs": {0, 1}, "bs": {0, 1}, // y el del brillo
		"angulo1": {-180, 180}, "elevacion1": {0, 90}, "r1": {0, 1}, "g1": {0, 1}, "b1": {0, 1},
		"angulo2": {-180, 180}, "elevacion2": {0, 90}, "r2": {0, 1}, "g2": {0, 1}, "b2": {0, 1},
	},
}

// deCapa son los que puede llevar cualquier capa: la opacidad, la de lo suyo sin sus efectos y
// qué canales toca (1 el rojo, 2 el verde y 4 el azul, sumados).
var deCapa = con(opacidad, limites{"interior": {0, 1}, "canales": {1, 7}})

// deRampa son los que llevan un degradado a otro sitio y lo estiran.
var deRampa = con(deCapa, limites{"dx": enElMarco, "dy": enElMarco, "escala": {0.002, 200}, "escalay": {0.002, 200}})

// opcionalesDeMascara valen para todas, y se hacen en este orden: crecer o encoger (redondo, sin
// guardar las esquinas), quedarse con su contorno, alisarlo, difuminarla, pegarla al borde de la
// foto más cercano y cuánto se cierra la transición. Densidad es cuánto tapa donde no coge. Con
// original mira la foto sin ninguna capa, y lo que coge no cambia al cambiarla: así son las que
// salen de una selección.
var opcionalesDeMascara = limites{
	"crecer": {-1, 1}, "redondo": {0, 1}, "contorno": {0, 1}, "alineacion": {0, 2}, "alisado": {0, 1},
	"suavizado": {0, 1}, "refinado": {0, 1}, "rampa": {-1, 1}, "densidad": {0, 1}, "alcance": {0, 1},
	"original": {0, 1},
}

func init() {
	rangos[PasoGrupo] = limites{}
	rangosMascara[MascaraCanal] = limites{"canal": {0, CanalLab + 2}}
	rangosMascara[MascaraBanda] = limites{"fino": {0, 0.05}, "grueso": {0, 0.1}, "cantidad": {0, 20}}
	rangosMascara[MascaraCompuesta] = limites{}
}

// EsContenido dice si la capa pone algo encima, con su silueta, en vez de cambiar lo que hay.
func (p Paso) EsContenido() bool {
	switch p.Tipo {
	case PasoRelleno, PasoRampa, PasoForma, PasoTexto, PasoGrupo, PasoNubes, PasoImagen, PasoCopia,
		PasoPintura, PasoAntes, PasoTrazado:
		return true
	}
	return false
}

// curva comprueba una de tono a cantidad: como las de [PasoCurvas], pero puede no estar.
func curva(nombre string, puntos []float64) error {
	n := len(puntos)
	if n == 0 {
		return nil
	}
	if n%2 != 0 || n < 4 || n > 2*MaxPuntosCurva {
		return invalido("%s son de 2 a %d puntos", nombre, MaxPuntosCurva)
	}
	for i, v := range puntos {
		if err := numero(nombre, v, 0, 1); err != nil {
			return err
		}
		if i%2 == 0 && i > 0 && v <= puntos[i-2] {
			return invalido("los puntos de %s van de izquierda a derecha", nombre)
		}
	}
	return nil
}

func validaParadas(paradas []float64) error {
	n := len(paradas)
	if n == 0 {
		return nil
	}
	if n%NumerosPorParada != 0 || n < 2*NumerosPorParada || n > MaxParadas*NumerosPorParada {
		return invalido("un degradado son de 2 a %d colores", MaxParadas)
	}
	for i, v := range paradas {
		if err := numero("paradas", v, 0, 1); err != nil {
			return err
		}
		if i%NumerosPorParada == 0 && i > 0 && v < paradas[i-NumerosPorParada] {
			return invalido("los colores de un degradado van en orden")
		}
	}
	return nil
}

func letrero(que, s string) error {
	if utf8.RuneCountInString(s) > MaxNombre || !utf8.ValidString(s) || strings.ContainsFunc(s, func(c rune) bool { return c < ' ' }) {
		return invalido("%s: hasta %d caracteres, y ninguno de control", que, MaxNombre)
	}
	return nil
}

// validaCapa comprueba lo que una capa lleva además de sus parámetros.
func (p Paso) validaCapa(nivel int) error {
	if !p.EsCapa() {
		if p.Recorta || p.Efectos != nil || p.Fusion != nil || p.Pasos != nil {
			return invalido("%s no es una capa: ni se recorta, ni lleva efectos", p.Tipo)
		}
	}
	if err := p.validaSenyas(); err != nil {
		return err
	}
	if len(p.Efectos) > MaxEfectos {
		return invalido("%d efectos; el máximo es %d", len(p.Efectos), MaxEfectos)
	}
	if len(p.Efectos) > 0 && !p.EsContenido() {
		return invalido("%s no tiene silueta: no lleva efectos", p.Tipo)
	}
	for _, e := range p.Efectos {
		if err := e.valida(); err != nil {
			return err
		}
	}
	if p.Fusion != nil {
		if err := p.Fusion.valida(); err != nil {
			return err
		}
	}
	return p.validaDentro(nivel)
}

// validaSenyas comprueba lo que sirve para encontrar una capa y juntarla con otras.
func (p Paso) validaSenyas() error {
	if err := letrero("el nombre de una capa", p.Nombre); err != nil {
		return err
	}
	if err := letrero("el enlace de una capa", p.Enlace); err != nil {
		return err
	}
	if p.Etiqueta < 0 || p.Etiqueta > MaxEtiqueta {
		return invalido("no hay etiqueta %d", p.Etiqueta)
	}
	if len(p.Propios) > MaxPartes || len(p.Vistas) > MaxEstados {
		return invalido("una capa lleva demasiado")
	}
	for _, s := range p.Propios {
		if err := letrero("lo que no comparte", s); err != nil {
			return err
		}
	}
	for n := range p.Vistas {
		if err := letrero("un estado", n); err != nil {
			return err
		}
	}
	return nil
}

func (p Paso) validaDentro(nivel int) error {
	if !p.LlevaPasos() {
		if p.Pasos != nil {
			return invalido("%s no es un grupo", p.Tipo)
		}
		return nil
	}
	if nivel >= MaxNiveles {
		return invalido("más de %d grupos, uno dentro de otro", MaxNiveles)
	}
	for _, d := range p.Pasos {
		if !p.Admite(d) {
			return invalido("%s no va dentro de %s", d.Tipo, p.Tipo)
		}
		if err := d.valida(nivel + 1); err != nil {
			return err
		}
	}
	return nil
}

func (e Efecto) valida() error {
	esperados, ok := rangosDeEfecto[e.Tipo]
	if !ok {
		return invalido("efecto desconocido %q", e.Tipo)
	}
	if err := validaParams("efecto "+e.Tipo, e.Params, esperados, opcionalesDeEfecto[e.Tipo]); err != nil {
		return err
	}
	if e.Mezcla != "" && (e.Mezcla == "borrar" || !slices.Contains(Mezclas, e.Mezcla)) {
		return invalido("modo de fusión desconocido %q", e.Mezcla)
	}
	if e.Puntos != nil && e.Tipo != EfectoBisel && e.Tipo != EfectoRelieve {
		return invalido("el efecto %s no lleva perfil", e.Tipo)
	}
	if e.Paradas != nil && e.Tipo != EfectoDegradado && e.Tipo != EfectoContorno {
		return invalido("el efecto %s no lleva degradado", e.Tipo)
	}
	if err := curva("el perfil", e.Puntos); err != nil {
		return err
	}
	return validaParadas(e.Paradas)
}

func (f Fusion) valida() error {
	if f.Gamma != 0 {
		if err := numero("fusion.gamma", f.Gamma, 0.5, 3); err != nil {
			return err
		}
	}
	if err := curva("la cobertura", f.Cobertura); err != nil {
		return err
	}
	for i, r := range f.Rangos {
		if r.Canal < 0 || r.Canal > 3 || slices.ContainsFunc(f.Rangos[:i], func(o Rango) bool { return o.Canal == r.Canal }) {
			return invalido("los rangos de fusión son uno por canal")
		}
		if err := curva("un rango de fusión", r.Capa); err != nil {
			return err
		}
		if err := curva("un rango de fusión", r.Fondo); err != nil {
			return err
		}
	}
	return nil
}

func opcionalesDeMascaraDe(tipo string) limites {
	if tipo == MascaraPincel {
		return con(opcionalesDeMascara, opcionalesDePincel)
	}
	return opcionalesDeMascara
}

func (e Estado) valida() error {
	if e.Nombre == "" {
		return invalido("un estado de capas necesita nombre")
	}
	if err := letrero("un estado", e.Nombre); err != nil {
		return err
	}
	if c := e.Consulta; c != nil {
		if c.Etiqueta != nil && (*c.Etiqueta < 0 || *c.Etiqueta > MaxEtiqueta) {
			return invalido("no hay etiqueta %d", *c.Etiqueta)
		}
		if _, hay := rangos[c.Tipo]; c.Tipo != "" && !hay {
			return invalido("paso desconocido %q", c.Tipo)
		}
		return letrero("lo que se busca", c.Nombre)
	}
	return nil
}

// Recorrer llama a una con cada capa, y con las de dentro de los grupos.
func Recorrer(pasos []Paso, una func(p Paso)) {
	for _, p := range pasos {
		una(p)
		Recorrer(p.Pasos, una)
	}
}

// TodosLosTrazos son los de una máscara y los de sus partes.
func (m *Mascara) TodosLosTrazos() []Trazo {
	if m == nil {
		return nil
	}
	t := m.Trazos
	for i := range m.Partes {
		t = append(t[:len(t):len(t)], m.Partes[i].TodosLosTrazos()...)
	}
	return t
}

// coste es lo que ocupa lo pintado en una máscara, en puntos de pincel.
func (m *Mascara) coste() (n int) {
	if m == nil {
		return 0
	}
	n = costeDe(m.Trazos, m.Puntas)
	for i := range m.Partes {
		n += m.Partes[i].coste()
	}
	return n
}

func clonarPasos(pasos []Paso) []Paso {
	if pasos == nil {
		return nil
	}
	c := make([]Paso, len(pasos))
	for i, p := range pasos {
		c[i] = p.Clonar()
	}
	return c
}

func (m Mascara) clonar() Mascara {
	m.Params, m.Puntos, m.Trazos, m.Partes = maps.Clone(m.Params), slices.Clone(m.Puntos), clonarTrazos(m.Trazos), slices.Clone(m.Partes)
	m.Pasos, m.Sitio, m.Puntas = clonarPasos(m.Pasos), maps.Clone(m.Sitio), clonarPuntas(m.Puntas)
	for i := range m.Partes {
		m.Partes[i] = m.Partes[i].clonar()
	}
	return m
}

func (e Efecto) clonar() Efecto {
	e.Params, e.Puntos, e.Paradas = maps.Clone(e.Params), slices.Clone(e.Puntos), slices.Clone(e.Paradas)
	return e
}

func (f Fusion) clonar() *Fusion {
	f.Cobertura, f.Rangos = slices.Clone(f.Cobertura), slices.Clone(f.Rangos)
	for i, r := range f.Rangos {
		f.Rangos[i].Capa, f.Rangos[i].Fondo = slices.Clone(r.Capa), slices.Clone(r.Fondo)
	}
	return &f
}

func (e Efecto) canonica() map[string]any {
	m := map[string]any{"tipo": e.Tipo}
	poner(m, "params", fijos(e.Params))
	poner(m, "puntos", fijosDe(e.Puntos))
	poner(m, "paradas", fijosDe(e.Paradas))
	if e.Mezcla != "" {
		m["mezcla"] = e.Mezcla
	}
	if e.Oculto {
		m["oculto"] = true
	}
	return m
}

func (f Fusion) canonica() map[string]any {
	m := map[string]any{}
	if f.Gamma != 0 {
		m["gamma"] = fijo(f.Gamma)
	}
	poner(m, "cobertura", fijosDe(f.Cobertura))
	rangos := make([]map[string]any, len(f.Rangos))
	for i, r := range f.Rangos {
		rangos[i] = map[string]any{"canal": r.Canal}
		poner(rangos[i], "capa", fijosDe(r.Capa))
		poner(rangos[i], "fondo", fijosDe(r.Fondo))
		if r.Suave {
			rangos[i]["suave"] = true
		}
	}
	poner(m, "rangos", rangos)
	return m
}

func (e Estado) canonica() map[string]any {
	m := map[string]any{"nombre": e.Nombre}
	if c := e.Consulta; c != nil {
		q := map[string]any{}
		if c.Etiqueta != nil {
			q["etiqueta"] = *c.Etiqueta
		}
		if c.Tipo != "" {
			q["tipo"] = c.Tipo
		}
		if c.Nombre != "" {
			q["nombre"] = c.Nombre
		}
		if c.Bloqueo != nil {
			q["bloqueo"] = *c.Bloqueo
		}
		if c.Resto {
			q["resto"] = true
		}
		m["consulta"] = q
	}
	return m
}

// poner escribe una lista o un mapa si lleva algo: lo que falta no se escribe.
func poner[T interface {
	~[]string | ~map[string]string | ~[]map[string]any
}](m map[string]any, nombre string, v T) {
	if len(v) > 0 {
		m[nombre] = v
	}
}
