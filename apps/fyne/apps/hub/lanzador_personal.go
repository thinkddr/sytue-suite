// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que cada persona cambia de la portada: qué apps ve y en qué orden, los relojes de
// otras zonas y lo que fija o quita de «Reciente». Lo guarda la Vista (Personal); aquí
// está lo que se ve.

// ---- Las apps de la rejilla ----

// ofrecidas son las apps de esta persona, en su orden: todas menos el Hub, que es donde ya
// está, y Sytue Admin si no puede entrar.
func (l *Lanzador) ofrecidas() []Producto {
	porClave := map[string]Producto{}
	var claves []string
	for _, p := range l.Apps {
		if p.Marca == iconos.One || (p.Marca == iconos.Console && !l.PuedeAdmin) {
			continue
		}
		claves = append(claves, p.Marca.Clave())
		porClave[p.Marca.Clave()] = p
	}
	out := make([]Producto, 0, len(claves))
	for _, k := range OrdenarApps(claves, l.Orden.Orden) {
		out = append(out, porClave[k])
	}
	return out
}

// visibles son las ofrecidas que no ha ocultado, y ocultas cuántas quedan fuera.
func (l *Lanzador) visibles() (visibles []Producto, ocultas int) {
	for _, p := range l.ofrecidas() {
		if slices.Contains(l.Orden.Ocultas, p.Marca.Clave()) {
			ocultas++
			continue
		}
		visibles = append(visibles, p)
	}
	return visibles, ocultas
}

// enlaceDePersonalizar va siempre, con cuántas hay ocultas: es la vuelta atrás.
func (r *lanzadorRenderer) enlaceDePersonalizar(ocultas int) *ui.Enlace {
	t := r.l.T
	texto := t.T("launcher.customize", nil)
	if ocultas > 0 {
		texto = t.T("launcher.customizeHidden", i18n.Vars{"count": ocultas})
	}
	e := enlace(texto, ui.Medio, r.l.personalizar)
	e.Boton = true
	e.Sangria = max(SangriaEnlace, (ui.SueloTactil(0)-tema.TextoSM.Linea)/2)
	return e
}

// rotuloAppsEnDos dice si el enlace baja a la línea de abajo porque no cabe al lado.
func (r *lanzadorRenderer) rotuloAppsEnDos(ancho float32) bool {
	return r.rotulo.Ancho()+HuecoRejilla+r.personalizar.MinSize().Width > ancho
}

// altoRotuloApps es la fila de «Aplicaciones» con su enlace, sin la sangría que lo agranda.
func (r *lanzadorRenderer) altoRotuloApps(ancho float32) float32 {
	if r.rotuloAppsEnDos(ancho) {
		return tema.TextoXS.Linea + r.personalizar.MinSize().Height
	}
	return tema.TextoSM.Linea
}

func (r *lanzadorRenderer) colocarRotuloApps(x, y, ancho float32) float32 {
	m := r.personalizar.MinSize()
	r.personalizar.Resize(m)
	if r.rotuloAppsEnDos(ancho) {
		r.rotulo.Colocar(x, y)
		r.personalizar.Move(fyne.NewPos(x, y+tema.TextoXS.Linea))
	} else {
		r.rotulo.Colocar(x, y+(tema.TextoSM.Linea-tema.TextoXS.Linea)/2)
		r.personalizar.Move(fyne.NewPos(x+ancho-m.Width, y-(m.Height-tema.TextoSM.Linea)/2))
	}
	return y + r.altoRotuloApps(ancho) + MargenRotulo
}

// insigniaDe es el texto de los avisos sin leer de una app; vacío, sin insignia. Con más
// avisos de los cargados, «12+».
func insigniaDe(n int, hayMas bool) string {
	switch {
	case n <= 0:
		return ""
	case n > 99:
		return "99+"
	case hayMas:
		return strconv.Itoa(n) + "+"
	}
	return strconv.Itoa(n)
}

// ---- El diálogo de personalizar ----

