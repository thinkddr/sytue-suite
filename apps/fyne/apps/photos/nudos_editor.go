// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Tocar los nudos de una curva
//
// Cuáles están elegidos, lo que se arrastra y lo que se le pide al núcleo, que es quien hace las cuentas
// (`trazado.Ordenar`), como `useNudos.ts`. Todo lo de un mismo gesto sale de cómo estaban las curvas al empezar.

const (
	// cercaDeUnNudo es lo que se acierta con el ratón o un lápiz, y cercaDelDedo, con el dedo, en puntos de la
	// pantalla.
	cercaDeUnNudo = 9
	cercaDelDedo  = 18
	// deUnTiron es lo que puede haber entre dos flechas que se deshacen juntas.
	deUnTiron = time.Second
)

// reposoSobreUnNudo es lo que hay que quedarse encima de otro para copiar sus asas.
var reposoSobreUnNudo = 600 * time.Millisecond

// conNudos dice si la herramienta es una de las que van por los nudos de una curva.
func conNudos(id string) bool { return id == herramientaPluma || id == herramientaNodos }

// tocandoNudos es lo que se recuerda de ellos con el editor abierto.
type tocandoNudos struct {
	// cuales son los elegidos, y de, las capas cuyos son: con otras elegidas ya no son estos.
	de, cuales []int
	guias      []trazado.Guia
	// rodeando es la línea que los rodea, en píxeles del marco, y lazo, la que se hace a golpes: cada toque con
	// Alt es una esquina.
	rodeando []trazado.Punto
	lazo     *gestoDeNudos
	// sobre es lo que hay debajo del puntero, que es lo que se tocaría.
	sobre trazado.Toque
	iman  trazado.ImanDeNudos
	// sentido enseña hacia dónde va cada curva; varios suma lo que se toca a lo elegido, sin pulsar Mayús, y aLaFoto
	// los alinea con ella, y no con lo que ocupan ellos.
	sentido, varios, aLaFoto bool
	// enCaja los maneja todos a la vez con una como la de una forma, que con deCurvas es la de lo que se ve de
	// sus curvas. caja es cómo ha quedado después de llevarla, mientras las curvas sigan siendo cajaDe.
	enCaja, deCurvas bool
	caja             trazado.Params
	cajaDe           string
	// empujado es cuándo fue la última flecha, y empujes, cuántas veces se ha empujado.
	empujado time.Time
	empujes  int
}

// ordenando es algo que se hace de una vez, y se deshace de una vez.
type ordenando struct {
	clave string
	// de son las capas como estaban al empezar y en, cuáles son; sin ninguna, las de ahora.
	de []model.Paso
	en []int
	// estrena es que de no está todavía en la foto, y con, las que se quedan elegidas con ella.
	estrena bool
	con     []int
	// enteras es que lo que se toca es la curva entera, y al acabar sigue sin haber ninguno elegido.
	enteras bool
}

// Lo que se arrastra tocando nudos.
const (
	llevaNudo  = "nudo"
	llevaAsa   = "asa"
	llevaTramo = "tramo"
	llevaMarco = "marco"
	llevaLazo  = "lazo"
	llevaCaja  = "caja"
)

// gestoDeNudos es el de arrastrar algo de una curva, o rodear unos cuantos nudos.
type gestoDeNudos struct {
	que   string
	orden ordenando
	// desde es dónde se pulsó, y estaba, dónde estaba lo que se ha cogido, en píxeles del marco.
	desde, estaba trazado.Punto
	toque         trazado.Toque
	vista         trazado.Vista
	// cuales son los elegidos con los que va; base, a los que se suma lo que se rodee, y antes, los que había.
	cuales, base, antes []int
	// solo es que, si no se ha movido, se queda elegido ese y nada más.
	solo, movido bool
	// conCtrl es que con Ctrl las asas no siguen al nudo, si no es lo que ha traído hasta aquí.
	conCtrl bool
	// va y hasta son por dónde va el que se lleva. como es uno más que el nudo del que copia las asas; encima, el
	// que tiene debajo, y espera, lo que falta para copiarlas.
	va, hasta    trazado.Punto
	como, encima int
	espera       *time.Timer
	// cose es que se ha soltado sobre el cabo de otra.
	cose bool
	// cajaDe es la de los elegidos al cogerla.
	cajaDe trazado.Params
}

