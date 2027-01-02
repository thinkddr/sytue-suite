// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Dibujar curvas nudo a nudo
//
// El primero solo está aquí: con el segundo ya hay curva, y desde ahí cada nudo es un cambio más de su capa, que
// se deshace de uno en uno. Lo que no es dibujar —tocar un nudo, un asa o un tramo de lo que ya hay— se lo deja
// a los nodos (nudos_editor.go). Es `usePluma.ts`.

// Las maneras de dibujar de la pluma.
const (
	modoPluma = "pluma"
	modoListo = "listo"
	modoLinea = "linea"
)

// enOctavos son los rumbos por los que va un nudo con Mayús.
var enOctavos = []float64{0, 45, 90, 135}

// conLaPluma es cómo se dibuja, y lo que se está dibujando.
type conLaPluma struct {
	modo string
	// aLaElegida es que la siguiente curva va en la capa elegida, y conservar, que las que ya se han dibujado
	// siguen elegidas: sus nudos se ven y se pueden tocar.
	aLaElegida, conservar bool
	// goma es que se ve por dónde iría el tramo siguiente. relleno y linea, con qué se pinta: con una al menos.
	goma, relleno, linea bool
	dibujo               *curvaADibujar
	// va es por dónde pasa el puntero, en píxeles del marco.
	va *trazado.Punto
}

func paraLaPluma() conLaPluma { return conLaPluma{modo: modoPluma, goma: true, linea: true} }

// nudoNuevo es uno que se está poniendo, en píxeles del marco; sale es por dónde sale su asa, desde él.
type nudoNuevo struct {
	p, sale trazado.Punto
	clase   int
}

// numeros es como va en una curva, con el asa por la que se llega a él.
func (n nudoNuevo) numeros(llega trazado.Punto) []float64 {
	return []float64{float64(n.clase), n.p[0], n.p[1], llega[0], llega[1], n.sale[0], n.sale[1]}
}

func alReves(p trazado.Punto) trazado.Punto { return trazado.Punto{-p[0], -p[1]} }

// curvaADibujar es su primer nudo o, cuando ya la hay, cuál es de las de la capa elegida y por qué cabo sigue. Si
// la capa deja de ser esa, o el número de ellas, ya no se está dibujando.
type curvaADibujar struct {
	primero     *nudoNuevo
	curva       int
	alPrincipio bool
	capa, capas int
}

// cabo es el nudo por el que sigue, o −1.
func (d *curvaADibujar) cabo(v trazado.Vista) int {
	if d.curva >= len(v) || v[d.curva].Capa != 0 || v[d.curva].Cerrada {
		return -1
	}
	if c := &v[d.curva]; !d.alPrincipio {
		return c.Primero + len(c.Nudos) - 1
	}
	return v[d.curva].Primero
}

// gestoDePluma es el de poner un nudo.
type gestoDePluma struct {
	orden          ordenando
	desde, puntero trazado.Punto
	nudo           nudoNuevo
	// llega es, con Alt, el asa de llegada, que se queda como estaba.
	llega *trazado.Punto
	// pide es lo que se le pide al núcleo con el nudo como va; sin él, es el primero de una.
	pide func() trazado.Orden
	// nueva es en qué puesto de la capa va la que empieza con este, o −1 si solo sigue otra.
	nueva int
	antes *curvaADibujar
	// acaba es que al soltar se acaba la curva; cose, que se cose a la otra a la que ha llegado, y suAsa, que lo
	// que se lleva es el asa del último nudo, y no uno nuevo.
	movido, acaba, cose, suAsa bool
	falla                      bool
}

// ---- Lo que se está dibujando ----

// enMarcha es la curva que se está dibujando y el nudo por el que sigue, o −1 si aún no tiene más que el primero.
// Deshacer se la puede llevar, y elegir otra capa la deja: entonces no hay ninguna.
func (t *taller) enMarcha() (d *curvaADibujar, cabo int) {
	d = t.pluma.dibujo
	if d == nil || d.primero != nil {
		return d, -1
	}
	indices, capas := t.curvasTocadas()
	if len(indices) == 0 || indices[0] != d.capa || len(capasDe(t.a.ed.receta)) != d.capas {
		return nil, -1
	}
	if cabo = d.cabo(t.vistaDe(capas)); cabo < 0 {
		return nil, -1
	}
	return d, cabo
}

// terminarCurva la deja como está, y dice si había alguna a medias.
func (t *taller) terminarCurva() bool {
	x := &t.pluma
	if x.dibujo == nil {
		return false
	}
	d, _ := t.enMarcha()
	x.dibujo, x.va = nil, nil
	return d != nil
}

