// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package contactos es la interfaz de Sytue Contacts en Fyne.
//
// paridad-web: apps/frontend/apps/contacts/src/pages/index.astro
//
// Contacts tiene UNA sola página en la web y es una SPA: la interfaz vive en los
// componentes (`ContactsApp.tsx`, `ContactDetail.tsx` y sus ocho modales), no en el
// `.astro`. Aquí pasa lo mismo: esta pantalla es el armazón de tres columnas y lo
// demás cuelga de ella.
//
// # De dónde salen los números
//
// De `test/e2e/medidas-web.mjs contacts` contra producción (corporate.sytue.eu,
// 1280×800, rem 14) y de las clases de `apps/frontend/apps/contacts/src/**`.
//
//	menú lateral   260, con 231 útiles                       medido
//	panel de lista 280, y 279 dentro (el `border-r` se come 1) medido
//	ficha          740, lo que sobra                          medido
//	fila           49 × 279 (19,25 + 15,75 + 2 × py-2)        medido
//	fila del menú  33,25, separadas 1,75                      medido
//
// El armazón de esos tres anchos es `ui.Armazon`, la misma pieza que monta Mail: los
// 260/280/740 están medidos allí y no se vuelven a declarar aquí.
package contactos

import (
	"context"
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Estado son los seis estados de pantalla del encargo.
type Estado = ui.Estado

// AccionLote es lo que hace un botón de la barra de lote.
type AccionLote uint8

// Las cinco de `BatchBar`.
const (
	LoteDestacar AccionLote = iota
	LoteQuitarDestacado
	LoteAnadirEtiqueta
	LoteQuitarEtiqueta
	LoteAPapelera
)

// Pantalla es Sytue Contacts entero: menú, lista y ficha.
//
// No habla con la red: recibe los datos ya cargados y avisa por callbacks, que es lo
// que permite pintarla en un test sin servidor y sin CGO.
type Pantalla struct {
	T *i18n.Translator

	// Libretas son las del usuario y Activa la que se está viendo.
	Libretas []api.AddressBook
	Activa   *api.AddressBook
	// Cuentas agrupa las libretas sincronizadas con cuentas externas (Sytue Office,
	// K-06): cada cuenta sale en su sección, debajo de «Libretas», con «Sincronizar
	// ahora». nil, como siempre.
	Cuentas []GrupoCuenta
	// Etiquetas son los grupos de la libreta activa; EtiquetaActiva filtra por una.
	Etiquetas      []api.ContactGroup
	EtiquetaActiva string
	// Contactos son los de la libreta activa, YA filtrados por búsqueda y etiqueta.
	Contactos []api.Contact
	// Total es cuántos hay sin filtrar, para el «X de Y» del recuento.
	Total int
	// Libreta son los de la libreta activa SIN filtrar: de ahí salen los compañeros de la
	// ficha, las personas relacionadas con ficha propia y el «ya existe» del formulario.
	Libreta []api.Contact
	// Recientes son las últimas fichas abiertas que siguen en la libreta: la sección
	// «Vistos recientemente» del menú.
	Recientes []api.Contact
	// Seleccionado es el de la ficha de la derecha. nil: el estado vacío de la ficha.
	Seleccionado *api.Contact
	// Foto es la del contacto de la ficha, si la tiene y ha llegado.
	Foto image.Image
	// FotoDe es la foto de un contacto de la LISTA, o nil mientras no llega: la `<img>`
	// del avatar de cada fila en la web, que el navegador solo pide al verse la fila.
	FotoDe func(api.Contact) image.Image
	// Marcados son los id de los contactos con la casilla puesta, y Lote esos mismos
	// contactos de la libreta entera (el filtro puede esconder alguno).
	Marcados map[string]bool
	Lote     []api.Contact
	// Seleccionando es el modo de selección del teléfono (`< 768`): enseña las casillas
	// aunque todavía no haya ningún contacto marcado y ofrece «Cancelar».
	Seleccionando bool
	// Destacados son los UID ya limpios (`api.CleanUID`) de los favoritos.
	Destacados map[string]bool
	// Busqueda es lo escrito en el buscador de la lista.
	Busqueda string
	// SoloDestacados es el filtro de la vista «Destacados».
	SoloDestacados bool
	// CumpleanosPronto es el contador de la fila «Cumpleaños». 0: sin contador.
	CumpleanosPronto int

	// Estado son los seis del encargo, aplicados a la LISTA (que es lo que carga).
	Estado   Estado
	Refresco ui.RefrescoLista
	// CargandoLibretas y ErrorLibretas son los de la sección «Libretas» del menú, que
	// carga por su cuenta; CargandoEtiquetas y ErrorEtiquetas, los de «Etiquetas».
	CargandoLibretas, ErrorLibretas   bool
	CargandoEtiquetas, ErrorEtiquetas bool
	// SinConexion apaga las escrituras.
	SinConexion bool
	// DetalleAbierto es para ventana estrecha: en <768 la lista y la ficha se turnan.
	DetalleAbierto bool
	// CajonAbierto es el menú sacado como cajón en ventana estrecha.
	CajonAbierto bool
	// Ventana es el ancho de la VENTANA en px de CSS, que es lo que miden `sm:` y `lg:`.
	// Con 0 se asume el escritorio ancho.
	Ventana float32

	AlCrearContacto func()
	// AlVolver cierra la ficha en el teléfono y vuelve a la lista (`onBack`).
	AlVolver func()
	// AlRepintar vuelve a pintar la pantalla: lo pide quien cambia algo que no pasa
	// por otro callback, como cerrar el cajón antes de abrir un diálogo.
	AlRepintar       func()
	AlElegirContacto func(api.Contact)
	AlBuscar         func(string)
	AlElegirLibreta  func(api.AddressBook)
	AlCrearLibreta   func()
	// alCrearEnCuenta abre el diálogo de una libreta nueva en la cuenta de un
	// GrupoCuenta con CrearLibreta; lo pone la App.
	alCrearEnCuenta  func(GrupoCuenta)
	AlElegirEtiqueta func(id string)
	AlCrearEtiqueta  func()
	AlVerDestacados  func()
	AlVerCumpleanos  func()
	// AlCopiarCorreos y AlCopiarTelefonos son «Copiar los correos» y «Copiar los
	// teléfonos» de la barra de selección; nil, no salen.
	AlCopiarCorreos, AlCopiarTelefonos func([]api.Contact)
	// PorApellido ordena y agrupa la libreta por el apellido (orden.go); AlCambiarOrden
	// lo alterna. Nil: el menú no lo ofrece.
	PorApellido    bool
	AlCambiarOrden func()
	// PorOrganizacion agrupa la lista por empresa, también con un filtro puesto: ahí la
	// cabecera no sitúa, dice de qué empresa es cada uno, que es lo que se ha pedido ver.
	PorOrganizacion       bool
	AlAgruparOrganizacion func()
	AlVerPapelera         func()
	AlEditar              func(api.Contact)
	// AlEnviarCorreo abre Sytue Mail con ese destinatario.
	AlEnviarCorreo func(correo string)
	// Lo del menú «⋯» de la ficha: crear una reunión en Sytue Calendar, exportar la
	// vCard y combinar con otro contacto.
	AlReunion func(c api.Contact, correo string)
	// AlCompartir es «Compartir por correo»: el redactor de Mail con la ficha escrita.
	AlCompartir func(c api.Contact)
	AlExportar  func(api.Contact)
	AlCombinar  func(api.Contact)
	// AlDuplicar abre el formulario de uno nuevo con los datos de este, y AlCopiarEnlace
	// copia la dirección que abre esta ficha; nil (sin web a la que apuntar), no sale.
	AlDuplicar, AlCopiarEnlace func(api.Contact)
	// AlNota guarda la nota del contacto sin pasar por el editor; nil, no se ofrece.
	AlNota func(c api.Contact, nota string, listo func(error))
	// AlVerOrganizacion enseña en la lista a todos los de una organización.
	AlVerOrganizacion func(organizacion string)
	// AlAbrirInteraccion abre un correo o un evento de «Interacciones recientes».
	AlAbrirInteraccion func(api.HubHit)
	// AlCrearEtiquetaPara es «Crear etiqueta…» desde una ficha o la selección: la crea y
	// se la pone.
	AlCrearEtiquetaPara func([]api.Contact)
	// AlCopiar deja un valor de la ficha en el portapapeles y avisa con la clave de lo
	// copiado (`detail.emailCopied`, `detail.phoneCopied`, `detail.addressCopied`): el
	// «Copiar el correo» del menú «⋯» y el botón de copiar de cada valor.
	AlCopiar func(valor, aviso string)
	// AlAbrirEnlace abre un `mailto:` o un `tel:` con el sistema.
	AlAbrirEnlace func(destino string)
	// AlEtiquetar pone o quita una etiqueta a un contacto.
	AlEtiquetar  func(g api.ContactGroup, c api.Contact)
	AlDestacar   func(api.Contact)
	AlMarcar     func(id string)
	AlMarcarTodo func()
	// AlSeleccionar entra en el modo de selección del teléfono desde el menú «⋯».
	AlSeleccionar   func()
	AlReintentar    func()
	AlLimpiarFiltro func()
	// AlReintentarLibretas y AlReintentarEtiquetas son los «Reintentar» del menú.
	AlReintentarLibretas  func()
	AlReintentarEtiquetas func()
	// Lo de la cabecera de la lista: las acciones de la etiqueta activa y de la
	// libreta, «Revisar duplicados» y el menú de importar y exportar.
	AlRenombrarEtiqueta, AlBorrarEtiqueta func()
	AlRenombrarLibreta, AlBorrarLibreta   func()
	AlRevisarDuplicados                   func()
	AlImportarVcard, AlImportarCSV        func()
	AlExportarVcard, AlExportarCSV        func()
	// La foto de la ficha (AvatarPicker): un color predefinido, subir una o quitarla.
	AlFotoColor  func(c api.Contact, token string)
	AlSubirFoto  func(c api.Contact)
	AlQuitarFoto func(c api.Contact)
	// AlLote es una acción de la barra de lote sobre los marcados; `g`, la etiqueta de
	// «Añadir a» y «Quitar de». AlSoltarMarcados vacía la selección (el aspa).
	AlLote           func(que AccionLote, sel []api.Contact, g *api.ContactGroup)
	AlSoltarMarcados func()
	// «Enviar correo a todos» y «Exportar (.vcf)», de la barra de lote sobre los
	// marcados y del menú de la etiqueta activa sobre los que la llevan.
	AlCorreoATodos                       func(sel []api.Contact)
	AlExportarSeleccion                  func(sel []api.Contact)
	AlCorreoEtiqueta, AlExportarEtiqueta func()
	// «Crear una reunión con todos», de los marcados y de la etiqueta activa.
	AlReunionATodos   func(sel []api.Contact)
	AlReunionEtiqueta func()
	// MiembrosEtiqueta cuenta los contactos cargados que llevan la etiqueta activa: con
	// cero, el correo y el .vcf de su menú van apagados.
	MiembrosEtiqueta func() int
	// LoteOcupado apaga los botones de la barra mientras su petición va.
	LoteOcupado bool
	// EtiquetaOcupada es el `busyId` de `GroupChips`: el ID de la etiqueta que se está
	// poniendo o quitando. Mientras va, las aspas y el «Añadir» de la ficha se apagan: un
	// segundo toque partiría de unos miembros que el servidor aún no ha confirmado.
	EtiquetaOcupada string
	// Duplicados son los grupos de posibles duplicados de la libreta: con alguno sale
	// «Revisar duplicados (n)».
	Duplicados int
	// ImportOcupado es que hay una importación en curso, e Importando su avance
	// («Importando 3 de 20»), que se escribe en el propio botón (vacío con un CSV, que
	// va en una sola petición).
	ImportOcupado bool
	// PuedeImportar es que hay selector de ficheros; sin él, «Importar» sale apagado.
	PuedeImportar bool
	Importando    string

	// Importar es «Trae tus contactos» (`ui.ImportarDatos`), en el pie del menú; nil, el
	// pie va vacío.
	Importar *ui.ImportarDatos
	// AlServiciosVinculados abre libretas vivas de las cuentas externas.
	AlServiciosVinculados func()

	// Cursor es la fila del cursor del teclado (índice en Contactos): la parada del
	// tabulador de la lista y desde donde se mueven j/k y las flechas.
	Cursor int

	// Lo que NO se rehace al repintar: ver buscadorVivo y listaViva.
	buscador *ui.Entrada
	callando bool // el buscador se está poniendo al día desde fuera
	virtual  *widget.List
	cuerpo   fyne.CanvasObject
	// reservaLista es la fila vacía del final de `virtual` para el botón flotante.
	reservaLista *ui.ReservaEnLista
	// filas es qué índice enseña cada fila que la lista ha rellenado (ver tecladoDeFila).
	filas map[*FilaContacto]int
	// filasLista son las filas de la lista virtual, cabeceras A–Z incluidas, y filaDe
	// la fila de cada contacto (ver montarFilas).
	filasLista []filaLista
	filaDe     []int

	// armazon y montada son el armazón del último Construir y lo que se colgó en la
	// ventana (él, o él con la capa del botón flotante): `Actualizar` cambia sus columnas
	// en su sitio en vez de rehacer el árbol entero (ver Actualizar).
	armazon *ui.Armazon
	montada fyne.CanvasObject
	// conCapa es si el último Construir llevaba la capa del botón flotante.
	conCapa bool
	// alAnchoFicha son las piezas de la ficha montada que toman el ancho de su tarjeta
	// al armarse (ver ajustarAnchoFicha).
	alAnchoFicha []func(ancho float32)
	// notaRapida es la que se está escribiendo en la ficha (ver nota_rapida.go).
	notaRapida *notaRapida
	// interacciones son las de la ficha abierta, o nil si no se enseñan (interacciones.go).
	interacciones *interacciones
	// listaPendiente es la lista que la ventana cambió de ancho mientras no se veía: se
	// rehace al volver a verse (medidorVentana).
	listaPendiente bool
}

// Partes son las columnas de la pantalla que un cambio obliga a rehacer.
type Partes uint8

const (
	// ParteMenu es el carril de la izquierda; ParteLista, la lista con su cabecera y
	// su buscador; ParteFicha, la ficha y la barra móvil, que dice si se ve.
	ParteMenu Partes = 1 << iota
	ParteLista
	ParteFicha
	// Todo es todo lo de arriba y el botón flotante.
	Todo = ParteMenu | ParteLista | ParteFicha
)

// Actualizar rehace solo esas columnas y las cuelga en el armazón que YA está en la
// ventana. Rehacer la pantalla entera con cada tecla del buscador o cada píxel de ancho
// dejaba un árbol nuevo por pulsación, que Fyne retiene un minuto. Devuelve false si
// no hay armazón montado o la forma de la pantalla cambia (con o sin botón flotante):
// entonces toca `Construir`.
func (p *Pantalla) Actualizar(partes Partes) bool {
	a := p.armazon
	if a == nil || p.conCapa == p.SinConexion {
		return false
	}
	// Lo que se descuelga se suelta en cuanto lo nuevo está colocado (ui.SoltarArboles).
	var viejos []fyne.CanvasObject
	if partes&Todo == Todo {
		// Lo mismo que Construir, con las piezas nuevas en el armazón de siempre.
		viejos = append(viejos, a.Menu, a.Panel, a.Contenido, a.BarraMovil)
		a.Menu, a.Panel, a.Contenido = p.menu(), p.lista(), p.ficha()
		p.listaPendiente = false
		p.configurarArmazon(a)
		if c, ok := p.montada.(*fyne.Container); ok && len(c.Objects) == 2 {
			viejos = append(viejos, c.Objects[1])
			c.Objects[1] = p.capaFlotante()
			c.Refresh()
		}
		a.Refresh()
		p.soltar(viejos)
		return true
	}
	if partes&ParteMenu != 0 {
		viejos = append(viejos, a.Menu)
		a.Menu = p.menu()
	}
	if partes&ParteLista != 0 {
		viejos = append(viejos, a.Panel)
		a.Panel, p.listaPendiente = p.lista(), false
	}
	if partes&ParteFicha != 0 {
		viejos = append(viejos, a.Contenido, a.BarraMovil)
		a.Contenido = p.ficha()
		a.DetalleAbierto = p.DetalleAbierto
		a.BarraMovil = p.barraMovil(a)
	}
	a.Refresh()
	p.soltar(viejos)
	return true
}

// soltarArboles es `ui.SoltarArboles`; el guardián de la memoria retenida lo cambia para
// medir sin él.
var soltarArboles = ui.SoltarArboles

// soltar suelta lo que la pantalla acaba de descolgar, salvo lo que sigue montado y lo
// que la lista reutiliza de un repintado a otro (el buscador y la lista virtual).
func (p *Pantalla) soltar(viejos []fyne.CanvasObject) {
	soltarArboles(viejos, p.montada, p.buscador, p.virtual, p.cuerpo)
}

func (p *Pantalla) t(clave string, vars i18n.Vars) string {
	if p.T == nil {
		return clave
	}
	return p.T.T(clave, vars)
}

func (p *Pantalla) locale() i18n.Locale {
	if p.T == nil {
		return i18n.Default
	}
	return p.T.Locale()
}

// Construir arma el armazón de tres columnas y, en el teléfono, la barra móvil y el
// botón flotante de «Nuevo contacto».
func (p *Pantalla) Construir() fyne.CanvasObject {
	a := ui.NuevoArmazon(p.ficha())
	a.Menu = p.menu()
	a.Panel, p.listaPendiente = p.lista(), false
	a.ClavePreferenciaPanel = "sytue.contacts.panel-width"
	p.configurarArmazon(a)
	p.armazon, p.montada, p.conCapa = a, a, !p.SinConexion
	if p.SinConexion {
		return a
	}
	p.montada = container.NewStack(a, p.capaFlotante())
	return p.montada
}

// configurarArmazon pone en el armazón lo que no son columnas: si se ve la ficha, el
// cajón y la barra móvil.
func (p *Pantalla) configurarArmazon(a *ui.Armazon) {
	a.DetalleAbierto = p.DetalleAbierto
	// El velo del armazón cierra el cajón por su cuenta: se entera por AlCajon.
	a.CajonAbierto = p.CajonAbierto
	a.AlCajon = func(abierto bool) { p.CajonAbierto = abierto }
	a.BarraMovil = p.barraMovil(a)
}

// capaFlotante es la capa del «+» flotante de «Nuevo contacto».
func (p *Pantalla) capaFlotante() fyne.CanvasObject {
	// «Nuevo contacto» es el «+» flotante, abajo a la derecha y en todos los anchos
	// (BotonFlotante en ContactsApp.tsx): al alcance del pulgar en el teléfono, donde el
	// menú lateral es un cajón cerrado, y el mismo sitio en escritorio. Sin red o con una
	// libreta de solo lectura no se ofrece; sin libreta, apagado, como lo estaba el botón
	// del menú.
	if !p.escribe() {
		return container.New(ui.CapaFlotante{})
	}
	fab := ui.NuevoBotonFlotante(p.t("nav.newContact", nil), p.AlCrearContacto)
	fab.Inerte = p.Activa == nil
	// Con el cajón abierto, el velo y el toque que lo cierra los pone el propio botón,
	// que mira el armazón en cada pintado (en la web el velo del cajón, z 1020, va por
	// encima del botón, z 20). Hasta el 2026-12-20 la capa llevaba su trozo de velo y el
	// botón inerte, construidos al abrir: al ensanchar, el armazón cerraba el cajón y el
	// «+» se quedaba gris y muerto en escritorio.
	return container.New(ui.CapaFlotante{}, fab)
}

// barraMovil es la de AppShell: el menú (o «volver», con la ficha abierta) y, en la
// ficha, el nombre de la libreta.
func (p *Pantalla) barraMovil(a *ui.Armazon) *ui.BarraMovil {
	b := ui.NuevaBarraMovil()
	b.Titulo = p.t("list.title", nil)
	if p.Activa != nil {
		b.Titulo = nombreLibreta(*p.Activa)
	}
	// Con la lista a la vista la barra no lleva título y la única ponía la marca,
	// «Contacts», encima de una lista que se llama «Contactos» (y que no lo escribe:
	// `RepiteLaBarra`); la ficha decía «Contactos». El mismo nombre traducido en las dos.
	b.Respaldo = p.t("list.title", nil)
	b.EnDetalle, b.CajonAbierto = p.DetalleAbierto, p.CajonAbierto
	b.RotuloAbrir, b.RotuloCerrar, b.RotuloVolver = p.t("ui.openNav", nil), p.t("ui.closeNav", nil), p.t("ui.backToList", nil)
	b.AlMenu = func() {
		p.CajonAbierto = !p.CajonAbierto
		if p.AlRepintar != nil {
			p.AlRepintar() // también el botón flotante, que queda bajo el velo
			return
		}
		a.CajonAbierto, b.CajonAbierto = p.CajonAbierto, p.CajonAbierto
		a.Refresh()
		b.Refresh()
	}
	b.AlVolver = p.AlVolver
	return b
}

// enMenu es lo que hace AppShell con lo que se activa DENTRO del cajón: cerrarlo. En el
// teléfono el cajón tapa la pantalla, y pulsar «Nuevo contacto» abría el diálogo detrás
// de un menú que seguía ahí.
func (p *Pantalla) enMenu(f func()) func() {
	return func() {
		if p.CajonAbierto {
			p.CajonAbierto = false
			if p.AlRepintar != nil {
				p.AlRepintar()
			}
		}
		if f != nil {
			f()
		}
	}
}

// ---- El menú ----

// menu es el `<Sidebar>`: tres secciones — Vistas, Libretas y Etiquetas (esta última
// solo con libreta activa, como en la web). «Nuevo contacto» ya no va arriba: es el «+»
// flotante (`capaFlotante`), en todos los anchos.
func (p *Pantalla) menu() fyne.CanvasObject {
	bloques := []fyne.CanvasObject{p.seccionVistas()}
	if len(p.Recientes) > 0 {
		bloques = append(bloques, p.seccionRecientes())
	}
	bloques = append(bloques, p.seccionLibretas())
	if !p.CargandoLibretas && !p.ErrorLibretas {
		for _, g := range p.Cuentas {
			bloques = append(bloques, p.seccionCuenta(g))
		}
	}
	if p.AlServiciosVinculados != nil {
		bloques = append(bloques, ui.NuevaFilaLateral(p.t("linkedServices.connected", nil), iconos.Trazo(iconos.Globo, ui.GlifoMenu, "sidebar-fg", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Objeto(), p.enMenu(p.AlServiciosVinculados)))
	}
	if p.Activa != nil {
		bloques = append(bloques, p.seccionEtiquetas())
	}
	l := ui.NuevoLateral(p.t("nav.views", nil), ui.EnColumna(0, bloques...))
	// El pie es el de `footer={<ImportData domains={['contacts']} …/>}`, «Trae tus
	// contactos»: solo sale si la organización ha conectado Google o Microsoft 365. Sin
	// él no hay pie: ni franja ni filete (en la web, `empty:hidden` en Sidebar.tsx).
	if p.Importar != nil {
		if o := p.Importar.Objeto(ui.AnchoUtilMenu, tema.De(fyne.CurrentApp().Settings().ThemeVariant())); o != nil {
			l.Pie = o
		}
	}
	return l
}

// seccionVistas es «VISTAS»: Destacados, Cumpleaños y Papelera.
func (p *Pantalla) seccionVistas() *ui.SeccionLateral {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	destacados := ui.NuevaFilaLateral(p.t("nav.starred", nil),
		p.estrella(p.SoloDestacados, v), p.enMenu(p.AlVerDestacados))
	destacados.Activa = p.SoloDestacados
	if n := p.contarDestacados(); n > 0 {
		destacados.Contador = entero(n)
	}
	cumples := ui.NuevaFilaLateral(p.t("nav.birthdays", nil),
		Glifo(TartaD, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto(), p.enMenu(p.AlVerCumpleanos))
	if p.CumpleanosPronto > 0 {
		cumples.Contador = entero(p.CumpleanosPronto)
	}
	filas := []fyne.CanvasObject{destacados, cumples}
	// La papelera necesita red: sin conexión la web ni la pinta.
	if !p.SinConexion {
		filas = append(filas, ui.NuevaFilaLateral(p.t("nav.trash", nil),
			Glifo(PapeleraD, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto(), p.enMenu(p.AlVerPapelera)))
	}
	s := ui.NuevaSeccionLateral(p.t("nav.views", nil), filas...)
	return s
}

// seccionRecientes es «Vistos recientemente»: las últimas fichas abiertas, con su avatar.
func (p *Pantalla) seccionRecientes() *ui.SeccionLateral {
	filas := make([]fyne.CanvasObject, 0, len(p.Recientes))
	for _, c := range p.Recientes {
		f := ui.NuevaFilaLateral(c.DisplayName(), ui.NuevoAvatar(c.DisplayName()).Con(ui.AvatarXS), p.enMenu(func() {
			if p.AlElegirContacto != nil {
				p.AlElegirContacto(c)
			}
		}))
		f.Activa = p.Seleccionado != nil && p.Seleccionado.ID == c.ID
		filas = append(filas, f)
	}
	return ui.NuevaSeccionLateral(p.t("nav.recent", nil), filas...)
}

// estrella es el `StarGlyph` de la fila «Destacados»: relleno cuando el filtro está
// activo y solo trazo cuando no.
func (p *Pantalla) estrella(relleno bool, v tema.Variante) fyne.CanvasObject {
	if relleno {
		return GlifoRelleno(EstrellaD, ui.GlifoMenu, tema.Color("sidebar-fg", v)).Objeto()
	}
	return Glifo(EstrellaD, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto()
}

// contarDestacados cuenta los de la libreta ENTERA: es lo que enseña «Destacados» al
// pulsarlo, y no cambia con lo que se escribe en el buscador.
func (p *Pantalla) contarDestacados() int {
	n := 0
	for _, c := range p.Libreta {
		if p.Destacados[api.CleanUID(c.UID)] {
			n++
		}
	}
	return n
}

// seccionLibretas es «LIBRETAS», con el «Nueva libreta» al final.
func (p *Pantalla) seccionLibretas() *ui.SeccionLateral {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s := ui.NuevaSeccionLateral(p.t("nav.addressBooks", nil))
	switch {
	case p.CargandoLibretas:
		s.Filas = []fyne.CanvasObject{ruedaDeMenu(v)}
		return s
	case p.ErrorLibretas:
		s.Filas = []fyne.CanvasObject{p.errorDeMenu("nav.booksError", p.enMenu(p.AlReintentarLibretas))}
		return s
	case len(p.Libretas) == 0:
		s.Filas = []fyne.CanvasObject{textoDeMenu(p.t("nav.booksEmpty", nil))}
	}
	deCuenta := p.deCuenta()
	for _, b := range p.Libretas {
		if deCuenta[b.ID] {
			continue
		}
		s.Filas = append(s.Filas, p.filaLibreta(b, v))
	}
	if !p.SinConexion {
		s.Filas = append(s.Filas, ui.NuevaFilaLateral(p.t("nav.newAddressBook", nil),
			iconos.Trazo(iconos.Mas, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto(), p.enMenu(p.AlCrearLibreta)))
	}
	return s
}

// GrupoCuenta son las libretas de una cuenta externa (CardDAV, Google, Microsoft).
type GrupoCuenta struct {
	// Rotulo es el nombre de la cuenta.
	Rotulo string
	// Libretas son los ids de sus libretas.
	Libretas []string
	// SoloLectura son las que la cuenta no deja escribir: lo que se cambiara aquí no
	// subiría, así que en ellas la pantalla no deja crear, editar, etiquetar, importar
	// ni borrar (destacar sí: es de este equipo).
	SoloLectura map[string]bool
	// RotuloSoloLectura es la insignia de esas.
	RotuloSoloLectura string
	// AvisoSoloLectura, si no está vacío, va sobre la lista de una de esas libretas
	// («Esta libreta es de solo lectura en su cuenta…»).
	AvisoSoloLectura string
	// Aviso, si no está vacío, va bajo el nombre («Hay que volver a entrar»).
	Aviso string
	// RotuloSincronizar y AlSincronizar son «Sincronizar ahora»; nil, no sale.
	RotuloSincronizar string
	AlSincronizar     func()
	// CrearLibreta, si no es nil, crea una libreta en la cuenta (el MKCOL extendido en
	// CardDAV, una carpeta de contactos en Outlook): la sección lleva «Nueva libreta», que
	// abre el mismo diálogo que la de «Libretas». nil, no sale.
	CrearLibreta func(ctx context.Context, nombre string) error
}

// soloLectura dice si la libreta abierta es de una cuenta que no deja escribir en ella
// (Sytue Office, K-06). Sin cuentas, nunca.
func (p *Pantalla) soloLectura() bool {
	if p.Activa == nil {
		return false
	}
	for _, g := range p.Cuentas {
		if g.SoloLectura[p.Activa.ID] {
			return true
		}
	}
	return false
}

// DeSoloLectura dice si la libreta abierta es de solo lectura en su cuenta: quien
// importa en ella desde fuera de la pantalla (un fichero soltado) lo mira antes.
func (p *Pantalla) DeSoloLectura() bool { return p.soloLectura() }

// avisoSoloLectura es el aviso de la libreta abierta si es de solo lectura, o "".
func (p *Pantalla) avisoSoloLectura() string {
	if p.Activa == nil {
		return ""
	}
	for _, g := range p.Cuentas {
		if g.SoloLectura[p.Activa.ID] {
			return g.AvisoSoloLectura
		}
	}
	return ""
}

// escribe dice si se puede cambiar la libreta abierta: con red y si no es de solo
// lectura en su cuenta.
func (p *Pantalla) escribe() bool { return !p.SinConexion && !p.soloLectura() }

func (p *Pantalla) deCuenta() map[string]bool {
	m := map[string]bool{}
	for _, g := range p.Cuentas {
		for _, id := range g.Libretas {
			m[id] = true
		}
	}
	return m
}

// seccionCuenta es la sección de una cuenta con sus libretas.
func (p *Pantalla) seccionCuenta(g GrupoCuenta) *ui.SeccionLateral {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s := ui.NuevaSeccionLateral(g.Rotulo)
	if g.AlSincronizar != nil {
		a := ui.NuevaAccionLateralCon(g.RotuloSincronizar, iconos.Trazo(iconos.Rotar, 16, "sidebar-fg-muted", v), p.enMenu(g.AlSincronizar))
		a.Inerte = p.SinConexion
		s.Acciones = append(s.Acciones, a)
	}
	if g.CrearLibreta != nil && p.alCrearEnCuenta != nil {
		grupo := g
		a := ui.NuevaAccionLateralCon(p.t("nav.newAddressBook", nil), iconos.Trazo(iconos.Mas, 16, "sidebar-fg-muted", v), p.enMenu(func() { p.alCrearEnCuenta(grupo) }))
		a.Inerte = p.SinConexion
		s.Acciones = append(s.Acciones, a)
	}
	if g.Aviso != "" {
		s.Filas = append(s.Filas, textoDeMenu(g.Aviso))
	}
	ids := map[string]bool{}
	for _, id := range g.Libretas {
		ids[id] = true
	}
	for _, b := range p.Libretas {
		if !ids[b.ID] {
			continue
		}
		f := p.filaLibreta(b, v)
		if g.SoloLectura[b.ID] && g.RotuloSoloLectura != "" {
			f.Cola = ui.Texto(g.RotuloSoloLectura, tema.TextoXS, ui.Normal, tema.Color("sidebar-fg-muted", v))
		}
		s.Filas = append(s.Filas, f)
	}
	return s
}

// filaLibreta es la fila de una libreta, que la abre al pulsarla.
func (p *Pantalla) filaLibreta(b api.AddressBook, v tema.Variante) *ui.FilaLateral {
	{
		libro := b
		f := ui.NuevaFilaLateral(nombreLibreta(libro),
			iconos.Trazo(iconos.Usuario, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto(),
			p.enMenu(func() {
				if p.AlElegirLibreta != nil {
					p.AlElegirLibreta(libro)
				}
			}))
		f.Activa = p.Activa != nil && p.Activa.ID == libro.ID
		return f
	}
}

// nombreLibreta es el nombre que se enseña, con el mismo criterio que el servicio.
func nombreLibreta(b api.AddressBook) string {
	if b.DisplayName != "" {
		return b.DisplayName
	}
	return b.Name
}

// seccionEtiquetas es «ETIQUETAS», con su contador de miembros por etiqueta.
func (p *Pantalla) seccionEtiquetas() *ui.SeccionLateral {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s := ui.NuevaSeccionLateral(p.t("nav.labels", nil))
	switch {
	case p.CargandoEtiquetas:
		s.Filas = []fyne.CanvasObject{ruedaDeMenu(v)}
		return s
	case p.ErrorEtiquetas:
		s.Filas = []fyne.CanvasObject{p.errorDeMenu("nav.labelsError", p.enMenu(p.AlReintentarEtiquetas))}
		return s
	case len(p.Etiquetas) == 0:
		s.Filas = []fyne.CanvasObject{textoDeMenu(p.t("nav.labelsEmpty", nil))}
	}
	for _, g := range p.Etiquetas {
		grupo := g
		f := ui.NuevaFilaLateral(grupo.Name,
			Glifo(EtiquetaD, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto(),
			p.enMenu(func() {
				if p.AlElegirEtiqueta != nil {
					p.AlElegirEtiqueta(grupo.ID)
				}
			}))
		f.Activa = p.EtiquetaActiva == grupo.ID
		f.Contador = entero(len(grupo.Members))
		s.Filas = append(s.Filas, f)
	}
	if p.escribe() {
		s.Filas = append(s.Filas, ui.NuevaFilaLateral(p.t("nav.newLabel", nil),
			iconos.Trazo(iconos.Mas, ui.GlifoMenu, "sidebar-fg-muted", v).Objeto(), p.enMenu(p.AlCrearEtiqueta)))
	}
	return s
}

// Las piezas sueltas de las secciones del menú, medidas en ContactsApp.tsx:
//
//	cargando `flex justify-center py-4` con un `<Spinner>` (18) en `sidebar-fg-muted`
//	vacío    `text-sidebar-fg-muted px-2.5 py-1 text-sm`
//	error    lo mismo, y debajo un «Reintentar» `mt-1 font-semibold` en `sidebar-fg`
const (
	// LadoRuedaMenu es el `size = 18` por defecto de Spinner.tsx.
	LadoRuedaMenu float32 = 18
	// RellenoRuedaMenu es su `py-4`.
	RellenoRuedaMenu = 4 * 0.25 * tema.Rem
)

// margenTextoMenu es el `px-2.5 py-1` del texto suelto de una sección.
var margenTextoMenu = ui.Margen{
	Izq: 2.5 * 0.25 * tema.Rem, Der: 2.5 * 0.25 * tema.Rem,
	Arr: 0.25 * tema.Rem, Abj: 0.25 * tema.Rem,
}

// ruedaDeMenu es el `<Spinner>` centrado de una sección que carga.
func ruedaDeMenu(v tema.Variante) fyne.CanvasObject {
	r := ui.NuevaRueda(LadoRuedaMenu, "sidebar-fg-muted", v)
	return conRelleno(ui.Margen{Arr: RellenoRuedaMenu, Abj: RellenoRuedaMenu}, container.NewCenter(r))
}

// textoDeMenu es un `<p>` suelto de una sección: «Todavía no hay etiquetas».
func textoDeMenu(s string) fyne.CanvasObject {
	return conRelleno(margenTextoMenu,
		ui.NuevoRotulo(s, tema.TextoSM, ui.Normal, "sidebar-fg-muted"))
}

// errorDeMenu es el aviso de una sección que no ha cargado, con su «Reintentar»: un
// `<button>` con pinta de enlace sobre el cromo oscuro —`text-sidebar-fg font-semibold`
// y el anillo de `chrome-focus`—, escrito a mano en ContactsApp.tsx.
func (p *Pantalla) errorDeMenu(clave string, reintentar func()) fyne.CanvasObject {
	otra := ui.NuevoEnlace(p.t("common.retry", nil), tema.TextoSM, ui.SemiNegrita, "sidebar-fg", reintentar)
	otra.TokenAro, otra.Boton = "sidebar-focus", true
	return conRelleno(margenTextoMenu, ui.EnColumna(0.25*tema.Rem,
		ui.NuevoRotulo(p.t(clave, nil), tema.TextoSM, ui.Normal, "sidebar-fg-muted"), otra))
}

// entero escribe un contador pequeño sin traer `strconv` a cada fila.
func entero(n int) string {
	if n <= 0 {
		return ""
	}
	d := make([]byte, 0, 4)
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}

// ---- Layouts de esta pantalla ----

// franjas apila una cabecera de alto fijo, un bloque intermedio y un cuerpo que se
// lleva lo que sobra: el `flex flex-col` con un `flex-1 min-h-0` al final.
type franjas struct{ Altos []float32 }

var _ fyne.Layout = (*franjas)(nil)

func (f *franjas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var alto, ancho float32
	for i, o := range objs {
		m := o.MinSize()
		ancho = max(ancho, m.Width)
		if i < len(f.Altos) {
			alto += f.Altos[i]
			continue
		}
		alto += m.Height
	}
	return fyne.NewSize(ancho, alto)
}

func (f *franjas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var y float32
	fijo := float32(0)
	for i := range objs {
		if i < len(f.Altos) {
			fijo += f.Altos[i]
		}
	}
	for i, o := range objs {
		h := max(t.Height-fijo, 0)
		if i < len(f.Altos) {
			h = f.Altos[i]
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(t.Width, h))
		y += h
	}
}

// conRelleno es un `p-*` alrededor de un hijo que se estira: `ui.Margen`.
func conRelleno(m ui.Margen, hijo fyne.CanvasObject) *fyne.Container {
	return container.New(m, hijo)
}
