// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/retoque"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// Las herramientas que se usan SOBRE la foto (`useHerramientas.ts`): traducen lo que hace el
// puntero a un paso de la receta. Lo que se pinta va en coordenadas de la foto de partida, así
// que recortar después no lo mueve de sitio.

const (
	herramientaMover    = "mover"
	herramientaMedir    = "medir"
	herramientaMarco    = "marco"
	herramientaLazo     = "lazo"
	herramientaVarita   = "varita"
	herramientaBrocha   = "brocha"
	herramientaObjeto   = "objeto"
	herramientaPintar   = pintando.Pintar
	herramientaBorrar   = pintando.Borrar
	herramientaBote     = pintando.Bote
	herramientaPincel   = pintando.Pincel
	herramientaClonar   = "clonar"
	herramientaCorregir = "corregir"
	herramientaDedo     = "dedo"
	herramientaLicuar   = "licuar"
	herramientaOjos     = "ojosrojos"
	herramientaGrises   = "grises"
	herramientaTexto    = "texto"
	herramientaPluma    = "pluma"
	herramientaNodos    = "nodos"
	herramientaForma    = "forma"
	// herramientaDegradado le pone uno a una forma, o estrena una que ocupa todo.
	herramientaDegradado = "degradado"
	herramientaAmpliar   = "ampliar"
)

type herramienta struct {
	id            string
	icono         iconos.Icono
	rotulo, pista string
	tecla         rune
	// pinta es que deja un trazo con su tamaño y su dureza; selecciona, que lo que hace es una
	// selección y no una capa, y retoca, que cambia la foto de debajo de ellas.
	pinta, selecciona, retoca bool
}

// herramientas son las de la barra, en su orden.
var herramientas = [...]herramienta{
	{id: herramientaMover, icono: iconos.Mano, rotulo: "editor.toolMove", tecla: 'v'},
	{id: herramientaMedir, icono: iconos.Regla, rotulo: "editor.toolMeasure", pista: "editor.measureHint", tecla: 'f'},
	{id: herramientaMarco, icono: iconos.Marquesina, rotulo: "editor.marquee", pista: "editor.marqueeHint", tecla: 'm', selecciona: true},
	{id: herramientaLazo, icono: iconos.Lazo, rotulo: "editor.lasso", pista: "editor.lassoHint", tecla: 'l', selecciona: true},
	{id: herramientaVarita, icono: iconos.Varita, rotulo: "editor.wand", pista: "editor.wandHint", tecla: 'w', selecciona: true},
	{id: herramientaBrocha, icono: iconos.PincelSeleccion, rotulo: "editor.selBrush", pista: "editor.selBrushHint", tecla: 'a', selecciona: true},
	{id: herramientaObjeto, icono: iconos.Objeto, rotulo: "editor.selObject", pista: "editor.selObjectHint", tecla: 'k', selecciona: true},
	{id: herramientaPintar, icono: iconos.Pincel, rotulo: "editor.paint", tecla: 'b', pinta: true},
	{id: herramientaBorrar, icono: iconos.Goma, rotulo: "editor.erase", tecla: 'e', pinta: true},
	{id: herramientaBote, icono: iconos.Bote, rotulo: "editor.toolBucket", tecla: 'g'},
	{id: herramientaPincel, icono: iconos.PincelAjuste, rotulo: "editor.toolBrush", tecla: 'n', pinta: true},
	{id: herramientaClonar, icono: iconos.Sello, rotulo: "editor.clone", pista: "editor.cloneHint", tecla: 's', pinta: true, retoca: true},
	{id: herramientaCorregir, icono: iconos.Tirita, rotulo: "editor.heal", pista: "editor.healHint", tecla: 'j', pinta: true, retoca: true},
	{id: herramientaDedo, icono: iconos.Dedo, rotulo: "editor.smudge", pista: "editor.smudgeHint", tecla: 'd', pinta: true, retoca: true},
	{id: herramientaLicuar, icono: iconos.Licuar, rotulo: "editor.liquify", pista: "editor.liquifyHint", tecla: 'y', pinta: true, retoca: true},
	{id: herramientaOjos, icono: iconos.OjoRojo, rotulo: "editor.redEye", pista: "editor.redEyeHint", tecla: 'o', retoca: true},
	{id: herramientaGrises, icono: iconos.Cuentagotas, rotulo: "editor.whitePicker", tecla: 'i'},
	{id: herramientaTexto, icono: iconos.Texto, rotulo: "editor.text", pista: "editor.textHint", tecla: 't'},
	{id: herramientaPluma, icono: iconos.Pluma, rotulo: "editor.pen", pista: "editor.penHint", tecla: 'p'},
	{id: herramientaNodos, icono: iconos.Nodos, rotulo: "editor.nodes", pista: "editor.nodesHint", tecla: 'A'}, // con Mayús
	{id: herramientaForma, icono: iconos.Formas, rotulo: "editor.shape", pista: "editor.shapeHint", tecla: 'u'},
	{id: herramientaDegradado, icono: iconos.Degradado, rotulo: "editor.gradient", pista: "editor.gradientToolHint", tecla: 'h'},
	{id: herramientaAmpliar, icono: iconos.Lupa, rotulo: "editor.toolZoom", pista: "editor.zoomHint", tecla: 'z'},
}

const (
	// ladoAprisa es el de la foto mientras se licúa: en ese tamaño rehacerla cabe en un
	// fotograma o dos. ladoMesa, el de la que miran la varita y el corregir.
	ladoAprisa = 720
	ladoMesa   = 512
	// radioMinimo y radioMaximo son los del tamaño del pincel, y escalonRadio, lo que lo
	// cambia cada tecla.
	radioMinimo, radioMaximo, escalonRadio = 0.002, 0.2, 1.25
)

// asaDeCapa es un punto de la capa elegida que se arrastra: dónde está en el marco y qué
// cambia llevarlo a otro.
type asaDeCapa struct {
	en    punto
	mover func(*api.PasoReceta, punto)
	// ficha es de cuál de sus puntos o sus luces es, contando desde uno; con cero, de la capa.
	ficha int
	// fuera es hacia dónde se dibuja separada de su sitio ([asaPuesta]).
	fuera punto
	// llevar es de una de la selección, y no de la capa: cómo queda al arrastrarla ahí.
	llevar func(*model.Mascara, punto) *model.Mascara
	// ajustar es de una de la herramienta, que no toca la receta.
	ajustar func(punto)
	// deLaCaja es de una de la de los nudos elegidos: cómo queda ella (nudos_editor.go).
	deLaCaja func(trazado.Params, punto) trazado.Params
	// pega es por dónde puede ir, y cómo se pega, según por dónde vaya el puntero; sin él, por donde va.
	// suelta es que no se pega a nada: las de girar.
	pega   func(punto) (punto, comoVa)
	suelta bool
	// claves son las de lo que se lleva entero tirando de ella, que es por donde se pega.
	claves []punto
}

