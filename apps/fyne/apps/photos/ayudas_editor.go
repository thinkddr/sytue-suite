// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # Las ayudas de la foto que se edita, y el imán
//
// Lo que `useAyudas.ts`: las herramientas dicen por dónde va el puntero, y siguen por donde se les diga
// aquí. Las cuentas son las de `nucleo/photos/ayudas`, en píxeles de la foto de verdad.

// Lo que se abre en el panel, en lugar de sus pestañas.
const (
	panelDeAyudas    = "ayudas"
	panelDelIman     = "iman"
	panelDeHistorial = "historial"
)

// ayudando es cómo se está usando todo eso.
type ayudando struct {
	vistaDeAyudas
	panel  string
	pegado pegado
	// recientes son las últimas capas que se han tocado, de la más nueva a la más vieja; antes, las que
	// había, y tocada, la última que se eligió.
	recientes []int
	antes     []model.Paso
	tocada    int
	medir     midiendo // medir_editor.go
}

// pegado es lo que se enseña mientras algo está pegado: por dónde, y a qué se podría pegar.
type pegado struct {
	senyales   []ayudas.Senyal
	candidatas []ayudas.Objeto
}

func nuevasAyudas(a *App) ayudando {
	guardado := ""
	if a != nil {
		guardado = a.leerPersonal(claveAyudas)
	}
	return ayudando{vistaDeAyudas: leerAyudas(guardado), tocada: -1, medir: nuevaMedida()}
}

// conPrefs cambia lo que se tiene a la vista, lo guarda y repinta.
func (t *taller) conPrefs(como func(p *vistaDeAyudas)) {
	como(&t.ayuda.vistaDeAyudas)
	if t.a != nil {
		t.a.ponerJSON(claveAyudas, t.ayuda.vistaDeAyudas)
		t.a.pintarEditor()
	}
}

func (t *taller) alternarAyuda(cual string) {
	if t.editor() != nil && !t.deFrente() {
		t.conPrefs(func(p *vistaDeAyudas) { p.Ver[cual] = !p.Ver[cual] })
	}
}

func (t *taller) alternarIman() {
	if t.editor() != nil {
		t.conPrefs(func(p *vistaDeAyudas) { p.Iman.Si = !p.Iman.Si })
	}
}

// deFrente dice si se edita una vista de la foto: las ayudas son de la foto, y ahí solo queda el imán.
func (t *taller) deFrente() bool { return t.a != nil && t.a.ed != nil && t.a.ed.deFrente != nil }

func (t *taller) seVe(cual string) bool { return t.ayuda.Ver[cual] && !t.deFrente() }

// alternarHistorial lo abre en el panel, o lo cierra.
func (t *taller) alternarHistorial() {
	if t.ayuda.panel == panelDeHistorial {
		t.abrirPanel("")
	} else {
		t.abrirPanel(panelDeHistorial)
	}
}

// ponerPanel es el panel nuevo de cada vez que se repinta: enseñando lo mismo, desplazado como estaba.
func (t *taller) ponerPanel(p *container.Scroll, cual pestana) {
	esto := t.ayuda.panel
	if esto == "" {
		esto = strconv.Itoa(int(cual))
	}
	if t.panel != nil && t.panelDe == esto {
		p.Offset = t.panel.Offset
	}
	t.panel, t.panelDe = p, esto
}

// abrirPanel enseña sus mandos en el panel, o los cierra.
func (t *taller) abrirPanel(cual string) {
	if t.editor() != nil && (cual != panelDeAyudas || !t.deFrente()) {
		t.ayuda.panel = cual
		t.a.pintarEditor()
	}
}

// ---- Las de la foto ----

// lasAyudas son las que lleva, para mirarlas.
func (t *taller) lasAyudas() model.Ayudas {
	if t.a == nil || t.a.ed == nil || t.a.ed.receta.Ayudas == nil {
		return model.Ayudas{}
	}
	return *t.a.ed.receta.Ayudas
}

