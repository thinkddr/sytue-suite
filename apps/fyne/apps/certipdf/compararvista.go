// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"errors"
	"image/color"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// aumentosComparados es lo que mide la página respecto a su columna, a cada pulsación.
var aumentosComparados = []float64{0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4}

const (
	// conListaAlLado: por debajo, la lista se abre encima de las páginas.
	conListaAlLado float32 = 64 * tema.Rem
	anchoDeCambios float32 = 20 * tema.Rem
	anchoDelCajon  float32 = 22 * tema.Rem
	// anchoDeVisual es `max-w-3xl`.
	anchoDeVisual float32 = 48 * tema.Rem
)

// vistaComparada son dos documentos uno al lado del otro, a toda la pantalla: las páginas con lo que
// cambia marcado, la lista de cambios y, en «Visual», lo que cambia a la vista. Es el
// `VistaComparada.tsx` de la web. Los documentos no se tocan: lo único que se guarda, si se pide, es
// una copia con los cambios comentados.
type vistaComparada struct {
	p     *Pantalla
	x     *comparador
	ctx   context.Context //nolint:containedctx // lo que pide la vista dura lo que ella
	parar context.CancelFunc
	// este es el que está abierto, y otro, aquel con el que se compara.
	este, otro *Contenido
	resultado  motor.ComparacionLado

	k       *cotejado
	alReves bool
	ocultas map[string]bool
	// actual es el cambio en que se está; -1, ninguno.
	actual int
	// lado es el que se ve si no caben los dos.
	lado     ladoComparado
	aumento  float64
	conLista bool
	cerrada  bool

	// enVisual es lo que se mira, y visual, lo que ha salido: tarda, y se hace la primera vez.
	enVisual bool
	visual   *modoVisual

	guarda copiaComentada

	ancho                                float32
	raiz                                 *fyne.Container
	paginas                              *paginasComparadas
	vistaPaginas                         fyne.CanvasObject
	lista                                *listaDeCambios
	modo, cualSeVe                       *ui.Segmentado
	anterior, siguiente, intercambia     *ui.BotonIcono
	alejar, acercarse, abreLista, cierra *ui.BotonIcono
	porCiento, abajo                     *Accion
	cuenta, cuentaAbajo                  *ui.Rotulo
	frase                                *ui.Parrafo
}

func nuevaVistaComparada(p *Pantalla, x *comparador, otro *Contenido, r motor.ComparacionLado) *vistaComparada {
	v := &vistaComparada{
		p: p, x: x, este: p.Contenido, otro: otro, resultado: r, k: cotejar(r, false),
		ocultas: map[string]bool{}, actual: -1, lado: elSegundo, aumento: 1, ancho: p.ancho,
	}
	v.ctx, v.parar = context.WithCancel(p.ctx)
	if len(v.k.cambios) > 0 {
		v.actual = 0
	}
	v.paginas = nuevasPaginasComparadas(v)
	v.vistaPaginas = v.paginas.objeto()
	v.lista = nuevaListaDeCambios(v)
	v.mandos()
	v.raiz = container.New(marcoComparado{v})
	v.rehacer()
	return v
}

// marcoComparado se entera del ancho, que decide qué cabe.
type marcoComparado struct{ v *vistaComparada }

func (marcoComparado) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (m marcoComparado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if m.v.ancho != t.Width {
		m.v.ancho = t.Width
		m.v.rehacer() // vuelve a pasar por aquí, con lo que toca a este ancho
		return
	}
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}

// ---- Quién es cada uno ----

// cual es de quién es ese lado: 0 el abierto, 1 el otro. El que se firmó va siempre el primero.
func (v *vistaComparada) cual(l ladoComparado) int {
	if v.alReves || v.x.firma > 0 {
		return 1 - int(l)
	}
	return int(l)
}

func (v *vistaComparada) contenidoDe(l ladoComparado) *Contenido {
	if v.cual(l) == 0 {
		return v.este
	}
	return v.otro
}

func (v *vistaComparada) paginasDe(l ladoComparado) []Pagina { return v.contenidoDe(l).Paginas }

// pagina es esa, contada desde uno. Una que está dañada puede faltar en la lista.
func (v *vistaComparada) pagina(l ladoComparado, n int) Pagina {
	if ps := v.paginasDe(l); n <= len(ps) {
		return ps[n-1]
	}
	return Pagina{Numero: n}
}

