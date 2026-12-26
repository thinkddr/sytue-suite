// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// El subrayado y el tachado de un texto.
//
// En un PDF no son de la letra: son rayas sueltas que se pintan cerca. Se reconocen por dónde están
// —las de cualquier programa, que casi todos las dibujan igual— y van con su texto: se mueven, crecen
// y se borran con él, y al repartir los renglones se vuelven a trazar bajo las mismas letras.

type claseDeRaya int

const (
	rayaDebajo claseDeRaya = iota
	rayaEnMedio
)

// rayaSuelta es un trazo recto y fino de la página.
type rayaSuelta struct {
	camino []int
	puntas [2][2]float64 // en la página
	grosor float64
	color  string // #rrggbb
	pone   string // los operadores que ponen su color, de relleno
	traza  bool   // la pinta una línea, y no un relleno
	// deLetras: es de un texto, y no un dibujo. delTexto: además es de su color, y cambia con él.
	deLetras, delTexto bool
}

// rayaDeLetra es la que lleva una letra, en puntos y desde la línea base de su renglón. Sin color, es
// del de la letra.
type rayaDeLetra struct {
	clase        claseDeRaya
	baja, grosor float64
	pone         string
}

// Dónde va una nueva y lo gruesa que es, en em.
const (
	emSubrayado = 0.13
	emTachado   = -0.27
	emRaya      = 0.06
)

// --- Leerlas ----------------------------------------------------------------------

// pintado apunta lo que tapa un trazado, y si es una raya.
func (t *lectorDeTexto) pintado(k int, r *lecturaDeNivel) {
	como := comoSePinta(t.n.ops[k].op)
	y := t.raya(k, como, r)
	if t.tapas != nil && como.relleno {
		t.tapar(t.n.recorteDelTrazado(r.trazado, k, r.estado().ctm).caja, y, r)
	}
}

// raya la apunta, si lo es.
func (t *lectorDeTexto) raya(k int, como pintado, r *lecturaDeNivel) *rayaSuelta {
	if t.rayas == nil || como.relleno == como.trazo || len(*t.rayas) >= maxRayas || len(r.ocultas) > 0 {
		return nil
	}
	y := &rayaSuelta{camino: append(slices.Clip(t.camino), k), traza: como.trazo}
	if !y.leer(t.n, r.trazado, k, r) || cajaVacia(cajaComun(ensanchada(cajaDePuntos(y.puntas[:]), [2]float64{y.grosor, y.grosor}), r.estado().recorte.caja)) {
		return nil
	}
	y.color, y.pone = t.e.estado.relleno, r.color(false)
	if y.traza {
		y.color, y.pone = t.e.estado.trazo, deRelleno(r.color(true))
	}
	if y.pone == "" {
		y.pone = colorPorDefecto(y.color, "rg", "g")
	}
	*t.rayas = append(*t.rayas, y)
	return y
}

// leer saca sus puntas y su grosor del trazado [desde, k), si es uno solo y recto.
func (y *rayaSuelta) leer(n *nivelDeContenido, desde, k int, r *lecturaDeNivel) bool {
	var ps [][2]float64
	m := r.estado().ctm
	poner := func(px, py float64) {
		x, z := puntoEn(m, px, py)
		ps = append(ps, [2]float64{x, z})
	}
	for i := desde; i < k; i++ {
		v := n.numeros(n.ops[i])
		switch op := n.ops[i].op; {
		case op == "re" && len(v) == 4 && len(ps) == 0:
			poner(v[0], v[1])
			poner(v[0]+v[2], v[1])
			poner(v[0]+v[2], v[1]+v[3])
			poner(v[0], v[1]+v[3])
		case op == "m" && len(v) == 2 && len(ps) == 0, op == "l" && len(v) == 2 && len(ps) > 0 && len(ps) < 5:
			poner(v[0], v[1])
		case op != "h":
			return false
		}
	}
	return y.medir(ps, r.grosor()*escalaDe(m))
}