// Medidas del diálogo: `py-1.5`, `gap-2` y el `mb-3` del texto de arriba.
const (
	altoFilaPanel  float32 = 1.5 * 0.25 * tema.Rem
	huecoFilaPanel float32 = 2 * 0.25 * tema.Rem
	margenPanel    float32 = 3 * 0.25 * tema.Rem
)

// filaDeApp es una app del diálogo. Sus botones viven lo que el diálogo: al moverla se
// mueve con ellos y el foco sigue en el que se ha pulsado.
type filaDeApp struct {
	producto            Producto
	marca               *iconos.Dibujo
	nombre, oculta      *canvas.Text
	filete              *canvas.Rectangle
	subir, bajar, verla *ui.BotonIcono
}

func (f *filaDeApp) objetos() []fyne.CanvasObject {
	return []fyne.CanvasObject{f.filete, f.marca.Objeto(), f.nombre, f.oculta, f.subir, f.bajar, f.verla}
}

// panelDeApps es el cuerpo del diálogo.
type panelDeApps struct {
	l       *Lanzador
	filas   map[string]*filaDeApp
	orden   []string
	intro   *ui.Parrafo
	cuerpo  *colocado
	dialogo *ui.Dialogo
}

// personalizar abre el diálogo de ordenar y ocultar apps. Cada cambio se aplica y se
// guarda en el momento.
func (l *Lanzador) personalizar() {
	c := fyne.CurrentApp().Driver().CanvasForObject(l)
	if c == nil {
		return
	}
	l.dialogoDeApps().dialogo.Mostrar(c)
}

func (l *Lanzador) dialogoDeApps() *panelDeApps {
	t := l.T
	p := &panelDeApps{l: l, filas: map[string]*filaDeApp{}}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.intro = ui.NuevoParrafo(t.T("customize.intro", nil), tema.TextoSM, ui.Normal, "text-muted", v)
	for _, x := range l.ofrecidas() {
		p.filas[x.Marca.Clave()] = p.nuevaFila(x, v)
	}
	p.cuerpo = nuevoColocado(p.colocar, p.objetos)
	p.poner(l.Orden)
	p.dialogo = ui.NuevoDialogo(t.T("launcher.customize", nil), p.cuerpo)
	p.dialogo.RotuloCerrar = t.T("ui.close", nil)
	pie := container.New(ui.PieAcciones{},
		ui.NuevoBoton(t.T("customize.reset", nil), func() { p.cambiar(OrdenDeApps{}) }).Con(ui.Fantasma, ui.TallaMD),
		ui.NuevoBoton(t.T("action.done", nil), p.dialogo.Cerrar),
	)
	p.dialogo.Con(ui.DialogoMD, pie)
	return p
}

