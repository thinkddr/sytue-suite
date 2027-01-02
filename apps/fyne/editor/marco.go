// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/peticion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Marco es la rejilla de zonas del editor (`EditorLayout.tsx`): cabecera · cinta ·
// [franja de aviso] · [mandos de la voz] · [carril | panel | lienzo | ajustes] · barra de estado.
//
// Es la única pieza con estado propio: sabe qué zonas hay montadas y las recompone
// cuando el contexto cambia. Todo lo demás lee del contexto y se pinta.
type Marco struct {
	widget.BaseWidget

	ctx *Contexto

	cabecera  *Cabecera
	cinta     *Cinta
	franja    *ui.FranjaSoloLectura
	mandos    FranjaDeLienzo // los de la voz, mientras se lee
	carril    *Carril
	estado    *BarraEstado
	dock      *DockMovil
	fabEditar *BotonEditarMovil
	panel     *PanelLateral
	ajustes   *PanelLateral
	centro    fyne.CanvasObject
	// cubre es la pantalla que ocupa el marco ENTERO mientras el documento carga (el
	// esqueleto del cromo) o si no se pudo abrir (el error con sus dos salidas), como
	// `EditorApp.tsx`, que en esos dos casos no monta el editor. nil: el editor.
	cubre fyne.CanvasObject
	// cubreDe es el estado de `cubre`: recomponer en el mismo estado conserva la
	// pantalla, porque rehacer el esqueleto en cada `Refrescar` dejaría vivo el pulso
	// de los bloques viejos.
	cubreDe Estado
	// lienzo es el objeto del lienzo, pedido UNA vez: se conserva aunque el centro
	// enseñe un estado, para no perder su desplazamiento ni su selección.
	lienzo fyne.CanvasObject
	// zoomLienzo es el último zoom pintado: recomponer el marco a la misma medida no
	// vuelve a colocar su lienzo, y solo un cambio de zoom debe invalidarlo.
	zoomLienzo int
	// lienzoAtajo es el lienzo donde ya están puestos Ctrl/Cmd+P y el zoom: el de la
	// ventana o, en un conjunto, el de su sección.
	lienzoAtajo fyne.Canvas
	// tecladoAlto es lo que el teclado en pantalla tapa desde abajo en móvil.
	tecladoAlto float32
	// buscarAbierto es si el panel «Buscar» estaba abierto en la última recomposición.
	buscarAbierto bool
	compacto      bool
	renombrar     *ui.Dialogo
	// arm es el armazón que la app pone en su ventana (barraapp.go), con
	// `SinBarraMovil = true` porque la cabecera del editor ya se compacta a 52 px.
	arm *ui.Armazon
}

// ResaltesDeBusqueda es el lienzo que pinta las coincidencias de «Buscar» y las quita
// al cerrarse el panel, como la web, que borra su pintura al desmontarlo. Al volver a
// abrirlo —con lo tecleado, que el panel conserva— las vuelve a pintar.
type ResaltesDeBusqueda interface {
	OcultarResaltes()
	MostrarResaltes()
}

// avisarBuscar avisa al lienzo cuando el panel «Buscar» se abre o se cierra.
func (m *Marco) avisarBuscar(abierto bool) {
	if abierto == m.buscarAbierto {
		return
	}
	m.buscarAbierto = abierto
	if l, ok := m.ctx.Lienzo.(ResaltesDeBusqueda); ok {
		if abierto {
			l.MostrarResaltes()
		} else {
			l.OcultarResaltes()
		}
	}
}

var _ fyne.Widget = (*Marco)(nil)