// ---- Las curvas que se tocan ----

// curvasTocadas son las capas de curvas elegidas, y cuáles son.
func (t *taller) curvasTocadas() (indices []int, capas []model.Paso) {
	if !conNudos(t.puesta) {
		return nil, nil
	}
	todas := capasDe(t.a.ed.receta)
	for _, n := range t.a.ed.elegidas() {
		if n >= len(todas) {
			continue
		}
		if p := &todas[n].Paso; p.Tipo == model.PasoTrazado && p.Figura == "" && !p.Bloqueo {
			indices, capas = append(indices, n), append(capas, *p)
		}
	}
	return indices, capas
}

func (t *taller) vistaDe(capas []model.Paso) trazado.Vista {
	hoja := t.enQue().enHoja()
	return trazado.VistaDe(capas, hoja.W, hoja.H)
}

// nudosALaVista son los de esas curvas, y los elegidos de ellos.
func (t *taller) nudosALaVista() (v trazado.Vista, cuales []int) {
	indices, capas := t.curvasTocadas()
	v = t.vistaDe(capas)
	if x := &t.nudos; slices.Equal(x.de, indices) {
		n := v.Cuantos()
		cuales = slices.DeleteFunc(slices.Clone(x.cuales), func(i int) bool { return i >= n })
	}
	return v, cuales
}

// elegirDeLaCurva deja elegidos esos nudos.
func (t *taller) elegirDeLaCurva(cuales ...int) {
	x := &t.nudos
	x.de, _ = t.curvasTocadas()
	x.cuales, x.caja = cuales, nil
}

func todosLosNudos(v trazado.Vista) []int {
	todos := make([]int, v.Cuantos())
	for i := range todos {
		todos[i] = i
	}
	return todos
}

// ---- Las órdenes ----

func (t *taller) nuevaOrden(que string) ordenando {
	t.gestos++
	return ordenando{clave: fmt.Sprintf("%s%d", que, t.gestos)}
}

// pedir hace una orden con las curvas como estaban al empezar, y deja la receta como sale. Dice si se ha podido.
func (t *taller) pedir(o *ordenando, orden trazado.Orden) bool {
	if t.editor() == nil {
		return false
	}
	if o.de == nil {
		o.en, o.de = t.curvasTocadas()
	}
	if len(o.de) == 0 {
		return false
	}
	var otras []model.Paso
	if orden.Iman != nil {
		otras = t.otrasCurvas(o.en)
	}
	hoja := t.enQue().enHoja()
	sale, err := trazado.Ordenar(o.de, hoja.W, hoja.H, orden, otras...)
	if err != nil {
		t.avisar("editor.engineFailed")
		return false
	}
	t.nudos.guias = sale.Guias
	if o.enteras {
		sale.Cuales = nil
	}
	return t.dejarCurvas(o, sale)
}

// dejarCurvas pone las capas como han salido, y deja elegidos los nudos que dice.
func (t *taller) dejarCurvas(o *ordenando, sale trazado.Hecho) bool {
	e, x := t.a.ed, &t.nudos
	r := model.Receta(e.receta)
	quedan := e.elegidas()
	if o.estrena {
		if r.CuantosPasos() >= model.MaxPasos {
			return false
		}
		var n int
		r, n = arbol.Anyadir(r, sale.Pasos[0], e.capaElegida)
		quedan = []int{n}
		for _, i := range o.con { // las de encima suben un puesto
			if i >= n {
				i++
			}
			quedan = append(quedan, i)
		}
		o.en = []int{n}
	} else {
		indices, capas := t.curvasTocadas()
		for i, n := range o.en {
			if k := slices.Index(indices, n); k >= 0 {
				capas[k] = sale.Pasos[i]
			}
		}
		var estan []int
		if r, estan = arbol.Reponer(r, indices, capas); len(estan) < len(indices) {
			quedan = estan
		}
	}
	if antes := model.Receta(e.receta).NudosDeCurva(); r.NudosDeCurva() > max(antes, model.MaxNudosDeCurva) {
		t.avisar("editor.geoTooMuch")
		return false
	}
	o.estrena = false
	e.elegir(quedan...)
	x.cuales = sale.Cuales
	if t.llevando() != llevaCaja {
		x.caja = nil
	}
	e.historial = e.editar(api.Receta(r), o.clave)
	x.de, _ = t.curvasTocadas() // antes de pintar: los elegidos son los de estas
	t.a.ponerHistorial(e.historial)
	return true
}