// medir saca sus puntas y su grosor de las esquinas de su trazado.
func (y *rayaSuelta) medir(ps [][2]float64, grosor float64) bool {
	if len(ps) == 5 && ps[4] == ps[0] {
		ps = ps[:4]
	}
	lado := func(p, q [2]float64) float64 { return math.Hypot(q[0]-p[0], q[1]-p[1]) }
	medio := func(p, q [2]float64) [2]float64 { return [2]float64{(p[0] + q[0]) / 2, (p[1] + q[1]) / 2} }
	switch {
	case y.traza && len(ps) == 2:
		y.puntas, y.grosor = [2][2]float64{ps[0], ps[1]}, grosor
	case y.traza || len(ps) != 4 || lado(medio(ps[0], ps[2]), medio(ps[1], ps[3])) > 0.01:
		return false
	case lado(ps[0], ps[1]) >= lado(ps[1], ps[2]):
		y.puntas, y.grosor = [2][2]float64{medio(ps[0], ps[3]), medio(ps[1], ps[2])}, lado(ps[1], ps[2])
	default:
		y.puntas, y.grosor = [2][2]float64{medio(ps[0], ps[1]), medio(ps[2], ps[3])}, lado(ps[0], ps[1])
	}
	return lado(y.puntas[0], y.puntas[1]) > y.grosor
}

// deRelleno cambia los operadores que ponen el color de la línea por los del relleno.
func deRelleno(ops string) string {
	partes := strings.Fields(ops)
	for i, p := range partes {
		switch p {
		case "RG", "G", "K", "CS", "SC", "SCN":
			partes[i] = strings.ToLower(p)
		}
	}
	return strings.Join(partes, " ")
}

// conSusRayas le da a cada letra las que lleva, y a cada renglón, las suyas.
func conSusRayas(bs []*bloqueDeTexto, rayas []*rayaSuelta) []*bloqueDeTexto {
	type colocada struct {
		*rayaSuelta
		b, desde, hasta float64
	}
	enEjes := map[[2]float64][]colocada{}
	for _, b := range bs {
		ejes := [2]float64{b.cx, b.sy}
		cs, hechas := enEjes[ejes]
		if !hechas {
			for _, y := range rayas {
				a0, b0 := alRenglon(b.cx, b.sy, y.puntas[0][0], y.puntas[0][1])
				a1, b1 := alRenglon(b.cx, b.sy, y.puntas[1][0], y.puntas[1][1])
				if math.Abs(b1-b0) <= 0.02*math.Abs(a1-a0) {
					cs = append(cs, colocada{y, (b0 + b1) / 2, min(a0, a1), max(a0, a1)})
				}
			}
			slices.SortFunc(cs, func(p, q colocada) int { return cmp.Compare(p.b, q.b) })
			enEjes[ejes] = cs
		}
		for _, r := range b.renglones {
			mayor := r.emEntre(math.Inf(-1), math.Inf(1))
			i, _ := slices.BinarySearchFunc(cs, r.b-emDebajo*mayor, func(c colocada, v float64) int { return cmp.Compare(c.b, v) })
			for ; i < len(cs) && cs[i].b <= r.b+emEncima*mayor; i++ {
				c := cs[i]
				if clase, es := r.claseDe(r.b-c.b, c.grosor, c.desde, c.hasta); es && !c.deLetras {
					c.deLetras = true
					r.poner(c.rayaSuelta, clase, r.b-c.b, c.desde, c.hasta)
				}
			}
		}
	}
	for _, b := range bs {
		b.rayarLosHuecos()
	}
	return bs
}

// rayarLosHuecos: el espacio o el guion con que un renglón sigue en otro va como las letras que
// separa, que no es de su texto y casi nadie lo subraya.
func (b *bloqueDeTexto) rayarLosHuecos() {
	for i, r := range b.renglones[:len(b.renglones)-1] {
		r.rayarElHueco(r.letras, b.renglones[i+1].letras[0])
	}
}

// rayarElHueco lo hace en esas letras del renglón, que sigue en la otra.
func (r *renglonDeTexto) rayarElHueco(ls []letraPuesta, otra letraPuesta) {
	n := len(ls)
	if r.sigue == saltoGuion {
		n--
	}
	for n > 0 && ls[n-1].esEspacio() {
		n--
	}
	if n <= 0 || n == len(ls) {
		return
	}
	comunes := lasDeLosDos(ls[n-1].rayas, otra)
	for i := n; i < len(ls); i++ {
		ls[i].rayas = comunes
	}
}

// lasDeLosDos son esas rayas, sin las que no lleva la otra letra.
func lasDeLosDos(ys []rayaDeLetra, otra letraPuesta) []rayaDeLetra {
	return slices.DeleteFunc(slices.Clone(ys), func(y rayaDeLetra) bool { return !otra.lleva(y.clase) })
}

