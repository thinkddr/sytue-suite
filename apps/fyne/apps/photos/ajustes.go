// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"maps"
	"math"
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que los mandos del editor hacen con la receta
//
// Enderezar, filtros, deshacer y rehacer, copiar y pegar ajustes, y el lote que se puede
// repetir. Todo son recetas que entran y salen, sin tocar ni una foto. La web hace lo
// mismo en `editor/ajustes.ts` y `lib/recetasEnLote.ts`, con los mismos casos
// (`testdata/edicion.json`).

// Ajuste es un paso que es UN deslizador: qué parámetro mueve y con qué va el resto. El
// mismo paso con máscara, fusión u opacidad ya no es el deslizador, es una capa.
type Ajuste struct {
	Tipo, Clave string
	Mueve       string
	Resto       map[string]float64
	Min, Max    float64
	Grupo       int
}

// Los grupos del panel, en su orden (`GRUPOS_DE_AJUSTES` de la web).
const (
	grupoLuz = iota
	grupoColor
	grupoDetalle
	grupoEfectos
	grupoLente
	grupoGeometria
)

// Ajustes son los deslizadores de color, en el orden del panel (`AJUSTES` y
// `GRUPOS_DE_AJUSTES` de la web).
var Ajustes = [...]Ajuste{
	{api.PasoExposicion, "editor.exposure", "valor", nil, -5, 5, grupoLuz},
	{api.PasoContraste, "editor.contrast", "valor", nil, -1, 1, grupoLuz},
	{model.PasoLuces, "editor.highlights", "valor", nil, -1, 1, grupoLuz},
	{model.PasoSombras, "editor.shadows", "valor", nil, -1, 1, grupoLuz},
	{model.PasoBlancos, "editor.whites", "valor", nil, -1, 1, grupoLuz},
	{model.PasoNegros, "editor.blacks", "valor", nil, -1, 1, grupoLuz},
	{api.PasoTemperatura, "editor.temperature", "valor", nil, -1, 1, grupoColor},
	{model.PasoTinte, "editor.tint", "valor", nil, -1, 1, grupoColor},
	{model.PasoIntensidad, "editor.vibrance", "valor", nil, -1, 1, grupoColor},
	{api.PasoSaturacion, "editor.saturation", "valor", nil, -1, 1, grupoColor},
	{model.PasoClaridad, "editor.clarity", "valor", nil, -1, 1, grupoDetalle},
	{model.PasoTextura, "editor.texture", "valor", nil, -1, 1, grupoDetalle},
	{model.PasoNeblina, "editor.dehaze", "valor", nil, -1, 1, grupoDetalle},
	{model.PasoNitidez, "editor.sharpen", "cantidad", map[string]float64{"radio": 0.0015, "umbral": 0.1}, 0, 3, grupoDetalle},
	{model.PasoRuido, "editor.denoise", "valor", nil, 0, 1, grupoDetalle},
	{model.PasoVineta, "editor.vignette", "valor", map[string]float64{"radio": 0.4, "suavidad": 0.6}, -1, 1, grupoEfectos},
	{model.PasoGrano, "editor.grain", "valor", map[string]float64{"tamanyo": 1.5}, 0, 1, grupoEfectos},
}

// Deslizadores son los cuatro de siempre: los que llevan los filtros y los que ajusta Sytue
// AI, en el orden de `DESLIZADORES` de la web.
var Deslizadores = [...]string{api.PasoExposicion, api.PasoContraste, api.PasoSaturacion, api.PasoTemperatura}

func ajusteDe(tipo string) (Ajuste, bool) {
	i := slices.IndexFunc(Ajustes[:], func(a Ajuste) bool { return a.Tipo == tipo })
	if i < 0 {
		return Ajuste{}, false
	}
	return Ajustes[i], true
}

// valorDe es el valor vigente de un deslizador: el ÚLTIMO paso de su tipo, o 0.
func valorDe(r api.Receta, tipo string) float64 {
	a, _ := ajusteDe(tipo)
	for _, p := range slices.Backward(r.Pasos) {
		if p.Tipo == tipo && arbol.EsAjuste(p) {
			return p.Params[a.Mueve]
		}
	}
	return 0
}