func (p *panelDeApps) nuevaFila(x Producto, v tema.Variante) *filaDeApp {
	t, clave := p.l.T, x.Marca.Clave()
	nombre := i18n.Vars{"name": x.Nombre}
	return &filaDeApp{
		producto: x,
		marca:    iconos.Marca(x.Marca, iconos.MarcaSM, v),
		nombre:   ui.Texto(x.Nombre, tema.TextoSM, ui.Medio, tema.Color("text", v)),
		oculta:   ui.Texto(t.T("customize.hidden", nil), tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
		filete:   canvas.NewRectangle(tema.Color("border", v)),
		subir:    ui.NuevoBotonIcono(iconos.ChevronArriba, t.T("customize.up", nombre), func() { p.mover(clave, -1) }),
		bajar:    ui.NuevoBotonIcono(iconos.ChevronAbajo, t.T("customize.down", nombre), func() { p.mover(clave, 1) }),
		verla:    ui.NuevoBotonIcono(iconos.Ojo, "", func() { p.alternar(clave) }),
	}
}

func (p *panelDeApps) mover(clave string, paso int) {
	p.cambiar(OrdenDeApps{Orden: MoverApp(p.orden, clave, paso), Ocultas: p.l.Orden.Ocultas})
}

func (p *panelDeApps) alternar(clave string) {
	ocultas := sin(p.l.Orden.Ocultas, clave)
	if len(ocultas) == len(p.l.Orden.Ocultas) {
		ocultas = append(ocultas, clave)
	}
	p.cambiar(OrdenDeApps{Orden: p.l.Orden.Orden, Ocultas: ocultas})
}

func (p *panelDeApps) cambiar(o OrdenDeApps) {
	p.l.Orden = o
	p.poner(o)
	p.cuerpo.Refresh()
	p.dialogo.Recolocar()
	if p.l.AlOrdenar != nil {
		p.l.AlOrdenar(o)
	}
}

// poner deja las filas como diga `o`.
func (p *panelDeApps) poner(o OrdenDeApps) {
	t := p.l.T
	claves := make([]string, 0, len(p.filas))
	for _, x := range p.l.ofrecidas() {
		claves = append(claves, x.Marca.Clave())
	}
	p.orden = claves
	for i, k := range claves {
		f := p.filas[k]
		if f == nil {
			continue
		}
		oculta := slices.Contains(o.Ocultas, k)
		f.marca.Apagar(oculta)
		f.oculta.Hidden = !oculta
		f.filete.Hidden = i == 0
		// En los extremos se quedan, apagados pero enfocables: si no, el foco se perdería al
		// llegar arriba pulsando «Subir».
		f.subir.Apagado, f.bajar.Apagado = i == 0, i == len(claves)-1
		f.verla.Icono, f.verla.Rotulo = iconos.Ojo, t.T("customize.hide", i18n.Vars{"name": f.producto.Nombre})
		if oculta {
			f.verla.Icono, f.verla.Rotulo = iconos.OjoTachado, t.T("customize.show", i18n.Vars{"name": f.producto.Nombre})
		}
		f.subir.Refresh()
		f.bajar.Refresh()
		f.verla.Refresh()
	}
}

func (p *panelDeApps) objetos() []fyne.CanvasObject {
	out := []fyne.CanvasObject{p.intro}
	for _, k := range p.orden {
		if f := p.filas[k]; f != nil {
			out = append(out, f.objetos()...)
		}
	}
	return out
}

func (p *panelDeApps) colocar(x, y, ancho float32, mover bool) float32 {
	y = ponerParrafo(p.intro, x, y, ancho, mover) + margenPanel
	for _, k := range p.orden {
		f := p.filas[k]
		if f == nil {
			continue
		}
		b := f.subir.MinSize()
		// Las dos líneas caben siempre, para que ocultar no mueva las de debajo.
		alto := max(b.Height, tema.TextoSM.Linea+tema.TextoXS.Linea) + 2*altoFilaPanel
		if mover {
			f.colocar(x, y, ancho, alto, b)
		}
		y += alto
	}
	return y
}

func (f *filaDeApp) colocar(x, y, ancho, alto float32, b fyne.Size) {
	ColocarDivisor(f.filete, x, y, ancho)
	f.marca.Colocar(x, y+(alto-iconos.MarcaSM)/2, iconos.MarcaSM)
	der := x + ancho
	for _, o := range []*ui.BotonIcono{f.verla, f.bajar, f.subir} {
		der -= b.Width
		o.Move(fyne.NewPos(der, y+(alto-b.Height)/2))
		o.Resize(b)
		der -= huecoFilaPanel / 2
	}
	xt := x + iconos.MarcaSM + huecoFilaPanel
	texto := tema.TextoSM.Linea
	if !f.oculta.Hidden {
		texto += tema.TextoXS.Linea
	}
	yt := y + (alto-texto)/2
	cabe := max(der-xt, 0)
	ui.Truncar(f.nombre, f.producto.Nombre, tema.TextoSM, ui.Medio, cabe)
	ui.ColocarTexto(f.nombre, tema.TextoSM, xt, yt)
	ui.ColocarTexto(f.oculta, tema.TextoXS, xt, yt+tema.TextoSM.Linea)
}

// ---- Los relojes ----

// MargenRelojes es el `mt-2` de los relojes bajo el título y huecoRelojes su `gap-x-4`.
const (
	MargenRelojes float32 = 2 * 0.25 * tema.Rem
	huecoRelojes  float32 = 4 * 0.25 * tema.Rem
	sangriaXS     float32 = 2 * 0.25 * tema.Rem // el `px-2` del botón XS
)

// relojDeZona es «Tokio 23:30 mañana».
type relojDeZona struct {
	widget.BaseWidget
	ciudad, hora, dia string
}

// textoDelDia es «mañana» o «ayer» si allí ya es otro día.
func textoDelDia(t *i18n.Translator, zona string, ahora time.Time) string {
	switch d, _ := DesfaseDeDia(zona, ahora); d {
	case 1:
		return t.T("widgets.tomorrow", nil)
	case -1:
		return t.T("activity.yesterday", nil)
	}
	return ""
}

func nuevoRelojDeZona(t *i18n.Translator, zona string, ahora time.Time) *relojDeZona {
	r := &relojDeZona{ciudad: CiudadDe(zona), dia: textoDelDia(t, zona, ahora)}
	if z, err := time.LoadLocation(zona); err == nil {
		r.hora = i18n.FormatTime(t.Locale(), ahora.In(z))
	}
	r.ExtendBaseWidget(r)
	return r
}

// AccessibilityLabel y AccessibilityRole: se lee entero.
func (r *relojDeZona) AccessibilityLabel() string {
	return unaLinea(r.ciudad + " " + r.hora + " " + r.dia)
}

func (r *relojDeZona) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (r *relojDeZona) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	rr := &relojRenderer{r: r, textos: []*canvas.Text{
		ui.Texto(r.ciudad, tema.TextoSM, ui.Normal, tema.Color("text-muted", v)),
		ui.Texto(r.hora, tema.TextoSM, ui.Medio, tema.Color("text", v)),
		ui.Texto(r.dia, tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
	}}
	return rr
}

type relojRenderer struct {
	r      *relojDeZona
	textos []*canvas.Text
}

// anchos son los de las tres partes, con un espacio delante de las que no son la primera.
func (r *relojRenderer) anchos() [3]float32 {
	espacio := ui.Medir("a a", tema.TextoSM, ui.Normal).Width - ui.Medir("aa", tema.TextoSM, ui.Normal).Width
	out := [3]float32{
		ui.Medir(r.r.ciudad, tema.TextoSM, ui.Normal).Width,
		espacio + ui.Medir(r.r.hora, tema.TextoSM, ui.Medio).Width,
	}
	if r.r.dia != "" {
		out[2] = espacio + ui.Medir(r.r.dia, tema.TextoXS, ui.Normal).Width
	}
	return out
}

func (r *relojRenderer) MinSize() fyne.Size {
	a := r.anchos()
	return fyne.NewSize(a[0]+a[1]+a[2], tema.TextoSM.Linea)
}

func (r *relojRenderer) Layout(t fyne.Size) {
	a := r.anchos()
	ui.ColocarTexto(r.textos[0], tema.TextoSM, 0, 0)
	ui.ColocarTexto(r.textos[1], tema.TextoSM, a[0]+a[1]-ui.Medir(r.r.hora, tema.TextoSM, ui.Medio).Width, 0)
	ui.ColocarTexto(r.textos[2], tema.TextoXS, a[0]+a[1]+a[2]-ui.Medir(r.r.dia, tema.TextoXS, ui.Normal).Width, sangriaHora())
}

func (r *relojRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.textos[0], r.textos[1], r.textos[2]}
}
func (r *relojRenderer) Destroy() {}
func (r *relojRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for i, token := range []string{"text-muted", "text", "text-muted"} {
		r.textos[i].Color = tema.Color(token, v)
		r.textos[i].Refresh()
	}
}

