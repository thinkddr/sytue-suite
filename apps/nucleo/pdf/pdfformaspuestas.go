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
	// maxSegmentosDeTrazado acota cuántos segmentos se exponen o editan en un trazado.
	maxSegmentosDeTrazado = 200
)

// SegmentoDeTrazado es un paso del trazado de una forma, en puntos de la página.
type SegmentoDeTrazado struct {
	Op     string       `json:"op"`
	Puntos [][2]float64 `json:"puntos,omitempty"`
}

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
	"q": true, "Q": true, "cm": true, "w": true, "J": true, "j": true, "M": true, "gs": true, "g": true, "G": true, "rg": true, "RG": true, "k": true, "K": true,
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
			im.ID, im.Fija, im.RecortadaConTexto, im.Opacidad = textoDeCamino(suyo), !r.sePuedeRepetir(), r.recortadaConTexto(), opacidadDe(t.e.estado.alfaRelleno)
			if t.formas && im.EsMascara {
				im.Relleno = colorDeForma(t.e.estado.relleno, t.e.estado.patRelleno)
			}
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
	f := ObjetoDePagina{
		ID: textoDeCamino(append(slices.Clip(t.camino), k)), Tipo: tipoDegradado,
		Fija: !r.sePuedeRepetir(), RecortadaConTexto: r.recortadaConTexto(),
	}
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
		if pide.trazo {
			f.Trazo = colorDeForma(st.trazo, st.patTrazo)
			f.Grosor = math.Round(st.grosor*escalaDe(s.ctm)*1000) / 1000
		}
		var hay bool
		if caja, hay = t.n.cajaPintada(r.trazado, k, s.ctm); !hay {
			return f, false
		}
		f.dibuja = t.n.esDibujo(r.trazado, k, s.ctm, caja)
		if pide.trazo {
			caja = t.n.cajaConInglete(caja, r.trazado, k, s.ctm, pide.cierra, st.grosor, st.union, st.limite)
		}
		dibujo = t.n.contenido[t.n.ops[r.trazado].ini:o.fin]
	}
	f.Rect = cajaComun(caja, s.recorte.caja)
	if _, ok := s.ctm.inversa(); !ok || cajaVacia(f.Rect) {
		return f, false
	}
	f.esquinas = puntasDeCaja(caja)
	if o.op != "sh" { // un degradado llena su recorte: sin él no acaba en ningún sitio
		f.destapada(s.recorte)
		if !f.Fija {
			f.Trazado = t.n.trazadoDeForma(r.trazado, k, s.ctm)
		}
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

// trazadoDeForma convierte los operadores del trazado [desde, hasta) a pasos normalizados
// (m, l, c, h) en coordenadas de la página. Devuelve nil si supera maxSegmentosDeTrazado.
func (n *nivelDeContenido) trazadoDeForma(desde, hasta int, m matriz) []SegmentoDeTrazado {
	lt := lectorDeTrazado{
		n:   n,
		m:   m,
		out: make([]SegmentoDeTrazado, 0, min(hasta-desde, maxSegmentosDeTrazado)),
	}
	for _, o := range n.ops[desde:hasta] {
		if !lt.paso(o) {
			return nil
		}
	}
	if len(lt.out) == 0 {
		return nil
	}
	return lt.out
}

type lectorDeTrazado struct {
	n            *nivelDeContenido
	m            matriz
	out          []SegmentoDeTrazado
	aqui, inicio [2]float64
	hayAqui      bool
}

func (lt *lectorDeTrazado) paso(o opDeContenido) bool {
	if o.op == "h" {
		if !lt.hayAqui {
			return true
		}
		lt.aqui = lt.inicio
		lt.out = append(lt.out, SegmentoDeTrazado{Op: "h"})
		return len(lt.out) <= maxSegmentosDeTrazado
	}
	espera, ok := operandosDeTrazado[o.op]
	if !ok {
		return true
	}
	v := lt.n.numeros(o)
	if len(v) < espera {
		return true
	}
	v = v[len(v)-espera:]
	switch o.op {
	case "m":
		var p [2]float64
		p[0], p[1] = puntoEn(lt.m, v[0], v[1])
		lt.aqui, lt.inicio, lt.hayAqui = p, p, true
		lt.out = append(lt.out, SegmentoDeTrazado{Op: "m", Puntos: [][2]float64{p}})
	case "l":
		if !lt.hayAqui {
			return true
		}
		var p [2]float64
		p[0], p[1] = puntoEn(lt.m, v[0], v[1])
		lt.aqui = p
		lt.out = append(lt.out, SegmentoDeTrazado{Op: "l", Puntos: [][2]float64{p}})
	case "c", "v", "y":
		if !lt.hayAqui {
			return true
		}
		var ps [3][2]float64
		for i := 0; i+1 < len(v); i += 2 {
			ps[i/2][0], ps[i/2][1] = puntoEn(lt.m, v[i], v[i+1])
		}
		a, b, fin := guiasDeCurva(o.op, lt.aqui, ps)
		lt.aqui = fin
		lt.out = append(lt.out, SegmentoDeTrazado{Op: "c", Puntos: [][2]float64{a, b, fin}})
	case "re":
		return lt.rectangulo(v[0], v[1], v[2], v[3])
	}
	return len(lt.out) <= maxSegmentosDeTrazado
}

func (lt *lectorDeTrazado) rectangulo(x, y, w, h float64) bool {
	if len(lt.out)+5 > maxSegmentosDeTrazado {
		return false
	}
	var c0, c1, c2, c3 [2]float64
	c0[0], c0[1] = puntoEn(lt.m, x, y)
	c1[0], c1[1] = puntoEn(lt.m, x+w, y)
	c2[0], c2[1] = puntoEn(lt.m, x+w, y+h)
	c3[0], c3[1] = puntoEn(lt.m, x, y+h)
	lt.aqui, lt.inicio, lt.hayAqui = c0, c0, true
	lt.out = append(lt.out,
		SegmentoDeTrazado{Op: "m", Puntos: [][2]float64{c0}},
		SegmentoDeTrazado{Op: "l", Puntos: [][2]float64{c1}},
		SegmentoDeTrazado{Op: "l", Puntos: [][2]float64{c2}},
		SegmentoDeTrazado{Op: "l", Puntos: [][2]float64{c3}},
		SegmentoDeTrazado{Op: "h"},
	)
	return true
}

func puntoValidoDeTrazado(p [2]float64) bool {
	return math.Abs(p[0]) < 1e6 && math.Abs(p[1]) < 1e6
}

func validarTrazado(trazado []SegmentoDeTrazado) error {
	if len(trazado) > maxSegmentosDeTrazado {
		return inputError("The path has too many segments.")
	}
	hayInicio, dibuja := false, false
	for _, seg := range trazado {
		switch seg.Op {
		case "m":
			if len(seg.Puntos) != 1 || !puntoValidoDeTrazado(seg.Puntos[0]) {
				return inputError("The path is not valid.")
			}
			hayInicio = true
		case "l":
			if !hayInicio || len(seg.Puntos) != 1 || !puntoValidoDeTrazado(seg.Puntos[0]) {
				return inputError("The path is not valid.")
			}
			dibuja = true
		case "c":
			if !hayInicio || len(seg.Puntos) != 3 {
				return inputError("The path is not valid.")
			}
			for _, p := range seg.Puntos {
				if !puntoValidoDeTrazado(p) {
					return inputError("The path is not valid.")
				}
			}
			dibuja = true
		case "h":
			if !hayInicio || len(seg.Puntos) != 0 {
				return inputError("The path is not valid.")
			}
		default:
			return inputError("The path is not valid.")
		}
	}
	if !dibuja {
		return inputError("The path needs at least one line or curve.")
	}
	return nil
}

func escribirTrazadoLocal(trazado []SegmentoDeTrazado, inv matriz) string {
	var b strings.Builder
	for _, seg := range trazado {
		for _, p := range seg.Puntos {
			x, y := puntoEn(inv, p[0], p[1])
			b.WriteString(numPDFDecimales(x, 6))
			b.WriteByte(' ')
			b.WriteString(numPDFDecimales(y, 6))
			b.WriteByte(' ')
		}
		b.WriteString(seg.Op)
		b.WriteByte(' ')
	}
	return b.String()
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
	if math.Abs(a) <= 1e-12*max(1, math.Abs(b), math.Abs(c)) {
		if b == 0 {
			return nil
		}
		return []float64{-c / b}
	}
	d := b*b - 4*a*c
	if d < 0 {
		return nil
	}
	sd := math.Sqrt(d)
	if b == 0 {
		return []float64{sd / (2 * a), -sd / (2 * a)}
	}
	q := -0.5 * (b + math.Copysign(sd, b))
	return []float64{q / a, c / q}
}

func dirUnitario(a, b [2]float64) ([2]float64, bool) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := math.Hypot(dx, dy)
	if l < 1e-9 {
		return [2]float64{}, false
	}
	return [2]float64{dx / l, dy / l}, true
}

