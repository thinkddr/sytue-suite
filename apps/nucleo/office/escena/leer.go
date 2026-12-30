// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

// Límites de una escena (`LIMITES` de la web): lo que pase de aquí se recorta o se cae.
const (
	maxNodos       = 5000
	maxProfundidad = 8
	maxCapas       = 64
	maxPuntos      = 20000
	maxTexto       = 10000
	maxDimension   = 100000
	maxCoordenada  = 1000000
	maxImagen      = 4000000
)

var (
	// ErrJSON: el texto no es JSON.
	ErrJSON = errors.New("escena: no es JSON")
	// ErrForma: es JSON, pero no una escena.
	ErrForma = errors.New("escena: no es una escena")
	// ErrVersionFutura: la guardó una versión más nueva. No se interpreta: al volver a
	// guardarla se perdería lo que aquí no se entiende.
	ErrVersionFutura = errors.New("escena: la guardó una versión más nueva")
)

// Leer lee una escena serializada y la sanea: es la frontera de confianza, el texto llega de
// un documento que puede haber escrito cualquiera. Lo que no se puede arreglar se descarta.
func Leer(texto string) (*Escena, error) {
	dec := json.NewDecoder(strings.NewReader(texto))
	dec.UseNumber() // 1e999 es un número para la web (infinito), no un error
	var crudo any
	if err := dec.Decode(&crudo); err != nil {
		return nil, ErrJSON
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, ErrJSON
	}
	o, ok := crudo.(map[string]any)
	if !ok {
		return nil, ErrForma
	}
	v, ok := numero(o["v"])
	switch {
	case !ok || v != math.Trunc(v) || math.IsInf(v, 0) || v < 1:
		return nil, ErrForma
	case v > Version:
		return nil, ErrVersionFutura
	}
	return canonica(o), nil
}

// Serializar es el texto canónico de la escena: el que se guarda en el documento.
func Serializar(e *Escena) string {
	// Como la web, que sanea antes de escribir: una sola lectura y una sola escritura son
	// también el saneado de lo que haya hecho el editor.
	limpia, err := Leer(escribir(e))
	if err != nil {
		return escribir(e) // no pasa: lo que escribe escribir siempre se lee
	}
	return escribir(limpia)
}

func numero(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, err := strconv.ParseFloat(string(n), 64)
	if err != nil && !math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// acotado es `num`: el número a 3 decimales entre lo y hi, o def si no lo es.
func acotado(v any, def, lo, hi float64) float64 {
	n, ok := numero(v)
	if !ok || math.IsInf(n, 0) {
		return def
	}
	return a3(min(hi, max(lo, n)))
}

func coordenada(v any) float64 { return acotado(v, 0, -maxCoordenada, maxCoordenada) }

func cadena(v any, tope int) string {
	s, _ := v.(string)
	return cortar(s, tope)
}

// cortar deja las primeras n unidades UTF-16 de s, que es como cuenta la web. No parte un
// par: la web dejaría medio carácter, aquí se queda fuera.
func cortar(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for i, r := range s {
		if n -= utf16.RuneLen(r); n < 0 {
			return s[:i]
		}
	}
	return s
}

func color(v any) string {
	s, _ := v.(string)
	if !EsColor(s) {
		return ""
	}
	return strings.ToLower(s)
}

// rellenoDe es un color o un degradado.
func rellenoDe(v any) string {
	s, _ := v.(string)
	return cmp.Or(color(v), strings.ToLower(SanearDegradado(s)))
}

// EsColor dice si s es `#RRGGBB`, la única forma de color de una escena.
func EsColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	return strings.Trim(s[1:], "0123456789abcdefABCDEF") == ""
}

// EsID dice si s vale como id de un nodo, de una capa o de un dibujo.
func EsID(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if c != '_' && c != '-' && (c < '0' || c > '9') && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return false
		}
	}
	return true
}

var tiposImagen = []string{"png", "jpeg", "webp", "gif"}

// esImagen es lo que se admite en `href`: una imagen incrustada, http(s) o una ruta absoluta.
//
//nolint:gocyclo // las clases de carácter que admite cada forma, escritas una a una
func esImagen(s string) bool {
	if resto, ok := strings.CutPrefix(s, "data:image/"); ok {
		if len(s) > maxImagen {
			return false
		}
		for _, t := range tiposImagen {
			if b64, ok := strings.CutPrefix(resto, t+";base64,"); ok {
				return b64 != "" && strings.IndexFunc(b64, func(r rune) bool {
					return r != '+' && r != '/' && r != '=' && (r < '0' || r > '9') && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z')
				}) < 0
			}
		}
		return false
	}
	if len(utf16.Encode([]rune(s))) > 2048 || strings.ContainsFunc(s, func(r rune) bool {
		return r == '"' || r == '\'' || r == '<' || r == '>' || r == 0xFEFF || unicode.IsSpace(r)
	}) {
		return false
	}
	for _, p := range []string{"https://", "http://"} {
		if r, ok := strings.CutPrefix(s, p); ok {
			return r != ""
		}
	}
	return strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//")
}