// relojesDe son los relojes elegidos y, detrás, el botón que los cambia, en líneas de
// `ancho`; devuelve lo que ocupan.
func (r *lanzadorRenderer) relojesDe(ancho float32) (fyne.CanvasObject, float32) {
	l, t := r.l, r.l.T
	var piezas []ui.PiezaFlujo
	poner := func(o fyne.CanvasObject) {
		m := o.MinSize()
		piezas = append(piezas, ui.PiezaFlujo{O: o, Ancho: m.Width, Alto: m.Height, Sep: huecoRelojes})
	}
	for _, z := range l.Relojes {
		poner(nuevoRelojDeZona(t, z, l.Ahora))
	}
	b := ui.NuevoBoton(t.T("clocks.title", nil), l.elegirRelojes).Con(ui.Fantasma, ui.TallaXS)
	b.Icono, b.TamIcono, b.Atenuado = iconos.Reloj, 14, true
	poner(b)
	grupo, alto := ui.Fluir(piezas, ancho, b.MinSize().Height, 0)
	// El botón lleva relleno y el de la web no: su texto se alinea con lo de encima.
	b.Move(b.Position().SubtractXY(sangriaXS, 0))
	return grupo, alto
}

// colocarRelojes los pone bajo el título, que acaba en `y`, y devuelve dónde acaban.
func (r *lanzadorRenderer) colocarRelojes(x, y, ancho float32) float32 {
	return ponerObjeto(r.relojes, x, y+MargenRelojes, fyne.NewSize(ancho, r.altoRelojes), true)
}

