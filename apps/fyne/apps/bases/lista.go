// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

// paridad-web: apps/frontend/apps/bases/src/pages/index.astro

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Medidas de «Mis bases» (BasesApp.tsx).
var (
	// anchoLista es el `max-w-4xl` de la página.
	anchoLista = 56 * float32(tema.Rem)
	// altoEsqueleto es el `height="5rem"` de las dos filas de carga: lo que mide la
	// tarjeta que llega (antes 3,5 rem, de cuando la tarjeta era `p-3` y de dos líneas).
	altoEsqueleto = 5 * float32(tema.Rem)
)

// cargarLista pide las bases a las que se tiene acceso.
func (p *Pantalla) cargarLista() {
	p.Cargando, p.Fallo = true, ""
	p.Repintar()
	if p.svc == nil {
		return
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		lista, err := p.svc.ListBases(ctx)
		enHilo(func() {
			p.Cargando = false
			if err != nil {
				p.Fallo = p.mensajeDeError(err)
			} else {
				p.Lista = lista
			}
			p.Repintar()
		})
	})
}

// Recargar vuelve a pedir la lista, si es lo que se ve: al salir de una base se pide sola.
func (p *Pantalla) Recargar() {
	if p.abierta == nil {
		p.cargarLista()
	}
}

// ajustarCrear apaga «Crear base» sin nombre, como el `disabled={!nombre.trim()}`.
func (p *Pantalla) ajustarCrear() {
	if p.crear == nil {
		return
	}
	p.crear.Inerte = strings.TrimSpace(p.nombre.Texto()) == ""
	p.crear.Cargando = p.creando
	p.crear.Refresh()
}

// crearBase crea la base con el nombre escrito y, si se ha elegido una, su plantilla; y la
// abre. Una plantilla son varias peticiones: si una falla, la base está creada pero le
// falta algo, y eso se dice en vez de abrirla como si nada.
func (p *Pantalla) crearBase() {
	nombre := strings.TrimSpace(p.nombre.Texto())
	if nombre == "" || p.creando || p.svc == nil {
		return
	}
	p.creando, p.Fallo = true, ""
	p.ajustarCrear()
	tablas := p.tablasDePlantilla(p.plantilla)
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		b, err := p.svc.CreateBase(ctx, nombre)
		cancelar()
		var aMedias error
		if err == nil {
			aMedias = p.crearPlantilla(b.ID, tablas)
		}
		enHilo(func() {
			p.creando = false
			if aMedias != nil {
				p.nombre.PonerTexto("")
				p.ajustarCrear()
				p.cargarLista()
				p.Fallo = p.t("template.partial", i18n.Vars{"name": nombre}) + " " + p.mensajeDeError(aMedias)
				p.Repintar()
				return
			}
			if err != nil {
				p.Fallo = p.mensajeDeError(err)
				p.ajustarCrear()
				p.Repintar()
				return
			}
			p.nombre.PonerTexto("")
			p.plantilla = ""
			p.ajustarCrear()
			p.Abrir(b.ID)
		})
	})
}