// llevando es lo que se arrastra tocando nudos, o vacío.
func (t *taller) llevando() string {
	if t.gesto == nil || t.gesto.nudos == nil {
		return ""
	}
	return t.gesto.nudos.que
}

// deLaCurvaEntera son las órdenes que, sin ningún nudo elegido, son para todos.
var deLaCurvaEntera = []string{"cerrar", "alisar", "unir", "revertir"}

// ordenarNudos es una orden suelta sobre lo elegido: un botón o una tecla.
func (t *taller) ordenarNudos(orden trazado.Orden, clave ...string) {
	if t.editor() == nil {
		return
	}
	o := t.nuevaOrden("nudos")
	if len(clave) > 0 {
		o.clave = clave[0]
	}
	if v, cuales := t.nudosALaVista(); orden.Cuales == nil {
		if o.enteras = len(cuales) == 0 && slices.Contains(deLaCurvaEntera, orden.Que); o.enteras {
			cuales = todosLosNudos(v)
		}
		orden.Cuales = cuales
	}
	t.pedir(&o, orden)
	t.nudos.guias = nil
	t.a.pintarEditor()
}

// otrasCurvas son a las que se pega una, que no son las que se están tocando ni las que no se ven.
func (t *taller) otrasCurvas(mias []int) (otras []model.Paso) {
	if i := t.nudos.iman; !i.Nudos && !i.Trazo {
		return nil
	}
	oculta := math.MaxInt // a qué nivel está el grupo escondido en el que se va
	for n, c := range capasDe(t.a.ed.receta) {
		if c.Nivel <= oculta {
			oculta = math.MaxInt
		}
		switch p := c.Paso; {
		case c.Nivel > oculta:
		case p.Oculto:
			oculta = c.Nivel
		case p.Tipo == model.PasoTrazado && p.Figura != model.FiguraQR && !slices.Contains(mias, n):
			otras = append(otras, p)
		}
	}
	return otras
}

// ---- Dónde cae un punto ----

// cercaDeTocar es lo cerca que hay que estar de algo para tocarlo, en píxeles del marco.
func (t *taller) cercaDeTocar() float64 {
	if conDedo() && t.a.ed.lienzo.lapiz == nil {
		return cercaDelDedo / t.escala()
	}
	return cercaDeUnNudo / t.escala()
}

// pegadoDeCurvas es ese mismo punto, pegado a lo demás que hay en la foto. Alt no lo suelta: aquí dice otra cosa.
func (t *taller) pegadoDeCurvas(p trazado.Punto, mias []int) trazado.Punto {
	m := t.enQue()
	return trazado.Punto(m.enPx(t.pegarPunto(m.enPartes(ayudas.Punto(p)), comoVa{movidas: mias})))
}

// imanDeCurvas es a qué se pega una orden; fuera, dónde la dejaría lo que no son curvas.
func (t *taller) imanDeCurvas(fuera *trazado.Punto) *trazado.ImanDeNudos {
	if !t.ayuda.Iman.Si {
		return nil
	}
	i := t.nudos.iman
	i.Cerca, i.Fuera = t.ayuda.Iman.Alcance/t.escala(), fuera
	return &i
}

// ---- El gesto ----

