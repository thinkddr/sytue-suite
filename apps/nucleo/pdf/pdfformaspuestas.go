// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/sha256"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Las formas de una página: cada trazado que se rellena o se traza —una línea, un recuadro,
// una pieza de un dibujo— y cada degradado (`sh`). Se cambian como las imágenes
// (pdfimagenescambiar.go): se mueven con los recortes de su sitio, y la que no los necesita,
// en él. Además se les cambia el color y el grosor.

const (
	tipoForma     = "forma"
	tipoDegradado = "degradado"

	// colorMotivo es el de lo que se rellena con un dibujo o un degradado.
	colorMotivo = "motivo"
	// sinColor quita el relleno o el trazo de una forma.
	sinColor = "no"

	// maxFormasPorPagina acota cuántas se ofrecen: un mapa puede llevar cientos de miles.
	maxFormasPorPagina = 5000
	// grosorQueSeElige es lo mínimo que mide la caja de una forma: una raya no tiene alto.
	grosorQueSeElige = 0.5
	maxGrosorDeForma = 1000
	// maxEstadoDeTodas acota lo que se repite para dibujar aparte todas las de un cambio.
	maxEstadoDeTodas = 32 << 20
)

// lectorDeObjetos recorre una página y junta sus imágenes y, si se piden, sus formas.
type lectorDeObjetos struct {
	n        *nivelDeContenido
	e        *ejecucion // el color, el grosor y la opacidad vigentes
	formas   bool
	camino   []int
	abiertos []*pdfStream
	// juntos los comparten la página y sus formularios.
	juntos *objetosJuntos
}

type objetosJuntos struct {
	todos            []ObjetoDePagina
	imagenes, formas int
	// alPintar, si no es nil, ve el trazado de cada forma: los operadores de desde hasta el k.
	alPintar func(n *nivelDeContenido, desde, k int, st *estadoG, f ObjetoDePagina)
}

func (d *PDFDoc) objetosColocados(p PDFPagina, contenido []byte, pagina int, formas bool) []ObjetoDePagina {
	return d.leerObjetos(p, contenido, pagina, formas, &objetosJuntos{})
}

func (d *PDFDoc) leerObjetos(p PDFPagina, contenido []byte, pagina int, formas bool, juntos *objetosJuntos) []ObjetoDePagina {
	// Recogiendo texto, ni calcula máscaras ni pinta motivos.
	l := &lienzo{d: d, ocgApagados: d.ocgApagados(), texto: &recolectorTexto{}}
	t := &lectorDeObjetos{juntos: juntos, formas: formas}
	t.leer(l.nivelDePagina(p, contenido), estadoInicial(identidad))
	out := slices.DeleteFunc(t.juntos.todos, func(o ObjetoDePagina) bool { return cajaVacia(cajaComun(o.Rect, p.Caja)) })
	for i := range out {
		out[i].Pagina = pagina
		if out[i].Tipo == tipoDegradado { // el de un fondo no acaba en ningún sitio
			out[i].Rect = cajaComun(out[i].Rect, p.Caja)
		}
	}
	return out
}

func (t *lectorDeObjetos) leer(n *nivelDeContenido, inicial estadoG) {
	t.n = n
	inicial.ctm = n.base
	t.e = n.l.nuevaEjecucion(n.recursos, inicial)
	n.recorrerTodo(t.operador, t.dibujo)
}

// cambiaElColor son los operadores que se siguen para saber cómo se pinta una forma.
var cambiaElColor = map[string]bool{
	"q": true, "Q": true, "cm": true, "w": true, "gs": true, "g": true, "G": true, "rg": true, "RG": true, "k": true, "K": true,
	"cs": true, "CS": true, "sc": true, "SC": true, "scn": true, "SCN": true,
}

func (t *lectorDeObjetos) operador(k int, r *lecturaDeNivel) {
	op := t.n.ops[k].op
	switch {
	case !t.formas:
		// De una imagen, además de su sitio, solo se dice la opacidad.
		if op == "q" || op == "Q" || op == "gs" {
			t.e.aplicar(op, t.n.operandosDe(t.n.ops[k]))
		}
	case op == "sh" || acabaTrazado[op] && op != "n" && r.trazado >= 0:
		if len(r.ocultas) > 0 || t.juntos.formas >= maxFormasPorPagina {
			return
		}
		if f, ok := t.forma(k, r); ok {
			t.juntos.formas++
			t.juntos.todos = append(t.juntos.todos, f)
			if t.juntos.alPintar != nil && op != "sh" {
				st := t.e.estado
				st.ctm = r.estado().ctm
				t.juntos.alPintar(t.n, r.trazado, k, &st, f)
			}
		}
	case cambiaElColor[op]:
		operandos := t.n.operandosDe(t.n.ops[k])
		if n := len(operandos); n > 0 && (op == "scn" || op == "SCN") {
			if _, ok := operandos[n-1].(pdfName); ok { // qué motivo es, da igual
				t.motivo(op == "SCN")
				return
			}
		}
		t.e.aplicar(op, operandos)
	}
}