// NuevoMarco monta el editor entero. `alVolver` es el «Volver a tus documentos».
//
// El contexto se guarda por puntero y su `Refrescar` se cablea aquí: cualquier pieza
// que lo cambie repinta el marco, que es lo único que sabe recomponer las zonas.
func NuevoMarco(ctx *Contexto, r *Registro, alVolver func()) *Marco {
	m := &Marco{ctx: ctx, zoomLienzo: ctx.Zoom}
	m.ExtendBaseWidget(m)
	ctx.Refrescar = m.Recomponer
	ctx.Volver = alVolver
	m.cabecera = NuevaCabecera(ctx, alVolver)
	ctx.EnfocarTitulo = func() {
		if m.compacto {
			m.renombrarCompacto()
		} else {
			m.cabecera.EnfocarTitulo()
		}
	}
	ctx.Atajos = func() {
		if l := fyne.CurrentApp().Driver().CanvasForObject(m); l != nil {
			ctx.AlternarAtajos(l)
		}
	}
	m.cinta = NuevaCinta(ctx, r)
	m.carril = NuevoCarril(ctx)
	// La barra se construye UNA vez y aquí.
	//
	// Estaba en `Objects()`, que Fyne llama en cada pintado Y en cada Layout: se
	// colocaba una instancia y se pintaba otra, así que la barra salía sin colocar
	// —en (0,0), encima de la cabecera—. Se vio en la captura, no en un test: los
	// guardianes de medida comprueban las bandas que sí se colocan.
	m.estado = NuevaBarraEstado(ctx)
	m.dock = NuevoDockMovil(ctx)
	m.dock.AnclaCompartir = m.cabecera.mas
	m.dock.AlCambioHoja = func() {
		m.cabecera.Sincronizar()
		m.cabecera.Refresh()
	}
	m.cabecera.AlFormato = m.dock.AlternarHojaFormato
	m.cabecera.AlMas = m.dock.AlternarHojaMas
	m.cabecera.HojaAbierta = func() string { return m.dock.hojaAbierta }
	ctx.AbrirFormatoMovil = m.dock.AbrirHojaFormato
	m.dock.Hide()
	m.fabEditar = NuevoBotonEditarMovil(ctx.Traducir("mobile.editMode"), func() {
		ctx.PonerModoLectura(false)
	})
	m.fabEditar.Hide()
	ctx.RefrescarEstado, ctx.RefrescarCabecera = m.estado.Refresh, m.RefrescarCabecera
	m.recomponer()
	return m
}

// DockMovil devuelve la barra inferior móvil del editor (para pruebas y accesos directos).
func (m *Marco) DockMovil() *DockMovil { return m.dock }

// AccessibilityRole lo anuncia como contenedor.
func (m *Marco) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// RefrescarCabecera repinta la cabecera y la barra de estado sin rehacer la cinta ni los
// paneles: es para lo que pasa solo (se guardó, entró alguien, empezó una llamada). Con
// Recomponer, cada autoguardado plegaba la cinta desplegada y cerraba la paleta que se
// tuviera abierta en ella.
func (m *Marco) RefrescarCabecera() {
	m.cabecera.Sincronizar()
	m.cabecera.Refresh()
	m.estado.Refresh()
}

// PonerGuardado cambia lo que dice el chip de guardado.
func (m *Marco) PonerGuardado(g Guardado) {
	if m.ctx.Guardado != g {
		m.ctx.Guardado = g
		m.RefrescarCabecera()
	}
}

// Recomponer rehace las zonas que dependen del contexto y repinta.
//
// La cabecera y la barra de estado se construyen una vez y NO se rehacen, así que hay
// que refrescarlas aquí: sin esto, el chip de guardado se quedaba en «Guardado» con el
// documento sucio y la barra decía «Diapositiva 1» en la tercera, porque el `Refresh`
// del marco solo repinta el marco.
func (m *Marco) Recomponer() {
	m.recomponer()
	if m.lienzo != nil && m.zoomLienzo != m.ctx.Zoom {
		m.zoomLienzo = m.ctx.Zoom
		m.lienzo.Refresh()
	}
	m.cabecera.Sincronizar()
	m.cabecera.Refresh()
	m.carril.Refresh() // el botón del panel abierto queda pulsado
	m.estado.Refresh()
	m.dock.Reconstruir()
	m.dock.Refresh()
	m.Refresh()
}

