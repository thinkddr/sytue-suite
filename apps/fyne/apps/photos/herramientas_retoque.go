// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/retoque"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// # Retocar
//
// Con qué opciones trabajan clonar, corregir, el dedo y licuar, de dónde copian y el paso que sale
// de cada gesto (`useRetoque.ts`). Lo que se calcula está en `photos/retoque`, y a qué lista va,
// en `photos/arbol`.

// Las maneras de corregir y de llevar un parche, por su id del catálogo.
const (
	correctorPincel   = "pincel"
	correctorMancha   = "mancha"
	correctorParche   = "parche"
	correctorRellenar = "rellenar"
	parcheTapar       = "tapar"
	parcheCopiar      = "copiar"
	// sinArrastrar es lo que hay que llevar una mancha, en radios, para que diga de dónde copiar.
	sinArrastrar = 0.5
	// casillasDeMalla son las del lado largo de la que se enseña.
	casillasDeMalla = 48
)

// opcionesDeRetoque son las de las cuatro herramientas.
type opcionesDeRetoque struct {
	corrector, parche string
	// aMano es que de dónde copia el corrector lo dice quien edita, como al clonar; alineado, que
	// ese sitio va con el pincel de un trazo a otro, y aparte, en una capa y no en la foto.
	aMano, alineado, aparte bool
	// tonos es en cuáles se notan aclarar y oscurecer.
	tonos int
	// mandos son los que se enseñan con uno del catálogo, por su parámetro.
	mandos map[string]float64
}

func retoqueDePartida() opcionesDeRetoque {
	return opcionesDeRetoque{
		corrector: correctorPincel, parche: parcheTapar, alineado: true,
		mandos: map[string]float64{"escala": 1, "conserva": 1},
	}
}

func (t *taller) corrigiendo(como string) bool {
	return t.puesta == herramientaCorregir && t.op.corrector == como
}

// deUnSitio dice si copia de donde se le diga, y no de lo que más se parezca.
func (t *taller) deUnSitio() bool {
	switch t.puesta {
	case herramientaClonar:
		return true
	case herramientaLicuar:
		return t.queLicuar() == model.LicuarClonar
	}
	return t.corrigiendo(correctorPincel) && t.op.aMano
}

// suRadio es con el que pinta: el dedo se lleva consigo lo que tapa, y no puede con más.
func (t *taller) suRadio() float64 {
	if t.puesta == herramientaDedo {
		return min(t.radio, model.MaxRadioDedo)
	}
	return t.radio
}

// conBrocha dice si lo que se hace depende de lo que mide el pincel.
func (t *taller) conBrocha() bool {
	if uso := t.usoDePintar(); uso != nil {
		return uso.Punta
	}
	return t.herramienta().pinta && !t.corrigiendo(correctorParche) || t.puesta == herramientaOjos || t.puesta == herramientaBrocha
}

func (t *taller) olvidarOrigen() { t.origen, t.copiando, t.senyalado = nil, nil, nil }

// ---- El paso ----

// sobraRecortar dice si a ese retoque no le haría nada que lo recortara la selección: no es de los
// que se pintan, o cae entero dentro.
func (t *taller) sobraRecortar(p api.PasoReceta, k *model.Mascara) bool {
	switch {
	case !p.ConPincel() && p.Tipo != model.PasoRellenar:
		return true
	case p.Tipo == model.PasoLicuar: // se va estirando: salirse a mitad de camino le cambiaría la malla
		return false
	}
	c := &t.sel.coge
	if c.coge == nil || c.pidiendo || !reflect.DeepEqual(c.k, k) {
		return false
	}
	sitio := t.a.ed.encuadre()
	return !slices.ContainsFunc(retoque.Pinceladas(p), func(x model.Trazo) bool { return !retoque.Dentro(c.coge, sitio, x) })
}

