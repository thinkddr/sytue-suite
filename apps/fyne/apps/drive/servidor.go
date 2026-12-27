// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"io"
	"os"
	"path"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # «Lo que sigue en el servidor» (ADR 0091, D7 fase 2)
//
// Espejo de `ServidorPropio.tsx`: lo personal de quien ya está en la bóveda que el
// servidor sigue guardando o sirviendo —porque está compartido, porque no se capturó
// (fase 2, PRIVATE_STORAGE_SKIP_SHARED) o porque cambió después de capturarlo—.
//
// TODO lo que toca al servidor (`ServerItems`, `Revoke`, `Peticiones`, listar una
// carpeta, descargar, y quitar del servidor con `Delete` + `Purge`) sale SIEMPRE por
// el cliente original de la cuenta (`clienteServidor`), nunca por `WithPrivateData`.
// En «Traer a la bóveda», se lee del cliente original, se sube a la bóveda (`p.svc`) y,
// solo tras comprobar que está guardado allí y si no estaba capturado (`!EnBoveda`), se
// quita del servidor con el cliente original.

// CarpetaServidor es una carpeta abierta al navegar dentro de «Lo que sigue en el
// servidor».
type CarpetaServidor struct {
	ID     string
	Nombre string
	Ruta   string
}

// VistaServidor es la sección «Lo que sigue en el servidor».
type VistaServidor struct {
	tr  *i18n.Translator
	loc i18n.Locale

	// Items son las raíces que siguen en el servidor; nil o vacío: no se pinta nada.
	Items []api.ServerItem
	// Fallo dice que no se pudo cargar la lista y muestra el botón de reintentar.
	Fallo bool
	// Personas resuelve el `sub` de los shares de usuario a su nombre o correo.
	Personas map[string]api.Persona
	// Peticiones son las solicitudes de edición pendientes por ID de entrada.
	Peticiones map[string][]api.Peticion

	// Revocando es el ID del share que se está revocando.
	Revocando string
	// Resolviendo es "<itemID>:<sub >" mientras se resuelve una petición de edición.
	Resolviendo string
	// Ocupado es el ID de la entrada que se está trayendo a la bóveda o quitando del
	// servidor.
	Ocupado string
	// PuedeTraer habilita «Pasar a la bóveda» cuando el Drive privado está abierto.
	PuedeTraer   bool
	Desconectado bool
	Ventana      float32

	// Navegación dentro de una carpeta del servidor.
	Abiertas       []CarpetaServidor
	CargandoDentro bool
	FalloDentro    bool
	Contenido      []Elemento
	CursorDentro   string
	CargandoMas    bool

	AlReintentar     func()
	AlRevocar        func(shareID string)
	AlResolver       func(itemID, sub string, concede bool)
	AlDescargar      func(id, nombre string)
	AlTraerABoveda   func(api.ServerItem)
	AlQuitarServidor func(api.ServerItem)
	AlAbrirCarpeta   func(CarpetaServidor)
	AlVolver         func()
	AlReintentarDir  func()
	AlCargarMasDir   func()
}

// NuevaVistaServidor crea la vista vacía (no se pinta hasta que lleguen entradas o un fallo).
func NuevaVistaServidor(tr *i18n.Translator) *VistaServidor {
	return &VistaServidor{
		tr:         tr,
		loc:        tr.Locale(),
		Personas:   map[string]api.Persona{},
		Peticiones: map[string][]api.Peticion{},
	}
}

func (s *VistaServidor) t(clave string, v ...i18n.Vars) string {
	var vars i18n.Vars
	if len(v) > 0 {
		vars = v[0]
	}
	return s.tr.T(clave, vars)
}

// Visible dice si la sección tiene algo que pintar (entradas o un error de carga).
func (s *VistaServidor) Visible() bool {
	return s != nil && (s.Fallo || len(s.Items) > 0)
}