func (t *lectorDeObjetos) motivo(trazo bool) {
	if trazo {
		t.e.estado.patTrazo = &patronPDF{}
	} else {
		t.e.estado.patRelleno = &patronPDF{}
	}
}

// dibujo apunta una imagen o entra en un formulario.
func (t *lectorDeObjetos) dibujo(k int, r *lecturaDeNivel) {
	suyo := append(slices.Clip(t.camino), k)
	if im, ok := t.n.imagen(k, r.estado()); ok {
		t.juntos.imagenes++
		if t.juntos.imagenes <= maxImagenesPorPagina {
			im.ID, im.Fija, im.Opacidad = textoDeCamino(suyo), !r.sePuedeRepetir(), opacidadDe(t.e.estado.alfaRelleno)
			t.juntos.todos = append(t.juntos.todos, im)
		}
		return
	}
	if t.n.ops[k].op != "Do" || len(t.abiertos) >= maxFormulariosDentro || !t.n.l.contarFormulario() {
		return
	}
	f := t.n.nivelDeFormulario(k, r.estado())
	if f == nil || slices.Contains(t.abiertos, f.st) || t.n.l.ocOculto(f.st.Dict["OC"]) {
		return
	}
	dentro := &lectorDeObjetos{camino: suyo, abiertos: append(slices.Clip(t.abiertos), f.st), juntos: t.juntos, formas: t.formas}
	inicial := t.e.estado
	if grupo, _ := t.n.d.resolver(f.st.Dict["Group"]).(pdfDict); t.n.d.resolver(grupo["S"]) == pdfName("Transparency") {
		inicial.alfaRelleno, inicial.alfaTrazo = 1, 1 // la suya es la del grupo entero (§11.6.6)
	}
	dentro.leer(f, inicial)
}

// opacidadDe es la que se dice de un objeto: ninguna, si no deja ver nada de lo de debajo.
func opacidadDe(alfa float64) *float64 {
	if alfa >= 1 {
		return nil
	}
	alfa = math.Round(alfa*1000) / 1000
	return &alfa
}

// forma es la que pinta el operador k; falso si no se ve nada de ella.
func (t *lectorDeObjetos) forma(k int, r *lecturaDeNivel) (ObjetoDePagina, bool) {
	s := r.estado()
	f := ObjetoDePagina{ID: textoDeCamino(append(slices.Clip(t.camino), k)), Tipo: tipoDegradado, Fija: !r.sePuedeRepetir()}
	o := t.n.ops[k]
	caja, dibujo := s.recorte.caja, t.n.contenido[o.ini:o.fin]
	st := &t.e.estado
	f.Opacidad = opacidadDe(st.alfaRelleno)
	if o.op != "sh" {
		f.Tipo = tipoForma
		pide := comoSePinta(o.op)
		if !pide.relleno {
			f.Opacidad = opacidadDe(st.alfaTrazo)
		}
		if pide.relleno {
			f.Relleno = colorDeForma(st.relleno, st.patRelleno)
		}
		medio := [2]float64{}
		if pide.trazo {
			f.Trazo = colorDeForma(st.trazo, st.patTrazo)
			f.Grosor = math.Round(st.grosor*escalaDe(s.ctm)*1000) / 1000
			medio = [2]float64{st.grosor / 2 * math.Hypot(s.ctm[0], s.ctm[2]), st.grosor / 2 * math.Hypot(s.ctm[1], s.ctm[3])}
		}
		var hay bool
		if caja, hay = t.n.cajaPintada(r.trazado, k, s.ctm); !hay {
			return f, false
		}
		f.dibuja = t.n.esDibujo(r.trazado, k, s.ctm, caja)
		caja = ensanchada(caja, medio)
		dibujo = t.n.contenido[t.n.ops[r.trazado].ini:o.fin]
	}
	f.Rect = cajaComun(caja, s.recorte.caja)
	if _, ok := s.ctm.inversa(); !ok || cajaVacia(f.Rect) {
		return f, false
	}
	f.esquinas = puntasDeCaja(caja)
	if o.op != "sh" { // un degradado llena su recorte: sin él no acaba en ningún sitio
		f.destapada(s.recorte)
	}
	f.huella = sha256.Sum256(fmt.Appendf(slices.Clone(dibujo), " %s %s %g", f.Relleno, f.Trazo, f.Grosor))
	return f, true
}

