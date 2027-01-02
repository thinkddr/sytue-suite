// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package arbol son las capas de una receta de Sytue Photos vistas como las enseña el editor:
// en grupos, enlazadas unas con otras y con sus estados guardados.
//
// Las capas se nombran por su ORDEN entre ellas, cada grupo delante de lo suyo, y no por su
// sitio en la receta: mover un deslizador cambia los sitios, y ese no. Todo son recetas que
// entran y salen; la de partida no se toca.
//
// El navegador hace lo mismo en `apps/frontend/apps/photos/src/editor/sueltas.ts`, y los dos
// pasan los casos de `testdata/arbol.json`.
package arbol

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// ajustes son los pasos que el editor enseña como un deslizador.
var ajustes = []model.TipoPaso{
	model.PasoExposicion, model.PasoContraste, model.PasoLuces, model.PasoSombras, model.PasoBlancos,
	model.PasoNegros, model.PasoTemperatura, model.PasoTinte, model.PasoIntensidad, model.PasoSaturacion,
	model.PasoClaridad, model.PasoTextura, model.PasoNeblina, model.PasoNitidez, model.PasoRuido,
	model.PasoVineta, model.PasoGrano,
}

// EsAjuste dice si el paso es el de un deslizador: con cualquier cosa más —opacidad, máscara,
// nombre— ya es una capa.
func EsAjuste(p model.Paso) bool {
	_, opacidad := p.Params["opacidad"]
	return !opacidad && slices.Contains(ajustes, p.Tipo) &&
		reflect.DeepEqual(p, model.Paso{Tipo: p.Tipo, Params: p.Params})
}

// Suelta es una capa y a cuántos grupos de hondo está.
type Suelta struct {
	Paso  model.Paso
	Nivel int
}

// nodo es una capa con las de dentro aparte, para moverla sin contar sitios. La raíz es la
// receta. Las de una proyección no cuelgan de ella: son las de otra foto.
type nodo struct {
	paso  model.Paso
	padre *nodo
	hijos []*nodo
}

func (a *nodo) colgar(pasos []model.Paso) {
	for _, p := range pasos {
		n := &nodo{paso: p, padre: a}
		if p.Contenedor() {
			n.colgar(p.Pasos)
			n.paso.Pasos = nil
		}
		a.hijos = append(a.hijos, n)
	}
}

func (a *nodo) pasos() []model.Paso {
	pasos := make([]model.Paso, len(a.hijos))
	for i, n := range a.hijos {
		pasos[i] = n.entero()
	}
	return pasos
}

func (a *nodo) entero() model.Paso {
	p := a.paso
	if p.Contenedor() {
		p.Pasos = a.pasos()
	}
	return p
}

func (a *nodo) sitio() int { return slices.Index(a.padre.hijos, a) }

func (a *nodo) nivel() (n int) {
	for p := a.padre; p.padre != nil; p = p.padre {
		n++
	}
	return n
}

func (a *nodo) dentroDe(b *nodo) bool {
	for p := a.padre; p != nil; p = p.padre {
		if p == b {
			return true
		}
	}
	return false
}

// fondo es lo hondo que es un grupo, contando los que lleva dentro.
func (a *nodo) fondo() (n int) {
	if !a.paso.Contenedor() {
		return 0
	}
	for _, h := range a.hijos {
		n = max(n, h.fondo())
	}
	return n + 1
}

func (a *nodo) quitar() {
	a.padre.hijos = slices.DeleteFunc(a.padre.hijos, func(n *nodo) bool { return n == a })
}

// poner lo mete en el sitio `i` de `padre`.
func (a *nodo) poner(padre *nodo, i int) {
	a.padre = padre
	padre.hijos = slices.Insert(padre.hijos, i, a)
}

func (a *nodo) rama() []*nodo {
	r := []*nodo{a}
	for _, h := range a.hijos {
		r = append(r, h.rama()...)
	}
	return r
}

// arbol es una receta abierta para cambiarla: lo que no son sus pasos sigue como estaba.
type arbol struct {
	raiz  nodo
	resto model.Receta
}

func abrir(r model.Receta) *arbol {
	a := &arbol{resto: r.Clonar()}
	a.raiz.colgar(a.resto.Pasos)
	return a
}

func (a *arbol) cerrar() model.Receta {
	r := a.resto
	r.Pasos = a.raiz.pasos()
	return r
}