func (v *vistaComparada) nombrePagina(l ladoComparado, n int) string {
	return v.contenidoDe(l).NombreDePagina(n)
}

// seLlaman son los nombres de los dos, el de la izquierda primero. Dos versiones suelen llamarse
// igual: lo que las distingue es dónde están.
func (v *vistaComparada) seLlaman() [2]string {
	este := v.x.abierto.Ruta()
	otro, corto := v.x.turno.ruta, path.Base(v.x.turno.ruta)
	switch {
	case v.x.firma > 0:
		otro = v.p.t("pdf.compare.signed")
		corto = otro
	case v.x.turno.local != "":
		otro = filepath.Base(v.x.turno.local)
		corto = otro
	}
	if path.Base(este) != corto {
		este, otro = path.Base(este), corto
	}
	n := [2]string{este, otro}
	return [2]string{n[v.cual(elPrimero)], n[v.cual(elSegundo)]}
}

func (v *vistaComparada) titulo() string {
	if v.x.firma > 0 {
		return v.p.t("pdf.compare.sinceSigned")
	}
	return v.p.t("pdf.dialog.comparar.title")
}

// ---- Lo que se hace ----

// visibles son los cambios que dejan ver los filtros.
func (v *vistaComparada) visibles() (out []int) {
	for i := range v.k.cambios {
		if !v.ocultas[v.k.cambios[i].filtro] {
			out = append(out, i)
		}
	}
	return out
}

// elegir pasa a ese cambio sin mover las páginas.
func (v *vistaComparada) elegir(cual int) {
	v.actual = cual
	v.paginas.elegir()
	v.lista.elegir()
	v.alDia()
}

// ir lleva a él; con lado, a donde está en ese documento.
func (v *vistaComparada) ir(cual int, lado *ladoComparado) {
	v.elegir(cual)
	v.paginas.llevar(cual, lado)
	v.cualSeVe.Elegida = int(v.lado)
	v.cualSeVe.Refresh()
	v.verLista(false)
}

// mover pasa al siguiente o al anterior, dando la vuelta.
func (v *vistaComparada) mover(paso int) {
	if ven := v.visibles(); len(ven) > 0 {
		v.ir(ven[moverParada(max(slices.Index(ven, v.actual), 0), len(ven), paso)], nil)
	}
}

// filtrar enseña o esconde una clase. Se sigue en el cambio que se miraba o, si ya no se ve, en el
// siguiente.
func (v *vistaComparada) filtrar(clase string) {
	v.ocultas[clase] = !v.ocultas[clase]
	ven, antes := v.visibles(), v.actual
	v.actual = -1
	if len(ven) > 0 {
		v.actual = ven[len(ven)-1]
		if i := slices.IndexFunc(ven, func(c int) bool { return c >= antes }); i >= 0 {
			v.actual = ven[i]
		}
	}
	v.paginas.rehacer()
	v.lista.alDia()
	v.rehacer()
}

func (v *vistaComparada) verLista(si bool) {
	if v.conLista == si {
		return
	}
	v.conLista = si
	if c := v.lista.lienzo(); c != nil && !si && c.Focused() == fyne.Focusable(v.lista) {
		c.Unfocus()
	}
	v.rehacer()
}

func (v *vistaComparada) intercambiar() {
	v.alReves, v.lado = !v.alReves, 1-v.lado
	v.k = cotejar(v.resultado, v.alReves)
	v.paginas.rehacer()
	v.lista.alDia()
	if v.visual != nil {
		v.visual.comparar()
	}
	v.rehacer()
}

func (v *vistaComparada) verVisual(si bool) {
	if v.enVisual = si; si && v.visual == nil {
		v.visual = &modoVisual{v: v, sens: sensibilidadPorDefecto}
		v.visual.comparar()
	}
	v.modo.Elegida = 0
	if si {
		v.modo.Elegida = 1
	}
	v.modo.Refresh()
	v.rehacer()
}

// acercar cambia el tamaño de las páginas. Lo que hay en ese punto de la columna no se mueve.
func (v *vistaComparada) acercar(nuevo float64, en *fyne.Position) {
	nuevo = min(max(nuevo, aumentosComparados[0]), aumentosComparados[len(aumentosComparados)-1])
	if nuevo != v.aumento {
		v.paginas.medir(func() { v.aumento = nuevo }, en)
		v.alDia()
	}
}