// Objeto devuelve la sección o nil cuando no hay nada que enseñar (sin ruido fuera de la
// bóveda o mientras carga, igual que ServidorPropio.tsx).
func (s *VistaServidor) Objeto(v tema.Variante) fyne.CanvasObject {
	if !s.Visible() {
		return nil
	}
	if s.Fallo {
		texto := ui.Texto(s.t("servidor.loadFailed"), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))
		reintentar := ui.NuevoBoton(s.t("files.retry"), func() {
			if s.AlReintentar != nil {
				s.AlReintentar()
			}
		}).Con(ui.Secundario, ui.TallaSM)
		fila := container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(2)}, texto, reintentar)
		return container.New(ui.MargenXY(CanalonCabecera(s.Ventana), tema.Espacio(4)), fila)
	}
	cab := cabeceraSeccion(s.tr, "servidor.title", "servidor.subtitle", glifoSeccion("", iconos.Edificio, v))
	cab.Subtitulo = subtituloDeSeccion(s.Ventana, cab.Subtitulo)
	if len(s.Abiertas) > 0 {
		return container.New(ui.Columna{}, cab, s.vistaCarpeta(v))
	}
	return container.New(ui.Columna{}, cab, s.listaRaices(v))
}

func esRaizServidor(it api.ServerItem) bool {
	return it.Kind == "folder" && (it.Path == "" || it.Path == "/")
}

func (s *VistaServidor) puedeTraer(it api.ServerItem) bool {
	return s.PuedeTraer && !esRaizServidor(it) && (!it.EnBoveda || it.Cambiado)
}

func (s *VistaServidor) puedeQuitar(it api.ServerItem) bool {
	return !it.EnBoveda && !esRaizServidor(it)
}

// quien nombra con quién se comparte una entrada (enlace, nombre/correo resuelto o sujeto).
func (s *VistaServidor) quien(sh api.DriveShare) string {
	if sh.Kind == "link" {
		return s.t("servidor.link")
	}
	if sh.Kind == "user" {
		if per, ok := s.Personas[sh.Subject]; ok {
			if per.Nombre != "" {
				return per.Nombre
			}
			if per.Email != "" {
				return per.Email
			}
		}
	}
	if sh.Subject != "" {
		return sh.Subject
	}
	return s.t("share.person.someone")
}

func (s *VistaServidor) permiso(p string) string {
	if p == "edit" || p == "write" {
		return s.t("shared.perm.edit")
	}
	return s.t("shared.perm.view")
}

func (s *VistaServidor) listaRaices(v tema.Variante) fyne.CanvasObject {
	bloques := make([]fyne.CanvasObject, 0, len(s.Items))
	for _, it := range s.Items {
		bloques = append(bloques, s.bloqueItem(it, v))
	}
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Abj: tema.Espacio(6)},
		container.New(ui.Columna{}, bloques...))
}

// bloqueItem pinta una entrada de ServerItems: su fila principal, la nota de copia en la
// bóveda si aplica, las acciones de fase 2 («Pasar a la bóveda» / «Eliminar definitivamente»),
// las peticiones de edición pendientes y los shares vivos con «Dejar de compartir».
func (s *VistaServidor) bloqueItem(it api.ServerItem, v tema.Variante) fyne.CanvasObject {
	item := it
	f := NuevaFilaPlana(it.Name)
	f.Extension, f.Carpeta = Extension(it.Name), it.Kind == "folder"
	f.Meta = it.Path
	f.Filete = SinFilete
	if it.Shared {
		f.Insignias = append(f.Insignias, &Insignia{Texto: s.t("servidor.shared"), Acento: true})
	}
	if it.Cambiado {
		f.Insignias = append(f.Insignias, &Insignia{Texto: s.t("servidor.changed"), Tinta: "warning-text"})
	}
	if it.Kind == "folder" && it.Path != "" {
		f.AlAbrir = func() {
			if s.AlAbrirCarpeta != nil {
				s.AlAbrirCarpeta(CarpetaServidor{ID: item.ID, Nombre: item.Name, Ruta: item.Path})
			}
		}
	}
	if it.Kind == "file" && it.Path != "" {
		f.Botones = []BotonFila{{
			Cuerpo: glifoDescargar, Tinta: "text-muted", TintaEncima: "text",
			Rotulo: s.t("action.downloadName", i18n.Vars{"name": it.Name}),
			AlPulsar: func(fyne.CanvasObject) {
				if s.AlDescargar != nil {
					s.AlDescargar(item.ID, item.Name)
				}
			},
		}}
	}

	partes := []fyne.CanvasObject{f}
	sangria := ui.MargenFila + ui.TeselaDrive + HuecoFilaPlana

	if it.EnBoveda {
		nota := ui.NuevoParrafo(s.t("servidor.inVault"), tema.TextoSM, ui.Normal, "text-muted", v)
		partes = append(partes, container.New(ui.Margen{Izq: sangria, Der: ui.MargenFila, Abj: tema.Espacio(1)}, nota))
	}

	if acciones := s.filaAccionesItem(item, v); acciones != nil {
		partes = append(partes, container.New(ui.Margen{Izq: sangria, Der: ui.MargenFila, Abj: tema.Espacio(1.5)}, acciones))
	}

	for _, req := range s.Peticiones[it.ID] {
		partes = append(partes, container.New(ui.Margen{Izq: sangria, Der: ui.MargenFila, Abj: tema.Espacio(1)}, s.filaPeticion(it.ID, req, v)))
	}

	for _, sh := range it.Shares {
		partes = append(partes, container.New(ui.Margen{Izq: sangria, Der: ui.MargenFila, Abj: tema.Espacio(1)}, s.filaShare(sh, v)))
	}

	linea := canvas.NewRectangle(ui.BordeConOpacidad("border", 0.6, tema.Color(ui.FondoHoja(), v), v))
	partes = append(partes, container.New(ui.Margen{Arr: tema.Espacio(1)}, container.New(ui.AltoFijo(tema.Borde), linea)))
	return container.New(ui.Columna{}, partes...)
}

