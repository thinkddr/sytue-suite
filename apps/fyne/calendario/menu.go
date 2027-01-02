// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"image/color"
	"maps"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// claveMenu es todo lo que decide el menú (ver menu): con la misma que en el repintado
// anterior, el menú de antes vale tal cual, con su foco, el ratón encima y sus medidas.
// Las listas van copiadas: se comparan por contenido, no por ser la misma.
type claveMenu struct {
	fija                     claveMenuFija
	calendarios, compartidos []api.Calendar
	visibles                 []bool
	recordatorios            []api.Reminder
	conjuntos                string
	puntos                   map[int][]color.NRGBA
}

type claveMenuFija struct {
	v                                                      tema.Variante
	locale                                                 i18n.Locale
	cursor, hoy                                            time.Time
	zona                                                   *time.Location
	sinConexion, enMovil, vinculados, ajustes, enAjustes   bool
	recursos, recEnCajon, recCargando, recFallo, conImport bool
	vista                                                  Vista
	invitaciones                                           int
	proximo                                                claveProximoEvento
	fechas                                                 [2]int32
}

func (p *Pantalla) claveMenu() claveMenu {
	k := claveMenu{
		fija: claveMenuFija{
			v: tema.De(fyne.CurrentApp().Settings().ThemeVariant()), locale: p.locale(),
			cursor: p.Cursor, hoy: inicioDelDia(p.ahora(), p.zona()), zona: p.zona(),
			sinConexion: p.SinConexion, enMovil: p.enMovil(), vinculados: p.AlServiciosVinculados != nil,
			ajustes: p.AlAbrirAjustes != nil, enAjustes: p.EnAjustes, recursos: p.PuedeGestionarRecursos,
			conImport: p.Importar != nil, proximo: p.claveProximoEvento(), fechas: marcaFechas(),
		},
		calendarios: slices.Clone(p.Calendarios), compartidos: slices.Clone(p.Compartidos),
	}
	for _, cs := range [][]api.Calendar{p.Calendarios, p.Compartidos} {
		for _, c := range cs {
			k.visibles = append(k.visibles, p.visible(c.ID))
		}
	}
	if p.ConConjuntos {
		k.conjuntos = "+" + textoLista(p.Conjuntos)
	}
	k.puntos = p.puntosMini
	if k.fija.enMovil {
		// Lo del bloque de la vista del cajón (seccionVistaMovil).
		k.fija.vista, k.fija.invitaciones = p.Vista, p.Invitaciones
		k.fija.recEnCajon, k.fija.recCargando, k.fija.recFallo = p.recEnCajon, p.recCargando, p.recFallo
		k.recordatorios = slices.Clone(p.Recordatorios)
	}
	return k
}

func (k claveMenu) igual(o claveMenu) bool {
	return k.fija == o.fija && slices.Equal(k.calendarios, o.calendarios) && slices.Equal(k.compartidos, o.compartidos) &&
		k.conjuntos == o.conjuntos && maps.EqualFunc(k.puntos, o.puntos, slices.Equal) &&
		slices.Equal(k.visibles, o.visibles) && slices.Equal(k.recordatorios, o.recordatorios)
}

// menuConservado es el menú del último repintado si nada de lo que lo decide ha cambiado
// (`claveMenu`), y uno nuevo si no. Rehacerlo en cada repintado —el mini-mes son 42
// días con su aro cada uno— era lo que más costaba del mes de escritorio una vez
// conservado el mes. El pie de importar tiene su propio estado y se pone cada vez.
//
// Con el esqueleto de los calendarios no se conserva: su latido se para al repintar.
func (p *Pantalla) menuConservado() fyne.CanvasObject {
	if p.CargandoCalendarios {
		p.menuHecho = nil
		return p.menu()
	}
	k := p.claveMenu()
	if l := p.menuHecho; l != nil && k.igual(p.menuClave) {
		p.grupoCajon = p.grupoMenu
		if pie := p.pieMenu(); pie != l.Pie {
			l.Pie = pie
			l.Refresh()
		}
		return l
	}
	l := p.lateral()
	p.menuHecho, p.menuClave, p.grupoMenu = l, k, p.grupoCajon
	return l
}

// El menú de Sytue Calendar: el mini-mes, «Mis calendarios» y, si los hay, los
// compartidos conmigo. «Crear evento» ya no va arriba: es el «+» flotante de la ventana
// (`capaFlotante`), en todos los anchos (producto, 2026-11-25).
//
// El carril, su ancho y su canalón son `ui.Lateral` —la misma pieza que montan las
// otras cinco apps—; lo de dentro es de Calendar.
func (p *Pantalla) menu() fyne.CanvasObject { return p.lateral() }