func estiloDe(v any) *Estilo {
	o, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	e := Estilo{Relleno: rellenoDe(o["relleno"]), Trazo: color(o["trazo"]), Discontinuo: o["discontinuo"] == true}
	if _, ok := numero(o["grosor"]); ok {
		g := acotado(o["grosor"], 0, 0, 64)
		e.Grosor = &g
	}
	if n, ok := numero(o["opacidad"]); ok && n != 1 {
		a := acotado(o["opacidad"], 1, 0, 1)
		e.Opacidad = &a
	}
	if e == (Estilo{}) {
		return nil
	}
	return &e
}

type lector struct {
	ids       map[string]bool
	nodos     int
	siguiente int
}

func (l *lector) id(v any) string {
	if s, _ := v.(string); EsID(s) && !l.ids[s] {
		l.ids[s] = true
		return s
	}
	for {
		l.siguiente++
		if id := "x" + strconv.Itoa(l.siguiente); !l.ids[id] {
			l.ids[id] = true
			return id
		}
	}
}

var (
	formasValidas   = map[string]bool{"rect": true, "ellipse": true, "triangle": true, "diamond": true, "pentagon": true, "hexagon": true, "star": true, "cylinder": true, "callout": true}
	trazadosValidos = map[string]bool{"straight": true, "elbow": true, "curved": true}
	ladosValidos    = map[string]bool{"top": true, "right": true, "bottom": true, "left": true}
)

func validoO(v any, validos map[string]bool, def string) string {
	if s, _ := v.(string); validos[s] {
		return s
	}
	return def
}

func extremoDe(v any) Extremo {
	o, _ := v.(map[string]any)
	if s, _ := o["nodo"].(string); EsID(s) {
		return Extremo{Nodo: s, Lado: validoO(o["lado"], ladosValidos, "")}
	}
	return Extremo{X: coordenada(o["x"]), Y: coordenada(o["y"])}
}

//nolint:gocognit,gocyclo // una rama por clase de nodo, como en `canonica` de la web
func (l *lector) nodo(v any, prof int) *Nodo {
	o, ok := v.(map[string]any)
	if !ok || l.nodos >= maxNodos {
		return nil
	}
	n := &Nodo{}
	tipo, _ := o["tipo"].(string)
	// Lo que hace que un nodo no valga se mira antes de darle id: los que caen no gastan uno.
	switch n.Tipo = Tipo(tipo); n.Tipo {
	case Forma, Texto, Linea:
	case Imagen:
		if n.Href, _ = o["href"].(string); !esImagen(n.Href) {
			return nil
		}
	case Grupo:
		if prof >= maxProfundidad {
			return nil
		}
	case Conector:
		if prof > 0 { // solo en el primer nivel: sus coordenadas son las del lienzo
			return nil
		}
	case Trazo:
		pts, _ := o["puntos"].([]any)
		for i := 0; i+1 < len(pts) && len(n.Puntos) < maxPuntos*2; i += 2 {
			x, okx := numero(pts[i])
			y, oky := numero(pts[i+1])
			if okx && oky && !math.IsInf(x, 0) && !math.IsInf(y, 0) {
				n.Puntos = append(n.Puntos, coordenada(pts[i]), coordenada(pts[i+1]))
			}
		}
		if len(n.Puntos) == 0 {
			return nil
		}
	default:
		return nil
	}
	l.nodos++
	n.ID = l.id(o["id"])
	n.Nombre = cadena(o["nombre"], 200)
	n.Estilo = estiloDe(o["estilo"])
	if n.EsCaja() {
		n.X, n.Y = coordenada(o["x"]), coordenada(o["y"])
		n.W, n.H = acotado(o["w"], 1, 1, maxDimension), acotado(o["h"], 1, 1, maxDimension)
		n.Rot = a3(vuelta(acotado(o["rot"], 0, -360000, 360000)))
	}
	if n.Tipo == Forma || n.Tipo == Texto {
		n.Texto = cadena(o["texto"], maxTexto)
		if _, ok := numero(o["tamTexto"]); ok {
			n.TamTexto = acotado(o["tamTexto"], TamTextoDefecto, 1, 1000)
		}
	}
	switch n.Tipo {
	case Forma:
		if n.Forma, _ = o["forma"].(string); !ConTrazado(n.Forma) {
			n.Forma = validoO(o["forma"], formasValidas, "rect")
		}
	case Texto:
		if al, _ := o["alinear"].(string); al == "middle" || al == "end" {
			n.Alinear = al
		}
		n.Negrita = o["negrita"] == true
	case Imagen:
		n.Alt = cadena(o["alt"], 500)
	case Grupo:
		hijos, _ := o["hijos"].([]any)
		for _, h := range hijos {
			if s := l.nodo(h, prof+1); s != nil {
				n.Hijos = append(n.Hijos, s)
			}
		}
	case Linea:
		n.X1, n.Y1, n.X2, n.Y2 = coordenada(o["x1"]), coordenada(o["y1"]), coordenada(o["x2"]), coordenada(o["y2"])
	case Conector:
		n.Trazado = validoO(o["trazado"], trazadosValidos, "straight")
		n.Desde, n.Hasta = extremoDe(o["desde"]), extremoDe(o["hasta"])
	default: // los puntos de un trazo ya están leídos
	}
	if n.Tipo == Linea || n.Tipo == Conector {
		n.FlechaIni, n.FlechaFin = o["flechaIni"] == true, o["flechaFin"] == true
	}
	return n
}

