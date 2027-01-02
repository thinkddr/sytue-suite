// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
)

// # La lista de capas
//
// Arriba, la que está encima; dentro de cada grupo, las suyas (`ListaDeCapas.tsx`). Con el ratón
// se arrastran a su sitio, y con Mayús o Ctrl se eligen varias; el menú de cada una hace lo mismo
// con el teclado y con el dedo. Qué hace cada cosa con la receta lo dice `photos/arbol`.

// ---- Las elegidas ----

// eleccion son las capas elegidas, por su puesto en la lista ([capasDe]).
type eleccion struct {
	// capaElegida es la de los mandos (−1, ninguna) y demas, las que van con ella.
	capaElegida int
	demas       []int
	// parte es la de su máscara compuesta que se retoca.
	parte int
	// aislando es que solo se ve ella.
	aislando bool
}

// elegir deja elegidas esas; la primera es la de los mandos.
func (x *eleccion) elegir(cuales ...int) {
	antes := x.capaElegida
	x.capaElegida, x.demas = -1, nil
	if len(cuales) > 0 {
		x.capaElegida, x.demas = cuales[0], slices.Clone(cuales[1:])
	}
	if x.capaElegida != antes {
		x.parte = 0
	}
	x.aislando = x.aislando && x.capaElegida >= 0
}

func (x eleccion) elegidas() []int {
	if x.capaElegida < 0 {
		return nil
	}
	return append([]int{x.capaElegida}, x.demas...)
}

// hasta olvida las que ya no están: deshacer puede llevárselas.
func (x *eleccion) hasta(n int) {
	if x.capaElegida >= n {
		x.elegir()
	}
	x.demas = slices.DeleteFunc(x.demas, func(i int) bool { return i >= n })
}

// conElla son las elegidas, si es una de ellas, o ella sola.
func (x eleccion) conElla(n int) []int {
	if e := x.elegidas(); slices.Contains(e, n) {
		return e
	}
	return []int{n}
}

func (x eleccion) laCapa(capas []arbol.Suelta) *api.PasoReceta {
	if x.capaElegida < 0 || x.capaElegida >= len(capas) {
		return nil
	}
	return &capas[x.capaElegida].Paso
}

// suParte es la capa con la parte de su máscara compuesta que se retoca; sin partes, ella misma.
func suParte(p *api.PasoReceta, i int) *api.PasoReceta {
	if p == nil || p.Mascara == nil || len(p.Mascara.Partes) == 0 {
		return p
	}
	q := p.Clonar()
	q.Mascara = &q.Mascara.Partes[min(i, len(q.Mascara.Partes)-1)]
	return &q
}

// conParte cambia la capa como la enseña [suParte] y devuelve la parte a su sitio.
func conParte(i int, como func(*api.PasoReceta)) func(*api.PasoReceta) {
	return func(p *api.PasoReceta) {
		if p.Mascara == nil || len(p.Mascara.Partes) == 0 {
			como(p)
			return
		}
		entera := *p.Mascara
		i := min(i, len(entera.Partes)-1)
		p.Mascara = &entera.Partes[i]
		como(p)
		if p.Mascara != nil {
			entera.Partes[i] = *p.Mascara
		}
		p.Mascara = &entera
	}
}

// ---- Lo que se les hace ----

// conLista cambia la lista y deja elegida la que diga, o ninguna.
func (t *taller) conLista(como func(model.Receta) (model.Receta, int)) {
	e := t.editor()
	if e == nil {
		return
	}
	nueva, n := como(model.Receta(e.receta))
	r := api.Receta(nueva)
	if r.Igual(e.receta) || !t.cabenLasDe(r) {
		return
	}
	e.elegir(n)
	t.a.ponerHistorial(e.editar(r, ""))
}

// cabenLasDe dice si no pasa de los topes: duplicar un grupo pintado puede.
func (t *taller) cabenLasDe(r api.Receta) bool {
	if model.Receta(r).CuantosPasos() > model.MaxPasos || model.Receta(r).PuntosDePincel() > model.MaxPuntosPincel {
		t.avisar("editor.tooManyPoints")
		return false
	}
	return true
}

// conCapas cambia esas, y no a cuál se eligió.
func (t *taller) conCapas(cuales []int, como func(*api.PasoReceta)) {
	if e := t.editor(); e != nil {
		t.a.cambiarReceta(api.Receta(arbol.Cambiar(model.Receta(e.receta), cuales, como)))
	}
}

// ocultar enseña u oculta esas.
func (t *taller) ocultar(cuales []int, si bool) {
	t.conCapas(cuales, func(p *api.PasoReceta) { p.Oculto = si })
}

// cruzar la sube (1) o la baja (−1).
func (t *taller) cruzar(n, hacia int) {
	t.conLista(func(r model.Receta) (model.Receta, int) { return arbol.Mover(r, n, hacia) })
}

