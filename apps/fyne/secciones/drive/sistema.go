// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"errors"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

type configSistema struct {
	tr                *i18n.Translator
	activo            func() bool
	poner             func(bool) error
	abrir             func() error
	pideVolverAEntrar func() bool
	reidentificar     func(context.Context) error
	alHilo            func(func())
}

type dialogoSistema struct {
	cfg             configSistema
	enHilo          func(func())
	dialogo         *ui.Dialogo
	control         *ui.Conmutador
	abrir           *ui.Boton
	errorTexto      *ui.Parrafo
	reauthCaja      *fyne.Container
	reauthTexto     *ui.Parrafo
	reauthBoton     *ui.Boton
	guardando       bool
	reidentificando bool
	pendienteAbrir  bool
	pendientePoner  bool
}

// La integración está encendida al entrar. Este control sólo permite retirarla o
// recuperarla: el dominio, la dirección y la credencial los obtiene la propia app.
// Si Sytue ID pide volver a identificarse para crear la contraseña de aplicación de este
// equipo (app_password_reauth, D21), enseña «Volver a entrar» y reintenta al volver.
func configurarSistema(s *sesion.Suite, tr *i18n.Translator, w fyne.Window, abrirSistema func() error, pideVolverAEntrar func() bool) {
	ds := nuevoDialogoSistema(configSistema{
		tr:                tr,
		activo:            s.DriveEnSistema,
		poner:             s.PonerDriveEnSistema,
		abrir:             abrirSistema,
		pideVolverAEntrar: pideVolverAEntrar,
		reidentificar:     s.Reidentificar,
	})
	ds.dialogo.Mostrar(w.Canvas())
}

