// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package novedades

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// servidor contesta como GitHub en `/releases/latest`: una redirección a la etiqueta.
func servidor(t *testing.T, a *string, codigo int) (*Novedades, *[]*http.Request) {
	t.Helper()
	var vistas []*http.Request
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vistas = append(vistas, r)
		if *a != "" {
			w.Header().Set("Location", *a)
		}
		w.WriteHeader(codigo)
	}))
	t.Cleanup(s.Close)
	n := Abrir(filepath.Join(t.TempDir(), "novedades.json"), t.TempDir())
	n.publicadas = s.URL + "/thinkddr/sytue-suite/releases/"
	return n, &vistas
}

// TestBuscarLeeLaEtiquetaSinSeguirla: una sola petición, sin cuerpo y sin decir quién ni qué
// versión pregunta; la versión sale de la redirección.
func TestBuscarLeeLaEtiquetaSinSeguirla(t *testing.T) {
	a := "/thinkddr/sytue-suite/releases/tag/v4.6.0"
	n, vistas := servidor(t, &a, http.StatusFound)
	for _, c := range []struct{ actual, quiero string }{{"4.5.2", "4.6.0"}, {"4.6.0", ""}, {"5.0.0", ""}, {"", ""}} {
		v, err := n.Buscar(t.Context(), http.DefaultClient, c.actual)
		if err != nil || v != c.quiero {
			t.Errorf("con la %q: %q, %v; quiero %q", c.actual, v, err, c.quiero)
		}
	}
	if len(*vistas) != 4 {
		t.Fatalf("%d peticiones para cuatro búsquedas: se siguió la redirección", len(*vistas))
	}
	r := (*vistas)[0]
	if r.Method != http.MethodHead || r.UserAgent() != "Sytue" || r.URL.RawQuery != "" || len(r.Cookies()) != 0 {
		t.Errorf("la petición dice de más: %s %s %v", r.Method, r.URL, r.Header)
	}
}

// TestLoQueNoEsUnaVersionNoSeCree: otra página, otro sitio, una etiqueta que no es x.y.z o un
// error no son una versión nueva, y no se apunta como mirado (se vuelve a intentar).
func TestLoQueNoEsUnaVersionNoSeCree(t *testing.T) {
	for nombre, c := range map[string]struct {
		a      string
		codigo int
	}{
		"otro sitio":     {"https://ejemplo.eu/thinkddr/sytue-suite/releases/tag/v9.0.0", http.StatusFound},
		"otro proyecto":  {"/otro/cosa/releases/tag/v9.0.0", http.StatusFound},
		"entrar":         {"/login?return_to=x", http.StatusFound},
		"no es x.y.z":    {"/thinkddr/sytue-suite/releases/tag/play-fgs-demos", http.StatusFound},
		"sin redirigir":  {"/thinkddr/sytue-suite/releases/tag/v9.0.0", http.StatusOK},
		"sin release":    {"", http.StatusNotFound},
		"sin Location":   {"", http.StatusFound},
		"la lista vacía": {"/thinkddr/sytue-suite/releases", http.StatusFound},
	} {
		t.Run(nombre, func(t *testing.T) {
			n, _ := servidor(t, &c.a, c.codigo)
			if err := n.Encender(true); err != nil {
				t.Fatal(err)
			}
			if v, err := n.Buscar(t.Context(), http.DefaultClient, "1.0.0"); !errors.Is(err, ErrRespuesta) || v != "" {
				t.Errorf("%q, %v; quiero ErrRespuesta", v, err)
			}
			if !n.Toca(time.Now()) || n.Pendiente("1.0.0") != "" {
				t.Error("se dio por mirado")
			}
		})
	}
}