// agrupar mete en un grupo las elegidas, y desagrupar deja donde estaban las del grupo elegido.
func (t *taller) agrupar() {
	if e := t.editor(); e != nil && e.capaElegida >= 0 {
		cuales := e.elegidas()
		t.conLista(func(r model.Receta) (model.Receta, int) { return arbol.Agrupar(r, cuales) })
	}
}

func (t *taller) desagrupar() {
	e := t.editor()
	if e == nil {
		return
	}
	switch capa := e.activa(); {
	case capa == nil || capa.Tipo != model.PasoGrupo:
	case capa.Bloqueo:
		t.ajustar(func() { e.aviso = t.a.v.Traduce("editor.layerIsLocked") })
	default:
		n := e.capaElegida
		t.conLista(func(r model.Receta) (model.Receta, int) { return arbol.Desagrupar(r, n), -1 })
	}
}

// duplicar deja otra igual encima de cada una, y elegida la de más arriba.
func (t *taller) duplicar(cuales []int) {
	t.conLista(func(r model.Receta) (model.Receta, int) {
		orden, ultima := slices.Sorted(slices.Values(cuales)), 0
		for _, n := range slices.Backward(orden) {
			antes := len(arbol.Sueltas(r))
			nueva, copia := arbol.Duplicar(r, n)
			if n == orden[len(orden)-1] {
				ultima = copia
			} else {
				ultima += len(arbol.Sueltas(nueva)) - antes // las de debajo empujan a la primera
			}
			r = nueva
		}
		return r, ultima
	})
}

// quitarCapas quita esas, menos las bloqueadas.
func (t *taller) quitarCapas(cuales []int) {
	t.conLista(func(r model.Receta) (model.Receta, int) {
		capas := arbol.Sueltas(r)
		return arbol.Quitar(r, slices.DeleteFunc(slices.Clone(cuales), func(n int) bool { return capas[n].Paso.Bloqueo })), -1
	})
}

// borrarCapa quita las elegidas (Supr).
func (t *taller) borrarCapa() {
	if e := t.editor(); e != nil && e.capaElegida >= 0 {
		t.quitarCapas(e.elegidas())
	}
}

// renombrar pregunta el nombre y se lo pone.
func (t *taller) renombrar(v Vista, n int, antes string) {
	t.a.preguntar(v.Traduce("editor.layerRename"), v.Traduce("editor.layerName"), v.Traduce("ui.save"), antes, func(nombre string) {
		t.conCapas([]int{n}, func(p *api.PasoReceta) { p.Nombre = letreroLimpio(nombre) })
	})
}

// letreroLimpio es un nombre en una línea y que cabe.
func letreroLimpio(s string) string {
	letras := []rune(strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)))
	return string(letras[:min(len(letras), model.MaxNombre)])
}

// aislar enseña solo esa, o vuelve a enseñarlas todas.
func (t *taller) aislar(n int) {
	t.ajustar(func() {
		e := t.a.ed
		si := !e.aislando || n != e.capaElegida
		e.elegir(n)
		e.aislando = si
	})
}

// pulsar es tocar una capa de la lista: la elige o la suelta; con Ctrl, la suma a las elegidas,
// y con Mayúsculas, todas las que haya hasta ella. `orden` es el de la pantalla.
func (t *taller) pulsar(orden []int, n int, suma, tramo bool) {
	t.ajustar(func() {
		e := t.a.ed
		elegidas := e.elegidas()
		switch {
		case tramo && len(elegidas) > 0:
			a, b := slices.Index(orden, elegidas[0]), slices.Index(orden, n)
			nuevas := []int{elegidas[0]}
			for _, x := range orden[max(0, min(a, b)) : max(a, b)+1] {
				if x != elegidas[0] {
					nuevas = append(nuevas, x)
				}
			}
			e.elegir(nuevas...)
		case suma || tramo:
			e.elegir(alternada(elegidas, n)...)
		case len(elegidas) == 1 && elegidas[0] == n:
			e.elegir()
		default:
			e.elegir(n)
		}
	})
}

func alternada(elegidas []int, n int) []int {
	if i := slices.Index(elegidas, n); i >= 0 {
		return slices.Delete(slices.Clone(elegidas), i, i+1)
	}
	return append(slices.Clone(elegidas), n)
}

// conCtrl dice si está pulsada (Cmd en un Mac). En variable, por lo mismo que [altPulsada].
var conCtrl = func() bool {
	d, hay := fyne.CurrentApp().Driver().(desktop.Driver)
	return hay && d.CurrentKeyModifiers()&fyne.KeyModifierShortcutDefault != 0
}

// ---- Cómo se ve ----