// gesto es lo que se está haciendo con el puntero.
type gesto struct {
	desde  punto // en el marco
	puntos []punto
	// anchos es, con un lápiz que mide lo que se aprieta, la parte del radio que toca en cada punto.
	anchos []float64
	// antes es la receta al empezar, y elegida, la capa: lo que vuelve si se cancela.
	antes   api.Receta
	elegida []int
	// n es la capa en la que va dejando lo suyo, o −1 si aún no la ha estrenado.
	n     int
	clave string
	// base es, licuando, la capa a la que se suma lo arrastrado; parche, el que se está llevando,
	// tal como estaba, y copiando, de dónde copia el trazo, si se ha dicho.
	base, parche *api.PasoReceta
	copiando     *retoque.Copiando
	// mover es lo que hace el asa cogida; llevar, la de la selección, y ajustar, la de la herramienta.
	mover   func(*api.PasoReceta, punto)
	llevar  func(*model.Mascara, punto) *model.Mascara
	ajustar func(punto)
	// deLaCaja es lo que hace la de los nudos elegidos.
	deLaCaja func(trazado.Params, punto) trazado.Params
	// sel es lo de uno que selecciona, y pinta, lo de uno que pinta, si es uno de esos.
	sel   *gestoDeSeleccion
	pinta *gestoDePintar
	// forma es lo de uno que tira de una malla o de una perspectiva, y mira, cómo se miraba la vista que
	// se está girando.
	forma *gestoDeForma
	mira  *api.PasoReceta
	// figura es lo de dibujar una, o ponerle un degradado (figuras_editor.go).
	figura *gestoDeFigura
	// nudos es lo de tocar una curva, y pluma, lo de dibujarla.
	nudos *gestoDeNudos
	pluma *gestoDePluma
	// linea es la que se traza para enderezar la foto, de punta a punta.
	linea []punto
	// guia es la que se lleva, y mide, lo de medir (guias_editor.go y medir_editor.go).
	guia *guiaLlevada
	mide *gestoDeMedir
	// muestra es la que se lleva a otro sitio (muestras_editor.go).
	muestra *muestraLlevada
	// va es por dónde va lo cogido según por dónde vaya el puntero (ayudas_editor.go); nil, por ahí.
	va func(punto) punto
}

// taller son las herramientas y sus mandos. Vive en el editor abierto; los guardianes pintan
// uno sin app.
type taller struct {
	a      *App
	puesta string

	radio, dureza, fuerza float64

	borrar, verMascara bool
	pincel             string
	// suMascara es que se ha venido a pintar la de la capa elegida, y no a estrenar otra.
	suMascara bool
	sel       loSeleccionado
	pintura   loDePintar // pintura_editor.go

	color [3]float64
	modo  int
	// De retocar (herramientas_retoque.go): cómo, el sitio del que se copia —en fracciones de la foto
	// de partida—, lo que copia el último trazo, de dónde lo hará una mancha que se está arrastrando
	// y la malla de licuar, si se ve.
	op                opcionesDeRetoque
	origen, senyalado *punto
	copiando          *retoque.Copiando
	verMalla          bool
	malla             mallaPuesta
	trozo             piezaPuesta // copia_editor.go
	// pulso es cómo se está usando el lápiz (lapiz.go).
	pulso pulso
	// trazo es el que se está pintando.
	trazo  []punto
	gesto  *gesto
	gestos int
	asas   []asaDeCapa
	mesa   *image.NRGBA
	// La máscara de la capa a la vista, y de qué cobertura es.
	tapa    loQueCoge
	tinte   *image.NRGBA
	tinteDe *image.Alpha
	// vivos son los mandos que el panel conserva al rehacerse (mandos_capa.go), y suya, de qué
	// capa son los de la capa; paleta, el color que se está eligiendo; pliegue, los grupos de
	// efectos abiertos; porEnfocar, el campo del texto que se acaba de elegir.
	vivos        map[string]fyne.CanvasObject
	suya, paleta string
	pliegue      map[string]bool
	porEnfocar   *AreaFicha
	// La lista (lista_capas.go): lo que se busca, los grupos cerrados por su camino, las filas de
	// ahora, el panel que las desplaza y la capa que se está arrastrando por ella.
	buscada  model.Consulta
	cerrados map[string]bool
	filas    []filaDeCapa
	panel    *container.Scroll
	panelDe  string // lo que enseña
	barra    *container.Scroll
	enBarra  string // la herramienta que tenía puesta
	llevada  *llevada
	// De la capa elegida (inspector_capa.go): su efecto abierto y el tono de su fusión que se
	// retoca, de qué canal y si es el de lo que tapa.
	efectoAbierto, canal int
	deLaCapa             bool
	// nivel es que se va a trazar lo que tiene que quedar recto (recorte_editor.go), y tamanyos, el
	// diálogo de cambiar de tamaño, si está abierto.
	nivel    bool
	tamanyos *dialogoDeTamanyo
	// ficha es el punto, la luz o la trama abierta, o −1, y ondas, las de la foto (mandos_filtro.go).
	ficha   int
	ondas   ondasDeFoto
	forma   tocandoForma // forma_editor.go
	figuras dibujando    // figuras_editor.go
	nudos   tocandoNudos // nudos_editor.go
	pluma   conLaPluma   // pluma_editor.go
	ayuda   ayudando     // ayudas_editor.go
	// reglas son las del lienzo, si se han llegado a ver (reglas.go).
	reglas  *reglasDelLienzo
	mirando mirando // panel_vista.go
	luz     mirandoLaLuz
	pasado  loPasado // panel_historial.go
}

func nuevoTaller(a *App) *taller {
	t := &taller{
		a: a, puesta: herramientaMover, radio: 0.03, dureza: 0.4, fuerza: 0.8, sel: nuevaSeleccion(), pintura: paraPintar(),
		pincel: pincelAclarar, color: [3]float64{0.85, 0.2, 0.2}, op: retoqueDePartida(),
		vivos: map[string]fyne.CanvasObject{}, pliegue: map[string]bool{}, cerrados: map[string]bool{}, efectoAbierto: -1,
		forma: tocandoForma{ver: true, iman: true}, figuras: paraDibujar(), pluma: paraLaPluma(), ayuda: nuevasAyudas(a),
		luz: mirandoLaLuz{ganancia: 1, tono: 128}, nudos: tocandoNudos{iman: trazado.ImanDeNudos{Nudos: true}},
	}
	t.notarPresion()
	return t
}

// herramienta es la que está puesta.
func (t *taller) herramienta() herramienta {
	return herramientas[max(0, slices.IndexFunc(herramientas[:], func(h herramienta) bool { return h.id == t.puesta }))]
}