func (s *VistaServidor) filaAccionesItem(it api.ServerItem, v tema.Variante) fyne.CanvasObject {
	var botones []fyne.CanvasObject
	ocupado := s.Desconectado || s.Ocupado != "" || s.Revocando != ""
	if s.puedeTraer(it) {
		b := ui.NuevoBoton(s.t("vault.moveAction"), func() {
			if s.AlTraerABoveda != nil {
				s.AlTraerABoveda(it)
			}
		}).Con(ui.Secundario, ui.TallaSM)
		b.Cargando = s.Ocupado == it.ID
		b.Inerte = ocupado && s.Ocupado != it.ID
		botones = append(botones, b)
	}
	if s.puedeQuitar(it) {
		b := ui.NuevoBoton(s.t("trash.purge"), func() {
			if s.AlQuitarServidor != nil {
				s.AlQuitarServidor(it)
			}
		}).Con(ui.Fantasma, ui.TallaSM)
		b.Glifo = glifoCon(glifoPapelera, iconos.TallaSM, tema.Color("danger-text", v))
		b.Inerte = ocupado
		botones = append(botones, b)
	}
	if len(botones) == 0 {
		return nil
	}
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(botones), Partir: true, SaltoFila: tema.Espacio(1.5)}, botones...)
}

func (s *VistaServidor) filaPeticion(itemID string, req api.Peticion, v tema.Variante) fyne.CanvasObject {
	clave := itemID + ":" + req.Sub
	texto := ui.Texto(s.t("readOnly.editRequest", i18n.Vars{"name": req.Quien()}), tema.TextoSM, ui.Normal, tema.Color("text", v))
	conceder := ui.NuevoBoton(s.t("readOnly.grant"), func() {
		if s.AlResolver != nil {
			s.AlResolver(itemID, req.Sub, true)
		}
	}).Con(ui.Secundario, ui.TallaSM)
	rechazar := ui.NuevoBoton(s.t("readOnly.decline"), func() {
		if s.AlResolver != nil {
			s.AlResolver(itemID, req.Sub, false)
		}
	}).Con(ui.Fantasma, ui.TallaSM)
	inhabil := s.Desconectado || s.Resolviendo != ""
	conceder.Cargando = s.Resolviendo == clave
	conceder.Inerte = inhabil && s.Resolviendo != clave
	rechazar.Inerte = inhabil
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 3, Partir: true, SaltoFila: tema.Espacio(1)}, texto, conceder, rechazar)
}

func (s *VistaServidor) filaShare(sh api.DriveShare, v tema.Variante) fyne.CanvasObject {
	cuerpo := glifoUsuarios
	if sh.Kind == "link" {
		cuerpo = glifoEnlace
	}
	icono := glifoCon(cuerpo, 14, tema.Color("text-muted", v)).Objeto()
	quien := ui.Texto(s.quien(sh), tema.TextoSM, ui.Normal, tema.Color("text", v))
	perm := ui.Texto(s.permiso(sh.Permission), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))
	dejar := ui.NuevoBoton(s.t("servidor.stopSharing"), func() {
		if s.AlRevocar != nil {
			s.AlRevocar(sh.ID)
		}
	}).Con(ui.Secundario, ui.TallaSM)
	dejar.Cargando = s.Revocando == sh.ID
	dejar.Inerte = s.Desconectado || (s.Revocando != "" && s.Revocando != sh.ID) || s.Ocupado != ""
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 4, Partir: true, SaltoFila: tema.Espacio(1)}, icono, quien, perm, dejar)
}