// nombreDeCapa es el que se le puso, o lo que escribe si es un texto, o el de su tipo.
func nombreDeCapa(v Vista, p api.PasoReceta) string {
	escrito := ""
	if p.Tipo == model.PasoTexto { // una fórmula no dice qué capa es
		escrito = strings.TrimSpace(p.Texto)
	}
	return cmp.Or(p.Nombre, escrito, v.Traduce(rotuloDeCapa(p)))
}

// rotuloDeCapa es el de su tipo. Las dos mitades de una separación son grupos, y se llaman por lo que
// llevan.
func rotuloDeCapa(p api.PasoReceta) string {
	alta, mitad := p.Params["alta"]
	switch {
	case pintando.EsBorrador(p):
		return "editor.eraser"
	case p.Eje == "v":
		return "editor.flipV"
	case p.EsCompuesta():
		return "editor.compound"
	case p.Tipo == model.PasoTrazado && cualForma(&p) == "":
		return "editor.curve"
	case p.Tipo == model.PasoTrazado:
		return formaLlamada(cualForma(&p)).Rotulo
	case p.Tipo != model.PasoGrupo || !mitad:
		return catalogo().Rotulos[p.Tipo]
	case alta != 0:
		return "editor.groupDetail"
	}
	return "editor.lightAndColor"
}

func iconoDeCapa(p api.PasoReceta) iconos.Icono {
	if pintando.EsBorrador(p) {
		return iconos.Goma
	}
	if p.Tipo == model.PasoTrazado && p.Figura == "" {
		return iconos.Pluma
	}
	switch p.Tipo {
	case model.PasoClonar:
		return iconos.Sello
	case model.PasoCorregir, model.PasoRellenar, model.PasoRetoque:
		return iconos.Tirita
	case model.PasoDedo:
		return iconos.Dedo
	case model.PasoOjosRojos:
		return iconos.OjoRojo
	case model.PasoLicuar:
		return iconos.Licuar
	case model.PasoTexto:
		return iconos.Texto
	case model.PasoForma, model.PasoTrazado:
		return iconos.Formas
	case model.PasoGrupo, model.PasoSeparacion:
		return iconos.Cajas
	case model.PasoCopia:
		return iconos.Copias
	case model.PasoImagen:
		return iconos.Imagen
	case model.PasoPintura:
		return iconos.Pincel
	case model.PasoAntes:
		return iconos.Deshacer
	}
	return iconos.Capas
}

// rutas es el camino de cada una —en qué puesto está dentro de cada grupo—, que es como se
// recuerda cuáles están cerrados.
func rutas(capas []arbol.Suelta) []string {
	r := make([]string, len(capas))
	for i, c := range caminos(capas) {
		r[i] = fmt.Sprint(c)
	}
	return r
}

// caminos es lo mismo, por números.
func caminos(capas []arbol.Suelta) [][]int {
	r := make([][]int, len(capas))
	var cuenta []int
	for i, c := range capas {
		if c.Nivel >= len(cuenta) {
			cuenta = append(cuenta, 0)
		} else {
			cuenta = cuenta[:c.Nivel+1]
			cuenta[c.Nivel]++
		}
		r[i] = slices.Clone(cuenta)
	}
	return r
}

// enOrden son sus puestos de arriba abajo: lo último de cada lista, primero, y el retoque debajo
// de todo. De los grupos cerrados no se ve lo suyo.
func (t *taller) enOrden(capas []arbol.Suelta) (orden []int) {
	caminos := rutas(capas)
	var tramo func(desde, hasta int)
	tramo = func(desde, hasta int) {
		var suyas [][2]int
		for i := desde; i < hasta; {
			j := i + 1
			for j < hasta && capas[j].Nivel > capas[i].Nivel {
				j++
			}
			suyas = append(suyas, [2]int{i, j})
			i = j
		}
		for _, conCapa := range [...]bool{true, false} {
			for _, s := range slices.Backward(suyas) {
				if capas[s[0]].Paso.EsCapa() != conCapa {
					continue
				}
				orden = append(orden, s[0])
				if !t.cerrados[caminos[s[0]]] {
					tramo(s[0]+1, s[1])
				}
			}
		}
	}
	tramo(0, len(capas))
	return orden
}

// filtrando dice si se está buscando algo.
func (t *taller) filtrando() bool { return t.buscada != model.Consulta{} }