func puntasDeCaja(c [4]float64) [4][2]float64 {
	return [4][2]float64{{c[0], c[1]}, {c[2], c[1]}, {c[2], c[3]}, {c[0], c[3]}}
}

func colorDeForma(liso string, motivo *patronPDF) string {
	if motivo != nil || !strings.HasPrefix(liso, "#") {
		return colorMotivo
	}
	return liso
}

func escalaDe(m matriz) float64 { return math.Sqrt(math.Abs(m[0]*m[3] - m[1]*m[2])) }

// ensanchada le suma lo que se sale el trazo, y lo que falte para poder elegirla.
func ensanchada(c [4]float64, medio [2]float64) [4]float64 {
	for i := range 2 {
		mas := max(medio[i], (grosorQueSeElige-(c[i+2]-c[i]))/2)
		c[i], c[i+2] = c[i]-mas, c[i+2]+mas
	}
	return c
}

// cajaPintada es la caja justa, en la página, de un trazado: sin los puntos sueltos, y de
// una curva, hasta donde llega y no hasta los que la guían.
func (n *nivelDeContenido) cajaPintada(desde, hasta int, m matriz) ([4]float64, bool) {
	c := cajaDePuntos(nil)
	var aqui, inicio [2]float64
	suma := func(ps ...[2]float64) { c = cajaQueJunta(c, cajaDePuntos(ps)) }
	for _, o := range n.ops[desde:hasta] {
		v := n.numeros(o)
		if faltan := operandosDeTrazado[o.op] - len(v); faltan > 0 {
			continue
		}
		v = v[len(v)-operandosDeTrazado[o.op]:]
		var ps [3][2]float64
		for i := 0; o.op != "re" && i+1 < len(v); i += 2 {
			ps[i/2][0], ps[i/2][1] = puntoEn(m, v[i], v[i+1])
		}
		switch o.op {
		case "m":
			aqui, inicio = ps[0], ps[0]
		case "l":
			suma(aqui, ps[0])
			aqui = ps[0]
		case "h":
			aqui = inicio
		case "re":
			r := cajaDeLoGirado(m, [4]float64{v[0], v[1], v[0] + v[2], v[1] + v[3]})
			c = cajaQueJunta(c, r)
			aqui[0], aqui[1] = puntoEn(m, v[0], v[1])
			inicio = aqui
		case "c", "v", "y":
			a, b, fin := guiasDeCurva(o.op, aqui, ps)
			c = cajaQueJunta(c, cajaDeCurva(aqui, a, b, fin))
			aqui = fin
		}
	}
	return c, c[0] <= c[2]
}

// esDibujo dice si el trazado tiene curvas o lados sesgados y no llena su caja: un recuadro de
// esquinas redondas es un recuadro.
func (n *nivelDeContenido) esDibujo(desde, hasta int, m matriz, caja [4]float64) bool {
	// Un marco lleva dos vueltas, la de fuera y la de dentro: cuenta la mayor.
	sesgado, area, mayor := false, 0.0, 0.0
	var aqui, inicio [2]float64
	cerrar := func() {
		mayor = max(mayor, math.Abs(area+aqui[0]*inicio[1]-inicio[0]*aqui[1])/2)
		area = 0
	}
	lado := func(p [2]float64) {
		sesgado = sesgado || math.Abs(p[0]-aqui[0]) > 0.5 && math.Abs(p[1]-aqui[1]) > 0.5
		area += aqui[0]*p[1] - p[0]*aqui[1]
		aqui = p
	}
	for _, o := range n.ops[desde:hasta] {
		v := n.numeros(o)
		if len(v) < operandosDeTrazado[o.op] {
			continue
		}
		var ps [3][2]float64
		for i := 0; i+1 < min(len(v), 6); i += 2 {
			ps[i/2][0], ps[i/2][1] = puntoEn(m, v[i], v[i+1])
		}
		switch o.op {
		case "m":
			cerrar()
			aqui, inicio = ps[0], ps[0]
		case "l":
			lado(ps[0])
		case "v", "y", "c": // por donde va, no por los puntos que la guían
			p := aqui
			a, b, q := guiasDeCurva(o.op, p, ps)
			for i := range ladosDeCurva {
				lado(bezier(p, a, b, q, float64(i+1)/ladosDeCurva))
			}
		case "h":
			lado(inicio)
		case "re":
			x, y, w, h := v[0], v[1], v[2], v[3]
			for i, q := range [][2]float64{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}, {x, y}} {
				var p [2]float64
				if p[0], p[1] = puntoEn(m, q[0], q[1]); i == 0 {
					cerrar()
					aqui, inicio = p, p
				}
				lado(p)
			}
		}
	}
	cerrar()
	return sesgado && mayor < llenaSuCaja*superficie(caja)
}

