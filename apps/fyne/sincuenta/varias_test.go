// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sincuenta

import (
	"errors"
	"net/url"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// suelta es una app de sin cuenta de mentira: hace lo que hacen todas (su ventana, su ciclo de
// vida, quién atiende los enlaces y el bucle al final) y lo apunta en un diario compartido.
type suelta struct {
	producto string
	diario   *[]string
	a        fyne.App
	w        fyne.Window
	// noCierra: tiene algo sin guardar y no deja cerrarse hasta que se llame a seguir.
	noCierra bool
	seguir   func()
}

func (s *suelta) apuntar(que string) { *s.diario = append(*s.diario, s.producto+":"+que) }

func (s *suelta) app() App {
	marca, _ := iconos.ProductoDe(s.producto)
	return App{Producto: s.producto, Marca: marca, Ejecutar: s.ejecutar}
}

func (s *suelta) ejecutar(a fyne.App) error {
	s.a = a
	a.Lifecycle().SetOnStarted(func() { s.apuntar("arranca") })
	a.Lifecycle().SetOnEnteredForeground(func() { s.apuntar("vuelve") })
	a.(fyne.URLHandler).SetOnOpenURL(func(u *url.URL) { s.apuntar(u.String()) })
	s.w = a.NewWindow(a.Metadata().Name)
	s.w.SetContent(widget.NewLabel(s.producto))
	s.w.SetOnClosed(func() { s.apuntar("cerrada") })
	local.GuardarAlCerrar(s.w, func(seguir func()) bool {
		if s.noCierra {
			s.seguir = seguir
			return false
		}
		s.apuntar("guarda")
		return true
	})
	s.w.ShowAndRun()
	return nil
}

// casaDePrueba es un binario sin cuenta con el Hub de principal y dos apps, ya corriendo.
func casaDePrueba(t *testing.T, movil bool) (c *casa, apps map[string]*suelta, diario *[]string) {
	t.Helper()
	diario = &[]string{}
	apps = map[string]*suelta{}
	suyas := make([]App, 3)
	for i, p := range []string{"one", "docs", "pdf"} {
		apps[p] = &suelta{producto: p, diario: diario}
		suyas[i] = apps[p].app()
	}
	a, dentro, office := test.NewTempApp(t), api.EnElConjunto, api.FormatosOffice
	api.FormatosOffice = true
	t.Cleanup(func() {
		api.EnElConjunto, api.FormatosOffice = dentro, office
		local.PonerAppsDentro(nil)
		ventanas.AntesDeSalir(nil)
	})
	c = nuevaCasa(a, movil, suyas...)
	if err := c.orden[0].ejecutar(); err != nil {
		t.Fatal(err)
	}
	a.Lifecycle().(interface{ OnStarted() func() }).OnStarted()()
	return c, apps, diario
}

func quiero(t *testing.T, diario *[]string, que ...string) {
	t.Helper()
	if !slices.Equal(*diario, que) {
		t.Errorf("ha pasado %q; quiero %q", *diario, que)
	}
	*diario = nil
}

func abrirDentro(t *testing.T, enlace string) {
	t.Helper()
	u, err := url.Parse(enlace)
	if err != nil {
		t.Fatal(err)
	}
	if !api.EnElConjunto(u) {
		t.Fatalf("%s sale del binario", enlace)
	}
}

// TestVariasSinCuentaCadaUnaConLoSuyo: cada app arranca una vez, cuando hace falta, con su
// nombre, sus enlaces y su ciclo de vida; lo de una no pisa lo de otra.
func TestVariasSinCuentaCadaUnaConLoSuyo(t *testing.T) {
	c, apps, diario := casaDePrueba(t, false)
	quiero(t, diario, "one:arranca")

	abrirDentro(t, "sytue-docs:/abrir?id=1")
	quiero(t, diario, "docs:arranca", "docs:sytue-docs:/abrir?id=1")
	abrirDentro(t, "sytue-docs:/abrir?id=2")
	quiero(t, diario, "docs:sytue-docs:/abrir?id=2")
	if got := apps["docs"].w.Title(); got != c.de("docs").app.Marca.Nombre() {
		t.Errorf("la ventana de Docus se llama %q", got)
	}
	if got := apps["docs"].a.Metadata().Custom["esquema"]; got != "sytue-docs" {
		t.Errorf("las altas de Docus volverían por %q", got)
	}

	// Lo que trae el sistema: un fichero, a la app de su formato; lo de nadie, a la principal.
	c.llega(&url.URL{Scheme: "file", Path: "/tmp/contrato.pdf"})
	c.llega(&url.URL{Scheme: "mailto", Opaque: "a@example.org"})
	quiero(t, diario, "pdf:arranca", "pdf:file:///tmp/contrato.pdf", "one:mailto:a@example.org")
	if api.EnElConjunto(&url.URL{Scheme: "sytue-photos", Path: "/abrir"}) {
		t.Error("un enlace a una app que no va dentro se queda aquí")
	}

	c.todas(func(d *cicloDe) func() { return d.entrar })
	quiero(t, diario, "one:vuelve", "docs:vuelve", "pdf:vuelve")

	// Cerrada, deja de contar, y volver a abrirla es empezar de nuevo.
	apps["docs"].w.Close()
	quiero(t, diario, "docs:cerrada")
	c.todas(func(d *cicloDe) func() { return d.entrar })
	quiero(t, diario, "one:vuelve", "pdf:vuelve")
	if err := c.abrirEnlace(c.de("docs"), ""); err != nil {
		t.Fatal(err)
	}
	quiero(t, diario, "docs:arranca")
}

// TestVariasSinCuentaCerrarLaPrincipalGuardaTodo: cerrar la principal, o salir para cambiar de
// modo, pasa antes por lo que guarda cada una; si una no puede, no se cierra nada más.
func TestVariasSinCuentaCerrarLaPrincipalGuardaTodo(t *testing.T) {
	c, _, diario := casaDePrueba(t, false)
	abrirDentro(t, "sytue-docs:/")
	abrirDentro(t, "sytue-pdf:/")
	*diario = nil
	c.orden[0].w.gestoDeCerrar()
	quiero(t, diario, "one:guarda", "docs:guarda", "docs:cerrada", "pdf:guarda", "pdf:cerrada", "one:cerrada")

	c, apps, diario := casaDePrueba(t, false)
	abrirDentro(t, "sytue-docs:/")
	*diario = nil
	apps["docs"].noCierra = true
	sale := 0
	ventanas.Saliendo()(func() { sale++ })
	quiero(t, diario)
	if sale != 0 {
		t.Fatal("sale con algo sin guardar en otra app")
	}
	apps["docs"].noCierra = false
	apps["docs"].seguir()
	quiero(t, diario, "docs:guarda", "docs:cerrada", "one:guarda")
	if sale != 1 {
		t.Errorf("guardado todo, sale %d veces", sale)
	}
	if c.encima != nil {
		t.Error("queda una app encima")
	}
}

// TestVariasSinCuentaEnElTelefonoUnaEncima: en el teléfono solo se ve la última ventana, así
// que abrir otra app cierra antes la que había, guardando.
func TestVariasSinCuentaEnElTelefonoUnaEncima(t *testing.T) {
	c, _, diario := casaDePrueba(t, true)
	abrirDentro(t, "sytue-docs:/")
	*diario = nil
	abrirDentro(t, "sytue-pdf:/x")
	quiero(t, diario, "docs:guarda", "docs:cerrada", "pdf:arranca", "pdf:sytue-pdf:/x")
	if c.encima != c.de("pdf") || c.de("docs").w != nil {
		t.Error("quedan dos apps abiertas encima de la principal")
	}
	// Un cierre que no llegó a ser no deja nada esperando: la persona la cierra después, y ya.
	c, apps, diario := casaDePrueba(t, true)
	abrirDentro(t, "sytue-docs:/")
	apps["docs"].noCierra = true
	abrirDentro(t, "sytue-pdf:/")
	apps["docs"].noCierra = false
	*diario = nil
	c.de("docs").w.gestoDeCerrar()
	quiero(t, diario, "docs:guarda", "docs:cerrada")
}

func TestVariasSinCuentaFalloTrasCrearVentanaEnElTelefono(t *testing.T) {
	c, _, diario := casaDePrueba(t, true)
	docs := c.de("docs")
	ejecutar := docs.app.Ejecutar
	docs.app.Ejecutar = func(a fyne.App) error {
		a.Lifecycle().SetOnEnteredForeground(func() { t.Error("revivió la app fallida") })
		w := a.NewWindow("incompleta")
		w.SetOnClosed(func() { *diario = append(*diario, "incompleta:cerrada") })
		return errors.New("no se pudo abrir el almacén")
	}
	*diario = nil
	abrirDentro(t, "sytue-docs:/")
	quiero(t, diario, "incompleta:cerrada")
	if c.encima != nil || docs.w != nil || docs.ciclo.entrar != nil {
		t.Fatal("la app fallida conserva su ventana o su ciclo de vida")
	}
	abrirDentro(t, "sytue-pdf:/")
	docs.app.Ejecutar = ejecutar
	abrirDentro(t, "sytue-docs:/")
	quiero(t, diario, "pdf:arranca", "pdf:sytue-pdf:/", "pdf:guarda", "pdf:cerrada", "docs:arranca", "docs:sytue-docs:/")
}

// TestVariasSinCuentaRetieneURLHastaArrancarYReintentaFallo: una URL que llega antes de
// OnStarted no se pierde ni se entrega sin ventana principal; y si una app secundaria
// falla al abrir, su hueco queda limpio para volver a intentarlo.
func TestVariasSinCuentaRetieneURLHastaArrancarYReintentaFallo(t *testing.T) {
	var diario []string
	fallaUnaVez := true
	one := &suelta{producto: "one", diario: &diario}
	docs := &suelta{producto: "docs", diario: &diario}
	docsApp := docs.app()
	orig := docsApp.Ejecutar
	docsApp.Ejecutar = func(a fyne.App) error {
		if fallaUnaVez {
			fallaUnaVez = false
			return errors.New("fallo temporal")
		}
		return orig(a)
	}
	a, dentro, office := test.NewTempApp(t), api.EnElConjunto, api.FormatosOffice
	t.Cleanup(func() {
		api.EnElConjunto, api.FormatosOffice = dentro, office
		local.PonerAppsDentro(nil)
		ventanas.AntesDeSalir(nil)
	})
	c := nuevaCasa(a, false, one.app(), docsApp)
	if err := c.orden[0].ejecutar(); err != nil {
		t.Fatal(err)
	}
	// Llega un fichero antes de OnStarted: debe retenerse hasta que la app arranque.
	c.llega(&url.URL{Scheme: "file", Path: "/tmp/nota.docx"})
	if len(diario) != 0 {
		t.Fatalf("entregó enlace antes de OnStarted: %v", diario)
	}
	a.Lifecycle().(interface{ OnStarted() func() }).OnStarted()()
	// Primer intento de docs falló: su ventana no debe quedar ocupada por la de error.
	if c.de("docs").w != nil {
		t.Fatal("tras fallar Ejecutar, v.w quedó apuntando a la ventana de error")
	}
	// Segundo intento ya abre normalmente.
	diario = nil
	abrirDentro(t, "sytue-docs:/abrir?id=7")
	quiero(t, &diario, "docs:arranca", "docs:sytue-docs:/abrir?id=7")
}