// lista es la barra de buscar y una fila por capa.
func (t *taller) lista(v Vista, d Editor, capas []arbol.Suelta) (bloques []ui.Bloque) {
	if len(capas) > 1 {
		bloques = append(bloques, ui.Bloque{Obj: t.barraDeCapas(v, d, capas)})
	}
	var orden []int
	if t.filtrando() {
		for n, c := range slices.Backward(capas) {
			if arbol.Cumple(c.Paso, t.buscada, func(p model.Paso) string { return nombreDeCapa(v, p) }) {
				orden = append(orden, n)
			}
		}
	} else {
		orden = t.enOrden(capas)
	}
	if len(orden) == 0 {
		return append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.layersNone"), tema.TextoSM, ui.Normal, "text-muted", v.Variante), 0))
	}
	t.filas = make([]filaDeCapa, len(orden))
	filas := make([]ui.Bloque, len(orden))
	for i, n := range orden {
		t.filas[i] = t.fila(v, d, capas, orden, n)
		filas[i] = ui.Bloque{Obj: t.filas[i].obj}
	}
	return append(bloques, ui.Bloque{Obj: ui.PilaBloques(filas...)})
}

// filaDeCapa es una de la lista, con lo que enseña si se le arrastra otra encima.
type filaDeCapa struct {
	n     int
	grupo bool
	obj   *fyne.Container
	marca map[arbol.Donde]fyne.CanvasObject
}

func (t *taller) fila(v Vista, d Editor, capas []arbol.Suelta, orden []int, n int) filaDeCapa {
	p, nivel := capas[n].Paso, capas[n].Nivel
	nombre, elegida := nombreDeCapa(v, p), slices.Contains(d.elegidas(), n)
	delante := make([]fyne.CanvasObject, 0, 4)
	if nivel > 0 && !t.filtrando() {
		hueco := canvas.NewRectangle(color.Transparent)
		hueco.SetMinSize(fyne.NewSize(float32(nivel)*tema.Espacio(4), 0))
		delante = append(delante, hueco)
	}
	delante = append(delante, botonDeVer(v, p.Oculto, nombre, func() { t.ocultar(d.conElla(n), !p.Oculto) }))
	if camino := rutas(capas)[n]; p.Contenedor() && !t.filtrando() {
		clave, galon := "editor.groupCollapse", iconos.ChevronAbajo
		if t.cerrados[camino] {
			clave, galon = "editor.groupExpand", iconos.ChevronDerecha
		}
		delante = append(delante, botonChico(galon, v.Traduce(clave, i18n.Vars{"name": nombre}), func() {
			t.ajustar(func() { t.cerrados[camino] = !t.cerrados[camino] })
		}))
	}
	boton := nuevaFilaArrastrable(v, nombre, iconoDeCapa(p), func() { t.pulsar(orden, n, conCtrl(), ui.MayusculasPulsadas()) })
	boton.Elegido, boton.MargenX = elegida, tema.Espacio(1.5)
	if p.Oculto {
		boton.TintaNormal = "text-muted"
	}
	if t.a != nil && !t.filtrando() && !p.Bloqueo && !ui.EsTactil() {
		boton.alArrastrar = func(en fyne.Position) { t.arrastrarCapa(n, en) }
		boton.alSoltar = t.soltarCapa
	}
	var detras []fyne.CanvasObject
	senyal := func(si bool, ic iconos.Icono, clave string) {
		if si {
			detras = append(detras, container.NewGridWrap(fyne.NewSquareSize(14), iconos.Trazo(ic, 14, "text-muted", v.Variante).Objeto()))
			boton.Nombre += ", " + v.Traduce(clave)
		}
	}
	senyal(p.Recorta, iconos.Clip, "editor.layerClipped")
	senyal(p.Enlace != "", iconos.Enlace, "editor.layerLinked")
	senyal(p.Bloqueo, iconos.Candado, "editor.layerLocked")
	senyal(p.SinIman, iconos.ImanOff, "editor.layerNoSnap")
	if p.Etiqueta > 0 && p.Etiqueta <= len(catalogo().Etiquetas) {
		x := catalogo().Etiquetas[p.Etiqueta-1]
		punto := canvas.NewCircle(colorDeEtiqueta(p.Etiqueta))
		delante = append(delante, container.NewGridWrap(fyne.NewSquareSize(tema.Espacio(2.5)), punto))
		boton.Nombre += ", " + v.Traduce(x.Rotulo)
	}
	rotulo := v.Traduce("editor.layerOptions", i18n.Vars{"name": nombre})
	var menu *ui.BotonIcono
	menu = botonChico(iconos.Puntos, rotulo, func() { mostrarMenu(rotulo, menu, t.menuDeCapa(v, d, capas, n, menu)) })
	menu.Inerte = d.apagado()
	detras = append(detras, menu)

	fondo := canvas.NewRectangle(color.Transparent)
	if fondo.CornerRadius = tema.RadioSM; elegida {
		fondo.FillColor = tema.Color("selected", v.Variante)
	}
	f := filaDeCapa{n: n, grupo: p.Contenedor(), marca: map[arbol.Donde]fyne.CanvasObject{}}
	raya := func(donde arbol.Donde) fyne.CanvasObject {
		o := canvas.NewRectangle(tema.Color("primary", v.Variante))
		o.SetMinSize(fyne.NewSize(0, 2))
		o.Hide()
		f.marca[donde] = o
		return o
	}
	aro := canvas.NewRectangle(color.Transparent)
	aro.CornerRadius, aro.StrokeWidth, aro.StrokeColor = tema.RadioSM, 2, tema.Color("primary", v.Variante)
	aro.Hide()
	f.marca[arbol.Dentro] = aro
	f.obj = container.NewStack(fondo,
		container.NewBorder(nil, nil, enMedio(delante...), enMedio(detras...), boton),
		container.NewBorder(raya(arbol.Encima), raya(arbol.Debajo), nil, nil), aro)
	return f
}

