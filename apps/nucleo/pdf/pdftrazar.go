// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

/*
TEXTO A TRAZADOS. Las letras pasan a ser dibujos: se ven igual sin su fuente, que es lo que pide
una imprenta que no la tiene, y ya no se pueden escribir, buscar ni copiar.

Los contornos son los que pinta el lector, puestos donde los pone él, en el espacio de la página:
así el grosor de una letra perfilada y el motivo de una rellena siguen siendo los suyos. Dentro de
un objeto de texto no se puede dibujar, así que el que lleva algo que cambia se deshace entero: lo
que sigue siendo texto se queda cada uno en el suyo, y lo que dice cómo se escribe, que vale para
lo que viene detrás, donde estaba.

Lo que no se puede trazar se queda como texto y se cuenta: las letras que ya son dibujos (tipo 3),
las de una fuente sin incrustar que Sytue no tiene, y las que además recortan lo que se pinta
detrás de ellas.
*/

// ErrNadaQueTrazar: en lo elegido no hay ninguna letra que se pueda pasar a trazados.
var ErrNadaQueTrazar = &OperationFailure{Status: 422, Code: "pdf_text_no_shapes", Message: "None of that text can be turned into shapes."}

// trazador pasa a trazados lo que se elige de una página.
type trazador struct {
	doc      *PDFDoc
	p        PDFPagina
	muestras *muestrasDePagina
	elegidos map[sitioDeOperador][]trozoPorTrazar
	cambios  cambiosDeNivel
	siguen   map[pdfName]bool // las fuentes con las que se sigue escribiendo
	fuera    map[pdfName]bool // y las que ya no usa nadie
	quedan   int              // las letras elegidas que no se han podido trazar

	e       *ejecucion
	letra   *letraDeSVG
	fuentes map[*fuentePDF]*fuentePDF
	formas  map[claveGlifoSVG]formaDeLetra
}

type formaDeLetra struct {
	segs []segmentoT1
	hay  bool
}

// trazarTexto pasa a trazados esos bloques de una página, y dice cuántas letras se han quedado como
// texto.
func trazarTexto(doc *PDFDoc, pagina int, p PDFPagina, bloques []*bloqueDeTexto, muestras *muestrasDePagina) ([]byte, int, error) {
	t := &trazador{
		doc: doc, p: p, muestras: muestras, elegidos: map[sitioDeOperador][]trozoPorTrazar{}, cambios: cambiosDeNivel{},
		siguen: map[pdfName]bool{}, fuera: map[pdfName]bool{},
		e:     (&lienzo{d: doc, fuentes: map[string]*fuentePDF{}}).nuevaEjecucion(nil, estadoInicial(identidad)),
		letra: nuevaLetraDeSVG(""), fuentes: map[*fuentePDF]*fuentePDF{}, formas: map[claveGlifoSVG]formaDeLetra{},
	}
	for _, b := range bloques {
		for _, r := range b.renglones {
			t.renglon(r)
		}
	}
	t.trazar()
	if len(t.cambios) == 0 {
		return nil, 0, ErrNadaQueTrazar
	}
	ed := &editorDeContenido{doc: doc, e: NuevoEnsambladorPDF(), copias: map[string]int{}, sinFuentes: t.fuera}
	out, err := ed.documento(map[int]cambiosDeNivel{pagina: t.cambios})
	return out, t.quedan, err
}

// sitioDeOperador es un operador de un nivel.
type sitioDeOperador struct {
	n *nivelDeContenido
	k int
}

// trozoPorTrazar es un operador elegido, o una de sus celdas, con lo que dice.
type trozoPorTrazar struct {
	x     *textoMostrado
	texto string
}

// renglon elige los operadores de uno. Lo que dice cada uno lleva el espacio que lo separa del
// siguiente, que al pasar a dibujo ya no se vería.
func (t *trazador) renglon(r *renglonDeTexto) {
	for i, x := range r.ops {
		dice := textoDeLetras(x.letras)
		switch {
		case i == len(r.ops)-1 && r.sigue != saltoGuion:
			dice += " "
		case i < len(r.ops)-1:
			y := r.ops[i+1]
			if y.a-x.hasta > emEspacioFragmento*x.letras[0].estilo.emDeAncho() && hayEspacioEntre(dice, textoDeLetras(y.letras)) {
				dice += " "
			}
		}
		t.elegir(x, dice)
	}
	for _, x := range r.repintados {
		t.elegir(x, "")
	}
}