// conValor sustituye (o añade) el paso de ese deslizador, el último de los suyos y siempre
// por debajo de las capas: subir la exposición no aclara el texto que se puso encima. A 0 se
// quita: no ensucia la receta.
func conValor(r api.Receta, tipo string, valor float64) api.Receta {
	c := r.Clonar()
	c.Pasos = slices.DeleteFunc(c.Pasos, func(p api.PasoReceta) bool { return p.Tipo == tipo && arbol.EsAjuste(p) })
	a, hay := ajusteDe(tipo)
	if valor == 0 || !hay {
		return c
	}
	params := map[string]float64{a.Mueve: valor}
	maps.Copy(params, a.Resto)
	donde := slices.IndexFunc(c.Pasos, func(p api.PasoReceta) bool { return p.EsCapa() && !arbol.EsAjuste(p) })
	if donde < 0 {
		donde = len(c.Pasos)
	}
	c.Pasos = slices.Insert(c.Pasos, donde, api.PasoReceta{Tipo: tipo, Params: params})
	return c
}

// ultimoValor es ese parámetro del último paso de ese tipo, o 0.
func ultimoValor(r api.Receta, tipo, param string) float64 {
	for _, p := range slices.Backward(r.Pasos) {
		if p.Tipo == tipo {
			return p.Params[param]
		}
	}
	return 0
}

// conUnico pone el único paso de un tipo, que cambia EN SU SITIO y no pasa al final como los
// de color: si después se recortó, moverlo cambiaría qué trozo queda dentro del recorte. Con
// nil se quita.
func conUnico(r api.Receta, tipo string, params map[string]float64) api.Receta {
	c := r.Clonar()
	es := func(p api.PasoReceta) bool { return p.Tipo == tipo }
	donde := slices.IndexFunc(c.Pasos, es)
	c.Pasos = slices.DeleteFunc(c.Pasos, es)
	if params == nil {
		return c
	}
	if donde < 0 {
		donde = len(c.Pasos)
	}
	c.Pasos = slices.Insert(c.Pasos, donde, api.PasoReceta{Tipo: tipo, Params: params})
	return c
}

// gradosDe son los grados que se ha enderezado la foto, o 0.
func gradosDe(r api.Receta) float64 { return ultimoValor(r, api.PasoEnderezar, "grados") }

// conGrados endereza `grados`; a 0 se quita.
func conGrados(r api.Receta, grados float64) api.Receta {
	if grados == 0 {
		return conUnico(r, api.PasoEnderezar, nil)
	}
	return conUnico(r, api.PasoEnderezar, map[string]float64{"grados": grados})
}

// Los dos ejes de la perspectiva, que son los dos parámetros de un solo paso.
const (
	ejeVertical   = "vertical"
	ejeHorizontal = "horizontal"
)

func perspectivaDe(r api.Receta, eje string) float64 {
	return ultimoValor(r, model.PasoPerspectiva, eje)
}

// conPerspectiva cambia un eje y conserva el otro; con los dos a 0 el paso se quita.
func conPerspectiva(r api.Receta, eje string, valor float64) api.Receta {
	params := map[string]float64{ejeVertical: perspectivaDe(r, ejeVertical), ejeHorizontal: perspectivaDe(r, ejeHorizontal)}
	params[eje] = valor
	if params[ejeVertical] == 0 && params[ejeHorizontal] == 0 {
		params = nil
	}
	return conUnico(r, model.PasoPerspectiva, params)
}

// lenteDe es lo que se corrige de la lente en ese mando, o 0.
func lenteDe(r api.Receta, que string) float64 { return ultimoValor(r, model.PasoLente, que) }

// conLente cambia uno y conserva los demás, que son los parámetros del mismo paso; con todos
// a 0 el paso se quita.
func conLente(r api.Receta, que string, valor float64) api.Receta {
	params, alguno := map[string]float64{}, false
	for _, l := range catalogo().Lente {
		params[l.ID] = lenteDe(r, l.ID)
		if l.ID == que {
			params[l.ID] = valor
		}
		alguno = alguno || params[l.ID] != 0
	}
	if !alguno {
		params = nil
	}
	return conUnico(r, model.PasoLente, params)
}

// neutralizado pone la temperatura y el tinte con los que ese color de la foto, sin ajustes,
// sale gris; false si está demasiado oscuro para fiarse. La cuenta es la de `neutralizado` de
// `editor/ajustes.ts`: despeja las dos del cálculo de sus deslizadores.
func neutralizado(r api.Receta, c [3]float64) (api.Receta, bool) {
	rojo, verde, azul := c[0], c[1], c[2]
	if min(rojo, verde, azul) < 0.02 {
		return r, false
	}
	entre := func(v float64) float64 { return math.Floor(acotado(v, -1, 1)*100+0.5) / 100 }
	temperatura := entre((azul - rojo) / (0.15 * (azul + rojo)))
	// Rojo y azul ya iguales (o lo más que se puede): su media es la que alcanza al verde.
	medio := (rojo*(1+0.15*temperatura) + azul*(1-0.15*temperatura)) / 2
	tinte := entre((verde - medio) / (0.075*medio + 0.15*verde))
	return conValor(conValor(r, api.PasoTemperatura, temperatura), model.PasoTinte, tinte), true
}