// lateral es el menú (ver menu), con su tipo.
func (p *Pantalla) lateral() *ui.Lateral {
	dirMini := 0
	if p.habiaMiniMes {
		dirMini = direccionMes(p.miniMesCursor, p.Cursor, p.zona())
	}
	p.miniMesCursor, p.habiaMiniMes = p.Cursor, true

	mini := NuevoMiniMes(p.locale(), p.Cursor)
	mini.Zona = p.zona()
	mini.Semana = p.Vista == VistaSemana
	mini.SinFinesDeSemana = !p.ajustes().FinesDeSemana
	mini.RotuloAnterior = p.t("nav.prevMonth", nil)
	mini.RotuloSiguiente = p.t("nav.nextMonth", nil)
	mini.AlElegir = func(d time.Time) {
		if p.cajonAbierto && p.AlConmutarCajon != nil {
			p.AlConmutarCajon()
		} else {
			p.cajonAbierto = false
		}
		if p.AlElegirDia != nil {
			p.AlElegirDia(d)
		}
	}
	mini.AlDesplazar = p.AlDesplazarMes
	mini.Puntos = p.puntosMini
	mini.trans = &p.transMini
	p.miniMesActivo = mini
	if dirMini != 0 {
		p.transMini.iniciar(dirMini, DesplazamientoMiniMes, func() {
			if a := p.miniMesActivo; a != nil {
				a.refrescarRejilla()
			}
		})
	}

	bloques := []fyne.CanvasObject{mini}
	if proximo := p.proximoEventoHoy(); proximo != nil {
		bloques = append(bloques, container.New(ui.Margen{Abj: margenProximoEvento}, proximo))
	}
	bloques = append(bloques, p.seccionMisCalendarios())
	for _, g := range p.Cuentas {
		if s := p.seccionCuenta(g); s != nil {
			bloques = append(bloques, s)
		}
	}
	if p.enMovil() {
		bloques = append([]fyne.CanvasObject{p.seccionVistaMovil()}, bloques...)
	}
	if p.AlServiciosVinculados != nil {
		bloques = append(bloques, ui.NuevaFilaLateral(p.t("linkedServices.connected", nil), iconos.Trazo(iconos.Globo, ui.GlifoMenu, "sidebar-fg", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Objeto(), func() { p.cajonAbierto = false; p.AlServiciosVinculados() }))
	}
	if len(p.Compartidos) > 0 {
		bloques = append(bloques, p.seccionCompartidos())
	}
	// Con un solo calendario no hay nada que agrupar.
	if p.ConConjuntos && len(p.Calendarios)+len(p.Compartidos) > 1 {
		bloques = append(bloques, p.seccionConjuntos())
	}
	// «Compartir mi disponibilidad», encima de los ajustes como en la web: es leer la
	// agenda, así que vale también sin red de escritura.
	if p.AlCompartirDisponibilidad != nil {
		bloques = append(bloques, ui.NuevaFilaLateral(p.t("availability.open", nil),
			iconos.Trazo(iconos.Reloj, ui.GlifoMenu, "sidebar-fg", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Objeto(),
			func() { p.cajonAbierto = false; p.AlCompartirDisponibilidad() }))
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if p.AlImportarICS != nil {
		f := ui.NuevaFilaLateral(p.t("import.title", nil), iconos.Trazo(iconos.Subir, ui.GlifoMenu, "sidebar-fg", v).Objeto(),
			func() { p.cajonAbierto = false; p.AlImportarICS() })
		f.Inerte = p.SinConexion || !p.hayDondeEscribir()
		bloques = append(bloques, f)
	}
	if p.AlImprimir != nil {
		bloques = append(bloques, ui.NuevaFilaLateral(p.t("print.action", nil),
			iconos.TrazoDeRuta(rutaImprimir, ui.GlifoMenu, tema.Color("sidebar-fg", v)).Objeto(),
			func() { p.cajonAbierto = false; p.AlImprimir() }))
	}
	// Una sola puerta a la página de ajustes, como en Mail.
	if p.AlAbrirAjustes != nil {
		f := ui.NuevaFilaLateral(p.t("nav.settings", nil), iconos.Trazo(iconos.Ajustes, ui.GlifoMenu, "sidebar-fg", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Objeto(), func() { p.cajonAbierto = false; p.AlAbrirAjustes() })
		// Con la página abierta, la fila se marca como en la web (`active={ajustesOpen}`).
		f.Activa = p.EnAjustes
		bloques = append(bloques, f)
	}
	// El cuerpo NO desplaza por su cuenta: `ui.Lateral` deja esa decisión a quien lo
	// monta, para no traer la barra del tema de Fyne a los seis menús de la suite.
	// Aquí cabe: mini-mes (177,25) y dos secciones cortas dentro de 744 − cabecera.
	cuerpo := ui.EnColumna(0, bloques...)

	l := ui.NuevoLateral(p.t("nav.myCalendars", nil), cuerpo)
	l.Pie = p.pieMenu()
	return l
}

// rutaImprimir es el `PrintGlyph` de CalendarApp.tsx: el juego de la suite no trae impresora.
const rutaImprimir = "M6 9V3h12v6M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2M6 14h12v7H6z"

// hayDondeEscribir dice si hay algún calendario propio, o compartido con permiso.
func (p *Pantalla) hayDondeEscribir() bool {
	return len(p.Calendarios) > 0 || slices.ContainsFunc(p.Compartidos, func(c api.Calendar) bool { return !c.ReadOnly })
}

// pieMenu es `<ImportData>` («Trae tus calendarios»), que solo se pinta si la
// organización tiene un origen conectado. Sin él no hay pie: ni franja ni filete (en la
// web, `empty:hidden` en el pie de Sidebar.tsx).
func (p *Pantalla) pieMenu() fyne.CanvasObject {
	if p.Importar != nil {
		if o := p.Importar.Objeto(ui.AnchoUtilMenu, tema.De(fyne.CurrentApp().Settings().ThemeVariant())); o != nil {
			return o
		}
	}
	return nil
}

// seccionVistaMovil es el primer bloque del cajón en el mes del teléfono: lo que la
// cabecera de la vista tenía y en la barra no cabe. La vista, buscar, recordatorios (una
// rama que despliega el panel en el sitio) e invitaciones con su contador. Es
// `BloqueVistaMovil` de la web.
func (p *Pantalla) seccionVistaMovil() *ui.SeccionLateral {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s := ui.NuevaSeccionLateral(p.t("view.label", nil))
	grupo := NuevoGrupoVista(p.t("view.label", nil), p.rotulosVista(), p.Vista, p.cambiarVista)
	grupo.Rejilla = 2
	// Moverse con las flechas solo cambia la vista: cerrar el cajón a cada una dejaba sin
	// selector a quien recorría las vistas con el teclado. Pulsar una, Intro o el espacio
	// la confirman y cierran el cajón, como cualquier destino del menú.
	grupo.AlConfirmar = func(int) {
		if p.cajonAbierto && p.AlConmutarCajon != nil {
			p.AlConmutarCajon()
		} else {
			p.cajonAbierto = false
		}
	}
	p.grupoCajon = grupo
	buscar := ui.NuevaFilaLateral(p.t("search.events", nil), iconos.Trazo(iconos.Buscar, ui.GlifoMenu, "sidebar-fg", v).Objeto(), func() {
		p.cajonAbierto = false
		if p.AlBuscar != nil {
			p.AlBuscar()
		}
	})
	rec := ui.NuevaFilaLateral(p.t("reminders.title", nil), iconos.Trazo(iconos.Campana, ui.GlifoMenu, "sidebar-fg", v).Objeto(), nil)
	rec.Contador = contar(len(p.Recordatorios))
	inv := ui.NuevaFilaLateral(p.t("header.invitations", nil), iconos.Trazo(iconos.Usuarios, ui.GlifoMenu, "sidebar-fg", v).Objeto(), func() {
		p.cajonAbierto = false
		if p.AlVerInvitaciones != nil {
			p.AlVerInvitaciones()
		}
	})
	inv.Contador = contar(p.Invitaciones)
	// El `px-1 pb-1.5` del selector en el cajón; el grupo llena el ancho que queda.
	s.Filas = append(s.Filas, container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1), Abj: tema.Espacio(1.5)}, grupo), buscar)
	s.Filas = append(s.Filas, ui.RamaDesplegable(rec, p.recEnCajon, func() {
		if p.AlVerRecordatorios != nil {
			p.AlVerRecordatorios(nil)
		}
	}, v, p.recordatoriosEnCajon(v))...)
	s.Filas = append(s.Filas, inv)
	return s
}

// recordatoriosEnCajon es el panel de la campana dentro de la rama: la misma lista, en
// una hoja de superficie con borde (el carril del menú es de color y el cuerpo usa los
// tokens de superficie), sin la cabecera del panel flotante.
func (p *Pantalla) recordatoriosEnCajon(v tema.Variante) fyne.CanvasObject {
	saltar, descartar := p.saltarRec, p.descartRec
	if saltar == nil {
		saltar = func(api.Reminder) {}
	}
	if descartar == nil {
		descartar = func(api.Reminder) {}
	}
	// `bg-surface border-border overflow-hidden rounded-md border`: la lista va dentro del
	// borde. Apilada con la caja a tamaño completo, el relleno tapaba el borde entero.
	caja := ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioMD)
	lista := p.listaRecordatorios(p.recCargando, p.recFallo, saltar, descartar)
	return ui.DentroDeCaja(caja, ui.MargenXY(tema.Borde, tema.Borde), lista)
}