// rayaEn dice si la lleva esa parte del texto. La unión de dos renglones, si la llevan los dos.
func (b *bloqueDeTexto) rayaEn(us []unidad, i int, clase claseDeRaya) bool {
	en := func(i int) bool {
		return i >= 0 && i < len(us) && us[i].letra >= 0 && b.renglones[us[i].renglon].letras[us[i].letra].lleva(clase)
	}
	return en(i) || us[i].letra < 0 && en(i-1) && en(i+1)
}

// Hasta dónde puede estar de la línea base una raya que es de su renglón, en em.
const (
	emDebajo = 0.3
	emEncima = 0.45
)

// claseDe dice si es suya la que baja eso de la línea base y va de un sitio a otro, y qué es. La que
// empieza o acaba lejos de sus letras es de otra cosa: el borde de una tabla, la línea en la que se
// escribe.
func (r *renglonDeTexto) claseDe(baja, grosor, desde, hasta float64) (claseDeRaya, bool) {
	em := r.emEntre(desde, hasta)
	if grosor > 0.2*em || desde < r.a-0.3*em || hasta > r.hasta+0.3*em || hasta-desde <= 0.2*em {
		return 0, false
	}
	switch baja /= em; {
	case baja >= 0.02 && baja <= emDebajo:
		return rayaDebajo, true
	case baja <= -0.15 && baja >= -emEncima:
		return rayaEnMedio, true
	}
	return 0, false
}

// emEntre es el cuerpo de la letra más grande que hay de un sitio a otro del renglón, o el del
// renglón, que un superíndice se subraya como lo de su lado.
func (r *renglonDeTexto) emEntre(desde, hasta float64) float64 {
	em, x := r.em, r.a
	for i := range r.letras {
		l := &r.letras[i]
		if medio := x + l.ancho/2; medio >= desde && medio <= hasta {
			em = max(em, l.estilo.em())
		}
		x += l.ancho + l.tras
	}
	return em
}

func (r *renglonDeTexto) poner(y *rayaSuelta, clase claseDeRaya, baja, desde, hasta float64) {
	x := r.a
	for i := range r.letras {
		l := &r.letras[i]
		if medio := x + l.ancho/2; medio >= desde && medio <= hasta {
			suya := rayaDeLetra{clase: clase, baja: baja, grosor: y.grosor, pone: y.pone}
			if l.estilo.colorHex == y.color {
				y.delTexto, suya.pone = true, ""
			}
			l.rayas = append(slices.Clip(l.rayas), suya)
		}
		x += l.ancho + l.tras
	}
	r.rayas = append(r.rayas, y)
}

// lleva dice si la letra tiene una de esas.
func (l letraPuesta) lleva(clase claseDeRaya) bool {
	return slices.ContainsFunc(l.rayas, func(y rayaDeLetra) bool { return y.clase == clase })
}

// rayado dice si las llevan todas las letras del bloque. El punto de una lista no cuenta.
func (b *bloqueDeTexto) rayado(clase claseDeRaya) bool {
	hay := false
	for _, r := range b.renglones {
		for _, l := range r.letras[trasElTabulador(r.letras):] {
			if l.esEspacio() {
				continue
			}
			if hay = l.lleva(clase); !hay {
				return false
			}
		}
	}
	return hay
}

// trasElTabulador es la primera letra de detrás del punto de una lista, o la primera de todas.
func trasElTabulador(ls []letraPuesta) int {
	return 1 + slices.IndexFunc(ls, letraPuesta.esTabulador)
}

// --- Cambiarlas -------------------------------------------------------------------

// conRaya pone o quita las de una clase. La que ya estaba se queda como era.
func conRaya(ys []rayaDeLetra, clase claseDeRaya, pon *bool, em float64) []rayaDeLetra {
	esDeEsa := func(y rayaDeLetra) bool { return y.clase == clase }
	switch {
	case pon == nil || *pon && slices.ContainsFunc(ys, esDeEsa):
		return ys
	case !*pon:
		return slices.DeleteFunc(slices.Clone(ys), esDeEsa)
	}
	baja := emSubrayado
	if clase == rayaEnMedio {
		baja = emTachado
	}
	return append(slices.Clip(ys), rayaDeLetra{clase: clase, baja: baja * em, grosor: emRaya * em})
}

// deRayas dice si el cambio pone o quita alguna.
func (c *cambioDeEstilo) deRayas() bool { return c.subrayado != nil || c.tachado != nil }