// Filtro es uno de los de un toque: los valores de los cuatro [Deslizadores], que se
// pueden retocar después.
type Filtro struct {
	ID      string
	Clave   string
	Valores [len(Deslizadores)]float64
}

// Filtros son los que ofrece el editor, en su orden.
var Filtros = [...]Filtro{
	{"calido", "editor.filter_calido", [4]float64{0.1, 0.05, 0.1, 0.5}},
	{"frio", "editor.filter_frio", [4]float64{0, 0.05, 0, -0.5}},
	{"byn", "editor.filter_byn", [4]float64{0, 0.15, -1, 0}},
	{"vivido", "editor.filter_vivido", [4]float64{0.1, 0.2, 0.35, 0}},
	{"suave", "editor.filter_suave", [4]float64{0.15, -0.2, -0.15, 0.1}},
}

// puesto dice si los cuatro valores de la receta son justo los del filtro.
func (f Filtro) puesto(r api.Receta) bool {
	for i, tipo := range Deslizadores {
		if valorDe(r, tipo) != f.Valores[i] {
			return false
		}
	}
	return true
}

// conFiltro lo pone en los deslizadores; el que ya está puesto se quita.
func conFiltro(r api.Receta, f Filtro) api.Receta {
	valores := f.Valores
	if f.puesto(r) {
		valores = [len(Deslizadores)]float64{}
	}
	for i, tipo := range Deslizadores {
		r = conValor(r, tipo, valores[i])
	}
	return r
}

// deCualquiera son las capas que valen en otra foto: las que no van a un sitio concreto de
// esta, ellas ni las que lleven dentro.
func deCualquiera(p api.PasoReceta) bool {
	vale := p.EsCapa()
	model.Recorrer([]model.Paso{p}, func(q model.Paso) { vale = vale && !enSuFoto(q.Mascara) })
	return vale
}

func enSuFoto(k *model.Mascara) bool {
	return k != nil && (slices.Contains([]string{model.MascaraPincel, model.MascaraLineal, model.MascaraRadial, model.MascaraSilueta}, k.Tipo) ||
		k.Sitio != nil || slices.ContainsFunc(k.Partes, func(p model.Mascara) bool { return enSuFoto(&p) }))
}

// pegarAjustes pega en `destino` los de `copiada`. La geometría, el retoque y lo pintado en
// un sitio son de cada foto y se quedan los que tenía. Con `todo`, la receta copiada entera.
func pegarAjustes(destino, copiada api.Receta, todo bool) api.Receta {
	if todo {
		return copiada.Clonar()
	}
	c := destino.Clonar()
	c.Pasos = slices.DeleteFunc(c.Pasos, deCualquiera)
	for _, p := range copiada.Clonar().Pasos {
		if deCualquiera(p) {
			c.Pasos = append(c.Pasos, p)
		}
	}
	return c
}

// capasDe son las de la lista, cada grupo delante de las suyas. No están ni los deslizadores ni
// la geometría; la lente va en los ajustes, con la perspectiva.
func capasDe(r api.Receta) []arbol.Suelta { return arbol.Sueltas(model.Receta(r)) }

// girada añade un giro de 90° en el sentido del reloj.
func girada(r api.Receta) api.Receta {
	return conPaso(r, api.PasoReceta{Tipo: api.PasoGiro, Params: map[string]float64{"grados": 90}})
}

// intento es lo que se quiso guardar en una foto, por si hay que repetirlo: la receta que
// tenía y la que se mandó.
type intento struct{ base, objetivo api.Receta }

// recetaPendiente es qué hay que guardar en una foto cuya receta es `actual`, o nil si ya
// está.
//
// REPETIR NO PUEDE GIRAR DOS VECES. Cuando un guardado falla no se sabe si llegó: la
// respuesta pudo perderse a la vuelta. Por eso el reintento no vuelve a calcular el
// cambio sobre lo que haya, sino que compara con el intento anterior: si la foto ya tiene
// su objetivo, no hay nada que hacer; si sigue como estaba, se manda el MISMO objetivo.
func recetaPendiente(actual api.Receta, cambio func(api.Receta) api.Receta, previo *intento) *intento {
	switch {
	case previo != nil && actual.Igual(previo.objetivo):
		return nil
	case previo != nil && actual.Igual(previo.base):
		return previo
	}
	objetivo := cambio(actual)
	if objetivo.Igual(actual) {
		return nil
	}
	return &intento{base: actual, objetivo: objetivo}
}