// seccionMisCalendarios es el bloque «MIS CALENDARIOS» con sus acciones de cabecero.
func (p *Pantalla) seccionMisCalendarios() *ui.SeccionLateral {
	s := ui.NuevaSeccionLateral(p.t("nav.myCalendars", nil))
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Los tres botones del cabecero son `SidebarAction`, la misma pieza que montan
	// Mail y Notepads; antes en la web eran tres `<button>` a mano con estas clases.
	if p.PuedeGestionarRecursos && !p.SinConexion {
		edificio := iconos.Trazo(iconos.Edificio, 16, "sidebar-fg-muted", v)
		s.Acciones = append(s.Acciones,
			ui.NuevaAccionLateralCon(p.t("resources.manage", nil), edificio, p.AlGestionarRecursos))
	}
	globo := iconos.Trazo(iconos.Globo, 16, "sidebar-fg-muted", v)
	suscribir := ui.NuevaAccionLateralCon(p.t("subscribe.byUrl", nil), globo, p.AlSuscribirse)
	suscribir.Inerte = p.SinConexion
	mas := iconos.Trazo(iconos.Mas, 16, "sidebar-fg-muted", v)
	crear := ui.NuevaAccionLateralCon(p.t("cal.create", nil), mas, p.AlCrearCalendario)
	crear.Inerte = p.SinConexion
	s.Acciones = append(s.Acciones, suscribir, crear)

	if p.CargandoCalendarios {
		// El esqueleto del menú va TEÑIDO para el cromo oscuro: `bg-subtle` ahí sería
		// un destello claro sobre negro, que es lo que dice el comentario de la web.
		// Dos filas de 36 separadas por el `gap-0.5` de la sección: `ui.FilasEsqueleto`
		// con esa receta, un solo latido y un solo «Cargando».
		s.Filas = []fyne.CanvasObject{
			conLatido(p, ui.NuevasFilasEsqueleto(2, ui.SinDelantero, 1).ConReceta(ui.RecetaEsqueleto{
				Alto: 36, Hueco: tema.Espacio(0.5), Rayas: []ui.RayaEsqueleto{{Alto: 36}},
			}).SobreCromo()),
		}
		return s
	}
	if len(p.Calendarios) == 0 {
		s.Filas = []fyne.CanvasObject{
			ui.Texto(p.t("nav.noCalendars", nil), tema.TextoSM, ui.Normal, tema.Color("sidebar-fg-muted", v)),
		}
		return s
	}
	deCuenta := p.deCuenta()
	for _, c := range p.Calendarios {
		if deCuenta[c.ID] {
			continue
		}
		s.Filas = append(s.Filas, p.filaDe(c, false))
	}
	return s
}