// con cierra el árbol y dice en qué puesto ha quedado una capa; sin ella, −1.
func (a *arbol) con(n *nodo) (model.Receta, int) {
	return a.cerrar(), slices.Index(a.sueltas(), n)
}

// sueltas no lleva los deslizadores ni la geometría; la lente va en los ajustes, con la
// perspectiva.
func (a *arbol) sueltas() (s []*nodo) {
	for _, n := range a.raiz.hijos {
		if !n.paso.EsDeGeometria() && !EsAjuste(n.paso) && n.paso.Tipo != model.PasoLente {
			s = append(s, n.rama()...)
		}
	}
	return s
}

func (a *arbol) una(n int) *nodo {
	if s := a.sueltas(); n >= 0 && n < len(s) {
		return s[n]
	}
	return nil
}

func (a *arbol) varias(cuales []int) (v []*nodo) {
	for i, n := range a.sueltas() {
		if slices.Contains(cuales, i) {
			v = append(v, n)
		}
	}
	return v
}

// Sueltas son las capas en su orden, cada grupo delante de las suyas.
func Sueltas(r model.Receta) []Suelta {
	s := abrir(r).sueltas()
	capas := make([]Suelta, len(s))
	for i, n := range s {
		capas[i] = Suelta{n.entero(), n.nivel()}
	}
	return capas
}

// Cambiar cambia esas capas. Las enlazadas con ellas cambian igual.
func Cambiar(r model.Receta, cuales []int, como func(p *model.Paso)) model.Receta {
	a := abrir(r)
	for _, n := range slices.Backward(a.varias(cuales)) {
		antes := n.paso.Clonar()
		como(&n.paso)
		if antes.Enlace == "" || n.paso.Enlace != antes.Enlace {
			continue
		}
		for _, otra := range a.raiz.rama()[1:] {
			if otra != n && otra.paso.Enlace == antes.Enlace {
				copiar(&otra.paso, antes, n.paso.Clonar())
			}
		}
	}
	return a.cerrar()
}

// Quitar las quita, cada grupo con las suyas.
func Quitar(r model.Receta, cuales []int) model.Receta {
	a := abrir(r)
	for _, n := range a.varias(cuales) {
		n.quitar()
	}
	return a.cerrar()
}

// Anyadir pone una capa justo encima de la `sobre`, o dentro si es un grupo sin estrenar; sin
// ella (−1), encima de todas. El retoque va al final de la capa de retoque elegida, o de la foto; y lo que no
// cabe donde está la elegida, encima de lo que la lleva.
func Anyadir(r model.Receta, p model.Paso, sobre int) (model.Receta, int) {
	a := abrir(r)
	var suelto nodo
	suelto.colgar([]model.Paso{p.Clonar()})
	nueva, junto := suelto.hijos[0], a.una(sobre)
	if junto != nil && !junto.paso.EsCapa() {
		// Lo de dentro de una capa de retoque: es ella la elegida.
		junto = junto.padre
	}
	for junto != nil && junto.padre != &a.raiz && junto != &a.raiz && p.EsCapa() && !junto.padre.paso.Admite(p) {
		junto = junto.padre
	}
	switch {
	case junto == nil || junto == &a.raiz:
		nueva.poner(&a.raiz, len(a.raiz.hijos))
	case junto.paso.Contenedor() && junto.paso.Admite(p) && (len(junto.hijos) == 0 || !p.EsCapa()):
		nueva.poner(junto, len(junto.hijos))
	case !p.EsCapa():
		nueva.poner(&a.raiz, len(a.raiz.hijos))
	default:
		nueva.poner(junto.padre, junto.sitio()+1)
	}
	return a.con(nueva)
}

// EnRetoque dice si el paso `n` es una capa de retoque, o va dentro de una.
func EnRetoque(r model.Receta, n int) bool {
	for una := abrir(r).una(n); una != nil; una = una.padre {
		if una.paso.Tipo == model.PasoRetoque {
			return true
		}
	}
	return false
}

// TandaDeLicuar son los pasos de licuar que hacen una sola malla, que son los seguidos: con los del
// `n`, si es de esos, o los últimos que haya.
func TandaDeLicuar(r model.Receta, n int) (tanda []int) {
	s := abrir(r).sueltas()
	licua := func(i int) bool { return i >= 0 && i < len(s) && s[i].paso.Tipo == model.PasoLicuar }
	if !licua(n) {
		for n = len(s) - 1; n >= 0 && !licua(n); n-- {
		}
		if n < 0 {
			return nil
		}
	}
	desde, hasta := n, n
	for licua(desde-1) && s[desde-1].padre == s[n].padre {
		desde--
	}
	for licua(hasta+1) && s[hasta+1].padre == s[n].padre {
		hasta++
	}
	for i := desde; i <= hasta; i++ {
		tanda = append(tanda, i)
	}
	return tanda
}