// panelDeRelojes es el cuerpo del diálogo de los relojes. Se rehace en cada cambio.
type panelDeRelojes struct {
	l       *Lanzador
	dialogo *ui.Dialogo
	zonas   *ui.Selector
}

// elegirRelojes abre el diálogo de los relojes.
func (l *Lanzador) elegirRelojes() {
	c := fyne.CurrentApp().Driver().CanvasForObject(l)
	if c == nil {
		return
	}
	l.dialogoDeRelojes().Mostrar(c)
}

func (l *Lanzador) dialogoDeRelojes() *ui.Dialogo {
	t := l.T
	p := &panelDeRelojes{l: l}
	p.dialogo = ui.NuevoDialogo(t.T("clocks.title", nil), nil)
	p.dialogo.RotuloCerrar = t.T("ui.close", nil)
	p.dialogo.Con(ui.DialogoSM, container.New(ui.PieAcciones{}, ui.NuevoBoton(t.T("action.done", nil), p.dialogo.Cerrar)))
	p.dialogo.CambiarCuerpo(deBloque(p.cuerpo()))
	return p.dialogo
}

func (p *panelDeRelojes) cambiar(zonas []string) {
	p.l.Relojes = zonas
	p.dialogo.CambiarCuerpo(deBloque(p.cuerpo()))
	// Lo pulsado ya no está: el foco sigue en el diálogo y no se pierde.
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.dialogo); c != nil && !ui.EsTactil() {
		if p.zonas != nil {
			c.Focus(p.zonas)
		}
	}
	if p.l.AlPonerRelojes != nil {
		p.l.AlPonerRelojes(zonas)
	}
}

