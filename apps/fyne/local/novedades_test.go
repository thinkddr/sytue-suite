// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build edicionlocal

package local

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"maps"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// githubDePrueba atiende github.com para el permiso puntual del portero: redirige
// `/releases/latest` a la etiqueta de `version` y sirve sus ficheros.
func githubDePrueba(t *testing.T, p *red.Portero, version string, ficheros map[string]string) (peticiones *[]string) {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"github.com"}, IsCA: true, BasicConstraintsValid: true,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	peticiones = new([]string)
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*peticiones = append(*peticiones, r.Method+" "+r.Host+r.URL.Path)
		if f, ok := strings.CutPrefix(r.URL.Path, "/thinkddr/sytue-suite/releases/download/v"+version+"/"); ok {
			if c, ok := ficheros[f]; ok {
				_, _ = w.Write([]byte(c))
				return
			}
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, strings.TrimSuffix(r.URL.Path, "latest")+"tag/v"+version, http.StatusFound)
	}))
	s.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: clave}}, MinVersion: tls.VersionTLS12}
	s.StartTLS()
	t.Cleanup(s.Close)
	raices := x509.NewCertPool()
	raices.AddCert(cert)
	p.PuntualDePrueba(func(ctx context.Context, red, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, red, s.Listener.Addr().String())
	}, raices)
	return peticiones
}

// textosVisibles son los rótulos que se ven en o.
func textosVisibles(o fyne.CanvasObject) (textos []string) {
	for _, x := range test.LaidOutObjects(o) {
		switch x := x.(type) {
		case *widget.Label:
			if x.Visible() {
				textos = append(textos, x.Text)
			}
		case *widget.Button:
			if x.Visible() {
				textos = append(textos, x.Text)
			}
		case *ui.Boton:
			if x.Visible() {
				textos = append(textos, x.Texto)
			}
		}
	}
	return textos
}

// novedadesDePrueba abre una app con la versión 4.5.2 cuando la publicada es la 4.6.0, y
// da su ventana y lo que se le ha pedido a GitHub.
func novedadesDePrueba(t *testing.T, ficheros map[string]string) (l *App, w fyne.Window, peticiones *[]string) {
	t.Helper()
	if !seOfrecenNovedades() {
		t.Skip("en este sistema las versiones las pone una tienda")
	}
	t.Setenv("SYTUE_IDIOMA", "es")
	casaDePrueba(t)
	l, err := abrirDePrueba(t, "notes")
	if err != nil {
		t.Fatal(err)
	}
	l.A = conVersion{l.A}
	peticiones = githubDePrueba(t, l.Red, "4.6.0", ficheros)
	return l, l.A.NewWindow("novedades"), peticiones
}

// enAjustes pinta lo de Ajustes → Acerca de y da su casilla y su botón de buscar.
func enAjustes(t *testing.T, l *App, w fyne.Window) (encender *widget.Check, buscar *widget.Button) {
	t.Helper()
	caja := l.ajustesNovedades(w)
	w.SetContent(caja)
	w.Resize(fyne.NewSize(900, 500))
	for _, o := range test.LaidOutObjects(caja) {
		switch o := o.(type) {
		case *widget.Check:
			encender = o
		case *widget.Button:
			if o.Text == "Buscar actualizaciones" {
				buscar = o
			}
		}
	}
	if encender == nil || buscar == nil {
		t.Fatal("faltan la casilla o el botón de buscar")
	}
	return encender, buscar
}

func boton(t *testing.T, w fyne.Window, rotulo string) *widget.Button {
	t.Helper()
	for _, o := range test.LaidOutObjects(w.Content()) {
		if b, ok := o.(*widget.Button); ok && b.Text == rotulo && b.Visible() {
			return b
		}
	}
	t.Fatalf("no está el botón %q: %q", rotulo, textosVisibles(w.Content()))
	return nil
}

func (l *App) enBarraDePrueba(w fyne.Window, rotulo string) bool {
	return slices.Contains(textosVisibles(l.Montar(w, iconos.Notes, layout.NewSpacer())), rotulo)
}

func sitiosDeRed(l *App) (hosts []string) {
	for _, d := range l.Red.Destinos() {
		hosts = append(hosts, d.Host)
	}
	slices.Sort(hosts)
	return hosts
}