// conAyudas las cambia. Los cambios seguidos con la misma clave se deshacen juntos.
func (t *taller) conAyudas(clave string, como func(a *model.Ayudas)) {
	e := t.editor()
	if e == nil {
		return
	}
	a := t.lasAyudas()
	nuevas := a.Clonar()
	como(nuevas)
	if !nuevas.Hay() {
		nuevas = nil
	}
	r := e.receta
	r.Ayudas = nuevas
	if clave != "" {
		clave = "ayudas:" + clave
	}
	t.a.ponerHistorial(e.editar(r, clave))
}

func (t *taller) conParamsDeAyudas(clave string, params map[string]float64) {
	t.conAyudas(clave, func(a *model.Ayudas) {
		if a.Params == nil {
			a.Params = map[string]float64{}
		}
		for k, v := range params {
			a.Params[k] = v
		}
	})
}

// sinCeros es lo mismo con los que, si son cero, no hace falta llevar.
func (t *taller) sinCeros(clave string, params map[string]float64) {
	t.conAyudas(clave, func(a *model.Ayudas) {
		for k, v := range params {
			switch {
			case v == 0:
				delete(a.Params, k)
			case a.Params == nil:
				a.Params = map[string]float64{k: v}
			default:
				a.Params[k] = v
			}
		}
	})
}

// ---- En qué se mide ----

// enQue es en qué se miden las cosas de esta foto.
func (t *taller) enQue() enQueMide {
	e := t.a.ed
	return enQueMide{unidad: t.ayuda.Unidad, q: t.lasAyudas().Params, hoja: e.mide(), ppp: e.ppp()}
}

// escala son los puntos de la pantalla que ocupa un píxel de la foto.
func (t *taller) escala() float64 {
	if k := float64(t.a.ed.lienzo.tamPx.Width) / float64(t.a.ed.mide().X); k > 0 {
		return k
	}
	return 1
}

// enPx es un punto del marco en píxeles de la foto, y enPartes, al revés.
func (m enQueMide) enPx(p punto) ayudas.Punto {
	return ayudas.Punto{p[0] * float64(m.hoja.X), p[1] * float64(m.hoja.Y)}
}

func (m enQueMide) enPartes(p ayudas.Punto) punto {
	return punto{preciso(p[0] / float64(m.hoja.X)), preciso(p[1] / float64(m.hoja.Y))}
}

// preciso deja seis decimales: con cuatro, lo que se pega a una guía no se queda en ella.
func preciso(v float64) float64 { return caja.Redondeado(v) }

// ---- Las capas, como objetos ----

// objeto es la forma de una capa, o falso si no ocupa un sitio suyo o no se sabe lo que mide.
func (t *taller) objeto(p model.Paso) (ayudas.Objeto, bool) {
	hoja := t.enQue().enHoja()
	return ayudas.DeCapa(p, hoja, func(x model.Paso) (float64, float64, bool) {
		if x.Tipo == model.PasoTexto {
			w, h := render.MedidaDelTexto(x, hoja.H)
			return w, h, true
		}
		m, hay := t.a.ed.otras.medida(x)
		return m[0], m[1], hay
	})
}

func pasosDe(capas []arbol.Suelta) []model.Paso {
	pasos := make([]model.Paso, len(capas))
	for i, c := range capas {
		pasos[i] = c.Paso
	}
	return pasos
}

// seguirLasTocadas mira si se ha elegido otra capa, y dónde han quedado las de antes si se ha puesto o
// quitado alguna.
func (t *taller) seguirLasTocadas(e *estadoEditor) {
	y, ahora := &t.ayuda, pasosDe(capasDe(e.receta))
	if len(y.recientes) > 0 && len(ahora) != len(y.antes) {
		y.recientes = ayudas.Siguen(y.recientes, y.antes, ahora, func(a, b model.Paso) bool { return reflect.DeepEqual(a, b) })
	}
	y.antes = ahora
	if n := e.capaElegida; n != y.tocada {
		if y.tocada = n; n >= 0 {
			y.recientes = append([]int{n}, slices.DeleteFunc(slices.Clone(y.recientes), func(x int) bool { return x == n })...)
		}
	}
}