// aumentar pasa al tamaño siguiente o al anterior.
func (v *vistaComparada) aumentar(mas bool) {
	nuevo := v.aumento
	for _, x := range aumentosComparados {
		if mas && x > v.aumento {
			nuevo = x
			break
		}
		if !mas && x < v.aumento {
			nuevo = x
		}
	}
	v.acercar(nuevo, nil)
}

func (p *Pantalla) ponerComparada(v *vistaComparada) {
	p.PanelAbierto = false
	p.pararBajada()
	p.comparada = v
	p.Recomponer()
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
		c.Unfocus() // las teclas son de la vista
	}
}

// cerrar vuelve al documento, que está como estaba.
func (v *vistaComparada) cerrar() {
	v.cerrada = true
	v.parar()
	if v.p.comparada == v {
		v.p.comparada = nil
		v.p.Recomponer()
	}
}

// atras cierra la lista, si está abierta encima de las páginas, y si no, la vista.
func (v *vistaComparada) atras() {
	if v.conLista && v.ancho < conListaAlLado {
		v.verLista(false)
		return
	}
	v.cerrar()
}

func (v *vistaComparada) tecla(e *fyne.KeyEvent) {
	d := v.paginas.desplazar
	if v.enVisual {
		d = v.visual.desplazar
	}
	ventana := d.Size().Height * 0.9
	mover := func(dx, dy float32) {
		d.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DX: -dx, DY: -dy}})
	}
	switch e.Name {
	case fyne.KeyEscape:
		v.atras()
	case fyne.KeyF3:
		if paso := 1; !v.enVisual {
			if mayusculas() {
				paso = -1
			}
			v.mover(paso)
		}
	case fyne.KeyDown:
		mover(0, 40)
	case fyne.KeyUp:
		mover(0, -40)
	case fyne.KeyLeft:
		mover(-40, 0)
	case fyne.KeyRight:
		mover(40, 0)
	case fyne.KeyPageDown, fyne.KeySpace:
		mover(0, ventana)
	case fyne.KeyPageUp:
		mover(0, -ventana)
	case fyne.KeyHome:
		mover(0, -d.Content.Size().Height)
	case fyne.KeyEnd:
		mover(0, d.Content.Size().Height)
	default:
	}
}

// atajo es Ctrl y esa tecla. Los demás son del documento de debajo, que no se ve.
func (v *vistaComparada) atajo(k fyne.KeyName) {
	if v.enVisual {
		return
	}
	switch k {
	case fyne.KeyPlus, fyne.KeyEqual:
		v.aumentar(true)
	case fyne.KeyMinus:
		v.aumentar(false)
	case fyne.Key0:
		v.acercar(1, nil)
	default:
	}
}

// ---- Cómo se ve ----

// mandos son los que se quedan aunque lo demás se vuelva a hacer: con uno enfocado, sigue enfocado.
func (v *vistaComparada) mandos() {
	t := v.p.t
	v.modo = ui.NuevoSegmentado(t("pdf.dialog.comparar.modo.aria"),
		[]string{t("pdf.dialog.comparar.modo.texto"), t("pdf.dialog.comparar.modo.visual")}, func(i int) { v.verVisual(i == 1) })
	v.anterior = iconoParaElDedo(iconos.ChevronIzquierda, t("pdf.compare.previous"), func() { v.mover(-1) })
	v.siguiente = iconoParaElDedo(iconos.ChevronDerecha, t("pdf.compare.next"), func() { v.mover(1) })
	v.intercambia = iconoParaElDedo(iconos.Intercambiar, t("pdf.compare.swap"), v.intercambiar)
	v.alejar = iconoParaElDedo(iconos.Menos, t("pdf.zoom.out"), func() { v.aumentar(false) })
	v.acercarse = iconoParaElDedo(iconos.Mas, t("pdf.zoom.in"), func() { v.aumentar(true) })
	v.abreLista = iconoParaElDedo(iconos.Lista, t("pdf.compare.list"), func() { v.verLista(!v.conLista) })
	v.cierra = iconoParaElDedo(iconos.Cerrar, t("pdf.close"), v.cerrar)
	v.porCiento = NuevaAccion("", func() { v.acercar(1, nil) })
	v.porCiento.Escalon, v.porCiento.Peso = tema.TextoSM, ui.Normal
	v.porCiento.Ancho = tema.Espacio(14)
	v.abajo = NuevaAccion("", func() { v.verLista(true) })
	v.abajo.Radio = tema.RadioMD
	v.cuenta = ui.NuevoRotulo("", tema.TextoSM, ui.Normal, "text")
	v.cuentaAbajo = ui.NuevoRotulo("", tema.Texto2XS, ui.Normal, "text-muted")
	v.frase = ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Recortado(1)
	v.cualSeVe = ui.NuevoSegmentado(t("pdf.compare.which"), nil, func(i int) {
		v.lado = ladoComparado(i)
		v.paginas.rehacer()
	})
	v.cualSeVe.Rejilla = 2
}