// TestElAvisoDeVersionesNuevas, donde la app no se puede poner al día sola (la edición, un
// `go run`): en Ajustes → Acerca de, apagado de fábrica; «Buscar actualizaciones» pregunta esa
// vez, dice qué hay y no enciende nada; encendido, github.com sale en Ajustes → Red y la barra
// lleva a la página de la versión; apagado, desaparecen.
//
// VISTO EN ROJO (2026-12-29): con Pendiente sin mirar si estaba encendido, la barra lo enseñó
// también apagado; con `Red.Cliente` en vez del permiso puntual, el gesto no llegó a preguntar.
func TestElAvisoDeVersionesNuevas(t *testing.T) {
	l, w, peticiones := novedadesDePrueba(t, nil)
	const ver = "Ver la versión 4.6.0"
	encender, _ := enAjustes(t, l, w)
	if encender.Text != "Avisar cuando haya una versión nueva" {
		t.Errorf("la casilla promete %q", encender.Text)
	}
	if encender.Checked || l.Novedades.Encendido() || len(sitiosDeRed(l)) != 0 || l.enBarraDePrueba(w, ver) {
		t.Fatal("de fábrica está encendido")
	}

	encender, buscar := enAjustes(t, l, w)
	test.Tap(buscar)
	esperar(t, w, "Hay una versión nueva de Sytue Notepads")
	if len(*peticiones) != 1 || (*peticiones)[0] != "HEAD github.com/thinkddr/sytue-suite/releases/latest" {
		t.Fatalf("peticiones %q", *peticiones)
	}
	boton(t, w, ver)
	if encender.Checked || l.Novedades.Encendido() || len(sitiosDeRed(l)) != 0 || l.enBarraDePrueba(w, ver) {
		t.Error("buscar una vez lo deja encendido")
	}

	encender.SetChecked(true)
	if !l.Novedades.Encendido() || !slices.Equal(sitiosDeRed(l), []string{"github.com"}) || !l.enBarraDePrueba(w, ver) {
		t.Errorf("encendido: %v, red %q", l.Novedades.Encendido(), sitiosDeRed(l))
	}
	encender.SetChecked(false)
	if l.Novedades.Encendido() || len(sitiosDeRed(l)) != 0 || l.enBarraDePrueba(w, ver) {
		t.Error("apagado, sigue")
	}
}

// TestLaActualizacionAutomatica, en una app instalada: «Actualizar a la versión…» la baja, la
// comprueba y la deja puesta; la app sigue abierta y ofrece volver a abrirse, que guarda lo que
// haya a medias, la abre otra vez y sale. La mirada de cada día hace lo mismo sola.
//
// VISTO EN ROJO (2026-12-29): con PorReabrir siempre vacía, ni Ajustes ni la barra ofrecieron
// volver a abrir.
func TestLaActualizacionAutomatica(t *testing.T) {
	const fichero, reabrir = "sytue-one-linux-amd64.tar.xz", "Volver a abrir en la versión 4.6.0"
	clave, firmados := firmadosDePrueba(t, "4.6.0", map[string]string{fichero: "la nueva"})
	l, w, _ := novedadesDePrueba(t, firmados)
	var puesto []string
	l.Novedades.InstaladaDePrueba(clave, escritorio.Hermana{App: "notes", Destino: "/b/sytue-notes"},
		func(_ context.Context, ruta string, destinos []string) error {
			b, err := os.ReadFile(ruta)
			puesto = append(puesto, string(b)+" → "+strings.Join(destinos, ","))
			return err
		})
	encender, buscar := enAjustes(t, l, w)
	if encender.Text != "Actualizar automáticamente" || encender.Checked {
		t.Errorf("la casilla es %q (%v)", encender.Text, encender.Checked)
	}
	test.Tap(buscar)
	esperar(t, w, "Hay una versión nueva de Sytue Notepads")
	if len(puesto) != 0 {
		t.Fatal("buscar ya la pone")
	}
	test.Tap(boton(t, w, "Actualizar a la versión 4.6.0"))
	esperar(t, w, "La versión 4.6.0 ya está instalada")
	if !slices.Equal(puesto, []string{"la nueva → /b/sytue-notes"}) {
		t.Fatalf("puesto %q", puesto)
	}
	enAjustes(t, l, w) // al volver a entrar en Ajustes sigue diciéndolo
	b := boton(t, w, reabrir)

	abiertas, guardado := 0, 0
	volver := volverAAbrir
	t.Cleanup(func() { volverAAbrir = volver; ventana.AntesDeSalir(nil) })
	volverAAbrir = func() error { abiertas++; return nil }
	ventana.AntesDeSalir(func(seguir func()) { guardado++; seguir() })
	test.Tap(b)
	if abiertas != 1 || guardado != 1 {
		t.Errorf("volver a abrir: %d veces, guardando %d", abiertas, guardado)
	}
	if !l.enBarraDePrueba(w, reabrir) {
		t.Error("la barra no lo ofrece")
	}

	encender.SetChecked(true)
	if quiero := []string{"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"}; !slices.Equal(sitiosDeRed(l), quiero) {
		t.Errorf("Ajustes → Red enseña %q", sitiosDeRed(l))
	}
}