// ---- A qué se pega lo que se mueve ----

// comoVa es cómo se lleva un punto, además de por donde vaya el puntero.
type comoVa struct {
	// movidas son las capas que se mueven con él: a esas no se pega.
	movidas []int
	// ejes son en los que cuenta; nil, en los dos.
	ejes *[2]bool
	// recta es de dónde sale la recta por la que tiene que ir.
	recta *punto
	// tallas es, al estirar algo, lo que no se mueve y hacia dónde crece.
	tallas *talla
	// sinGuias es que es una guía, y a las otras no se pega; sinCero, que es el cero de las reglas, y la
	// cuadrícula que sale de él va con él.
	sinGuias, sinCero bool
	// sinCogido es que es la selección: a sí misma no se pega.
	sinCogido bool
}

type talla struct {
	fijo  punto
	hacia [2]int
}

// loCogido es la caja de lo que hay seleccionado.
func (t *taller) loCogido(hoja ayudas.Hoja) *ayudas.Caja {
	if t.sel.coge.coge == nil || t.a.ed.seleccionada() == nil {
		return nil
	}
	p, hay := caja.PiezaDe(t.sel.coge.coge, hoja.W, hoja.H)
	if !hay {
		return nil
	}
	return &ayudas.Caja{p.CX - p.W/2, p.CY - p.H/2, p.CX + p.W/2, p.CY + p.H/2}
}

// alrededor es todo a lo que se puede pegar algo, y a cuántos píxeles se nota. Lo que no se ve no cuenta.
func (t *taller) alrededor(como comoVa) (objetos []ayudas.Objeto, alcance float64, dianas ayudas.Dianas) {
	y, m, escala := &t.ayuda, t.enQue(), t.escala()
	iman := y.Iman
	if iman.Si {
		capas := capasDe(t.a.ed.receta)
		ramas := make([]ayudas.Rama, len(capas))
		for i, ruta := range caminos(capas) {
			ramas[i] = ayudas.Rama{Ruta: ruta, Oculta: capas[i].Paso.Oculto, SinIman: capas[i].Paso.SinIman}
		}
		for _, i := range iman.Elegir(ramas, como.movidas, y.recientes) {
			if o, hay := t.objeto(capas[i].Paso); hay {
				objetos = append(objetos, o)
			}
		}
	}
	seVen := model.Ayudas{Params: m.q}
	if a := t.lasAyudas(); t.seVe(verGuias) && !como.sinGuias {
		seVen.Verticales, seVen.Horizontales = a.Verticales, a.Horizontales
	}
	if !t.seVe(verColumnas) {
		seVen.Params = conSin(m.q, "columnas", "filas")
	}
	iman.Margenes = iman.Margenes && t.seVe(verMargenes)
	var familias []ayudas.Familia
	if t.seVe(verCuadricula) && (!como.sinCero || m.q["rejilla"] != model.RejillaAutomatica) {
		familias = m.familias(escala)
	}
	hoja := m.enHoja()
	var cogido *ayudas.Caja
	if !como.sinCogido {
		cogido = t.loCogido(hoja)
	}
	return objetos, float64(iman.Alcance) / escala, iman.Reunir(&seVen, hoja, objetos, cogido, familias)
}

func conSin(q map[string]float64, claves ...string) map[string]float64 {
	sale := make(map[string]float64, len(q))
	for k, v := range q {
		if !slices.Contains(claves, k) {
			sale[k] = v
		}
	}
	return sale
}

func (t *taller) ensenyar(senyales []ayudas.Senyal, objetos []ayudas.Objeto) {
	t.ayuda.pegado = pegado{senyales: senyales}
	if t.ayuda.Iman.Ensenyar {
		t.ayuda.pegado.candidatas = objetos
	}
}

// despegar deja de enseñar a qué se estaba pegando algo.
func (t *taller) despegar() { t.ayuda.pegado = pegado{} }

