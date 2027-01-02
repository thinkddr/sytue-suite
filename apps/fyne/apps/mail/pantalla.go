// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Pantalla es Sytue Mail entero: el menú, la bandeja y el lector dentro del armazón
// de la suite.
//
// Es un ESTADO, no una vista: la app lo cambia y llama a Refrescar. Todo lo que hay
// aquí son datos y punteros a funciones; el armazón y las tres columnas son widgets
// que ya saben pintarse.
//
// La TOPBAR no está, y no es un olvido: es una de las dos exclusiones de paridad
// escritas en `docs/CONVENTIONS.md` §13.6 —existe solo en la web y en nativo la
// sustituye el cromo de la ventana—. Por eso el armazón empieza en y = 0 y no en 56.
type Pantalla struct {
	T      *i18n.Translator
	Locale i18n.Locale
	// AvisosSinReloj: los avisos no se van solos (ver Notificar). Solo pruebas.
	AvisosSinReloj bool

	Menu    *Menu
	Bandeja *Bandeja
	Lector  *Lector
	// Franja es la de solo lectura del buzón compartido abierto, o nil.
	Franja fyne.CanvasObject
	// Ajustes es la página de ajustes, abierta en lugar de la lista y el lector, o
	// nil (`MailSettings.tsx`).
	Ajustes *PaginaAjustes
	// Acciones son las del triaje, compartidas por la lista y el lector: las dos
	// columnas ofrecen lo mismo sobre la misma conversación.
	Acciones *Acciones
	// Avisos es el `ToastProvider`: HERMANO del armazón, no capa (ver `ui.PilaAvisos`).
	Avisos *ui.PilaAvisos
	// Movil es la barra de AppShell por debajo de 768: cabecera circular estilo modernized
	// con botón de menú (o volver en el lector) y el título de la carpeta activa.
	Movil              *ui.BarraMovil
	AlVolver           func()
	AlCambiarModoMovil func(movil bool)

	armazon          *ui.Armazon
	raiz             *fyne.Container
	bandeja          fyne.CanvasObject
	capaFlotante     *fyne.Container
	pildoraNoLeidos  *pildoraNoLeidos
	btnBuscarMovil   *botonFlotanteCircular
	btnRedactarMovil *botonFlotanteCircular
	// minimizado es la pestaña del redactor a un lado, vacía si no lo hay.
	minimizado     *fyne.Container
	accionLeerTodo *ui.BotonIcono
	accionVaciar   *ui.BotonIcono
}