// empezarConNudos es pulsar en la foto con la herramienta de nodos, o con la pluma y Ctrl (deLaPluma).
func (t *taller) empezarConNudos(g *gesto, p punto, deLaPluma bool) bool {
	x, px := &t.nudos, trazado.Punto(t.enQue().enPx(p))
	v, cuales := t.nudosALaVista()
	mayus, alt, cerca := mayusPulsada() || x.varios, altPulsada(), t.cercaDeTocar()
	d := &gestoDeNudos{
		orden: ordenando{clave: g.clave}, desde: px, estaba: px, toque: v.Tocar(px, cerca, cuales), vista: v,
		cuales: cuales, antes: cuales, conCtrl: !deLaPluma,
	}
	if mayus {
		d.base = cuales
	}
	empieza := func(que string) bool {
		d.que, g.nudos, t.gesto = que, d, g
		t.a.pintarEditor()
		return true
	}
	if x.lazo != nil {
		return t.golpeDeNudos(d, alt, cerca) && empieza(llevaLazo)
	}
	nudo := d.toque.Nudo
	switch d.toque.Que {
	case trazado.TocaNudo:
		if alt {
			t.ordenarNudos(trazado.Orden{Que: "clase", Cuales: []int{nudo}, Clase: model.NudoPico})
			return false
		}
		if d.cuales = alTocarNudo(cuales, nudo, mayus); !slices.Equal(d.cuales, cuales) {
			t.elegirDeLaCurva(d.cuales...)
		}
		if !slices.Contains(d.cuales, nudo) {
			t.a.pintarEditor()
			return false
		}
		d.solo, d.estaba = !mayus, nudoDe(v, nudo).P
		return empieza(llevaNudo)
	case trazado.TocaAsa:
		if d.estaba = nudoDe(v, nudo).Antes; d.toque.Asa == 1 {
			d.estaba = nudoDe(v, nudo).Despues
		}
		return empieza(llevaAsa)
	case trazado.TocaTramo:
		return t.alTocarTramo(d, cuales, mayus, alt) && empieza(llevaTramo)
	}
	if alt {
		x.lazo, x.rodeando = d, []trazado.Punto{px}
		return empieza(llevaLazo)
	}
	d.solo = !mayus
	return empieza(llevaMarco)
}

// alTocarNudo son los elegidos después de tocar ese.
func alTocarNudo(cuales []int, nudo int, mayus bool) []int {
	ya := slices.Contains(cuales, nudo)
	switch {
	case mayus && ya:
		return slices.DeleteFunc(slices.Clone(cuales), func(i int) bool { return i == nudo })
	case mayus:
		return sumados(cuales, nudo)
	case ya:
		return cuales
	}
	return []int{nudo}
}

func sumados(cuales []int, mas ...int) []int {
	todos := slices.Concat(cuales, mas)
	slices.Sort(todos)
	return slices.Compact(todos)
}

func nudoDe(v trazado.Vista, n int) trazado.Nudo {
	c, i := v.Curva(n)
	return c.Nudos[i]
}

// alTocarTramo es pulsar en uno: dice si hay algo que arrastrar.
func (t *taller) alTocarTramo(d *gestoDeNudos, cuales []int, mayus, alt bool) bool {
	nudo := d.toque.Nudo
	switch {
	case alt && mayusPulsada():
		t.ordenarNudos(trazado.Orden{Que: "soltar", Nudo: nudo})
	case alt:
		t.ordenarNudos(trazado.Orden{Que: "recta", Nudo: nudo})
	case mayus: // los dos de sus puntas
		c, i := d.vista.Curva(nudo)
		t.elegirDeLaCurva(sumados(cuales, nudo, c.Primero+(i+1)%len(c.Nudos))...)
		t.a.pintarEditor()
	default:
		return true
	}
	return false
}