func (p *panelDeRelojes) cuerpo() bloque {
	l, t := p.l, p.l.T
	elegidas := l.Relojes
	var hijos []bloque
	for _, z := range elegidas {
		rotulo := t.T("clocks.remove", i18n.Vars{"city": CiudadDe(z)})
		quitar := ui.NuevoBotonIcono(iconos.Cerrar, rotulo, func() { p.cambiar(sin(elegidas, z)) })
		hijos = append(hijos, filaConBoton{texto(i18n.EtiquetaZona(z, l.Ahora), tema.TextoSM).p, quitar})
	}
	p.zonas = nil
	if len(elegidas) >= MaxRelojes {
		return col(margenPanel, append(hijos, texto(t.T("clocks.full", i18n.Vars{"count": MaxRelojes}), tema.TextoSM))...)
	}
	quedan := slices.DeleteFunc(slices.Clone(i18n.ZonasHorarias()), func(z string) bool { return slices.Contains(elegidas, z) })
	rotulos := make([]string, 0, 1+len(quedan))
	rotulos = append(rotulos, "—")
	for _, z := range quedan {
		rotulos = append(rotulos, i18n.EtiquetaZona(z, l.Ahora))
	}
	anadir := ui.NuevoBoton(t.T("clocks.addButton", nil), nil).Con(ui.Secundario, ui.TallaMD)
	anadir.Inerte = true
	p.zonas = ui.NuevoSelector(rotulos, func(i int) {
		anadir.Inerte = i <= 0
		anadir.Refresh()
	})
	zonas := p.zonas
	zonas.Rotulo = t.T("clocks.zone", nil)
	anadir.AlPulsar = func() {
		if i := zonas.Elegida; i > 0 {
			p.cambiar(append(slices.Clone(elegidas), quedan[i-1]))
		}
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	etiqueta := parrafo{ui.NuevoParrafo(zonas.Rotulo, tema.TextoSM, ui.Medio, "text", v)}
	return col(margenPanel, append(hijos, col(altoFilaPanel, etiqueta, campoConBoton{zonas, anadir}))...)
}

// filaConBoton es un texto con un botón o un enlace a la derecha.
type filaConBoton struct {
	p *ui.Parrafo
	b fyne.CanvasObject
}

func (f filaConBoton) alto(ancho float32) float32 {
	b := f.b.MinSize()
	return max(ui.AltoParrafo(f.p, max(ancho-b.Width-huecoFilaPanel, 0)), b.Height)
}

func (f filaConBoton) poner(x, y, ancho float32) {
	b := f.b.MinSize()
	cabe, alto := max(ancho-b.Width-huecoFilaPanel, 0), f.alto(ancho)
	ponerParrafo(f.p, x, y+(alto-ui.AltoParrafo(f.p, cabe))/2, cabe, true)
	ponerObjeto(f.b, x+ancho-b.Width, y+(alto-b.Height)/2, b, true)
}

func (f filaConBoton) objetos() []fyne.CanvasObject { return []fyne.CanvasObject{f.p, f.b} }

// campoConBoton es un campo que se queda el ancho que deja su botón (`flex items-end
// gap-2`).
type campoConBoton struct{ campo, boton fyne.CanvasObject }

func (c campoConBoton) alto(float32) float32 {
	return max(c.campo.MinSize().Height, c.boton.MinSize().Height)
}

func (c campoConBoton) poner(x, y, ancho float32) {
	b, alto := c.boton.MinSize(), c.alto(ancho)
	ponerObjeto(c.campo, x, y, fyne.NewSize(max(ancho-b.Width-huecoFilaPanel, 0), alto), true)
	ponerObjeto(c.boton, x+ancho-b.Width, y, fyne.NewSize(b.Width, alto), true)
}

func (c campoConBoton) objetos() []fyne.CanvasObject { return []fyne.CanvasObject{c.campo, c.boton} }

// ---- El almacenamiento ----

// tarjetaAlmacen es cuánto se ha gastado del espacio de Drive, debajo de «Reciente». Solo
// lo enseña: pulsarla abre Drive.
type tarjetaAlmacen struct {
	ui.Pulsable
	medidor *ui.Medidor
}

const (
	margenAlmacenX float32 = 4 * 0.25 * tema.Rem // `px-4`
	margenAlmacenY float32 = 3 * 0.25 * tema.Rem // `py-3`
)

// nuevaTarjetaAlmacen es nil sin una cuota que enseñar.
func nuevaTarjetaAlmacen(t *i18n.Translator, q *api.DriveQuota, alPulsar func()) *tarjetaAlmacen {
	if q == nil || q.LimitBytes <= 0 {
		return nil
	}
	uso := min(max(float64(q.UsedBytes)/float64(q.LimitBytes), 0), 1)
	c := &tarjetaAlmacen{medidor: ui.NuevoMedidor(t.T("widgets.storage", nil), uso, i18n.FormatPercent(t.Locale(), uso))}
	c.medidor.Cuanto = t.T("storageUsed.of", i18n.Vars{
		"used":  i18n.FormatBytes(t.Locale(), float64(q.UsedBytes)),
		"total": i18n.FormatBytes(t.Locale(), float64(q.LimitBytes)),
	})
	switch ui.NivelDe(uso) {
	case ui.NivelLleno:
		c.medidor.Nota = t.T("ui.meter.full", nil)
	case ui.NivelAviso:
		c.medidor.Nota = t.T("ui.meter.almostFull", nil)
	case ui.NivelOK:
	}
	c.Nombre, c.AlPulsar = c.medidor.AccessibilityLabel(), alPulsar
	c.ExtendBaseWidget(c)
	return c
}

// AccessibilityRole: es un enlace a Drive.
func (c *tarjetaAlmacen) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

func (c *tarjetaAlmacen) fondo() string {
	if c.Encima() || c.Enfocado() {
		return "bg-subtle"
	}
	return "surface"
}

func (c *tarjetaAlmacen) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio, fondo := RadioTarjeta(), c.fondo()
	r := &almacenRenderer{
		c:      c,
		sombra: ui.NuevaSombra(tema.SombraSM, radio).SinInterior(),
		aro:    ui.NuevoAro(radio, ui.SinHueco, v),
		caja:   ui.NuevaCaja(tema.Color(fondo, v), ui.BordeSobre("border-subtle", fondo, v), radio).ConTrazo(),
	}
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.caja.Objetos()...)
	r.objetos = append(r.objetos, c.medidor)
	r.Refresh()
	return r
}

