// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"cmp"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Conexiones de SOLO LECTURA de una base (DialogoConexiones.tsx), solo para el propietario:
// conceder a otro producto la lectura de la tabla abierta o de una de sus vistas, ver quién
// lee y cuánto, cambiar el token y revocar. El token se enseña una vez.

// productos son los nombres de los consumidores: son marca y no se traducen.
var productos = map[string]string{"calcus": "Sytue Calcus", "drive": "Sytue Drive", "erp": "SyERP", "web": "Sytue Web"}

// Los topes de una conexión: el `maxLength` de su nombre y los días que admite el servicio.
const (
	maxNombreConexion = 120
	maxDiasConexion   = 365
)

type formConexiones struct {
	p          *Pantalla
	baseID     string
	tabla      api.BasesTable
	vistas     []api.BasesView
	d          *ui.Dialogo
	conexiones []api.BasesConnection

	nombre, dias        *ui.Entrada
	consumidor, alcance *ui.Selector
	crear               *ui.Boton

	token, fallo     string
	copiado, ocupado bool
}

// dialogoConexiones abre «Conexiones de solo lectura» de la tabla abierta.
func (p *Pantalla) dialogoConexiones() *formConexiones {
	b := p.abierta
	tabla := b.tabla()
	if tabla == nil || p.svc == nil {
		return nil
	}
	f := &formConexiones{p: p, baseID: b.ID, tabla: *tabla}
	alcances := []string{p.t("conn.scopeTable", i18n.Vars{"table": tabla.Name})}
	for _, v := range b.Vistas {
		if v.Kind != "form" { // un formulario pide datos, no los enseña
			f.vistas = append(f.vistas, v)
			alcances = append(alcances, p.t("conn.scopeView", i18n.Vars{"view": v.Name}))
		}
	}
	nombres := make([]string, len(api.BasesConsumers))
	for i, c := range api.BasesConsumers {
		nombres[i] = productos[c]
	}
	f.nombre, f.dias = ui.NuevaEntrada(""), ui.NuevaEntrada("")
	f.nombre.Rotulo, f.dias.Rotulo = p.t("conn.name"), p.t("conn.days")
	f.dias.PonerTexto("90")
	f.consumidor, f.alcance = ui.NuevoSelector(nombres, nil), ui.NuevoSelector(alcances, nil)
	f.consumidor.Rotulo, f.alcance.Rotulo = p.t("conn.consumer"), p.t("conn.scope")
	f.crear = ui.NuevoBoton(p.t("conn.create"), f.crearConexion)
	f.nombre.AlCambiar(func(string) { f.ajustar() })
	f.d = ui.NuevoDialogo(p.t("conn.title"), container.New(ui.Columna{})).Con(ui.DialogoLG, nil)
	f.d.RotuloCerrar = p.t("ui.close")
	f.rehacer()
	f.d.Mostrar(p.ventana.Canvas())
	f.cargar()
	return f
}

func (f *formConexiones) ajustar() {
	n := len([]rune(strings.TrimSpace(f.nombre.Texto())))
	f.crear.Inerte = f.ocupado || n == 0 || n > maxNombreConexion
	f.crear.Refresh()
}

// hacer lanza una petición y, si sale bien, vuelve a pedir la lista. `token` es el que trae
// la respuesta, si trae alguno: es la única vez que se ve.
func (f *formConexiones) hacer(pedir func() (token string, err error), despues func()) {
	if f.ocupado {
		return
	}
	p := f.p
	f.ocupado, f.fallo = true, ""
	f.rehacer()
	p.fondo(func() {
		token, err := pedir()
		var lista []api.BasesConnection
		var errLista error
		if err == nil {
			ctx, cancelar := p.ctx()
			defer cancelar()
			lista, errLista = p.svc.ListConnections(ctx, f.baseID)
		}
		enHilo(func() {
			f.ocupado = false
			if err == nil {
				// El token se enseña aunque la lista no llegue: no se puede volver a pedir.
				f.token, f.copiado = token, false
				if despues != nil {
					despues()
				}
			}
			if errLista == nil && err == nil {
				f.conexiones = lista
			}
			if e := cmp.Or(err, errLista); e != nil {
				f.fallo = p.mensajeDeError(e)
			}
			f.rehacer()
		})
	})
}

func (f *formConexiones) cargar() { f.hacer(func() (string, error) { return "", nil }, nil) }

func (f *formConexiones) crearConexion() {
	p := f.p
	nombre := strings.TrimSpace(f.nombre.Texto())
	dias, err := strconv.Atoi(strings.TrimSpace(f.dias.Texto()))
	consumidor := api.BasesConsumers[f.consumidor.Elegida]
	switch {
	case nombre == "":
		return
	case err != nil || dias < 1 || dias > maxDiasConexion:
		f.fallo = p.t("conn.daysInvalid")
	case consumidor != "calcus" && f.alcance.Elegida == 0:
		// Solo Calcus lee una tabla entera; el servicio lo vuelve a exigir.
		f.fallo = p.t("conn.consumerNeedsView")
	default:
		nueva := api.BasesNewConnection{Name: nombre, Days: dias, Consumer: consumidor}
		if i := f.alcance.Elegida; i > 0 {
			nueva.ViewID = f.vistas[i-1].ID
		}
		f.hacer(func() (string, error) {
			ctx, cancelar := p.ctx()
			defer cancelar()
			c, err := p.svc.CreateConnection(ctx, f.tabla.ID, nueva)
			return c.Token, err
		}, func() { f.nombre.PonerTexto("") })
		return
	}
	f.rehacer()
}

// rotar pregunta antes: quien lee con el token de ahora se queda fuera al instante.
func (f *formConexiones) rotar(id string) {
	p := f.p
	p.confirmar(p.t("conn.rotateConfirm"), p.t("conn.rotate"), func() {
		f.hacer(func() (string, error) {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.RotateConnection(ctx, id)
		}, nil)
	})
}