// NuevaPantalla monta las tres columnas con su traductor.
func NuevaPantalla(t *i18n.Translator, l i18n.Locale) *Pantalla {
	p := &Pantalla{
		T:        t,
		Locale:   l,
		Menu:     &Menu{T: t, Locale: l},
		Bandeja:  NuevaBandeja(t, l),
		Lector:   NuevoLector(t, l),
		Acciones: &Acciones{},
		Avisos:   ui.NuevaPilaAvisos(),
	}
	p.Bandeja.Acciones, p.Lector.Acciones = p.Acciones, p.Acciones
	p.Bandeja.Refresco.Arriba = func() bool {
		return p.Bandeja.Estado != Listo || p.Bandeja.r == nil || p.Bandeja.r.lista.GetScrollOffset() <= 0.5
	}
	p.bandeja = ui.RefrescarAlTirar(p.Bandeja, &p.Bandeja.Refresco)
	p.armazon = ui.NuevoArmazon(p.Lector)
	p.armazon.Panel = p.bandeja
	p.armazon.ClavePreferenciaPanel = "sytue.mail.panel-width"
	p.armazon.Menu = p.Menu.Construir()
	p.Movil = ui.NuevaBarraMovil()
	p.Movil.EstiloCircular = true
	p.Movil.TituloEnLista = true
	p.Movil.RotuloAbrir, p.Movil.RotuloCerrar, p.Movil.RotuloVolver =
		t.T("ui.openNav", nil), t.T("ui.closeNav", nil), t.T("ui.backToList", nil)
	p.Movil.AlMenu = func() { p.ponerCajon(!p.armazon.CajonAbierto) }
	p.Movil.AlVolver = func() {
		if p.AlVolver != nil {
			p.AlVolver()
		}
	}
	p.accionLeerTodo = ui.NuevoBotonBarraMovil(iconos.Ninguno, t.T("list.markAllRead", nil), func() {
		if p.Bandeja.AlLeerTodo != nil {
			p.Bandeja.AlLeerTodo()
		}
	})
	p.accionLeerTodo.Glifo = Glifo(LeidoD, iconos.TallaMD, "primary-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	p.accionVaciar = ui.NuevoBotonBarraMovil(iconos.Papelera, t.T("purge.emptyFolder", nil), func() {
		if p.Bandeja.AlVaciar != nil {
			p.Bandeja.AlVaciar()
		}
	})
	p.accionVaciar.Trazo, p.accionVaciar.TrazoEncima = "danger-text", "danger-text"
	p.armazon.BarraMovil = p.Movil
	p.armazon.AlCajon = func(abierto bool) {
		p.Movil.CajonAbierto = abierto
		p.Movil.Refresh()
		if p.capaFlotante != nil {
			p.capaFlotante.Refresh()
		}
	}
	// En escritorio (≥768) «Redactar» es el «+» flotante; en móvil (<768) vive en la
	// barra inferior flotante estilo modernized junto a «No leídos» y la lupa.
	fab := ui.NuevoBotonFlotante(t.T("nav.compose", nil), func() {
		if p.Menu.AlRedactar != nil {
			p.Menu.AlRedactar()
		}
	})
	p.pildoraNoLeidos = nuevaPildoraNoLeidos(t.T("filter.unread", nil), func() {
		siguiente := FiltroNoLeidas
		if p.Bandeja.Filtro == FiltroNoLeidas {
			siguiente = FiltroTodas
		}
		if p.Bandeja.AlFiltrar != nil {
			p.Bandeja.AlFiltrar(siguiente)
			p.sincronizarDockMovil()
			return
		}
		p.Bandeja.Filtro = siguiente
		p.sincronizarDockMovil()
		p.Bandeja.Refresh()
	})
	p.btnBuscarMovil = nuevoBotonFlotanteIcono(t.T("list.openSearch", nil), iconos.Buscar, func() {
		p.Bandeja.AbrirBusquedaMovil()
		p.Movil.Acciones = p.accionesMovil()
		p.Movil.Refresh()
		p.capaFlotante.Refresh()
	})
	p.btnRedactarMovil = nuevoBotonFlotanteGlifo(t.T("nav.compose", nil), RedactarD, func() {
		if p.Menu.AlRedactar != nil {
			p.Menu.AlRedactar()
		}
	})
	p.Bandeja.AlCerrarBusquedaMovil = func() {
		p.Movil.Acciones = p.accionesMovil()
		p.Movil.Refresh()
		if p.capaFlotante != nil {
			p.capaFlotante.Refresh()
		}
	}
	ui.DejarSubirTeclas(p.Movil, fab, p.pildoraNoLeidos, p.btnBuscarMovil, p.btnRedactarMovil)
	p.minimizado = container.NewWithoutLayout()
	p.capaFlotante = container.New(
		&capaFlotanteMail{
			p:        p,
			fab:      fab,
			pildora:  p.pildoraNoLeidos,
			buscar:   p.btnBuscarMovil,
			redactar: p.btnRedactarMovil,
		},
		fab, p.pildoraNoLeidos, p.btnBuscarMovil, p.btnRedactarMovil, p.minimizado,
	)
	p.armazon.AlMedir = func(ancho float32) {
		movil := ancho > 0 && ancho < ui.Estrecho
		if p.Bandeja.ModoMovil != movil {
			p.Bandeja.ModoMovil = movil
			if p.AlCambiarModoMovil != nil {
				p.AlCambiarModoMovil(movil)
			} else {
				p.Bandeja.Refresh()
			}
		}
		p.capaFlotante.Refresh()
	}
	p.raiz = container.NewStack(p.armazon, p.capaFlotante, p.Avisos)
	return p
}

func (p *Pantalla) ocultarBarraInferiorMovil() bool {
	return p.armazon.DetalleAbierto ||
		p.armazon.CajonAbierto ||
		p.Ajustes != nil ||
		p.Bandeja.BusquedaMovilAbierta ||
		p.Bandeja.Buscando ||
		p.Bandeja.seleccionActiva()
}

