// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

func panelEn(t *testing.T, width float32) (*Panel, fyne.Window) {
	t.Helper()
	app := test.NewApp()
	app.Settings().SetTheme(tema.Sytue{})
	w := app.NewWindow("Private device")
	w.SetContent(container.NewWithoutLayout())
	w.Resize(fyne.NewSize(width, 640))
	t.Cleanup(w.Close)
	t.Cleanup(app.Quit)
	tr, err := i18n.New("es", i18n.Common(), catalogos.Rooms())
	if err != nil {
		t.Fatal(err)
	}
	c := &Panel{Lienzo: w.Canvas, Traducir: func(key string) string { return tr.T(key, nil) }, Copiar: func(string) {}}
	return c, w
}

func capturarPanel(t *testing.T, w fyne.Window, name string) {
	t.Helper()
	dir := os.Getenv("SYTUE_PRIVATE_PANEL_CAPTURES")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}

// textos recoge lo que el panel enseña (párrafos, botones y entradas).
func textos(c *Panel) []string {
	var out []string
	cuerpo, pie := c.Objetos()
	for _, o := range append(append([]fyne.CanvasObject{}, cuerpo...), pie...) {
		switch v := o.(type) {
		case *ui.Boton:
			out = append(out, v.Texto)
		case *ui.Entrada:
			out = append(out, v.Texto())
		case *ui.Parrafo:
			out = append(out, v.Texto)
		}
	}
	return out
}

func entradas(c *Panel) []*ui.Entrada {
	var out []*ui.Entrada
	cuerpo, _ := c.Objetos()
	for _, o := range cuerpo {
		if e, ok := o.(*ui.Entrada); ok {
			out = append(out, e)
		}
	}
	return out
}

func boton(t *testing.T, c *Panel, key string) *ui.Boton {
	t.Helper()
	_, pie := c.Objetos()
	for _, o := range pie {
		if b, ok := o.(*ui.Boton); ok && b.Texto == c.t(key) {
			return b
		}
	}
	t.Fatalf("falta el botón %q", key)
	return nil
}

func esperarLibre(t *testing.T, c *Panel) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		busy := true
		fyne.DoAndWait(func() { busy = c.busy })
		if !busy {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("la operación no terminó")
}

// recibirAtendiendo espera a ese canal sin dejar de atender a la interfaz: en las pruebas, lo que un
// hilo manda a la interfaz no corre hasta que la prueba sincroniza, y esperar a secas a algo
// que depende de ello no acaba nunca.
func recibirAtendiendo[T any](t *testing.T, canal <-chan T) T {
	t.Helper()
	tope := time.After(10 * time.Second)
	for {
		select {
		case v := <-canal:
			return v
		case <-tope:
			t.Fatal("no llegó lo que se esperaba")
		case <-time.After(time.Millisecond):
			fyne.DoAndWait(func() {})
		}
	}
}