// golpeDeNudos es otra esquina del lazo que se hace a golpes, o la que lo cierra: dice si sigue.
func (t *taller) golpeDeNudos(d *gestoDeNudos, alt bool, cerca float64) bool {
	x := &t.nudos
	if n := len(x.rodeando); !alt || n > 2 && lejosDe(d.desde, x.rodeando[0]) < cerca {
		t.cerrarLazoDeNudos()
		t.a.pintarEditor()
		return false
	}
	d.base, x.rodeando = x.lazo.base, append(x.rodeando, d.desde)
	return true
}

func lejosDe(a, b trazado.Punto) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }

// seguirConNudos lleva lo cogido hasta ahí.
func (t *taller) seguirConNudos(d *gestoDeNudos, p punto) {
	x, px := &t.nudos, trazado.Punto(t.enQue().enPx(p))
	if !d.movido && lejosDe(px, d.desde)*t.escala() < cercaDeDibujar {
		return
	}
	d.movido = true
	va := trazado.Punto{px[0] - d.desde[0], px[1] - d.desde[1]}
	hasta := trazado.Punto{d.estaba[0] + va[0], d.estaba[1] + va[1]}
	switch d.que {
	case llevaMarco:
		x.rodeando = rectangulo(d.desde, px)
		t.a.pintarEncima()
	case llevaLazo:
		x.rodeando = append(x.rodeando, px)
		t.a.pintarEncima()
	case llevaNudo:
		d.va, d.hasta = va, hasta
		t.llevarNudo(d)
	case llevaAsa:
		var fuera *trazado.Punto
		if x.iman.Asas {
			fuera = new(t.pegadoDeCurvas(hasta, t.a.ed.elegidas()))
		}
		t.pedir(&d.orden, trazado.Orden{
			Que: "asa", Cuales: d.cuales, Nudo: d.toque.Nudo, Asa: d.toque.Asa, En: hasta,
			Recto: mayusPulsada(), Suelto: altPulsada(), Iman: t.imanDeCurvas(fuera),
		})
	case llevaTramo:
		t.pedir(&d.orden, trazado.Orden{Que: "tirar", Cuales: d.cuales, Nudo: d.toque.Nudo, En: d.desde, Va: va})
	}
}

func rectangulo(a, b trazado.Punto) []trazado.Punto {
	return []trazado.Punto{a, {b[0], a[1]}, b, {a[0], b[1]}}
}

func (t *taller) llevarNudo(d *gestoDeNudos) {
	nudo, cerca := d.toque.Nudo, t.cercaDeTocar()
	cabo := len(d.cuales) == 1 && d.vista.EsCabo(nudo)
	t.reposar(d, cerca)
	fuera := t.pegadoDeCurvas(d.hasta, t.a.ed.elegidas())
	orden := trazado.Orden{
		Que: "mover", Cuales: d.cuales, Nudo: nudo, Va: d.va, Recto: mayusPulsada(), Fijas: d.conCtrl && conCtrl(), Como: d.como,
		Iman: t.imanDeCurvas(&trazado.Punto{fuera[0] - d.estaba[0], fuera[1] - d.estaba[1]}),
	}
	if d.cose = false; cabo {
		orden.Cose = cerca
		for i := range d.vista {
			c := &d.vista[i]
			for j, n := range c.Nudos {
				suyo := c.Primero + j
				d.cose = d.cose || suyo != nudo && d.vista.EsCabo(suyo) && lejosDe(n.P, d.hasta) <= cerca
			}
		}
	}
	t.pedir(&d.orden, orden)
}

// reposar mira qué nudo tiene debajo el que se lleva: quedarse un momento encima copia sus asas.
func (t *taller) reposar(d *gestoDeNudos, cerca float64) {
	otro := 0
	if x := d.vista.Tocar(d.hasta, cerca, nil); x.Que == trazado.TocaNudo && !slices.Contains(d.cuales, x.Nudo) && !d.vista.EsCabo(x.Nudo) {
		otro = x.Nudo + 1
	}
	if otro == d.encima || len(d.cuales) != 1 {
		return
	}
	d.dejarDeEsperar()
	if d.encima = otro; otro == 0 {
		return
	}
	copiar := func() {
		if d.encima == otro && t.gesto != nil && t.gesto.nudos == d {
			d.como = otro
			t.llevarNudo(d)
		}
	}
	if reposoSobreUnNudo == 0 {
		d.como = otro
		return
	}
	e := t.a.ed
	d.espera = time.AfterFunc(reposoSobreUnNudo, func() { t.a.deVueltaA(e, copiar) })
}