// GrupoCuenta son los calendarios de una cuenta externa (CalDAV, Google, Microsoft):
// los de este equipo que la sincronización mantiene al día con ella.
type GrupoCuenta struct {
	// Rotulo es el nombre de la cuenta («iCloud», «ana@example.org»).
	Rotulo string
	// Calendarios son los ids de sus calendarios.
	Calendarios []string
	// Aviso, si no está vacío, va bajo el nombre («Hay que volver a entrar»).
	Aviso string
	// RotuloSincronizar y AlSincronizar son «Sincronizar ahora»; nil, no sale.
	RotuloSincronizar string
	AlSincronizar     func()
	// CrearCalendario, si no es nil, crea un calendario en la cuenta (MKCALENDAR en
	// CalDAV): la sección lleva «Crear calendario», que abre el mismo formulario que el
	// de «Mis calendarios». nil, no sale.
	CrearCalendario func(ctx context.Context, nombre, color string) error
}

// deCuenta son los ids de los calendarios que tienen cuenta: no salen en «Mis
// calendarios», sino en la sección de su cuenta.
func (p *Pantalla) deCuenta() map[string]bool {
	m := map[string]bool{}
	for _, g := range p.Cuentas {
		for _, id := range g.Calendarios {
			m[id] = true
		}
	}
	return m
}

