// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sincuenta

import (
	"errors"
	"log/slog"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Varias apps sin cuenta en un binario
//
// En las tiendas de Apple Sytue One y Sytue Mail llevan otras apps dentro (LEEME.md). Sin
// cuenta, cada una es su `local/apps/<app>` entera, que se cree sola en el proceso: crea su
// ventana, corre su bucle y se queda con lo que Fyne solo le da a uno (el ciclo de vida, los
// enlaces que llegan). Aquí se le da a cada una un apoderado de la app de Fyne que se lo
// guarda, y la casa reparte lo de verdad. Las ventanas sí son de verdad, una por app.
//
// En el Mac hay tantas abiertas como se quiera. En el teléfono Fyne solo enseña la última que
// se abrió y no sabe traer otra delante, así que encima de la principal hay una como mucho:
// abrir otra cierra antes la que estaba, como la cierra la persona, con lo que guarde al
// cerrarse. La principal está siempre: cerrarla cierra antes las demás.

// casa es el binario con sus apps.
type casa struct {
	movil  bool
	orden  []*vecina // la principal, la primera
	encima *vecina   // la última que se abrió y sigue abierta, aparte de la principal
	// alSalir es lo que la principal hace antes de salir (ventana.AntesDeSalir), que cada app
	// que se abre pisa.
	alSalir func(seguir func())

	mu         sync.Mutex
	arrancada  bool
	pendientes []*url.URL
}

// vecina es una de sus apps, y el apoderado de la app de Fyne que recibe.
type vecina struct {
	fyne.App
	casa   *casa
	app    App
	ciclo  cicloDe
	enlace func(*url.URL)
	w      *ventanaDe // nil si no está abierta
	// luego es lo que espera a que esta se cierre.
	luego func()
}

// App es una de las apps de un binario que lleva varias.
type App struct {
	Producto string
	Marca    iconos.Producto
	// Ejecutar es la app entera (`local/apps/<app>`); sin ella, no entra en el reparto.
	Ejecutar func(fyne.App) error
}

// CorrerVarias es [Correr] para un binario con varias apps: la primera es la principal.
func CorrerVarias(a fyne.App, apps ...App) bool {
	escritorio.EsperarRelevo()
	if len(apps) == 0 || apps[0].Ejecutar == nil || !Toca() {
		return false
	}
	espacio.Incrustar()
	principal = apps[0].Producto
	local.PonerWidgets(publicarWidget)
	c := nuevaCasa(a, local.Tactil(), apps...)
	if err := c.orden[0].ejecutar(); err != nil {
		slog.Error("sincuenta: la app no se pudo abrir sin cuenta", "app", apps[0].Producto, "error", err)
		enseñarFallo(a, err)
	}
	return true
}

// nuevaCasa prepara el reparto; aún no corre ninguna.
func nuevaCasa(a fyne.App, movil bool, apps ...App) *casa {
	c := &casa{movil: movil}
	for _, app := range apps {
		if app.Ejecutar != nil {
			c.orden = append(c.orden, &vecina{App: a, casa: c, app: app})
		}
	}
	dentro := make([]local.AppDentro, 0, len(c.orden))
	for _, v := range c.orden {
		dentro = append(dentro, local.AppDentro{Marca: v.app.Marca, Abrir: func(enlace string) error { return c.abrirEnlace(v, enlace) }})
	}
	local.PonerAppsDentro(dentro)
	api.FormatosOffice = true
	api.EnElConjunto = c.reparte
	if r, ok := a.(fyne.URLHandler); ok {
		r.SetOnOpenURL(c.llega)
	}
	ciclo := a.Lifecycle()
	ciclo.SetOnStarted(func() {
		c.todas(func(d *cicloDe) func() { return d.empezar })
		c.mu.Lock()
		c.arrancada = true
		pendientes := c.pendientes
		c.pendientes = nil
		c.mu.Unlock()
		for _, u := range pendientes {
			c.llegaAhora(u)
		}
	})
	ciclo.SetOnStopped(func() { c.todas(func(d *cicloDe) func() { return d.parar }) })
	ciclo.SetOnEnteredForeground(func() { c.todas(func(d *cicloDe) func() { return d.entrar }) })
	ciclo.SetOnExitedForeground(func() { c.todas(func(d *cicloDe) func() { return d.salir }) })
	return c
}

// ejecutar corre su app. La principal no vuelve hasta que se cierra; las demás, en cuanto
// han puesto su ventana.
func (v *vecina) ejecutar() error {
	var a fyne.App = v
	if b, ok := v.App.(desktop.App); ok && v.principal() {
		a = conBandeja{v, b} // el Hub se queda en la barra de menús
	}
	return v.app.Ejecutar(a)
}

func (v *vecina) principal() bool { return v == v.casa.orden[0] }

func (c *casa) de(producto string) *vecina {
	if i := slices.IndexFunc(c.orden, func(v *vecina) bool { return v.app.Producto == producto }); i >= 0 {
		return c.orden[i]
	}
	return nil
}

func (c *casa) todas(cual func(*cicloDe) func()) {
	for _, v := range c.orden {
		if f := cual(&v.ciclo); v.w != nil && f != nil {
			f()
		}
	}
}

// reparte es api.EnElConjunto: un enlace a una de las apps de dentro la abre aquí.
// Puede llegar desde una gorutina de fondo (p. ej. ERP abriendo CertiPDF): se despacha
// en el hilo de la interfaz.
func (c *casa) reparte(u *url.URL) bool {
	if u == nil {
		return false
	}
	v := c.de(strings.TrimPrefix(u.Scheme, api.Esquema("")))
	if v == nil {
		return false
	}
	fyne.Do(func() { c.abrir(v, u) })
	return true
}

// llega es un enlace o un fichero que trae el sistema: a la app de su esquema o de su
// formato y, si no es de ninguna, a la principal. Si llega antes de que la principal
// arranque en frío, espera a OnStarted para no reentrarse ni perderse.
func (c *casa) llega(u *url.URL) {
	if u == nil {
		return
	}
	c.mu.Lock()
	if !c.arrancada {
		c.pendientes = append(c.pendientes, u)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	fyne.Do(func() { c.llegaAhora(u) })
}

func (c *casa) llegaAhora(u *url.URL) {
	if u == nil {
		return
	}
	if v := c.de(strings.TrimPrefix(u.Scheme, api.Esquema(""))); v != nil {
		c.abrir(v, u)
		return
	}
	if u.Scheme == "file" || u.Scheme == "content" {
		if p, ok := api.AppQueAbre(path.Base(u.Path)); ok && c.de(p) != nil {
			c.abrir(c.de(p), u)
			return
		}
	}
	c.abrir(c.orden[0], u)
}

func (c *casa) abrirEnlace(v *vecina, enlace string) error {
	if enlace == "" {
		c.abrir(v, nil)
		return nil
	}
	u, err := url.Parse(enlace)
	if err == nil {
		c.abrir(v, u)
	}
	return err
}

// abrir abre la app, o trae la que ya está, y le da el enlace.
func (c *casa) abrir(v *vecina, u *url.URL) {
	if c.movil && c.encima != nil && c.encima != v {
		c.encima.cerrarse(func() { c.abrir(v, u) })
		return
	}
	if v.w == nil {
		if c.alSalir == nil {
			c.alSalir = ventanas.Saliendo()
		}
		err := v.ejecutar()
		if errors.Is(err, local.ErrOtraCopia) {
			return // la de Sytue Office ya está abierta y se ha traído delante
		}
		if err != nil {
			slog.Error("sincuenta: la app no se pudo abrir sin cuenta", "app", v.app.Producto, "error", err)
			// Contacts crea su ventana antes de abrir la libreta. Si falla,
			// cerrarla también debe retirar c.encima y su ciclo de vida:
			// el siguiente cambio de app en el móvil intentaría cerrarla de nuevo.
			if v.w != nil {
				v.w.Close()
			} else {
				c.cerrada(v)
			}
			ventanaDeFallo(c.orden[0].App, err).Show()
			return
		}
		// Cada app apunta lo suyo al abrirse; aquí se sale cerrando todas.
		ventanas.AntesDeSalir(func(seguir func()) { c.cerrarLasDeEncima(func() { c.alSalir(seguir) }) })
	} else if !c.movil {
		v.w.Show()
		v.w.RequestFocus()
	}
	if u != nil && v.enlace != nil {
		v.enlace(u)
	}
}

// cerrarse la cierra como lo haría la persona —con lo que guarde o pregunte antes— y, ya
// cerrada, hace `luego`. Si la persona decide no cerrarla, se queda.
func (v *vecina) cerrarse(luego func()) {
	v.luego = luego
	if v.w.antes != nil {
		v.w.antes()
		return
	}
	v.w.Close()
}

// cerrarLasDeEncima cierra una a una las que hay además de la principal, y sigue.
func (c *casa) cerrarLasDeEncima(seguir func()) {
	for _, v := range c.orden[1:] {
		if v.w != nil {
			v.cerrarse(func() { c.cerrarLasDeEncima(seguir) })
			return
		}
	}
	seguir()
}

// cerrada: la ventana de v ya no está. Volver a abrirla es empezar de nuevo.
func (c *casa) cerrada(v *vecina) {
	luego := v.luego
	v.w, v.luego, v.enlace, v.ciclo = nil, nil, nil, cicloDe{}
	if c.encima == v {
		c.encima = nil
	}
	if luego != nil {
		// Fyne aún está cerrando esta: lo siguiente, en la vuelta que viene.
		fyne.Do(luego)
	}
}

// Metadata es la del binario con el nombre de esta app: es el título de su ventana.
func (v *vecina) Metadata() fyne.AppMetadata {
	m := v.App.Metadata()
	if !v.principal() {
		m.Name = v.app.Marca.Nombre()
		// La vuelta de un alta en el navegador entra por el esquema de cada una.
		m.Custom = map[string]string{"esquema": api.Esquema(v.app.Producto)}
	}
	return m
}

// NewWindow da la primera ventana de la app envuelta, para saber cuándo se cierra; las
// demás que abra (presentar en Diapos) son ventanas sin más.
func (v *vecina) NewWindow(titulo string) fyne.Window {
	w := v.App.NewWindow(titulo)
	if v.w != nil {
		return w
	}
	esta := &ventanaDe{Window: w, v: v}
	v.w = esta
	var dada fyne.Window = esta
	if n, ok := w.(nativa); ok {
		dada = ventanaDeEscritorio{esta, n}
	}
	if !v.principal() {
		v.casa.encima = v
	}
	w.SetCloseIntercept(esta.gestoDeCerrar)
	w.SetOnClosed(func() {
		if esta.alCerrar != nil {
			esta.alCerrar()
		}
		ventanas.Cerrada(dada)
		v.casa.cerrada(v)
	})
	return dada
}

// SetOnOpenURL guarda quién atiende sus enlaces.
func (v *vecina) SetOnOpenURL(f func(*url.URL)) { v.enlace = f }

// Lifecycle es el suyo: la casa lo reparte.
func (v *vecina) Lifecycle() fyne.Lifecycle { return &v.ciclo }

// Run corre el bucle una vez: lo pide la principal.
func (v *vecina) Run() {
	if v.principal() {
		v.App.Run()
	}
}

// Quit cierra el binario entero, y antes las que haya encima, con lo que guarden.
func (v *vecina) Quit() { v.casa.cerrarLasDeEncima(v.App.Quit) }

// conBandeja es el apoderado de la principal, que además se queda en la bandeja.
type conBandeja struct {
	*vecina
	desktop.App
}

// cicloDe guarda lo que una app pide saber de su ciclo de vida.
type cicloDe struct{ empezar, parar, entrar, salir func() }

func (d *cicloDe) SetOnStarted(f func())           { d.empezar = f }
func (d *cicloDe) SetOnStopped(f func())           { d.parar = f }
func (d *cicloDe) SetOnEnteredForeground(f func()) { d.entrar = f }
func (d *cicloDe) SetOnExitedForeground(f func())  { d.salir = f }

// ventanaDe es la ventana de una de las apps. Todo pasa a la de verdad menos cerrarla.
type ventanaDe struct {
	fyne.Window
	v        *vecina
	antes    func() // lo que la app hace con el gesto de cerrar
	alCerrar func()
}

func (w *ventanaDe) SetCloseIntercept(f func()) { w.antes = f }

func (w *ventanaDe) SetOnClosed(f func()) { w.alCerrar = f }

// gestoDeCerrar es el de la persona: lo que la app haga con él (el Hub se esconde en la barra
// de menús, Docus guarda) o, si no hace nada, cerrarse. Lo que esperara a un cierre que no
// llegó a ser ya no vale.
func (w *ventanaDe) gestoDeCerrar() {
	w.v.luego = nil
	if w.antes != nil {
		w.antes()
		return
	}
	w.Close()
}

// Close de la principal se lleva el binario: antes se cierran las demás.
func (w *ventanaDe) Close() {
	if w.v.principal() {
		w.v.casa.cerrarLasDeEncima(w.Window.Close)
		return
	}
	w.Window.Close()
}

// ShowAndRun de la principal es el de Fyne. Las demás solo se enseñan —el bucle ya corre— y
// arrancan aquí.
func (w *ventanaDe) ShowAndRun() {
	if w.v.principal() {
		w.Window.ShowAndRun()
		return
	}
	w.Show()
	if f := w.v.ciclo.empezar; f != nil {
		f()
	}
}

// DeApp es de qué app es la ventana, para que cada una recuerde su sitio (ventana.Recordar):
// las preferencias son del binario. La principal conserva el suyo.
func (w *ventanaDe) DeApp() string {
	if w.v.principal() {
		return ""
	}
	return w.v.app.Producto
}

// nativa es lo que `ventana` y `soltar` le piden a una ventana de escritorio de Fyne.
type nativa interface {
	driver.NativeWindow
	desktop.Window
	RunWithContext(f func())
}

// ventanaDeEscritorio es ventanaDe donde la de verdad es nativa: en el teléfono y en las
// pruebas no lo es, y decir que sí lleva a `ventana` a preguntarle a GLFW sin que esté.
type ventanaDeEscritorio struct {
	*ventanaDe
	nativa
}