// puesto añade un paso y dice cuál queda elegido: el retoque va en su capa, si se ha pedido y no hay
// ya una elegida.
func (t *taller) puesto(r model.Receta, p api.PasoReceta, sobre int) (model.Receta, int) {
	hondo := 0
	switch {
	case p.EsDeRetoque() && t.op.aparte && !arbol.EnRetoque(r, sobre):
		p, hondo = api.PasoReceta{Tipo: model.PasoRetoque, Pasos: []api.PasoReceta{p}}, 1
	case p.Tipo == model.PasoSeparacion: // de ella se retoca casi siempre el detalle, que es lo último
		hondo = model.Receta{Pasos: []api.PasoReceta{p}}.CuantosPasos() - 1
	}
	r, n := arbol.Anyadir(r, p, sobre)
	return r, n + hondo
}

// unoMas pone un retoque: en el paso elegido, si es de lo mismo, o en uno nuevo.
func (t *taller) unoMas(nuevo api.PasoReceta) {
	if capa := t.a.ed.elegida(); capa != nil && nuevo.Tipo != model.PasoRellenar && t.sigueEn(*capa, nuevo) {
		t.conCapa("", func(p *api.PasoReceta) { *p = retoque.ConTrazo(*p, retoque.Pinceladas(nuevo)[0]) })
		return
	}
	t.estrenar(nuevo)
}

// sigueEn dice si lo nuevo es más de ese paso: con los mismos mandos y, si se recortó, por lo mismo.
func (t *taller) sigueEn(p, nuevo api.PasoReceta) bool {
	return retoque.Mismo(p, t.recortado(nuevo)) || retoque.Mismo(p, seleccion.EnLaCapa(nuevo.Clonar(), t.a.ed.seleccionada()))
}

// origenDe es de dónde copiar para tapar un trazo, por lo que se parece lo de alrededor.
func (t *taller) origenDe(nuevo model.Trazo) punto {
	if o := origenesPara(t.enLaMesa(), nuevo); len(o) > 0 {
		return o[0]
	}
	return punto{redondeado(t.radio * 2.5), 0} // sin sitio alrededor (uno de lado a lado), de lo que haya al lado
}

// copia es un trazo de clonar o de corregir; sin decir de dónde, de lo que más se parezca.
func (t *taller) copia(tipo string, nuevo model.Trazo, de *retoque.Copiando) api.PasoReceta {
	var d punto
	var pivote *punto
	if de != nil {
		d, pivote = de.Desfase, &de.Pivote
	} else {
		d = t.origenDe(nuevo)
	}
	params := retoque.Params(t.op.mandos, tipo, pivote)
	params["dx"], params["dy"] = d[0], d[1]
	return retoque.ConTrazo(api.PasoReceta{Tipo: tipo, Params: params}, nuevo)
}

// retocado guarda lo que se acaba de pintar con una de estas.
func (t *taller) retocado(g *gesto) {
	if t.corrigiendo(correctorParche) {
		t.rodeado(g.puntos)
		return
	}
	nuevo := trazoDelGesto(g, t.suRadio(), t.dureza)
	switch {
	case !t.cabe(nuevo):
	case t.puesta == herramientaDedo:
		t.unoMas(retoque.ConTrazo(api.PasoReceta{Tipo: model.PasoDedo, Params: map[string]float64{"fuerza": t.fuerza}}, nuevo))
	case t.corrigiendo(correctorRellenar):
		t.unoMas(retoque.ConTrazo(api.PasoReceta{Tipo: model.PasoRellenar}, nuevo))
	default:
		t.unoMas(t.copia(t.puesta, nuevo, g.copiando))
	}
}