// cuentaYFrase son «Cambio 2 de 5» y qué es.
func (v *vistaComparada) cuentaYFrase() (cuenta, frase string) {
	ven := v.visibles()
	i := slices.Index(ven, v.actual)
	if i < 0 {
		return v.p.t("pdf.compare.none"), ""
	}
	return v.p.tv("pdf.compare.nth", i18n.Vars{"n": i + 1, "total": len(ven)}), v.k.cambios[v.actual].enUnaFrase(v.p.t)
}

func (v *vistaComparada) dondeSeEsta() string {
	cuenta, frase := v.cuentaYFrase()
	return strings.TrimSpace(cuenta + ". " + frase)
}

// alDia pone en los mandos en qué cambio se está y a qué tamaño.
func (v *vistaComparada) alDia() {
	v.cuenta.Texto, v.frase.Texto = v.cuentaYFrase()
	v.cuentaAbajo.Texto = v.cuenta.Texto
	v.abajo.Nombre = v.dondeSeEsta()
	nada := v.actual < 0
	v.anterior.Inerte, v.siguiente.Inerte, v.abajo.Inerte = nada, nada, nada
	v.porCiento.Texto = i18n.FormatPercent(i18n.Locale(v.p.Idioma), v.aumento)
	v.porCiento.Nombre = v.porCiento.Texto + " · " + v.p.t("pdf.zoom.width")
	v.alejar.Inerte = v.aumento <= aumentosComparados[0]
	v.acercarse.Inerte = v.aumento >= aumentosComparados[len(aumentosComparados)-1]
	for _, o := range []fyne.CanvasObject{v.cuenta, v.frase, v.cuentaAbajo, v.abajo, v.anterior, v.siguiente, v.porCiento, v.alejar, v.acercarse} {
		o.Refresh()
	}
}

func (v *vistaComparada) rehacer() {
	v.alDia()
	v.raiz.Objects = []fyne.CanvasObject{ui.NuevoLiso("surface"), container.New(ui.Pila{Elastico: 1}, v.barra(), v.cuerpo())}
	v.raiz.Refresh()
}

func (v *vistaComparada) barra() fyne.CanvasObject {
	px, py := tema.Espacio(3), tema.Espacio(1.5)
	junto := func(objs ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(filaCentrada{tema.Espacio(1)}, objs...)
	}
	objs := []fyne.CanvasObject{v.modo}
	fin := []fyne.CanvasObject{v.cierra}
	derecha := 1
	if !v.enVisual {
		if v.ancho >= conListaAlLado {
			objs = append(objs, junto(v.anterior, container.New(alMenos(tema.Espacio(32)), v.cuenta), v.siguiente))
		} else {
			fin = []fyne.CanvasObject{v.abreLista, v.cierra}
		}
		derecha = len(objs)
		if v.ancho >= cabenDos {
			objs = append(objs, junto(v.alejar, v.porCiento, v.acercarse))
		}
	}
	objs = append(objs, junto(fin...))
	fila := container.New(ui.FilaAuto{Hueco: tema.Espacio(4), Derecha: derecha, Partir: true, SaltoFila: tema.Espacio(1)}, objs...)
	return container.New(conLineaAbajo{}, filete(), container.New(ui.Margen{Izq: px, Arr: py, Der: px, Abj: py},
		ui.AlAnchoFluido(v.ancho-2*px, fila)))
}