// enMedio los pone en fila, cada uno a su tamaño y a media altura (`flex items-center gap-1`).
func enMedio(objs ...fyne.CanvasObject) *fyne.Container {
	fila := container.New(layout.NewCustomPaddedHBoxLayout(tema.Espacio(1)))
	for _, o := range objs {
		fila.Add(container.NewCenter(o))
	}
	return fila
}

func colorDeEtiqueta(n int) color.NRGBA {
	c, _ := deHex(catalogo().Etiquetas[n-1].Color)
	return deCanales(c)
}

func botonChico(ic iconos.Icono, rotulo string, al func()) *ui.BotonIcono {
	b := ui.NuevoBotonIcono(ic, rotulo, al)
	b.Lado, b.TamIcono = ui.LadoIconoSM, 16
	return b
}

// botonDeVer es el ojo de una capa, un efecto o una parte de una máscara.
func botonDeVer(v Vista, oculto bool, nombre string, al func()) *ui.BotonIcono {
	clave, icono := "editor.layerHide", iconos.Ojo
	if oculto {
		clave, icono = "editor.layerShow", iconos.OjoTachado
	}
	return botonChico(icono, v.Traduce(clave, i18n.Vars{"name": nombre}), al)
}

// ---- Arrastrar ----

// filaArrastrable es el nombre de una capa, que con el ratón se arrastra a otro sitio de la
// lista. Con el dedo, arrastrar es mover el panel: para eso está el menú de cada una.
type filaArrastrable struct {
	BotonEditor
	alArrastrar func(fyne.Position)
	alSoltar    func()
}

var _ fyne.Draggable = (*filaArrastrable)(nil)

func nuevaFilaArrastrable(v Vista, rotulo string, icono iconos.Icono, al func()) *filaArrastrable {
	f := &filaArrastrable{BotonEditor: BotonEditor{Rotulo: rotulo, Peso: ui.Normal}}
	f.Nombre, f.AlPulsar = rotulo, al
	f.dePlano(v, icono)
	f.ExtendBaseWidget(f)
	return f
}

// Dragged la lleva.
func (f *filaArrastrable) Dragged(e *fyne.DragEvent) {
	if f.alArrastrar != nil {
		f.alArrastrar(e.AbsolutePosition)
	}
}

// DragEnd la deja donde está la marca.
func (f *filaArrastrable) DragEnd() {
	if f.alSoltar != nil {
		f.alSoltar()
	}
}

// llevada es la capa que se está arrastrando por la lista, y dónde caería.
type llevada struct {
	n, junto int // junto, −1: en ningún sitio
	donde    arbol.Donde
	rueda    ui.AutoScrollArrastre
}

func (t *taller) arrastrarCapa(n int, en fyne.Position) {
	e := t.editor()
	if e == nil {
		return
	}
	if t.llevada == nil {
		t.llevada = &llevada{n: n, junto: -1}
	}
	l := t.llevada
	if t.panel != nil {
		l.rueda.Actualizar(t.panel, en, func(_, dy float32) {
			t.panel.ScrollToOffset(t.panel.Offset.AddXY(0, dy))
			t.marcarCaida(en)
		})
	}
	t.marcarCaida(en)
}

// marcarCaida enseña dónde caería la que se lleva: encima, debajo o dentro de la fila que haya
// ahí.
func (t *taller) marcarCaida(en fyne.Position) {
	l, r := t.llevada, model.Receta(t.a.ed.receta)
	l.junto = -1
	for _, f := range t.filas {
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(f.obj)
		y := (en.Y - pos.Y) / max(1, f.obj.Size().Height)
		if f.n != l.n && y >= 0 && y < 1 && en.X >= pos.X && en.X < pos.X+f.obj.Size().Width {
			switch {
			case f.grupo && y > 0.3 && y < 0.75:
				l.donde = arbol.Dentro
			case y < 0.5:
				l.donde = arbol.Encima
			default:
				l.donde = arbol.Debajo
			}
			if nueva, _ := arbol.Llevar(r, l.n, f.n, l.donde); !api.Receta(nueva).Igual(api.Receta(r)) {
				l.junto = f.n
			}
		}
		for donde, m := range f.marca {
			if si := l.junto == f.n && donde == l.donde; si != m.Visible() {
				if si {
					m.Show()
				} else {
					m.Hide()
				}
			}
		}
	}
}