// otroOrigen prueba otro sitio del que copiar para lo corregido o lo rellenado que está elegido.
func (t *taller) otroOrigen() {
	e := t.editor()
	if e == nil {
		return
	}
	capa := e.elegida()
	switch {
	case capa == nil:
		return
	case capa.Tipo == model.PasoRellenar:
		t.conCapa("", func(p *api.PasoReceta) {
			*p = conParams(*p, map[string]float64{"semilla": math.Mod(p.Params["semilla"]+1, 1000)})
		})
		return
	}
	suyos := retoque.Pinceladas(*capa)
	if capa.Tipo != model.PasoCorregir || len(suyos) == 0 {
		return
	}
	lista := origenesPara(t.enLaMesa(), suyos[0])
	lista = lista[:min(8, len(lista))]
	if len(lista) == 0 {
		return
	}
	i := slices.Index(lista, punto{capa.Params["dx"], capa.Params["dy"]})
	otro := lista[(i+1)%len(lista)]
	t.conCapa("origen", func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{"dx": otro[0], "dy": otro[1]}) })
}

// ---- De dónde se copia ----

// apuntar dice si ese toque es el que señala de dónde copiar: el primero, y siempre con Alt. Con él,
// el corrector también copia de donde se le diga.
func (t *taller) apuntar(donde punto, otra bool) bool {
	if otra && t.corrigiendo(correctorPincel) {
		t.op.aMano = true
	}
	if !t.deUnSitio() || t.origen != nil && !otra {
		return false
	}
	t.origen, t.copiando = &punto{redondeado(donde[0]), redondeado(donde[1])}, nil
	t.a.pintarEditor()
	return true
}

// empezarACopiar es lo que copia un trazo que empieza ahí; alineado, sigue como el anterior.
func (t *taller) empezarACopiar(p punto) *retoque.Copiando {
	if !t.deUnSitio() {
		return nil
	}
	if t.copiando == nil || !t.op.alineado {
		de := retoque.Desde(*t.origen, p)
		t.copiando = &de
	}
	return t.copiando
}

// senyalar es arrastrar una mancha hasta donde copia.
func (t *taller) senyalar(g *gesto, a punto) {
	e := t.a.ed
	de, w, h := g.puntos[0], float64(e.origen().X), float64(e.origen().Y)
	g.copiando, t.senyalado = nil, nil
	if math.Hypot((a[0]-de[0])*w, (a[1]-de[1])*h) >= t.radio*sinArrastrar*max(w, h) {
		copiando := retoque.Desde(a, de)
		g.copiando, t.senyalado = &copiando, &a
	}
	t.a.pintarEncima()
}

// ---- El parche ----

// rodeado lo estrena con lo que se ha rodeado; un toque lo suelta.
func (t *taller) rodeado(puntos []punto) {
	z, hay := zonaDe(puntos, finoDeZona)
	if !hay {
		t.a.ed.elegir()
		return
	}
	if !t.cabe(z) {
		return
	}
	var de *retoque.Copiando
	if t.op.parche == parcheCopiar { // aún no se ha llevado a ningún sitio: se queda encima de sí mismo
		centro := retoque.Centro([]model.Trazo{z})
		quieto := retoque.Desde(centro, centro)
		de = &quieto
	}
	t.estrenar(t.copia(model.PasoCorregir, z, de))
}

// cogerParche dice si se ha pulsado en el elegido, o en el sitio del que copia.
func (t *taller) cogerParche(g *gesto, donde punto) bool {
	capa := t.a.ed.elegida()
	if !t.corrigiendo(correctorParche) || capa == nil || capa.Bloqueo || !retoque.EnElParche(*capa, donde) {
		return false
	}
	suyo := capa.Clonar()
	g.parche, g.puntos = &suyo, nil
	t.aprisa()
	return true
}

func (t *taller) llevarParche(g *gesto, a punto) {
	e := t.a.ed
	de := e.aFoto(g.desde)
	nuevo := retoque.Llevado(*g.parche, punto{a[0] - de[0], a[1] - de[1]}, t.op.parche == parcheCopiar)
	t.poniendo(g, arbol.Cambiar(model.Receta(e.receta), []int{e.capaElegida}, func(p *api.PasoReceta) { *p = nuevo }))
}