// editor es el que se puede tocar ahora, o nil.
func (t *taller) editor() *estadoEditor {
	if t.a == nil || t.a.ed == nil || !t.a.ed.editable() {
		return nil
	}
	return t.a.ed
}

// elegida es la capa de los mandos, para mirarla, o nil. activa es la misma, con la parte de su
// máscara compuesta que se retoca: es en la que se pinta y la que enseña sus asas.
func (e *estadoEditor) elegida() *api.PasoReceta { return e.laCapa(capasDe(e.receta)) }

func (e *estadoEditor) activa() *api.PasoReceta { return suParte(e.elegida(), e.parte) }

// sePinta dice si esa capa se hizo con el pincel.
func sePinta(p *api.PasoReceta) bool {
	return p != nil && p.EsCapa() && p.Mascara != nil && p.Mascara.Tipo == model.MascaraPincel
}

// seSigue dice si el pincel sigue en la capa elegida, o estrena una. Si se recortó con lo que
// estaba seleccionado y ya no es lo mismo, lo que se pinte caería fuera de su recorte.
func (t *taller) seSigue() bool {
	e := t.a.ed
	return sePinta(e.activa()) && (t.suMascara || conLaDeAhora(*e.elegida().Mascara, e.seleccionada()))
}

func conLaDeAhora(k model.Mascara, ahora *model.Mascara) bool {
	var corte model.Mascara
	if n := len(k.Partes); n > 0 && k.Partes[n-1].Op == model.OpCortar {
		corte = k.Partes[n-1]
		corte.Op = ""
	}
	if ahora == nil || seleccion.EsToda(ahora) {
		return corte.Tipo == ""
	}
	return reflect.DeepEqual(corte, seleccion.ComoMascara(*ahora))
}

// usar cambia de herramienta. Con `laSuya`, quien la pone le acaba de dar a la capa lo que la
// herramienta retoca.
func (t *taller) usar(nueva string, laSuya ...bool) {
	e := t.editor()
	if e == nil {
		return
	}
	t.a.soltarRecorte()
	t.poner(nueva, laSuya...)
	e.aviso = ""
	switch h := t.herramienta(); {
	case nueva == herramientaMover:
	case nueva == herramientaGrises: // mueve dos deslizadores: se ven moverse
		e.aviso, e.pestana = t.a.v.Traduce("editor.whiteHint"), pestanaDeAjustes
	case h.selecciona:
		e.pestana = pestanaDeSeleccion
	default:
		e.pestana = pestanaDeCapas
	}
	t.a.pintarEditor()
}

// poner la cambia sin repintar.
func (t *taller) poner(nueva string, laSuya ...bool) {
	e := t.a.ed
	t.puesta, t.trazo, t.nivel = nueva, nil, false
	t.ayuda.panel = ""
	t.ayuda.medir.olvidar()
	t.olvidarOrigen()
	t.terminarCurva()
	t.olvidarNudos()
	t.suMascara = len(laSuya) > 0 && laSuya[0]
	t.soltarLazo()
	if nueva != herramientaMover { // con otra, las asas de mover la selección estorban
		t.sel.moviendo = false
	}
	if nueva != herramientaPincel {
		t.borrar = false
	}
	// La capa se queda elegida si la herramienta va a trabajar en ella; si no, se suelta.
	h := t.herramienta()
	suya := t.suMascara || nueva == herramientaMover || nueva == herramientaMedir || nueva == herramientaAmpliar || h.selecciona || nueva != herramientaPincel && t.usoDePintar() != nil ||
		nueva == herramientaPincel && sePinta(e.activa()) ||
		h.retoca && arbol.EnRetoque(model.Receta(e.receta), e.capaElegida) || (queDibuja(nueva) || conNudos(nueva)) && t.suFigura() != nil
	if !suya {
		e.elegir()
	}
}

// elegir cambia la capa elegida.
func (t *taller) elegir(cuales ...int) { t.ajustar(func() { t.a.ed.elegir(cuales...) }) }

// ajustar cambia un mando de la herramienta y repinta el panel.
func (t *taller) ajustar(como func()) {
	if t.editor() != nil {
		como()
		t.a.pintarEditor()
	}
}

// otroPincel suelta la capa pintada: el siguiente trazo estrena una.
func (t *taller) otroPincel(id string) {
	t.ajustar(func() {
		t.pincel, t.borrar = id, false
		t.a.ed.elegir()
	})
}

// engordar cambia el tamaño del pincel o, dibujando, el de la línea (las teclas «[» y «]»).
func (t *taller) engordar(cuanto float64) {
	if queDibuja(t.puesta) || conNudos(t.puesta) {
		t.engordarLinea(cuanto)
		return
	}
	t.ajustar(func() { t.radio = redondeado(acotado(t.suRadio()*cuanto, radioMinimo, radioMaximo)) })
}

// conCapa cambia la capa elegida. Los cambios seguidos con la misma clave se deshacen juntos.
func (t *taller) conCapa(clave string, como func(*api.PasoReceta)) {
	e := t.editor()
	if e == nil {
		return
	}
	capa := e.elegida()
	if capa == nil {
		return
	}
	if capa.Bloqueo {
		t.avisar("editor.layerIsLocked")
		return
	}
	if clave != "" {
		clave = fmt.Sprintf("capa%d:%s", e.capaElegida, clave)
	}
	r := api.Receta(arbol.Cambiar(model.Receta(e.receta), []int{e.capaElegida}, como))
	t.a.ponerHistorial(e.editar(r, clave))
}

// conActiva la cambia como la enseña [estadoEditor.activa].
func (t *taller) conActiva(clave string, como func(*api.PasoReceta)) {
	if e := t.editor(); e != nil {
		if clave != "" {
			clave = fmt.Sprintf("%s-%d", clave, e.parte)
		}
		t.conCapa(clave, conParte(e.parte, como))
	}
}

// sinRecortar es lo que no se recorta por la selección: lo que se pone encima de la foto, lo que ya
// sale de ella y lo que todavía no lleva nada.
var sinRecortar = []string{model.PasoTexto, model.PasoForma, model.PasoTrazado, model.PasoImagen, model.PasoGrupo, model.PasoCopia, model.PasoRetoque}

// recortado es ese paso, solo donde esté seleccionado si es de los que se recortan.
func (t *taller) recortado(p api.PasoReceta) api.PasoReceta {
	k := t.a.ed.seleccionada()
	if k == nil || slices.Contains(sinRecortar, p.Tipo) || p.EsDeRetoque() && t.sobraRecortar(p, k) {
		return p
	}
	return seleccion.EnLaCapa(p, k)
}

// estrenar añade una capa encima de la elegida, y la deja elegida a ella. Un ajuste, solo donde
// esté seleccionado.
func (t *taller) estrenar(p api.PasoReceta) {
	if t.editor() != nil {
		t.ponerPaso(t.recortado(p))
	}
}