func (s *VistaServidor) vistaCarpeta(v tema.Variante) fyne.CanvasObject {
	actual := s.Abiertas[len(s.Abiertas)-1]
	volver := ui.NuevoBoton(s.t("servidor.back"), func() {
		if s.AlVolver != nil {
			s.AlVolver()
		}
	}).Con(ui.Secundario, ui.TallaSM)
	titulo := ui.Texto(actual.Nombre, tema.TextoBase, ui.Medio, tema.Color("text", v))
	barra := container.New(ui.MargenXY(ui.MargenFila, tema.Espacio(2)),
		container.New(ui.Fila{Hueco: tema.Espacio(2)}, volver, titulo))

	var cuerpo fyne.CanvasObject
	switch {
	case s.FalloDentro:
		msg := ui.Texto(s.t("files.error.network"), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))
		re := ui.NuevoBoton(s.t("files.retry"), func() {
			if s.AlReintentarDir != nil {
				s.AlReintentarDir()
			}
		}).Con(ui.Secundario, ui.TallaSM)
		cuerpo = container.New(ui.MargenXY(ui.MargenFila, tema.Espacio(2)),
			container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(2)}, msg, re))
	case s.CargandoDentro && len(s.Contenido) == 0:
		cuerpo = container.New(ui.MargenXY(ui.MargenFila, tema.Espacio(2)), ui.NuevaRueda(16, "text", v))
	case len(s.Contenido) == 0:
		cuerpo = container.New(ui.MargenXY(ui.MargenFila, tema.Espacio(2)),
			ui.Texto(s.t("files.empty.title"), tema.TextoSM, ui.Normal, tema.Color("text-muted", v)))
	default:
		filas := make([]fyne.CanvasObject, 0, len(s.Contenido)+1)
		for _, el := range s.Contenido {
			e := el
			f := NuevaFilaPlana(e.Nombre)
			f.Extension, f.Carpeta = Extension(e.Nombre), e.Carpeta
			if e.Carpeta {
				f.AlAbrir = func() {
					if s.AlAbrirCarpeta != nil {
						s.AlAbrirCarpeta(CarpetaServidor{ID: e.ID, Nombre: e.Nombre, Ruta: path.Join(actual.Ruta, e.Nombre)})
					}
				}
			} else {
				f.Botones = []BotonFila{{
					Cuerpo: glifoDescargar, Tinta: "text-muted", TintaEncima: "text",
					Rotulo: s.t("action.downloadName", i18n.Vars{"name": e.Nombre}),
					AlPulsar: func(fyne.CanvasObject) {
						if s.AlDescargar != nil {
							s.AlDescargar(e.ID, e.Nombre)
						}
					},
				}}
			}
			filas = append(filas, f)
		}
		if s.CursorDentro != "" {
			mas := ui.NuevoBoton(s.t("files.loadMore"), func() {
				if s.AlCargarMasDir != nil {
					s.AlCargarMasDir()
				}
			}).Con(ui.Secundario, ui.TallaSM)
			mas.Cargando = s.CargandoMas
			mas.Inerte = s.Desconectado || s.CargandoMas
			filas = append(filas, container.New(ui.MargenXY(ui.MargenFila, tema.Espacio(2)), mas))
		}
		cuerpo = container.New(ui.Columna{}, filas...)
	}
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Abj: tema.Espacio(6)},
		container.New(ui.Columna{}, barra, cuerpo))
}

// ---- Controlador en Pantalla (siempre con el cliente original, nunca WithPrivateData) ----

// clienteServidor devuelve el cliente ORIGINAL de la cuenta para hablar con el Drive
// del servidor. Nunca devuelve un cliente envuelto con `WithPrivateData`.
func (p *Pantalla) clienteServidor() *api.Drive {
	if p.Cuenta != nil && !p.Cuenta.Privado() {
		return p.Cuenta
	}
	if p.svc != nil && !p.svc.Privado() {
		return p.svc
	}
	return nil
}

// enBoveda dice si Drive está abierto sobre datos privados y conserva el cliente de
// cuenta separado para lo que sigue en el servidor.
func (p *Pantalla) enBoveda() bool {
	return p.svc != nil && p.svc.Privado() && p.clienteServidor() != nil
}