// aprisa hace en pequeño, hasta que se suelte, lo que cambia en cada movimiento: la foto o, si va en
// una capa, las capas.
func (t *taller) aprisa() {
	e := t.a.ed
	e.aprisa = !t.op.aparte && !arbol.EnRetoque(model.Receta(e.receta), e.capaElegida)
	e.lienzo.PonerDeprisa(true)
}

// ---- Licuar ----

// licuar empieza a hacerlo. Con los mismos mandos se sigue en el mismo paso; cambiarlos estrena otro.
func (t *taller) licuar(g *gesto) {
	e, modo := t.a.ed, t.queLicuar()
	base := api.PasoReceta{
		Tipo: model.PasoLicuar, Params: map[string]float64{"modo": float64(modo), "fuerza": t.fuerza},
		Mascara: &model.Mascara{Tipo: model.MascaraPincel},
	}
	if perfil := t.op.mandos["perfil"]; perfil > 0 {
		base.Params["perfil"] = perfil
	}
	if g.copiando != nil {
		base.Params["dx"], base.Params["dy"] = g.copiando.Desfase[0], g.copiando.Desfase[1]
	}
	base = t.recortado(base)
	if capa := e.elegida(); capa != nil && retoque.Mismo(*capa, base) {
		base, g.n = capa.Clonar(), e.capaElegida
	}
	g.base = &base
	t.aprisa()
	switch modo {
	case model.LicuarEmpujar, model.LicuarIzquierda, model.LicuarDerecha: // al moverse
	default:
		t.licuado(g)
	}
}

// licuado pone en la receta lo arrastrado hasta ahora: se ve a la vez que se mueve.
func (t *taller) licuado(g *gesto) {
	e := t.a.ed
	paso, r, n := retoque.ConTrazo(*g.base, trazoDelGesto(g, t.radio, t.dureza)), model.Receta(e.receta), g.n
	switch {
	case n >= 0:
		r = arbol.Cambiar(r, []int{n}, func(q *api.PasoReceta) { *q = paso })
	case r.CuantosPasos() < model.MaxPasos:
		r, n = t.puesto(r, paso, e.capaElegida)
	default:
		return
	}
	if r.PuntosDePincel() > model.MaxPuntosPincel {
		e.aviso = t.a.v.Traduce("editor.tooManyPoints")
		return
	}
	g.n = n
	t.poniendo(g, r)
}

// tanda son los pasos que hacen la malla que se está licuando, y el puesto del último, o −1.
func (t *taller) tanda() (pasos []api.PasoReceta, ultimo int) {
	e := t.a.ed
	capas := capasDe(e.receta)
	ultimo = -1
	for _, n := range arbol.TandaDeLicuar(model.Receta(e.receta), e.capaElegida) {
		pasos, ultimo = append(pasos, capas[n].Paso), n
	}
	return pasos, ultimo
}

// alHielo congela toda la malla, o cambia lo congelado por lo suelto.
func (t *taller) alHielo(modo float64) {
	if t.editor() == nil {
		return
	}
	paso := api.PasoReceta{Tipo: model.PasoLicuar, Params: map[string]float64{"modo": modo, "fuerza": 1}}
	if _, ultimo := t.tanda(); ultimo >= 0 {
		t.conLista(func(r model.Receta) (model.Receta, int) { return arbol.Detras(r, ultimo, paso) })
		return
	}
	t.estrenar(paso)
}

// cuantaMalla es cuánta queda.
func cuantaMalla(pasos []api.PasoReceta) float64 {
	if n := len(pasos); n > 0 && pasos[n-1].Params["modo"] == model.LicuarMalla {
		return pasos[n-1].Params["malla"]
	}
	return 1
}