func (t *trazador) elegir(x *textoMostrado, dice string) {
	s := sitioDeOperador{x.nivel, x.k}
	t.elegidos[s] = append(t.elegidos[s], trozoPorTrazar{x, dice})
}

// trazar deshace cada objeto de texto que lleva algo elegido.
func (t *trazador) trazar() {
	porNivel := map[*nivelDeContenido][]muestraDeTexto{}
	var niveles []*nivelDeContenido
	for _, m := range t.muestras.lista {
		if porNivel[m.n] == nil {
			niveles = append(niveles, m.n)
		}
		porNivel[m.n] = append(porNivel[m.n], m)
	}
	for _, n := range niveles {
		for ms := porNivel[n]; len(ms) > 0; {
			bt, et := n.objetoDeTexto(ms[0].k)
			i := 1
			for i < len(ms) && ms[i].k < et {
				i++
			}
			if bt < 0 || !t.objeto(ms[:i], bt, et) {
				t.sigue(ms[:i])
			}
			ms = ms[i:]
		}
	}
	if len(t.cambios) == 0 || t.siguen[""] || t.muestras.sinLeer || t.prestaSusFuentes() {
		return
	}
	for _, n := range niveles {
		t.sinSusFuentes(n, porNivel[n])
	}
}

// sigue apunta que esos operadores se quedan como estaban.
func (t *trazador) sigue(ms []muestraDeTexto) {
	for _, m := range ms {
		t.siguen[m.nombre] = true
		for _, z := range t.elegidos[sitioDeOperador{m.n, m.k}] {
			t.quedan += letrasVisibles(z.x.letras)
		}
	}
}

// objetoDeTexto dice entre qué BT y qué ET está un operador; menos uno si le falta alguno.
func (n *nivelDeContenido) objetoDeTexto(k int) (bt, et int) {
	for bt = k; bt >= 0 && n.ops[bt].op != "BT"; bt-- {
		if n.ops[bt].op == "ET" {
			return -1, len(n.ops)
		}
	}
	for et = k; et < len(n.ops) && n.ops[et].op != "ET"; et++ {
		if n.ops[et].op == "BT" {
			return -1, et
		}
	}
	if et == len(n.ops) {
		return -1, et
	}
	return bt, et
}

func letrasVisibles(ls []letraPuesta) (n int) {
	for _, l := range ls {
		if !l.esEspacio() {
			n += max(1, utf8.RuneCountInString(l.texto))
		}
	}
	return n
}

// objeto deshace un objeto de texto. false si se queda como estaba.
func (t *trazador) objeto(ms []muestraDeTexto, bt, et int) bool {
	n := ms[0].n
	leidas := 0
	for _, o := range n.ops[bt:et] {
		if muestraTexto[o.op] {
			leidas++
		}
	}
	// Uno que recorta lo hace con todas sus letras a la vez: no se puede deshacer.
	if leidas != len(ms) || slices.ContainsFunc(ms, func(m muestraDeTexto) bool { return m.st.modoRender >= 4 }) {
		return false
	}
	piezas := map[int]operadorTrazado{}
	alguna, escribe, quedan := false, false, t.quedan
	for _, m := range ms {
		z := t.operador(m)
		piezas[m.k] = z
		alguna = alguna || z.dibujo != ""
		escribe = escribe || z.queda && !z.blanco
	}
	if !alguna {
		t.quedan = quedan
		return false
	}
	escribe = escribe || !t.sinLetras(ms, piezas)
	camino := slices.Clone(ms[0].camino)
	for k := bt; k <= et; k++ {
		camino[len(camino)-1] = k
		switch op := n.ops[k].op; {
		case op == "BT", op == "ET", op == "Td", op == "Tm", op == "T*":
			t.cambios.en(camino).quitar = true
		case op == "TD":
			t.cambios.en(camino).enLugar = interlineadoDeTD(n.operandosDe(n.ops[k]))
		case muestraTexto[op]:
			z := piezas[k]
			texto := z.antes + z.dibujo
			if z.queda && escribe {
				texto += z.escrito
			}
			t.cambios.en(camino).enLugar = texto
			t.cambios.en(camino).quitar = texto == ""
		}
	}
	for _, m := range ms {
		if z := piezas[m.k]; z.queda && escribe {
			t.siguen[m.nombre] = true
		}
	}
	return true
}