// TestApagadoDeFabrica (R-RED): recién instalada no toca mirar, no se pide permiso al portero
// y no se enseña nada; encendido, una vez al día y un aviso por versión.
func TestApagadoDeFabrica(t *testing.T) {
	a := "/thinkddr/sytue-suite/releases/tag/v4.6.0"
	n, _ := servidor(t, &a, http.StatusFound)
	if n.Encendido() || n.Toca(time.Now()) || n.Destinos() != nil {
		t.Fatal("de fábrica mira si hay versiones nuevas")
	}
	// «Buscar actualizaciones» a mano no lo enciende.
	if v, err := n.Buscar(t.Context(), http.DefaultClient, "4.5.2"); v != "4.6.0" || err != nil {
		t.Fatal(v, err)
	}
	if n.Encendido() || n.Pendiente("4.5.2") != "" {
		t.Error("buscar una vez lo deja encendido")
	}
	if err := n.Encender(true); err != nil {
		t.Fatal(err)
	}
	ahora := time.Now()
	if n.Toca(ahora) {
		t.Error("se acaba de mirar y vuelve a tocar")
	}
	if !n.Toca(ahora.Add(CadaCuanto+time.Minute)) || !n.Toca(ahora.Add(-time.Hour)) {
		t.Error("ni al día siguiente ni con el reloj atrás vuelve a tocar")
	}
	if v := n.Pendiente("4.5.2"); v != "4.6.0" {
		t.Errorf("pendiente %q", v)
	}
	if v := n.Pendiente("4.6.0"); v != "" {
		t.Errorf("ya puesta, sigue pendiente %q", v)
	}
	// Otra app del equipo lee lo mismo: un solo aviso por versión.
	otra := Abrir(n.ruta, n.cache)
	if !n.PorAvisar("4.6.0") || otra.PorAvisar("4.6.0") || !otra.PorAvisar("4.7.0") {
		t.Error("el aviso se repite en cada app")
	}
	if err := otra.Encender(false); err != nil {
		t.Fatal(err)
	}
	if n.Encendido() || n.Toca(ahora.Add(48*time.Hour)) || n.Pendiente("4.5.2") != "" {
		t.Error("apagado en una app, otra sigue mirando")
	}
}

// TestSoloDejaSalirAGitHub: el destino que se declara es el de la página, con TLS y con su
// motivo, y el portero no deja salir a ningún otro sitio con ese propósito.
func TestSoloDejaSalirAGitHub(t *testing.T) {
	n := Abrir(filepath.Join(t.TempDir(), "novedades.json"), t.TempDir())
	p := red.Abrir("")
	p.Fuente(func() []red.Destino { return n.Destinos() })
	if err := p.Permitido(red.Novedades, "github.com", 443, true); !errors.Is(err, red.ErrDenegado) {
		t.Errorf("apagado: %v", err)
	}
	if err := n.Encender(true); err != nil {
		t.Fatal(err)
	}
	if err := p.Permitido(red.Novedades, "github.com", 443, true); err != nil {
		t.Errorf("encendido: %v", err)
	}
	// Los sitios desde los que GitHub sirve los ficheros, solo donde la versión se pone sola.
	const ficheros = "release-assets.githubusercontent.com"
	if err := p.Permitido(red.Novedades, ficheros, 443, true); !errors.Is(err, red.ErrDenegado) {
		t.Errorf("deja bajar donde no se pone nada: %v", err)
	}
	n.sistema.plataforma, n.sistema.arq = "linux", "amd64"
	n.sistema.estaApp = func() (escritorio.Hermana, bool) { return escritorio.Hermana{App: "notes"}, true }
	if err := p.Permitido(red.Novedades, ficheros, 443, true); err != nil {
		t.Errorf("no deja bajar: %v", err)
	}
	for _, h := range []string{"api.github.com", "raw.githubusercontent.com", "sytue.eu", "one.sytue.eu"} {
		if err := p.Permitido(red.Novedades, h, 443, true); !errors.Is(err, red.ErrDenegado) {
			t.Errorf("deja salir a %s", h)
		}
	}
	if err := p.Permitido(red.Correo, "github.com", 443, true); !errors.Is(err, red.ErrDenegado) {
		t.Error("vale para otro propósito")
	}
	u, err := url.Parse(Pagina)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" {
		t.Errorf("la página es %q", Pagina)
	}
	// Sin conexión manda sobre todo.
	if err := p.PonerSinConexion(true); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Buscar(context.Background(), p.Cliente(red.Novedades), "1.0.0"); !errors.Is(err, red.ErrDenegado) {
		t.Errorf("«Sin conexión»: %v", err)
	}
}

// TestEnLasTiendasActualizaLaTienda: dentro de Flatpak o Snap no se ofrece.
func TestEnLasTiendasActualizaLaTienda(t *testing.T) {
	for _, v := range []string{"FLATPAK_ID", "SNAP"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv(v, "eu.sytue.notes")
			if SeOfrece() {
				t.Error("se ofrece buscar versiones donde las pone la tienda")
			}
		})
	}
}