// seccionCuenta es la sección de una cuenta: sus calendarios, en el orden de la lista,
// con «Solo lectura» en los que la cuenta no deja escribir. Sin calendarios aún (la
// primera sincronización no terminó) sale igual, con su acción, para que se vea la
// cuenta.
func (p *Pantalla) seccionCuenta(g GrupoCuenta) *ui.SeccionLateral {
	if p.CargandoCalendarios {
		return nil
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s := ui.NuevaSeccionLateral(g.Rotulo)
	if g.AlSincronizar != nil {
		a := ui.NuevaAccionLateralCon(g.RotuloSincronizar, iconos.Trazo(iconos.Rotar, 16, "sidebar-fg-muted", v), g.AlSincronizar)
		a.Inerte = p.SinConexion
		s.Acciones = append(s.Acciones, a)
	}
	if g.CrearCalendario != nil && p.alCrearEnCuenta != nil {
		grupo := g
		a := ui.NuevaAccionLateralCon(p.t("cal.create", nil), iconos.Trazo(iconos.Mas, 16, "sidebar-fg-muted", v), func() { p.alCrearEnCuenta(grupo) })
		a.Inerte = p.SinConexion
		s.Acciones = append(s.Acciones, a)
	}
	if g.Aviso != "" {
		s.Filas = append(s.Filas, ui.Texto(g.Aviso, tema.TextoSM, ui.Normal, tema.Color("sidebar-fg-muted", v)))
	}
	ids := map[string]bool{}
	for _, id := range g.Calendarios {
		ids[id] = true
	}
	for _, c := range p.Calendarios {
		if !ids[c.ID] {
			continue
		}
		f := p.filaDe(c, false)
		if c.ReadOnly {
			// No es una suscripción por URL: es un calendario de la cuenta que solo
			// deja ver. La insignia lo dice en texto, como en «Compartidos conmigo».
			f.Suscrito = false
			f.Permiso = p.t("nav.permReaderTitle", nil)
		}
		s.Filas = append(s.Filas, f)
	}
	return s
}

// seccionCompartidos es «COMPARTIDOS CONMIGO»: mismo camino CalDAV que los propios,
// con la insignia de permiso en TEXTO y sin kebab.
func (p *Pantalla) seccionCompartidos() *ui.SeccionLateral {
	s := ui.NuevaSeccionLateral(p.t("cal.sharedWithMe", nil))
	for _, c := range p.Compartidos {
		s.Filas = append(s.Filas, p.filaDe(c, true))
	}
	return s
}

// filaDe compone la fila de un calendario.
func (p *Pantalla) filaDe(c api.Calendar, compartido bool) *FilaCalendario {
	f := NuevaFilaCalendario(c.Title(), colorDe(c.Color), p.visible(c.ID))
	f.Suscrito = c.ReadOnly && !compartido
	f.RotuloVer = p.t("nav.showCalendar", i18n.Vars{"name": c.Title()})
	id := c.ID
	f.AlConmutar = func() {
		if p.AlConmutarCalendario != nil {
			p.AlConmutarCalendario(id)
		}
	}
	if compartido {
		f.Titulo = p.tituloDeFila(c)
		// El permiso viene del servicio («reader» o «writer») y la web lo pinta con dos
		// claves y dos tonos distintos.
		if c.Permission == api.PermisoEditar {
			f.Permiso, f.PermisoEditar = p.t("nav.permWriter", nil), true
		} else {
			f.Permiso = p.t("nav.permReader", nil)
		}
		return f
	}
	if !p.SinConexion {
		f.RotuloOpciones = p.t("nav.calendarOptions", i18n.Vars{"name": c.Title()})
		f.AlAbrirMenu = func(disparador fyne.CanvasObject) {
			if p.AlMenuCalendario != nil {
				p.AlMenuCalendario(c, disparador)
			}
		}
	}
	return f
}