// curvaNueva es con qué empieza una: con su línea, con relleno o con los dos. La que lleva es de muestra, y su
// sitio, uno cualquiera: el núcleo no toma una capa sin él.
func (t *taller) curvaNueva() api.PasoReceta {
	p := trazado.Nueva(formaLlamada(formaLinea).paso(), t.figuras.estilo, nil)
	q := trazado.Params{"x": 0.5, "y": 0.5, "ancho": 0.4, "tinta": 0, "lineatinta": 0}
	if t.pluma.relleno {
		q["tinta"] = max(model.TintaLisa, p.Params["tinta"])
	}
	if t.pluma.linea {
		q["lineatinta"] = p.Params["lineatinta"]
	}
	return trazado.Con(p, q)
}

// conCurvaNueva cambia con qué empieza la siguiente.
func (t *taller) conCurvaNueva(como func(*api.PasoReceta)) {
	t.ajustar(func() {
		p := t.curvaNueva()
		como(&p)
		t.recordarFigura(&p, "")
		t.pluma.relleno = p.Params["tinta"] > 0
		t.pluma.linea = p.Params["lineatinta"] > 0 || !t.pluma.relleno
	})
}

// engordarLinea hace más gorda o más fina la de la forma elegida o, sin ninguna, la de la siguiente.
func (t *taller) engordarLinea(cuanto float64) {
	como := func(p *api.PasoReceta) {
		entre, grosor := model.LimiteDeTrazado(p.Figura, "grosor"), p.Params["grosor"]
		if grosor == 0 {
			grosor = grosorDePartida
		}
		*p = conParams(*p, map[string]float64{"grosor": preciso(acotado(grosor*cuanto, entre[0], entre[1]))})
	}
	switch e := t.a.ed; {
	case t.suFigura() != nil:
		t.conCapa("grosor", como)
	case e != nil && e.elegida() == nil:
		t.ajustar(func() {
			p := t.figuras.estilo
			p.Tipo = model.PasoTrazado
			como(&p)
			t.recordarFigura(&p, "")
		})
	}
}

// grosorDePartida es desde el que se engorda una línea que no tiene ninguno.
const grosorDePartida = 0.002

// ---- El gesto ----

// empezarConPluma es pulsar con ella: el nudo siguiente, el primero de otra curva, o tocar lo que ya hay.
func (t *taller) empezarConPluma(g *gesto, p punto) bool {
	if conCtrl() {
		return t.empezarConNudos(g, p, true)
	}
	x, px := &t.pluma, trazado.Punto(t.enQue().enPx(p))
	sigue, cabo := t.enMarcha()
	d := &gestoDePluma{
		orden: ordenando{clave: g.clave}, desde: px, puntero: px, nudo: nudoNuevo{p: px, clase: model.NudoPico},
		nueva: -1, antes: sigue,
	}
	if x.modo == modoListo {
		d.nudo.clase = model.NudoListo
	}
	switch {
	case sigue == nil:
		if t.tocarLoQueHay(g, p, px) {
			return t.gesto != nil
		}
		t.primerNudo(d, px)
	case sigue.primero != nil:
		t.empezarCurva(d, *sigue.primero)
	default:
		t.siguienteNudo(d, sigue, cabo)
	}
	x.va, g.pluma, t.gesto = nil, d, g
	t.ponerNudo(d)
	t.a.pintarEditor()
	return true
}

// tocarLoQueHay es, sin ninguna a medias, pulsar en un nudo, un asa o un tramo: dice si lo era. En el cabo de una
// curva abierta, se sigue por él.
func (t *taller) tocarLoQueHay(g *gesto, p punto, px trazado.Punto) bool {
	v, cuales := t.nudosALaVista()
	toque := v.Tocar(px, t.cercaDeTocar(), cuales)
	if toque.Que == trazado.TocaNudo && v.EsCabo(toque.Nudo) && !altPulsada() {
		if c, i := v.Curva(toque.Nudo); c.Capa == 0 {
			t.elegirDeLaCurva(toque.Nudo)
			t.pluma.dibujo = &curvaADibujar{
				curva: slices.IndexFunc(v, func(y trazado.CurvaALaVista) bool { return y.Primero == c.Primero }), alPrincipio: i == 0,
				capa: t.nudos.de[0], capas: len(capasDe(t.a.ed.receta)),
			}
			t.a.pintarEditor()
			return true
		}
	}
	if toque.Que == "" {
		return false
	}
	t.empezarConNudos(g, p, false)
	return true
}