func (t *taller) soltarCapa() {
	l := t.llevada
	if l == nil {
		return
	}
	l.rueda.Parar()
	t.llevada = nil
	if l.junto >= 0 {
		t.conLista(func(r model.Receta) (model.Receta, int) { return arbol.Llevar(r, l.n, l.junto, l.donde) })
	}
}

// dejarDeLlevar la suelta donde estaba (Escape). Dice si se llevaba alguna.
func (t *taller) dejarDeLlevar() bool {
	if t.llevada == nil {
		return false
	}
	t.llevada.junto = -1
	t.soltarCapa()
	t.a.pintarEditor()
	return true
}

// ---- El menú de una ----

func (t *taller) menuDeCapa(v Vista, d Editor, capas []arbol.Suelta, n int, boton fyne.CanvasObject) []fyne.CanvasObject {
	p, r, cuales := capas[n].Paso, model.Receta(d.Receta), d.conElla(n)
	accion := func(ic iconos.Icono, clave string, inerte bool, al func()) *ui.ElementoMenu {
		x := ui.NuevoElementoMenu(v.Traduce(clave), ic, al)
		x.Inerte = inerte
		return x
	}
	llevar := func(como func(model.Receta) (model.Receta, int)) func() { return func() { t.conLista(como) } }
	marca := func(clave string, puesta bool, al func()) fyne.CanvasObject {
		return marcable(opcionDeMenu{v.Traduce(clave), puesta, al})
	}
	mover := []fyne.CanvasObject{
		accion(iconos.ChevronArriba, "editor.layerUp", p.Bloqueo || arbol.Vecina(r, n, 1) < 0, func() { t.cruzar(n, 1) }),
		accion(iconos.ChevronAbajo, "editor.layerDown", p.Bloqueo || arbol.Vecina(r, n, -1) < 0, func() { t.cruzar(n, -1) }),
	}
	for _, hacia := range [...]int{-1, 1} { // el grupo de al lado en el que cabría
		if m := arbol.Vecina(r, n, hacia); m >= 0 && capas[m].Paso.Admite(p) {
			mover = append(mover, accion(iconos.Ninguno, "editor.layerIntoGroup", p.Bloqueo, llevar(func(r model.Receta) (model.Receta, int) {
				return arbol.Llevar(r, n, m, arbol.Dentro)
			})))
			break
		}
	}
	if capas[n].Nivel > 0 {
		mover = append(mover, accion(iconos.Ninguno, "editor.layerOutOfGroup", p.Bloqueo, llevar(func(r model.Receta) (model.Receta, int) { return arbol.Sacar(r, n) })))
	}
	hacer := []fyne.CanvasObject{
		accion(iconos.Lapiz, "editor.layerRename", false, func() { t.renombrar(v, n, nombreDeCapa(v, p)) }),
		accion(iconos.Copias, "editor.layerDuplicate", false, func() { t.duplicar(cuales) }),
	}
	var como []fyne.CanvasObject
	if p.EsCapa() {
		hacer = append(hacer, accion(iconos.Cajas, "editor.groupLayers", false, llevar(func(r model.Receta) (model.Receta, int) { return arbol.Agrupar(r, cuales) })))
		if p.Tipo == model.PasoGrupo || p.EsCompuesta() {
			hacer = append(hacer, accion(iconos.Ninguno, "editor.ungroup", p.Bloqueo, llevar(func(r model.Receta) (model.Receta, int) { return arbol.Desagrupar(r, n), -1 })))
		}
		como = append(como,
			marca("editor.layerClip", p.Recorta, func() { t.conCapas(cuales, func(q *api.PasoReceta) { q.Recorta = !q.Recorta }) }),
			marca("editor.layerIsolate", d.aislando && n == d.capaElegida, func() { t.aislar(n) }))
	}
	como = append(como, marca("editor.layerLock", p.Bloqueo, func() {
		t.conCapas(cuales, func(q *api.PasoReceta) { q.Bloqueo = !p.Bloqueo })
	}))
	if slices.Contains([]string{model.PasoTexto, model.PasoForma, model.PasoTrazado, model.PasoImagen, model.PasoGrupo}, p.Tipo) { // las que ocupan un sitio suyo
		como = append(como, marca("editor.layerNoSnap", p.SinIman, func() {
			t.conCapas(cuales, func(q *api.PasoReceta) { q.SinIman = !p.SinIman })
		}))
	}
	if p.Enlace != "" {
		como = append(como, accion(iconos.Enlace, "editor.layerUnlink", false, llevar(func(r model.Receta) (model.Receta, int) { return arbol.Desenlazar(r, n), n })))
	} else if len(cuales) > 1 {
		como = append(como, accion(iconos.Enlace, "editor.layerLink", false, llevar(func(r model.Receta) (model.Receta, int) { return arbol.Enlazar(r, cuales), n })))
	}
	etiqueta := accion(iconos.Etiqueta, "editor.layerTag", false, func() { t.menuDeEtiqueta(v, p.Etiqueta, cuales, boton) })
	if p.Etiqueta > 0 {
		etiqueta.PuntoColor = colorDeEtiqueta(p.Etiqueta)
		etiqueta.Icono = iconos.Ninguno
	}
	como = append(como, etiqueta)

	borrar := accion(iconos.Papelera, "editor.layerDelete", !slices.ContainsFunc(cuales, func(n int) bool { return !capas[n].Paso.Bloqueo }), func() { t.quitarCapas(cuales) })
	borrar.Peligro = true
	return gruposConFilete(
		[]fyne.CanvasObject{marca("gallery.select", slices.Contains(d.elegidas(), n), func() { // con el dedo no hay Ctrl
			t.ajustar(func() { t.a.ed.elegir(alternada(t.a.ed.elegidas(), n)...) })
		})},
		mover, hacer, como, t.loQueNoComparte(v, p, n), []fyne.CanvasObject{borrar})
}