// objetoLista es BasesApp.tsx: el título, el alta de una base y la lista.
func (p *Pantalla) objetoLista(v tema.Variante) fyne.CanvasObject {
	// Un botón NUEVO en cada repintado: el que venía de «cargando» se quedaba con el sitio
	// de la rueda y el rótulo cortado (visto en una ventana real, 2026-10-05).
	// Con el «+» de la web (`leadingIcon={<Icon name="plus" size={16} />}`): es la acción
	// de crear de la pantalla y era el único «crear» de la app sin su glifo.
	p.crear = ui.NuevoBoton(p.t("bases.create"), p.crearBase).ConIcono(iconos.Mas, 16)
	p.ajustarCrear()
	// `border-b border-border-subtle pb-6`: el alta va separada de la lista por un filete,
	// con el mismo aire encima que debajo. Sin él, el campo del nombre y el buscador de
	// debajo se leían como un solo formulario.
	filete := ui.NuevoLiso("border-subtle")
	filete.Minimo = fyne.NewSize(0, tema.Borde)
	campoAlta := ui.GrupoCampo(p.t("bases.newName"), false, p.nombre, "", "")
	rotulos := append(make([]string, 0, 1+len(plantillas)), p.t("template.none"))
	for _, x := range plantillas {
		rotulos = append(rotulos, p.t(claveDePlantilla[x]))
	}
	selector := ui.NuevoSelector(rotulos, func(i int) {
		p.plantilla = ""
		if i > 0 {
			p.plantilla = plantillas[i-1]
		}
	})
	selector.Rotulo, selector.Elegida = p.t("template.label"), slices.Index(plantillas, p.plantilla)+1
	campoPlantilla := ui.GrupoCampo(p.t("template.label"), false, selector, "", "")
	var alta fyne.CanvasObject
	if p.tam.Width > 0 && p.tam.Width < ui.CorteSM {
		alta = container.New(ui.Columna{Hueco: tema.Espacio(3)}, campoAlta, campoPlantilla, container.New(ui.Fila{}, p.crear))
	} else {
		for _, r := range rotulos { // `w-auto`: lo que mide su opción más larga
			selector.Ancho = max(selector.Ancho, ui.Medir(r, tema.TextoBase, ui.Normal).Width+3.5*tema.Rem)
		}
		alta = container.New(extremos{Hueco: tema.Espacio(3)}, campoAlta, campoPlantilla, p.crear)
	}
	hijos := []fyne.CanvasObject{
		ui.NuevoRotulo(p.t("bases.title"), tema.Texto2XL, ui.SemiNegrita, "text"),
		container.New(ui.Columna{Hueco: tema.Espacio(6)}, alta, filete),
	}
	if p.Fallo != "" {
		hijos = append(hijos, alerta(p.Fallo, v))
		if len(p.Lista) == 0 && !p.Cargando {
			hijos = append(hijos, ui.NuevoBoton(p.t("report.retry"), p.cargarLista))
		}
	}
	switch {
	case p.Cargando:
		// Las dos barras son UN grupo de carga: laten a una y dicen «Cargando» una vez.
		b := ui.NuevosBloquesEsqueleto()
		hijos = append(hijos, b.Con(container.New(ui.Columna{Hueco: tema.Espacio(2)},
			b.Bloque(0, altoEsqueleto), b.Bloque(0, altoEsqueleto))))
	case len(p.Lista) == 0 && p.Fallo == "":
		hijos = append(hijos, p.vacioLista(v))
	default:
		// Con una sola base no hay nada que buscar; con lo escrito, el campo se queda
		// aunque la lista se quede en una. El buscador y su lista son UN bloque (`flex
		// flex-col gap-3`): a los 24 del resto de la página, el buscador quedaba tan
		// lejos de lo que filtra como del alta de arriba.
		bloque := p.resultadosLista(v)
		if len(bloque) > 0 {
			hijos = append(hijos, container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloque...))
		}
	}
	return container.New(acotado{Max: anchoLista, Margen: p.margenPagina()},
		container.New(ui.Columna{Hueco: tema.Espacio(6)}, hijos...))
}

func (p *Pantalla) resultadosLista(v tema.Variante) []fyne.CanvasObject {
	var bloque []fyne.CanvasObject
	q := strings.TrimSpace(p.buscar.Texto())
	g := p.recuerdosGenerales()
	roles := []string{"*", "owner", "editor", "commenter", "viewer", ""}
	favoritas := map[string]bool{}
	for _, id := range g.Favoritas {
		favoritas[id] = true
	}
	vistas := ordenarBases(filtrarBases(p.Lista, q), g.Favoritas, g.Orden)
	vistas = slices.DeleteFunc(vistas, func(b api.BasesBase) bool {
		return p.permisoLista != 0 && b.Role != roles[p.permisoLista] || p.soloFavoritas && !favoritas[b.ID]
	})
	filtrado := p.permisoLista != 0 || p.soloFavoritas
	if len(p.Lista) > 1 || p.buscar.Texto() != "" || filtrado {
		bloque = append(bloque, p.buscadorYOrden(), p.filtrosLista(roles, filtrado, len(vistas)))
	}
	if len(vistas) == 0 && q == "" && filtrado {
		bloque = append(bloque, ui.NuevoParrafo(p.t("grid.noMatches"), tema.TextoSM, ui.Normal, "text-muted", v).A(p.anchoContenido()))
	}
	if len(vistas) == 0 && q != "" {
		bloque = append(bloque, ui.NuevoParrafo(p.t("bases.noMatches", i18n.Vars{"q": q}), tema.TextoSM, ui.Normal, "text-muted", v).A(p.anchoContenido()))
	}
	filas := make([]fyne.CanvasObject, 0, len(vistas))
	for _, b := range vistas {
		filas = append(filas, container.New(conFavorita{}, p.tarjeta(b), p.botonFavorita(b)))
	}
	if len(filas) > 0 {
		bloque = append(bloque, container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...))
	}
	return bloque
}