// TestLaMiradaDeCadaDia: la deja puesta sin preguntar ni cerrar nada, la barra ofrece volver a
// abrir, y no la vuelve a bajar.
//
// VISTO EN ROJO (2026-12-29): refrescando el hueco del botón en vez de la barra, medía 0×0, que
// es lo que se vio (no se vio) en una ventana real.
func TestLaMiradaDeCadaDia(t *testing.T) {
	const fichero = "sytue-one-linux-amd64.tar.xz"
	clave, firmados := firmadosDePrueba(t, "4.6.0", map[string]string{fichero: "la nueva"})
	l, w, peticiones := novedadesDePrueba(t, firmados)
	puestas := 0
	l.Novedades.InstaladaDePrueba(clave, escritorio.Hermana{App: "notes", Destino: "/b/sytue-notes"},
		func(context.Context, string, []string) error { puestas++; return nil })
	if err := l.Novedades.Encender(true); err != nil {
		t.Fatal(err)
	}
	// La barra ya está en la ventana cuando llega la versión, y el botón tiene que hacerse sitio.
	w.SetContent(l.Montar(w, iconos.Notes, layout.NewSpacer()))
	w.Resize(fyne.NewSize(1000, 400))
	w.Show()
	for range 2 {
		l.mirarNovedades(t.Context(), l.Red.Puntual(red.Novedades, ""))
	}
	l.enseñarNovedad()
	var reabrir, nube *ui.Boton
	for fin := time.Now().Add(5 * time.Second); reabrir == nil && time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		fyne.DoAndWait(func() {
			reabrir, nube = botonComoEsta(w.Content(), "Volver a abrir en la versión 4.6.0"), botonComoEsta(w.Content(), "Nube")
		})
	}
	if reabrir == nil || nube == nil {
		t.Fatal("faltan botones en la barra")
	}
	x := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if reabrir.Size().Width < reabrir.MinSize().Width || x(reabrir).X+reabrir.Size().Width > x(nube).X {
		t.Errorf("el botón mide %v (mínimo %v) en %v, y Nube está en %v", reabrir.Size(), reabrir.MinSize(), x(reabrir), x(nube))
	}
	if puestas != 1 {
		t.Errorf("la pone %d veces", puestas)
	}
	bajadas := slices.DeleteFunc(slices.Clone(*peticiones), func(p string) bool { return !strings.HasSuffix(p, fichero) })
	if len(bajadas) != 1 {
		t.Errorf("la baja %d veces", len(bajadas))
	}
	if !l.enBarraDePrueba(w, "Volver a abrir en la versión 4.6.0") {
		t.Error("la barra no lo ofrece")
	}
}

// botonComoEsta busca un botón a la vista sin tocar nada: `test.LaidOutObjects` coloca lo que
// recorre, y taparía que nadie lo hubiera colocado.
func botonComoEsta(o fyne.CanvasObject, rotulo string) *ui.Boton {
	if !o.Visible() {
		return nil
	}
	var hijos []fyne.CanvasObject
	switch o := o.(type) {
	case *ui.Boton:
		if o.Texto == rotulo {
			return o
		}
	case *fyne.Container:
		hijos = o.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(o).Objects()
	}
	for _, h := range hijos {
		if b := botonComoEsta(h, rotulo); b != nil {
			return b
		}
	}
	return nil
}

// firmadosDePrueba son los ficheros de una release con sus sumas firmadas, y la clave con la
// que se comprueban.
func firmadosDePrueba(t *testing.T, version string, instaladores map[string]string) (publica []byte, ficheros map[string]string) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	sumas := "# sytue-instaladores 1\n# version: v" + version + "\n"
	ficheros = maps.Clone(instaladores)
	for f, c := range instaladores {
		h := sha256.Sum256([]byte(c))
		sumas += hex.EncodeToString(h[:]) + "  " + f + "\n"
	}
	h := sha256.Sum256([]byte(sumas))
	sig, err := ecdsa.SignASN1(rand.Reader, k, h[:])
	if err != nil {
		t.Fatal(err)
	}
	ficheros["SHA256SUMS-escritorio"] = sumas
	ficheros["SHA256SUMS-escritorio.sig"] = base64.StdEncoding.EncodeToString(sig)
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), ficheros
}

// conVersion es la app de prueba con el nombre y la versión de una empaquetada.
type conVersion struct{ fyne.App }

func (conVersion) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{ID: "eu.sytue.office.notes", Name: "Sytue Notepads", Version: "4.5.2"}
}