func (p *Pantalla) montarServidor() {
	sv := NuevaVistaServidor(p.tr)
	sv.PuedeTraer = p.enBoveda()
	sv.AlReintentar = func() { p.enSegundoPlano(p.cargarServidor) }
	sv.AlRevocar = p.revocarDelServidor
	sv.AlResolver = p.resolverPeticionServidor
	sv.AlDescargar = func(id, nombre string) { p.enSegundoPlano(func() { p.descargarDelServidor(id, nombre) }) }
	sv.AlTraerABoveda = p.traerABoveda
	sv.AlQuitarServidor = p.pedirQuitarDelServidor
	sv.AlAbrirCarpeta = p.abrirCarpetaServidor
	sv.AlVolver = p.volverCarpetaServidor
	sv.AlReintentarDir = func() {
		if len(sv.Abiertas) == 0 {
			return
		}
		actual := sv.Abiertas[len(sv.Abiertas)-1]
		sv.FalloDentro, sv.CargandoDentro = false, true
		p.Repintar()
		p.enSegundoPlano(func() { p.cargarCarpetaServidor(actual, "") })
	}
	sv.AlCargarMasDir = func() {
		if len(sv.Abiertas) == 0 || sv.CursorDentro == "" || sv.CargandoMas {
			return
		}
		actual, cursor := sv.Abiertas[len(sv.Abiertas)-1], sv.CursorDentro
		sv.CargandoMas = true
		p.Repintar()
		p.enSegundoPlano(func() { p.cargarCarpetaServidor(actual, cursor) })
	}
	p.sec.servidor = sv
	p.sec.compartido.Servidor = sv
}

// cargarServidor pide `Drive.ServerItems`, resuelve nombres del directorio y lee las
// peticiones de edición pendientes con `Peticiones`, siempre por `clienteServidor()`.
func (p *Pantalla) cargarServidor() {
	cli := p.clienteServidor()
	if cli == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	items, err := cli.ServerItems(ctx)
	var personas map[string]api.Persona
	var peticiones map[string][]api.Peticion
	if err == nil {
		personas = p.resolverPersonasServidor(ctx, items)
		peticiones = cargarPeticionesServidor(ctx, cli, items)
	}
	enHilo(func() {
		if p.cerrada.Load() {
			return
		}
		sv := p.sec.servidor
		sv.Fallo = err != nil
		sv.PuedeTraer = p.enBoveda()
		if err == nil {
			sv.Items = items
			sv.Personas = personas
			sv.Peticiones = peticiones
		}
		p.Repintar()
	})
}

func (p *Pantalla) resolverPersonasServidor(ctx context.Context, items []api.ServerItem) map[string]api.Persona {
	personas := map[string]api.Persona{}
	if p.Directorio == nil {
		return personas
	}
	for _, it := range items {
		for _, sh := range it.Shares {
			if sh.Kind != "user" || sh.Subject == "" {
				continue
			}
			if _, vista := personas[sh.Subject]; vista {
				continue
			}
			if per, err := p.Directorio.PorID(ctx, sh.Subject); err == nil {
				personas[sh.Subject] = per
			}
		}
	}
	return personas
}

func cargarPeticionesServidor(ctx context.Context, cli *api.Drive, items []api.ServerItem) map[string][]api.Peticion {
	peticiones := map[string][]api.Peticion{}
	for _, it := range items {
		if !it.Shared && len(it.Shares) == 0 {
			continue
		}
		if ps, err := cli.Peticiones(it.ID).Pendientes(ctx); err == nil && len(ps) > 0 {
			peticiones[it.ID] = ps
		}
	}
	return peticiones
}

// revocarDelServidor revoca un share por el cliente original y vuelve a leer ServerItems.
func (p *Pantalla) revocarDelServidor(shareID string) {
	cli := p.clienteServidor()
	sv := p.sec.servidor
	if cli == nil || shareID == "" || sv.Revocando != "" || sv.Ocupado != "" {
		return
	}
	sv.Revocando = shareID
	p.Repintar()
	p.enSegundoPlano(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		err := cli.Revoke(ctx, shareID)
		enHilo(func() {
			if p.cerrada.Load() {
				return
			}
			sv.Revocando = ""
			if err != nil {
				p.avisar(ui.AvisoPeligro, p.tr.T("servidor.stopFailed", nil), "")
				p.Repintar()
				return
			}
			p.avisar(ui.AvisoExito, p.tr.T("servidor.stopped", nil), "")
		})
		if err == nil && !p.cerrada.Load() {
			p.cargarServidor()
		}
	})
}