func (f *formConexiones) revocar(id string) {
	p := f.p
	f.hacer(func() (string, error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		return "", p.svc.RevokeConnection(ctx, id)
	}, nil)
}

// estadoDeConexion dice cómo está: revocada, caducada o activa.
func estadoDeConexion(c api.BasesConnection, ahora time.Time) string {
	switch {
	case c.RevokedAt != nil:
		return "revoked"
	case !c.ExpiresAt.After(ahora):
		return "expired"
	}
	return "active"
}

func (f *formConexiones) rehacer() {
	p := f.p
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := ui.AnchoCuerpoTalla(ui.DialogoLG, p.tam)
	parrafo := func(texto, token string) fyne.CanvasObject {
		return ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, token, v).A(ancho)
	}
	alcance := ui.GrupoCampo(p.t("conn.scope"), false, f.alcance, "", "")
	dias := ui.GrupoCampo(p.t("conn.days"), false, f.dias, "", "")
	formulario := []fyne.CanvasObject{
		ui.GrupoCampo(p.t("conn.name"), true, f.nombre, "", ""),
		ui.GrupoCampo(p.t("conn.consumer"), false, f.consumidor, "", ""),
	}
	// `flex flex-wrap items-end`: en un teléfono, uno debajo de otro.
	if p.tam.Width > 0 && p.tam.Width < ui.CorteSM {
		formulario = append(formulario, alcance, dias, container.New(ui.Fila{}, f.crear))
	} else {
		formulario = append(formulario, container.New(extremos{Hueco: tema.Espacio(3)}, alcance, dias, f.crear))
	}
	hijos := []fyne.CanvasObject{parrafo(p.t("conn.help"), "text-muted"), container.New(ui.Columna{Hueco: tema.Espacio(3)}, formulario...)}
	if f.token != "" {
		hijos = append(hijos, f.objetoToken(parrafo(p.t("conn.once"), "text")))
	}
	if f.fallo != "" {
		hijos = append(hijos, parrafo(f.fallo, "danger-text"))
	}
	if len(f.conexiones) == 0 && !f.ocupado && f.fallo == "" {
		hijos = append(hijos, parrafo(p.t("conn.none"), "text-muted"))
	}
	for i, c := range f.conexiones {
		if i > 0 {
			hijos = append(hijos, ui.NuevoSeparadorMenu())
		}
		hijos = append(hijos, f.filaConexion(c, ancho, v))
	}
	f.d.CambiarCuerpo(container.New(ui.Columna{Hueco: tema.Espacio(4)}, hijos...))
	f.ajustar()
}

// objetoToken es el token recién creado, que no se puede volver a leer.
func (f *formConexiones) objetoToken(aviso fyne.CanvasObject) fyne.CanvasObject {
	p := f.p
	campo := ui.NuevaEntrada("")
	campo.Rotulo = p.t("conn.token")
	campo.PonerTexto(f.token)
	campo.SoloLectura(true)
	copiar := p.t("conn.copy")
	if f.copiado {
		copiar = p.t("conn.copied")
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, aviso,
		container.New(extremos{Hueco: tema.Espacio(2), Centro: true}, campo, botonSM(copiar, ui.Fantasma, func() {
			f.copiado = ui.Copiar(fyne.CurrentApp().Clipboard(), f.token)
			f.rehacer()
		})))
}

// filaConexion es el nombre con su producto y su estado, el uso debajo y, si sigue activa,
// «Token nuevo» y «Revocar», que bajan de línea si no caben.
func (f *formConexiones) filaConexion(c api.BasesConnection, ancho float32, v tema.Variante) fyne.CanvasObject {
	p := f.p
	fecha := func(t time.Time) i18n.Vars { return i18n.Vars{"date": i18n.FormatDate(p.tr.Locale(), t.Local())} }
	estado, tono := estadoDeConexion(c, time.Now()), ui.InsigniaNeutra
	if estado == "active" {
		tono = ui.InsigniaExito
	}
	uso := p.t("conn.never")
	if c.LastReadAt != nil {
		uso = p.t("conn.reads", i18n.Vars{"n": c.Reads}) + " · " + p.t("conn.lastRead", fecha(*c.LastReadAt))
	}
	nombre := ui.NuevoParrafo(c.Name, tema.TextoSM, ui.SemiNegrita, "text", v).
		A(min(ui.Medir(c.Name, tema.TextoSM, ui.SemiNegrita).Width+1, ancho)).Recortado(2)
	cabeza := container.New(ui.Flujo{Hueco: tema.Espacio(2), Ancho: ancho}, nombre,
		ui.NuevaInsignia(cmp.Or(productos[c.Consumer], c.Consumer), ui.InsigniaNeutra),
		ui.NuevaInsignia(p.t("conn.state."+estado), tono))
	fila := []fyne.CanvasObject{cabeza, ui.NuevoParrafo(
		p.t("conn.version", i18n.Vars{"n": c.Version})+" · "+p.t("conn.expires", fecha(c.ExpiresAt))+" · "+uso,
		tema.TextoSM, ui.Normal, "text-muted", v).A(ancho)}
	if estado == "active" {
		rotar := botonSM(p.t("conn.rotate"), ui.Fantasma, func() { f.rotar(c.ID) })
		revocar := botonSM(p.t("conn.revoke"), ui.Fantasma, func() { f.revocar(c.ID) })
		rotar.Inerte, revocar.Inerte = f.ocupado, f.ocupado
		fila = append(fila, container.New(ui.Flujo{Hueco: tema.Espacio(2), Ancho: ancho}, rotar, revocar))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, fila...)
}
