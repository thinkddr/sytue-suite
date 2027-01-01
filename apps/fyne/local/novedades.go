// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/novedades"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// La actualización automática sin cuenta (`nucleo/local/novedades`): con ella lo dice el Hub, y
// aquí no hay Hub. Apagada de fábrica. Si la persona la enciende en Ajustes → Acerca de, se
// mira una vez al día con la app abierta y, si hay versión nueva, se baja, se comprueba su
// firma y se deja puesta sin cerrar nada: sale un aviso y un botón en la barra para volver a
// abrir la app ya, o se usa la próxima vez que se abra.
//
// Donde la app no se puede poner al día sola (novedades.SePone) el aviso y el botón llevan a la
// página de la versión, en el navegador.

// primeraMirada es lo que se espera al abrir (la app tiene cosas más urgentes que hacer), y
// entreMiradas, cada cuánto se comprueba si ya toca: el equipo puede haber estado suspendido.
// plazoDePoner acota la descarga, que son cientos de megas.
const (
	primeraMirada = 15 * time.Second
	entreMiradas  = time.Hour
	plazoDePoner  = time.Hour
)

// abiertaEn es cuándo se abrió este proceso: una versión puesta después aún no es la que corre.
var abiertaEn = time.Now()

// volverAAbrir es el del sistema; las pruebas lo cambian.
var volverAAbrir = escritorio.VolverAAbrir

// seOfrecenNovedades: en el escritorio con el instalador de la release. Un binario con varias
// apps dentro es de una tienda, que ya las pone al día.
func seOfrecenNovedades() bool { return novedades.SeOfrece() && len(appsDentro) == 0 }

// comun es un texto del catálogo común de la suite en el idioma de la app.
func (l *App) comun(clave string, vars i18n.Vars) string {
	t, err := i18n.New(l.Idioma(), i18n.Common()) // no Traductor, que apunta los catálogos de la app
	if err != nil {
		return clave
	}
	return t.T(clave, vars)
}

// nov es un texto de la actualización automática, con la versión si la lleva.
func (l *App) nov(c novedades.Clave, version ...any) string {
	return fmt.Sprintf(novedades.Texto(l.Idioma(), c), version...)
}

// seguirNovedades mira mientras la app esté abierta, si está encendido y toca. Y si otra app
// del equipo la puso al día, lo dice en la barra.
func (l *App) seguirNovedades() {
	if l.Novedades == nil || !seOfrecenNovedades() {
		return
	}
	ctx, parar := context.WithCancel(context.Background())
	l.AlCerrar(parar)
	go func() {
		reloj := time.NewTimer(primeraMirada)
		defer reloj.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-reloj.C:
			}
			if l.Novedades.Toca(time.Now()) {
				l.mirarNovedades(ctx, l.Red.Cliente(red.Novedades))
			}
			l.enseñarNovedad()
			reloj.Reset(entreMiradas)
		}
	}()
}

// mirarNovedades es la mirada de cada día.
func (l *App) mirarNovedades(ctx context.Context, cliente *http.Client) {
	actual := l.A.Metadata().Version
	version, err := l.buscarNovedad(ctx, cliente, actual)
	if err != nil || version == "" || l.Novedades.PorReabrir(actual, abiertaEn) == version {
		return
	}
	cuerpo, alPulsar := novedades.TxPublicada, l.abrirNovedades
	if l.Novedades.SePone() && l.Novedades.SeDejaPoner(version) {
		if err := l.ponerNovedad(ctx, cliente, version); err != nil {
			// La que no se deja poner tras varios intentos se avisa como donde no se pone; si
			// aún no está lista, o la está poniendo otra app, ya se verá.
			if errors.Is(err, novedades.ErrAunNo) || errors.Is(err, novedades.ErrOcupado) || l.Novedades.SeDejaPoner(version) {
				return
			}
		} else {
			cuerpo, alPulsar = novedades.TxPuesta, l.reabrir
		}
	}
	if l.Novedades.PorAvisar(version) {
		//nolint:contextcheck // el aviso del sistema no depende de la petición, y tiene su propio plazo
		l.avisar(l.comun("shell.update.available", i18n.Vars{"app": l.A.Metadata().Name}),
			l.nov(cuerpo, version), func() { fyne.Do(alPulsar) })
	}
}

func (l *App) buscarNovedad(ctx context.Context, cliente *http.Client, actual string) (string, error) {
	ctx, parar := context.WithTimeout(ctx, 30*time.Second)
	defer parar()
	version, err := l.Novedades.Buscar(ctx, cliente, actual)
	if err != nil {
		slog.Info("no se ha podido mirar si hay una versión nueva", "error", err)
	}
	return version, err
}

func (l *App) ponerNovedad(ctx context.Context, cliente *http.Client, version string) error {
	ctx, parar := context.WithTimeout(ctx, plazoDePoner)
	defer parar()
	err := l.Novedades.Poner(ctx, cliente, version, l.A.Metadata().Version)
	if err != nil {
		slog.Warn("no se ha podido poner la versión nueva", "version", version, "error", err)
	}
	return err
}

func (l *App) abrirNovedades() { _ = api.AbrirFuera(l.A, novedades.Pagina) }

// reabrir cierra la app, guardando lo que haya a medias, y la abre otra vez: ya con la
// versión nueva. Donde no se pueda abrir sola no se cierra.
func (l *App) reabrir() {
	ventana.Saliendo()(func() {
		if err := volverAAbrir(); err != nil {
			slog.Info("la app no se puede volver a abrir sola", "error", err)
			return
		}
		l.A.Quit()
	})
}