// sinLetras dibuja lo que queda de un objeto en el que ya no queda ninguna letra. Los espacios se
// van con ellas, pero un signo que no avanza, como los del bengalí, tampoco dice nada, y se ve.
// false si alguno no se puede, y entonces se quedan todos.
func (t *trazador) sinLetras(ms []muestraDeTexto, piezas map[int]operadorTrazado) bool {
	dibujos := map[int]string{}
	for _, m := range ms {
		if z := piezas[m.k]; z.queda && m.st.modoRender != 3 {
			dibujo, ok := t.dibujar(m, z.f, z.glifos, z.resto)
			if !ok {
				return false
			}
			dibujos[m.k] = dibujo
		}
	}
	for k, dibujo := range dibujos {
		z := piezas[k]
		z.dibujo += dibujo
		piezas[k] = z
	}
	return true
}

// interlineadoDeTD es lo que deja puesto un TD para los renglones de después.
func interlineadoDeTD(operandos []pdfObj) string {
	if len(operandos) == 0 {
		return " "
	}
	return numPDFDecimales(-comoReal(operandos[len(operandos)-1]), 5) + " TL"
}

// operadorTrazado es en lo que queda un operador de texto fuera de su objeto.
type operadorTrazado struct {
	antes, dibujo, escrito string
	// queda dice que algo suyo sigue siendo texto, y blanco, que no dice nada: resto son esos.
	queda, blanco bool
	f             *fuentePDF
	glifos        []glifo
	resto         []glifoColocado
}

// operador traza lo elegido de uno y escribe lo demás en un objeto de texto para él solo.
func (t *trazador) operador(m muestraDeTexto) (z operadorTrazado) {
	op, operandos := m.n.ops[m.k].op, m.n.operandosDe(m.n.ops[m.k])
	if op == `"` {
		z.antes = numPDFDecimales(m.st.espPal, 5) + " Tw " + numPDFDecimales(m.st.espCar, 5) + " Tc\n"
	}
	elegidos := t.elegidos[sitioDeOperador{m.n, m.k}]
	f := m.st.fuente
	if f == nil {
		f = fuenteDeReserva()
	}
	glifos, pasos, prefijo := t.e.glifosDelOperador(f, operandos, op)
	z.queda, z.blanco = true, !slices.ContainsFunc(glifos, func(g glifo) bool { return strings.TrimSpace(g.texto) != "" })
	todo := string(m.n.contenido[m.n.ops[m.k].ini:m.n.ops[m.k].fin])
	if op != "Tj" && op != "TJ" {
		todo = string(serializarObjetoPDF(ultimaCadena(operandos))) + " Tj"
	}
	z.escrito = "BT " + matrizTm(m.antes) + todo + " ET"
	c := t.colocar(m, f, glifos, pasos, prefijo)
	z.f, z.glifos, z.resto = f, glifos, c
	if len(elegidos) == 0 {
		return z
	}
	entero := elegidos[0].x.entero
	if len(elegidos) < max(1, len(entero.partes)) {
		for i := range c {
			c[i].elegida = slices.ContainsFunc(elegidos, func(z trozoPorTrazar) bool { return z.x.lleva(c[i].en) })
		}
	}
	dibujo, ok := t.dibujar(m, f, glifos, c)
	if !ok {
		for _, x := range elegidos {
			t.quedan += letrasVisibles(x.x.letras)
		}
		return z
	}
	z.dibujo = t.conSuTexto(m, elegidos, dibujo)
	z.escrito = "BT " + matrizTm(m.antes) + escritoSin(f, glifos, pasos, prefijo, m.st.tamano, c) + " ET"
	z.queda, z.blanco = false, true
	for i := range c {
		if c[i].elegida = !c[i].elegida; c[i].elegida {
			z.queda = true
			z.blanco = z.blanco && strings.TrimSpace(glifos[i].texto) == ""
		}
	}
	return z
}

// glifoColocado es dónde va uno de los de un operador, en el espacio de texto sin estrechar: en,
// cuánto detrás del primero, y x e y, su origen.
type glifoColocado struct {
	en, avance, x, y float64
	elegida          bool
}

func (t *trazador) colocar(m muestraDeTexto, f *fuentePDF, glifos []glifo, pasos []pasoTJ, prefijo float64) []glifoColocado {
	t.e.estado = m.st
	tam := m.st.tamano
	out := make([]glifoColocado, len(glifos))
	d := -prefijo / 1000 * tam
	d0 := d
	for i, g := range glifos {
		c := glifoColocado{en: d - d0, x: d, elegida: true}
		if f.vertical {
			c.x, c.y = -g.vx/1000*tam, d-g.vy/1000*tam
		}
		c.avance = t.e.avanceDeGlifo(f, g) - pasos[i].tras/1000*tam
		d += c.avance
		out[i] = c
	}
	return out
}