// ponerPaso lo añade tal como viene; el retoque, en su capa si se ha pedido.
func (t *taller) ponerPaso(p api.PasoReceta) {
	e := t.editor()
	if e == nil || model.Receta(e.receta).CuantosPasos() >= model.MaxPasos {
		return
	}
	e.pestana = pestanaDeCapas
	t.conLista(func(r model.Receta) (model.Receta, int) { return t.puesto(r, p, e.capaElegida) })
}

// anyadir estrena una capa del menú, con la herramienta de mover para colocarla. Un LUT pide
// antes su fichero, y la de otra foto, cuál.
func (t *taller) anyadir(tipo string) {
	e := t.editor()
	if e == nil {
		return
	}
	switch tipo {
	case model.PasoLUT:
		t.elegirTabla()
		return
	case model.PasoImagen, model.PasoAplicar:
		t.elegirFoto(tipo)
		return
	}
	p := capaNueva(tipo)
	if tipo == model.PasoTexto {
		p.Texto = t.a.v.Traduce("editor.text")
	}
	t.poner(herramientaMover)
	t.estrenar(p)
}

// elegirTabla estrena la capa con la tabla del fichero que se elija.
func (t *taller) elegirTabla() {
	t.delFichero(func(ruta string) func() {
		var tabla string
		datos, vale := leerHasta(ruta, render.MaxLUT)
		if vale {
			tabla, vale = render.LeerLUT(filepath.Base(ruta), datos)
		}
		return func() {
			e := t.a.ed
			switch {
			case !vale:
				t.avisar("editor.lutBad")
			case model.Receta(e.receta).PuntosDePincel()+model.PuntosDeTabla > model.MaxPuntosPincel:
				t.avisar("editor.tooManyPoints")
			default:
				p := capaNueva(model.PasoLUT)
				p.Tabla, e.aviso = tabla, ""
				t.poner(herramientaMover)
				t.estrenar(p)
			}
		}
	})
}

func (t *taller) avisar(clave string) {
	t.a.ed.aviso = t.a.v.Traduce(clave)
	t.a.pintarEditor()
}

// cabe dice si a la receta le caben esos puntos, y si no, lo avisa.
func (t *taller) cabe(nuevo model.Trazo) bool {
	if model.Receta(t.a.ed.receta).PuntosDePincel()+nuevo.Coste() <= model.MaxPuntosPincel {
		return true
	}
	t.avisar("editor.tooManyPoints")
	return false
}

// origenDe es lo que mide la foto de partida para las capas de esa receta. Da lo mismo la copia que se
// edita que la de verdad, salvo si algún paso dice cuántos píxeles tiene la foto.
func (e *estadoEditor) origenDe(r api.Receta) image.Point {
	if render.CambiaElLienzo(model.Receta(r)) {
		return e.real
	}
	return e.original.Rect.Size()
}

func (e *estadoEditor) origen() image.Point { return e.origenDe(e.receta) }

// encuadre es el de la receta de ahora.
func (e *estadoEditor) encuadre() render.Encuadre {
	return render.EncuadreDe(e.origen(), model.Receta(e.receta))
}

func (e *estadoEditor) aFoto(p punto) punto {
	x, y := e.encuadre().AFoto(p[0], p[1])
	return punto{x, y}
}

// enPequenyo es la foto con el lado largo a esa medida, o ella misma si no llega.
func enPequenyo(foto *image.NRGBA, lado int) *image.NRGBA {
	w, h := miniatura.Dimensiones(foto.Rect.Dx(), foto.Rect.Dy(), lado)
	if w >= foto.Rect.Dx() {
		return foto
	}
	menor := image.NewNRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(menor, menor.Rect, foto, foto.Rect, xdraw.Src, nil)
	return menor
}

// enLaMesa es la foto de partida, reducida.
func (t *taller) enLaMesa() *image.NRGBA {
	if t.mesa == nil {
		t.mesa = enPequenyo(t.a.ed.original, ladoMesa)
	}
	return t.mesa
}

// ---- El puntero ----

// empezar es pulsar en un punto del marco: sobre un asa de la capa elegida, o en la foto.
// Dice si hay algo que arrastrar.
func (t *taller) empezar(p punto, asa int, otra bool) bool {
	e := t.editor()
	if e == nil || e.fuente == nil {
		return false
	}
	t.gestos++
	g := &gesto{
		desde: p, antes: e.receta, elegida: e.elegidas(), n: -1,
		clave: fmt.Sprintf("gesto%d", t.gestos),
	}
	if t.nivel {
		t.gesto, g.linea = g, []punto{p, p}
		return true
	}
	switch {
	case asa >= primeraMuestra:
		return t.cogerMuestra(g, asa-primeraMuestra)
	case asa >= primeraGuia:
		return t.cogerGuia(g, asa-primeraGuia)
	case deForma(asa):
		return t.cogerForma(g, asa)
	}
	if cogida := t.cogerAsa(g, p, asa); cogida || t.puesta == herramientaMover || t.puesta == herramientaAmpliar {
		return cogida
	}
	switch t.puesta { // una curva puede salirse de la foto
	case herramientaPluma:
		return t.empezarConPluma(g, p)
	case herramientaNodos:
		return t.empezarConNudos(g, p, false)
	}
	if p[0] < 0 || p[1] < 0 || p[0] > 1 || p[1] > 1 {
		return false
	}
	if t.pulso.goma && !t.sabeQuitar() {
		t.avisarSinGoma()
		return false
	}
	if t.puesta == herramientaMedir {
		return t.empezarAMedir(g)
	}
	return t.empezarEnLaFoto(g, p, otra)
}

// empezarEnLaFoto es pulsar en ella, con una herramienta de las que la tocan.
func (t *taller) empezarEnLaFoto(g *gesto, p punto, otra bool) bool {
	donde := t.a.ed.aFoto(p)
	switch {
	case t.herramienta().selecciona:
		return t.empezarASeleccionar(g, donde)
	case t.usoDePintar() != nil:
		g.desde = t.alPintar(p)
		return t.empezarAPintar(g, otra)
	case queDibuja(t.puesta):
		t.empezarADibujar(g, p)
		return true
	case t.deUnToque(p, donde) || t.apuntar(donde, otra):
		return false
	}
	t.empezarARetocar(g, donde)
	return true
}

// empezarARetocar es pulsar con una de las que retocan la foto.
func (t *taller) empezarARetocar(g *gesto, donde punto) {
	g.sumar(donde, t.anchoDe(t.pulso.presion))
	g.copiando = t.empezarACopiar(donde)
	t.gesto = g
	switch {
	case t.puesta == herramientaLicuar:
		t.licuar(g)
	case t.cogerParche(g, donde):
	default:
		t.trazo = g.puntos
		t.a.pintarEncima()
	}
}

