// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// ladoBotonDockMovil garantiza la diana mínima de 44 dp en el dock móvil por debajo de `md`,
// tanto con el dedo como con ratón (paridad con `min-h-[max(44px,2.75rem)]`).
func ladoBotonDockMovil() float32 {
	return max(ui.SueloTactil(LadoBotonCinta), LadoBotonMovil)
}

// AltoDockMovil es la altura de la barra inferior de formato rápido por debajo de `md`:
// diana táctil de 44 dp más 4 dp arriba/abajo y su filete superior de 1 dp (53 dp).
func AltoDockMovil() float32 {
	return ladoBotonDockMovil() + 2*tema.Espacio(1) + tema.Borde
}

// DockMovil es la barra inferior compacta de formato rápido por debajo de `md` (paridad con
// `MobileFormatDock.tsx`):
//   - Izquierda fija: disparadores «Formato» (`A`) e «Insertar» (`+`) teñidos con
//     `primary-text` en reposo y `primary`/`on-primary` al abrir su hoja.
//   - Derecha desplazable (`ui.DesplazaLado`): acciones rápidas contextuales del producto
//     separadas por divisores (`Divisor()`). Deshacer/Rehacer y «Más opciones» viven en la
//     cabecera superior de 52 px.
type DockMovil struct {
	widget.BaseWidget

	ctx *Contexto

	// AnclaCompartir es el botón sobre el que cuelgan los diálogos abiertos desde «Más»
	// (p. ej. el botón `⋯` de la cabecera móvil); nil usa el propio dock.
	AnclaCompartir fyne.CanvasObject
	// AlCambioHoja avisa a la cabecera cuando se abre o cierra una hoja inferior para
	// sincronizar sus botones `Formato` y `Más`.
	AlCambioHoja func()

	btnFormato  *BotonCinta
	btnInsertar *BotonCinta
	sep         *canvas.Rectangle
	tira        *fyne.Container
	desliz      *ui.DesplazaLado
	// avisoTira es la tira con el difuminado de cada lado que esconde botones, como el
	// `mascaraScrollX` de la web: sin él, el último salía cortado a tijera.
	avisoTira   *fyne.Container
	hojaAbierta string // "", "formato", "insertar", "mas"
	flAbierto   *ui.Flotante
	// alDia rehace lo que enseña la hoja abierta cuando cambia el documento; nil sin hoja.
	alDia func()
}

var _ fyne.Widget = (*DockMovil)(nil)

// NuevoDockMovil crea la barra inferior móvil para el contexto del editor.
func NuevoDockMovil(ctx *Contexto) *DockMovil {
	d := &DockMovil{ctx: ctx}
	d.ExtendBaseWidget(d)
	d.btnFormato = NuevoBotonCinta(iconos.EdColorTexto, ctx.Traducir("mobile.format"), func() {
		d.AlternarHojaFormato()
	})
	d.btnFormato.Acento = true
	d.btnFormato.LadoMin = LadoBotonMovil
	d.btnInsertar = NuevoBotonCinta(iconos.EdMas, ctx.Traducir("ribbon.tab.insert"), func() {
		d.AlternarHojaInsertar()
	})
	d.btnInsertar.Acento = true
	d.btnInsertar.LadoMin = LadoBotonMovil
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	d.sep = canvas.NewRectangle(tema.Color("border", v))
	d.tira = container.New(ui.FilaAuto{Hueco: tema.Espacio(0.5), Derecha: -1, AlturaFila: ladoBotonDockMovil()})
	d.desliz = ui.NuevoDesplazaLado(d.tira, 0, nil)
	d.avisoTira = ui.ConFundidos(d.desliz, d.desliz, "surface")
	d.Reconstruir()
	return d
}