// ADR 0084: ningún estado del panel enseña, pide ni deja copiar la clave de
// recuperación, y ninguno pide una contraseña: sin clave de desbloqueo solo ofrece
// volver a entrar en Sytue ID; una clave desconocida, solo verificar con otro
// dispositivo.
func TestElPanelNuncaEnsenaNiPideNingunaClave(t *testing.T) {
	c, w := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{} // Solo pinta: ninguna operación llega al SDK.
	defer func() { c.client = nil; c.Cerrar() }()
	c.AbrirPanel()
	for _, tc := range []struct {
		name   string
		paso   Paso
		status mx.VerificationStatus
		busy   bool
		texto  string
	}{
		{"recovery-unlocking-mobile", PasoDesbloquear, mx.VerificationStatus{HasIdentity: true}, true, "matrix.unlocking"},
		{"recovery-signin-mobile", PasoIniciarSesion, mx.VerificationStatus{HasIdentity: true}, false, "matrix.signInBody"},
		{"recovery-unknown-mobile", PasoVerificar, mx.VerificationStatus{HasIdentity: true}, false, "matrix.unknownKey"},
		{"recovery-retry-mobile", PasoCrear, mx.VerificationStatus{}, false, "matrix.failed"},
	} {
		c.diag = Diagnostico{Paso: tc.paso, Status: tc.status, clave: "ARTIFICIAL RECOVERY KEY", claveID: "k"}
		c.status, c.busy = tc.status, tc.busy
		c.pintar()
		capturarPanel(t, w, tc.name)
		found := false
		for _, text := range textos(c) {
			if text == "ARTIFICIAL RECOVERY KEY" {
				t.Fatalf("%s: el panel enseña la clave", tc.name)
			}
			found = found || text == c.t(tc.texto)
		}
		if !found {
			t.Fatalf("%s: falta %q en %q", tc.name, tc.texto, textos(c))
		}
		for _, key := range []string{"matrix.recover", "matrix.recoveryKey", "matrix.saved", "action.copy", "matrix.usePassword"} {
			for _, text := range textos(c) {
				if text == c.t(key) {
					t.Fatalf("%s: el panel ofrece %q", tc.name, key)
				}
			}
		}
		if got := len(entradas(c)); got != 0 {
			t.Fatalf("%s: %d entradas; aquí no se teclea nada", tc.name, got)
		}
		if c.dialog.NoDescartable {
			t.Fatalf("%s: el panel no se puede cerrar", tc.name)
		}
	}
	c.busy = false
	c.diag, c.status = Diagnostico{Paso: PasoIniciarSesion}, mx.VerificationStatus{HasIdentity: true}
	c.pintar()
	boton(t, c, "matrix.signIn")
	// La clave desconocida lo explica y solo ofrece verificar (y, en Rooms, restablecer).
	c.diag, c.status = Diagnostico{Paso: PasoVerificar}, mx.VerificationStatus{HasIdentity: true}
	c.pintar()
	if textos(c)[0] != c.t("matrix.unknownKey") {
		t.Fatalf("falta la explicación: %q", textos(c))
	}
	boton(t, c, "matrix.verify")
	// Nadie aquí abre la clave: empezar de cero va primero y es la acción principal;
	// verificar desde otro dispositivo, la segunda (como en la web).
	if reset, todos := boton(t, c, "matrix.reset"), textos(c); reset.Variante != ui.Primario ||
		slices.Index(todos, c.t("matrix.reset")) > slices.Index(todos, c.t("matrix.verify")) {
		t.Fatalf("restablecer no es la primera salida: %q", todos)
	}
	// Restablecer: casilla obligatoria y ninguna contraseña.
	c.Restablecer()
	if got := len(entradas(c)); got != 0 {
		t.Fatalf("restablecer pide %d entradas", got)
	}
	if !boton(t, c, "matrix.resetAction").Inerte {
		t.Fatal("restablecer sin marcar la casilla")
	}
	// En una cuenta de almacenamiento restablecer no existe (ErrResetUnsupported).
	c.Base.Bootstrap.StorageProduct = "drive"
	c.pintar()
	for _, text := range textos(c) {
		if text == c.t("matrix.reset") {
			t.Fatal("un producto de almacenamiento ofrece restablecer")
		}
	}
}