func dirCurvaCubica(p0, p1, p2, p3 [2]float64) (out, in [2]float64, okO, okI bool) {
	if out, okO = dirUnitario(p0, p1); !okO {
		if out, okO = dirUnitario(p0, p2); !okO {
			out, okO = dirUnitario(p0, p3)
		}
	}
	if in, okI = dirUnitario(p2, p3); !okI {
		if in, okI = dirUnitario(p1, p3); !okI {
			in, okI = dirUnitario(p0, p3)
		}
	}
	return out, in, okO, okI
}

type trazadorInglete struct {
	caja                             [4]float64
	m                                matriz
	hw, limite                       float64
	inicio, aqui, primeroOut, prevIn [2]float64
	hayInicio, hayPrimero, tienePrev bool
}

func (t *trazadorInglete) inglete(v, d1, d2 [2]float64) {
	cruz := d1[0]*d2[1] - d1[1]*d2[0]
	if math.Abs(cruz) < 1e-6 {
		return
	}
	lado := 1.0
	if cruz > 0 {
		lado = -1
	}
	sx := (-d1[1] - d2[1]) * t.hw * lado
	sy := (d1[0] + d2[0]) * t.hw * lado
	l2 := sx*sx + sy*sy
	if l2 <= 1e-12 || t.limite > 0 && 2*t.hw/math.Sqrt(l2) > t.limite {
		return
	}
	k := 2 * t.hw * t.hw / l2
	px, py := puntoEn(t.m, v[0]+sx*k, v[1]+sy*k)
	t.caja = cajaQueJunta(t.caja, [4]float64{px, py, px, py})
}