// Reconstruir actualiza los botones rápidos según el estado y formato actuales.
func (d *DockMovil) Reconstruir() {
	c := d.ctx
	f := c.formato()
	ro := c.SoloLectura

	d.btnFormato.Rotulo = c.Traducir("mobile.format")
	d.btnFormato.Inerte = ro
	d.btnFormato.Activo = d.hojaAbierta == "formato"
	d.btnFormato.Refresh()

	d.btnInsertar.Rotulo = c.Traducir("ribbon.tab.insert")
	d.btnInsertar.Inerte = ro
	d.btnInsertar.Activo = d.hojaAbierta == "insertar"
	d.btnInsertar.Refresh()

	var items []fyne.CanvasObject
	if prov, ok := c.Lienzo.(ProveedorMovil); ok {
		items = append(items, prov.BotonesDockMovil(c)...)
	} else {
		items = append(items,
			c.Boton(iconos.EdNegrita, "format.bold", f.Negrita, Negrita),
			c.Boton(iconos.EdCursiva, "format.italic", f.Cursiva, Cursiva),
			c.Boton(iconos.EdSubrayado, "format.underline", f.Subrayado, Subrayado),
			c.Boton(iconos.EdTachado, "format.strike", f.Tachado, Tachado),
			Divisor(),
			c.Boton(iconos.EdAlinearIzq, "align.left", f.Alineacion == Izquierda, AlinearIzq),
			c.Boton(iconos.EdAlinearCentro, "align.center", f.Alineacion == Centro, AlinearCen),
			c.Boton(iconos.EdAlinearDer, "align.right", f.Alineacion == Derecha, AlinearDer),
			Divisor(),
			c.Boton(iconos.EdListaPuntos, "list.bullet", f.Puntos, ListaPuntos),
			c.Boton(iconos.EdListaNumeros, "list.number", f.Numeros, ListaNumero),
			Divisor(),
			c.Boton(iconos.EdSinFormato, "format.clear", false, SinFormato),
		)
	}
	for _, it := range items {
		if b, ok := it.(*BotonCinta); ok {
			b.LadoMin = LadoBotonMovil
		}
	}
	d.tira.Objects = items
	d.tira.Refresh()
	d.desliz.Refresh() // con otros botones, lo que queda escondido es otro
	if d.alDia != nil {
		d.alDia()
	}
}

// MinSize declara la altura del dock móvil.
func (d *DockMovil) MinSize() fyne.Size {
	d.ExtendBaseWidget(d)
	return fyne.NewSize(200, AltoDockMovil())
}

// CreateRenderer compone el fondo opaco, el filete superior y las dos zonas del dock.
func (d *DockMovil) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &dockMovilRenderer{
		d:     d,
		fondo: canvas.NewRectangle(tema.Color("surface", v)),
		linea: canvas.NewRectangle(tema.Color("border", v)),
	}
	r.objs = []fyne.CanvasObject{r.fondo, r.linea, d.btnFormato, d.btnInsertar, d.sep, d.avisoTira}
	r.Refresh()
	return r
}

type dockMovilRenderer struct {
	d            *DockMovil
	fondo, linea *canvas.Rectangle
	objs         []fyne.CanvasObject
}

func (r *dockMovilRenderer) MinSize() fyne.Size           { return r.d.MinSize() }
func (r *dockMovilRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *dockMovilRenderer) Destroy()                     {}

func (r *dockMovilRenderer) Layout(t fyne.Size) {
	r.fondo.Move(fyne.NewPos(0, 0))
	ui.FondoHastaElPie(r.d, r.fondo, t)
	r.linea.Move(fyne.NewPos(0, 0))
	r.linea.Resize(fyne.NewSize(t.Width, tema.Borde))

	lado := ladoBotonDockMovil()
	y := tema.Borde + (t.Height-tema.Borde-lado)/2
	pad := tema.Espacio(1.5)
	gap := tema.Espacio(0.5)

	x := pad
	r.d.btnFormato.Move(fyne.NewPos(x, y))
	r.d.btnFormato.Resize(fyne.NewSize(lado, lado))
	x += lado + gap

	r.d.btnInsertar.Move(fyne.NewPos(x, y))
	r.d.btnInsertar.Resize(fyne.NewSize(lado, lado))
	x += lado + tema.Espacio(1)

	sepH := tema.Espacio(6)
	r.d.sep.Move(fyne.NewPos(x, tema.Borde+(t.Height-tema.Borde-sepH)/2))
	r.d.sep.Resize(fyne.NewSize(tema.Borde, sepH))
	x += tema.Borde + tema.Espacio(1)

	anchoTira := max(t.Width-pad-x, 0)
	r.d.avisoTira.Move(fyne.NewPos(x, y))
	r.d.avisoTira.Resize(fyne.NewSize(anchoTira, lado))
}

func (r *dockMovilRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.linea.FillColor = tema.Color("border", v)
	r.d.sep.FillColor = tema.Color("border", v)
	r.fondo.Refresh()
	r.linea.Refresh()
	r.d.sep.Refresh()
	r.Layout(r.d.Size())
}

// ---- Botón flotante «Editar» en modo lectura móvil (Docus) ----