// lleva dice si una de las celdas de un operador empieza antes de ese punto y acaba después.
func (x *textoMostrado) lleva(en float64) bool {
	m := x.antes.por(x.st.ctm)
	a := x.entero.a + en*x.st.escalaH*math.Copysign(math.Hypot(m[0], m[1]), x.st.tamano)
	return a > x.a-1e-6 && a < x.hasta-1e-6
}

// escritoSin es el TJ con los glifos que siguen siendo texto, y en el sitio de los demás, un hueco.
func escritoSin(f *fuentePDF, glifos []glifo, pasos []pasoTJ, prefijo, tam float64, c []glifoColocado) string {
	out := pdfArray{}
	corre := prefijo
	poner := func() {
		if math.Abs(corre) > 1e-3 {
			out = append(out, math.Round(corre*1000)/1000)
		}
		corre = 0
	}
	for i, g := range glifos {
		if c[i].elegida {
			corre -= c[i].avance * 1000 / tam
			continue
		}
		poner()
		out = append(out, f.anexarCodigo(nil, g.bruto))
		corre += pasos[i].tras
	}
	return string(serializarObjetoPDF(out)) + " TJ"
}

// dibujar traza los glifos elegidos. false si alguno no se puede.
func (t *trazador) dibujar(m muestraDeTexto, f *fuentePDF, glifos []glifo, c []glifoColocado) (string, bool) {
	f = t.fuente(f)
	tam := m.st.tamano
	base := matriz{m.st.escalaH, 0, 0, 1, 0, m.st.subida}.por(m.antes)
	w := escritorDeTrazados{decimales: decimalesPara(m.st.ctm), pinta: [...]string{"f", "S", "B"}[m.st.modoRender], cierra: m.st.modoRender > 0}
	// Todas en un dibujo: así una que pisa a otra no se suma si es transparente. Solo las que se
	// rellenan y se perfilan van de una en una, que el perfil de la anterior queda debajo.
	junto := m.st.modoRender != 2 || m.st.alfaRelleno < 1 || m.st.alfaTrazo < 1
	for i, g := range glifos {
		if !c[i].elegida {
			continue
		}
		forma := t.forma(f, g)
		if !forma.hay {
			return "", false
		}
		w.glifo(sinEncajar(forma.segs), matriz{tam, 0, 0, tam, c[i].x, c[i].y}.por(base))
		if !junto {
			w.pintar()
		}
	}
	w.pintar()
	return w.b.String(), true
}

// fuente es la misma con su programa, que para leer el texto no hizo falta, y sin las del sistema:
// con esas se pinta, no se reparten.
func (t *trazador) fuente(f *fuentePDF) *fuentePDF {
	if t.fuentes[f] == nil {
		t.fuentes[f] = f
		if f.origen != nil {
			t.fuentes[f] = t.e.l.construir(f.origen)
			t.fuentes[f].sinSistema = true
		}
	}
	return t.fuentes[f]
}

func (t *trazador) forma(f *fuentePDF, g glifo) formaDeLetra {
	clave := claveGlifoSVG{f: f, codigo: g.codigo, texto: g.texto}
	v, ya := t.formas[clave]
	if !ya && f.type3 == nil {
		t.letra.r.deSistema = false
		v.segs = t.letra.contorno(t.e, f, g)
		v.hay = len(v.segs) > 0 && !t.letra.r.deSistema || !f.faltaLetra(g)
	}
	if !ya {
		t.formas[clave] = v
	}
	return v
}

// decimalesPara son los que hacen falta en un espacio para no apartarse ni media milésima de
// punto en la página.
func decimalesPara(ctm matriz) int {
	return int(min(9, max(0, math.Ceil(math.Log10(math.Sqrt(math.Abs(ctm[0]*ctm[3]-ctm[1]*ctm[2])))+3))))
}

// escritorDeTrazados escribe contornos como operadores de una página.
type escritorDeTrazados struct {
	b         strings.Builder
	decimales int
	pinta     string
	cierra    bool // el contorno se perfila: hay que unir su principio y su fin
	abierto   bool
}