func (p *Pantalla) filtrosLista(roles []string, filtrado bool, n int) fyne.CanvasObject {
	permiso := ui.NuevoSelector([]string{p.t("share.role"), p.t("role.owner"), p.t("role.editor"), p.t("role.commenter"), p.t("role.viewer"), p.t("bases.partial")}, func(i int) {
		if i >= 0 && i < len(roles) {
			p.permisoLista = i
			p.Repintar()
		}
	})
	permiso.Elegida, permiso.Rotulo = p.permisoLista, p.t("share.role")
	favorita := ui.NuevaCasilla(p.t("bases.favoritesOnly"), func(si bool) { p.soloFavoritas = si; p.Repintar() })
	favorita.Marcada = p.soloFavoritas
	filtros := []fyne.CanvasObject{permiso, container.New(ui.Fila{Hueco: tema.Espacio(3)}, favorita, ui.NuevoRotulo(fmt.Sprintf("%d / %d", n, len(p.Lista)), tema.TextoSM, ui.Normal, "text-muted"))}
	if filtrado || p.buscar.Texto() != "" {
		filtros = append(filtros, ui.NuevoBoton(p.t("report.clearSelection"), func() { p.permisoLista = 0; p.soloFavoritas = false; p.buscar.PonerTexto(""); p.Repintar() }).Con(ui.Fantasma, ui.TallaSM))
	}
	columnas := len(filtros)
	if p.tam.Width > 0 && p.tam.Width < ui.CorteSM {
		columnas = 1
	}
	return container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(2)}, filtros...)
}

// buscadorYOrden es la búsqueda de la lista y, a su lado, cómo se ordena: lo último
// cambiado primero o por nombre. Las favoritas van siempre delante.
func (p *Pantalla) buscadorYOrden() fyne.CanvasObject {
	g := p.recuerdosGenerales()
	ordenes := []string{ordenFecha, ordenNombre}
	rotulos := []string{p.t("bases.order.date"), p.t("bases.order.name")}
	orden := ui.NuevoSelector(rotulos, func(i int) {
		g.Orden = ordenes[i]
		p.guardarGenerales()
		p.Repintar()
	})
	orden.Rotulo, orden.Elegida = p.t("bases.order"), slices.Index(ordenes, g.Orden)
	if p.tam.Width > 0 && p.tam.Width < ui.CorteSM {
		return container.New(ui.Columna{Hueco: tema.Espacio(2)}, p.buscar, orden)
	}
	for _, r := range rotulos {
		orden.Ancho = max(orden.Ancho, ui.Medir(r, tema.TextoBase, ui.Normal).Width+3.5*tema.Rem)
	}
	return container.New(extremos{Hueco: tema.Espacio(2), Centro: true}, p.buscar, orden)
}

// botonFavorita es el corazón de una base: relleno si es favorita. Va al lado de la
// tarjeta y no dentro, para que el teclado llegue a los dos.
func (p *Pantalla) botonFavorita(b api.BasesBase) *ui.BotonIcono {
	g := p.recuerdosGenerales()
	x := ui.NuevoBotonIcono(iconos.Corazon, p.t("bases.favorite", i18n.Vars{"name": b.Name}), func() {
		g.Favoritas = alternarEn(g.Favoritas, b.ID)
		p.guardarGenerales()
		p.Repintar()
	})
	x.Lado = ladoFavorita()
	x.Pulsado = slices.Contains(g.Favoritas, b.ID)
	return x
}

// ladoFavorita es el lado del corazón: 44 donde se pulsa con el dedo.
func ladoFavorita() float32 { return ui.SueloTactil(ui.LadoIconoLG) }

// conFavorita pone el corazón al final de la tarjeta, encima de su margen.
type conFavorita struct{}

func (conFavorita) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

// AltoCon es el de la tarjeta: lo pregunta la columna que la coloca.
func (conFavorita) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return ui.AltoA(objs[0], ancho)
}