// BotonEditarMovil es el FAB circular de 56 dp en `primary` con el glifo de lápiz que
// permite volver al modo edición desde la vista de lectura móvil (OnlyOffice Mobile).
type BotonEditarMovil struct {
	ui.Pulsable
}

var _ fyne.Widget = (*BotonEditarMovil)(nil)

// NuevoBotonEditarMovil construye el botón flotante de edición móvil.
func NuevoBotonEditarMovil(rotulo string, alPulsar func()) *BotonEditarMovil {
	b := &BotonEditarMovil{}
	b.Nombre, b.AlPulsar = rotulo, alPulsar
	b.ExtendBaseWidget(b)
	return b
}

// MinSize declara los 56 × 56 dp de `ui.LadoBotonFlotante`.
func (b *BotonEditarMovil) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSize(ui.LadoBotonFlotante, ui.LadoBotonFlotante)
}

// CreateRenderer pinta sombra, disco primario y glifo de lápiz en `on-primary`.
func (b *BotonEditarMovil) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := ui.LadoBotonFlotante / 2
	fondo := canvas.NewRectangle(tema.Color("primary", v))
	fondo.CornerRadius = radio
	r := &fabEditarRenderer{
		b:      b,
		sombra: ui.NuevaSombra(tema.SombraLG, radio),
		fondo:  fondo,
		glifo:  iconos.TrazoEd(iconos.EdLapiz, iconos.TallaXL, "on-primary", v),
		aro:    ui.NuevoAro(radio, ui.SinHueco, v),
	}
	r.objs = append(r.aro.Antes(r.sombra.Objeto(), r.fondo), r.glifo.Objeto())
	r.Refresh()
	return r
}

type fabEditarRenderer struct {
	b      *BotonEditarMovil
	sombra *ui.Sombra
	fondo  *canvas.Rectangle
	glifo  *iconos.Dibujo
	aro    *ui.Aro
	objs   []fyne.CanvasObject
}

func (r *fabEditarRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *fabEditarRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *fabEditarRenderer) Destroy()                     {}

func (r *fabEditarRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	r.aro.Colocar(t)
	r.glifo.Colocar((t.Width-iconos.TallaXL)/2, (t.Height-iconos.TallaXL)/2, iconos.TallaXL)
}

func (r *fabEditarRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("primary", v)
	r.fondo.Refresh()
	r.glifo.TenirCon(tema.Color("on-primary", v))
	r.aro.Pintar(v)
	r.aro.Ver(r.b.Enfocado())
}

// ---- Ficha táctil reutilizable para hojas móviles (Docus / Calcus / Diapos) ----

// BotonFichaMovil es una tarjeta táctil de ≥44 dp con icono opcional y rótulo para las
// cuadrículas de las hojas inferiores de Formato, Insertar y Más.
type BotonFichaMovil struct {
	activable

	Icono  iconos.Ed
	Activo bool
	// SoloIcono deja el glifo centrado y el rótulo, solo para el lector de pantalla: en una
	// fila de cuatro no cabe, y «Alin…» dos veces no dice cuál es cuál. Es lo que hace la web.
	SoloIcono bool
}

var _ fyne.Widget = (*BotonFichaMovil)(nil)

// NuevoBotonFichaMovil crea una ficha táctil para las hojas móviles.
func NuevoBotonFichaMovil(icono iconos.Ed, rotulo string, activo bool, alPulsar func()) *BotonFichaMovil {
	b := &BotonFichaMovil{Icono: icono, Activo: activo}
	b.Rotulo, b.AlPulsar = rotulo, alPulsar
	b.ExtendBaseWidget(b)
	return b
}

// MinSize garantiza el suelo táctil de 44 dp de alto.
func (b *BotonFichaMovil) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	alto := ui.SueloTactil(tema.Espacio(11))
	if b.SoloIcono {
		return fyne.NewSize(alto, alto)
	}
	ancho := ui.Medir(b.Rotulo, tema.TextoXS, ui.Medio).Width + tema.Espacio(6)
	if b.Icono != iconos.EdNinguno {
		ancho += IconoBotonCinta + tema.Espacio(2)
	}
	return fyne.NewSize(max(ancho, alto), alto)
}