// «Vaciar y volver a los datos del servidor» (ADR 0086): solo en una app de
// registros, y nunca a un clic: casilla obligatoria.
// Si falla, se queda en la confirmación con el aviso.
func TestSoltarLaFuenteDesdeElPanelPideConfirmacion(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	c.AbrirPanel()
	c.Base.Bootstrap.StorageProduct = "notes"
	c.diag, c.status = Diagnostico{Paso: PasoVerificar}, mx.VerificationStatus{HasIdentity: true}
	c.pintar()
	for _, text := range textos(c) {
		if text == c.t("vault.release") {
			t.Fatal("sin SoltarFuente no hay salida")
		}
	}
	llamadas := make(chan struct{}, 4)
	fallar := true
	c.SoltarFuente = func(context.Context) error {
		llamadas <- struct{}{}
		if fallar {
			return errors.New("sin red")
		}
		return nil
	}
	c.pintar()
	boton(t, c, "vault.release").Tapped(nil)
	accion := boton(t, c, "vault.release")
	if !accion.Inerte || accion.Variante != ui.Peligro {
		t.Fatal("soltar sin marcar la casilla")
	}
	accion.Tapped(nil)
	accion.AlPulsar() // ni saltándose el botón inerte
	esperarLibre(t, c)
	if len(llamadas) != 0 {
		t.Fatal("soltó sin confirmar")
	}
	cuerpo, _ := c.Objetos()
	var casilla *ui.Eleccion
	for _, o := range cuerpo {
		if e, ok := o.(*ui.Eleccion); ok {
			casilla = e
		}
	}
	if casilla == nil {
		t.Fatal("falta la casilla")
	}
	casilla.Tapped(nil)
	boton(t, c, "vault.release").Tapped(nil)
	esperarLibre(t, c)
	if len(llamadas) != 1 || !slices.Contains(textos(c), c.t("vault.releaseFailed")) {
		t.Fatalf("el fallo no se dice: %q", textos(c))
	}
	// Al repetir la confirmación, la casilla vuelve a estar sin marcar.
	if !boton(t, c, "vault.release").Inerte {
		t.Fatal("tras un fallo, la acción quedó armada")
	}
}

// Si una fusión tiene cerrada la organización (api.ErrFusionEnCurso), no se soltó nada
// y no es un fallo: la confirmación lo dice con vault.releaseMerging, no con «no se ha
// podido», y no repite sola.
//
// VISTO EN ROJO (2026-12-13) sin distinguirla: «no dice que se está fusionando»
// (enseñaba vault.releaseFailed).
func TestSoltarLaFuenteDesdeElPanelDuranteUnaFusion(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	c.AbrirPanel()
	c.Base.Bootstrap.StorageProduct = "notes"
	c.diag, c.status = Diagnostico{Paso: PasoVerificar}, mx.VerificationStatus{HasIdentity: true}
	llamadas := make(chan struct{}, 4)
	c.SoltarFuente = func(context.Context) error {
		llamadas <- struct{}{}
		return fmt.Errorf("soltar: %w", api.ErrFusionEnCurso)
	}
	c.pintar()
	boton(t, c, "vault.release").Tapped(nil)
	cuerpo, _ := c.Objetos()
	for _, o := range cuerpo {
		if e, ok := o.(*ui.Eleccion); ok {
			e.Tapped(nil)
		}
	}
	boton(t, c, "vault.release").Tapped(nil)
	esperarLibre(t, c)
	dice := textos(c)
	if !slices.Contains(dice, c.t("vault.releaseMerging")) || slices.Contains(dice, c.t("vault.releaseFailed")) {
		t.Fatalf("no dice que se está fusionando: %q", dice)
	}
	time.Sleep(50 * time.Millisecond)
	if len(llamadas) != 1 {
		t.Fatalf("%d peticiones por un clic", len(llamadas))
	}
}

// La salida también está con Matrix abierto o cuando abrir falló: quien tenía sus
// datos en Matrix puede volver a los del servidor y pasar a la bóveda nueva, como en
// la web (SourceReleaseNotice).
func TestSoltarLaFuenteSeOfreceAbraONoMatrix(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	c.AbrirPanel()
	c.Base.Bootstrap.StorageProduct = "notes"
	for _, estado := range []struct {
		diag   Diagnostico
		status mx.VerificationStatus
	}{
		{Diagnostico{Paso: PasoVerificar}, mx.VerificationStatus{HasIdentity: true, Verified: true}},
		{Diagnostico{Paso: PasoDesbloquear}, mx.VerificationStatus{HasIdentity: true}},
		{Diagnostico{Paso: PasoCrear}, mx.VerificationStatus{}},
	} {
		c.diag, c.status = estado.diag, estado.status
		c.SoltarFuente = nil
		c.pintar()
		if slices.Contains(textos(c), c.t("vault.release")) {
			t.Fatalf("%v: sin SoltarFuente no hay salida", estado.diag.Paso)
		}
		c.SoltarFuente = func(context.Context) error { return nil }
		c.pintar()
		boton(t, c, "vault.release").Tapped(nil)
		if !slices.Contains(textos(c), c.t("vault.releaseBody")) || !boton(t, c, "vault.release").Inerte {
			t.Fatalf("%v: la salida no pide confirmación", estado.diag.Paso)
		}
	}
}