// resolverPeticionServidor concede o rechaza una petición de edición pendiente por el
// cliente original y recarga «Lo que sigue en el servidor».
func (p *Pantalla) resolverPeticionServidor(itemID, sub string, concede bool) {
	cli := p.clienteServidor()
	sv := p.sec.servidor
	if cli == nil || itemID == "" || sub == "" || sv.Resolviendo != "" {
		return
	}
	sv.Resolviendo = itemID + ":" + sub
	p.Repintar()
	p.enSegundoPlano(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		err := cli.Peticiones(itemID).Resolver(ctx, sub, concede)
		enHilo(func() {
			if p.cerrada.Load() {
				return
			}
			sv.Resolviendo = ""
			if err != nil {
				p.avisar(ui.AvisoPeligro, p.tr.T("files.error.network", nil), motivo(err))
				p.Repintar()
			}
		})
		if err == nil && !p.cerrada.Load() {
			p.cargarServidor()
		}
	})
}

// descargarDelServidor descarga un fichero del servidor por el cliente original.
func (p *Pantalla) descargarDelServidor(id, nombre string) {
	cli := p.clienteServidor()
	if cli == nil {
		return
	}
	ctx, cancelar := conPlazo(p.vida(), -1)
	defer cancelar()
	ruta, err := Descargar(ctx, cli, Elemento{ID: id, Nombre: nombre}, nil)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("files.error.network", nil), motivo(err))
		return
	}
	p.avisar(ui.AvisoExito, nombre, ruta)
}

func (p *Pantalla) abrirCarpetaServidor(c CarpetaServidor) {
	sv := p.sec.servidor
	sv.Abiertas = append(sv.Abiertas, c)
	sv.Contenido, sv.CursorDentro, sv.FalloDentro, sv.CargandoDentro = nil, "", false, true
	p.Repintar()
	p.enSegundoPlano(func() { p.cargarCarpetaServidor(c, "") })
}

func (p *Pantalla) volverCarpetaServidor() {
	sv := p.sec.servidor
	if len(sv.Abiertas) == 0 {
		return
	}
	sv.Abiertas = sv.Abiertas[:len(sv.Abiertas)-1]
	sv.Contenido, sv.CursorDentro, sv.FalloDentro = nil, "", false
	if len(sv.Abiertas) == 0 {
		sv.CargandoDentro = false
		p.Repintar()
		return
	}
	actual := sv.Abiertas[len(sv.Abiertas)-1]
	sv.CargandoDentro = true
	p.Repintar()
	p.enSegundoPlano(func() { p.cargarCarpetaServidor(actual, "") })
}