func (t *trazadorInglete) agregar(v, out, in [2]float64, okO, okI bool) {
	if t.tienePrev && okO {
		t.inglete(v, t.prevIn, out)
	}
	if !t.hayPrimero && okO {
		t.primeroOut, t.hayPrimero = out, true
	}
	if okI {
		t.prevIn, t.tienePrev = in, true
	}
}

func (t *trazadorInglete) cerrar() {
	if !t.hayInicio {
		return
	}
	if d, ok := dirUnitario(t.aqui, t.inicio); ok {
		t.agregar(t.aqui, d, d, true, true)
		t.aqui = t.inicio
	}
	if t.tienePrev && t.hayPrimero {
		t.inglete(t.inicio, t.prevIn, t.primeroOut)
	}
	t.hayInicio, t.hayPrimero, t.tienePrev = false, false, false
}

func (t *trazadorInglete) curva(a, b, fin [2]float64) {
	out, in, okO, okI := dirCurvaCubica(t.aqui, a, b, fin)
	t.agregar(t.aqui, out, in, okO, okI)
	t.aqui = fin
}

func (t *trazadorInglete) paso(op string, v []float64) {
	switch {
	case op == "m" && len(v) >= 2:
		t.inicio, t.aqui = [2]float64{v[0], v[1]}, [2]float64{v[0], v[1]}
		t.hayInicio, t.hayPrimero, t.tienePrev = true, false, false
	case op == "l" && len(v) >= 2 && t.hayInicio:
		p := [2]float64{v[0], v[1]}
		if d, ok := dirUnitario(t.aqui, p); ok {
			t.agregar(t.aqui, d, d, true, true)
		}
		t.aqui = p
	case op == "c" && len(v) >= 6 && t.hayInicio:
		t.curva([2]float64{v[0], v[1]}, [2]float64{v[2], v[3]}, [2]float64{v[4], v[5]})
	case op == "v" && len(v) >= 4 && t.hayInicio:
		t.curva(t.aqui, [2]float64{v[0], v[1]}, [2]float64{v[2], v[3]})
	case op == "y" && len(v) >= 4 && t.hayInicio:
		fin := [2]float64{v[2], v[3]}
		t.curva([2]float64{v[0], v[1]}, fin, fin)
	case op == "h":
		t.cerrar()
	case op == "re" && len(v) >= 4:
		t.hayInicio, t.hayPrimero, t.tienePrev = false, false, false
	}
}