// Detras pone un paso justo detrás del `n`, en su misma lista.
func Detras(r model.Receta, n int, p model.Paso) (model.Receta, int) {
	a := abrir(r)
	una := a.una(n)
	if una == nil {
		return r, -1
	}
	var suelto nodo
	suelto.colgar([]model.Paso{p.Clonar()})
	nueva := suelto.hijos[0]
	nueva.poner(una.padre, una.sitio()+1)
	return a.con(nueva)
}

// Duplicar deja otra igual justo encima.
func Duplicar(r model.Receta, n int) (model.Receta, int) {
	a := abrir(r)
	una := a.una(n)
	if una == nil {
		return a.cerrar(), n
	}
	var suelto nodo
	suelto.colgar([]model.Paso{una.entero().Clonar()})
	copia := suelto.hijos[0]
	copia.poner(una.padre, una.sitio()+1)
	return a.con(copia)
}

// Vecina es la capa con la que se cruzaría al subirla (1) o bajarla (−1), o −1: la de al lado
// en su lista. El retoque va siempre por debajo de las capas, y no se cruza con ellas.
func Vecina(r model.Receta, n, hacia int) int {
	s := abrir(r).sueltas()
	if n < 0 || n >= len(s) {
		return -1
	}
	for m := n + hacia; m >= 0 && m < len(s); m += hacia {
		if s[m].padre == s[n].padre && s[m].paso.EsCapa() == s[n].paso.EsCapa() {
			return m
		}
	}
	return -1
}

// Mover la cruza con su vecina.
func Mover(r model.Receta, n, hacia int) (model.Receta, int) {
	a, m := abrir(r), Vecina(r, n, hacia)
	una := a.una(n)
	if m < 0 {
		return a.con(una)
	}
	i, j := una.sitio(), a.una(m).sitio()
	h := una.padre.hijos
	h[i], h[j] = h[j], h[i]
	return a.con(una)
}

// Donde es a qué lado de otra se lleva una capa.
type Donde string

// Los tres sitios.
const (
	Encima Donde = "encima"
	Debajo Donde = "debajo"
	Dentro Donde = "dentro" // de un grupo
)

// Llevar lleva una capa junto a otra o dentro de un grupo. Donde no cabe, no la mueve.
func Llevar(r model.Receta, n, junto int, donde Donde) (model.Receta, int) {
	a := abrir(r)
	una, otra := a.una(n), a.una(junto)
	if !cabe(una, otra, donde) {
		return a.con(una)
	}
	una.quitar()
	switch donde {
	case Dentro:
		una.poner(otra, len(otra.hijos))
	case Encima:
		una.poner(otra.padre, otra.sitio()+1)
	default:
		una.poner(otra.padre, otra.sitio())
	}
	return a.con(una)
}

func cabe(una, otra *nodo, donde Donde) bool {
	if una == nil || otra == nil || una == otra || otra.dentroDe(una) {
		return false
	}
	nivel, en := otra.nivel(), otra.padre
	if donde == Dentro {
		nivel, en = nivel+1, otra
	}
	if en.padre == nil {
		// En la receta hay de todo, pero el retoque no se cruza con las capas.
		return una.paso.EsCapa() == otra.paso.EsCapa()
	}
	return en.paso.Contenedor() && en.paso.Admite(una.paso) && nivel+una.fondo() <= model.MaxNiveles
}

// Sacar la saca de su grupo y la deja encima de él. Un paso de retoque, que ahí no puede estar, va
// con los de la foto.
func Sacar(r model.Receta, n int) (model.Receta, int) {
	a := abrir(r)
	una := a.una(n)
	if una == nil || una.nivel() == 0 {
		return a.con(una)
	}
	grupo := una.padre
	una.quitar()
	if una.paso.EsCapa() {
		una.poner(grupo.padre, grupo.sitio()+1)
	} else {
		una.poner(&a.raiz, len(a.raiz.hijos))
	}
	return a.con(una)
}

