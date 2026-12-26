// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"net/url"
	"path/filepath"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// mailMontado es la sección como la deja conjunto.Solo antes de la escena: montada con
// la sesión de verdad (y la app de pruebas con el esquema de Mail, appDeMail) sobre la
// ventana del driver de pruebas, sin arrancar. Con `err`, Montar ha fallado (montada es
// nil) y Solo enseñaría `matrix.failed`; los receptores de enlaces ya estaban puestos.
type mailMontado struct {
	app     appDeMail
	suite   *sesion.Suite
	ventana fyne.Window
	montada *conjunto.Montada
	err     error
	red     *redDeMentira
}

// montarMail monta la sección. `antes` corre con la sesión ya abierta y antes de montar:
// es donde el anfitrión de un conjunto declara sus secciones (Suite.ConSecciones).
func montarMail(t *testing.T, antes func(*sesion.Suite)) mailMontado {
	t.Helper()
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(casa, ".cache"))
	keyring.MockInit()

	// Montar no habla con nadie: lo que pidiera, lo apunta esta red.
	red := &redDeMentira{}
	anterior := api.Transporte
	api.Transporte = red
	t.Cleanup(func() { api.Transporte = anterior })

	a := appDeMail{App: test.NewApp(), abiertas: make(chan *url.URL, 1), entregar: new(func(*url.URL))}
	t.Cleanup(a.Quit)
	s := sesion.Abrir(a, apexDePrueba)
	if antes != nil {
		antes(s)
	}
	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	// La ventana como la deja conjunto.Solo antes de montar.
	w := a.NewWindow("Sytue Mail")
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	c := &conjunto.Contexto{
		Suite: s.Seccion(Seccion.Producto), App: a, Traductor: tr, Ventana: w,
		Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Mail",
	}
	m, err := Seccion.Montar(c)
	// Sin la libreta de Contacts (esta app no puede abrir su almacenamiento privado)
	// Mail se monta igual. VISTO EN ROJO (2026-12-06): con el error de la libreta
	// devuelto por newMailStorage, «Montar: …ErrTrabajoCompartidoNoDisponible».
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	if m != nil {
		t.Cleanup(m.Cerrar)
	}
	return mailMontado{app: a, suite: s, ventana: w, montada: m, err: err, red: red}
}

// entregar le da `enlace` a la app como se lo da el sistema (fyne.URLHandler), en el
// hilo de la interfaz, y espera a que lo que eso encole haya corrido.
func (m mailMontado) entregar(t *testing.T, enlace string) {
	t.Helper()
	u, err := url.Parse(enlace)
	if err != nil {
		t.Fatal(err)
	}
	fyne.DoAndWait(func() { (*m.app.entregar)(u) })
	fyne.DoAndWait(func() {})
}

// TestMailSeMontaSinCargarNada: Montar construye la sección sin escena que valga: no
// falla, deja su contenido, la barra, lo que hay que hacer con escena y al cerrar, y no
// ha arrancado nada (ni el correo privado, ni la libreta, ni una petición a la red).
// Es lo que Solo hace antes de `CuandoHayaEscena`, y lo que hará Sytue Mail al abrir.
// La ventana se queda en la medida de Mail en la web, 1280×744, como la dejaba su `main`.
func TestMailSeMontaSinCargarNada(t *testing.T) {
	m := montarMail(t, nil)
	m.red.mu.Lock()
	pedidas := append([]peticion(nil), m.red.pedidas...)
	m.red.mu.Unlock()
	if len(pedidas) != 0 {
		t.Fatalf("Montar ha hecho %d peticiones: %v", len(pedidas), pedidas)
	}
	if got := m.ventana.Canvas().Size(); got != fyne.NewSize(anchoVentana, altoVentana) {
		t.Fatalf("la ventana mide %v; Mail abre en 1280×744", got)
	}
	if m.montada.Objeto == nil || m.montada.Arrancar == nil || m.montada.Cerrar == nil || m.montada.Barra == nil {
		t.Fatalf("la sección montada no trae contenido, arranque, cierre o barra: %+v", m.montada)
	}
}

// TestMailEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga en
// los idiomas de la suite.
func TestMailEsSuProducto(t *testing.T) {
	if Seccion.Producto != "mail" || Seccion.Marca.Clave() != Seccion.Producto {
		t.Fatalf("Producto %q, marca %q", Seccion.Producto, Seccion.Marca.Clave())
	}
	if Seccion.Widget == nil || Seccion.Montar == nil {
		t.Fatal("sin widget o sin con qué montarse")
	}
	for _, l := range []i18n.Locale{"es", "en", "de"} {
		if _, err := Seccion.Traductor(l); err != nil {
			t.Errorf("%s: %v", l, err)
		}
	}
}

// noEncontrados cuenta las veces que la sesión enseña la página «no encontrada».
func (m mailMontado) noEncontrados() *atomic.Int32 {
	var n atomic.Int32
	m.suite.AlNoEncontrar(func() { n.Add(1) })
	return &n
}

// TestLosEnlacesDeMailLleganAMail: lo que Mail atiende —el aviso de un correo, el de un
// buzón compartido y «Redactar» desde otra app— espera al buzón sin decir nada, y una
// ruta de Mail que no atiende enseña «no encontrado», como hacía su `main`.
//
// VISTO EN ROJO quitando de su receptor el caso de la ruta que Mail no atiende.
func TestLosEnlacesDeMailLleganAMail(t *testing.T) {
	m := montarMail(t, nil)
	n := m.noEncontrados()
	for _, enlace := range []string{
		"sytue-mail:/mail/?thread=hilo-1",
		"sytue-mail:/mail/?mailbox=compartido-1",
		"sytue-mail:/mail/?action=compose&to=ada%40sytue.eu",
		"sytue-mail:",
	} {
		m.entregar(t, enlace)
		if got := n.Load(); got != 0 {
			t.Fatalf("%s: «no encontrado» %d veces; es de Mail", enlace, got)
		}
	}
	m.entregar(t, "sytue-mail:/mail/no/existe")
	if got := n.Load(); got != 1 {
		t.Fatalf("una ruta que Mail no atiende: «no encontrado» %d veces, quiero 1", got)
	}
}

// TestMailtoEsDeMail: un `mailto:` y un fichero del equipo son de Mail, que los atiende
// (esperan al buzón; no son «no encontrado»). En un conjunto (Sytue Mail con Contacts,
// `cmd/mail/conjunto.go`) la sesión reparte por esquema, y lo que no es de ninguna sección
// tiene que seguir llegando a Mail, la principal: un esquema ajeno que Mail no atiende lo dice
// ella («no encontrado»), y no se pierde en Contacts.
//
// VISTO EN ROJO (24-12-2026) sin LeerMailto ni FicheroLocal en su receptor.
func TestMailtoEsDeMail(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		antes  func(*sesion.Suite)
	}{
		{"suelta", nil},
		{"con Contacts", func(s *sesion.Suite) { s.ConSecciones(func(string) {}, "contacts") }},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			m := montarMail(t, caso.antes)
			n := m.noEncontrados()
			for _, enlace := range []string{"mailto:ada@sytue.eu?subject=Hola", "file:///home/ada/acta%20final.pdf"} {
				m.entregar(t, enlace)
				if got := n.Load(); got != 0 {
					t.Fatalf("%s: «no encontrado» %d veces; es de Mail", enlace, got)
				}
			}
			m.entregar(t, "tel:+34600000000")
			if got := n.Load(); got != 1 {
				t.Fatalf("`tel:` no ha llegado a Mail: «no encontrado» %d veces, quiero 1", got)
			}
		})
	}
}