// cogerAsa es pulsar en una de ellas o, moviendo, en lo que sea de la capa. Las de una forma se cogen también
// mientras se dibujan.
func (t *taller) cogerAsa(g *gesto, p punto, n int) bool {
	var asa asaDeCapa
	if n >= 0 && n < len(t.asas) {
		asa = t.asas[n]
	}
	switch {
	case asa.ajustar != nil:
		g.ajustar = asa.ajustar
	case asa.deLaCaja != nil:
		if g.deLaCaja = asa.deLaCaja; !t.cogerLaCaja(g) {
			return false
		}
	case t.puesta != herramientaMover && (asa.mover == nil || !t.tiraDeFiguras()):
		return false
	case asa.llevar != nil:
		g.llevar = asa.llevar
	default:
		if g.mover = t.loDelAsa(n, p); g.mover == nil {
			return false
		}
	}
	g.va, t.gesto = t.porDondeVa(asa, n == asaDelMarco, p), g
	return true
}

// tiraDeFiguras dice si con la herramienta puesta se cogen las asas de una forma: con la de nodos, también.
func (t *taller) tiraDeFiguras() bool { return queDibuja(t.puesta) || t.puesta == herramientaNodos }

// deUnToque son las que no arrastran nada: dice si la puesta es una de esas.
func (t *taller) deUnToque(p, donde punto) bool {
	e := t.a.ed
	switch t.puesta {
	case herramientaOjos:
		t.estrenar(api.PasoReceta{Tipo: model.PasoOjosRojos, Params: map[string]float64{
			"x": acotado(redondeado(donde[0]), 0, 1), "y": acotado(redondeado(donde[1]), 0, 1), "radio": t.radio,
		}})
	case herramientaGrises:
		if r, vale := neutralizado(e.receta, colorEn(e.fuente, p)); vale {
			t.a.cambiarReceta(r)
		} else {
			t.avisar("editor.whiteDark")
		}
	case herramientaTexto:
		nuevo := conParams(capaNueva(model.PasoTexto), map[string]float64{"x": redondeado(p[0]), "y": redondeado(p[1])})
		nuevo.Texto = t.a.v.Traduce("editor.text")
		// Con el texto puesto, lo que sigue es escribirlo y moverlo, no poner otro.
		t.puesta = herramientaMover
		t.estrenar(nuevo)
	default:
		return false
	}
	return true
}

// seguir es arrastrar hasta otro punto del marco.
func (t *taller) seguir(p punto) {
	g, e := t.gesto, t.editor()
	if g == nil || e == nil {
		return
	}
	if g.va != nil {
		p = g.va(p)
	}
	switch {
	case g.guia != nil:
		t.llevarGuia(g.guia, p)
	case g.muestra != nil:
		t.llevarMuestra(g.muestra, p)
	case g.mide != nil:
		t.seguirMidiendo(g, p)
	case g.linea != nil:
		g.linea = []punto{g.desde, p}
		t.a.pintarEncima()
	case t.seguirConFiguras(g, p):
	case g.mira != nil:
		t.a.mirar(*g.mira, punto{p[0] - g.desde[0], p[1] - g.desde[1]}, true)
	case g.sel != nil:
		t.seguirSeleccionando(g, p)
	case g.pinta != nil:
		t.seguirPintando(g, p)
	case g.ajustar != nil:
		g.ajustar(p)
		t.a.pintarEncima()
	case g.llevar != nil:
		t.dejar(g.llevar(g.antes.Seleccion, p), g.clave)
	case g.mover != nil:
		t.poniendo(g, arbol.Cambiar(model.Receta(e.receta), []int{e.capaElegida}, conParte(e.parte, func(q *api.PasoReceta) { g.mover(q, p) })))
	case g.parche != nil:
		t.llevarParche(g, e.aFoto(p))
	case t.corrigiendo(correctorMancha):
		t.senyalar(g, e.aFoto(p))
	default:
		t.recorrer(g, p)
		if g.base != nil {
			t.licuado(g)
			return
		}
		t.trazo = g.puntos
		t.a.pintarEncima()
	}
}

// seguirConFiguras es lo de las mallas, las formas y sus nudos.
func (t *taller) seguirConFiguras(g *gesto, p punto) bool {
	switch {
	case g.forma != nil:
		t.llevarForma(g, p)
	case g.figura != nil:
		t.seguirDibujando(g, p)
	case g.deLaCaja != nil:
		t.llevarLaCaja(g, p)
	case g.nudos != nil:
		t.seguirConNudos(g.nudos, p)
	case g.pluma != nil:
		t.seguirConPluma(g.pluma, p)
	default:
		return false
	}
	return true
}

// laDeTecla es la que se pone con esa letra, o nil. La de los nodos es otra con Mayús.
func laDeTecla(r rune) *herramienta {
	for _, cual := range [...]rune{r, unicode.ToLower(r)} {
		if i := slices.IndexFunc(herramientas[:], func(h herramienta) bool { return h.tecla == cual }); i >= 0 {
			return &herramientas[i]
		}
	}
	return nil
}

// poniendo deja en la receta lo que lleva hecho el gesto, y elegida la capa que ha estrenado.
func (t *taller) poniendo(g *gesto, r model.Receta) {
	e := t.a.ed
	if g.n >= 0 {
		e.elegir(g.n)
	}
	t.a.ponerHistorial(e.editar(api.Receta(r), g.clave))
}

// acabar olvida el gesto y devuelve el que era, o nil si no había o ya no se puede editar: se
// puede guardar con el teclado a mitad de un arrastre, y lo hecho hasta ahí es lo que queda.
func (t *taller) acabar() *gesto {
	g := t.gesto
	t.gesto, t.trazo, t.senyalado, t.pintura.cuerda = nil, nil, nil, nil
	t.despegar()
	if g == nil || t.a.ed == nil {
		return nil
	}
	t.a.ed.aprisa = false
	t.a.ed.lienzo.PonerDeprisa(false)
	if t.editor() == nil {
		t.a.pintarEditor()
		return nil
	}
	return g
}

// soltar acaba el gesto.
func (t *taller) soltar() {
	g := t.acabar()
	if g == nil {
		return
	}
	switch {
	case g.guia != nil:
		t.dejarGuia(g.guia)
	case g.muestra != nil:
		t.dejarMuestra(g.muestra)
	case g.mide != nil:
		t.ayuda.medir.aMedias = !g.mide.movido
	case g.linea != nil:
		t.nivelada(g.linea[0], g.linea[1])
	case g.forma != nil:
		t.soltarForma(g)
		return
	case g.figura != nil:
		t.soltarFigura(g)
		return
	case g.nudos != nil:
		t.soltarNudos(g.nudos)
	case g.pluma != nil:
		t.soltarPluma(g.pluma)
	case g.mira != nil:
		t.a.mirarBien()
	case g.sel != nil:
		t.soltarSeleccionando(g)
	case g.pinta != nil:
		t.soltarPintando(g)
	case g.ajustar != nil || g.mover != nil || g.llevar != nil || g.base != nil || g.parche != nil:
	default:
		t.retocado(g)
	}
	t.a.pintarEditor()
}

