// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// # El lápiz en el editor
//
// Un Apple Pencil, un S Pen, un M-Pencil o un lápiz USI hace en la foto lo mismo que el ratón, y
// además:
//
//   - pintando, el pincel recibe lo que se aprieta, y con los que no hacen nada con ello es el
//     tamaño, si no se quita en sus opciones; retocando, el trazo es más ancho donde más se aprieta
//     (`Trazo.ConPresion`), si no se quita en el panel;
//   - va por donde ha pasado la punta entre un aviso de la pantalla y el siguiente, y empieza
//     justo donde se apoyó;
//   - la mano que lo sujeta no hace nada: de eso se encarga el toolkit ([mobile.PenTarget]);
//   - la goma del otro extremo borra o quita, y el botón del lado hace lo que Alt con el teclado,
//     que pintando es coger el color y con el pincel de ajuste, quitar;
//   - dos golpes en el cuerpo de un Apple Pencil cambian entre pintar y borrar, o entre poner y
//     quitar.

// quietoDeLapiz es lo que se puede mover la punta, en puntos, y seguir siendo un toque.
const quietoDeLapiz = 1.5

// pulso es cómo se está usando el lápiz; sin él, el de cero.
type pulso struct {
	// goma es el extremo que borra, y boton, el del lado.
	goma, boton bool
	// presion es lo que se aprieta ahora, de 0 a 1 —cero si no se sabe—, y antes, por dónde ha
	// pasado desde la última vez.
	presion float32
	antes   []pasoDeLapiz
}

// pasoDeLapiz es un punto del marco por el que ha pasado, y lo que se apretaba.
type pasoDeLapiz struct {
	en      punto
	presion float32
}

// ---- En el lienzo ----

// lapizApoyado es el trazo que se está haciendo con uno.
type lapizApoyado struct {
	desde fyne.Position
	pulso pulso
	// arrastra es que ya es un gesto, y no un toque, y nada, que no había nada que arrastrar.
	arrastra, nada bool
	// recorrido es por donde ha ido mientras no se sabía cuál de los dos era.
	recorrido []mobile.PenSample
}

var (
	_ mobile.PenTarget   = (*LienzoEditor)(nil)
	_ mobile.PenTappable = (*LienzoEditor)(nil)
)

// PenDown apoya el lápiz. La mano suele llegar antes: lo que hubiera empezado a hacer se deshace.
func (l *LienzoEditor) PenDown(e *mobile.PenEvent) bool {
	if l.tamPx.Width <= 0 || l.tamPx.Height <= 0 {
		return false
	}
	l.CancelarArrastre()
	l.lapiz = &lapizApoyado{
		desde: e.Position, pulso: pulso{goma: e.Tool == mobile.PenEraser, boton: e.Button},
		recorrido: []mobile.PenSample{{Position: e.Position, Pressure: e.Pressure}},
	}
	l.cancelado = false
	l.rastro.arrastrando = false
	l.seguir(e.Position, true)
	return true
}

// PenMoved lo lleva.
func (l *LienzoEditor) PenMoved(e *mobile.PenEvent) {
	p := l.lapiz
	if p != nil {
		l.seguir(e.Position, true)
	}
	if p == nil || p.nada || l.cancelado {
		return
	}
	por := append(slices.Clone(e.Earlier), mobile.PenSample{Position: e.Position, Pressure: e.Pressure})
	if !p.arrastra {
		p.recorrido = append(p.recorrido, por...)
		if d := e.Position.Subtract(p.desde); math.Hypot(float64(d.X), float64(d.Y)) < quietoDeLapiz {
			return
		}
		// Lo que se aprieta no siempre se sabe al apoyar: vale lo primero que se sepa.
		var primera float32
		if i := slices.IndexFunc(p.recorrido, func(m mobile.PenSample) bool { return m.Pressure > 0 }); i >= 0 {
			primera = p.recorrido[i].Pressure
		}
		l.pulsar(p, nil, primera)
		por, p.recorrido = p.recorrido[1:], nil
		if p.nada = !l.empezarGesto(p.desde); p.nada {
			return
		}
		p.arrastra = true
	}
	n := len(por) - 1
	l.pulsar(p, por[:n], por[n].Pressure)
	l.apuntar(por[n].Position)
	l.llevar(por[n].Position)
}

// pulsar le dice a quien trabaja cómo se está usando el lápiz.
func (l *LienzoEditor) pulsar(p *lapizApoyado, antes []mobile.PenSample, presion float32) {
	if l.Obra == nil {
		return
	}
	p.pulso.presion, p.pulso.antes = presion, make([]pasoDeLapiz, len(antes))
	for i, m := range antes {
		p.pulso.antes[i] = pasoDeLapiz{l.enMarco(m.Position), m.Pressure}
	}
	l.Obra.conLapiz(p.pulso)
}

// PenUp lo levanta: lo que no se ha movido es un toque, con lo más que se haya apretado.
func (l *LienzoEditor) PenUp(e *mobile.PenEvent) {
	p := l.lapiz
	if p == nil {
		return
	}
	l.PenMoved(e)
	switch {
	case l.cancelado || p.nada:
	case p.arrastra:
		l.soltarGesto()
	default:
		mas := float32(0)
		for _, m := range p.recorrido {
			mas = max(mas, m.Pressure)
		}
		l.pulsar(p, nil, mas)
		l.tocar(p.desde)
	}
	l.quitarLapiz()
}

// PenCancelled lo quita sin dejar nada.
func (l *LienzoEditor) PenCancelled(*mobile.PenEvent) {
	if l.lapiz == nil {
		return
	}
	l.CancelarArrastre()
	l.quitarLapiz()
}