func (conFavorita) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	lado := ladoFavorita()
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(t.Width-lado-tema.Espacio(2), (t.Height-lado)/2))
	objs[1].Resize(fyne.NewSquareSize(lado))
}

// enUnParrafo es la descripción como la reparte un `<span>` de la web: los saltos de
// línea y los espacios seguidos son un espacio. La tarjeta la corta a dos líneas.
func enUnParrafo(s string) string { return strings.Join(strings.Fields(s), " ") }

// tarjeta es el `<a>` de una base: su nombre, cuándo se actualizó (y de qué organización
// viene, si es de fuera) y el rol de quien mira.
func (p *Pantalla) tarjeta(b api.BasesBase) *tarjetaBase {
	detalle := p.t("bases.updated", i18n.Vars{"date": i18n.FormatDate(p.tr.Locale(), b.UpdatedAt.Local())})
	if b.HostOrg != "" {
		detalle += " · " + p.t("bases.external", i18n.Vars{"org": b.HostOrg})
	}
	rol, tono := p.t("bases.partial"), ui.InsigniaNeutra
	if b.Role != "" {
		rol = p.t("role." + b.Role)
	}
	if b.Role == api.BasesOwner {
		tono = ui.InsigniaPrimaria
	}
	id := b.ID
	x := &tarjetaBase{Nombre: b.Name, Descripcion: enUnParrafo(b.Description), Detalle: detalle, Rol: rol, Tono: tono, Color: tonoDeBase(id), AlPulsar: func() { p.Abrir(id) }}
	x.ExtendBaseWidget(x)
	return x
}

// tarjetaBase es la fila de una base en «Mis bases»: `border-border bg-surface
// hover:bg-bg-subtle sytue-focus-ring rounded-lg border p-4 gap-3`, con el nombre
// (`font-semibold`, la letra raíz), la descripción en `text-sm` hasta dos líneas
// (`line-clamp-2`) y el detalle a la izquierda, a `gap-1` uno de otro, y la insignia del
// rol a la derecha. No es una pieza de @sytue/ui: la web la escribe a mano en
// BasesApp.tsx. El borde y el foco sí son los comunes (`ui.Caja`, `ui.Aro`): con un
// `StrokeWidth` el filete salía a media fuerza y el foco era un borde gordo por dentro.
type tarjetaBase struct {
	widget.BaseWidget
	Nombre, Detalle, Rol string
	// Descripcion es la de la base, en un párrafo; vacía, la fila no la pinta.
	Descripcion string
	Tono        ui.Tono
	// Color es el color de grupo de la base, en su icono (`CardIcon`).
	Color    ui.TonoTarjeta
	AlPulsar func()

	encima, enfocada bool
}

var (
	_ fyne.Tappable     = (*tarjetaBase)(nil)
	_ fyne.Focusable    = (*tarjetaBase)(nil)
	_ desktop.Hoverable = (*tarjetaBase)(nil)
)

// Medidas de la tarjeta: `p-4` por dentro de su borde (17 desde el canto), `gap-3` entre
// icono, texto e insignia y `gap-1` entre las líneas del texto. Medida en Chromium el
// 2026-11-29: 78 de alto sin descripción, 100 con una línea y 118 con dos.
var (
	margenTarjeta = tema.Borde + tema.Espacio(4)
	// margenFavorita es el `pe-14` que deja sitio al corazón al final de la tarjeta.
	margenFavorita = tema.Borde + tema.Espacio(14)
	huecoTarjeta   = tema.Espacio(3)
	huecoLineas    = tema.Espacio(1)
)

// lineasDescripcion es el `line-clamp-2` de la descripción.
const lineasDescripcion = 2

// ladoIconoBase es el `size-10` del icono de color de una base, y ladoGlifoBase su glifo.
var (
	ladoIconoBase = tema.Espacio(10)
	ladoGlifoBase = float32(20)
)

func (x *tarjetaBase) MinSize() fyne.Size {
	ancho := ladoIconoBase + huecoTarjeta + ui.MedidaInsignia(x.Rol).Width + margenTarjeta + margenFavorita + huecoTarjeta
	return fyne.NewSize(ancho, x.altoA(x.Size().Width))
}

// anchoTexto es lo que queda para las líneas en una tarjeta de ese ancho.
func (x *tarjetaBase) anchoTexto(ancho float32) float32 {
	return max(ancho-margenTarjeta-margenFavorita-ladoIconoBase-2*huecoTarjeta-ui.MedidaInsignia(x.Rol).Width, 0)
}