// loQueNoComparte es lo que una capa enlazada se queda para sí.
func (t *taller) loQueNoComparte(v Vista, p api.PasoReceta, n int) []fyne.CanvasObject {
	if p.Enlace == "" {
		return nil
	}
	opciones := make([]opcionDeMenu, len(catalogo().Compartido))
	for i, c := range catalogo().Compartido {
		opciones[i] = opcionDeMenu{v.Traduce(c.Rotulo), slices.Contains(p.Propios, c.ID), func() {
			t.conCapas([]int{n}, func(q *api.PasoReceta) {
				if i := slices.Index(q.Propios, c.ID); i >= 0 {
					q.Propios = slices.Delete(q.Propios, i, i+1)
				} else {
					q.Propios = append(q.Propios, c.ID)
				}
			})
		}}
	}
	return grupoDeMenu(v, "editor.layerNotShared", opciones...)
}

// menuDeEtiqueta son los colores con que se marca, en su propio menú.
func (t *taller) menuDeEtiqueta(v Vista, puesta int, cuales []int, boton fyne.CanvasObject) {
	poner := func(n int) func() {
		return func() { t.conCapas(cuales, func(p *api.PasoReceta) { p.Etiqueta = n }) }
	}
	opciones := append(make([]fyne.CanvasObject, 0, 1+len(catalogo().Etiquetas)), marcable(opcionDeMenu{v.Traduce("editor.tagNone"), puesta == 0, poner(0)}))
	for i, x := range catalogo().Etiquetas {
		o := marcable(opcionDeMenu{v.Traduce(x.Rotulo), puesta == i+1, poner(i + 1)})
		o.PuntoColor = colorDeEtiqueta(i + 1)
		opciones = append(opciones, o)
	}
	mostrarMenu(v.Traduce("editor.layerTag"), boton, opciones)
}

// ---- Buscar y guardar qué se ve ----

func (t *taller) barraDeCapas(v Vista, d Editor, capas []arbol.Suelta) fyne.CanvasObject {
	campo := vivo(t, "buscar", func() *ui.Entrada {
		e := ui.NuevaEntrada(v.Traduce("editor.layerSearch")).Con(ui.CampoSM)
		e.Rotulo = v.Traduce("editor.layerSearch")
		return e
	})
	campo.AlCambiar(nil)
	if campo.Texto() != t.buscada.Nombre {
		campo.PonerTexto(t.buscada.Nombre)
	}
	campo.AlCambiar(func(s string) { t.ajustar(func() { t.buscada.Nombre = letreroLimpio(s) }) })
	campo.Inerte(d.apagado())

	var filtro, estados *ui.BotonIcono
	rotulo := v.Traduce("editor.layerFilter")
	filtro = botonChico(iconos.Etiqueta, rotulo, func() { mostrarMenu(rotulo, filtro, t.menuDeFiltro(v, capas)) })
	filtro.Pulsado = t.buscada.Tipo != "" || t.buscada.Etiqueta != nil || t.buscada.Bloqueo != nil
	nombre := v.Traduce("editor.states")
	estados = botonChico(iconos.Album, nombre, func() { mostrarMenu(nombre, estados, t.menuDeEstados(v, d)) })
	filtro.Inerte, estados.Inerte = d.apagado(), d.apagado()
	botones := []fyne.CanvasObject{filtro, estados}
	if d.DeFrente {
		botones = botones[:1]
	}
	return container.NewBorder(nil, nil, nil, enMedio(botones...), campo)
}