func (l *LienzoEditor) quitarLapiz() {
	l.lapiz, l.activo, l.cancelado, l.marcoAnterior = nil, false, false, nil
	l.dejarDeSeguir()
	if l.Obra != nil {
		l.Obra.conLapiz(pulso{})
	}
}

// PenDoubleTapped son dos golpes en su cuerpo.
func (l *LienzoEditor) PenDoubleTapped() {
	if l.lapiz == nil && l.trabajando() {
		l.Obra.cambiarDeLado()
	}
}

// ---- En las herramientas ----

// deLapiz es lo que la app recuerda de él mientras está abierta: si ha visto alguno que mida la
// presión, para enseñar su mando, y si se ha pedido que retocando no se le haga caso.
type deLapiz struct{ mide, igual bool }

func (t *taller) conLapiz(p pulso) {
	t.pulso = p
	if p.presion > 0 && !t.a.lapiz.mide {
		t.a.lapiz.mide = true
		t.notarPresion()
	}
}

// notarPresion pone con cada herramienta de pintar lo que hace la presión con su pincel.
func (t *taller) notarPresion() {
	for h, op := range t.pintura.op {
		t.pintura.op[h] = op.Con(map[string]float64{"presion": t.presionCon(t.pintura.cogidos[h].punta)})
	}
}

// presionCon dice si, con ese pincel, «El tamaño sigue la presión» empieza puesto: habiendo un lápiz
// que la mida, si el pincel no hace ya algo con ella.
func (t *taller) presionCon(p model.Punta) float64 {
	if t.a == nil || !t.a.lapiz.mide || slices.Contains(pintando.CanalesDe(&p), model.CanalPresion) {
		return 0
	}
	return 1
}

// anchoDe es la parte del radio que toca retocando; cero si no se sabe o no se quiere.
func (t *taller) anchoDe(presion float32) float64 {
	if t.a.lapiz.igual {
		return 0
	}
	return trazo.Ancho(presion)
}

// quita dice si el lápiz está del lado que quita.
func (p pulso) quita() bool { return p.goma || p.boton }

// sabeQuitar dice si la herramienta puesta tiene algo que hacer con la goma.
func (t *taller) sabeQuitar() bool {
	if t.usoDePintar() != nil {
		return t.puesta != herramientaBote
	}
	return t.puesta == herramientaLicuar || t.herramienta().selecciona
}

// avisarSinGoma lo dice, si es de las que cambian la foto; en las demás no se espera que borre.
func (t *taller) avisarSinGoma() {
	if t.herramienta().retoca || t.puesta == herramientaBote {
		t.a.ed.aviso = textosDeLapiz.En(t.a.v.T.Locale(), textoSinGoma)
		t.a.pintarEditor()
	}
}

// queLicuar es el modo de licuar: la goma deshace lo licuado, o descongela.
func (t *taller) queLicuar() int {
	switch {
	case !t.pulso.goma:
		return t.modo
	case t.modo == model.LicuarCongelar:
		return model.LicuarDescongelar
	}
	return model.LicuarDeshacer
}

// cambiarDeLado pasa de poner a quitar, o al revés, en las herramientas que hacen las dos cosas.
func (t *taller) cambiarDeLado() {
	e := t.editor()
	if e == nil {
		return
	}
	switch {
	case t.puesta == herramientaPintar:
		t.usar(herramientaBorrar)
	case t.puesta == herramientaBorrar:
		t.usar(herramientaPintar)
	case t.puesta == herramientaPincel && sePinta(e.activa()) && t.seSigue():
		t.ajustar(func() { t.borrar = !t.borrar })
	case t.herramienta().selecciona:
		t.ajustar(func() {
			if t.sel.op.modo == seleccion.Restar {
				t.sel.op.modo = seleccion.Sumar
			} else {
				t.sel.op.modo = seleccion.Restar
			}
		})
	}
}

// sumar añade un punto al trazo. Lo que se aprieta no siempre se sabe al apoyar ni al levantar: ahí
// vale lo de al lado.
func (g *gesto) sumar(p punto, ancho float64) {
	g.puntos = append(g.puntos, p)
	switch n := len(g.anchos); {
	case n == 0 && ancho > 0:
		g.anchos = slices.Repeat([]float64{ancho}, len(g.puntos))
	case n > 0 && ancho > 0:
		g.anchos = append(g.anchos, ancho)
	case n > 0:
		g.anchos = append(g.anchos, g.anchos[n-1])
	}
}

// recorrer suma donde está el puntero y, con un lápiz, por donde ha pasado hasta llegar ahí.
func (t *taller) recorrer(g *gesto, p punto) {
	sitio := t.a.ed.encuadre()
	aFoto := func(q punto) punto {
		x, y := sitio.AFoto(q[0], q[1])
		return punto{x, y}
	}
	for _, q := range t.pulso.antes {
		g.sumar(aFoto(q.en), t.anchoDe(q.presion))
	}
	g.sumar(aFoto(p), t.anchoDe(t.pulso.presion))
}

// trazoDelGesto es [trazoDe] con lo que se ha apretado.
func trazoDelGesto(g *gesto, radio, dureza float64) model.Trazo {
	if len(g.anchos) != len(g.puntos) || slices.Min(g.anchos) > 1-1.0/20 { // no se notaría
		return trazoDe(g.puntos, radio, dureza, false)
	}
	puntos, anchos := zona.ConPresion(g.puntos, g.anchos, radio, radio/20)
	return model.Trazo{Radio: redondeado(radio), Dureza: redondeado(dureza), Puntos: zona.EnTrazo(puntos)}.ConPresion(anchos)
}
