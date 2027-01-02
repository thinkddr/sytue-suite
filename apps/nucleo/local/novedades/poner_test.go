// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package novedades

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/firma"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// release es una release pública de prueba: sus ficheros, y las sumas firmadas con su clave.
type release struct {
	*Novedades
	clave    *ecdsa.PrivateKey
	ficheros map[string]string // ruta → contenido
	pedidas  []string
	puestos  []string // «fichero contenido → destinos»
	falla    error
}

const (
	bundleOne   = "sytue-one-linux-amd64.tar.xz"
	bundleDrive = "sytue-drive-linux-amd64.tar.xz"
)

func nuevaRelease(t *testing.T) *release {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	r := &release{Novedades: Abrir(filepath.Join(t.TempDir(), "novedades.json"), t.TempDir()), clave: k, ficheros: map[string]string{}}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		r.pedidas = append(r.pedidas, q.URL.Path)
		c, ok := r.ficheros[q.URL.Path]
		if !ok {
			http.NotFound(w, q)
			return
		}
		_, _ = w.Write([]byte(c))
	}))
	t.Cleanup(s.Close)
	r.publicadas = s.URL + "/"
	r.Novedades.clave = pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	r.sistema = sistema{
		plataforma: "linux", arq: "amd64",
		estaApp: func() (escritorio.Hermana, bool) {
			return escritorio.Hermana{App: "notes", Destino: "/b/sytue-notes"}, true
		},
		hermanas: func() []escritorio.Hermana { return nil },
		poner: func(_ context.Context, ruta string, destinos []string) error {
			b, err := os.ReadFile(ruta)
			r.puestos = append(r.puestos, fmt.Sprintf("%s %s → %s", filepath.Base(ruta), b, strings.Join(destinos, ",")))
			return errors.Join(err, r.falla)
		},
	}
	return r
}

// publicar pone la versión con esos instaladores y sus sumas, firmadas como de `firmada`.
func (r *release) publicar(t *testing.T, version, firmada string, instaladores map[string]string) {
	t.Helper()
	sumas := "# sytue-instaladores 1\n# version: v" + firmada + "\n"
	base := "/download/v" + version + "/"
	for f, c := range instaladores {
		h := sha256.Sum256([]byte(c))
		sumas += hex.EncodeToString(h[:]) + "  " + f + "\n"
		r.ficheros[base+f] = c
	}
	h := sha256.Sum256([]byte(sumas))
	sig, err := ecdsa.SignASN1(rand.Reader, r.clave, h[:])
	if err != nil {
		t.Fatal(err)
	}
	r.ficheros[base+sumasPublicas] = sumas
	r.ficheros[base+sumasPublicas+".sig"] = base64.StdEncoding.EncodeToString(sig) + "\n"
}

// TestPonerBajaCompruebaYPone: esta app y las de la suite que sean anteriores, cada bundle una
// vez; se apunta para que las abiertas desde antes lo digan, y no queda nada en la caché.
func TestPonerBajaCompruebaYPone(t *testing.T) {
	r := nuevaRelease(t)
	r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleOne: "one", bundleDrive: "drive"})
	r.sistema.hermanas = func() []escritorio.Hermana {
		return []escritorio.Hermana{
			{App: "mail", Destino: "/b/sytue-mail"}, // sin versión: la de esta
			{App: "drive", Destino: "/b/sytue-drive", Version: "4.5.0"},
			{App: "erp", Destino: "/b/sytue-erp", Version: "4.6.0"}, // ya está al día
		}
	}
	antes := time.Now()
	if err := r.Poner(t.Context(), http.DefaultClient, "4.6.0", "4.5.2"); err != nil {
		t.Fatal(err)
	}
	quiero := []string{bundleDrive + " drive → /b/sytue-drive", bundleOne + " one → /b/sytue-mail,/b/sytue-notes"}
	if !slices.Equal(r.puestos, quiero) {
		t.Errorf("puesto\n%q\nquiero\n%q", r.puestos, quiero)
	}
	if v := r.PorReabrir("4.5.2", antes); v != "4.6.0" {
		t.Errorf("abierta desde antes: %q", v)
	}
	if v := r.PorReabrir("4.6.0", antes); v != "" {
		t.Errorf("ya con la nueva: %q", v)
	}
	if v := r.PorReabrir("4.5.2", time.Now().Add(time.Second)); v != "" {
		t.Errorf("abierta después y con la vieja (no era esta la que se puso): %q", v)
	}
	if restos, _ := os.ReadDir(r.carpeta()); len(restos) != 0 {
		t.Errorf("quedan %v", restos)
	}
}