// punto es por dónde va uno que se lleva, en partes del marco. Con Alt, por donde vaya el puntero.
func (t *taller) punto(p punto, como comoVa) punto {
	if altPulsada() {
		t.despegar()
		return p
	}
	return t.pegarPunto(p, como)
}

func (t *taller) pegarPunto(p punto, como comoVa) punto {
	objetos, alcance, dianas := t.alrededor(como)
	m := t.enQue()
	px := m.enPx(p)
	if como.tallas != nil {
		dianas = dianas.ConTallas(m.enPx(como.tallas.fijo), como.tallas.hacia)
	}
	var va ayudas.Pegada
	if como.recta != nil {
		va = dianas.PegarEnRecta(m.enPx(*como.recta), px, alcance)
	} else {
		ejes := [2]bool{true, true}
		if como.ejes != nil {
			ejes = *como.ejes
		}
		va = dianas.Pegar(ayudas.PiezaDePunto(px, ejes), alcance)
		va.D = t.ayuda.Iman.Cuadrar(px, va.D)
	}
	t.ensenyar(va.Senyales, objetos)
	return m.enPartes(ayudas.Punto{px[0] + va.D[0], px[1] + va.D[1]})
}

// entero es cuánto se mueve algo que se lleva entero, en partes del marco.
func (t *taller) entero(o ayudas.Objeto, d punto, como comoVa) punto {
	if altPulsada() {
		t.despegar()
		return d
	}
	objetos, alcance, dianas := t.alrededor(como)
	m := t.enQue()
	va := m.enPx(d)
	claves := make([]ayudas.Punto, len(o.Claves))
	for i, c := range o.Claves {
		claves[i] = ayudas.Punto{c[0] + va[0], c[1] + va[1]}
	}
	hecha := dianas.Pegar(ayudas.PiezaEntera(o.Caja.Movida(va), claves), alcance)
	t.ensenyar(hecha.Senyales, objetos)
	return m.enPartes(t.ayuda.Iman.Cuadrar(ayudas.Punto{o.Caja[0], o.Caja[1]}, ayudas.Punto{va[0] + hecha.D[0], va[1] + hecha.D[1]}))
}

// ---- Lo que arrastra cada herramienta ----

// alPintar es por dónde pasa un trazo, que solo se pega si se ha pedido.
func (t *taller) alPintar(p punto) punto {
	if t.ayuda.Iman.Trazos {
		return t.punto(p, comoVa{})
	}
	return p
}

// laElegida es la capa que se mueve: a sí misma no se pega.
func (t *taller) laElegida() []int {
	if n := t.a.ed.capaElegida; n >= 0 {
		return []int{n}
	}
	return nil
}

// porDondeVa es por dónde va lo que se lleva con esa asa, según por dónde vaya el puntero; nil, si no se
// pega a nada.
func (t *taller) porDondeVa(asa asaDeCapa, entera bool, desde punto) func(punto) punto {
	movidas, sinCogido := t.laElegida(), false
	if asa.llevar != nil {
		movidas, sinCogido = nil, true
	}
	if asa.suelta {
		return nil
	}
	if entera || len(asa.claves) > 0 {
		forma, hay := t.conClaves(asa.claves), true
		if entera {
			forma, hay = t.formaDe(*t.a.ed.elegida())
		} else {
			desde = asa.en
		}
		if !hay {
			return nil
		}
		return func(p punto) punto {
			d := t.entero(forma, punto{p[0] - desde[0], p[1] - desde[1]}, comoVa{movidas: movidas, sinCogido: sinCogido})
			return punto{desde[0] + d[0], desde[1] + d[1]}
		}
	}
	return func(p punto) punto {
		var como comoVa
		if asa.pega != nil {
			p, como = asa.pega(p)
		}
		como.movidas, como.sinCogido = movidas, sinCogido
		return t.punto(p, como)
	}
}