func (m *Marco) recomponer() {
	c := m.ctx

	clave := c.MotivoSoloLectura
	if clave == "" {
		clave = "editor.readOnly"
	}
	if c.SoloLectura && clave == MotivoNoSabeEditar {
		// No es el permiso, así que pedir acceso no lo arregla: la salida es la web.
		m.franja = ui.NuevaFranjaSoloLectura(c.textoNoSabeEditar())
		if c.EnLaWeb != nil {
			m.franja.Con(c.Traducir("editor.readOnly.openInWeb"), c.EnLaWeb)
		}
	} else {
		m.franja = peticion.Franja(&c.Peticion, c.SoloLectura, c.Traducir(clave), func(k string, v i18n.Vars) string { return c.Traducir(k, v) })
	}
	if m.franja == nil && !c.SoloLectura && c.BloqueoPropio != nil {
		if aviso, desbloquear := c.BloqueoPropio(); desbloquear != nil {
			m.franja = ui.NuevaFranjaSoloLectura(aviso).Con(c.Traducir("readOnly.edit"), desbloquear)
		}
	}

	m.mandos = nil
	if l, ok := c.Lienzo.(LienzoDeDocumento); ok {
		m.mandos = l.Franja()
	}

	anteriorPanel, anteriorAjustes := m.panel, m.ajustes
	m.panel = nil
	if c.Panel != SinPanel {
		for _, it := range itemsCarril {
			if it.p == c.Panel {
				m.panel = NuevoPanelLateral(c, c.Traducir(it.titulo), cuerpoPanel(c, it.p), false)
				m.panel.conservarDesplazamiento(anteriorPanel)
			}
		}
	}

	m.avisarBuscar(c.Panel == PanelBuscar)

	m.ajustes = nil
	if c.Ajustes {
		m.ajustes = NuevoPanelLateral(c, c.Traducir("view.settingsPanel"), cuerpoAjustes(c), true)
		m.ajustes.conservarDesplazamiento(anteriorAjustes)
	}

	// El centro es el lienzo cuando el documento está listo, y el estado que toque en
	// los otros cinco casos. El lienzo NO se reconstruye al recomponer: se monta una
	// vez y guarda su propio desplazamiento y su selección.
	//
	// El lienzo se guarda aparte del centro: antes se comprobaba `m.centro == nil`, y
	// un documento que llegaba de la red pasaba por «cargando» primero, así que el
	// centro ya no era nil y se quedaba enseñando «Abriendo…» con el documento listo.
	m.ponerCentro()
	m.cinta.Reconstruir()
}

// ponerCentro elige qué ocupa el centro —o el marco entero— según el estado.
func (m *Marco) ponerCentro() {
	c := m.ctx
	cubre, cubreDe := m.cubre, m.cubreDe
	m.cubre = nil
	switch {
	case c.Estado == Listo && c.Lienzo != nil:
		if m.lienzo == nil {
			m.lienzo = c.Lienzo.Objeto()
		}
		m.centro = m.lienzo
	case c.Estado == Cargando || c.Estado == Error:
		if cubre == nil || cubreDe != c.Estado {
			if e, ok := cubre.(*EsqueletoEditor); ok {
				e.Parar()
			}
			cubre = PantallaEstado(c)
		}
		m.cubre, m.cubreDe, m.centro = cubre, c.Estado, nil
	default:
		m.centro = PantallaEstado(c)
	}
	if e, ok := cubre.(*EsqueletoEditor); ok && m.cubre == nil {
		e.Parar() // el documento ya llegó: el pulso se acaba con el esqueleto
	}
}

// MinSize es lo que el editor necesita como mínimo: las bandas fijas más un hueco para
// el lienzo.
func (m *Marco) MinSize() fyne.Size {
	m.ExtendBaseWidget(m)
	alto := AltoCabecera + AltoCinta() + AltoEstado
	if m.franja != nil {
		alto += m.franja.MinSize().Height
	}
	return fyne.NewSize(anchoCarril()+AnchoPanel, alto+AltoCabeceraPanel)
}

// CreateRenderer compone el fondo y las zonas.
func (m *Marco) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return &marcoRenderer{m: m, fondo: canvas.NewRectangle(tema.Color("surface", v)), pie: canvas.NewRectangle(color.Transparent)}
}