// parrafoDescripcion es la descripción como la reparte la tarjeta: la misma cuenta
// para medir y para pintar.
func (x *tarjetaBase) parrafoDescripcion(tinta color.NRGBA) *ui.Parrafo {
	p := ui.NuevoParrafoConTinta(x.Descripcion, tema.TextoSM, ui.Normal, tinta).Recortado(lineasDescripcion)
	p.PartirPalabras = true
	return p
}

// parrafoDetalle es la fecha y la organización, repartidas y sin tope: en la web el detalle no
// lleva `truncate`, y en un teléfono con «…» se perdía justo de qué organización es la base.
func (x *tarjetaBase) parrafoDetalle(tinta color.NRGBA) *ui.Parrafo {
	p := ui.NuevoParrafoConTinta(x.Detalle, tema.TextoSM, ui.Normal, tinta)
	p.PartirPalabras = true
	return p
}

// lineasDetalle son las líneas del detalle a ese ancho de tarjeta; una mientras no se sabe.
func (x *tarjetaBase) lineasDetalle(ancho float32) int {
	if ancho <= 0 {
		return 1
	}
	return max(len(ui.LineasDe(x.parrafoDetalle(color.NRGBA{}), x.anchoTexto(ancho))), 1)
}

// lineasDe son las líneas que ocupa la descripción a ese ancho de tarjeta. Sin ancho
// todavía (el mínimo que se pide antes de colocarla) cuenta las dos: si se quedara
// corta, la columna declararía menos alto del que luego ocupa y el desplazamiento no
// llegaría a la última tarjeta.
func (x *tarjetaBase) lineasDe(ancho float32) int {
	if x.Descripcion == "" {
		return 0
	}
	if ancho <= 0 {
		return lineasDescripcion
	}
	return max(len(ui.LineasDe(x.parrafoDescripcion(color.NRGBA{}), x.anchoTexto(ancho))), 1)
}

// AltoPara es lo que mide a ese ancho: lo pregunta la columna que la coloca
// (`ui.AltoA`), porque el alto depende de en cuántas líneas se reparta la descripción.
func (x *tarjetaBase) AltoPara(ancho float32) float32 { return x.altoA(ancho) }

// altoTexto es lo que ocupan las líneas de texto a ese ancho: nombre, descripción si la
// hay y detalle, con su `gap-1`.
func (x *tarjetaBase) altoTexto(ancho float32) float32 {
	alto := tema.TextoRaiz.Linea + huecoLineas + float32(x.lineasDetalle(ancho))*tema.TextoSM.Linea
	if n := x.lineasDe(ancho); n > 0 {
		alto += float32(n)*tema.TextoSM.Linea + huecoLineas
	}
	return alto
}

// altoA es lo que mide la tarjeta a ese ancho.
func (x *tarjetaBase) altoA(ancho float32) float32 {
	return 2*margenTarjeta + max(x.altoTexto(ancho), ladoIconoBase)
}

func (x *tarjetaBase) Tapped(*fyne.PointEvent) {
	if x.AlPulsar != nil {
		x.AlPulsar()
	}
}

func (x *tarjetaBase) MouseIn(*desktop.MouseEvent)    { x.encima = true; x.Refresh() }
func (x *tarjetaBase) MouseMoved(*desktop.MouseEvent) {}
func (x *tarjetaBase) MouseOut()                      { x.encima = false; x.Refresh() }
func (x *tarjetaBase) FocusGained()                   { x.enfocada = true; x.Refresh() }
func (x *tarjetaBase) FocusLost()                     { x.enfocada = false; x.Refresh() }
func (x *tarjetaBase) TypedRune(r rune) {
	if r == ' ' {
		x.Tapped(nil)
	}
}

func (x *tarjetaBase) TypedKey(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
		x.Tapped(nil)
		return
	}
	ui.SubirEscape(x, k)
}

// AccessibilityLabel dice el nombre, el detalle y el rol, que es lo que lee el enlace.
func (x *tarjetaBase) AccessibilityLabel() string {
	if x.Descripcion != "" {
		return x.Nombre + ", " + x.Descripcion + ", " + x.Detalle + ", " + x.Rol
	}
	return x.Nombre + ", " + x.Detalle + ", " + x.Rol
}