type almacenRenderer struct {
	c       *tarjetaAlmacen
	sombra  *ui.Sombra
	aro     *ui.Aro
	caja    *ui.Caja
	objetos []fyne.CanvasObject
}

func (r *almacenRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 2*(tema.Borde+margenAlmacenY)+ui.MedidaMedidor(true))
}
func (r *almacenRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *almacenRenderer) Destroy()                     {}

func (r *almacenRenderer) Layout(t fyne.Size) {
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	x, y := tema.Borde+margenAlmacenX, tema.Borde+margenAlmacenY
	r.c.medidor.Move(fyne.NewPos(x, y))
	r.c.medidor.Resize(fyne.NewSize(max(t.Width-2*x, 0), ui.MedidaMedidor(true)))
}

func (r *almacenRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio, fondo := RadioTarjeta(), r.c.fondo()
	r.sombra.CambiarRadio(radio)
	r.aro.CambiarRadio(radio)
	r.caja.CambiarRadio(radio)
	r.caja.Pintar(tema.Color(fondo, v), ui.BordeSobre("border-subtle", fondo, v))
	r.aro.Pintar(v)
	r.aro.Ver(r.c.Enfocado())
	r.c.medidor.Refresh()
	r.Layout(r.c.Size())
}

// huecoAlmacen es el `mt-6` (`marco:mt-2.5`) que la separa de «Reciente».
func huecoAlmacen() float32 {
	if tema.EsMarco() {
		return HuecoTarjetasMarco
	}
	return HuecoTarjetas
}

// altoColumnaReciente es «Reciente» y, debajo, el almacenamiento.
func (r *lanzadorRenderer) altoColumnaReciente(ancho float32) float32 {
	alto := r.recientes.alto(r.altoCuerpoReciente(ancho))
	if r.almacen != nil {
		alto += huecoAlmacen() + r.almacen.MinSize().Height
	}
	return alto
}

// colocarAlmacen la pone bajo lo que acaba en `y` y devuelve dónde acaba ella.
func (r *lanzadorRenderer) colocarAlmacen(x, y, ancho float32) float32 {
	if r.almacen == nil {
		return y
	}
	return ponerObjeto(r.almacen, x, y+huecoAlmacen(), fyne.NewSize(ancho, r.almacen.MinSize().Height), true)
}