type marcoRenderer struct {
	m            *Marco
	fondo, pie   *canvas.Rectangle
	pararTeclado chan struct{}
}

func (r *marcoRenderer) MinSize() fyne.Size { return r.m.MinSize() }

func (r *marcoRenderer) Objects() []fyne.CanvasObject {
	if r.m.cubre != nil {
		return []fyne.CanvasObject{r.fondo, r.m.cubre}
	}
	objs := []fyne.CanvasObject{r.fondo, r.pie, r.m.cabecera, r.m.cinta}
	if r.m.franja != nil {
		objs = append(objs, r.m.franja)
	}
	if r.m.mandos != nil {
		objs = append(objs, r.m.mandos)
	}
	objs = append(objs, r.m.carril)
	if r.m.panel != nil {
		objs = append(objs, r.m.panel)
	}
	if r.m.centro != nil {
		objs = append(objs, r.m.centro)
	}
	if r.m.ajustes != nil {
		objs = append(objs, r.m.ajustes)
	}
	return append(objs, r.m.dock, r.m.fabEditar, r.m.estado)
}

func (r *marcoRenderer) Destroy() {
	if r.pararTeclado != nil {
		close(r.pararTeclado)
		r.pararTeclado = nil
	}
	r.m.quitarAtajos()
}

func (r *marcoRenderer) vigilarTeclado() {
	if !ui.EsMovil() || r.pararTeclado != nil || ui.AltoTeclado == nil {
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(r.m)
	if c == nil {
		return
	}
	parar := make(chan struct{})
	r.pararTeclado = parar
	medir := ui.AltoTeclado
	go func() {
		reloj := time.NewTicker(100 * time.Millisecond)
		defer reloj.Stop()
		ultimo := float32(-1)
		for {
			select {
			case <-parar:
				return
			case <-reloj.C:
			}
			fyne.Do(func() {
				if r.pararTeclado != parar {
					return
				}
				alto := medir(c)
				if alto == ultimo {
					return
				}
				ultimo = alto
				r.m.tecladoAlto = alto
				r.m.Refresh()
			})
		}
	}()
}

// atajoImprimir es Ctrl/Cmd+P (y el zoom) en la ventana del marco, para cuando el foco no lo tiene
// el lienzo (la cinta, un panel): se pone al colocarlo, que es cuando ya tiene ventana.
//
// En el lienzo de SU SECCIÓN (`ui.LienzoDeSeccion`) y no en el de `CanvasForObject`, que es
// el real: dentro de un conjunto (Sytue One) los atajos de Docus seguían vivos con Drive al
// frente, y ⌘P imprimía el documento escondido. Suelto, los dos son el mismo.
func (m *Marco) atajoImprimir() {
	c := ui.LienzoDeSeccion(m)
	if c == nil || c == m.lienzoAtajo {
		return
	}
	m.quitarAtajos()
	m.lienzoAtajo = c
	// Y Ctrl/Cmd +, − y 0 sobre el zoom (`AtajoZoom`), que en la web escucha `window`.
	for _, a := range AtajosDelEditor() {
		c.AddShortcut(a, func(s fyne.Shortcut) {
			if fyne.CurrentApp().Driver().CanvasForObject(m) == nil {
				return
			}
			if cs, ok := s.(*desktop.CustomShortcut); ok {
				m.ctx.AtajoDelEditor(cs)
			}
		})
	}
	// Ctrl/Cmd+S solo hace algo con un fichero que guardar (edición local, fichero.go).
	c.AddShortcut(atajoGuardar, func(s fyne.Shortcut) {
		if fyne.CurrentApp().Driver().CanvasForObject(m) == nil {
			return
		}
		if cs, ok := s.(*desktop.CustomShortcut); ok {
			m.ctx.AtajoGuardarFichero(cs)
		}
	})
}

func (m *Marco) quitarAtajos() {
	c := m.lienzoAtajo
	if c == nil {
		return
	}
	m.lienzoAtajo = nil
	for _, a := range AtajosDelEditor() {
		c.RemoveShortcut(a)
	}
	c.RemoveShortcut(atajoGuardar)
}

func (r *marcoRenderer) Layout(t fyne.Size) {
	r.m.atajoImprimir()
	r.vigilarTeclado()
	m := r.m
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	if m.cubre != nil {
		m.cubre.Move(fyne.NewPos(0, 0))
		m.cubre.Resize(t)
		return
	}

	banda := func(o fyne.CanvasObject, y, alto float32) float32 {
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(t.Width, alto))
		return y + alto
	}
	m.ponerCompacto()
	// Paridad 1:1 con `EditorLayout.tsx`: por debajo de `md` (768 px), tanto con el dedo
	// como con ratón, la cinta y el carril se esconden, la cabecera queda a 52 px y la
	// barra de estado deja paso al dock inferior móvil (o al FAB «Editar» en lectura).
	estrecho := t.Width > 0 && t.Width < ui.CorteMD
	enMovil := !m.compacto && estrecho
	ocultarDockPorLectura := enMovil && m.ctx.Tipo == Documento && m.ctx.ModoLectura
	enLecturaMovil := ocultarDockPorLectura && !m.ctx.SoloLectura
	panelAbierto := m.panel != nil || m.ajustes != nil

	y := float32(0)
	altoEstado := float32(0)
	if !m.compacto {
		y = banda(m.cabecera, 0, m.cabecera.Alto(t.Width))
		switch {
		case enMovil && !ocultarDockPorLectura && !panelAbierto:
			altoEstado = AltoDockMovil()
		case !enMovil:
			altoEstado = AltoEstado
		}
	}
	if enMovil {
		m.cinta.Hide()
	} else {
		m.cinta.Show()
		y = banda(m.cinta, y, m.cinta.Alto(t.Width))
	}
	if m.franja != nil {
		y = banda(m.franja, y, m.franja.MinSize().Height)
	}
	if m.mandos != nil {
		y = banda(m.mandos, y, m.mandos.AltoPara(t.Width))
	}

	teclado := float32(0)
	if enMovil && ui.EsMovil() {
		teclado = max(m.tecladoAlto, 0)
	}
	altoCentro := max(t.Height-y-altoEstado-teclado, 0)
	r.colocarPieYFab(t, enMovil, ocultarDockPorLectura, enLecturaMovil, panelAbierto, altoEstado, teclado)
	r.colocarCentro(t, y, altoCentro, estrecho)
	r.colocarPie(t, altoEstado > 0 || teclado > 0)
}