// vuelta lleva un ángulo a [0, 360).
func vuelta(g float64) float64 { return math.Mod(math.Mod(g, 360)+360, 360) }

func canonica(o map[string]any) *Escena {
	l := &lector{ids: map[string]bool{}}
	e := &Escena{
		Ancho:       acotado(o["ancho"], 800, 1, maxDimension),
		Alto:        acotado(o["alto"], 600, 1, maxDimension),
		Titulo:      cadena(o["titulo"], 200),
		Descripcion: cadena(o["descripcion"], 2000),
		Fondo:       color(o["fondo"]),
	}
	capas, _ := o["capas"].([]any)
	ids := map[string]bool{}
	for i, v := range capas[:min(len(capas), maxCapas)] {
		co, ok := v.(map[string]any)
		if !ok {
			continue
		}
		id, _ := co["id"].(string)
		if !EsID(id) {
			id = "capa" + strconv.Itoa(i+1)
		}
		for ids[id] {
			id += "_"
		}
		ids[id] = true
		c := &Capa{ID: id, Nombre: cadena(co["nombre"], 120), Visible: co["visible"] != false, Bloqueada: co["bloqueada"] == true}
		if c.Nombre == "" {
			c.Nombre = "Capa " + strconv.Itoa(i+1)
		}
		nodos, _ := co["nodos"].([]any)
		for _, n := range nodos {
			if s := l.nodo(n, 0); s != nil {
				c.Nodos = append(c.Nodos, s)
			}
		}
		e.Capas = append(e.Capas, c)
	}
	if len(e.Capas) == 0 {
		e.Capas = Vacia(0, 0, "Capa 1").Capas
	}
	// Un extremo anclado a un nodo que no existe pasa a ser un punto libre. Los nodos son
	// recién hechos: aquí sí se pueden cambiar en su sitio.
	for _, c := range e.Capas {
		for _, n := range c.Nodos {
			for _, x := range []*Extremo{&n.Desde, &n.Hasta} {
				if x.Nodo != "" && !l.ids[x.Nodo] {
					*x = Extremo{}
				}
			}
		}
	}
	return e
}

// escritor arma el JSON a mano: encoding/json ordena los campos por la estructura, escapa
// `<`, `>`, `&` y U+2028, y la web (JSON.stringify) no.
type escritor struct {
	b     strings.Builder
	coma  bool
	nivel []bool
}

func (w *escritor) abrir(c byte) {
	w.b.WriteByte(c)
	w.nivel = append(w.nivel, w.coma)
	w.coma = false
}

func (w *escritor) cerrar(c byte) {
	w.b.WriteByte(c)
	w.coma = w.nivel[len(w.nivel)-1]
	w.nivel = w.nivel[:len(w.nivel)-1]
}

func (w *escritor) separar() {
	if w.coma {
		w.b.WriteByte(',')
	}
	w.coma = true
}

func (w *escritor) clave(k string) *escritor {
	w.separar()
	w.b.WriteString(`"` + k + `":`)
	return w
}

