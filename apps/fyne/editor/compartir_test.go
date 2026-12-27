// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

type portapapelesFalso struct{ s string }

func (p *portapapelesFalso) Content() string     { return p.s }
func (p *portapapelesFalso) SetContent(s string) { p.s = s }

// servicioCompartir contesta como `/permissions` y `/shares` del servicio.
type servicioCompartir struct {
	mu        sync.Mutex
	prohibido bool
	permisos  string
	enlaces   string
	politica  string // vacía: el servicio no la da
	rechazo   string // el código con el que se niega a crear un enlace
	vistos    []string
}

func (s *servicioCompartir) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cuerpo, _ := io.ReadAll(r.Body)
	s.vistos = append(s.vistos, r.Method+" "+r.URL.Path+" "+string(cuerpo))
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/documents/d1/permissions":
		if s.prohibido {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = io.WriteString(w, `{"permissions":[`+s.permisos+`]}`)
	case "GET /api/v1/documents/d1/shares":
		_, _ = io.WriteString(w, `{"shares":[`+s.enlaces+`]}`)
	case "GET /api/v1/link-policy":
		if s.politica == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, s.politica)
	case "PUT /api/v1/link-policy":
		_, _ = io.WriteString(w, `{"max_days":7,"adjusted":2}`)
	case "POST /api/v1/documents/d1/shares":
		if s.rechazo != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":{"code":"`+s.rechazo+`"}}`)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"share":{"id":"s1","role":"viewer","token":"abc"}}`)
	case "POST /api/v1/directory:resolve":
		// El directorio de Sytue ID: luis y ana son de la organización; nadie más.
		switch {
		case strings.Contains(string(cuerpo), "luis@x.eu"):
			_, _ = io.WriteString(w, `{"user_id":"sub-luis","email":"luis@x.eu","name":"Luis"}`)
		case strings.Contains(string(cuerpo), "sub-ana"):
			_, _ = io.WriteString(w, `{"user_id":"sub-ana","email":"ana@x.eu","name":"Ana Pérez"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func compartirDePrueba(t *testing.T, s *servicioCompartir) (*Compartir, *portapapelesFalso) {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	pp := &portapapelesFalso{}
	c := &Compartir{
		Svc: api.NewDocs(srv.URL, nil, srv.Client()), ID: "d1", Titulo: "Acta",
		Enlace: "https://docus.sytue.eu/docus/edit?id=d1", EnlacePublico: func(tok string) string { return "https://docus.sytue.eu/docus/s/" + tok },
		Portapapeles: pp, Lanzar: func(f func()) { f() }, Avisos: ui.NuevaPilaAvisos(),
		Dir: api.NewDirectorio(srv.URL, nil, srv.Client()),
	}
	return c, pp
}

// TestGestionarAcceso: el diálogo pide quién tiene acceso, «Toda mi organización» da
// acceso de lector al tenant, al propietario no se le ofrece quitarlo y crear un enlace
// lo copia. Y quien no es propietario ve la frase de la web, no un diálogo vacío.
func TestGestionarAcceso(t *testing.T) {
	s := &servicioCompartir{permisos: `{"principal_kind":"user","principal_id":"sub-ana","role":"owner"}`}
	c, pp := compartirDePrueba(t, s)
	lienzo := software.NewCanvas()
	lienzo.Resize(fyne.NewSize(1280, 800))
	c.Gestionar(lienzo)
	if c.cargando || c.denegado || len(c.permisos) != 1 {
		t.Fatalf("tras cargar: cargando %v, denegado %v, %d permisos", c.cargando, c.denegado, len(c.permisos))
	}
	if c.toda() {
		t.Error("sin permiso de tenant, «Solo las personas que yo elija» es la elegida")
	}
	c.alcance(true)
	c.crearEnlace()
	if pp.s != "https://docus.sytue.eu/docus/s/abc" || c.nuevo == nil {
		t.Errorf("crear un enlace lo copia: %q", pp.s)
	}
	c.quien.PonerTexto("  luis@x.eu ")
	c.papel.Elegida = 2
	c.conceder()
	s.mu.Lock()
	vistos := strings.Join(s.vistos, "\n")
	s.mu.Unlock()
	for _, quiero := range []string{
		`PUT /api/v1/documents/d1/permissions {"principal_id":"","principal_kind":"tenant","role":"viewer"}`,
		`POST /api/v1/documents/d1/shares {"role":"viewer"}`,
		// La dirección se guarda por su `sub`: con la dirección tal cual, el acceso no abría nada.
		`PUT /api/v1/documents/d1/permissions {"principal_id":"sub-luis","principal_kind":"user","role":"editor"}`,
	} {
		if !strings.Contains(vistos, quiero) {
			t.Errorf("falta %s en:\n%s", quiero, vistos)
		}
	}
	lienzo.Capture() // un token de color inventado entra en pánico AL PINTAR
	if c.nombres["sub-ana"].Nombre != "Ana Pérez" {
		t.Errorf("con quién está compartido se enseña por su nombre: %+v", c.nombres)
	}
	// Una dirección que no es de nadie de la organización no se concede.
	antes := len(s.vistos)
	c.quien.PonerTexto("extrana@y.eu")
	c.conceder()
	s.mu.Lock()
	for _, v := range s.vistos[antes:] {
		if strings.HasPrefix(v, "PUT ") {
			t.Errorf("se ha concedido a quien no es de la organización: %s", v)
		}
	}
	s.mu.Unlock()

	otro, _ := compartirDePrueba(t, &servicioCompartir{prohibido: true})
	otro.Gestionar(lienzo)
	if !otro.denegado {
		t.Error("con un 403 se dice que solo el propietario puede cambiar el acceso")
	}
}

// TestElPanelCopiaElEnlace: «Copiar enlace» copia la dirección del documento en la web.
func TestElPanelCopiaElEnlace(t *testing.T) {
	c, pp := compartirDePrueba(t, &servicioCompartir{})
	panel := c.Panel(func() {}, func() {})
	var copiar *ui.Boton
	var ir func(o fyne.CanvasObject)
	ir = func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == "share.copy" {
			copiar = b
		}
		if k, ok := o.(*fyne.Container); ok {
			for _, h := range k.Objects {
				ir(h)
			}
		}
	}
	ir(panel)
	if copiar == nil {
		t.Fatal("el panel no tiene «Copiar enlace»")
	}
	copiar.Tapped(nil)
	if pp.s != "https://docus.sytue.eu/docus/edit?id=d1" || copiar.Texto != "share.copied" {
		t.Errorf("copiado %q, el botón dice %q", pp.s, copiar.Texto)
	}
}

func (s *servicioCompartir) visto(prefijo string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range slices.Backward(s.vistos) {
		if strings.HasPrefix(v, prefijo) {
			return v
		}
	}
	return ""
}

// TestLosEnlacesLlevanCaducidadYContrasena: el enlace nuevo caduca al final del día local
// elegido y con su contraseña; a uno que ya existe se le pone, se le cambia y se le quita; y
// quien administra la organización cambia la vida máxima.
func TestLosEnlacesLlevanCaducidadYContrasena(t *testing.T) {
	s := &servicioCompartir{
		enlaces: `{"id":"s1","role":"viewer","expires_at":"2027-01-31T22:59:59Z","policy_adjusted_at":"2026-12-01T00:00:00Z","has_password":true},` +
			`{"id":"s0","role":"viewer","revoked_at":"2026-12-01T00:00:00Z","has_password":false}`,
		politica: `{"max_days":30,"can_manage":true}`,
	}
	c, _ := compartirDePrueba(t, s)
	for _, ancho := range []float32{1280, 390} {
		lienzo := software.NewCanvas()
		lienzo.Resize(fyne.NewSize(ancho, 800))
		c.Gestionar(lienzo)
		c.editarClave("s1")
		lienzo.Capture()
	}
	if c.politica == nil || c.politica.MaxDays != 30 || c.techo.Texto() != "30" {
		t.Fatalf("la política: %+v, el campo dice %q", c.politica, c.techo.Texto())
	}
	if got := c.detalleEnlace(c.enlaces[0]); got != "share.role.viewer · share.expires · share.adjusted · share.password.on" {
		t.Errorf("el enlace dice %q", got)
	}
	if got := c.detalleEnlace(api.DocShare{Role: "editor"}); got != "share.role.editor · share.noExpiry" {
		t.Errorf("sin caducidad dice %q", got)
	}

	// Lo que no es una fecha o se queda corto no se manda.
	for _, x := range []struct {
		caduca, clave string
		inerte        bool
	}{{"", "", false}, {"31/02/2027", "", true}, {"", "corta", true}, {"31/01/2027", "larga y secreta", false}} {
		c.caduca.PonerTexto(x.caduca)
		c.clave.PonerTexto(x.clave)
		c.ajustarEnlaces()
		if c.crear.Inerte != x.inerte {
			t.Errorf("con %q y %q, «Crear un enlace» inerte: %v", x.caduca, x.clave, c.crear.Inerte)
		}
	}
	c.crearEnlace()
	hasta := time.Date(2027, 1, 31, 23, 59, 59, 0, time.Local).UTC().Format(time.RFC3339)
	quiero := `POST /api/v1/documents/d1/shares {"expires_at":"` + hasta + `","password":"larga y secreta","role":"viewer"}`
	if got := s.visto("POST /api/v1/documents/d1/shares"); got != quiero {
		t.Errorf("se crea con %s", got)
	}
	if c.clave.Texto() != "" {
		t.Error("la contraseña se queda escrita tras crear el enlace")
	}

	// La contraseña de un enlace que ya existe.
	c.claveNueva.PonerTexto("otra contraseña")
	c.guardarClave.Tapped(nil)
	if got := s.visto("PUT /api/v1/documents/d1/shares/s1/password"); !strings.HasSuffix(got, `{"password":"otra contraseña"}`) || c.editando != "" {
		t.Errorf("cambiarla: %s, editando %q", got, c.editando)
	}
	c.cambiarClave("s1", "")
	if got := s.visto("PUT /api/v1/documents/d1/shares/s1/password"); !strings.HasSuffix(got, `{"password":""}`) {
		t.Errorf("quitarla: %s", got)
	}

	// La vida máxima.
	c.techo.PonerTexto("3651")
	c.guardarTecho()
	if got := s.visto("PUT /api/v1/link-policy"); got != "" {
		t.Errorf("fuera de rango se ha mandado %s", got)
	}
	c.techo.PonerTexto("7")
	c.guardarTecho()
	if got := s.visto("PUT /api/v1/link-policy"); got != `PUT /api/v1/link-policy {"max_days":7}` || c.politica.MaxDays != 7 || !c.politica.CanManage {
		t.Errorf("la política: %s, queda %+v", got, c.politica)
	}
}

// TestElFalloDelEnlaceDicePorQue: una fecha que la organización no permite no es «no se ha
// podido crear el enlace».
func TestElFalloDelEnlaceDicePorQue(t *testing.T) {
	for codigo, quiero := range map[string]string{
		"share_expiry_too_far":   "share.expiry.rejected",
		"share_expiry_past":      "share.expiry.rejected",
		"share_password_invalid": "share.password.failed",
		"bad_request":            "share.linkFailed",
	} {
		c, _ := compartirDePrueba(t, &servicioCompartir{rechazo: codigo})
		var dichas []string
		c.T = func(k string, _ i18n.Vars) string { dichas = append(dichas, k); return k }
		lienzo := software.NewCanvas()
		lienzo.Resize(fyne.NewSize(1280, 800))
		c.Gestionar(lienzo)
		if c.politica != nil {
			t.Fatal("sin política el diálogo funciona igual")
		}
		dichas = nil
		c.crearEnlace()
		if !slices.Contains(dichas, quiero) || c.nuevo != nil {
			t.Errorf("%s: no se dice %s", codigo, quiero)
		}
	}
}