// formaDe es por dónde se pega una capa que se lleva entera. La de una copia es la de lo que se ve de
// ella: sus ocho asas y el centro.
func (t *taller) formaDe(capa api.PasoReceta) (ayudas.Objeto, bool) {
	if capa.Tipo != model.PasoCopia {
		return t.objeto(capa)
	}
	z, hay := t.piezaDe(capa)
	if !hay {
		return ayudas.Objeto{}, false
	}
	w, h := t.a.ed.medidas()
	asas, _ := asasDeCopia(capa, t.a.ed.encuadre(), w, h, z)
	return t.conClaves(asas[len(caja.Asas)].claves), true
}

// conClaves es la forma de algo que tiene ahí sus esquinas, sus lados y su centro.
func (t *taller) conClaves(claves []punto) (o ayudas.Objeto) {
	m := t.enQue()
	for _, en := range claves {
		o.Claves = append(o.Claves, m.enPx(en))
	}
	if len(claves) > 0 {
		o.Caja = ayudas.Rodea(o.Claves)
	}
	return o
}

// porSuRecta es de un asa que solo puede ir por la recta que la une con la de enfrente: la de un lado, y
// la de una esquina que guarda la proporción.
func porSuRecta(ancho, alto float64, suya, enfrente punto) func(punto) (punto, comoVa) {
	return func(p punto) (punto, comoVa) {
		dx, dy := (suya[0]-enfrente[0])*ancho, (suya[1]-enfrente[1])*alto
		largo := dx*dx + dy*dy
		if largo == 0 {
			return p, comoVa{}
		}
		k := ((p[0]-enfrente[0])*ancho*dx + (p[1]-enfrente[1])*alto*dy) / largo
		return punto{enfrente[0] + k*dx/ancho, enfrente[1] + k*dy/alto}, comoVa{recta: &enfrente}
	}
}

// conTallas es de una que cambia lo que mide algo: también se pega a lo que miden las demás.
func conTallas(fijo punto, hacia [2]int) func(punto) (punto, comoVa) {
	return func(p punto) (punto, comoVa) { return p, comoVa{tallas: &talla{fijo, hacia}} }
}

// deMarcoAMarco es lo que se arrastra una forma desde una esquina: hacia dónde crece lo dice el puntero.
func deMarcoAMarco(fijo punto) func(punto) (punto, comoVa) {
	return func(p punto) (punto, comoVa) {
		return conTallas(fijo, [2]int{signo(p[0] - fijo[0]), signo(p[1] - fijo[1])})(p)
	}
}

// deEnfrente es el asa del otro lado, que se queda donde está, y esEsquina, si no es la de un lado.
func deEnfrente(cual caja.Asa) caja.Asa { return caja.Asa{-cual[0], -cual[1]} }

func esEsquina(cual caja.Asa) bool { return cual[0] != 0 && cual[1] != 0 }