// Agrupar junta en un grupo las capas elegidas, donde estaba la de más arriba. Si no se puede,
// devuelve −1 y la receta como estaba.
func Agrupar(r model.Receta, cuales []int) (model.Receta, int) {
	a := abrir(r)
	elegidas := slices.DeleteFunc(a.varias(cuales), func(n *nodo) bool { return !n.paso.EsCapa() })
	// Con su grupo elegido, la de dentro ya va con él.
	sueltas := slices.DeleteFunc(slices.Clone(elegidas), func(n *nodo) bool { return slices.ContainsFunc(elegidas, n.dentroDe) })
	if len(sueltas) == 0 {
		return a.cerrar(), -1
	}
	grupo := &nodo{paso: model.Paso{Tipo: model.PasoGrupo}, hijos: sueltas}
	arriba := sueltas[len(sueltas)-1]
	if arriba.nivel()+grupo.fondo() > model.MaxNiveles || (arriba.nivel() > 0 && !arriba.padre.paso.Admite(grupo.paso)) {
		return a.cerrar(), -1
	}
	grupo.poner(arriba.padre, arriba.sitio()+1)
	for _, n := range sueltas {
		n.quitar()
		n.padre = grupo
	}
	return a.con(grupo)
}

// Reponer cambia cada una de esas capas, vengan en el orden que vengan, por la suya de `por`, y quita las que
// vengan sin tipo. Dice en qué puesto han quedado las demás. Las enlazadas con ellas no cambian: lo que se le hace a una curva es solo suyo.
func Reponer(r model.Receta, cuales []int, por []model.Paso) (model.Receta, []int) {
	a := abrir(r)
	var suelto nodo
	suelto.colgar(model.Receta{Pasos: por}.Clonar().Pasos)
	var quedan []*nodo
	todas := a.sueltas()
	for i, cual := range cuales {
		if cual < 0 || cual >= len(todas) {
			continue
		}
		n := todas[cual]
		if i >= len(suelto.hijos) || suelto.hijos[i].paso.Tipo == "" {
			n.quitar()
			continue
		}
		suelto.hijos[i].poner(n.padre, n.sitio())
		n.quitar()
		quedan = append(quedan, n.padre.hijos[slices.Index(n.padre.hijos, suelto.hijos[i])])
	}
	return a.puestos(quedan)
}

// Sustituir pone unas capas donde estaba la de más arriba de otras, que se van. Dice dónde han quedado; si no
// caben ahí, no cambia nada y no dice ninguna.
func Sustituir(r model.Receta, cuales []int, por []model.Paso) (model.Receta, []int) {
	a := abrir(r)
	elegidas := a.varias(cuales)
	elegidas = slices.DeleteFunc(slices.Clone(elegidas), func(n *nodo) bool { return slices.ContainsFunc(elegidas, n.dentroDe) })
	if len(elegidas) == 0 {
		return a.cerrar(), nil
	}
	var suelto nodo
	suelto.colgar(model.Receta{Pasos: por}.Clonar().Pasos)
	nuevas := suelto.hijos
	arriba := elegidas[len(elegidas)-1]
	for _, n := range nuevas {
		if arriba.nivel()+n.fondo() > model.MaxNiveles || arriba.nivel() > 0 && !arriba.padre.paso.Admite(n.paso) {
			return a.cerrar(), nil
		}
	}
	for i, n := range nuevas {
		n.poner(arriba.padre, arriba.sitio()+1+i)
	}
	for _, n := range elegidas {
		n.quitar()
	}
	return a.puestos(nuevas)
}

func (a *arbol) puestos(de []*nodo) (r model.Receta, cuales []int) {
	for i, n := range a.sueltas() {
		if slices.Contains(de, n) {
			cuales = append(cuales, i)
		}
	}
	return a.cerrar(), cuales
}

// Desagrupar deja las capas de un grupo, o las de una forma compuesta, donde estaba él. Su opacidad y su
// máscara se van con él. Lo que hacía cada forma con las de debajo no dice nada fuera.
func Desagrupar(r model.Receta, n int) model.Receta {
	a := abrir(r)
	if g := a.una(n); g != nil && (g.paso.Tipo == model.PasoGrupo || g.paso.EsCompuesta()) {
		g.padre.hijos = slices.Replace(g.padre.hijos, g.sitio(), g.sitio()+1, g.hijos...)
	}
	return a.cerrar()
}

// Compartido es lo que comparten las enlazadas, y cada una puede guardarse para sí (Propios).
var Compartido = []string{"opacidad", "sitio", "mezcla", "mascara", "efectos"}