// novedad es lo que hay que hacer con la versión nueva: volver a abrir la app si ya está
// puesta, o ver su página. Sale de lo apuntado, sin conectarse a nada.
func (l *App) novedad() (rotulo string, hacer func()) {
	actual := l.A.Metadata().Version
	if v := l.Novedades.PorReabrir(actual, abiertaEn); v != "" {
		return l.nov(novedades.TxReabrir, v), l.reabrir
	}
	if v := l.Novedades.Pendiente(actual); v != "" && (!l.Novedades.SePone() || !l.Novedades.SeDejaPoner(v)) {
		return l.nov(novedades.TxVer, v), l.abrirNovedades
	}
	return "", nil
}

func (l *App) enseñarNovedad() {
	l.mu.Lock()
	f := l.alHaberNovedad
	l.mu.Unlock()
	if f != nil {
		fyne.Do(f)
	}
}

// BotonDeNovedades expone el botón de actualización de la barra para las apps que montan
// su propia barra (como el Hub local).
func (l *App) BotonDeNovedades(barra *fyne.Container) fyne.CanvasObject {
	return l.botonDeNovedades(barra)
}

// botonDeNovedades es el de la barra: escondido mientras no haya una versión nueva. Al salir
// se refresca la barra y no él: Fyne no sabe en qué ventana está lo que nació escondido, y su
// Refresh no repinta nada (visto en una ventana real el 2026-12-29).
func (l *App) botonDeNovedades(barra *fyne.Container) fyne.CanvasObject {
	hueco := container.NewStack()
	hueco.Hide()
	if l.Novedades == nil || !seOfrecenNovedades() {
		return hueco
	}
	poner := func() {
		rotulo, hacer := l.novedad()
		if rotulo == "" {
			hueco.Hide()
			barra.Refresh()
			return
		}
		hueco.Objects = []fyne.CanvasObject{BotonDeBarra(rotulo, iconos.Descargar, hacer)}
		hueco.Show()
		barra.Refresh()
	}
	l.mu.Lock()
	l.alHaberNovedad = poner
	l.mu.Unlock()
	poner()
	return hueco
}

// ajustesNovedades es lo de Ajustes → Acerca de: encenderlo, y buscar y poner ahora. nil donde
// las versiones las pone una tienda.
func (l *App) ajustesNovedades(w fyne.Window) fyne.CanvasObject {
	if l.Novedades == nil || !seOfrecenNovedades() {
		return nil
	}
	sePone := l.Novedades.SePone()
	rotulo, explicacion := novedades.TxAvisar, novedades.TxAvisarAyuda
	if sePone {
		rotulo, explicacion = novedades.TxSola, novedades.TxSolaAyuda
	}
	nombre, actual := l.A.Metadata().Name, l.A.Metadata().Version
	resultado := ayuda("")
	resultado.Hide()
	accion := widget.NewButton("", nil)
	accion.Hide()
	decir := func(texto, boton string, hacer func()) {
		resultado.SetText(texto)
		resultado.Show()
		accion.SetText(boton)
		accion.OnTapped = hacer
		if hacer == nil {
			accion.Hide()
		} else {
			accion.Show()
		}
	}
	var buscar *widget.Button
	// El gesto vale para esta vez, aunque la actualización automática siga apagada.
	trabajar := func(f func() func()) {
		buscar.Disable()
		accion.Disable()
		go func() {
			pintar := f()
			fyne.Do(func() {
				buscar.Enable()
				accion.Enable()
				pintar()
			})
		}()
	}
	reabrir := func(version string) {
		decir(l.nov(novedades.TxPuesta, version), l.nov(novedades.TxReabrir, version), l.reabrir)
	}
	hay := func(version string) {
		texto := l.comun("shell.update.available", i18n.Vars{"app": nombre})
		ver := l.nov(novedades.TxVer, version)
		if !sePone {
			decir(texto, ver, l.abrirNovedades)
			return
		}
		decir(texto, l.comun("shell.update.install", i18n.Vars{"version": version}), func() {
			resultado.SetText(l.nov(novedades.TxBajando, version))
			trabajar(func() func() {
				err := l.ponerNovedad(context.Background(), l.Red.Puntual(red.Novedades, ""), version)
				l.enseñarNovedad()
				if err != nil {
					return func() { decir(l.nov(novedades.TxNoSePuso), ver, l.abrirNovedades) }
				}
				return func() { reabrir(version) }
			})
		})
	}
	buscar = widget.NewButton(l.comun("shell.update.check", nil), func() {
		trabajar(func() func() {
			version, err := l.buscarNovedad(context.Background(), l.Red.Puntual(red.Novedades, ""), actual)
			switch {
			case err != nil:
				return func() { decir(l.nov(novedades.TxNoSeSabe), "", nil) }
			case version == "":
				return func() { decir(l.comun("shell.update.upToDate", i18n.Vars{"app": nombre}), "", nil) }
			}
			return func() { hay(version) }
		})
	})
	if v := l.Novedades.PorReabrir(actual, abiertaEn); v != "" {
		reabrir(v)
	} else if v := l.Novedades.Pendiente(actual); v != "" {
		hay(v)
	}
	encender := widget.NewCheck(l.nov(rotulo), nil)
	encender.SetChecked(l.Novedades.Encendido())
	encender.OnChanged = func(si bool) {
		l.Fallo(w, l.Novedades.Encender(si))
		l.enseñarNovedad()
	}
	return container.NewVBox(encender, ayuda(l.nov(explicacion)), container.NewHBox(buscar, accion), resultado)
}
