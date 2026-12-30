// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// TestSoloSeInstalaLoPosteriorYConSuSuma: el instalador que toca es el de ESTA app,
// posterior a la que corre y con suma; lo bajado se queda solo si su SHA-256 es la
// publicada, y si no, no queda nada que alguien pueda lanzar. VISTO EN ROJO sin
// comparar la suma (el instalador cambiado se quedaba) y sin exigirla en la elección.
func TestSoloSeInstalaLoPosteriorYConSuSuma(t *testing.T) {
	lista := []api.Instalador{
		{App: "mail", Version: "9.0.0", SHA256: "aa", Arquitectura: "universal"},
		{App: "hub", Version: "3.7.0", Arquitectura: "universal"}, // sin suma
		{App: "hub", Version: "3.6.1", SHA256: "bb", Arquitectura: "universal"},
	}
	if i, ok := elegirActualizacion(lista, "arm64", "hub", "3.6.0"); !ok || i.Version != "3.6.1" {
		t.Errorf("elige %+v, %v", i, ok)
	}
	if _, ok := elegirActualizacion(lista, "arm64", "hub", "3.6.1"); ok {
		t.Error("la misma versión no es una actualización")
	}

	// Con hermanas: se pone la que va por detrás (por la versión que dice, o por la de
	// esta si no dice ninguna), no la que no trae suma ni la que ya está al día, y esta
	// app la ÚLTIMA, que es la que se cierra. VISTO EN ROJO poniendo esta la primera.
	publicado := []api.Instalador{
		{App: "hub", Version: "3.6.0", SHA256: "a", Arquitectura: "universal"},
		{App: "mail", Version: "3.6.0", SHA256: "b", Arquitectura: "universal"},
		{App: "notes", Version: "3.6.0", SHA256: "c", Arquitectura: "universal"},
		{App: "drive", Version: "3.6.0", Arquitectura: "universal"},
		{App: "docus", Version: "3.6.0", SHA256: "d", Arquitectura: "universal"},
	}
	hermanas := []escritorio.Hermana{
		{App: "mail", Destino: "/A/Sytue Mail.app", Version: "3.4.0"},
		{App: "notes", Destino: "/A/Sytue Notes.app"},
		{App: "drive", Destino: "/A/Sytue Drive.app"},
		{App: "docus", Destino: "/A/Sytue Docus.app", Version: "3.6.0"},
	}
	pendientes := pendientesDe(publicado, "arm64", "hub", "3.5.0", hermanas)
	orden := make([]string, 0, len(pendientes))
	for _, p := range pendientes {
		orden = append(orden, p.App+"@"+p.Destino)
	}
	if strings.Join(orden, " ") != "mail@/A/Sytue Mail.app notes@/A/Sytue Notes.app hub@" {
		t.Errorf("se pondrían %q", orden)
	}

	contenido := "el DMG publicado"
	h := sha256.Sum256([]byte(contenido))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, contenido)
	}))
	defer srv.Close()
	hub := api.NewHub(srv.URL, nil, nil)
	dir := t.TempDir()
	inst := api.Instalador{Fichero: "sytue-hub-macos-universal.dmg", SHA256: hex.EncodeToString(h[:]), URL: srv.URL + "/x"}

	ruta, err := bajarComprobado(context.Background(), hub, inst, dir)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ruta); string(b) != contenido || ruta != filepath.Join(dir, inst.Fichero) {
		t.Errorf("ha quedado %q en %s", b, ruta)
	}

	inst.SHA256 = hex.EncodeToString(make([]byte, 32))
	inst.Fichero = "sytue-hub-windows-amd64-installer.exe"
	if _, err := bajarComprobado(context.Background(), hub, inst, dir); !errors.Is(err, errSuma) {
		t.Errorf("con otra suma: %v", err)
	}
	quedan, _ := filepath.Glob(filepath.Join(dir, "sytue-hub-windows-*"))
	if len(quedan) != 0 {
		t.Errorf("lo que no casa con la suma se ha quedado: %v", quedan)
	}
}