func (p *Pantalla) sincronizarDockMovil() {
	if p.pildoraNoLeidos == nil {
		return
	}
	n := p.Bandeja.noLeidosMovil()
	p.pildoraNoLeidos.NoLeidos, p.pildoraNoLeidos.Cuantos = n, p.T.T("list.unreadCount", i18n.Vars{"count": n})
	p.pildoraNoLeidos.Activo = p.Bandeja.Filtro == FiltroNoLeidas
	p.pildoraNoLeidos.Refresh()
	p.btnBuscarMovil.Refresh()
	p.btnRedactarMovil.Refresh()
}

// ponerCajon abre o cierra el menú en ventana estrecha.
func (p *Pantalla) ponerCajon(abierto bool) {
	p.Movil.CajonAbierto = abierto
	if abierto {
		p.armazon.AbrirCajon()
	} else {
		p.armazon.CerrarCajon()
	}
	p.Movil.Refresh()
	if p.capaFlotante != nil {
		p.capaFlotante.Refresh()
	}
}

// CerrarCajon es lo que hace AppShell con lo que se activa DENTRO del cajón: cerrarlo.
// En el teléfono el cajón tapa la pantalla, y elegir una carpeta la cargaba detrás de
// un menú que seguía ahí.
func (p *Pantalla) CerrarCajon() {
	if p.armazon.CajonAbierto {
		p.ponerCajon(false)
	}
}

// Objeto es lo que se le da a la ventana.
func (p *Pantalla) Objeto() fyne.CanvasObject { return p.raiz }

// Lienzo es donde se abren los diálogos y los menús: el de la ventana que la muestra.
func (p *Pantalla) Lienzo() fyne.Canvas {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.armazon); c != nil {
		return c
	}
	if p.raiz != nil {
		if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
			return c
		}
	}
	for _, win := range fyne.CurrentApp().Driver().AllWindows() {
		if win != nil && win.Canvas() != nil {
			return win.Canvas()
		}
	}
	return nil
}

// Avisar pone un aviso en la esquina, ya traducido. Los de peligro se quedan hasta que
// alguien los cierra: un error que se va solo puede no leerse nunca.
func (p *Pantalla) Avisar(tono ui.TonoAviso, titulo, descripcion string) {
	a := ui.NuevoAviso(tono, titulo, descripcion)
	a.RotuloCerrar = p.T.T("ui.dismissNotification", nil)
	p.Notificar(a)
}

// Notificar pone un aviso ya montado (el de «Deshacer», con su acción).
//
// Con AvisosSinReloj el aviso no se va solo: es para las pruebas, donde el driver de
// Fyne ejecuta el `fyne.Do` del reloj EN la rutina del reloj, y con `-race` un test
// dura más que los 5 s de un aviso de éxito —su `Refresh` medía texto a la vez que el
// test, sobre el mismo búfer de HarfBuzz—.
func (p *Pantalla) Notificar(a *ui.Aviso) {
	if p.AvisosSinReloj {
		a.Duracion = -1
	}
	p.Avisos.Notificar(a)
}

// accionesMovil son los botones de la barra superior en el teléfono (`mobileBarActions` de
// MailApp.tsx): «Marcar todo como leído» y «Vaciar carpeta», fuera de Ajustes, del lector
// y de la búsqueda.
func (p *Pantalla) accionesMovil() []fyne.CanvasObject {
	if p.Ajustes != nil || p.armazon.DetalleAbierto || p.Bandeja.Buscando || p.Bandeja.BusquedaMovilAbierta {
		return nil
	}
	var out []fyne.CanvasObject
	if p.Bandeja.ConLeerTodo && p.Bandeja.AlLeerTodo != nil {
		out = append(out, p.accionLeerTodo)
	}
	if p.Bandeja.ConVaciar && p.Bandeja.AlVaciar != nil {
		out = append(out, p.accionVaciar)
	}
	return out
}

// DetalleAbierto es el turno de lista y detalle en ventana estrecha: con un hilo
// abierto se ve el lector, y sin él la lista. Sin esto, en un teléfono el correo que
// pulsas no aparece por ninguna parte.
func (p *Pantalla) DetalleAbierto(si bool) {
	p.armazon.DetalleAbierto = si
	p.Movil.EnDetalle = si
	p.Movil.Titulo = p.Bandeja.encabezado()
	p.Movil.Acciones = p.accionesMovil()
	p.armazon.Refresh()
	p.Movil.Refresh()
	if p.capaFlotante != nil {
		p.capaFlotante.Refresh()
	}
}