// anular deja todo como estaba al empezar.
func (t *taller) anular() {
	g := t.acabar()
	if g == nil {
		return
	}
	e := t.a.ed
	t.pintura.toque = nil
	if g.mira != nil {
		t.a.mirarA(*g.mira, false)
		return
	}
	if g.guia != nil || g.mide != nil || g.muestra != nil { // no han tocado nada todavía
		t.ayuda.medir.olvidar()
		t.a.pintarEditor()
		return
	}
	e.elegir(g.elegida...)
	t.anularCurva(g)
	if g.sel != nil || g.llevar != nil {
		t.seleccionar(g.antes.Seleccion, g.clave)
		t.a.pintarEditor()
		return
	}
	t.a.ponerHistorial(e.editar(g.antes, g.clave))
}

// ---- Las asas de la capa elegida ----

// loDelAsa es qué cambia arrastrar esa asa, o nil si no hay ninguna.
func (t *taller) loDelAsa(asa int, desde punto) func(*api.PasoReceta, punto) {
	capa := t.a.ed.elegida()
	switch {
	case capa == nil || capa.Bloqueo:
	case asa == asaDelMarco:
		if llevar := t.desdeAqui(*capa); llevar != nil {
			return func(p *api.PasoReceta, hasta punto) { llevar(p, punto{hasta[0] - desde[0], hasta[1] - desde[1]}) }
		}
	case asa >= 0 && asa < len(t.asas):
		if n := t.asas[asa].ficha; n > 0 {
			t.ficha = n - 1
		}
		return t.asas[asa].mover
	}
	return nil
}

func ponerSitio(p *api.PasoReceta, x, y float64) {
	entre := [2]float64{-1, 2}
	switch p.Tipo {
	case model.PasoImagen:
		entre = model.LimiteDeImagen("x")
	case model.PasoTrazado:
		entre = model.LimiteDeTrazado(p.Figura, "x")
	}
	*p = conParams(*p, map[string]float64{"x": preciso(acotado(x, entre[0], entre[1])), "y": preciso(acotado(y, entre[0], entre[1]))})
}

// empujar mueve la capa con las flechas del teclado, o mira a otro lado.
func (t *taller) empujar(dx, dy float64) {
	if t.a.ed.seMira() {
		// Más de prisa, y al revés: se va hacia donde dice la flecha, y no tirando de la foto.
		t.a.mirar(t.a.ed.deFrente.paso, punto{-5 * dx, -5 * dy}, false)
		return
	}
	t.conCapa("sitio", func(p *api.PasoReceta) {
		if llevar := t.desdeAqui(*p); llevar != nil {
			llevar(p, punto{dx, dy})
		}
	})
}

// conCentro son las que se hacen alrededor de un punto del marco.
func conCentro(tipo string) bool {
	return tipo == model.PasoRadial || tipo == model.PasoDeformar || tipo == model.PasoEspejos
}

// copiaDeSitio son los que ponen encima algo de otro sitio de la foto.
func copiaDeSitio(tipo string) bool { return tipo == model.PasoClonar || tipo == model.PasoCorregir }

// asasDe son las de una capa: las de su máscara, su centro, la esquina de una forma o de dónde copia.
func asasDe(capa api.PasoReceta, en render.Encuadre, origen image.Point) (asas []asaDeCapa) {
	aMarco := func(p punto) punto {
		x, y := en.AMarco(p[0], p[1])
		return punto{x, y}
	}
	aFoto := func(p punto) punto {
		x, y := en.AFoto(p[0], p[1])
		return punto{redondeado(x), redondeado(y)}
	}
	if conCentro(capa.Tipo) {
		asas = append(asas, asaDeCapa{en: punto{capa.Params["x"], capa.Params["y"]}, mover: func(p *api.PasoReceta, a punto) { ponerSitio(p, a[0], a[1]) }})
	}
	asas = append(append(asas, asasDeFichas(capa)...), asasDeProfundidad(capa, en)...)
	if copiaDeSitio(capa.Tipo) {
		de := retoque.Centro(retoque.Pinceladas(capa))
		asas = append(asas, asaDeCapa{en: aMarco(punto{de[0] + capa.Params["dx"], de[1] + capa.Params["dy"]}), mover: func(p *api.PasoReceta, a punto) {
			x, y := en.AFoto(a[0], a[1])
			*p = conParams(*p, map[string]float64{"dx": redondeado(acotado(x-de[0], -1, 1)), "dy": redondeado(acotado(y-de[1], -1, 1))})
		}})
	}
	if capa.Tipo == model.PasoForma {
		q := capa.Params
		asas = append(asas, asaDeCapa{en: punto{q["x"] + q["ancho"], q["y"] + q["alto"]}, mover: func(p *api.PasoReceta, a punto) {
			*p = conParams(*p, map[string]float64{
				"ancho": preciso(acotado(a[0]-p.Params["x"], -1, 2)), "alto": preciso(acotado(a[1]-p.Params["y"], -1, 2)),
			})
		}, pega: deMarcoAMarco(punto{q["x"], q["y"]})})
	}
	if capa.Mascara == nil {
		return asas
	}
	k := capa.Mascara
	enMascara := func(desde punto, params func(q map[string]float64, a punto) map[string]float64) asaDeCapa {
		return asaDeCapa{en: aMarco(desde), mover: func(p *api.PasoReceta, a punto) {
			if p.Mascara != nil {
				*p = conParamsDeMascara(*p, params(p.Mascara.Params, aFoto(a)))
			}
		}}
	}
	switch k.Tipo {
	case model.MascaraLineal:
		return append(asas,
			enMascara(punto{k.Params["x0"], k.Params["y0"]}, func(_ map[string]float64, a punto) map[string]float64 {
				return map[string]float64{"x0": a[0], "y0": a[1]}
			}),
			enMascara(punto{k.Params["x1"], k.Params["y1"]}, func(_ map[string]float64, a punto) map[string]float64 {
				return map[string]float64{"x1": a[0], "y1": a[1]}
			}))
	case model.MascaraRadial:
		k := elipseDeMascara(k.Params, en, origen)
		for i, desde := range k.asas() {
			asas = append(asas, enMascara(desde, func(q map[string]float64, a punto) map[string]float64 {
				return elipseDeMascara(q, en, origen).con(i, a)
			}))
		}
	}
	return asas
}

// elipse es una con sus radios en partes del lado largo; k es lo que mide él a lo ancho y a lo
// alto de donde está puesta.
type elipse struct {
	x, y, rx, ry, angulo float64
	k                    punto
}