// primerNudo pone el primero de una, que se pega a lo que haya cerca y a los nudos de lo demás.
func (t *taller) primerNudo(d *gestoDePluma, px trazado.Punto) {
	x := &t.pluma
	if !x.aLaElegida && !x.conservar {
		t.a.ed.elegir()
	}
	d.nudo.p = t.pegadoDeCurvas(px, nil)
	if iman := t.imanDeCurvas(&d.nudo.p); iman != nil {
		hoja := t.enQue().enHoja()
		sale, err := trazado.Ordenar(nil, hoja.W, hoja.H, trazado.Orden{Que: "pegar", En: px, Iman: iman}, t.otrasCurvas(nil)...)
		if err == nil && sale.En != nil {
			d.nudo.p = *sale.En
		}
	}
	x.dibujo = &curvaADibujar{primero: new(d.nudo)}
}

// empezarCurva hace una desde ese primer nudo hasta el que se está poniendo.
func (t *taller) empezarCurva(d *gestoDePluma, primero nudoNuevo) {
	x := &t.pluma
	indices, capas := t.curvasTocadas()
	d.nueva = 0
	enEsa := x.aLaElegida && len(indices) > 0
	if enEsa {
		d.orden.de, d.orden.en = capas[:1], indices[:1]
		for _, c := range t.vistaDe(capas) {
			if c.Capa == 0 {
				d.nueva++
			}
		}
	} else {
		d.orden.de, d.orden.estrena = []model.Paso{t.curvaNueva()}, true
		if x.conservar {
			d.orden.con = indices
		}
	}
	d.acaba = x.modo == modoLinea
	d.pide = func() trazado.Orden {
		llega := alReves(d.nudo.sale)
		if d.llega != nil {
			llega = *d.llega
		}
		return trazado.Orden{
			Que: "otra", Sola: !enEsa, Recto: t.conRumbos(), Iman: t.imanDeUno(d.nudo.p),
			Curva: &model.Curva{Nudos: append(primero.numeros(alReves(primero.sale)), d.nudo.numeros(llega)...)},
		}
	}
}

// conRumbos dice si el nudo va por los octavos. Con la pluma, eso es de su asa.
func (t *taller) conRumbos() bool { return mayusPulsada() && t.pluma.modo != modoPluma }

func (t *taller) imanDeUno(p trazado.Punto) *trazado.ImanDeNudos {
	return t.imanDeCurvas(new(t.pegadoDeCurvas(p, t.a.ed.elegidas())))
}

// siguienteNudo sigue la curva hasta donde se ha pulsado: en su primer nudo la cierra; en el cabo de otra se unen,
// y en su último nudo le quita el asa por la que salía o, arrastrando, le da otra.
func (t *taller) siguienteNudo(d *gestoDePluma, sigue *curvaADibujar, cabo int) {
	v, _ := t.nudosALaVista()
	cerca := t.cercaDeTocar()
	toque := v.Tocar(d.desde, cerca, nil)
	enUno := toque.Que == trazado.TocaNudo
	if enUno && toque.Nudo == cabo {
		asa := 1
		if sigue.alPrincipio {
			asa = 0
		}
		d.suAsa, d.nudo.p = true, nudoDe(v, cabo).P
		d.pide = func() trazado.Orden {
			n := d.nudo
			return trazado.Orden{
				Que: "asa", Cuales: []int{cabo}, Nudo: cabo, Asa: asa, Suelto: true,
				En: trazado.Punto{n.p[0] + n.sale[0], n.p[1] + n.sale[1]},
			}
		}
		return
	}
	punta, cierra := enUno && v.EsCabo(toque.Nudo), false
	if punta {
		suya, _ := v.Curva(cabo)
		otra, _ := v.Curva(toque.Nudo)
		cierra = otra == suya && len(suya.Nudos) > 2
		d.nudo.p = nudoDe(v, toque.Nudo).P
	}
	d.acaba, d.cose = punta, punta && !cierra
	d.pide = func() trazado.Orden {
		o := trazado.Orden{
			Que: "seguir", Nudo: cabo, En: d.nudo.p, Va: d.nudo.sale, Clase: d.nudo.clase, Recto: t.conRumbos(), Llega: d.llega,
		}
		if cierra {
			o.Cose = cerca
		}
		if !punta {
			o.Iman = t.imanDeUno(d.nudo.p)
		}
		return o
	}
}