// Sin la clave de desbloqueo, el único botón vuelve a Sytue ID (con los parámetros
// de los envoltorios de la ADR 0082) y, al volver, el panel revisa otra vez solo.
func TestIniciarSesionVuelveASytueIDYRevisaSolo(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	pedidas := make(chan string, 1)
	c.IniciarSesion = func(_ context.Context, legado string) error {
		pedidas <- legado
		return errors.New("artificial: el navegador no volvió")
	}
	c.diag = Diagnostico{Paso: PasoIniciarSesion, Legado: "p.EBESExQVFhcYGRobHB0eHw"}
	c.status = mx.VerificationStatus{HasIdentity: true}
	c.AbrirPanel()
	boton(t, c, "matrix.signIn").AlPulsar()
	select {
	case got := <-pedidas:
		if got != "p.EBESExQVFhcYGRobHB0eHw" {
			t.Fatalf("legado = %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no se volvió a Sytue ID")
	}
	esperarLibre(t, c)
	// Si no volvió, sigue ofreciendo lo mismo y no se abre nada.
	boton(t, c, "matrix.signIn")
	if c.Verificado() {
		t.Fatal("se abrió sin clave")
	}
}

// Si la custodia falla, el panel sigue bloqueado y en el mismo paso (se puede
// reintentar) y los datos no se abren; sin clave de desbloqueo, pide volver a entrar.
func TestUnaCustodiaFallidaDejaElPanelBloqueadoYReintentable(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	ready := 0
	c.AlLista = func(context.Context) { ready++ }
	c.diag, c.status = Diagnostico{Paso: PasoCrear}, mx.VerificationStatus{}
	c.AbrirPanel()
	var used string
	c.custodiar(func(_ context.Context, _ *mx.Client, _ Custodia) (Diagnostico, bool, error) {
		used = "llamado"
		return Diagnostico{}, false, errors.New("artificial 503")
	})
	esperarLibre(t, c)
	if used == "" || c.diag.Paso != PasoCrear || c.status.Verified || ready != 0 || c.Verificado() {
		t.Fatalf("tras el fallo: paso=%v verificado=%v ready=%d", c.diag.Paso, c.status.Verified, ready)
	}
	boton(t, c, "action.retry") // se puede reintentar
	c.custodiar(func(context.Context, *mx.Client, Custodia) (Diagnostico, bool, error) {
		return Diagnostico{}, false, ErrSinDesbloqueo
	})
	esperarLibre(t, c)
	if c.diag.Paso != PasoIniciarSesion || ready != 0 {
		t.Fatalf("sin clave de desbloqueo: paso=%v", c.diag.Paso)
	}
	boton(t, c, "matrix.signIn")
}

// Sin la clave de desbloqueo en el dispositivo, el panel va SOLO a Sytue ID a por
// ella, sin esperar a que se pulse «Iniciar sesión» (como la puerta de la bóveda y la
// web): una vez. Si a la vuelta sigue sin ella, queda el botón y no se repite.
func TestSinClaveElPanelVaSoloASytueIDUnaVez(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	pedidas := make(chan string, 4)
	c.IniciarSesion = func(_ context.Context, legado string) error {
		pedidas <- legado
		return errors.New("artificial: el navegador no volvió")
	}
	c.diag, c.status = Diagnostico{Paso: PasoCrear}, mx.VerificationStatus{}
	c.AbrirPanel()
	sinClave := func(context.Context, *mx.Client, Custodia) (Diagnostico, bool, error) {
		return Diagnostico{}, false, ErrSinDesbloqueo
	}
	c.custodiar(sinClave)
	esperarLibre(t, c)
	select {
	case <-pedidas:
	case <-time.After(3 * time.Second):
		t.Fatal("sin clave, el panel no fue solo a Sytue ID")
	}
	esperarLibre(t, c)
	boton(t, c, "matrix.signIn")
	// Otra vez sin clave: ya fue una vez, ahora espera al botón.
	c.custodiar(sinClave)
	esperarLibre(t, c)
	select {
	case <-pedidas:
		t.Fatal("el panel volvió a Sytue ID solo, en bucle")
	case <-time.After(200 * time.Millisecond):
	}
	boton(t, c, "matrix.signIn")
}

func TestClosingThePanelForgetsTheDiagnosis(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx, c.cancel = context.WithCancel(t.Context())
	ctx := c.ctx
	c.client = &mx.Client{}
	c.diag, c.status = Diagnostico{Paso: PasoProteger, clave: "ARTIFICIAL KEY", claveID: "k"}, mx.VerificationStatus{HasIdentity: true}
	c.AbrirPanel()
	c.verifyUser = "@old-peer:matrix.test"
	c.authWait = make(chan bool, 1)
	c.client = nil
	c.Cerrar()
	if ctx.Err() == nil || c.diag.clave != "" || c.verifyUser != "" || c.authWait != nil || c.dialog != nil || c.diag.Paso != PasoListo {
		t.Fatal("closed panel retained device state or verification peer")
	}
}

func TestPrivatePanelOffersOnlyOwnerVerification(t *testing.T) {
	c, w := panelEn(t, 320)
	c.ctx = t.Context()
	c.status = mx.VerificationStatus{Verified: true}
	c.AbrirPanel()
	capturarPanel(t, w, "owner-devices-mobile")
	defer c.Cerrar()
	for _, obj := range c.footer.Objects {
		if b, ok := obj.(*ui.Boton); ok && b.Texto == c.t("matrix.verifyPerson") {
			t.Fatal("private storage offered peer verification")
		}
		position := fyne.CurrentApp().Driver().AbsolutePositionForObject(obj)
		if position.Y < 0 || position.Y+obj.Size().Height > w.Canvas().Size().Height {
			t.Fatalf("private device action is clipped: y=%v height=%v canvas=%v", position.Y, obj.Size().Height, w.Canvas().Size())
		}
	}
}

func TestPrivateApplicationCleanupHoldsTheDeviceCloseBarrier(t *testing.T) {
	c, _ := panelEn(t, 320)
	ctx, cancel := context.WithCancel(t.Context())
	c.ctx, c.cancel = ctx, cancel
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	detached := false
	c.AlCerrar = func() func() {
		detached = true
		if ctx.Err() == nil {
			t.Error("application detached before its device context was cancelled")
		}
		return func() { <-release }
	}
	c.Cerrar()
	if !detached {
		t.Fatal("application was not detached on UI close")
	}
	done := make(chan error, 1)
	go func() { done <- c.esperarCierre(t.Context()) }()
	select {
	case <-done:
		t.Fatal("next SDK open could overtake private application cleanup")
	case <-time.After(100 * time.Millisecond):
	}
	unblock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// Con sesion.ErrYaEntrando el panel no avisa de error, y al llegar la clave de
// desbloqueo por la sesión compartida, NotificarClave reintenta la revisión.
func TestPanelNotificarClaveYErrYaEntrando(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	client := &mx.Client{}
	_ = client.Close()
	c.client = client
	defer func() { c.client = nil; c.Cerrar() }()

	var avisos atomic.Int32
	c.Avisar = func(string) { avisos.Add(1) }
	c.IniciarSesion = func(context.Context, string) error { return sesion.ErrYaEntrando }
	c.diag = Diagnostico{Paso: PasoIniciarSesion}
	c.AbrirPanel()
	c.iniciarSesion()
	esperarLibre(t, c)
	if got := avisos.Load(); got != 0 {
		t.Fatalf("ErrYaEntrando no debía pintar aviso de fallo: %d", got)
	}

	// Sin clave válida, NotificarClave no dispara ninguna revisión.
	c.Desbloqueo = func() Material { return Material{} }
	arranco := false
	fyne.DoAndWait(func() {
		c.NotificarClave()
		arranco = c.busy
	})
	if arranco {
		t.Fatal("NotificarClave inició revisión sin clave de desbloqueo")
	}

	// Al llegar la clave válida en PasoIniciarSesion, dispara la revisión (que con el
	// cliente cerrado de prueba avisa de fallo al terminar, confirmando que corrió).
	c.Desbloqueo = func() Material { return Material{Clave: claveBoveda(5)} }
	fyne.DoAndWait(func() {
		c.NotificarClave()
		arranco = c.busy
	})
	if !arranco {
		t.Fatal("NotificarClave no arrancó la revisión al llegar la clave")
	}
	esperarLibre(t, c)
	if got := avisos.Load(); got != 1 {
		t.Fatalf("la revisión disparada por NotificarClave no se completó: avisos=%d", got)
	}
}

// ADR 0100: en Rooms el dispositivo se abre sin tapar la app; se da de alta solo, una
// vez, y el panel sale mientras se espera al navegador, que es cuando hay algo que
// decir. Quien pide mensajes nada más arrancar espera a la apertura.
func TestDiscretoNoTapaAlArrancarYSeConectaSoloUnaVez(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.Discreto = true
	defer c.Cerrar()
	abrir, entradas := make(chan struct{}), make(chan struct{}, 4)
	var pedidas atomic.Int32
	c.Bootstrap = func(ctx context.Context) (mx.Bootstrap, error) {
		if pedidas.Add(1) > 1 {
			return mx.Bootstrap{}, nil // la de conectar
		}
		select {
		case <-abrir:
		case <-ctx.Done():
		}
		return mx.Bootstrap{}, mx.ErrLoginRequired
	}
	c.Login = func(ctx context.Context, _ mx.Config) (*mx.Client, error) {
		entradas <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	fyne.DoAndWait(func() { c.Iniciar(t.Context(), "persona", "acme") })
	fyne.DoAndWait(func() {
		if c.dialog != nil || !c.Preparando() {
			t.Error("al arrancar tapa la app, o no dice que se está abriendo")
		}
	})
	pedido := make(chan error, 1)
	go func() {
		_, err := c.ClienteAlAbrir(t.Context(), time.Minute)
		pedido <- err
	}()
	select {
	case err := <-pedido:
		t.Fatalf("no esperó a la apertura: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	close(abrir)
	if err := recibirAtendiendo(t, pedido); !errors.Is(err, mx.ErrLoginRequired) {
		t.Fatalf("tras la apertura: %v", err)
	}
	recibirAtendiendo(t, entradas)
	fyne.DoAndWait(func() { boton(t, c, "action.cancel").AlPulsar() })
	esperarLibre(t, c)
	fyne.DoAndWait(func() { boton(t, c, "matrix.connect") }) // y ya no va solo
	if len(entradas) != 0 {
		t.Fatal("volvió a conectar solo")
	}
}

// Un fallo al abrir lo guardado (sin red) se reintenta sobre lo guardado: conectar daría
// de alta otro dispositivo, que no lee los mensajes de antes.
func TestDiscretoReintentaAbrirSinDarDeAltaOtroDispositivo(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.Discreto = true
	defer c.Cerrar()
	var pedidas atomic.Int32
	c.Bootstrap = func(context.Context) (mx.Bootstrap, error) {
		pedidas.Add(1)
		return mx.Bootstrap{}, errors.New("artificial: sin red")
	}
	c.Login = func(context.Context, mx.Config) (*mx.Client, error) {
		t.Error("dio de alta otro dispositivo")
		return nil, errors.New("artificial")
	}
	fyne.DoAndWait(func() { c.Iniciar(t.Context(), "persona", "acme") })
	esperarLibre(t, c)
	fyne.DoAndWait(func() { boton(t, c, "action.retry").AlPulsar() })
	esperarLibre(t, c)
	if pedidas.Load() != 2 {
		t.Fatalf("reintentos: %d", pedidas.Load())
	}
}

// El panel que salió solo se quita solo al quedar abierto; el que abrió la persona, no.
func TestDiscretoQuitaSoloLoQueSacoSolo(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.Discreto = true
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	c.ensenar()
	if c.dialog == nil {
		t.Fatal("no salió")
	}
	c.status = mx.VerificationStatus{Verified: true}
	c.lista()
	if c.dialog != nil {
		t.Fatal("abierto, y sigue tapando")
	}
	c.AbrirPanel()
	c.lista()
	if c.dialog == nil {
		t.Fatal("cerró el que abrió la persona")
	}
}

func TestSinPrimeraSincronizacionPermiteReabrirElDispositivo(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	c.falloSincronizacion = true
	c.AbrirPanel()
	if boton(t, c, "action.retry").Inerte || c.listo() {
		t.Fatal("sin sincronización debe poder reintentarse sin dar el dispositivo por verificado")
	}
}

func TestRevisionIncompletaNoOfreceRestablecerNiAnunciaElDispositivo(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()
	listas := 0
	c.AlLista = func(context.Context) { listas++ }
	c.AbrirPanel()
	for _, verificado := range []bool{false, true} {
		diag := Diagnostico{Status: mx.VerificationStatus{HasIdentity: true, Verified: verificado}}
		c.aplicarRevision(diag, false, errors.New("sin red al consultar los envoltorios"))
		c.pintar()
		c.lista()
		if boton(t, c, "action.retry").Inerte || c.Verificado() || listas != 0 ||
			slices.Contains(textos(c), c.t("matrix.reset")) || slices.Contains(textos(c), c.t("matrix.unknownKey")) {
			t.Fatalf("diagnóstico parcial con Verified=%v: %q, avisos=%d", verificado, textos(c), listas)
		}
	}
	c.aplicarRevision(Diagnostico{Status: mx.VerificationStatus{Verified: true}}, false, nil)
	c.pintar()
	c.lista()
	if !c.Verificado() || listas != 1 || slices.Contains(textos(c), c.t("action.retry")) {
		t.Fatalf("tras reintentar: %q, avisos=%d", textos(c), listas)
	}
}

func TestContinuarAutorizacionSobreviveAlRepintadoYNoSeReutiliza(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.Discreto, c.busy = true, true
	defer c.Cerrar()
	var aperturas int
	c.Abrir = func(string) error { aperturas++; return nil }
	primera := make(chan bool, 1)
	c.abrirAutorizacion("https://example.org", primera)
	c.pintar()
	continuar := boton(t, c, "matrix.authContinue")
	if continuar.Inerte || aperturas != 1 || !c.salioSolo {
		t.Fatal("al volver del navegador debe poder continuarse sin abrirlo otra vez")
	}
	continuar.AlPulsar()
	if !recibirAtendiendo(t, primera) || c.authWait != nil || slices.Contains(textos(c), c.t("matrix.authContinue")) {
		t.Fatal("no terminó la primera autorización")
	}
	segunda := make(chan bool, 1)
	c.abrirAutorizacion("https://example.org", segunda)
	continuar.AlPulsar()
	if len(primera) != 0 || len(segunda) != 0 || c.authWait != segunda {
		t.Fatal("un botón antiguo respondió otra vez")
	}
	c.dialog.AlCerrar()
	if recibirAtendiendo(t, segunda) || c.authWait != nil {
		t.Fatal("cerrar debe cancelar la autorización")
	}
}

func TestAutorizacionSinLienzoONavegadorNoDejaUnaEspera(t *testing.T) {
	c, _ := panelEn(t, 320)
	c.ctx = t.Context()
	c.busy = true
	defer c.Cerrar()
	c.Abrir = func(string) error { return errors.New("no se pudo abrir el navegador") }
	for _, sinLienzo := range []bool{true, false} {
		lienzo := c.Lienzo
		if sinLienzo {
			c.Lienzo = nil
		}
		espera := make(chan bool, 1)
		c.abrirAutorizacion("https://example.org", espera)
		c.Lienzo = lienzo
		if recibirAtendiendo(t, espera) || c.authWait != nil {
			t.Fatalf("quedó esperando, sin lienzo=%v", sinLienzo)
		}
	}
}