// menuDeFiltro elige las de un tipo, un color o las bloqueadas.
func (t *taller) menuDeFiltro(v Vista, capas []arbol.Suelta) []fyne.CanvasObject {
	con := func(como func(*model.Consulta)) func() { return func() { t.ajustar(func() { como(&t.buscada) }) } }
	tipos := []opcionDeMenu{{v.Traduce("editor.layerAny"), t.buscada.Tipo == "", con(func(c *model.Consulta) { c.Tipo = "" })}}
	vistos := map[string]bool{}
	for _, s := range capas {
		if tipo := s.Paso.Tipo; !vistos[tipo] {
			vistos[tipo] = true
			tipos = append(tipos, opcionDeMenu{v.Traduce(catalogo().Rotulos[tipo]), t.buscada.Tipo == tipo, con(func(c *model.Consulta) { c.Tipo = tipo })})
		}
	}
	colores := append(make([]fyne.CanvasObject, 0, 3+len(catalogo().Etiquetas)), rotuloDeMenu(v, "editor.layerTag"), marcable(opcionDeMenu{
		v.Traduce("editor.layerAny"), t.buscada.Etiqueta == nil, con(func(c *model.Consulta) { c.Etiqueta = nil }),
	}))
	for n := range len(catalogo().Etiquetas) + 1 {
		rotulo := "editor.tagNone"
		if n > 0 {
			rotulo = catalogo().Etiquetas[n-1].Rotulo
		}
		o := marcable(opcionDeMenu{v.Traduce(rotulo), t.buscada.Etiqueta != nil && *t.buscada.Etiqueta == n, con(func(c *model.Consulta) { c.Etiqueta = &n })})
		if n > 0 {
			o.PuntoColor = colorDeEtiqueta(n)
		}
		colores = append(colores, o)
	}
	bloqueadas := marcable(opcionDeMenu{v.Traduce("editor.layerLocked"), t.buscada.Bloqueo != nil, con(func(c *model.Consulta) {
		if c.Bloqueo != nil {
			c.Bloqueo = nil
			return
		}
		si := true
		c.Bloqueo = &si
	})})
	return gruposConFilete(grupoDeMenu(v, "editor.layerKind", tipos...), colores, []fyne.CanvasObject{bloqueadas})
}

// menuDeEstados son las combinaciones guardadas de capas a la vista. Buscando, lo que se guarda
// es la búsqueda: enseña las que la cumplan cuando se aplique.
func (t *taller) menuDeEstados(v Vista, d Editor) []fyne.CanvasObject {
	aplicar, quitar := make([]fyne.CanvasObject, 0, len(d.Receta.Estados)), make([]fyne.CanvasObject, 0, len(d.Receta.Estados))
	for _, e := range d.Receta.Estados {
		ic := iconos.Ojo
		if e.Consulta != nil {
			ic = iconos.Buscar
		}
		aplicar = append(aplicar, ui.NuevoElementoMenu(e.Nombre, ic, func() {
			t.conEstados(func(r model.Receta) model.Receta {
				return arbol.Aplicar(r, e.Nombre, func(p model.Paso) string { return nombreDeCapa(v, p) })
			})
		}))
		x := ui.NuevoElementoMenu(v.Traduce("editor.stateDelete", i18n.Vars{"name": e.Nombre}), iconos.Papelera, func() {
			t.conEstados(func(r model.Receta) model.Receta { return arbol.SinEstado(r, e.Nombre) })
		})
		x.Peligro = true
		quitar = append(quitar, x)
	}
	clave := "editor.stateSave"
	if t.filtrando() {
		clave = "editor.stateSaveQuery"
	}
	guardar := ui.NuevoElementoMenu(v.Traduce(clave), iconos.Mas, func() { t.guardarEstado(v) })
	guardar.Inerte = len(d.Receta.Estados) >= model.MaxEstados
	return gruposConFilete(aplicar, []fyne.CanvasObject{guardar}, quitar)
}

func (t *taller) guardarEstado(v Vista) {
	t.a.preguntar(v.Traduce("editor.stateSave"), v.Traduce("editor.stateName"), v.Traduce("ui.save"), "", func(s string) {
		nombre := letreroLimpio(s)
		if nombre == "" {
			return
		}
		var consulta *model.Consulta
		if t.filtrando() {
			c := t.buscada
			c.Resto = true
			consulta = &c
		}
		t.conEstados(func(r model.Receta) model.Receta { return arbol.ConEstado(r, nombre, consulta) })
	})
}

// conEstados cambia qué se ve, y no a cuál se eligió.
func (t *taller) conEstados(como func(model.Receta) model.Receta) {
	if e := t.editor(); e != nil {
		t.a.cambiarReceta(api.Receta(como(model.Receta(e.receta))))
	}
}