// CreateRenderer compone la caja redondeada, el glifo opcional y el rótulo.
func (b *BotonFichaMovil) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &fichaMovilRenderer{
		b:      b,
		aro:    ui.NuevoAro(tema.RadioMD, ui.SinHueco, v),
		caja:   ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD),
		texto:  ui.Texto(b.Rotulo, tema.TextoXS, ui.Medio, tema.Color("text", v)),
		texto2: ui.Texto("", tema.TextoXS, ui.Medio, tema.Color("text", v)),
	}
	r.objs = append(r.aro.Antes(r.caja.Objetos()...), r.texto, r.texto2)
	if b.Icono != iconos.EdNinguno {
		r.glifo = iconos.TrazoEd(b.Icono, IconoBotonCinta, "text", v)
		r.objs = append(r.objs, r.glifo.Objeto())
	}
	r.Refresh()
	return r
}

type fichaMovilRenderer struct {
	b     *BotonFichaMovil
	aro   *ui.Aro
	caja  *ui.Caja
	glifo *iconos.Dibujo
	// texto2 es la segunda línea del rótulo, el `line-clamp-2` de la web: caben dos en los
	// 44 px de la ficha, y en una «Insertar columna a la…» salía dos veces igual.
	texto, texto2 *canvas.Text
	objs          []fyne.CanvasObject
}

func (r *fichaMovilRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *fichaMovilRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *fichaMovilRenderer) Destroy()                     {}

func (r *fichaMovilRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	if r.b.SoloIcono && r.glifo != nil {
		r.texto.Hide()
		r.texto2.Hide()
		r.glifo.Colocar((t.Width-IconoBotonCinta)/2, (t.Height-IconoBotonCinta)/2, IconoBotonCinta)
		return
	}
	pad := tema.Espacio(3)
	x := pad
	if r.glifo != nil {
		r.glifo.Colocar(x, (t.Height-IconoBotonCinta)/2, IconoBotonCinta)
		x += IconoBotonCinta + tema.Espacio(2)
	}
	cabe := max(t.Width-x-pad, 0)
	una, dos := r.b.Rotulo, ""
	if ls := ui.Lineas(una, tema.TextoXS, ui.Medio, cabe); len(ls) > 1 {
		una, dos = ls[0], strings.Join(ls[1:], " ")
	}
	ui.Truncar(r.texto, una, tema.TextoXS, ui.Medio, cabe)
	ui.Truncar(r.texto2, dos, tema.TextoXS, ui.Medio, cabe)
	r.texto2.Hidden = dos == ""
	alto := tema.TextoXS.Linea
	if dos != "" {
		alto *= 2
	}
	y := (t.Height - alto) / 2
	ui.ColocarTexto(r.texto, tema.TextoXS, x, y)
	ui.ColocarTexto(r.texto2, tema.TextoXS, x, y+tema.TextoXS.Linea)
}

func (r *fichaMovilRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo, borde, tinta := tema.Color("bg-subtle", v), tema.Color("border", v), tema.Color("text", v)
	if r.b.Activo {
		// Opaco: `selected` lleva transparencia, y debajo está la caja entera del borde.
		fondo, borde = tokens.SobreSRGB(tema.Color("selected", v), tema.Color("surface", v)), tema.Color("primary", v)
	}
	if r.b.Inerte {
		fondo, borde, tinta = atenuar40(fondo), atenuar40(borde), atenuar40(tinta)
	}
	r.caja.Pintar(fondo, borde)
	r.texto.Color, r.texto2.Color = tinta, tinta
	r.texto.Refresh()
	r.texto2.Refresh()
	if r.glifo != nil {
		r.glifo.TenirCon(tinta)
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.b.Enfocado())
	r.Layout(r.b.Size())
}

// AlternarModoMovil conmuta el modo de reflujo móvil en Docus y avisa al lienzo.
func (c *Contexto) AlternarModoMovil() {
	c.ModoMovil = !c.ModoMovil
	if c.AlModoMovil != nil {
		c.AlModoMovil(c.ModoMovil, c.ModoLectura)
	}
	if c.Refrescar != nil {
		c.Refrescar()
	}
}

// PonerModoLectura activa o desactiva el modo lectura móvil (oculta el dock y enseña el FAB).
func (c *Contexto) PonerModoLectura(activo bool) {
	if c.ModoLectura == activo {
		return
	}
	c.ModoLectura = activo
	if c.AlModoMovil != nil {
		c.AlModoMovil(c.ModoMovil, c.ModoLectura)
	}
	if c.Refrescar != nil {
		c.Refrescar()
	}
}

// SeccionHojaMovil pinta un título sobrio de sección (`sytue-overline`) para las hojas
// inferiores de Docus, Calcus y Diapos.
func SeccionHojaMovil(titulo string) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return ui.NuevoParrafo(titulo, tema.Texto2XS, ui.SemiNegrita, "text-subtle", v)
}