func nuevoDialogoSistema(cfg configSistema) *dialogoSistema {
	enHilo := cfg.alHilo
	if enHilo == nil {
		enHilo = fyne.Do
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ds := &dialogoSistema{cfg: cfg, enHilo: enHilo}
	ds.control = ui.NuevoConmutador(cfg.tr.T("nav.connectDevices", nil), ds.alCambiar)
	ds.control.Encendido = cfg.activo != nil && cfg.activo()
	ds.errorTexto = ui.NuevoParrafo("", tema.TextoSM, ui.Normal, "danger-text", v)
	ds.errorTexto.Hide()
	ds.reauthTexto = ui.NuevoParrafo(cfg.tr.T("vault.releaseSignIn", nil), tema.TextoSM, ui.Normal, "text-muted", v)
	ds.reauthBoton = ui.NuevoBoton(cfg.tr.T("session.signInAgain", nil), ds.alReidentificar).Con(ui.Primario, ui.TallaSM)
	ds.reauthCaja = container.New(ui.Columna{Hueco: tema.Espacio(2)}, ds.reauthTexto, ds.reauthBoton)
	if !ds.pideAhora() {
		ds.reauthCaja.Hide()
	}
	ds.abrir = ui.NuevoBoton(cfg.tr.T("files.open", i18n.Vars{"name": "Sytue Drive"}), ds.alAbrir)
	ds.abrir.Inerte = !ds.control.Encendido
	ds.dialogo = ui.NuevoDialogo("Sytue Drive", container.New(ui.Columna{Hueco: tema.Espacio(3)}, ds.control, ds.reauthCaja, ds.errorTexto))
	ds.dialogo.Talla = ui.DialogoSM
	ds.dialogo.Pie = ds.abrir
	return ds
}

func (ds *dialogoSistema) pideAhora() bool {
	return ds.cfg.reidentificar != nil && ds.cfg.pideVolverAEntrar != nil && ds.cfg.pideVolverAEntrar()
}

func (ds *dialogoSistema) mostrarReauth(si bool) {
	if si && ds.cfg.reidentificar != nil {
		ds.reauthCaja.Show()
	} else {
		ds.reauthCaja.Hide()
	}
	ds.reauthCaja.Refresh()
	ds.dialogo.Recolocar()
}

func (ds *dialogoSistema) mostrarErrorConexion() {
	ds.errorTexto.Texto = ds.cfg.tr.T("error.connection", nil)
	ds.errorTexto.Show()
	ds.errorTexto.Refresh()
}

func (ds *dialogoSistema) alAbrir() {
	if ds.cfg.abrir == nil {
		return
	}
	go func() {
		err := ds.cfg.abrir()
		ds.enHilo(func() {
			if err == nil {
				ds.pendienteAbrir = false
				ds.errorTexto.Hide()
				ds.mostrarReauth(ds.pideAhora())
				return
			}
			if api.PideVolverAEntrar(err) && ds.cfg.reidentificar != nil {
				ds.pendienteAbrir = true
				ds.errorTexto.Hide()
				ds.mostrarReauth(true)
				return
			}
			slog.Warn("drive: no se pudo abrir la integración del sistema", "error", err)
			ds.mostrarErrorConexion()
		})
	}()
}

func (ds *dialogoSistema) alReidentificar() {
	if ds.reidentificando || ds.cfg.reidentificar == nil {
		return
	}
	ds.reidentificando = true
	ds.reauthBoton.Cargando = true
	ds.reauthBoton.Inerte = true
	ds.reauthBoton.Refresh()
	ds.errorTexto.Hide()
	reintentarPoner, reintentarAbrir := ds.pendientePoner, ds.pendienteAbrir
	go func() {
		err := ds.cfg.reidentificar(context.Background())
		if err == nil {
			if reintentarPoner && ds.cfg.poner != nil {
				err = ds.cfg.poner(true)
			} else if reintentarAbrir && ds.cfg.abrir != nil {
				err = ds.cfg.abrir()
			}
		}
		actual := ds.cfg.activo != nil && ds.cfg.activo()
		pide := ds.pideAhora()
		ds.enHilo(func() {
			ds.reidentificando = false
			ds.reauthBoton.Cargando = false
			ds.reauthBoton.Inerte = false
			ds.reauthBoton.Refresh()
			ds.control.Encendido = actual
			ds.abrir.Inerte = !actual
			ds.abrir.Refresh()
			switch {
			case err == nil:
				ds.pendientePoner, ds.pendienteAbrir = false, false
				ds.errorTexto.Hide()
				ds.mostrarReauth(pide)
			case api.PideVolverAEntrar(err):
				ds.errorTexto.Hide()
				ds.mostrarReauth(true)
			case errors.Is(err, sesion.ErrYaEntrando):
				ds.mostrarReauth(true)
			default:
				ds.mostrarErrorConexion()
				ds.mostrarReauth(pide || reintentarPoner || reintentarAbrir)
			}
		})
	}()
}

func (ds *dialogoSistema) alCambiar(encendido bool) {
	if ds.guardando || ds.cfg.poner == nil {
		return
	}
	ds.guardando = true
	ds.control.Disable()
	ds.abrir.Inerte = true
	ds.abrir.Refresh()
	go func() {
		err := ds.cfg.poner(encendido)
		actual := ds.cfg.activo != nil && ds.cfg.activo()
		pide := ds.pideAhora()
		ds.enHilo(func() {
			ds.guardando = false
			ds.control.Encendido = actual
			ds.control.Enable()
			ds.abrir.Inerte = !actual
			ds.abrir.Refresh()
			switch {
			case err == nil:
				ds.pendientePoner = false
				ds.errorTexto.Hide()
				ds.mostrarReauth(pide)
			case api.PideVolverAEntrar(err) && ds.cfg.reidentificar != nil:
				ds.pendientePoner = encendido
				ds.errorTexto.Hide()
				ds.mostrarReauth(true)
			default:
				ds.mostrarErrorConexion()
				slog.Warn("drive: no se pudo guardar la integración del sistema", "error", err)
			}
		})
	}()
}