// filete es la raya de un píxel que separa las partes.
func filete() fyne.CanvasObject {
	return ui.NuevoLisoCon(func(v tema.Variante) color.NRGBA { return ui.BordeSobre("border", "surface", v) })
}

// alMenos centra al hijo en un ancho que no baja de ese.
type alMenos float32

func (a alMenos) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(max(m.Width, float32(a)), m.Height)
}

func (a alMenos) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Resize(m)
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
}

func (v *vistaComparada) cuerpo() fyne.CanvasObject {
	if v.enVisual {
		return v.visual.vista(v.ancho)
	}
	if v.ancho >= conListaAlLado {
		return container.New(conCajon{anchoDeCambios}, v.izquierda(v.ancho-anchoDeCambios), v.lateral(anchoDeCambios))
	}
	if !v.conLista {
		return v.izquierda(v.ancho)
	}
	ancho := min(anchoDelCajon, v.ancho)
	return container.New(conCajon{-ancho}, v.izquierda(v.ancho), v.lateral(ancho))
}

// conCajon pone el segundo a la derecha, con ese ancho; en negativo, encima del primero.
type conCajon struct{ ancho float32 }

func (conCajon) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (a conCajon) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	suyo := max(a.ancho, -a.ancho)
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width-max(a.ancho, 0), t.Height))
	objs[1].Move(fyne.NewPos(t.Width-suyo, 0))
	objs[1].Resize(fyne.NewSize(suyo, t.Height))
}

// izquierda son las páginas, con de quién es cada una, y lo que haya que avisar.
func (v *vistaComparada) izquierda(ancho float32) fyne.CanvasObject {
	objs := append([]fyne.CanvasObject{v.nombres(ancho)}, v.avisos(ancho)...)
	elastico := len(objs)
	objs = append(objs, v.vistaPaginas)
	if v.ancho < conListaAlLado {
		m := tema.Espacio(1)
		texto := ancho - 2*m - 2*m - v.anterior.MinSize().Width - v.siguiente.MinSize().Width
		v.frase.A(texto - 2*m)
		v.abajo.Ancho = texto
		v.abajo.Alto = ui.SueloTactil(tema.Texto2XS.Linea + tema.TextoXS.Linea + 2)
		dice := container.New(ui.Margen{Izq: m, Der: m}, container.New(ui.Columna{}, v.cuentaAbajo, v.frase))
		objs = append(objs, container.New(conLineaArriba{}, filete(), container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m},
			container.New(filaCentrada{m}, v.anterior, container.NewStack(v.abajo, dice), v.siguiente))))
	}
	return container.New(ui.Pila{Elastico: elastico}, objs...)
}

func (v *vistaComparada) nombres(ancho float32) fyne.CanvasObject {
	seLlaman := v.seLlaman()
	px, py, hueco := tema.Espacio(3), tema.Espacio(1), tema.Espacio(2)
	util := ancho - 2*px
	var medio float32
	if v.x.firma == 0 {
		medio = v.intercambia.MinSize().Width + hueco
	}
	var objs []fyne.CanvasObject
	if ancho < cabenDos {
		v.cualSeVe.Opciones, v.cualSeVe.Elegida = seLlaman[:], int(v.lado)
		objs = append(objs, container.New(anchoFijo{ancho: util - medio}, v.cualSeVe))
	} else {
		cada := (util - medio - hueco) / 2
		for _, n := range seLlaman {
			r := rotuloRecortado(n, tema.TextoXS, ui.Medio, "text", cada)
			objs = append(objs, container.New(anchoFijo{ancho: cada}, ui.NuevaPista(n, r)))
		}
	}
	if v.x.firma == 0 {
		objs = slices.Insert(objs, 1, fyne.CanvasObject(v.intercambia))
	}
	return container.New(conLineaAbajo{}, filete(), container.New(ui.Margen{Izq: px, Arr: py, Der: px, Abj: py},
		container.New(filaCentrada{hueco}, objs...)))
}