// sinEncajar le pone un punto más a la letra que es un cuadrilátero, como un punto o una raya. Un
// rectángulo suelto se encaja en los píxeles al pintarlo, y una letra no: se vería otra.
func sinEncajar(segs []segmentoT1) []segmentoT1 {
	if len(segs) != 4 && len(segs) != 5 || slices.ContainsFunc(segs[1:], func(s segmentoT1) bool { return s.op != 'l' }) {
		return segs
	}
	a, b := segs[0].p[0], segs[1].p[0]
	medio := segmentoT1{op: 'l', p: [3]puntoT1{{x: (a.x + b.x) / 2, y: (a.y + b.y) / 2}}}
	return slices.Insert(slices.Clone(segs), 1, medio)
}

func (w *escritorDeTrazados) glifo(segs []segmentoT1, m matriz) {
	for i, s := range segs {
		puntos := 1
		switch {
		case s.op == 'c':
			puntos = 3
		case s.op == 'm' && i > 0:
			w.cerrar()
		}
		for _, p := range s.p[:puntos] {
			x, y := puntoEn(m, p.x, p.y)
			w.b.WriteString(numPDFDecimales(x, w.decimales) + " " + numPDFDecimales(y, w.decimales) + " ")
		}
		w.b.WriteByte(s.op)
		w.b.WriteByte('\n')
	}
	if len(segs) > 0 {
		w.cerrar()
		w.abierto = true
	}
}

func (w *escritorDeTrazados) cerrar() {
	if w.cierra {
		w.b.WriteString("h\n")
	}
}

func (w *escritorDeTrazados) pintar() {
	if w.abierto {
		w.b.WriteString(w.pinta + "\n")
	}
	w.abierto = false
}

// conSuTexto guarda lo que dicen unas letras de un documento etiquetado, para que quien lo lee en
// voz alta no se quede sin ellas. En los demás no: ahí un dibujo no dice nada.
func (t *trazador) conSuTexto(m muestraDeTexto, elegidos []trozoPorTrazar, dibujo string) string {
	etiquetado := false
	for _, k := range elegidos[0].x.marcas {
		if o := m.n.ops[k]; o.op == "BDC" {
			_, props := t.doc.propiedadesDeMarca(m.n.recursos, o.operandos)
			if props["ActualText"] != nil {
				return dibujo
			}
			etiquetado = etiquetado || props["MCID"] != nil
		}
	}
	texto := ""
	for _, z := range elegidos {
		texto += z.texto
	}
	if !etiquetado || dibujo == "" || strings.TrimSpace(texto) == "" {
		return dibujo
	}
	return marcaEnLinea("Span", pdfDict{"ActualText": cadenaUTF16(ordenLogico(texto))}) + dibujo + "EMC\n"
}

// prestaSusFuentes: alguna anotación de la página escribe con una fuente que no trae, y la toma de
// los recursos de la página.
func (t *trazador) prestaSusFuentes() bool {
	anots, _ := t.doc.resolver(t.p.dict["Annots"]).(pdfArray)
	return slices.ContainsFunc(anots, func(v pdfObj) bool {
		ad, _ := t.doc.resolver(v).(pdfDict)
		st := t.e.l.aparienciaNormal(ad)
		if st == nil {
			return false
		}
		rec, _ := t.doc.resolver(st.Dict["Resources"]).(pdfDict)
		return rec["Font"] == nil
	})
}

// sinSusFuentes quita de un nivel que cambia las fuentes con las que ya no se escribe nada en la
// página, y los operadores que las ponían.
func (t *trazador) sinSusFuentes(n *nivelDeContenido, ms []muestraDeTexto) {
	camino := slices.Clone(ms[0].camino)
	ult := len(camino) - 1
	if !t.cambios.toca(camino[:ult]) {
		return
	}
	for _, m := range ms {
		if !t.siguen[m.nombre] {
			t.fuera[m.nombre] = true
		}
	}
	if ult > 0 {
		t.cambios.en(camino[:ult]).sinFuentes = t.fuera
	}
	for k, o := range n.ops {
		if camino[ult] = k; o.op == "Tf" && len(o.operandos) >= 2 && t.fuera[o.nombre(len(o.operandos)-2)] {
			t.cambios.en(camino).quitar = true
		}
	}
}

// toca dice si algo del nivel que dibuja ese camino cambia.
func (cs cambiosDeNivel) toca(camino []int) bool {
	for _, k := range camino {
		if cs[k] == nil || cs[k].dentro == nil {
			return false
		}
		cs = cs[k].dentro
	}
	return len(cs) > 0
}