// LienzoConPie es el que, cuando llega al borde de abajo, dice con qué color sigue bajo la
// barra de inicio del teléfono.
type LienzoConPie interface{ FondoPie() color.NRGBA }

// colocarPie pinta lo que el sistema se queda abajo cuando no hay barra de estado ni dock
// que lo haga: en un teléfono tumbado y en la lectura.
func (r *marcoRenderer) colocarPie(t fyne.Size, hayBarra bool) {
	alto := ui.PieSeguro(r.m)
	if hayBarra || alto <= 0 {
		r.pie.Hide()
		return
	}
	r.pie.FillColor = tema.Color("surface", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	if l, es := r.m.ctx.Lienzo.(LienzoConPie); es && r.m.centro != nil && r.m.centro.Visible() {
		r.pie.FillColor = l.FondoPie()
	}
	r.pie.Move(fyne.NewPos(0, t.Height))
	r.pie.Resize(fyne.NewSize(t.Width, alto))
	r.pie.Show()
}

func (r *marcoRenderer) colocarCentro(t fyne.Size, y, altoCentro float32, ocultarCarril bool) {
	m := r.m
	x := float32(0)
	if ocultarCarril {
		m.carril.Hide()
	} else {
		m.carril.Show()
		m.carril.Move(fyne.NewPos(x, y))
		m.carril.Resize(fyne.NewSize(anchoCarril(), altoCentro))
		x += anchoCarril()
	}
	if r.colocarPanelesCompactos(t, x, y, altoCentro) {
		return
	}
	if m.panel != nil {
		m.panel.Move(fyne.NewPos(x, y))
		m.panel.Resize(fyne.NewSize(AnchoPanel, altoCentro))
		x += AnchoPanel
	}
	der := t.Width
	if m.ajustes != nil {
		der -= AnchoPanel
		m.ajustes.Move(fyne.NewPos(der, y))
		m.ajustes.Resize(fyne.NewSize(AnchoPanel, altoCentro))
	}
	if m.centro != nil {
		m.centro.Move(fyne.NewPos(x, y))
		m.centro.Resize(fyne.NewSize(max(der-x, 0), altoCentro))
	}
}

func (r *marcoRenderer) colocarPieYFab(t fyne.Size, enMovil, ocultarDockPorLectura, enLecturaMovil, panelAbierto bool, altoEstado, teclado float32) {
	m := r.m
	base := max(t.Height-teclado, 0)
	switch {
	case m.compacto:
		m.dock.Hide()
		m.estado.Hide()
	case enMovil:
		m.estado.Hide()
		if ocultarDockPorLectura || panelAbierto {
			m.dock.Hide()
		} else {
			m.dock.Show()
			m.dock.Move(fyne.NewPos(0, max(base-altoEstado, 0)))
			m.dock.Resize(fyne.NewSize(t.Width, altoEstado))
		}
	default:
		m.dock.Hide()
		m.estado.Show()
		m.estado.Move(fyne.NewPos(0, t.Height-altoEstado))
		m.estado.Resize(fyne.NewSize(t.Width, altoEstado))
	}

	if enLecturaMovil && !panelAbierto {
		lado := ui.LadoBotonFlotante
		margen := ui.MargenBotonFlotante
		m.fabEditar.Show()
		m.fabEditar.Move(fyne.NewPos(max(t.Width-lado-margen, 0), max(base-lado-margen, 0)))
		m.fabEditar.Resize(fyne.NewSize(lado, lado))
	} else {
		m.fabEditar.Hide()
	}
}

func (r *marcoRenderer) colocarPanelesCompactos(t fyne.Size, x, y, alto float32) bool {
	m := r.m
	// En una ventana estrecha los paneles sustituyen al lienzo. Al girar, el
	// mismo documento y sus controles vuelven al reparto de columnas si caben.
	paneles := float32(0)
	for _, p := range []*PanelLateral{m.panel, m.ajustes} {
		if p != nil {
			paneles += AnchoPanel
		}
	}
	compacto := paneles > 0 && (t.Width < ui.CorteMD || (ui.EsTactil() && t.Width-x-paneles < ui.AnchoContenidoMinimo))
	if m.centro != nil {
		if compacto {
			m.centro.Hide()
		} else {
			m.centro.Show()
		}
	}
	for _, p := range []*PanelLateral{m.panel, m.ajustes} {
		if p != nil {
			if compacto && p == m.panel && m.ajustes != nil {
				// No deja controles enfocables detrás del panel visible. Cerrar
				// ajustes devuelve el anterior sin borrar lo que estaba escrito.
				p.Hide()
			} else {
				p.Show()
			}
			if compacto {
				p.Move(fyne.NewPos(x, y))
				p.Resize(fyne.NewSize(max(t.Width-x, 0), alto))
			}
		}
	}
	return compacto
}

func (r *marcoRenderer) Refresh() {
	r.fondo.FillColor = tema.Color("surface", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.fondo.Refresh()
	// Recomponer cambia zonas (el panel, la franja, el centro): se colocan de nuevo, por
	// lo mismo que la banda de la cinta.
	r.Layout(r.m.Size())
	canvas.Refresh(r.m)
}

// ---- los seis estados ----

// PantallaEstado es lo que se pinta cuando el documento no está listo: los cinco
// estados que no son «éxito». «Cargando» y «Error» ocupan el marco entero (el esqueleto
// del cromo y el fallo con «Reintentar» y «Volver»); los demás, el centro.
//
// Los seis van juntos y en un solo sitio a propósito: repartidos por cada pantalla es
// como se acaba con una que solo sabe pintar tres.
func PantallaEstado(c *Contexto) fyne.CanvasObject {
	switch c.Estado {
	case Cargando:
		return NuevoEsqueletoEditor(c)
	case Vacio:
		return ui.NuevoVacio(c.Traducir("list.empty.title"), c.Traducir("list.empty.description"))
	case Error:
		return PantallaFallo(c)
	case SinConexion:
		return ui.NuevoVacio(c.Traducir("list.offline.title"), c.Traducir("list.offline.description"))
	case SinPermiso:
		return ui.NuevoVacio(c.Traducir("forbidden.title"), c.Traducir("forbidden.description"))
	case SinSesion:
		return ui.NuevoVacio(c.Traducir("editor.error.title"), c.Traducir("pdf.error.session"))
	case Listo:
	}
	return ui.NuevoVacio(c.Traducir("list.empty.title"), c.Traducir("list.empty.description"))
}

// cuerpoPanel es el contenido de cada panel del carril.
//
// Buscar, Esquema y Comentarios son los tres del blueprint original; Revisión e IA
// enseñan por ahora su estado vacío con el motivo, que es honesto y útil: un panel que
// se abre y no dice nada parece roto.
//
// ponytail: los cinco paneles que faltan (revisiones, ajustes avanzados, datos
// externos, pasos de consulta y el de IA con su conversación) cuando el cliente de
// `apps/nucleo/api` tenga sus llamadas; hoy no hay de dónde sacar sus datos.
func cuerpoPanel(c *Contexto, p Panel) fyne.CanvasObject {
	if c.Paneles != nil {
		if o := c.Paneles(p); o != nil {
			return o
		}
	}
	if p == PanelActividad && c.Actividad != nil {
		return c.panelDeActividad()
	}
	var o fyne.CanvasObject
	switch p {
	case PanelBuscar:
		o = ui.NuevaEntrada(c.Traducir("find.placeholder"))
	case PanelEsquema:
		o = ui.NuevoVacio(c.Traducir("rail.outline.title"), c.Traducir("outline.empty"))
	case PanelComentarios:
		o = ui.NuevoVacio(c.Traducir("rail.comments.title"), c.Traducir("comments.empty"))
	case PanelRevision, PanelActividad, PanelIA, PanelAccesibilidad, SinPanel:
		o = ui.NuevoVacio(c.Traducir("panel.soon.titulo"), c.Traducir("panel.soon.texto"))
	}
	// `p-3`: el panel ya no rellena por su cuenta, lo hace cada cuerpo.
	return container.New(layout.NewCustomPaddedLayout(MargenPanel, MargenPanel, MargenPanel, MargenPanel), o)
}

// cuerpoAjustes es el panel derecho (§6.6): el del producto si lo da, el panel contextual
// de Calcus/Diapos si el lienzo implementa ProveedorMovil (estilo OnlyOffice Desktop), y
// si no la alineación del párrafo.
func cuerpoAjustes(c *Contexto) fyne.CanvasObject {
	if c.PanelAjustes != nil {
		if o := c.PanelAjustes(); o != nil {
			return o
		}
	}
	if prov, ok := c.Lienzo.(ProveedorMovil); ok {
		if o := prov.PanelContextoMovil(c, func() {}); o != nil {
			s := container.NewVScroll(nil)
			s.Content = container.New(cuerpoHoja{ui.Margen{Izq: MargenPanel, Arr: MargenPanel, Der: MargenPanel, Abj: MargenPanel}, s}, o)
			return s
		}
	}
	f := c.formato()
	return container.New(layout.NewCustomPaddedLayout(MargenPanel, MargenPanel, MargenPanel, MargenPanel), NuevoGrupo(c.Traducir("settings.paragraph.heading"),
		c.boton(iconos.EdAlinearIzq, "align.left", f.Alineacion == Izquierda, false, AlinearIzq),
		c.boton(iconos.EdAlinearCentro, "align.center", f.Alineacion == Centro, false, AlinearCen),
		c.boton(iconos.EdAlinearDer, "align.right", f.Alineacion == Derecha, false, AlinearDer),
		c.boton(iconos.EdJustificar, "align.justify", f.Alineacion == Justificado, false, Justificar),
	))
}