func (d *gestoDeNudos) dejarDeEsperar() {
	if d.espera != nil {
		d.espera.Stop()
		d.espera = nil
	}
}

// soltarNudos lo acaba.
func (t *taller) soltarNudos(d *gestoDeNudos) {
	x := &t.nudos
	d.dejarDeEsperar()
	x.guias = nil
	switch {
	case d.que == llevaMarco && d.movido:
		t.rodeados(d, x.rodeando)
	case d.que == llevaMarco:
		t.elegirDeLaCurva(d.base...)
	case d.que == llevaLazo: // a mano se cierra al soltar; a golpes, al soltar Alt o al volver al principio
		if d.movido && !altPulsada() {
			t.cerrarLazoDeNudos()
		}
		return
	case d.que == llevaCaja:
		_, capas := t.curvasTocadas()
		x.cajaDe = enHuella(capas)
	case !d.movido && d.que == llevaNudo && d.solo:
		t.elegirDeLaCurva(d.toque.Nudo)
	case !d.movido && d.que == llevaTramo:
		t.pedir(&d.orden, trazado.Orden{Que: "anyadir", Cuales: d.cuales, Nudo: d.toque.Nudo, En: d.desde})
	case d.cose:
		t.pedir(&ordenando{clave: d.orden.clave}, trazado.Orden{Que: "coser", Cuales: d.cuales})
	}
	x.rodeando = nil
}

func (t *taller) rodeados(d *gestoDeNudos, linea []trazado.Punto) {
	t.elegirDeLaCurva(sumados(d.base, d.vista.EnElLazo(linea)...)...)
}

// cerrarLazoDeNudos elige lo que rodea el que hay a medias, y dice si lo había.
func (t *taller) cerrarLazoDeNudos() bool {
	x := &t.nudos
	d := x.lazo
	if d == nil {
		return false
	}
	if x.lazo = nil; len(x.rodeando) > 2 {
		t.rodeados(d, x.rodeando)
	}
	x.rodeando = nil
	return true
}

// olvidarNudos deja lo que se estuviera rodeando, y dice si había algo.
func (t *taller) olvidarNudos() bool {
	x := &t.nudos
	habia := x.lazo != nil
	x.lazo, x.rodeando, x.guias, x.sobre = nil, nil, nil, trazado.Toque{}
	return habia
}

// soltarLosNudos es Escape: primero lo que se rodea, luego lo elegido. Dice si había algo.
func (t *taller) soltarLosNudos() bool {
	if !conNudos(t.puesta) {
		return false
	}
	if t.olvidarNudos() {
		return true
	}
	if _, cuales := t.nudosALaVista(); len(cuales) == 0 {
		return false
	}
	t.elegirDeLaCurva()
	return true
}

// pasarPorLosNudos es mover el puntero sin pulsar: lo que se tocaría se ve antes, y por dónde iría lo que se
// dibuja. Sin él, ya no está encima.
func (t *taller) pasarPorLosNudos(p *punto) {
	if !conNudos(t.puesta) || t.a.ed.recortando {
		return
	}
	var suyo trazado.Toque
	var va *trazado.Punto
	if p != nil {
		en := trazado.Punto(t.enQue().enPx(*p))
		v, cuales := t.nudosALaVista()
		suyo = v.Tocar(en, t.cercaDeTocar(), cuales)
		if d, _ := t.enMarcha(); d != nil && t.pluma.goma {
			va = &en
		}
	}
	if suyo != t.nudos.sobre || va != nil || t.pluma.va != nil {
		t.nudos.sobre, t.pluma.va = suyo, va
		t.a.pintarEncima()
	}
}

