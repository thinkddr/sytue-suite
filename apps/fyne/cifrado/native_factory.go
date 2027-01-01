// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"log/slog"
	"path/filepath"
	"runtime"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// NewNativeFactoryDe es NewNativeFactory desde la app nativa `app` (una clave de
// producto de la suite): la de su sección en un conjunto (sesion.Suite.Seccion), que es
// quien consume el almacenamiento, recibe la vuelta del navegador de Matrix y tiene su
// diario. `app` vacía es la de `suite`.
func NewNativeFactoryDe(suite *sesion.Suite, app, product string) (Factory[*mx.Client], error) {
	return NewNativeFactory(suiteDeApp(suite, app), product)
}

// suiteDeApp es la suite de la app nativa `app` dentro del binario de `suite`: la de su
// sección (sesion.Suite.Seccion; la del binario si `app` es la suya). Vacía, `suite`.
func suiteDeApp(suite *sesion.Suite, app string) *sesion.Suite {
	if app == "" || suite.SinSesion() {
		return suite
	}
	return suite.Seccion(app)
}

// suite es la suite de la app nativa de la configuración (NativeApp).
func (cfg PrivateApplicationConfig[R]) suite() *sesion.Suite {
	return suiteDeApp(cfg.Suite, cfg.NativeApp)
}

// NewNativeFactory supplies the suite's maintained work witness, registration,
// journal and bound HTTP adapter. Unsupported native shared storage fails closed
// during Capture, before any device setup or historical source is frozen.
func NewNativeFactory(suite *sesion.Suite, product string) (Factory[*mx.Client], error) {
	if suite.SinSesion() || !storage.Product(product) {
		return Factory[*mx.Client]{}, ErrPrivateResources
	}
	consumer, err := suite.ConsumidorAlmacenamiento(product)
	if err != nil {
		return Factory[*mx.Client]{}, err
	}
	factory := Factory[*mx.Client]{
		NativeConsumer: consumer,
		Product:        product, CaptureWork: suite.TestigoTrabajo, RegisterWork: suite.RegistrarTrabajoPrivado, BindHTTP: suite.SesionVinculadaPrivada,
		RegisterTransition: suite.RegistrarPreparadorTransicionPrivada,
		CurrentIdentity:    func() (auth.IdentitySnapshot, bool) { return suite.Sesion.SnapshotIdentity(), suite.Estado().Dentro() },
	}
	factory.OpenJournal = func(ctx context.Context) (*offline.Store, error) {
		application, _ := ctx.Value(applicationSessionKey{}).(*ApplicationSession)
		if application == nil || application.scope.Product != product {
			return nil, ErrPrivateResources
		}
		if err := application.Check(ctx); err != nil {
			return nil, err
		}
		return suite.AlmacenPrivadoAplicacion(ctx, product, application.witness)
	}
	factory.configurePanel = func(panel *Panel) error {
		return configureNativePanel(suite, product, consumer, runtime.GOOS == "ios" || runtime.GOOS == "android" || (runtime.GOOS == "darwin" && escritorio.DeTienda), panel)
	}

	return factory, nil
}

func configureNativePanel(suite *sesion.Suite, product, consumer string, mobile bool, panel *Panel) error {
	if panel == nil || storage.NativeReturnApp(product, consumer) == "" || (panel.Base.NativeConsumer != "" && panel.Base.NativeConsumer != consumer) {
		return ErrPrivateResources
	}
	if suite != nil {
		suspenderEnFondo(suite)
		cancelarEsperasAlSalir(suite)
	}
	panel.nativeRecovery = product == "drive"
	// Todos los productos de almacenamiento guardan su clave envuelta en Rooms, por
	// la cuenta de Matrix de cada panel, con la clave de desbloqueo de la sesión (ADR
	// 0084). Un solo sitio: nadie lo copia.
	if panel.Custodio == nil && suite != nil {
		panel.Custodio = custodiaDeSesion{roomsURL: suite.URL}
	}
	if panel.Desbloqueo == nil {
		panel.ConSesion(suite)
	}
	if consumer != "" {
		base, err := ajustes.Carpeta()
		if err != nil {
			return err
		}
		panel.Base.NativeConsumer = consumer
		panel.Base.StoreDir = filepath.Join(base, "matrix-native", consumer)
	}
	// All mobile products use the native broker. Consumers retain that immutable
	// app/data binding on desktop too; own desktop products keep loopback OAuth.
	if mobile || consumer != "" {
		panel.Login = func(ctx context.Context, cfg mx.Config) (*mx.Client, error) {
			bound, err := SessionHTTP(ctx)
			if err != nil {
				return nil, err
			}
			return mx.LoginNative(ctx, cfg, api.NewRooms(suite.URL("rooms"), bound, nil), suite.MatrixBrowserReturn)
		}
	}
	return nil
}

// ConSesion conecta el panel con la sesión de la suite (ADR 0084): la clave de
// desbloqueo que trajo el inicio de sesión en Sytue ID, guardada con la sesión que las
// apps nativas del dispositivo comparten (un inicio de sesión desbloquea todas), y
// volver a entrar en Sytue ID cuando falta.
var esperasAlSalirApuntadas sync.Map

// cancelarEsperasAlSalir apunta cifrado.CancelarEsperas una sola vez por sesión en la
// suite, para que «Cerrar sesión» corte cualquier espera al navegador de PuertaBoveda o
// Panel antes de chocar con sesion.ErrTransicionPrivada (D4).
func cancelarEsperasAlSalir(suite *sesion.Suite) {
	if suite == nil || suite.SinSesion() {
		return
	}
	clave := suite.Sesion
	if _, ya := esperasAlSalirApuntadas.LoadOrStore(clave, struct{}{}); ya {
		return
	}
	suite.RegistrarAntesDeSalir(CancelarEsperas)
}

func (c *Panel) ConSesion(suite *sesion.Suite) {
	if suite != nil {
		suspenderEnFondo(suite)
		cancelarEsperasAlSalir(suite)
	}
	if c == nil || suite.SinSesion() {
		return
	}
	c.Desbloqueo = func() Material {
		clave, legado := suite.Sesion.Desbloqueo()
		return Material{Clave: clave, Legado: legado}
	}
	c.OlvidarLegado = func(ctx context.Context) {
		if err := suite.Sesion.OlvidarLegado(ctx); err != nil {
			slog.Warn("cifrado: no se pudo retirar lo que abría los envoltorios de la ADR 0082", "error", err)
		}
	}
	c.IniciarSesion = suite.EntrarParaDesbloquear
	c.SalidasSinClave = func(ctx context.Context) (api.SalidasDelCandado, error) {
		owner := suite.Sesion.SnapshotIdentity()
		if owner.Subject == "" || (c.Base.Subject != "" && owner.Subject != c.Base.Subject) {
			return api.SalidasDelCandado{}, auth.ErrAuthorizationChanged
		}
		cuenta := api.NewAccount(suite.URL("id"), sesionBovedaDeCuenta{session: suite.Sesion, owner: owner}, nil)
		return cuenta.SalidasDelCandado(ctx)
	}
	c.AnadirPasskey = suite.EntrarParaAnadirPasskey
}

type nativeRecoverySecrets struct{}

func (nativeRecoverySecrets) Read(key string) ([]byte, error) { return auth.LeerSecreto(key) }
func (nativeRecoverySecrets) Write(key string, value []byte) error {
	return auth.GuardarSecreto(key, value)
}
func (nativeRecoverySecrets) Delete(key string) error { return auth.BorrarSecreto(key) }