func (p *Pantalla) cargarCarpetaServidor(carpeta CarpetaServidor, cursor string) {
	cli := p.clienteServidor()
	sv := p.sec.servidor
	if cli == nil || carpeta.ID == "" {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	hijos, err := cli.Children(ctx, carpeta.ID, cursor)
	els := DeHijos(hijos)
	enHilo(func() {
		if p.cerrada.Load() {
			return
		}
		sv.CargandoDentro, sv.CargandoMas = false, false
		if len(sv.Abiertas) == 0 || sv.Abiertas[len(sv.Abiertas)-1].ID != carpeta.ID {
			return
		}
		if err != nil {
			if cursor == "" {
				sv.FalloDentro = true
			} else {
				p.avisar(ui.AvisoPeligro, p.tr.T("files.loadMoreFailed", nil), "")
			}
			p.Repintar()
			return
		}
		if cursor == "" {
			sv.Contenido = els
		} else {
			sv.Contenido = append(sv.Contenido, els...)
		}
		sv.CursorDentro = hijos.NextCursor
		p.Repintar()
	})
}

// traerABoveda importa una entrada del servidor en la bóveda (leyendo SIEMPRE del
// cliente original y escribiendo en `p.svc`). Si no estaba capturada (`!EnBoveda`), la
// quita del servidor tras verificar que la copia en la bóveda terminó sin error.
func (p *Pantalla) traerABoveda(it api.ServerItem) {
	cli := p.clienteServidor()
	sv := p.sec.servidor
	if cli == nil || p.svc == nil || !p.svc.Privado() || sv.Ocupado != "" || sv.Revocando != "" || esRaizServidor(it) {
		return
	}
	sv.Ocupado = it.ID
	p.Repintar()
	p.enSegundoPlano(func() {
		ctx, cancelar := context.WithTimeout(p.vida(), PlazoEliminar)
		defer cancelar()
		subidos, err := importarDesdeServidor(ctx, cli, p.svc, it)
		var errQuitar error
		if err == nil && !it.EnBoveda {
			errQuitar = quitarEnServidor(ctx, cli, it)
		}
		enHilo(func() {
			if p.cerrada.Load() {
				return
			}
			sv.Ocupado = ""
			switch {
			case err != nil:
				p.avisar(ui.AvisoPeligro, p.tr.T("vault.moveFailed", nil), motivo(err))
				p.Repintar()
				return
			case errQuitar != nil:
				p.avisarErrorPurga(it.Name, errQuitar)
			case it.Kind == "folder":
				p.avisar(ui.AvisoExito, p.tr.T("files.newFolder.created", i18n.Vars{"name": it.Name}), "")
			default:
				p.avisar(ui.AvisoExito, p.tr.T("files.upload.done", i18n.Vars{"count": max(subidos, 1)}), "")
			}
		})
		if err == nil && !p.cerrada.Load() {
			p.cargarServidor()
		}
	})
}

// pedirQuitarDelServidor pide confirmación antes de borrar definitivamente del servidor
// una entrada no capturada (`!EnBoveda`).
func (p *Pantalla) pedirQuitarDelServidor(it api.ServerItem) {
	if p.clienteServidor() == nil || it.EnBoveda || esRaizServidor(it) || p.sec.servidor.Ocupado != "" || p.sec.servidor.Revocando != "" {
		return
	}
	lanzar := func() {
		p.sec.servidor.Ocupado = it.ID
		p.Repintar()
		p.enSegundoPlano(func() { p.quitarDelServidor(it) })
	}
	if p.win == nil {
		lanzar()
		return
	}
	clave := "trash.purgeBodyFile"
	if it.Kind == "folder" {
		clave = "trash.purgeBodyFolder"
	}
	cuerpo := parrafo(p.variante(), p.tr.T(clave, i18n.Vars{"name": it.Name}))
	var d *ui.Dialogo
	d = ui.Confirmacion(p.tr.T("trash.purgeTitle", nil), p.tr.T("ui.cancel", nil),
		p.tr.T("trash.purge", nil), true, cuerpo,
		func() { d.Cerrar() },
		func() { d.Cerrar(); lanzar() })
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	d.Mostrar(p.win.Canvas())
}

// quitarDelServidor borra definitivamente del servidor una entrada no capturada
// (`Delete` + `Purge` por el cliente original, nunca por `WithPrivateData`).
func (p *Pantalla) quitarDelServidor(it api.ServerItem) {
	cli := p.clienteServidor()
	sv := p.sec.servidor
	if cli == nil || it.EnBoveda || esRaizServidor(it) {
		return
	}
	ctx, cancelar := context.WithTimeout(p.vida(), PlazoEliminar)
	defer cancelar()
	err := quitarEnServidor(ctx, cli, it)
	enHilo(func() {
		if p.cerrada.Load() {
			return
		}
		sv.Ocupado = ""
		if err != nil {
			p.avisarErrorPurga(it.Name, err)
			p.Repintar()
			return
		}
		p.avisar(ui.AvisoExito, p.tr.T("trash.purged", i18n.Vars{"name": it.Name}), "")
	})
	if err == nil && !p.cerrada.Load() {
		p.cargarServidor()
	}
}

func (p *Pantalla) avisarErrorPurga(nombre string, err error) {
	if m := motivo(err); m != "" {
		p.avisar(ui.AvisoPeligro, p.tr.T("trash.purgeDenied", i18n.Vars{"name": nombre}), m)
		return
	}
	p.avisar(ui.AvisoPeligro, p.tr.T("trash.purgeFailed", nil), "")
}

// quitarEnServidor mueve la entrada a la papelera del servidor y la purga de inmediato
// con el cliente original de la cuenta.
func quitarEnServidor(ctx context.Context, servidor *api.Drive, it api.ServerItem) error {
	if err := servidor.Delete(ctx, it.Clase(), it.ID); err != nil {
		return err
	}
	return servidor.Purge(ctx, it.Clase(), it.ID)
}

// importarDesdeServidor copia una entrada (fichero o árbol de carpeta) desde el cliente
// original de la cuenta (`servidor`) hacia la raíz de la bóveda (`boveda`), escogiendo
// un nombre libre si ya existe otro igual. Si falla a medias en una carpeta, limpia la
// copia incompleta en la bóveda y no toca el original en el servidor.
func importarDesdeServidor(ctx context.Context, servidor, boveda *api.Drive, it api.ServerItem) (int, error) {
	raiz, err := boveda.Root(ctx)
	if err != nil {
		return 0, err
	}
	hermanos, err := hijosEn(ctx, boveda, raiz.ID)
	if err != nil {
		return 0, err
	}
	nombre := nombreLibre(storage.FitDriveName(it.Name), nombresDe(hermanos))
	if it.Kind != "folder" {
		if err := copiarFicheroDesdeServidor(ctx, servidor, boveda, it.ID, raiz.ID, nombre, ""); err != nil {
			return 0, err
		}
		return 1, nil
	}
	dentro, err := recorrerArbolEn(ctx, servidor, it.ID)
	if err != nil {
		return 0, err
	}
	copia, err := boveda.CreateFolder(ctx, raiz.ID, nombre)
	if err != nil {
		return 0, err
	}
	ids := map[string]string{it.ID: copia.ID}
	subidos := 0
	for _, x := range dentro {
		if err = ctx.Err(); err != nil {
			break
		}
		if x.Carpeta {
			var f api.Folder
			if f, err = boveda.CreateFolder(ctx, ids[x.Padre], storage.FitDriveName(x.Nombre)); err != nil {
				break
			}
			ids[x.ID] = f.ID
			continue
		}
		if err = copiarFicheroDesdeServidor(ctx, servidor, boveda, x.ID, ids[x.Padre], storage.FitDriveName(x.Nombre), x.Tipo); err != nil {
			break
		}
		subidos++
	}
	if err != nil {
		limpiar, fin := context.WithTimeout(context.WithoutCancel(ctx), PlazoEliminar)
		defer fin()
		_ = boveda.Delete(limpiar, api.DriveFolder, copia.ID)
		return 0, err
	}
	return subidos, nil
}

// copiarFicheroDesdeServidor baja los bytes por el cliente original a un fichero temporal
// —para conocer su tamaño exacto antes de subirlo a la bóveda, que exige size >= 0— y lo
// sube a `boveda`.
func copiarFicheroDesdeServidor(ctx context.Context, servidor, boveda *api.Drive, idServidor, carpetaBoveda, nombre, tipo string) error {
	r, err := servidor.Download(ctx, idServidor)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp("", "sytue-boveda-*")
	if err != nil {
		_ = r.Close()
		return err
	}
	rutaTmp := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(rutaTmp) //nolint:gosec // G703: Fichero temporal propio creado por os.CreateTemp.
	}()
	n, copyErr := io.Copy(tmp, r)
	closeErr := r.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if strings.TrimSpace(tipo) == "" {
		tipo = TipoDe(nombre)
	}
	_, err = boveda.Upload(ctx, carpetaBoveda, nombre, tipo, tmp, n)
	return err
}

// hijosEn lista todas las páginas de una carpeta usando un cliente concreto (servidor o bóveda).
func hijosEn(ctx context.Context, cli *api.Drive, id string) ([]Elemento, error) {
	var out []Elemento
	vistos := map[string]bool{}
	for cursor := ""; ; {
		h, err := cli.Children(ctx, id, cursor)
		if err != nil {
			return nil, err
		}
		for _, el := range DeHijos(h) {
			if !vistos[el.ID] {
				vistos[el.ID] = true
				el.Padre = id
				out = append(out, el)
			}
		}
		if h.NextCursor == "" || h.NextCursor == cursor {
			return out, nil
		}
		cursor = h.NextCursor
	}
}

// recorrerArbolEn recorre una carpeta completa de arriba abajo con un cliente concreto.
func recorrerArbolEn(ctx context.Context, cli *api.Drive, id string) ([]Elemento, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	hijos, err := hijosEn(ctx, cli, id)
	if err != nil {
		return nil, err
	}
	var out []Elemento
	for _, el := range hijos {
		out = append(out, el)
		if !el.Carpeta {
			continue
		}
		dentro, err := recorrerArbolEn(ctx, cli, el.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, dentro...)
	}
	return out, nil
}