// AccessibilityRole: es el enlace a la base.
func (x *tarjetaBase) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

func (x *tarjetaBase) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &tarjetaRenderer{
		x:        x,
		aro:      ui.NuevoAro(tema.RadioLG, ui.ConHueco, v),
		caja:     ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioLG),
		nombre:   ui.Texto(x.Nombre, tema.TextoRaiz, ui.SemiNegrita, tema.Color("text", v)),
		detalle:  x.parrafoDetalle(tema.Color("text-muted", v)),
		descr:    x.parrafoDescripcion(tema.Color("text-muted", v)),
		insignia: ui.NuevaInsignia(x.Rol, x.Tono),
		icono:    canvas.NewRectangle(color.Transparent),
	}
	r.icono.CornerRadius = tema.RadioLG
	relleno, tinta := ui.TonoSolido(x.Color, v)
	r.icono.FillColor = relleno
	r.glifo = iconos.TrazoConTinta(iconos.BaseDeDatos, ladoGlifoBase, tinta)
	r.objetos = r.aro.Antes(r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.icono, r.glifo.Objeto(), r.nombre, r.descr, r.detalle, r.insignia)
	r.Refresh()
	return r
}

type tarjetaRenderer struct {
	x              *tarjetaBase
	aro            *ui.Aro
	caja           *ui.Caja
	nombre         *canvas.Text
	descr, detalle *ui.Parrafo
	insignia       *ui.Insignia
	icono          *canvas.Rectangle
	glifo          *iconos.Dibujo
	objetos        []fyne.CanvasObject
}

func (r *tarjetaRenderer) Destroy()                     {}
func (r *tarjetaRenderer) MinSize() fyne.Size           { return r.x.MinSize() }
func (r *tarjetaRenderer) Objects() []fyne.CanvasObject { return r.objetos }

func (r *tarjetaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	ins := ui.MedidaInsignia(r.x.Rol)
	r.insignia.Resize(ins)
	r.insignia.Move(fyne.NewPos(t.Width-margenFavorita-ins.Width, (t.Height-ins.Height)/2))
	yIcono := (t.Height - ladoIconoBase) / 2
	r.icono.Move(fyne.NewPos(margenTarjeta, yIcono))
	r.icono.Resize(fyne.NewSquareSize(ladoIconoBase))
	r.glifo.Colocar(margenTarjeta+(ladoIconoBase-ladoGlifoBase)/2, yIcono+(ladoIconoBase-ladoGlifoBase)/2, ladoGlifoBase)
	xTexto := margenTarjeta + ladoIconoBase + huecoTarjeta
	cabe := r.x.anchoTexto(t.Width)
	ui.Truncar(r.nombre, r.x.Nombre, tema.TextoRaiz, ui.SemiNegrita, cabe)
	y := (t.Height - r.x.altoTexto(t.Width)) / 2
	ui.ColocarTexto(r.nombre, tema.TextoRaiz, xTexto, y)
	y += tema.TextoRaiz.Linea + huecoLineas
	if r.x.Descripcion == "" {
		r.descr.Hide()
	} else {
		r.descr.Show()
		r.descr.Texto = r.x.Descripcion
		m := ui.MedidaParrafo(r.descr, cabe)
		r.descr.Move(fyne.NewPos(xTexto, y))
		r.descr.Resize(m)
		r.descr.Refresh()
		y += m.Height + huecoLineas
	}
	r.detalle.Texto = r.x.Detalle
	r.detalle.Move(fyne.NewPos(xTexto, y))
	r.detalle.Resize(ui.MedidaParrafo(r.detalle, cabe))
	r.detalle.Refresh()
}

func (r *tarjetaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relleno, tinta := ui.TonoSolido(r.x.Color, v)
	r.icono.FillColor = relleno
	r.glifo.TenirCon(tinta)
	r.nombre.Color = tema.Color("text", v)
	r.detalle.Tinta = tema.Color("text-muted", v)
	r.descr.Tinta = tema.Color("text-muted", v)
	r.insignia.Refresh()
	fondo := "surface"
	if r.x.encima {
		fondo = "bg-subtle"
	}
	r.caja.Pintar(tema.Color(fondo, v), tema.Color("border", v))
	r.aro.Pintar(v)
	r.aro.Ver(r.x.enfocada)
	r.Layout(r.x.Size())
	canvas.Refresh(r.x)
}