// avisos son lo que hay que saber para fiarse de lo que se ve.
func (v *vistaComparada) avisos(ancho float32) (out []fyne.CanvasObject) {
	k, p := v.k, v.p
	aviso := func(tono, texto string, enlace *Accion) {
		px, py := tema.Espacio(3), tema.Espacio(1.5)
		var dice fyne.CanvasObject = ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, tono+"-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(ancho - 2*px)
		if enlace != nil {
			dice = container.New(ui.Columna{}, dice, container.New(alPrincipio{}, enlace))
		}
		out = append(out, container.NewStack(ui.NuevoLiso(tono+"-bg"), container.New(ui.Margen{Izq: px, Arr: py, Der: px, Abj: py}, dice)))
	}
	escaneadas := len(k.SinTextoA) + len(k.SinTextoB)
	if len(k.cambios) == 0 && escaneadas == 0 && k.Leidas == 0 {
		clave := "pdf.dialog.comparar.same"
		if k.Iguales {
			clave = "pdf.compare.same"
		}
		aviso("success", p.t(clave), nil)
	}
	if k.SinDibujos > 0 {
		aviso("info", p.tv("pdf.compare.layout", i18n.Vars{"count": k.SinDibujos}), nil)
	}
	if escaneadas > 0 {
		enlace := enlaceBoton(p.t("pdf.dialog.comparar.modo.visual"), "warning-text", func() { v.verVisual(true) })
		enlace.Escalon, enlace.Peso, enlace.Sobre, enlace.PY = tema.TextoXS, ui.Medio, "warning-bg", tema.Espacio(1)
		aviso("warning", p.tv("pdf.compare.scans", i18n.Vars{"count": escaneadas}), paraElDedo(enlace))
	}
	if k.Leidas > 0 {
		aviso("warning", p.tv("pdf.dialog.comparar.visual.truncado", i18n.Vars{"n": k.Leidas}), nil)
	}
	if k.HayMas {
		aviso("warning", p.tv("pdf.compare.more", i18n.Vars{"n": len(v.resultado.Cambios)}), nil)
	}
	return out
}

// lateral es la lista, con qué se ve encima y, debajo, dejarlo escrito en una copia.
func (v *vistaComparada) lateral(ancho float32) fyne.CanvasObject {
	util := ancho - tema.Borde
	var objs []fyne.CanvasObject
	if f := v.filtros(util); f != nil {
		objs = append(objs, f)
	}
	elastico := len(objs)
	if v.actual < 0 {
		px := tema.Espacio(3)
		objs = append(objs, container.New(ui.Margen{Izq: px, Arr: px, Der: px, Abj: px}, textoDeDialogo(v.p.t("pdf.compare.none"), util-2*px)))
	} else {
		objs = append(objs, v.lista)
	}
	if len(v.resultado.Cambios) > 0 {
		objs = append(objs, v.guarda.vista(v, util))
	}
	return container.New(bordeIzquierdo{}, ui.NuevoLiso("surface"), filete(), container.New(ui.Pila{Elastico: elastico}, objs...))
}

// bordeIzquierdo coloca [fondo, línea, contenido], con la línea a la izquierda.
type bordeIzquierdo struct{}

func (bordeIzquierdo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (bordeIzquierdo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(tema.Borde, t.Height))
	objs[2].Move(fyne.NewPos(tema.Borde, 0))
	objs[2].Resize(fyne.NewSize(t.Width-tema.Borde, t.Height))
}

// filtros son las clases que hay, si hay más de una.
func (v *vistaComparada) filtros(ancho float32) fyne.CanvasObject {
	cuantos := map[string]int{}
	for i := range v.k.cambios {
		cuantos[v.k.cambios[i].filtro]++
	}
	if len(cuantos) < 2 {
		return nil
	}
	var objs []fyne.CanvasObject
	for _, c := range clasesDeCambio {
		n := cuantos[c.id]
		if n == 0 {
			continue
		}
		seVen := n
		b := NuevaAccion(v.p.t(c.clave)+" "+i18n.FormatNumber(i18n.Locale(v.p.Idioma), float64(n)), func() { v.filtrar(c.id) }).ConBorde()
		b.PY, b.Peso = tema.Espacio(1), ui.Normal
		if v.ocultas[c.id] {
			seVen, b.Tinta, b.Tachado = 0, "text-muted", true
		} else {
			b.Fondo, b.Borde = "selected", "primary"
		}
		b.Nombre = v.p.t(c.clave) + ". " + v.p.tv("pdf.comments.showing", i18n.Vars{"n": seVen, "total": n})
		objs = append(objs, paraElDedo(b))
	}
	m, hueco := tema.Espacio(2), tema.Espacio(1.5)
	fila := container.New(ui.FilaAuto{Hueco: hueco, Derecha: len(objs), Partir: true, SaltoFila: hueco}, objs...)
	return container.New(conLineaAbajo{}, filete(), container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, ui.AlAnchoFluido(ancho-2*m, fila)))
}