// rayas son las de una letra de antes con el cambio, si crece f. Un superíndice las lleva como el
// texto que tiene al lado; si no lo tiene, sube con ellas.
func (c *cambioDeEstilo) rayas(l letraPuesta, f float64) []rayaDeLetra {
	ys, em := l.rayas, l.estilo.em()*f
	if c.base == nil && f != 1 {
		ys = conEscala(ys, f, 0)
	}
	switch {
	case c.base != nil:
		em = c.em
	case l.sube(c.em):
		em = c.em * f
	}
	ys = conRaya(conRaya(ys, rayaDebajo, c.subrayado, em), rayaEnMedio, c.tachado, em)
	if c.base != nil && c.solo && *c.base != 0 {
		ys = conEscala(ys, encogeIndice, *c.base)
	}
	return ys
}

// conEscala son las mismas para una letra así de grande y que sube eso.
func conEscala(ys []rayaDeLetra, f, sube float64) []rayaDeLetra {
	ys = slices.Clone(ys)
	for i := range ys {
		ys[i].baja, ys[i].grosor = ys[i].baja*f-sube, ys[i].grosor*f
	}
	return ys
}

// rayarSolo pone o quita las del bloque, o de esa parte de su texto, sin tocar las letras, que ya se
// han llevado a otro sitio con esa matriz.
func (w *escritorDeTexto) rayarSolo(b *bloqueDeTexto, c CambioDeTextoPuesto, estilo cambioDeEstilo, mover matriz) error {
	if b.primero().st.fuente.vertical {
		return errSoloMover
	}
	us, _ := b.unidades()
	desde, hasta := 0, len(us)
	if c.Hasta > c.Desde {
		desde, hasta = min(c.Desde, len(us)), min(c.Hasta, len(us))
	}
	suyas := map[*renglonDeTexto][]letraPuesta{}
	for _, u := range us[desde:hasta] {
		if u.letra < 0 {
			continue
		}
		r := b.renglones[u.renglon]
		if suyas[r] == nil {
			suyas[r] = slices.Clone(r.letras)
		}
		suyas[r][u.letra].rayas = estilo.rayas(r.letras[u.letra], 1)
	}
	for i, r := range b.renglones {
		ls := suyas[r]
		if ls != nil && i+1 < len(b.renglones) {
			otras := suyas[b.renglones[i+1]]
			if otras == nil {
				otras = b.renglones[i+1].letras
			}
			r.rayarElHueco(ls, otras[0])
		}
		if ls == nil || slices.EqualFunc(ls, r.letras, func(p, q letraPuesta) bool { return slices.Equal(p.rayas, q.rayas) }) {
			continue
		}
		if estilo.color != nil { // las letras ya son de otro
			for i := range ls {
				otro := *ls[i].estilo
				otro.ponerColor(*estilo.color)
				ls[i].estilo = &otro
			}
		}
		for _, y := range r.rayas {
			w.en(y.camino).quitar = true
		}
		w.trazarRayas(r.ops[len(r.ops)-1], renglonNuevo{letras: ls, a: r.a, b: r.b}, mover)
	}
	return nil
}

// llevarRayas mueve las de un renglón con él, y les cambia el color si son del de su texto.
func (w *escritorDeTexto) llevarRayas(r *renglonDeTexto, mover matriz, color *[3]float64) {
	for _, y := range r.rayas {
		c := w.en(y.camino)
		c.mover = mover
		switch {
		case color == nil || !y.delTexto:
		case y.traza:
			c.aspecto.trazo = colorHex(*color)
		default:
			c.aspecto.relleno = colorHex(*color)
		}
	}
}

// --- Superíndices y subíndices ----------------------------------------------------

const (
	posicionSuper  = "superindice"
	posicionSub    = "subindice"
	posicionNormal = "normal"

	// Lo que encoge la letra, y lo que sube o baja, en partes del cuerpo del bloque.
	encogeIndice = 0.6
	emSuperior   = 0.33
	emInferior   = -0.15
)

// subida es lo que queda sobre la línea base de su renglón, lo ponga quien lo ponga.
func (l letraPuesta) subida() float64 { return l.base + l.estilo.ts*l.estilo.lin[3] }

// sube dice si es de un superíndice o de un subíndice, en un texto de ese cuerpo.
func (l letraPuesta) sube(em float64) bool { return math.Abs(l.subida()) > 0.05*em }