// TestElBundleSeBajaUnaVezParaTodasSusApps: en escritorio se publica un instalador por
// bundle, y el catálogo pone ese mismo fichero en cada app que lleva. Poner al día dos
// hermanas del mismo bundle lo baja UNA vez, aunque ponerlas falle. VISTO EN ROJO
// bajando por cada pendiente (dos peticiones).
func TestElBundleSeBajaUnaVezParaTodasSusApps(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	conClave(t, nil) // solo con la suma del Hub: lo de la firma, en TestLaPuestaSola
	contenido := "el bundle publicado"
	h := sha256.Sum256([]byte(contenido))
	var peticiones atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		peticiones.Add(1)
		_, _ = io.WriteString(w, contenido)
	}))
	defer srv.Close()
	bundle := api.Instalador{Fichero: "sytue-one-linux-amd64.tar.xz", Version: "3.7.0", SHA256: hex.EncodeToString(h[:]), URL: srv.URL + "/b"}
	mail, notes := bundle, bundle
	mail.App, notes.App = "mail", "notes"
	s := &Suite{compartida: &compartida{Hub: api.NewHub(srv.URL, nil, nil)}}
	// Los destinos no existen: ponerlas falla, que aquí da igual; lo que se mide es la bajada.
	_ = s.Actualizar(context.Background(), []Pendiente{
		{Instalador: mail, Destino: filepath.Join(cache, "no", "sytue-mail")},
		{Instalador: notes, Destino: filepath.Join(cache, "no", "sytue-notes")},
	})
	if n := peticiones.Load(); n != 1 {
		t.Errorf("el mismo bundle se ha bajado %d veces", n)
	}
}

func conClave(t *testing.T, clave []byte) {
	t.Helper()
	antes := clavePublicacion
	t.Cleanup(func() { clavePublicacion = antes })
	clavePublicacion = func() []byte { return clave }
}