// RejillaMovil coloca botones táctiles en `cols` columnas con separación uniforme de 8 dp.
func RejillaMovil(cols int, items ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Rejilla{Hueco: tema.Espacio(2), Fijas: cols}, items...)
}

// RejillaMovilAuto envuelve muestras o fichas en tantas columnas como quepan con ancho
// mínimo `minAncho` y separación de 8 dp (paridad con `flex-wrap gap-2` de la web).
//
// La rejilla va por VALOR: `ui.AltoA` solo le cuenta las filas a ese ancho así. Con un
// puntero caía en su mínimo, el de UNA columna, y tras dos filas de muestras quedaban
// más de 500 px en blanco antes de la sección siguiente.
func RejillaMovilAuto(minAncho float32, items ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Rejilla{Hueco: tema.Espacio(2), Min: minAncho}, items...)
}

// MuestraColorMovil es una muestra circular de ≥44 dp para paletas de color de contenido
// dentro de las hojas móviles: el `rounded-full border` de la web con su disco de 24,
// también con borde, que sin él el blanco no se veía.
type MuestraColorMovil struct {
	activable
	Hex    string
	Activo bool
}

var _ fyne.Widget = (*MuestraColorMovil)(nil)

// NuevaMuestraColorMovil crea una muestra táctil para una paleta de color de contenido.
func NuevaMuestraColorMovil(hex, rotulo string, activo bool, alPulsar func()) *MuestraColorMovil {
	m := &MuestraColorMovil{Hex: hex, Activo: activo}
	m.Rotulo, m.AlPulsar = rotulo, alPulsar
	m.ExtendBaseWidget(m)
	return m
}

func (m *MuestraColorMovil) MinSize() fyne.Size {
	m.ExtendBaseWidget(m)
	lado := max(ui.SueloTactil(tema.Espacio(9)), LadoBotonMovil)
	return fyne.NewSize(lado, lado)
}

func (m *MuestraColorMovil) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &muestraMovilRenderer{
		m:     m,
		aro:   ui.NuevoAro(m.MinSize().Height/2, ui.SinHueco, v),
		borde: ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), m.MinSize().Height/2),
	}
	r.objs = r.aro.Antes(r.borde.Objetos()...)
	if m.Hex == "transparent" {
		r.cruz = iconos.TrazoEd(iconos.EdCerrar, 14, "text-muted", v)
		r.objs = append(r.objs, r.cruz.Objeto())
	} else {
		r.disco = ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.Espacio(3))
		r.objs = append(r.objs, r.disco.Objetos()...)
	}
	r.Refresh()
	return r
}

type muestraMovilRenderer struct {
	m     *MuestraColorMovil
	aro   *ui.Aro
	borde *ui.Caja
	disco *ui.Caja // nil en «sin color», que lleva la cruz
	cruz  *iconos.Dibujo
	objs  []fyne.CanvasObject
}

func (r *muestraMovilRenderer) MinSize() fyne.Size           { return r.m.MinSize() }
func (r *muestraMovilRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *muestraMovilRenderer) Destroy()                     {}

func (r *muestraMovilRenderer) Layout(t fyne.Size) {
	// Un círculo del lado corto, centrado: la columna de la rejilla es algo más ancha.
	d := min(t.Width, t.Height)
	pos, tam := fyne.NewPos((t.Width-d)/2, (t.Height-d)/2), fyne.NewSize(d, d)
	r.aro.ColocarEn(pos, tam)
	ui.MoverCaja(r.borde, pos, tam)
	if lado := tema.Espacio(6); r.disco != nil {
		ui.MoverCaja(r.disco, fyne.NewPos((t.Width-lado)/2, (t.Height-lado)/2), fyne.NewSize(lado, lado))
	}
	if r.cruz != nil {
		r.cruz.Colocar((t.Width-14)/2, (t.Height-14)/2, 14)
	}
}

func (r *muestraMovilRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	borde := tema.Color("border", v)
	if r.m.Activo {
		borde = tema.Color("primary", v)
	}
	r.borde.Pintar(tema.Color("surface", v), borde)
	if r.disco != nil {
		col, ok := Hex(r.m.Hex)
		if !ok {
			col = tema.Color("surface", v)
		}
		r.disco.Pintar(col, tema.Color("border", v))
	}
	if r.cruz != nil {
		r.cruz.TenirCon(tema.Color("text-muted", v))
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.m.Enfocado())
}