func (w *escritor) texto(s string) {
	const hexa = "0123456789abcdef"
	w.b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			w.b.WriteByte('\\')
			w.b.WriteRune(r)
		case r == '\b':
			w.b.WriteString(`\b`)
		case r == '\f':
			w.b.WriteString(`\f`)
		case r == '\n':
			w.b.WriteString(`\n`)
		case r == '\r':
			w.b.WriteString(`\r`)
		case r == '\t':
			w.b.WriteString(`\t`)
		case r < 0x20:
			w.b.WriteString(`\u00`)
			w.b.WriteByte(hexa[r>>4])
			w.b.WriteByte(hexa[r&15])
		default:
			w.b.WriteRune(r)
		}
	}
	w.b.WriteByte('"')
}

func (w *escritor) num(v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		w.b.WriteString("null")
		return
	}
	w.b.WriteString(strconv.FormatFloat(v+0, 'f', -1, 64))
}

func (w *escritor) si(k string, v bool) {
	if v {
		w.clave(k).b.WriteString("true")
	}
}

func (w *escritor) cadena(k, s string) {
	if s != "" {
		w.clave(k).texto(s)
	}
}

func (w *escritor) extremo(k string, x Extremo) {
	w.clave(k).abrir('{')
	if x.Nodo != "" {
		w.cadena("nodo", x.Nodo)
		w.cadena("lado", x.Lado)
	} else {
		w.clave("x").num(x.X)
		w.clave("y").num(x.Y)
	}
	w.cerrar('}')
}

func (w *escritor) nodo(n *Nodo) {
	w.separar()
	w.abrir('{')
	w.clave("id").texto(n.ID)
	w.clave("tipo").texto(string(n.Tipo))
	w.cadena("nombre", n.Nombre)
	w.cadena("forma", n.Forma)
	if n.EsCaja() {
		w.clave("x").num(n.X)
		w.clave("y").num(n.Y)
		w.clave("w").num(n.W)
		w.clave("h").num(n.H)
		if n.Rot != 0 {
			w.clave("rot").num(n.Rot)
		}
	}
	switch n.Tipo {
	case Linea:
		w.clave("x1").num(n.X1)
		w.clave("y1").num(n.Y1)
		w.clave("x2").num(n.X2)
		w.clave("y2").num(n.Y2)
	case Conector:
		w.clave("trazado").texto(n.Trazado)
		w.extremo("desde", n.Desde)
		w.extremo("hasta", n.Hasta)
	case Trazo:
		w.clave("puntos").abrir('[')
		for _, p := range n.Puntos {
			w.separar()
			w.num(p)
		}
		w.cerrar(']')
	case Imagen:
		w.clave("href").texto(n.Href)
		w.clave("alt").texto(n.Alt)
	case Texto:
		w.clave("texto").texto(n.Texto)
	case Forma:
		w.cadena("texto", n.Texto)
	default: // los hijos de un grupo van al final
	}
	if n.TamTexto != 0 {
		w.clave("tamTexto").num(n.TamTexto)
	}
	w.cadena("alinear", n.Alinear)
	w.si("negrita", n.Negrita)
	w.si("flechaIni", n.FlechaIni)
	w.si("flechaFin", n.FlechaFin)
	if e := n.Estilo; e != nil && *e != (Estilo{}) {
		w.clave("estilo").abrir('{')
		w.cadena("relleno", e.Relleno)
		w.cadena("trazo", e.Trazo)
		if e.Grosor != nil {
			w.clave("grosor").num(*e.Grosor)
		}
		if e.Opacidad != nil {
			w.clave("opacidad").num(*e.Opacidad)
		}
		w.si("discontinuo", e.Discontinuo)
		w.cerrar('}')
	}
	if n.Tipo == Grupo {
		w.clave("hijos").abrir('[')
		for _, h := range n.Hijos {
			w.nodo(h)
		}
		w.cerrar(']')
	}
	w.cerrar('}')
}

func escribir(e *Escena) string {
	w := &escritor{}
	booleano := func(k string, v bool) { w.clave(k).b.WriteString(strconv.FormatBool(v)) }
	w.abrir('{')
	w.clave("v").num(Version)
	w.clave("ancho").num(e.Ancho)
	w.clave("alto").num(e.Alto)
	w.clave("capas").abrir('[')
	for _, c := range e.Capas {
		w.separar()
		w.abrir('{')
		w.clave("id").texto(c.ID)
		w.clave("nombre").texto(c.Nombre)
		booleano("visible", c.Visible)
		booleano("bloqueada", c.Bloqueada)
		w.clave("nodos").abrir('[')
		for _, n := range c.Nodos {
			w.nodo(n)
		}
		w.cerrar(']')
		w.cerrar('}')
	}
	w.cerrar(']')
	w.cadena("titulo", e.Titulo)
	w.cadena("descripcion", e.Descripcion)
	w.cadena("fondo", e.Fondo)
	w.cerrar('}')
	return w.b.String()
}