// ---- Los cambios como comentarios ----

// copiaComentada es la del segundo con cada cambio puesto como un comentario, para mandársela a
// quien no tiene los dos delante: el `GuardarLosCambios.tsx` de la web.
type copiaComentada struct {
	guardando         bool
	ruta, dice, fallo string
}

func (g *copiaComentada) vista(v *vistaComparada, ancho float32) fyne.CanvasObject {
	m := tema.Espacio(2)
	util := ancho - 2*m
	var objs []fyne.CanvasObject
	dice, token := g.dice, "text"
	switch {
	case g.guardando:
		dice = v.p.t("pdf.working")
	case g.fallo != "":
		dice, token = g.fallo, "danger-text"
	}
	if dice != "" {
		x := ui.NuevoParrafo(dice, tema.TextoXS, ui.Normal, token, tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(util)
		x.PartirPalabras = true
		objs = append(objs, x)
	}
	if abrir := v.p.AlAbrirRuta; abrir != nil && g.ruta != "" {
		b := enlaceBoton(v.p.t("pdf.saved.open"), "text", func() { abrir(g.ruta) })
		b.Escalon, b.Peso, b.PY = tema.TextoXS, ui.Medio, tema.Espacio(1)
		objs = append(objs, container.New(alPrincipio{}, paraElDedo(b)))
	}
	b := NuevaAccion(v.p.t("pdf.compare.saveCopy"), func() { v.guardar(nil) }).ConBorde()
	b.Ancho, b.Envuelto, b.Inerte = util, true, g.guardando
	objs = append(objs, paraElDedo(b))
	return container.New(conLineaArriba{}, filete(), container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, container.New(ui.Columna{Hueco: m}, objs...)))
}

// rotulosDeCambio son las palabras con que el motor escribe los comentarios.
func (v *vistaComparada) rotulosDeCambio() string {
	r := map[string]string{
		"texto": v.p.t("pdf.dialog.comparar.modo.texto"), "imagen": v.p.t("drawing.node.image"), "campo": v.p.t("common.field"),
		"comentario": v.p.t("pdf.kind.Text"), "dibujo": v.p.t("pdf.compare.drawings"),
	}
	for hace, m := range marcasDeCambio {
		r[hace] = v.p.t(m.clave)
	}
	j, _ := json.Marshal(r) //nolint:errchkjson // un mapa de cadenas siempre se escribe
	return string(j)
}

func (v *vistaComparada) guardar(permiso map[string]string) {
	p := v.p
	v.guarda = copiaComentada{guardando: true}
	v.rehacer()
	rotulos, sufijo, alReves := v.rotulosDeCambio(), p.t("pdf.suffix.compared"), v.alReves
	go func() {
		ctx, parar := context.WithTimeout(v.ctx, plazo)
		defer parar()
		r, ruta, hayMas, err := v.x.comentado(ctx, alReves, rotulos, sufijo, permiso)
		fyne.Do(func() {
			defer p.avisarRed()
			if v.guarda.guardando = false; v.cerrada {
				return
			}
			var e *api.Error
			switch {
			case err == nil:
				dice := append(p.avisosDelCambio(r.Cabecera), p.tv("pdf.saved.copy", i18n.Vars{"name": r.Fichero.Name}))
				if hayMas {
					dice = append(dice, p.tv("pdf.compare.more", i18n.Vars{"n": len(v.resultado.Cambios)}))
				}
				v.guarda.ruta, v.guarda.dice = ruta, strings.Join(dice, " · ")
			case permiso == nil && errors.As(err, &e) && e.Code() == "pdf_invalidates_signatures":
				p.confirmar(p.t("pdf.signatures.invalidate.confirm"), p.t("pdf.signatures.invalidate.apply"),
					func() { v.guardar(map[string]string{"invalidar_firmas": "1"}) })
			default:
				v.guarda.fallo = p.mensajeDeError(err, "pdf.error.apply")
			}
			v.rehacer()
		})
	}()
}