// cajaConInglete ensancha la caja de un trazado con su medio grosor y con las
// puntas de los ingletes (§8.5.3.1): en ángulos agudos entre rectas o curvas,
// el pico sobresale hasta `limite` veces el medio grosor.
func (n *nivelDeContenido) cajaConInglete(caja [4]float64, desde, hasta int, m matriz, cierra bool, grosor float64, union int, limite float64) [4]float64 {
	hw := grosor / 2
	caja = ensanchada(caja, [2]float64{hw * math.Hypot(m[0], m[2]), hw * math.Hypot(m[1], m[3])})
	if hw <= 0 || union != 0 {
		return caja
	}
	t := trazadorInglete{caja: caja, m: m, hw: hw, limite: limite}
	for i := desde; i < hasta; i++ {
		t.paso(n.ops[i].op, n.numeros(n.ops[i]))
	}
	if cierra && t.hayInicio {
		t.cerrar()
	}
	return t.caja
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
		var err error
		if estado, cuerpo, err = n.cuerpoDeForma(desde, k, s.ctm, c, o.op); err != nil {
			return nil, err
		}
	}
	p := dibujoNuevo{mover: c.mover, orden: c.orden}
	cajaConLinea := n.cajaDeFormaConLinea(caja, desde, k, r)
	p.aparte = c.orden != "" || c.mover != identidad && (o.op == "sh" || !r.dejaCaja(cajaConLinea, c.mover))
	p.destapar(r, c, cajaConLinea)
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

func (n *nivelDeContenido) cuerpoDeForma(desde, k int, m matriz, c *cambioDeOperador, op string) (estado, cuerpo string, err error) {
	estado, pide := c.aspecto.aplicado(comoSePinta(op), m)
	if !pide.relleno && !pide.trazo {
		return "", "", inputError("A shape needs a fill or a line. Remove it instead.")
	}
	if len(c.trazado) > 0 {
		inv, ok := m.inversa()
		if !ok {
			return "", "", errObjetoPerdido
		}
		return estado, escribirTrazadoLocal(c.trazado, inv) + pide.operador(), nil
	}
	return estado, n.trazadoSinRecorte(desde, k) + pide.operador(), nil
}

func (n *nivelDeContenido) cajaDeFormaConLinea(caja [4]float64, desde, k int, r *lecturaDeNivel) [4]float64 {
	if op := n.ops[k].op; op != "sh" {
		if p0 := comoSePinta(op); p0.trazo {
			return n.cajaConInglete(caja, desde, k, r.estado().ctm, p0.cierra, r.grosor(), r.union(), r.limite())
		}
	}
	return caja
}

// dejaCaja dice si lo que recorta no toca a esa caja, ni donde está ni donde va.
func (r *lecturaDeNivel) dejaCaja(caja [4]float64, mover matriz) bool {
	s, esquinas := r.estado(), puntasDeCaja(caja)
	nuevas := esquinas
	for i, q := range esquinas {
		nuevas[i][0], nuevas[i][1] = puntoEn(mover, q[0], q[1])
	}
	return s.recorte.deja(esquinas) && s.recorte.deja(nuevas)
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

// valorDeEstado lee el último operador numérico de esa clase vigente en la pila.
func (r *lecturaDeNivel) valorDeEstado(clase string, porDefecto float64) float64 {
	for i := len(r.pila) - 1; i >= 0; i-- {
		if j, ok := r.pila[i].vigentes[clase]; ok {
			t := r.pila[i].repetir[j]
			if v := r.n.numeros(opDeContenido{ini: t.ini, fin: t.fin}); len(v) > 0 {
				return v[len(v)-1]
			}
		}
	}
	return porDefecto
}

// grosor es el ancho de línea vigente, en unidades de aquí. El de un estado gráfico con
// nombre no se mira: casi ninguno lo lleva.
func (r *lecturaDeNivel) grosor() float64 { return r.valorDeEstado("w", 1) }

func (r *lecturaDeNivel) union() int { return int(r.valorDeEstado("j", 0)) }

func (r *lecturaDeNivel) limite() float64 { return r.valorDeEstado("M", 10) }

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