// ladosDeCurva son los segmentos con los que se mide lo que encierra una.
const ladosDeCurva = 6

// guiasDeCurva son los dos puntos que guían una curva que sale de `aqui`, y donde acaba.
func guiasDeCurva(op string, aqui [2]float64, ps [3][2]float64) (a, b, fin [2]float64) {
	switch op {
	case "v":
		return aqui, ps[0], ps[1]
	case "y":
		return ps[0], ps[1], ps[1]
	}
	return ps[0], ps[1], ps[2]
}

var operandosDeTrazado = map[string]int{"m": 2, "l": 2, "re": 4, "c": 6, "v": 4, "y": 4}

func cajaQueJunta(a, b [4]float64) [4]float64 {
	return [4]float64{min(a[0], b[0]), min(a[1], b[1]), max(a[2], b[2]), max(a[3], b[3])}
}

// cajaDeCurva es la de una curva de Bézier cúbica: sus puntas y donde se vuelve.
func cajaDeCurva(p, a, b, q [2]float64) [4]float64 {
	puntos := [][2]float64{p, q}
	for i := range 2 {
		// La derivada: A·t² + B·t + C.
		c2, c1, c0 := q[i]-p[i]+3*(a[i]-b[i]), 2*(p[i]-2*a[i]+b[i]), a[i]-p[i]
		for _, t := range raicesDeCuadratica(c2, c1, c0) {
			if t > 0 && t < 1 {
				puntos = append(puntos, bezier(p, a, b, q, t))
			}
		}
	}
	return cajaDePuntos(puntos)
}

func raicesDeCuadratica(a, b, c float64) []float64 {
	if math.Abs(a) < 1e-12 {
		if b == 0 {
			return nil
		}
		return []float64{-c / b}
	}
	d := b*b - 4*a*c
	if d < 0 {
		return nil
	}
	d = math.Sqrt(d)
	return []float64{(-b + d) / (2 * a), (-b - d) / (2 * a)}
}

// --- Cambiarlas -------------------------------------------------------------------

// pintado es lo que hace con un trazado su operador.
type pintado struct{ relleno, trazo, parImpar, cierra bool }

func comoSePinta(op string) pintado {
	return pintado{
		relleno: strings.ContainsAny(op, "fFBb"), trazo: strings.ContainsAny(op, "SsBb"),
		parImpar: strings.HasSuffix(op, "*"), cierra: op[0] == 's' || op[0] == 'b',
	}
}

func (p pintado) operador() string {
	op := "f"
	switch {
	case !p.relleno && p.cierra:
		return "s"
	case !p.relleno:
		return "S"
	case p.trazo && p.cierra:
		op = "b"
	case p.trazo:
		op = "B"
	}
	if p.parImpar {
		op += "*"
	}
	return op
}

// aspectoDeForma es lo que cambia en cómo se pinta. Vacío o cero, nada; el color puede ser
// también sinColor.
type aspectoDeForma struct {
	relleno, trazo string
	grosor         float64 // en puntos de la página
}

// paraUnaDe es lo que le toca a una entre varias: si alguna lleva relleno, el color nuevo es
// solo para las que lo llevan, y lo mismo el trazo. A una figura en línea no se le pone relleno
// por estar en el mismo dibujo que otra que sí.
func (a aspectoDeForma) paraUnaDe(todas []ObjetoDePagina, una ObjetoDePagina) aspectoDeForma {
	if una.Relleno == "" && slices.ContainsFunc(todas, func(o ObjetoDePagina) bool { return o.Relleno != "" }) {
		a.relleno = ""
	}
	if una.Trazo == "" && slices.ContainsFunc(todas, func(o ObjetoDePagina) bool { return o.Trazo != "" }) {
		a.trazo = ""
	}
	return a
}