// conMalla la deja en eso. La primera vez estrena el paso, y lo que siga moviéndose el mando es del
// mismo gesto.
func (t *taller) conMalla(cuanta float64) {
	e := t.editor()
	if e == nil {
		return
	}
	pasos, n := t.tanda()
	if n < 0 {
		return
	}
	r, suya := model.Receta(e.receta), map[string]float64{"malla": cuanta}
	if pasos[len(pasos)-1].Params["modo"] == model.LicuarMalla {
		r = arbol.Cambiar(r, []int{n}, func(p *api.PasoReceta) { *p = conParams(*p, suya) })
	} else {
		suya["modo"], suya["fuerza"] = model.LicuarMalla, 1
		r, n = arbol.Detras(r, n, api.PasoReceta{Tipo: model.PasoLicuar, Params: suya})
	}
	e.elegir(n)
	t.a.ponerHistorial(e.editar(api.Receta(r), "malla"+strconv.Itoa(n)))
}

// otraMalla pone encima de lo que haya los pasos de una guardada.
func (t *taller) otraMalla(pasos []api.PasoReceta) {
	t.conLista(func(r model.Receta) (model.Receta, int) {
		n := t.a.ed.capaElegida
		for _, p := range pasos {
			r, _ = arbol.Anyadir(r, p, n)
		}
		return r, n
	})
}

// mallaPuesta es la que se enseña, y de qué pasos es.
type mallaPuesta struct {
	clave string
	malla render.Malla
}

func (t *taller) mallaDe(pasos []api.PasoReceta) render.Malla {
	clave := api.Receta{Pasos: pasos}.Canonica()
	if t.malla.clave != clave || t.malla.malla.NX == 0 {
		t.malla = mallaPuesta{clave, render.MallaDe(t.enLaMesa(), pasos, casillasDeMalla)}
	}
	return t.malla.malla
}

// ---- Lo que se dibuja encima ----

// encimaDelRetoque es de dónde se copia, lo que se rodea, el parche elegido y la malla.
func (t *taller) encimaDelRetoque(s *sobreLaFoto, sitio render.Encuadre) {
	e := t.a.ed
	marca := t.origen
	if n := len(t.trazo); t.senyalado != nil {
		marca = t.senyalado
	} else if n > 0 && t.copiando != nil {
		p := retoque.Sitio(t.op.mandos, t.trazo[n-1], *t.copiando, float64(e.origen().X), float64(e.origen().Y))
		marca = &p
	}
	if marca != nil {
		s.Marca = &enElMarco(sitio, []punto{*marca})[0]
	}
	if t.verMalla && t.puesta == herramientaLicuar {
		pasos, _ := t.tanda()
		s.Malla = enLaMalla(sitio, t.mallaDe(pasos))
	}
	if !t.corrigiendo(correctorParche) {
		return
	}
	if len(t.trazo) > 1 {
		s.Lineas = append(s.Lineas, enElMarco(sitio, cerrada(t.trazo)))
		return
	}
	capa := e.elegida()
	if capa == nil {
		return
	}
	if z, hay := retoque.Parche(*capa); hay {
		borde := cerrada(puntosDe(z))
		s.Lineas = append(s.Lineas, enElMarco(sitio, borde))
		if d := (punto{capa.Params["dx"], capa.Params["dy"]}); d != (punto{}) {
			for i, p := range borde {
				borde[i] = punto{p[0] + d[0], p[1] + d[1]}
			}
			s.Punteadas = append(s.Punteadas, enElMarco(sitio, borde))
		}
	}
}

func puntosDe(t model.Trazo) []punto {
	puntos := make([]punto, len(t.Puntos)/2)
	for i := range puntos {
		puntos[i] = punto{t.Puntos[2*i], t.Puntos[2*i+1]}
	}
	return puntos
}

// cerrada es esa línea, con el primer punto otra vez al final.
func cerrada(puntos []punto) []punto { return append(slices.Clone(puntos), puntos[0]) }

// ponerMandos cambia los de lo que se copia. Girado o a otro tamaño, se empieza otra vez alrededor de
// donde se vaya a pintar.
func (t *taller) ponerMandos(nuevos map[string]float64, _ string) {
	t.ajustar(func() {
		maps.Copy(t.op.mandos, nuevos)
		_, gira := nuevos["giro"]
		if _, crece := nuevos["escala"]; gira || crece {
			t.copiando = nil
		}
	})
}