// ponerNudo le pide al núcleo la curva con el nudo como va.
func (t *taller) ponerNudo(d *gestoDePluma) {
	if d.pide == nil || d.falla {
		return
	}
	if d.falla = !t.pedir(&d.orden, d.pide()); d.falla {
		t.pluma.dibujo = nil
		return
	}
	if d.nueva >= 0 {
		t.pluma.dibujo = &curvaADibujar{curva: d.nueva, capa: d.orden.en[0], capas: len(capasDe(t.a.ed.receta))}
	}
}

// seguirConPluma arrastra el nudo que se está poniendo: con la pluma, su asa; con la barra pulsada o en los demás
// modos, el nudo. Una línea se puede hacer de un tirón.
func (t *taller) seguirConPluma(d *gestoDePluma, p punto) {
	x, px := &t.pluma, trazado.Punto(t.enQue().enPx(p))
	if d.falla || !d.movido && lejosDe(px, d.desde)*t.escala() < cercaDeDibujar {
		return
	}
	if !d.movido && x.modo == modoLinea && d.pide == nil {
		t.empezarCurva(d, *x.dibujo.primero)
	}
	d.movido = true
	n := &d.nudo
	switch va := (trazado.Punto{px[0] - d.puntero[0], px[1] - d.puntero[1]}); {
	case t.a.ed.lienzo.andando.barra:
		n.p = trazado.Punto{n.p[0] + va[0], n.p[1] + va[1]}
	case x.modo == modoPluma || d.suAsa:
		d.llevarAsa(px)
	case d.pide != nil:
		n.p = px
	default:
		n.p = t.pegadoDeCurvas(px, nil)
	}
	if d.puntero = px; d.pide != nil {
		t.ponerNudo(d)
		return
	}
	x.dibujo = &curvaADibujar{primero: new(*n)}
	t.a.pintarEncima()
}

// llevarAsa saca la de salida hasta ahí, y la de llegada va al revés que ella. Con Alt, la de llegada se queda.
func (d *gestoDePluma) llevarAsa(px trazado.Punto) {
	n := &d.nudo
	if mayusPulsada() {
		px = trazado.Punto(ayudas.Recta(ayudas.Punto(n.p), ayudas.Punto(px), enOctavos))
	}
	switch {
	case !altPulsada():
		d.llega = nil
	case d.llega == nil:
		d.llega = new(alReves(n.sale))
	}
	n.sale = trazado.Punto{px[0] - n.p[0], px[1] - n.p[1]}
	if n.clase = model.NudoSuave; altPulsada() {
		n.clase = model.NudoPico
	}
}

// soltarPluma acaba de poner el nudo.
func (t *taller) soltarPluma(d *gestoDePluma) {
	t.nudos.guias = nil
	if _, cabo := t.enMarcha(); d.cose && cabo >= 0 {
		t.pedir(&ordenando{clave: d.orden.clave}, trazado.Orden{Que: "coser", Cuales: []int{cabo}})
	}
	if d.acaba {
		t.pluma.dibujo = nil
	}
}

// ---- El teclado ----

// teclaDePluma es una de las de mientras se dibuja: dice si lo era.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay cuatro con sentido.
func (t *taller) teclaDePluma(k fyne.KeyName) bool {
	d, cabo := t.enMarcha()
	if d == nil {
		return false
	}
	switch k {
	case fyne.KeyReturn, fyne.KeyEnter:
		t.terminarCurva()
	case fyne.KeyBackspace, fyne.KeyDelete:
		t.quitarElUltimo(d, cabo)
	default:
		return false
	}
	t.a.pintarEditor()
	return true
}

// quitarElUltimo nudo. De dos queda uno, que no es una curva: se vuelve a empezar por él.
func (t *taller) quitarElUltimo(d *curvaADibujar, cabo int) {
	x := &t.pluma
	if d.primero != nil {
		x.dibujo = nil
		return
	}
	v, _ := t.nudosALaVista()
	c, _ := v.Curva(cabo)
	queda, asa := c.Nudos[0], c.Nudos[0].Despues
	if d.alPrincipio {
		queda = c.Nudos[1]
		asa = queda.Antes
	}
	t.ordenarNudos(trazado.Orden{Que: "quitar", Cuales: []int{cabo}})
	if len(c.Nudos) == 2 {
		x.dibujo = &curvaADibujar{primero: &nudoNuevo{
			p: queda.P, sale: trazado.Punto{asa[0] - queda.P[0], asa[1] - queda.P[1]}, clase: queda.Clase,
		}}
	}
}