// esMovil dice si el armazón está por debajo del corte móvil; sin medir todavía, conserva
// lo que ya tuviera la bandeja (pruebas sin ventana).
func (p *Pantalla) esMovil() bool {
	if w := p.armazon.Size().Width; w > 0 {
		return w < ui.Estrecho
	}
	return p.Bandeja.ModoMovil
}

// Refrescar vuelve a montar el menú —que se construye a partir de datos— y repinta
// las tres columnas.
func (p *Pantalla) Refrescar() {
	p.Menu.CargandoLista = p.Bandeja.Estado == Cargando
	p.Bandeja.ModoMovil = p.esMovil()
	if p.Menu.EnAjustes && p.Ajustes == nil {
		// Vuelta de la página: la barra móvil recupera el nombre de la vista.
		p.Movil.EnDetalle = p.armazon.DetalleAbierto
	}
	p.Menu.EnAjustes = p.Ajustes != nil
	// El menú se rehace con cada dato: el de antes, y el panel o la página que se
	// descuelguen, se sueltan en cuanto lo nuevo está colocado (ui.SoltarArboles).
	viejos := []fyne.CanvasObject{p.armazon.Menu, p.armazon.Panel, p.armazon.Contenido}
	switch {
	case p.Ajustes != nil:
		// Sin lista: la página se lleva todo el ancho, también en el teléfono (sin
		// panel, el armazón enseña el contenido y no el turno lista/lector).
		p.armazon.Panel = nil
		p.armazon.Contenido = p.Ajustes.Objeto(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		p.Movil.EnDetalle, p.Movil.Titulo = false, p.T.T("settings.title", nil)
		p.Movil.Acciones = nil
	case p.Franja != nil:
		// La franja del buzón compartido va sobre la lista, como en `MessageList.tsx`.
		p.armazon.Panel = container.New(ui.Pila{Elastico: 1}, p.Franja, p.bandeja)
		p.armazon.Contenido = p.Lector
		p.Movil.Titulo = p.Bandeja.encabezado()
		p.Movil.Acciones = p.accionesMovil()
	default:
		p.armazon.Panel = p.bandeja
		p.armazon.Contenido = p.Lector
		p.Movil.Titulo = p.Bandeja.encabezado()
		p.Movil.Acciones = p.accionesMovil()
	}
	p.Movil.Refresh()
	p.armazon.Menu = p.Menu.Construir()
	p.armazon.Refresh()
	p.Bandeja.Refresh()
	p.Lector.Refresh()
	p.sincronizarDockMovil()
	if p.capaFlotante != nil {
		p.capaFlotante.Refresh()
	}
	// La bandeja, el lector y la franja se reutilizan aunque ahora no se vean (en la
	// página de ajustes, o sin buzón compartido).
	soltarArboles(viejos, p.armazon, p.bandeja, p.Lector, p.Franja)
}

// soltarArboles es `ui.SoltarArboles`; el guardián de la memoria retenida lo cambia para
// medir sin él.
var soltarArboles = ui.SoltarArboles

// Elegir abre una conversación: la marca en la lista y la pinta en el lector. Es la
// única costura entre las dos columnas, y por eso está aquí y no dentro de ninguna.
func (p *Pantalla) Elegir(c Conversacion) {
	p.Bandeja.AbiertaID = c.HiloID
	p.Lector.Conversacion = c
	p.Lector.Estado = Listo
	p.DetalleAbierto(true)
	p.Bandeja.Refresh()
	p.Lector.Refresh()
}

// Reloj fija el reloj con el que se escriben las fechas relativas, en la lista y en
// el lector a la vez. El guardián lo congela para no depender de la hora.
func (p *Pantalla) Reloj(f func() time.Time) {
	p.Bandeja.Ahora, p.Lector.Ahora = f, f
}

// topeTituloNoLeidos es el `TOPE_NO_LEIDOS` de `tituloConNoLeidos.ts`: más de 99 sale «99+».
const topeTituloNoLeidos = 99

// TituloConNoLeidos pone el total de no leídos delante del título de la ventana
// (`(7) Sytue Mail`, `(99+) Sytue Mail`), o el título base si no hay ninguno.
func TituloConNoLeidos(base string, total int) string {
	if base == "" || total <= 0 {
		return base
	}
	if total > topeTituloNoLeidos {
		return "(99+) " + base
	}
	return "(" + numero(total) + ") " + base
}