// puertoDeRecetas es lo que el lote pide del servicio. *api.Photos lo cumple.
type puertoDeRecetas interface {
	LeerReceta(ctx context.Context, id string) (api.Receta, error)
	GuardarReceta(ctx context.Context, id string, r api.Receta) (string, error)
}

// recetaCambiada es una foto cuya receta cambió: con qué huella se pide ahora y cómo
// deshacerlo.
type recetaCambiada struct {
	id, huella     string
	antes, despues api.Receta
}

// giro dice si con el cambio el ancho y el alto se han cambiado entre sí.
func (c recetaCambiada) giro() bool {
	cuartos := func(r api.Receta) (n int) {
		for _, p := range r.Pasos {
			if p.Tipo == api.PasoGiro {
				n += int(p.Params["grados"]) / 90
			}
		}
		return n
	}
	return (cuartos(c.antes)-cuartos(c.despues))%2 != 0
}

// errRecetaCambiada: alguien ha vuelto a editar la foto desde el lote, y deshacer no
// puede llevarse esa edición.
var errRecetaCambiada = errors.New("photos: la receta ha cambiado desde entonces")

// recetasEnLote cambia la receta de varias fotos. El servicio no tiene un lote: es leer y
// guardar cada una, unas pocas a la vez. Guarda lo que se intentó y no se sabe si llegó,
// por acción y foto: repetir «girar» no es el reintento de «pegar».
type recetasEnLote struct {
	mu       sync.Mutex
	intentos map[string]*intento
}

func (l *recetasEnLote) previo(clave string) *intento {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.intentos[clave]
}

func (l *recetasEnLote) anotar(clave string, i *intento) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if i == nil {
		delete(l.intentos, clave)
		return
	}
	if l.intentos == nil {
		l.intentos = map[string]*intento{}
	}
	l.intentos[clave] = i
}

// olvidar es salir de la selección: lo siguiente que se pida es un cambio nuevo.
func (l *recetasEnLote) olvidar() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.intentos = nil
}

// una cambia la receta de una foto, o devuelve nil si ya estaba así. Va desde varias
// goroutines, una por foto.
func (l *recetasEnLote) una(c context.Context, p puertoDeRecetas, accion, id string, cambio func(api.Receta) api.Receta) (*recetaCambiada, error) {
	clave := accion + ":" + id
	actual, err := p.LeerReceta(c, id)
	if err != nil {
		return nil, err
	}
	previo := l.previo(clave)
	i := recetaPendiente(actual, cambio, previo)
	if i == nil {
		l.anotar(clave, nil)
		if previo == nil {
			return nil, nil //nolint:nilnil // Ya estaba así: ni cambio ni fallo.
		}
		// El intento anterior sí llegó: se cuenta y se puede deshacer igual.
		return &recetaCambiada{id: id, huella: actual.Huella(), antes: previo.base, despues: actual}, nil
	}
	l.anotar(clave, i)
	huella, err := p.GuardarReceta(c, id, i.objetivo)
	if err != nil {
		return nil, err
	}
	l.anotar(clave, nil)
	return &recetaCambiada{id: id, huella: huella, antes: actual, despues: i.objetivo}, nil
}

// hechasDeReceta junta, desde varias goroutines, las fotos que han cambiado.
type hechasDeReceta struct {
	mu    sync.Mutex
	lista []recetaCambiada
}

func (h *hechasDeReceta) poner(c *recetaCambiada) {
	if c == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lista = append(h.lista, *c)
}

// deshacerRecetas devuelve cada foto a la receta que tenía, salvo las que alguien ha
// vuelto a editar desde entonces.
func deshacerRecetas(c context.Context, p puertoDeRecetas, hechas []recetaCambiada) (devueltas []recetaCambiada, fallidas int) {
	var vueltas hechasDeReceta
	_, malas := ui.EnTandas(hechas, func(h recetaCambiada) error {
		ahora, err := p.LeerReceta(c, h.id)
		if err != nil {
			return err
		}
		if !ahora.Igual(h.despues) {
			return errRecetaCambiada
		}
		huella, err := p.GuardarReceta(c, h.id, h.antes)
		if err != nil {
			return err
		}
		vueltas.poner(&recetaCambiada{id: h.id, huella: huella, antes: h.despues, despues: h.antes})
		return nil
	}, ui.EnParalelo)
	return vueltas.lista, len(malas)
}