// para es el cambio de posición que le toca a esa letra: la que ya subía o bajaba no encoge otra
// vez, y para volver a su sitio crece hasta el cuerpo del bloque.
func (c *cambioDeEstilo) para(l letraPuesta) *cambioDeEstilo {
	k, base := 0, 0.0
	if l.sube(c.em) {
		k = 1
	}
	if c.copias[k] == nil {
		otro := *c
		otro.posicion, otro.base, otro.hechos = "", &base, nil
		switch {
		case c.posicion == posicionNormal && k == 1:
			otro.tamano = c.em
		case c.posicion != posicionNormal && k == 0:
			otro.escala = encogeIndice
		}
		switch c.posicion {
		case posicionSuper:
			base = emSuperior * c.em
		case posicionSub:
			base = emInferior * c.em
		}
		if otro.ajustados = c.ajustados; otro.ajustados == nil {
			otro.ajustados = map[*estiloDeTexto]float64{}
			c.ajustados = otro.ajustados
		}
		c.copias[k] = &otro
	}
	return c.copias[k]
}

// --- Trazarlas --------------------------------------------------------------------

// trazoDeRaya es una de un renglón, de una letra a otra.
type trazoDeRaya struct {
	rayaDeLetra
	desde, hasta float64
}

// rayasDe son las de un renglón: seguidas mientras las letras llevan la misma.
func rayasDe(r renglonNuevo) []trazoDeRaya {
	var out []trazoDeRaya
	var abiertos []int // los que llegan hasta la letra de antes
	empieza, acaba := trasElTabulador(r.letras), len(r.letras)
	for acaba > empieza && r.letras[acaba-1].esEspacio() {
		acaba--
	}
	x := r.a
	for i, l := range r.letras[:acaba] {
		ancho := l.ancho
		if l.esEspacio() {
			ancho += r.extra
		}
		var siguen []int
		for _, y := range l.rayas {
			if i < empieza {
				break
			}
			k := slices.IndexFunc(abiertos, func(k int) bool {
				de := out[k].rayaDeLetra
				if l.esEspacio() && y.pone == "" { // un hueco no tiene color
					de.pone = ""
				}
				return de == y || y.pone == "" && de == (rayaDeLetra{y.clase, y.baja, y.grosor, l.estilo.color})
			})
			if k >= 0 {
				k = abiertos[k]
			} else {
				if y.pone == "" {
					y.pone = l.estilo.color
				}
				k = len(out)
				out = append(out, trazoDeRaya{rayaDeLetra: y, desde: x})
			}
			out[k].hasta = x + ancho
			siguen = append(siguen, k)
		}
		abiertos = siguen
		x += ancho + l.tras
	}
	return out
}

// dibujo son los operadores que la pintan, llevada con esa matriz del renglón a donde se escribe.
func (y trazoDeRaya) dibujo(b, cx, sy float64, m matriz) (ops string, esquinas [][2]float64) {
	esquinas = esquinasDelRenglon(cx, sy, y.desde, b-y.baja-y.grosor/2, y.hasta, b-y.baja+y.grosor/2)
	var s strings.Builder
	s.WriteString(y.pone + " ")
	for i, p := range esquinas {
		px, py := puntoEn(m, p[0], p[1])
		s.WriteString(numPDFDecimales(px, 6) + " " + numPDFDecimales(py, 6) + []string{" m ", " l "}[min(i, 1)])
	}
	return s.String() + "h f\n", esquinas
}

// corrido es el mismo renglón en otro sitio.
func (r renglonNuevo) corrido(da, db float64) renglonNuevo {
	r.a, r.b = r.a+da, r.b+db
	return r
}

// trazarRayas pinta las de un renglón compuesto detrás del texto en que va ese operador.
func (w *escritorDeTexto) trazarRayas(x *textoMostrado, r renglonNuevo, mover matriz) {
	for _, y := range rayasDe(r) {
		s := w.ranura(x)
		ops, esquinas := y.dibujo(r.b, x.cx, x.sy, mover.por(s.pluma.alSitio))
		s.rayas += ops
		for _, p := range esquinas {
			px, py := puntoEn(mover, p[0], p[1])
			s.enRayas = append(s.enRayas, [2]float64{px, py})
		}
	}
}

// rayasNuevas las deja detrás del ET del texto k, en su mismo estado.
func (n *nivelCambiado) rayasNuevas(k int, r *lecturaDeNivel, s *escrituraDeTexto) error {
	if s.rayas == "" {
		return nil
	}
	if s.x.fin <= k || !r.repetible() {
		return inputError("That text cannot be underlined: its page is damaged.")
	}
	caja := cajaDePuntos(s.enRayas)
	n.pendientes[s.x.fin] = append(n.pendientes[s.x.fin], dibujoNuevo{
		dibujo: "/Artifact BMC\nq " + s.rayas + "Q\nEMC", aparte: true, mover: identidad, libre: &caja, estado: r.corteLibre(),
	})
	return nil
}