// elipseDeMascara es la de una máscara radial, en fracciones de la foto.
func elipseDeMascara(q map[string]float64, en render.Encuadre, origen image.Point) elipse {
	return elipse{q["x"], q["y"], q["rx"], q["ry"], q["angulo"], punto{en.Largo() / float64(origen.X), en.Largo() / float64(origen.Y)}}
}

// en es el punto (u, v) desde su centro, girado con ella.
func (e elipse) en(u, v float64) punto {
	sen, cos := math.Sincos(e.angulo * math.Pi / 180)
	return punto{e.x + (u*cos-v*sen)*e.k[0], e.y + (u*sen+v*cos)*e.k[1]}
}

// asas son su centro y dos extremos: el que además la gira y el otro.
func (e elipse) asas() [3]punto { return [...]punto{e.en(0, 0), e.en(e.rx, 0), e.en(0, e.ry)} }

// con es lo que cambia en ella al llevar un asa a otro sitio.
func (e elipse) con(asa int, a punto) map[string]float64 {
	if asa == 0 {
		return map[string]float64{"x": a[0], "y": a[1]}
	}
	u, v := (a[0]-e.x)/e.k[0], (a[1]-e.y)/e.k[1]
	lejos := redondeado(acotado(math.Hypot(u, v), 0.01, 2))
	if asa == 2 {
		return map[string]float64{"ry": lejos}
	}
	return map[string]float64{"rx": lejos, "angulo": redondeado(math.Atan2(v, u) * 180 / math.Pi)}
}

func (e elipse) borde() []punto {
	const lados = 64
	borde := make([]punto, lados+1)
	for i := range borde {
		sen, cos := math.Sincos(float64(i) / lados * 2 * math.Pi)
		borde[i] = e.en(e.rx*cos, e.ry*sen)
	}
	return borde
}

func conParamsDeMascara(p api.PasoReceta, params map[string]float64) api.PasoReceta {
	p = p.Clonar()
	k := *p.Mascara
	k.Params = conParams(api.PasoReceta{Params: k.Params}, params).Params
	p.Mascara = &k
	return p
}

// mascaraNueva es con qué empieza cada una, en el centro de lo que se ve.
func (t *taller) mascaraNueva(tipo string) *model.Mascara {
	e := t.a.ed
	k := &model.Mascara{Tipo: tipo}
	en := func(x, y float64) punto {
		p := e.aFoto(punto{x, y})
		return punto{redondeado(p[0]), redondeado(p[1])}
	}
	switch tipo {
	case model.MascaraLineal:
		a, b := en(0.5, 0.3), en(0.5, 0.7)
		k.Params = map[string]float64{"x0": a[0], "y0": a[1], "x1": b[0], "y1": b[1]}
	case model.MascaraRadial:
		c, sitio := en(0.5, 0.5), e.encuadre()
		ancho, alto := sitio.LargoEnElMarco()
		r := redondeado(0.3 / max(ancho, alto))
		k.Params = map[string]float64{"x": c[0], "y": c[1], "rx": r, "ry": r, "angulo": 0, "difuminado": 0.5}
	case model.MascaraLuces:
		k.Params = map[string]float64{"min": 0.6, "max": 1, "suavidad": 0.3}
	case model.MascaraColor:
		k.Params = map[string]float64{"tono": 210, "amplitud": 40, "suavidad": 0.4}
	case model.MascaraMuestra:
		k.Params = map[string]float64{"r": 0.3, "g": 0.5, "b": 0.8, "modelo": 2, "tolerancia": 0.15, "suavidad": 0.3}
	case model.MascaraCanal:
		k.Params = map[string]float64{"canal": 0}
	case model.MascaraBanda:
		k.Params = map[string]float64{"fino": 0.001, "grueso": 0.006, "cantidad": 6}
	}
	return k
}

// ponerMascara cambia el tipo de la de la capa elegida; la de pincel, para pintarla.
func (t *taller) ponerMascara(tipo string) {
	e := t.editor()
	if e == nil || e.elegida() == nil {
		return
	}
	if ya := e.elegida().Mascara; ya != nil && ya.Tipo == tipo {
		t.paraLaMascara(tipo)
		return
	}
	var k *model.Mascara
	if slices.ContainsFunc(catalogo().Mascaras[1:], func(m conRotulo) bool { return m.ID == tipo }) {
		k = t.mascaraNueva(tipo)
	}
	t.conCapa("", func(p *api.PasoReceta) {
		if tipo == model.MascaraCompuesta && p.Mascara != nil && p.Mascara.Tipo != tipo {
			k.Partes = []model.Mascara{*p.Mascara} // la que había es la primera de la compuesta
		}
		p.Mascara = k
	})
	t.paraLaMascara(tipo)
}

// paraLaMascara deja puesta la herramienta con que se retoca una de ese tipo.
func (t *taller) paraLaMascara(tipo string) {
	if tipo == model.MascaraPincel {
		t.usar(herramientaPincel, true)
	} else {
		t.usar(herramientaMover)
	}
}

// colorEn es el de la foto, sin ajustes, alrededor de un punto del marco.
func colorEn(foto *image.NRGBA, p punto) (c [3]float64) {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	lado := max(1, int(math.Round(float64(max(w, h))/300)))
	entre := func(v float64, tope int) int { return min(max(0, tope-lado), max(0, int(math.Floor(v)))) }
	x0, y0 := entre(p[0]*float64(w)-float64(lado)/2, w), entre(p[1]*float64(h)-float64(lado)/2, h)
	trozo := image.Rect(x0, y0, x0+lado, y0+lado).Intersect(foto.Rect)
	for y := trozo.Min.Y; y < trozo.Max.Y; y++ {
		for x := trozo.Min.X; x < trozo.Max.X; x++ {
			for i := range c {
				c[i] += float64(foto.Pix[foto.PixOffset(x, y)+i]) / 255 / float64(trozo.Dx()*trozo.Dy())
			}
		}
	}
	return c
}

// ---- Lo que se dibuja encima ----