func (a aspectoDeForma) validar() error {
	for _, c := range []string{a.relleno, a.trazo} {
		if _, ok := colorDeHex(c); !ok && c != "" && c != sinColor {
			return inputError(`Colours are written "#rrggbb"; "no" removes them.`)
		}
	}
	if !(a.grosor >= 0 && a.grosor <= maxGrosorDeForma) { // tampoco NaN
		return inputError("The line width is not valid.")
	}
	return nil
}

// aplicado da los operadores que lo ponen y cómo queda el pintado.
func (a aspectoDeForma) aplicado(p pintado, m matriz) (string, pintado) {
	estado := ""
	poner := func(color, op string, va *bool) {
		if color == "" {
			return
		}
		*va = color != sinColor
		if c, ok := colorDeHex(color); ok {
			estado += numPDF(c[0]) + " " + numPDF(c[1]) + " " + numPDF(c[2]) + " " + op + " "
		}
	}
	poner(a.relleno, "rg", &p.relleno)
	poner(a.trazo, "RG", &p.trazo)
	if esc := escalaDe(m); a.grosor > 0 && p.trazo && esc > 0 {
		estado += numPDF(a.grosor/esc) + " w "
	}
	return estado, p
}

// formaCambiada es lo que se dibuja en lugar de la forma que pinta el operador k.
func (ed *editorDeContenido) formaCambiada(n *nivelCambiado, k int, r *lecturaDeNivel, c *cambioDeOperador) ([]dibujoNuevo, error) {
	s, o := r.estado(), n.ops[k]
	desde := k
	caja := s.recorte.caja
	if o.op != "sh" {
		desde = r.trazado
		var ok bool
		if caja, ok = n.cajaPintada(desde, k, s.ctm); !ok {
			return nil, errObjetoPerdido
		}
	}
	for j := desde; j < k; j++ {
		n.pag.quitados[j] = true
	}
	var recorte []dibujoNuevo
	if r.corta && desde < k { // lo que recorta sigue recortando a lo de detrás
		recorte = []dibujoNuevo{{dibujo: string(n.contenido[n.ops[desde].ini:n.ops[k-1].fin]) + " n", mover: identidad, recorta: true}}
	}
	if c.quitar {
		return recorte, nil
	}
	cuerpo, estado := string(n.contenido[o.ini:o.fin]), ""
	if o.op != "sh" {
		var pide pintado
		if estado, pide = c.aspecto.aplicado(comoSePinta(o.op), s.ctm); !pide.relleno && !pide.trazo {
			return nil, inputError("A shape needs a fill or a line. Remove it instead.")
		}
		cuerpo = n.trazadoSinRecorte(desde, k) + pide.operador()
	}
	p := dibujoNuevo{mover: c.mover, orden: c.orden}
	p.aparte = c.orden != "" || c.mover != identidad && (o.op == "sh" || !r.deja(caja, comoSePinta(o.op).trazo, c.mover))
	p.destapar(r, c, r.conSuLinea(caja, o.op != "sh" && comoSePinta(o.op).trazo))
	// Un motivo no se mueve con lo que rellena, salvo dentro de un formulario que se mueve.
	if c.mover != identidad && (!p.aparte || n.st == nil) {
		estado = ed.motivosMovidos(n, r, c) + estado
	}
	if p.aparte {
		ed.repetido += len(r.corte().estado)
		if ed.repetido > maxEstadoDeTodas {
			return nil, inputError("There are too many objects to change at once.")
		}
	} else if c.mover != identidad {
		aqui, _ := s.ctm.inversa()
		estado += matrizCM(s.ctm.por(c.mover).por(aqui)) + " "
	}
	p.dibujo = "q " + ed.velo(n, s, c) + estado + cuerpo + " Q"
	return append([]dibujoNuevo{p}, recorte...), nil
}

// deja dice si lo que recorta no toca a la forma que se pinta en esa caja, con su línea si la lleva, ni
// donde está ni donde va.
func (r *lecturaDeNivel) deja(caja [4]float64, conLinea bool, mover matriz) bool {
	s, esquinas := r.estado(), puntasDeCaja(r.conSuLinea(caja, conLinea))
	nuevas := esquinas
	for i, q := range esquinas {
		nuevas[i][0], nuevas[i][1] = puntoEn(mover, q[0], q[1])
	}
	return s.recorte.deja(esquinas) && s.recorte.deja(nuevas)
}