var deSitio = []string{
	"x", "y", "ancho", "alto", "angulo", "tamanyo", "estirar", "inclinar", "espejoh", "espejov",
}

// copiar lleva a una del mismo enlace lo que ha cambiado entre `antes` y `ahora`.
func copiar(p *model.Paso, antes, ahora model.Paso) {
	suyo := func(que string) bool { return slices.Contains(p.Propios, que) }
	params := maps.Clone(p.Params)
	if params == nil {
		params = map[string]float64{}
	}
	mismo := p.Tipo == ahora.Tipo
	for nombre, v := range ahora.Params {
		if habia, hay := antes.Params[nombre]; hay && habia == v {
			continue
		}
		general := nombre == "opacidad" || nombre == "interior"
		if general && suyo("opacidad") || slices.Contains(deSitio, nombre) && suyo("sitio") {
			continue
		}
		if general || mismo {
			params[nombre] = v
		}
	}
	p.Params = params
	llevar(&p.Mezcla, antes.Mezcla, ahora.Mezcla, !suyo("mezcla"))
	llevar(&p.Fusion, antes.Fusion, ahora.Fusion, !suyo("mezcla"))
	llevar(&p.Recorta, antes.Recorta, ahora.Recorta, !suyo("mezcla"))
	llevar(&p.Mascara, antes.Mascara, ahora.Mascara, !suyo("mascara"))
	llevar(&p.Efectos, antes.Efectos, ahora.Efectos, !suyo("efectos"))
	llevar(&p.Oculto, antes.Oculto, ahora.Oculto, true)
	// Lo que solo dice algo en una capa del mismo tipo.
	llevar(&p.Puntos, antes.Puntos, ahora.Puntos, mismo)
	llevar(&p.Paradas, antes.Paradas, ahora.Paradas, mismo)
	llevar(&p.Texto, antes.Texto, ahora.Texto, mismo)
	llevar(&p.Tabla, antes.Tabla, ahora.Tabla, mismo)
	llevar(&p.Foto, antes.Foto, ahora.Foto, mismo)
	llevar(&p.Edicion, antes.Edicion, ahora.Edicion, mismo)
}

func llevar[T any](a *T, antes, ahora T, si bool) {
	if si && !reflect.DeepEqual(antes, ahora) {
		*a = ahora
	}
}

// Enlazar las enlaza: lo que se le haga a una se le hace a todas.
func Enlazar(r model.Receta, cuales []int) model.Receta {
	a := abrir(r)
	usados := map[string]bool{}
	for _, n := range a.sueltas() {
		usados[n.paso.Enlace] = true
	}
	i := 1
	for usados[fmt.Sprintf("e%d", i)] {
		i++
	}
	for _, n := range a.varias(cuales) {
		n.paso.Enlace = fmt.Sprintf("e%d", i)
	}
	return a.cerrar()
}

// Desenlazar la suelta; si solo queda otra con su enlace, tampoco está enlazada con nadie.
func Desenlazar(r model.Receta, n int) model.Receta {
	a := abrir(r)
	una := a.una(n)
	if una == nil || una.paso.Enlace == "" {
		return a.cerrar()
	}
	suyas := slices.DeleteFunc(a.sueltas(), func(o *nodo) bool { return o.paso.Enlace != una.paso.Enlace })
	if len(suyas) > 2 {
		suyas = []*nodo{una}
	}
	for _, o := range suyas {
		o.paso.Enlace, o.paso.Propios = "", nil
	}
	return a.cerrar()
}

// Cumple dice si es de las que se buscan. `nombre` es el que se enseña de una capa.
func Cumple(p model.Paso, c model.Consulta, nombre func(model.Paso) string) bool {
	return (c.Etiqueta == nil || p.Etiqueta == *c.Etiqueta) &&
		(c.Tipo == "" || p.Tipo == c.Tipo) &&
		(c.Bloqueo == nil || p.Bloqueo == *c.Bloqueo) &&
		(c.Nombre == "" || strings.Contains(buscar.Plegar(nombre(p)), buscar.Plegar(c.Nombre)))
}

// Lo que enseña una separación, en su `ver`: la mitad de la luz o la del detalle.
const (
	verLuz     = 1
	verDetalle = 2
)