// encima es lo que toca dibujar sobre la foto con esta herramienta y esta capa
// (`SobreLaMesa.tsx`), en fracciones del marco.
func (t *taller) encima() sobreLaFoto {
	e := t.a.ed
	var s sobreLaFoto
	t.asas, t.forma.tiradores = nil, nil
	if e == nil || e.original == nil {
		return s
	}
	t.seguirLasTocadas(e)
	if p := e.elegida(); p != nil && p.Tipo == model.PasoTrazado {
		t.recordarFigura(p, cualForma(p))
	}
	s.Ayudas, s.Medidas, s.Muestras = t.ayudasPuestas(), t.medidasPuestas(), t.muestrasPuestas()
	if e.recortando {
		return s
	}
	if t.nivel { // sola: lo demás, encima, no la dejaría ver
		if s.Activa = true; t.gesto != nil {
			s.Lineas = [][]punto{t.gesto.linea}
		}
		return s
	}
	sitio, h, capa := e.encuadre(), t.herramienta(), e.activa()
	largo, _ := sitio.LargoEnElMarco()
	s.Activa = t.puesta != herramientaMover && t.puesta != herramientaAmpliar
	s.Radio = t.suRadio() * largo
	if s.Pincel = t.conBrocha(); h.pinta {
		s.Dureza = t.dureza
	}
	if len(t.trazo) > 0 && !h.selecciona && !t.corrigiendo(correctorParche) {
		s.Trazo = enElMarco(sitio, t.trazo)
		if g := t.gesto; g != nil {
			s.Anchos = g.anchos
		}
	}
	t.encimaDeLaSeleccion(&s, sitio)
	t.encimaDelRetoque(&s, sitio)
	t.encimaDeLaPintura(&s, sitio)
	if capa != nil {
		t.encimaDeLaCapa(&s, *capa, sitio)
	}
	t.encimaDeLosNudos(&s)
	if e.seMira() && t.puesta == herramientaMover {
		s.Mirando = t.a.v.Traduce("editor.lookAround")
	}
	return s
}

// tiraDe dice si con la herramienta puesta se tira de las asas de la capa. De una curva se tocan sus nudos.
func (t *taller) tiraDe(capa *api.PasoReceta) bool {
	if t.puesta == herramientaMover {
		return true
	}
	return capa.Tipo == model.PasoTrazado && t.tiraDeFiguras() && (t.puesta != herramientaNodos || capa.Figura != "")
}

// encimaDeLaCapa pone lo de la elegida: su máscara, sus líneas, sus asas y su marco.
func (t *taller) encimaDeLaCapa(s *sobreLaFoto, capa api.PasoReceta, sitio render.Encuadre) {
	e := t.a.ed
	origen := e.origen()
	if t.verMascara && capa.Mascara != nil {
		s.Mascara = t.tenida(e.elegida().Mascara) // entera: es lo que tapa
	}
	if capa.Bloqueo {
		return
	}
	if k := capa.Mascara; k != nil {
		for _, l := range guiasDe(k, sitio, origen) {
			s.Lineas = append(s.Lineas, enElMarco(sitio, l))
		}
	}
	if t.asas != nil || !t.tiraDe(&capa) { // si las hay, son de la selección, que se está llevando a otro sitio
		return
	}
	asas := asasDe(capa, sitio, origen)
	ancho, alto := sitio.Medidas()
	switch capa.Tipo {
	case model.PasoTexto, model.PasoForma:
		s.Marco = marcoDe(capa, ancho, alto)
	case model.PasoTrazado:
		asas = t.encimaDeLaFigura(s, &capa, asas)
	case model.PasoImagen:
		if suya, hay := e.otras.medida(capa); hay {
			s.Marco = marcoDeImagen(capa, ancho, alto, suya)
			asas = append(asasDeImagen(capa, ancho, alto, suya), asas...)
		}
	case model.PasoCopia:
		if z, hay := t.piezaDe(capa); hay { // ya trae su línea; el marco es de lo que se tira
			w, h := e.medidas()
			x, y := sitio.AMarco(deLaPieza(capa, w, h, z))
			s.Marco = &marcoDeCapa{X: x, Y: y}
			var borde []punto
			asas, borde = asasDeCopia(capa, sitio, w, h, z)
			s.Lineas = append(s.Lineas, borde)
		}
	}
	if s.Marco != nil {
		s.Marco.Nombre = t.a.v.Traduce("editor.layerFrame", i18n.Vars{"name": nombreDeCapa(t.a.v, capa)})
	}
	t.asas = asas
	s.Asas = t.asasPuestas()
	s.Lineas = append(s.Lineas, guiasDeCapa(capa, sitio)...)
	if capa.Tipo == model.PasoMalla || capa.Tipo == model.PasoPlanos || capa.Tipo == model.PasoProyeccion {
		t.encimaDeLaForma(s, capa)
	}
}

func (t *taller) asasPuestas() []asaPuesta {
	puestas := make([]asaPuesta, len(t.asas))
	for i, a := range t.asas {
		puestas[i] = asaPuesta{En: a.en, Suya: a.ficha > 0 && a.ficha == t.ficha+1, Fuera: a.fuera}
	}
	return puestas
}

// enElMarco lleva unos puntos de la foto a lo que se ve.
func enElMarco(en render.Encuadre, puntos []punto) []punto {
	r := make([]punto, len(puntos))
	for i, p := range puntos {
		r[i][0], r[i][1] = en.AMarco(p[0], p[1])
	}
	return r
}

// guiasDe son las líneas de una máscara, en la foto: por dónde va el degradado.
func guiasDe(k *model.Mascara, en render.Encuadre, origen image.Point) [][]punto {
	switch k.Tipo {
	case model.MascaraLineal:
		return [][]punto{{{k.Params["x0"], k.Params["y0"]}, {k.Params["x1"], k.Params["y1"]}}}
	case model.MascaraRadial:
		return [][]punto{elipseDeMascara(k.Params, en, origen).borde()}
	}
	return nil
}

// tenida es la máscara a la vista, en rojo; mientras se calcula la de ahora, la anterior.
func (t *taller) tenida(k *model.Mascara) *image.NRGBA {
	coge := t.cobertura(&t.tapa, model.Receta(t.a.ed.receta), t.laMirada(), k)
	if coge != t.tinteDe {
		if t.tinte, t.tinteDe = nil, coge; coge != nil {
			t.tinte = render.MascaraALaVista(coge)
		}
	}
	return t.tinte
}

// marcoDe es el sitio de un texto o una forma en el marco, y sus grados.
func marcoDe(p api.PasoReceta, ancho, alto float64) *marcoDeCapa {
	q := p.Params
	if p.Tipo == model.PasoTexto {
		w, h := render.MedidaDelTexto(p, alto)
		w, h = w/ancho, h/alto
		return &marcoDeCapa{X: q["x"] - w/2, Y: q["y"] - h/2, Ancho: w, Alto: h, Grados: q["angulo"]}
	}
	return &marcoDeCapa{
		X: min(q["x"], q["x"]+q["ancho"]), Y: min(q["y"], q["y"]+q["alto"]),
		Ancho: math.Abs(q["ancho"]), Alto: math.Abs(q["alto"]),
	}
}

// textoLimpio es lo escrito en una capa de texto sin caracteres de control. Vacío no es un
// texto que se pueda guardar: se queda un espacio.
func textoLimpio(s string) string {
	letras := []rune(strings.Map(func(r rune) rune {
		if r != '\n' && (r < 0x20 || r >= 0x7f && r < 0xa0) {
			return -1
		}
		return r
	}, s))
	if s = string(letras[:min(len(letras), model.MaxTexto)]); s == "" {
		return " "
	}
	return s
}