// ---- Las filas de «Reciente» ----

// filaConMenu es una fila de «Reciente» con su menú de «…» fuera de ella: copiar el
// enlace, fijar y quitar.
func (r *lanzadorRenderer) filaConMenu(h api.HubHit, fijado bool) fyne.CanvasObject {
	l, t := r.l, r.l.T
	f := r.filaDe(h)
	if fijado {
		f.Cuando = t.T("recent.pinned", nil)
	}
	f.margenDerecho = huecoFilaPanel
	r.filas = append(r.filas, f)
	b := ui.NuevoBotonIcono(iconos.Puntos, t.T("inbox.actionsOf", i18n.Vars{"title": f.Titulo}), nil)
	b.AlPulsar = func() {
		fijar := "recent.pin"
		if fijado {
			fijar = "recent.unpin"
		}
		opciones := []fyne.CanvasObject{
			ui.NuevoElementoMenu(t.T(fijar, nil), iconos.Ninguno, func() { l.ponerRecientes(l.Mios.AlternarFijado(h)) }),
			ui.NuevoElementoMenu(t.T("recent.remove", nil), iconos.Ninguno, func() { l.quitarReciente(h) }),
		}
		// La dirección de lo que solo está en este equipo no abre nada fuera de él.
		if l.AlCopiarEnlace != nil && !h.DelDispositivo {
			opciones = append([]fyne.CanvasObject{ui.NuevoElementoMenu(t.T("recent.copyLink", nil), iconos.Ninguno,
				func() { l.AlCopiarEnlace(h.URL) })}, opciones...)
		}
		ui.NuevoMenu(opciones...).Mostrar(b)
	}
	return container.New(conAlLado{margen: huecoFilaPanel, arriba: altoReciente() - 2}, f, b)
}

func (l *Lanzador) ponerRecientes(v RecientesMios) {
	l.Mios = v
	if l.AlPonerRecientes != nil {
		l.AlPonerRecientes(v)
	}
	l.Refresh()
}

func (l *Lanzador) quitarReciente(h api.HubHit) {
	fijado := l.Mios.EstaFijado(h)
	l.ponerRecientes(l.Mios.Quitar(h))
	if l.AlQuitarReciente != nil {
		l.AlQuitarReciente(h, func() { l.ponerRecientes(l.Mios.Devolver(h, fijado)) })
	}
}

// pieReciente es «Volver a mostrar N», que recupera lo quitado sin prisa: el «Deshacer»
// del aviso se va a los segundos.
func (r *lanzadorRenderer) pieReciente(quitados int) *ui.Enlace {
	l := r.l
	e := enlace(l.T.T("recent.restore", i18n.Vars{"count": quitados}), ui.Medio, func() {
		l.ponerRecientes(RecientesMios{Fijados: l.Mios.Fijados})
	})
	e.Boton = true
	return e
}

// altoPieReciente es el `border-t px-4 py-2` con el enlace dentro.
func (r *lanzadorRenderer) altoPieReciente() float32 {
	if r.restaurar == nil {
		return 0
	}
	return tema.Borde + ui.SueloTactil(2*AltoEvento+tema.TextoSM.Linea)
}

func (r *lanzadorRenderer) colocarPieReciente(x, y, ancho float32) {
	if r.restaurar == nil {
		return
	}
	ColocarDivisor(r.fileteRestaurar, x, y, ancho)
	r.restaurar.Sangria = (r.altoPieReciente() - tema.Borde - tema.TextoSM.Linea) / 2
	m := r.restaurar.MinSize()
	r.restaurar.Move(fyne.NewPos(x+MargenReciente, y+tema.Borde))
	r.restaurar.Resize(fyne.NewSize(min(m.Width, ancho-2*MargenReciente), m.Height))
}