// TestSinFirmaBuenaNoSePoneNada: lo que no verifica con la clave embebida no llega a ponerse,
// venga de donde venga.
//
// VISTO EN ROJO (2026-12-29): sin comparar la suma en `bajar`, se puso el instalador cambiado.
func TestSinFirmaBuenaNoSePoneNada(t *testing.T) {
	const base = "/download/v4.6.0/"
	casos := map[string]struct {
		cambiar func(t *testing.T, r *release)
		quiero  error
	}{
		"instalador cambiado": {func(_ *testing.T, r *release) { r.ficheros[base+bundleOne] = "otro" }, errSuma},
		"sumas cambiadas": {func(_ *testing.T, r *release) {
			r.ficheros[base+sumasPublicas] = strings.Replace(r.ficheros[base+sumasPublicas], bundleOne, bundleOne+"x", 1)
		}, firma.ErrFirma},
		"otra clave": {func(t *testing.T, r *release) {
			otra := nuevaRelease(t)
			r.clave = otra.clave
			r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleOne: "one"})
		}, firma.ErrFirma},
		"sin firma": {func(_ *testing.T, r *release) { delete(r.ficheros, base+sumasPublicas+".sig") }, ErrAunNo},
		"sin sumas": {func(_ *testing.T, r *release) { delete(r.ficheros, base+sumasPublicas) }, ErrAunNo},
		"sumas de otra versión": {func(t *testing.T, r *release) {
			r.publicar(t, "4.6.0", "4.1.0", map[string]string{bundleOne: "one"})
		}, nil},
		"no está el de este equipo": {func(t *testing.T, r *release) {
			r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleDrive: "drive"})
		}, nil},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			r := nuevaRelease(t)
			r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleOne: "one"})
			c.cambiar(t, r)
			err := r.Poner(t.Context(), http.DefaultClient, "4.6.0", "4.5.2")
			if err == nil || (c.quiero != nil && !errors.Is(err, c.quiero)) {
				t.Errorf("%v; quiero %v", err, c.quiero)
			}
			if len(r.puestos) != 0 || r.PorReabrir("4.5.2", time.Time{}) != "" {
				t.Errorf("se puso %q", r.puestos)
			}
			if restos, _ := os.ReadDir(r.carpeta()); len(restos) != 0 {
				t.Errorf("quedan %v", restos)
			}
			// Que aún no estén las firmas no es que no se deje poner: se vuelve a intentar.
			if fallos := r.leer().Fallos; (fallos == 0) != (c.quiero == ErrAunNo) { //nolint:errorlint // el de la tabla
				t.Errorf("%d fallos apuntados", fallos)
			}
		})
	}
}

// TestLaQueNoSeDejaPonerNoSeBajaParaSiempre: tres intentos por versión; la siguiente empieza
// de cero.
func TestLaQueNoSeDejaPonerNoSeBajaParaSiempre(t *testing.T) {
	r := nuevaRelease(t)
	r.falla = escritorio.ErrSinPermiso
	r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleOne: "one"})
	for i := range maxFallos {
		if !r.SeDejaPoner("4.6.0") {
			t.Fatalf("se rinde tras %d", i)
		}
		if err := r.Poner(t.Context(), http.DefaultClient, "4.6.0", "4.5.2"); !errors.Is(err, escritorio.ErrSinPermiso) {
			t.Fatal(err)
		}
	}
	if r.SeDejaPoner("4.6.0") || !r.SeDejaPoner("4.7.0") {
		t.Error("no se cuenta por versión")
	}
	r.falla = nil
	r.publicar(t, "4.7.0", "4.7.0", map[string]string{bundleOne: "one"})
	if err := r.Poner(t.Context(), http.DefaultClient, "4.7.0", "4.5.2"); err != nil || r.leer().Fallos != 0 {
		t.Errorf("%v, %+v", err, r.leer())
	}
}