// Aislar deja solo esa capa, con los grupos en los que está. Las que ponen algo, sin la foto; un
// ajuste sin foto no tendría nada que ajustar, ni una copia qué copiar. De una separación, la mitad
// en la que esté.
func Aislar(r model.Receta, n int) model.Receta {
	a := abrir(r)
	una := a.una(n)
	if una == nil {
		return a.cerrar()
	}
	for _, o := range a.sueltas() {
		switch {
		case o == una || una.dentroDe(o):
			// Recortada a otra que ya no se ve, tampoco se vería ella.
			o.paso.Oculto, o.paso.Recorta = false, false
		case !o.dentroDe(una):
			o.paso.Oculto = true
		}
	}
	separada := false
	for o := una; o.padre != nil; o = o.padre {
		if o.padre.paso.Tipo != model.PasoSeparacion {
			continue
		}
		separada = true
		params := map[string]float64{}
		maps.Copy(params, o.padre.paso.Params)
		params["ver"] = verLuz
		if o.paso.Params["alta"] != 0 {
			params["ver"] = verDetalle
		}
		o.padre.paso.Params = params
	}
	copia := slices.ContainsFunc(a.sueltas(), func(o *nodo) bool {
		return o.paso.Tipo == model.PasoCopia && (o == una || o.dentroDe(una))
	})
	if una.paso.EsContenido() && !separada && !copia {
		arriba := una
		for arriba.padre != &a.raiz {
			arriba = arriba.padre
		}
		sinFoto := &nodo{paso: model.Paso{
			Tipo: model.PasoRelleno, Params: map[string]float64{"r": 0, "g": 0, "b": 0}, Mezcla: "borrar",
		}}
		sinFoto.poner(&a.raiz, arriba.sitio())
	}
	return a.cerrar()
}

// Hasta deja lo que hay por debajo de una capa: lo que le llega para que lo cambie. `conElla`, y lo
// que deja. El retoque va siempre antes que las capas, esté donde esté.
func Hasta(r model.Receta, n int, conElla bool) model.Receta {
	a := abrir(r)
	una := a.una(n)
	if una == nil {
		return a.cerrar()
	}
	for o := una; o.padre != nil; o = o.padre {
		hasta := o.sitio()
		if o == una && !conElla {
			hasta--
		}
		i := -1
		o.padre.hijos = slices.DeleteFunc(slices.Clone(o.padre.hijos), func(h *nodo) bool {
			i++
			return i > hasta && (h.paso.EsCapa() || h.padre != &a.raiz)
		})
	}
	return a.cerrar()
}

// ConEstado guarda qué capas se ven, o la consulta que las elige. El que se llame igual se
// cambia.
func ConEstado(r model.Receta, nombre string, consulta *model.Consulta) model.Receta {
	a := abrir(SinEstado(r, nombre))
	a.resto.Estados = append(a.resto.Estados, model.Estado{Nombre: nombre, Consulta: consulta})
	if consulta == nil {
		for _, n := range a.sueltas() {
			if n.paso.Vistas == nil {
				n.paso.Vistas = map[string]bool{}
			}
			n.paso.Vistas[nombre] = !n.paso.Oculto
		}
	}
	return a.cerrar()
}

// SinEstado lo quita, y lo que cada capa sabía de él.
func SinEstado(r model.Receta, nombre string) model.Receta {
	a := abrir(r)
	a.resto.Estados = slices.DeleteFunc(a.resto.Estados, func(e model.Estado) bool { return e.Nombre == nombre })
	for _, n := range a.sueltas() {
		delete(n.paso.Vistas, nombre)
	}
	return a.cerrar()
}

// Aplicar deja las capas como en un estado guardado; las que no conocía se quedan como están.
func Aplicar(r model.Receta, estado string, nombre func(model.Paso) string) model.Receta {
	a := abrir(r)
	i := slices.IndexFunc(a.resto.Estados, func(e model.Estado) bool { return e.Nombre == estado })
	if i < 0 {
		return a.cerrar()
	}
	c := a.resto.Estados[i].Consulta
	for _, n := range a.sueltas() {
		if c == nil {
			if seVe, hay := n.paso.Vistas[estado]; hay {
				n.paso.Oculto = !seVe
			}
			continue
		}
		cumple := func(o *nodo) bool { return Cumple(o.paso, *c, nombre) }
		switch {
		case cumple(n):
			n.paso.Oculto = false
		// Esconder el grupo escondería también las suyas que sí la cumplen.
		case c.Resto && !slices.ContainsFunc(n.rama(), cumple):
			n.paso.Oculto = true
		}
	}
	return a.cerrar()
}