func signo(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// ---- El marco del recorte ----

// pegarElMarco es lo que tiene que andar el del recorte para quedar pegado, si con ese gesto ya va por
// `va` y antes estaba en `antes`.
func (t *taller) pegarElMarco(antes, va Marco, gesto string, proporcion float64) (dx, dy float64) {
	defer t.a.pintarEncima()
	m := t.enQue()
	if gesto == gestoMover {
		de, hasta := m.enPx(punto{antes.X, antes.Y}), m.enPx(punto{antes.X + antes.W, antes.Y + antes.H})
		d := t.entero(ayudas.Objeto{Caja: ayudas.Caja{de[0], de[1], hasta[0], hasta[1]}}, punto{va.X - antes.X, va.Y - antes.Y}, comoVa{})
		return d[0], d[1]
	}
	// en es el lado o la esquina de la que se tira, o la de enfrente.
	izquierda, arriba := strings.HasSuffix(gesto, "o"), strings.HasPrefix(gesto, "n")
	en := func(k Marco, suya bool) punto {
		p := punto{k.X, k.Y}
		if izquierda != suya {
			p[0] += k.W
		}
		if arriba != suya {
			p[1] += k.H
		}
		return p
	}
	como := comoVa{ejes: &[2]bool{izquierda || strings.HasSuffix(gesto, "e"), arriba || strings.HasPrefix(gesto, "s")}}
	if proporcion > 0 {
		enfrente := en(va, false)
		como = comoVa{recta: &enfrente}
	}
	p, de := t.punto(en(va, true), como), en(antes, true)
	return p[0] - de[0], p[1] - de[1]
}

// pegarEsquina es la de un marco que se está dibujando.
func (t *taller) pegarEsquina(x, y float64) (px, py float64) {
	defer t.a.pintarEncima()
	p := t.punto(punto{x, y}, comoVa{})
	return p[0], p[1]
}

// soltarElMarco es que ya no se tira de él.
func (t *taller) soltarElMarco() {
	t.despegar()
	t.a.pintarEncima()
}

// ---- Lo que se dibuja ----

// ayudasPuestas son las que se ven debajo de las asas.
func (t *taller) ayudasPuestas() *ayudasPuestas {
	e := t.a.ed
	s := ayudasPuestas{
		fijas:   ayudasFijas{mide: t.enQue(), cuadricula: t.seVe(verCuadricula), columnas: t.seVe(verColumnas), margenes: t.seVe(verMargenes)},
		sueltas: t.puesta == herramientaMover && !e.recortando && !t.nivel && t.lasAyudas().Params["fijas"] == 0,
	}
	for _, g := range t.lasGuias() {
		if g.llevada || t.seVe(verGuias) {
			s.guias = append(s.guias, g)
		}
	}
	return &s
}

// medidasPuestas es lo que se ve por encima de ellas: a qué se está pegando algo, y lo que se mide.
func (t *taller) medidasPuestas() *medidasPuestas {
	m, l, y := t.enQue(), t.a.v.T.Locale(), &t.ayuda
	var s medidasPuestas
	contorno := func(o ayudas.Objeto) []punto {
		borde := make([]punto, 0, len(o.Borde)+1)
		for _, p := range o.Borde {
			borde = append(borde, m.enPartes(p))
		}
		if !o.Abierto {
			borde = append(borde, borde[0])
		}
		return borde
	}
	tramo := func(x ayudas.Tramo) [2]punto { return [2]punto{m.enPartes(x[0]), m.enPartes(x[1])} }
	decir := func(x ayudas.Tramo, mide float64) {
		eje := enDiagonal
		if x[0][1] == x[1][1] {
			eje = 0
		} else if x[0][0] == x[1][0] {
			eje = 1
		}
		s.rotulos = append(s.rotulos, rotuloPuesto{m.enPartes(ayudas.Punto{(x[0][0] + x[1][0]) / 2, (x[0][1] + x[1][1]) / 2}), m.largo(l, mide, eje)})
	}
	for _, o := range y.pegado.candidatas {
		s.candidatas = append(s.candidatas, contorno(o))
	}
	for _, x := range y.pegado.senyales {
		s.senyales = append(s.senyales, senyalPuesta{x.Clase, tramo(x.Tramo)})
		if x.Mide > 0 {
			decir(x.Tramo, x.Mide)
		}
	}
	for _, x := range t.separacion() {
		s.separa = append(s.separa, tramo(x))
		decir(x, ayudas.Entre(x[0], x[1]).Largo)
	}
	medidas := t.lasMedidas()
	for _, o := range medidas {
		s.lineas = append(s.lineas, contorno(o))
	}
	if x := y.medir.linea; x != nil {
		s.lineas = append(s.lineas, []punto{x[0], x[1]})
		suya := ayudas.Tramo{m.enPx(x[0]), m.enPx(x[1])}
		decir(suya, ayudas.Entre(suya[0], suya[1]).Largo)
	}
	if len(medidas) == 1 && !medidas[0].Abierto {
		s.rotulos = append(s.rotulos, rotuloPuesto{m.enPartes(medidas[0].Claves[len(medidas[0].Claves)-1]), m.area(l, ayudas.Area(medidas[0].Borde))})
	}
	if reflect.DeepEqual(s, medidasPuestas{}) {
		return nil
	}
	return &s
}