// TestLaPuestaSola: la actualización automática pone de una vez las apps de un bundle, sin
// cerrar esta, y solo con el SHA256SUMS firmado de esa versión: ni sin clave, ni sin firma, ni
// con otra suma toca nada.
//
// VISTO EN ROJO (2026-12-29): sin exigir la clave en ponerSola, se puso lo que decía el Hub.
func TestLaPuestaSola(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("el paquete de prueba es el de Linux")
	}
	if _, err := exec.LookPath("xz"); err != nil {
		t.Skip("sin xz no se puede hacer el paquete de prueba")
	}
	aparte(t)
	raiz := t.TempDir()
	t.Setenv("HOME", raiz)
	t.Setenv("XDG_CACHE_HOME", raiz)
	const fichero = "sytue-one-linux-amd64.tar.xz"
	dentro := filepath.Join(raiz, "p", "sytue-one", "bin")
	if err := os.MkdirAll(dentro, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, app := range []string{"hub", "mail"} {
		if err := os.WriteFile(filepath.Join(dentro, "sytue-"+app), []byte(app+" nuevo"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	txz := filepath.Join(raiz, fichero)
	if salida, err := exec.Command("tar", "-cJf", txz, "-C", filepath.Join(raiz, "p"), ".").CombinedOutput(); err != nil {
		t.Fatalf("tar: %v %s", err, salida)
	}
	paquete, err := os.ReadFile(txz)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(paquete)
	suma := hex.EncodeToString(h[:])
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	publica := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	firmar := func(sumas string) string {
		h := sha256.Sum256([]byte(sumas))
		sig, err := ecdsa.SignASN1(rand.Reader, k, h[:])
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(sig)
	}
	buenas := "# sytue-instaladores 1\n# version: v3.7.0\n" + suma + "  " + fichero + "\n"

	for nombre, c := range map[string]struct {
		clave        []byte
		sumas, firma string
		sePone       bool
	}{
		"firmado":        {publica, buenas, firmar(buenas), true},
		"sin clave":      {nil, buenas, firmar(buenas), false},
		"sin firma":      {publica, buenas, "", false},
		"de otra":        {publica, buenas, firmar(buenas + "x"), false},
		"otra versión":   {publica, strings.Replace(buenas, "3.7.0", "3.6.0", 1), firmar(strings.Replace(buenas, "3.7.0", "3.6.0", 1)), false},
		"sin el nuestro": {publica, strings.Replace(buenas, "one", "drive", 1), firmar(strings.Replace(buenas, "one", "drive", 1)), false},
	} {
		t.Run(nombre, func(t *testing.T) {
			conClave(t, c.clave)
			var bajadas atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/instaladores/sumas") {
					_ = json.NewEncoder(w).Encode(map[string]string{"sumas": c.sumas, "firma": c.firma})
					return
				}
				bajadas.Add(1)
				_, _ = w.Write(paquete)
			}))
			defer srv.Close()
			bin := t.TempDir()
			hub, mail := filepath.Join(bin, "sytue-hub"), filepath.Join(bin, "sytue-mail")
			for _, exe := range []string{hub, mail} {
				if err := os.WriteFile(exe, []byte("viejo"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			i := api.Instalador{App: "mail", Fichero: fichero, Version: "3.7.0", SHA256: suma, URL: srv.URL + "/b"}
			propio := i
			propio.App = "hub"
			s := &Suite{compartida: &compartida{Hub: api.NewHub(srv.URL, nil, nil)}}
			err := s.ponerSola(t.Context(), []Pendiente{{Instalador: i, Destino: mail}, {Instalador: propio}}, escritorio.Hermana{App: "hub", Destino: hub})
			if (err == nil) != c.sePone {
				t.Errorf("error %v; se pone %v", err, c.sePone)
			}
			if c.sePone {
				antes := estaApp
				t.Cleanup(func() { estaApp = antes })
				estaApp = func() (escritorio.Hermana, bool) { return escritorio.Hermana{App: "hub", Destino: hub}, true }
				var reabrir []bool
				for _, p := range [][]Pendiente{{{Instalador: i, Destino: mail}}, {{Instalador: i, Destino: mail}, {Instalador: propio}}} {
					s.ponerSiToca(&puestasSolas{}, "3.7.0", p, false, func(r bool) { reabrir = append(reabrir, r) })
				}
				if !slices.Equal(reabrir, []bool{false, true}) {
					t.Errorf("ofrece volver a abrir %v; con solo una hermana no, y con esta app sí", reabrir)
				}
				bajadas.Add(-2)
			}
			for exe, quiero := range map[string]string{hub: "hub nuevo", mail: "mail nuevo"} {
				if !c.sePone {
					quiero = "viejo"
				}
				if b, _ := os.ReadFile(exe); string(b) != quiero {
					t.Errorf("%s es %q; quiero %q", filepath.Base(exe), b, quiero)
				}
			}
			if n := bajadas.Load(); c.sePone && n != 1 || !c.sePone && n != 0 {
				t.Errorf("se ha bajado %d veces", n)
			}
		})
	}
}

// TestCuandoSePoneSola: sola, salvo que esté apagado, la persona lo esté haciendo a mano, la app
// no se pueda poner al día o esa versión ya haya fallado; y volver a abrir solo se ofrece si la
// nueva es la de esta app.
//
// VISTO EN ROJO (2026-12-29): sin mirar ActualizarAMano, y ofreciendo volver a abrir siempre.
func TestCuandoSePoneSola(t *testing.T) {
	aparte(t)
	conClave(t, nil) // ponerSola falla siempre, sin tocar la red: aquí se mide cuándo se intenta
	antes := estaApp
	t.Cleanup(func() { estaApp = antes })
	sePuede := true
	estaApp = func() (escritorio.Hermana, bool) { return escritorio.Hermana{App: "hub"}, sePuede }
	s := &Suite{compartida: &compartida{}}
	esta, hermana := []Pendiente{{Instalador: api.Instalador{App: "hub"}}}, []Pendiente{{Instalador: api.Instalador{App: "mail"}, Destino: "/b/sytue-mail"}}
	intenta := func(aMano bool) bool {
		p := &puestasSolas{}
		if s.ponerSiToca(p, "3.7.0", esta, aMano, func(bool) { t.Error("dice que está puesta") }) {
			t.Error("no queda nada que avisar, y ha fallado")
		}
		return p.fallida == "3.7.0"
	}
	if !intenta(false) {
		t.Error("de fábrica no lo intenta")
	}
	if intenta(true) {
		t.Error("buscando a mano la pone sin preguntar")
	}
	sePuede = false
	if intenta(false) {
		t.Error("lo intenta donde no se puede")
	}
	sePuede = true
	if err := ajustes.Cambiar(func(a *ajustes.Ajustes) { a.ActualizarAMano = true }); err != nil {
		t.Fatal(err)
	}
	if intenta(false) {
		t.Error("apagado, lo intenta")
	}
	if !s.ponerSiToca(&puestasSolas{puesta: "3.7.0"}, "3.7.0", esta, false, nil) {
		t.Error("ya puesta, la vuelve a ofrecer")
	}
	if s.ponerSiToca(&puestasSolas{puesta: "3.7.0"}, "3.7.0", hermana, false, nil) {
		t.Error("la de una hermana cuenta como puesta por ser la de esta")
	}
}

// TestLaPuestaSolaSeApaga: encendida mientras nadie la quite, y el elemento del menú la quita y
// la vuelve a poner en los ajustes de la suite.
func TestLaPuestaSolaSeApaga(t *testing.T) {
	aparte(t)
	test.NewTempApp(t)
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	item := elementoActualizarSola(tr, fyne.NewMenu(""))
	if item.Label != "Actualizar automáticamente" || !item.Checked {
		t.Errorf("de fábrica: %q %v", item.Label, item.Checked)
	}
	for _, encendida := range []bool{false, true} {
		item.Action()
		if item.Checked != encendida || ajustes.Leer().ActualizarAMano == encendida {
			t.Errorf("quiero %v: marcado %v, ajustes %v", encendida, item.Checked, ajustes.Leer().ActualizarAMano)
		}
	}
}

// Una versión nueva se deja también en la campana, UNA vez por versión aunque la app
// se reinicie (va en las preferencias), y si el Hub falla se vuelve a intentar.
func TestLaActualizacionSeDejaEnLaCampanaUnaVez(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()
	var avisos atomic.Int32
	falla := atomic.Bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/notifications" {
			t.Errorf("petición inesperada %s %s", r.Method, r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), `"type":"one.update.available"`) || !strings.Contains(string(b), `"version":"3.7.0"`) {
			t.Errorf("aviso sin su tipo o su versión: %s", b)
		}
		if falla.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		avisos.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	s := &Suite{compartida: &compartida{app: a, apex: "sytue.eu", Hub: api.NewHub(srv.URL, nil, nil)}}

	falla.Store(true)
	s.avisarEnLaCampana("Sytue Drive", "3.7.0")
	falla.Store(false)
	s.avisarEnLaCampana("Sytue Drive", "3.7.0")
	s.avisarEnLaCampana("Sytue Drive", "3.7.0")
	if n := avisos.Load(); n != 1 {
		t.Fatalf("la misma versión se deja %d veces en la campana, quiero 1", n)
	}
}

// TestLaActualizacionEsLaDeEsteProcesador: se baja el de `runtime.GOARCH` o un universal,
// y si falta el de este procesador NO se cae a otro: para esta máquina no hay
// actualización. Tampoco con uno que no dice su procesador (un Hub anterior). VISTO EN
// ROJO eligiendo por app y versión sin mirar la arquitectura.
func TestLaActualizacionEsLaDeEsteProcesador(t *testing.T) {
	lista := []api.Instalador{
		{App: "one", Fichero: "sytue-one-linux-amd64.tar.xz", Arquitectura: "amd64", Version: "3.7.0", SHA256: "a"},
		{App: "one", Fichero: "sytue-one-linux-arm64.tar.xz", Arquitectura: "arm64", Version: "3.7.0", SHA256: "b"},
		{App: "drive", Fichero: "sytue-drive-linux-amd64.tar.xz", Arquitectura: "amd64", Version: "3.7.0", SHA256: "c"},
		{App: "notes", Fichero: "sytue-notes-linux.tar.xz", Version: "3.7.0", SHA256: "d"},
	}
	for _, c := range []struct{ arq, app, quiero string }{
		{"amd64", "one", "sytue-one-linux-amd64.tar.xz"},
		{"arm64", "one", "sytue-one-linux-arm64.tar.xz"},
		{"amd64", "drive", "sytue-drive-linux-amd64.tar.xz"},
		{"arm64", "drive", ""}, // falta el de ARM: no se cae al de x86_64
		{"amd64", "notes", ""}, // no dice su procesador
	} {
		i, ok := elegirActualizacion(lista, c.arq, c.app, "3.6.0")
		if got := map[bool]string{true: i.Fichero}[ok]; got != c.quiero {
			t.Errorf("%s en %s elige %q; quiero %q", c.app, c.arq, got, c.quiero)
		}
	}
	mac := []api.Instalador{{App: "one", Fichero: "sytue-one-macos-universal.dmg", Arquitectura: "universal", Version: "3.7.0", SHA256: "e"}}
	for _, arq := range []string{"amd64", "arm64"} {
		if _, ok := elegirActualizacion(mac, arq, "one", "3.6.0"); !ok {
			t.Errorf("el universal no le sirve a un Mac %s", arq)
		}
	}
}