// anularCurva deja lo que hubiera antes de empezar el gesto: la receta la deja quien llama.
func (t *taller) anularCurva(g *gesto) {
	if d := g.nudos; d != nil {
		d.dejarDeEsperar()
		t.olvidarNudos()
		t.elegirDeLaCurva(d.antes...)
	}
	if d := g.pluma; d != nil {
		t.pluma.dibujo, t.nudos.guias = d.antes, nil
	}
}

// aLosNodos son dos toques en una forma. Con una tecla son dos de los de elegir, o dos esquinas de un lazo.
func (t *taller) aLosNodos(p punto) bool {
	if t.suFigura() == nil || mayusPulsada() || altPulsada() || t.puesta != herramientaMover && t.puesta != herramientaNodos {
		return false
	}
	t.entreFormaYNodos(p)
	return true
}

// entreFormaYNodos son dos toques en una forma: moviéndola, se pasa a tocar sus nodos, y en ellos, fuera de todo lo
// que se toca, a moverla otra vez.
func (t *taller) entreFormaYNodos(p punto) {
	if t.puesta == herramientaMover {
		t.usar(herramientaNodos)
		return
	}
	v, cuales := t.nudosALaVista()
	if v.Tocar(trazado.Punto(t.enQue().enPx(p)), t.cercaDeTocar(), cuales).Que == "" {
		t.usar(herramientaMover)
	}
}

// ---- La caja de los elegidos ----

func enHuella(capas []model.Paso) string { return model.Receta{Version: 1, Pasos: capas}.Canonica() }

// cajaDeLosNudos es la de los elegidos, si se manejan todos a la vez y son más de uno.
func (t *taller) cajaDeLosNudos() (trazado.Params, bool) {
	x := &t.nudos
	if !x.enCaja || t.puesta != herramientaNodos {
		return nil, false
	}
	_, capas := t.curvasTocadas()
	if x.caja != nil && (t.llevando() == llevaCaja || x.cajaDe == enHuella(capas)) {
		return x.caja, true
	}
	v, cuales := t.nudosALaVista()
	hoja := t.enQue().enHoja()
	return v.Caja(cuales, hoja.W, hoja.H, x.deCurvas)
}

// asasDeLaCaja son las de estirarla y girarla, y su marco.
func (t *taller) asasDeLaCaja(s *sobreLaFoto) []asaDeCapa {
	q, hay := t.cajaDeLosNudos()
	if !hay {
		return nil
	}
	hoja := t.enQue().enHoja()
	capa := api.PasoReceta{Tipo: model.PasoTrazado, Params: q}
	s.Marco = marcoDeImagen(capa, hoja.W, hoja.H, caja.Punto{1, 1})
	s.Marco.Fijo = true // dentro están los nudos
	asas := asasDeEstirar(ponerFigura(&capa, hoja.W, hoja.H))
	for i := range asas {
		como := asas[i].mover
		asas[i].mover = nil
		asas[i].deLaCaja = func(q trazado.Params, p punto) trazado.Params {
			x := api.PasoReceta{Tipo: model.PasoTrazado, Params: q}
			como(&x, p)
			return x.Params
		}
	}
	return asas
}

// cogerLaCaja es pulsar en una de sus asas.
func (t *taller) cogerLaCaja(g *gesto) bool {
	q, hay := t.cajaDeLosNudos()
	if !hay {
		return false
	}
	_, cuales := t.nudosALaVista()
	g.nudos = &gestoDeNudos{que: llevaCaja, orden: ordenando{clave: g.clave}, cuales: cuales, antes: cuales, cajaDe: q}
	t.nudos.caja = q
	return true
}

func (t *taller) llevarLaCaja(g *gesto, p punto) {
	x, d := &t.nudos, g.nudos
	x.caja = g.deLaCaja(x.caja, p)
	t.pedir(&d.orden, trazado.Orden{Que: "llevar", Cuales: d.cuales, De: d.cajaDe, A: x.caja})
}

// ---- El teclado ----