// TestSoloLaPoneUna: dos apps abiertas no la bajan a la vez, y el turno de una que se cerró a
// medias caduca.
func TestSoloLaPoneUna(t *testing.T) {
	r := nuevaRelease(t)
	r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleOne: "one"})
	soltar, err := r.turno()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Poner(t.Context(), http.DefaultClient, "4.6.0", "4.5.2"); !errors.Is(err, ErrOcupado) || len(r.pedidas) != 0 {
		t.Errorf("con otra en ello: %v, pide %q", err, r.pedidas)
	}
	viejo := time.Now().Add(-turnoCaduca - time.Minute)
	if err := os.Chtimes(filepath.Join(r.carpeta(), "en-curso"), viejo, viejo); err != nil {
		t.Fatal(err)
	}
	if err := r.Poner(t.Context(), http.DefaultClient, "4.6.0", "4.5.2"); err != nil {
		t.Errorf("con un turno caducado: %v", err)
	}
	soltar()
}

// TestDondeNoSePone: sin instalación propia, sin clave o sin paquete para el equipo, ni se pide.
func TestDondeNoSePone(t *testing.T) {
	for nombre, quitar := range map[string]func(*release){
		"no es una app instalada": func(r *release) {
			r.sistema.estaApp = func() (escritorio.Hermana, bool) { return escritorio.Hermana{}, false }
		},
		"sin clave":   func(r *release) { r.Novedades.clave = nil },
		"Windows ARM": func(r *release) { r.sistema.plataforma, r.sistema.arq = "windows", "arm64" },
	} {
		t.Run(nombre, func(t *testing.T) {
			r := nuevaRelease(t)
			r.publicar(t, "4.6.0", "4.6.0", map[string]string{bundleOne: "one"})
			quitar(r)
			if err := r.Poner(t.Context(), http.DefaultClient, "4.6.0", "4.5.2"); !errors.Is(err, ErrNoSePone) || len(r.pedidas) != 0 {
				t.Errorf("%v, pide %q", err, r.pedidas)
			}
		})
	}
}

// TestLosNombresSonLosQueSePublican: cada app pide el instalador del bundle que dice su
// FyneApp.toml, con el nombre que le pone `empaquetar.sh publicables`, y las sumas públicas
// se llaman como en el flujo que las sube.
func TestLosNombresSonLosQueSePublican(t *testing.T) {
	raiz := filepath.Join("..", "..", "..", "..")
	tomls, _ := filepath.Glob(filepath.Join(raiz, "apps", "fyne", "cmd", "*", "FyneApp.toml"))
	bundles := map[string]string{} // app → bundle
	for _, r := range tomls {
		b, err := os.ReadFile(r)
		if err != nil {
			t.Fatal(err)
		}
		if m := regexp.MustCompile(`(?m)^\s*bundle\s*=\s*"([a-z]+)"`).FindSubmatch(b); m != nil {
			bundles[filepath.Base(filepath.Dir(r))] = "sytue-" + string(m[1])
		}
	}
	if len(bundles) < 15 {
		t.Fatalf("solo %d apps con bundle: %v", len(bundles), bundles)
	}
	flujo, err := os.ReadFile(filepath.Join(raiz, ".github", "workflows", "release-desktop.yml"))
	if err != nil || !strings.Contains(string(flujo), sumasPublicas+".sig") {
		t.Errorf("release-desktop.yml ya no sube %s con su firma (%v)", sumasPublicas, err)
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("sin bash no se puede preguntar a empaquetar.sh")
	}
	for _, c := range [][2]string{{"linux", "amd64"}, {"linux", "arm64"}, {"windows", "amd64"}, {"macos", "arm64"}} {
		cmd := exec.Command("bash", filepath.Join(raiz, "apps", "fyne", "scripts", "empaquetar.sh"), "publicables", c[0])
		cmd.Env = append(os.Environ(), "SYTUE_LINUX_ARCH="+c[1])
		salida, err := cmd.Output()
		if err != nil {
			t.Fatalf("empaquetar.sh publicables %s: %v", c[0], err)
		}
		publicados := strings.Fields(string(salida))
		n := &Novedades{sistema: sistema{plataforma: c[0], arq: c[1]}}
		for app, bundle := range bundles {
			if f := n.fichero(app); !slices.Contains(publicados, f) || !strings.HasPrefix(f, bundle+"-") {
				t.Errorf("%s en %v pide %q; se publican %q", app, c, f, publicados)
			}
		}
	}
}