// conSuLinea es la caja con lo que sobresale la línea, si la lleva.
func (r *lecturaDeNivel) conSuLinea(caja [4]float64, conLinea bool) [4]float64 {
	s, medio := r.estado(), 0.0
	if conLinea {
		medio = r.grosor() / 2
	}
	return ensanchada(caja, [2]float64{medio * math.Hypot(s.ctm[0], s.ctm[2]), medio * math.Hypot(s.ctm[1], s.ctm[3])})
}

// trazadoSinRecorte son los operadores [desde, hasta) sin los que recortan.
func (n *nivelDeContenido) trazadoSinRecorte(desde, hasta int) string {
	var b strings.Builder
	for _, o := range n.ops[desde:hasta] {
		if o.op[0] != 'W' {
			b.Write(n.contenido[o.ini:o.fin])
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// grosor es el ancho de línea vigente, en unidades de aquí. El de un estado gráfico con
// nombre no se mira: casi ninguno lo lleva.
func (r *lecturaDeNivel) grosor() float64 {
	for i := len(r.pila) - 1; i >= 0; i-- {
		if j, ok := r.pila[i].vigentes["w"]; ok {
			t := r.pila[i].repetir[j]
			if v := r.n.numeros(opDeContenido{ini: t.ini, fin: t.fin}); len(v) > 0 {
				return v[len(v)-1]
			}
		}
	}
	return 1
}

// motivosMovidos vuelve a elegir los motivos con los que se pinta la forma, llevados con
// ella: un motivo está fijo en la página, no en lo que rellena (§8.7.2).
func (ed *editorDeContenido) motivosMovidos(n *nivelCambiado, r *lecturaDeNivel, c *cambioDeOperador) string {
	vuelta, ok := n.base.inversa()
	if !ok {
		return ""
	}
	mover := n.base.por(c.mover).por(vuelta)
	cat, _ := n.d.resolver(n.recursos["Pattern"]).(pdfDict)
	var b strings.Builder
	for _, trazo := range []bool{false, true} {
		ops := []byte(r.color(trazo))
		partes := n.d.opsDeContenido(ops)
		if len(partes) == 0 {
			continue
		}
		o := partes[len(partes)-1]
		operandos := (&nivelDeContenido{d: n.d, contenido: ops}).operandosDe(opDeContenido{ini: o.ini, fin: o.fin})
		if len(operandos) == 0 {
			continue
		}
		nombre, ok := operandos[len(operandos)-1].(pdfName)
		if !ok || o.op != "scn" && o.op != "SCN" || cat[nombre] == nil {
			continue
		}
		nuevo := ed.motivoMovido(n, cat[nombre], mover)
		if nuevo == "" {
			continue
		}
		// El color de uno sin el suyo va delante del nombre, que es lo último.
		corte := o.ini + strings.LastIndexByte(string(ops[o.ini:o.fin]), '/')
		b.WriteString(string(ops[:corte]) + "/" + string(nuevo) + " " + o.op + " ")
	}
	return b.String()
}

// motivoMovido es el nombre, en ese nivel, de una copia del motivo con otra matriz.
func (ed *editorDeContenido) motivoMovido(n *nivelCambiado, v pdfObj, mover matriz) pdfName {
	dict, _ := n.d.resolver(v).(pdfDict)
	st, _ := n.d.resolver(v).(*pdfStream)
	if st != nil {
		dict = st.Dict
	}
	if dict == nil {
		return ""
	}
	clave := fmt.Sprintf("%p %v", dict, mover)
	num, hay := ed.motivos[clave]
	if !hay {
		num = ed.e.reservar()
		if st != nil {
			ed.e.copiarFlujo(ed.doc, st, origenObj{}, num)
		} else {
			copia, _ := ed.e.copiarValor(ed.doc, dict).(pdfDict)
			ed.e.cuerpos[num-1] = objetoSalida{valor: copia}
		}
		if copia, ok := ed.e.cuerpos[num-1].valor.(pdfDict); ok {
			m := n.d.matrizDe(dict).por(mover)
			copia["Matrix"] = pdfArray{m[0], m[1], m[2], m[3], m[4], m[5]}
		}
		if ed.motivos == nil {
			ed.motivos = map[string]int{}
		}
		ed.motivos[clave] = num
	}
	cat, _ := n.d.resolver(n.recursos["Pattern"]).(pdfDict)
	return nombrarEn(cat, n.motivos, "SytuePt", pdfRef{Num: num})
}