// alDeAlLado elige uno solo, el siguiente o el anterior.
func (t *taller) alDeAlLado(hacia int) {
	v, cuales := t.nudosALaVista()
	n := v.Cuantos()
	if n == 0 {
		return
	}
	desde := -1
	switch {
	case len(cuales) == 0 && hacia < 0:
		desde = n
	case len(cuales) > 0 && hacia < 0:
		desde = cuales[0]
	case len(cuales) > 0:
		desde = cuales[len(cuales)-1]
	}
	t.elegirDeLaCurva((desde + hacia + n) % n)
	t.a.pintarEditor()
}

// flechas son hacia dónde empuja cada una.
var flechas = map[fyne.KeyName]trazado.Punto{fyne.KeyLeft: {-1, 0}, fyne.KeyRight: {1, 0}, fyne.KeyUp: {0, -1}, fyne.KeyDown: {0, 1}}

// teclaDeNudos es una de las de la herramienta: dice si lo era.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay unas pocas con sentido.
func (t *taller) teclaDeNudos(k fyne.KeyName) bool {
	if hacia, es := flechas[k]; es {
		return t.empujarNudos(hacia)
	}
	switch k {
	case fyne.KeyDelete, fyne.KeyBackspace:
		if _, cuales := t.nudosALaVista(); len(cuales) == 0 {
			return false
		}
		t.ordenarNudos(trazado.Orden{Que: "quitar", Ajusta: mayusPulsada()})
	case fyne.KeyPageUp:
		t.alDeAlLado(-1)
	case fyne.KeyPageDown:
		t.alDeAlLado(1)
	case fyne.KeyReturn, fyne.KeyEnter:
		if !t.cerrarLazoDeNudos() {
			return false
		}
		t.a.pintarEditor()
	default:
		return false
	}
	return true
}

// empujarNudos los mueve un píxel, o diez con Mayús. Seguidas son un solo cambio.
func (t *taller) empujarNudos(hacia trazado.Punto) bool {
	x := &t.nudos
	if _, cuales := t.nudosALaVista(); len(cuales) == 0 {
		return false
	}
	k := 1.0
	if mayusPulsada() {
		k = 10
	}
	if time.Since(x.empujado) > deUnTiron {
		x.empujes++
	}
	x.empujado = time.Now()
	t.ordenarNudos(trazado.Orden{Que: "mover", Va: trazado.Punto{hacia[0] * k, hacia[1] * k}}, fmt.Sprintf("empuja%d", x.empujes))
	return true
}

// ---- Entre formas ----

// lasFormas son las elegidas que se pueden tocar, de abajo arriba.
func (t *taller) lasFormas() (indices []int, formas []model.Paso) {
	todas := capasDe(t.a.ed.receta)
	cuales := t.a.ed.elegidas()
	slices.Sort(cuales)
	for _, n := range cuales {
		if p := todas[n].Paso; p.Tipo == model.PasoTrazado && !p.Bloqueo {
			indices, formas = append(indices, n), append(formas, p)
		}
	}
	return indices, formas
}

// juntarFormas hace una operación con las elegidas, y deja elegidas las que salen.
func (t *taller) juntarFormas(j trazado.Junta) {
	e := t.editor()
	if e == nil {
		return
	}
	cuales, formas := t.lasFormas()
	hoja := t.enQue().enHoja()
	salen, err := trazado.Juntar(formas, hoja.W, hoja.H, j)
	switch {
	case errors.Is(err, trazado.ErrNadaQueda):
		t.avisar("editor.geoNothing")
		return
	case errors.Is(err, trazado.ErrNoCabe):
		t.avisar("editor.geoTooMuch")
		return
	case err != nil:
		t.avisar("editor.engineFailed")
		return
	}
	r, quedan := arbol.Sustituir(model.Receta(e.receta), cuales, salen)
	if len(quedan) == 0 || r.Valida() != nil {
		t.avisar("editor.geoTooMuch")
		return
	}
	e.aviso = ""
	e.elegir(quedan...)
	t.a.ponerHistorial(e.editar(api.Receta(r), ""))
}
