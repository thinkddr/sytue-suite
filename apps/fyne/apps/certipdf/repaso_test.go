// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// reconocido es un PDF con esas palabras de OCR en cada hoja; las que acaban en «?», en duda.
func reconocido(t *testing.T, datos []byte, hojas ...string) []byte {
	t.Helper()
	doc, err := motor.LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	capa := map[int][]motor.TextoReconocido{}
	for i, h := range hojas {
		for k, s := range strings.Fields(h) {
			x := 60 + 70*float64(k)
			texto, duda := strings.CutSuffix(s, "?")
			w := motor.TextoReconocido{Texto: texto, Rect: [4]float64{x, 700, x + 60, 712}, Confianza: 99}
			if duda {
				w.Confianza = 40
			}
			capa[i] = append(capa[i], w)
		}
	}
	out, err := motor.CapaDeTextoPDF(doc, capa)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// hojasEnBlanco son n hojas con un renglón cada una.
func hojasEnBlanco(n int) []byte {
	return pdfDeHojas(slices.Repeat([]string{letras(11, 60, 400, "x")}, n)...)
}

// conRepaso abre ese PDF por su panel «Repaso», ya leído. Lo dicho no se guarda solo.
func conRepaso(t *testing.T, datos []byte) (*Pantalla, *panelRepaso, *driveDePrueba, fyne.Window) {
	t.Helper()
	respiroDe(t, time.Hour)
	p, d, w := abrirDeVerdad(t, datos)
	fyne.DoAndWait(p.abrirRepaso)
	r := p.panel.repasoP
	repasado(t, p)
	return p, r, d, w
}

func respiroDe(t *testing.T, d time.Duration) {
	antes := respiroDeRepaso
	respiroDeRepaso = d
	t.Cleanup(func() { respiroDeRepaso = antes })
}

// repasado espera a que esté leído y guardado lo último.
func repasado(t *testing.T, p *Pantalla) {
	t.Helper()
	r := p.panel.repasoP
	hasta(t, func() bool {
		return !r.leyendo && !r.guardando && !r.esperando && len(r.cola) == 0 && r.de == p.Contenido && !p.Trabajando && p.imagenes[p.PaginaActual] != nil
	})
	if r.fallo != "" {
		t.Fatal(r.fallo)
	}
}

// guardado espera a que se guarde lo dicho, sin pedirlo.
func guardado(t *testing.T, p *Pantalla) {
	t.Helper()
	hasta(t, func() bool { return !p.HayRespuestas() })
	repasado(t, p)
}

func (r *panelRepaso) campoDe(t *testing.T) *ui.Entrada {
	t.Helper()
	e, ok := r.mandos.puestos["campo"].(*ui.Entrada)
	if !ok {
		t.Fatal("no hay campo")
	}
	return e
}

func (r *panelRepaso) pulsar(t *testing.T, mando string) {
	t.Helper()
	b, ok := r.mandos.puestos[mando].(*Accion)
	if !ok || b.Inerte {
		t.Fatalf("no se puede pulsar «%s»", mando)
	}
	fyne.DoAndWait(b.AlPulsar)
}

// rotulosDeLaTira son las pestañas del panel.
func rotulosDeLaTira(p *Pantalla) (r []string) {
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if x, ok := o.(*pestanaPanel); ok {
			r = append(r, x.rotulo)
		}
	})
	return r
}

func (r *panelRepaso) palabras() string {
	s := make([]string, 0, len(r.lista))
	for _, w := range r.lista {
		estado := "?"
		if w.dicho != nil {
			estado = "=" + *w.dicho
		}
		if w.guardada {
			estado += "."
		}
		s = append(s, fmt.Sprintf("%d:%d:%s%s", w.pagina, w.n, w.texto, estado))
	}
	return strings.Join(s, " ")
}

// queDicen son las palabras reconocidas de cada hoja, con «?» si siguen en duda.
func queDicen(t *testing.T, doc *motor.PDFDoc) string {
	t.Helper()
	leido, err := doc.RepasarOCR(nil, true)
	if err != nil {
		t.Fatal(err)
	}
	var s []string
	for _, h := range leido.Paginas {
		for _, w := range h.Palabras {
			if w.Confianza > 0 {
				w.Texto += "?"
			}
			s = append(s, fmt.Sprintf("%d:%s", h.Pagina, w.Texto))
		}
	}
	return strings.Join(s, " ")
}

func TestSeRepasaDePalabraEnPalabra(t *testing.T) {
	p, r, d, w := conRepaso(t, reconocido(t, hojasEnBlanco(3), "Fvera? seguro una?", "", "|?"))
	campo := r.campoDe(t)
	if !diceElPanel(p, "Página 1 · Palabras dudosas: 3") || campo.Texto() != "Fvera" {
		t.Errorf("empieza por %q", campo.Texto())
	}
	if w.Canvas().Focused() != fyne.Focusable(campo) || campo.SelectedText() != "Fvera" {
		t.Errorf("no se puede escribir según se abre: está elegido %q", campo.SelectedText())
	}
	bien := r.mandos.puestos["bien"].(*Accion)
	if bien.Texto != "Es correcta" {
		t.Errorf("sin tocarla ofrece %q", bien.Texto)
	}
	fyne.DoAndWait(func() { test.Type(campo, "Fuera") })
	if bien.Texto != "Cambiar" || campo.Texto() != "Fuera" || !p.HayRespuestas() {
		t.Errorf("escrito %q, ofrece %q", campo.Texto(), bien.Texto)
	}
	fyne.DoAndWait(func() { campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) })
	if campo.Texto() != "una" || w.Canvas().Focused() != fyne.Focusable(campo) || campo.SelectedText() != "una" {
		t.Errorf("con Intro pasa a %q, con %q elegido", campo.Texto(), campo.SelectedText())
	}
	r.pulsar(t, "bien")
	if !diceElPanel(p, "Página 3 · Palabras dudosas: 1") || d.versiones("opaco-1") != 1 {
		t.Errorf("queda %s, en %d versiones", r.palabras(), d.versiones("opaco-1"))
	}
	// Con la última se guarda todo de una vez.
	r.pulsar(t, "no")
	guardado(t, p)
	_, doc := d.ultimo(t)
	if s := queDicen(t, doc); s != "0:Fuera 0:seguro 0:una" || d.versiones("opaco-1") != 2 {
		t.Errorf("guarda %q en %d versiones", s, d.versiones("opaco-1"))
	}
	if w.Canvas().Focused() != r.mandos.puestos["nav.previous"].(fyne.Focusable) {
		t.Error("el teclado se queda en el campo, que ya no está")
	}
	if !diceElPanel(p, "No queda ninguna palabra dudosa.") || p.Aviso != "Texto reconocido corregido" || p.HayRespuestas() {
		t.Errorf("al acabar avisa %q", p.Aviso)
	}
}

// Se vuelve a las ya dichas con las flechas, y lo escrito al pasar vale.
func TestSeVuelveSobreUnaPalabra(t *testing.T) {
	p, r, d, w := conRepaso(t, reconocido(t, hojasEnBlanco(1), "uno? dos? tres?"))
	campo := r.campoDe(t)
	tecla := func(k fyne.KeyName) { fyne.DoAndWait(func() { campo.TypedKey(&fyne.KeyEvent{Name: k}) }) }
	anterior := func() *ui.BotonIcono { return r.mandos.puestos["nav.previous"].(*ui.BotonIcono) }
	if !anterior().Inerte {
		t.Error("deja ir antes de la primera")
	}
	tecla(fyne.KeyDown)
	fyne.DoAndWait(func() { test.Type(campo, "DOS") })
	tecla(fyne.KeyDown)
	tecla(fyne.KeyDown) // no hay más
	if s := r.palabras(); s != "0:0:uno? 0:1:dos=DOS 0:2:tres?" || campo.Texto() != "tres" {
		t.Errorf("queda %s y enseña %q", s, campo.Texto())
	}
	tecla(fyne.KeyUp)
	if campo.Texto() != "DOS" || w.Canvas().Focused() != fyne.Focusable(campo) {
		t.Errorf("al volver enseña %q", campo.Texto())
	}
	// Lo que se dice de la última lleva a la que se saltó.
	r.pulsar(t, "no")
	r.pulsar(t, "bien")
	if campo.Texto() != "uno" {
		t.Errorf("no vuelve a la que quedaba, sino a %q", campo.Texto())
	}
	r.pulsar(t, "pagina")
	guardado(t, p)
	_, doc := d.ultimo(t)
	if s := queDicen(t, doc); s != "0:uno 0:tres" || r.palabras() != "0:0:uno=uno. 0:1:tres=tres." {
		t.Errorf("guarda %q; en la lista, %s", s, r.palabras())
	}
	// Desde el final se vuelve a la última, y corregir lo corregido lo vuelve a guardar.
	fyne.DoAndWait(func() { anterior().AlPulsar() })
	campo = r.campoDe(t)
	fyne.DoAndWait(func() { campo.PonerTexto("TRES"); campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) })
	guardado(t, p)
	_, doc = d.ultimo(t)
	if s := queDicen(t, doc); s != "0:uno 0:TRES" {
		t.Errorf("corregida otra vez queda %q", s)
	}
}

// Vacío no se da por bueno ni se quita: para eso está su botón.
func TestVacioNoDiceNada(t *testing.T) {
	_, r, _, _ := conRepaso(t, reconocido(t, hojasEnBlanco(1), "uno? dos?"))
	campo := r.campoDe(t)
	fyne.DoAndWait(func() {
		campo.PonerTexto(" ")
		campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	})
	if s := r.palabras(); s != "0:0:uno? 0:1:dos?" || r.elegida != r.lista[1] {
		t.Errorf("queda %s", s)
	}
	fyne.DoAndWait(func() { campo.PonerTexto(strings.Repeat("ñ", letrasDePalabra+3)) })
	if n := len([]rune(campo.Texto())); n != letrasDePalabra {
		t.Errorf("deja escribir %d letras", n)
	}
}

// Lo dicho se guarda junto al cabo de un respiro; lo que se dice mientras, después.
func TestLoDichoSeGuardaTrasUnRespiro(t *testing.T) {
	p, r, d, _ := conRepaso(t, reconocido(t, hojasEnBlanco(1), "uno? dos? tres? cuatro?"))
	dibujo := p.imagenes[1]
	r.pulsar(t, "no")
	respiroDeRepaso = 0
	r.pulsar(t, "bien")
	hasta(t, func() bool { return r.guardando || d.versiones("opaco-1") > 1 })
	fyne.DoAndWait(func() { r.decir("TRES") })
	guardado(t, p)
	_, doc := d.ultimo(t)
	if s := queDicen(t, doc); s != "0:dos 0:TRES 0:cuatro?" || d.versiones("opaco-1") != 3 {
		t.Errorf("guarda %q en %d versiones", s, d.versiones("opaco-1"))
	}
	if r.elegida == nil || r.elegida.texto != "cuatro" || r.elegida.n != 2 {
		t.Errorf("sigue por %+v", r.elegida)
	}
	if p.imagenes[1] != dibujo {
		t.Error("la página se vuelve a dibujar, y se ve igual")
	}
}

// Al ir a otro panel se guarda, también lo que se estaba escribiendo, y otro cambio no se hace sin guardarlo ni lo pierde.
func TestLoDichoNoSePierde(t *testing.T) {
	p, r, d, w := conRepaso(t, reconocido(t, hojasEnBlanco(1), "uno? dos? tres? cuatro?"))
	r.pulsar(t, "bien")
	fyne.DoAndWait(func() { test.Type(r.campoDe(t), "DOS"); p.abrirPanel(PanelPaginas) })
	guardado(t, p)
	_, doc := d.ultimo(t)
	if s := queDicen(t, doc); s != "0:uno 0:DOS 0:tres? 0:cuatro?" {
		t.Errorf("al cambiar de panel guarda %q", s)
	}
	fyne.DoAndWait(func() {
		p.abrirPanel(PanelRepaso)
		r.ir(1)
		r.decir("TRES")
		p.Aplicar(unaNota(), "", nil)
	})
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == 1 && !r.haySinGuardar() })
	repasado(t, p)
	_, doc = d.ultimo(t)
	if s := queDicen(t, doc); s != "0:uno 0:DOS 0:TRES 0:cuatro?" || r.elegida == nil || r.elegida.texto != "cuatro" {
		t.Errorf("con otro cambio guarda %q y sigue por %+v", s, r.elegida)
	}
	siguio := false
	fyne.DoAndWait(func() { r.decir("4"); p.PreguntarSiHayRespuestas(func() { siguio = true }) })
	if siguio || w.Canvas().Overlays().Top() == nil {
		t.Fatal("sale sin preguntar")
	}
	fyne.DoAndWait(func() { pulsarElDe(t, w, p.t("pdf.fill.discard")) })
	if !siguio || p.HayRespuestas() {
		t.Error("descartarlo no deja salir")
	}
}

// Un cambio de fuera lo vuelve a leer, y lo dicho sin guardar sigue dicho.
func TestAlReleerSigueLoDicho(t *testing.T) {
	p, r, _, _ := conRepaso(t, reconocido(t, hojasEnBlanco(2), "uno? dos? tres?", "cuatro?"))
	fyne.DoAndWait(func() {
		r.decir("1")
		r.ir(1)
		otro := *p.Contenido
		p.PonerContenido(&otro)
	})
	repasado(t, p)
	if s := r.palabras(); s != "0:0:uno=1 0:1:dos? 0:2:tres? 1:0:cuatro?" || r.elegida != r.lista[2] {
		t.Errorf("queda %s, y mira %+v", s, r.elegida)
	}
	// Si la que se corrige ya no dice eso, se vuelve a leer y se dice.
	fyne.DoAndWait(func() { r.lista[0].texto = "otra"; r.guardar(nil) })
	hasta(t, func() bool { return p.Error != "" })
	repasado(t, p)
	if s := r.palabras(); s != "0:0:uno? 0:1:dos? 0:2:tres? 1:0:cuatro?" || p.Error != "El texto reconocido había cambiado y se ha vuelto a leer." {
		t.Errorf("queda %s, y dice %q", s, p.Error)
	}
}

// firmadoDespues es ese PDF con una firma encima.
func firmadoDespues(t *testing.T, datos []byte) []byte {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hoja := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Ane"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	cert, err1 := x509.CreateCertificate(rand.Reader, hoja, hoja, &clave.PublicKey, clave)
	der, err2 := x509.MarshalPKCS8PrivateKey(clave)
	doc, err3 := motor.LeerPDF(datos)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	out, err := motor.FirmarConCertificadoPDF(doc, motor.OpcionesFirma{
		CertificadoPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert}),
		ClavePEM:       pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}),
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Un PDF firmado lo pregunta; que no deja el documento como estaba, y lo dicho se olvida.
func TestRepasarUnFirmadoPregunta(t *testing.T) {
	p, r, d, w := conRepaso(t, firmadoDespues(t, reconocido(t, hojasEnBlanco(1), "uno? dos?")))
	responder := func(texto string) {
		hasta(t, func() bool { return !p.Trabajando && w.Canvas().Overlays().Top() != nil })
		fyne.DoAndWait(func() { pulsarElDe(t, w, texto) })
		repasado(t, p)
	}
	fyne.DoAndWait(func() { r.decir("1"); r.guardar(nil) })
	responder(p.t("ui.cancel"))
	if r.haySinGuardar() || d.versiones("opaco-1") != 1 {
		t.Errorf("ha dicho que no: %s, %d versiones", r.palabras(), d.versiones("opaco-1"))
	}
	fyne.DoAndWait(func() { r.elegir(r.lista[0]); r.decir("1"); r.guardar(nil) })
	responder(p.t("pdf.signatures.invalidate.apply"))
	if _, doc := d.ultimo(t); queDicen(t, doc) != "0:1 0:dos?" {
		t.Errorf("guarda %q", queDicen(t, doc))
	}
}

// Las que no caben en una lectura se piden al acabar con las de delante.
func TestTrasLasPrimerasSeLeenLasDemas(t *testing.T) {
	hojas := slices.Repeat([]string{"uno?"}, 52)
	p, r, _, _ := conRepaso(t, reconocido(t, hojasEnBlanco(52), hojas...))
	if len(r.lista) != 50 || !diceElPanel(p, "Página 1 · Palabras dudosas: 50+") {
		t.Fatalf("lee %d", len(r.lista))
	}
	fyne.DoAndWait(func() {
		for _, w := range r.lista {
			w.decir("1")
		}
		r.elegir(nil)
		r.programar()
	})
	hasta(t, func() bool { return len(r.lista) == 52 })
	repasado(t, p)
	if r.elegida != r.lista[50] || r.elegida.pagina != 50 || r.haySinGuardar() {
		t.Errorf("sigue por %+v", r.elegida)
	}
}

func TestSiNoSePuedeRepasarSeReintenta(t *testing.T) {
	p, r, _, _ := conRepaso(t, reconocido(t, hojasEnBlanco(1), "uno?"))
	fyne.DoAndWait(func() { r.fallo, r.lista, r.elegida = "No se ha podido", nil, nil; r.rehacer() })
	if !diceElPanel(p, "No se ha podido") {
		t.Fatal("no lo dice")
	}
	r.pulsar(t, "reintentar")
	repasado(t, p)
	if r.elegida == nil {
		t.Error("no lo vuelve a leer")
	}
}

// El trozo de página lleva la palabra marcada, y pulsarlo lleva a ella.
func TestElTrozoDeLaPagina(t *testing.T) {
	p, r, _, _ := conRepaso(t, reconocido(t, hojasEnBlanco(3), "", "", "uno?"))
	hasta(t, func() bool { return r.dibujo.pagina == 3 && r.dibujo.img != nil })
	trozo := r.mandos.puestos["trozo"].(*trozoDeRepaso)
	if trozo.Nombre != "Ver en la página" || trozo.Size().Height < 60 {
		t.Errorf("se llama %q y mide %v", trozo.Nombre, trozo.Size())
	}
	fyne.DoAndWait(trozo.AlPulsar)
	if p.PaginaActual != 3 {
		t.Errorf("lleva a la %d", p.PaginaActual)
	}
}

func TestAlrededorDeUnaPalabra(t *testing.T) {
	pag := Pagina{Ancho: 600, Alto: 800, Caja: Rect{0, 0, 600, 800}}
	for _, c := range []struct {
		r      Rect
		quiere CajaSVG
	}{
		{Rect{270, 390, 330, 410}, CajaSVG{200, 400 - 200/4.8, 200, 200 / 2.4}}, // en medio
		{Rect{0, 780, 60, 800}, CajaSVG{0, 0, 200, 200 / 2.4}},                  // en la esquina
		{Rect{20, 390, 580, 410}, CajaSVG{-64, 400 - 728/4.8, 728, 728 / 2.4}},  // más ancha que la hoja
		{Rect{590, 0, 600, 5}, CajaSVG{550, 800 - 50/2.4, 50, 50 / 2.4}},        // menuda
	} {
		if _, z := alrededorDe(pag, c.r, 2.4); !cajasIguales(z, c.quiere) {
			t.Errorf("de %v enseña %v, y no %v", c.r, z, c.quiere)
		}
	}
}

func cajasIguales(a, b CajaSVG) bool {
	d := func(x, y float64) bool { return math.Abs(x-y) < 0.01 }
	return d(a.X, b.X) && d(a.Y, b.Y) && d(a.Ancho, b.Ancho) && d(a.Alto, b.Alto)
}

func TestYaCorregidas(t *testing.T) {
	uno, otro := "1", "otro"
	lista := []*palabraDudosa{
		{pagina: 0, n: 1, texto: "a", dicho: new("")},
		{pagina: 0, n: 3, texto: "b", dicho: &uno},
		{pagina: 0, n: 5, texto: "c", dicho: &otro},
		{pagina: 1, n: 5, texto: "d"},
		{pagina: 1, n: 6, texto: "e", dicho: new("5")},
	}
	hechas := correcciones(lista)
	if len(hechas) != 4 || hechas[1] != (motor.CorreccionDeOCR{Pagina: 0, N: 3, Era: "b", Texto: "1"}) {
		t.Fatalf("manda %+v", hechas)
	}
	lista[2].dicho, lista[4].dicho = new("más"), nil // mientras se guardaba
	r := panelRepaso{lista: yaCorregidas(lista, hechas)}
	if s := r.palabras(); s != "0:2:1=1. 0:4:otro=más 1:5:d? 1:6:5=5." {
		t.Errorf("queda %s", s)
	}
	if n := len(correcciones(slices.Repeat(lista[1:2], correccionesDeUnaVez+1))); n != 0 {
		t.Errorf("lo guardado se vuelve a mandar: %d", n)
	}
	if n := len(correcciones(slices.Repeat(lista[2:3], correccionesDeUnaVez+1))); n != correccionesDeUnaVez {
		t.Errorf("manda %d de una vez", n)
	}
}

// ---- Desde dónde se llega ----

func TestSeOfreceRepasarLoReconocido(t *testing.T) {
	respiroDe(t, time.Hour)
	copia := reconocido(t, hojasEnBlanco(1), "uno? dos tres?")
	p, d, w := abrirDeVerdad(t, copia)
	var abre string
	p.AlAbrirRuta = func(ruta string) { abre = ruta }
	r := api.PDFAplicado{Datos: copia, Fichero: api.File{Name: "copia.pdf"}}
	fyne.DoAndWait(func() { p.Copia, p.Aviso = "/Nóminas/copia.pdf", "Reconocido"; p.contarDudosas(p.doc, r) })
	if p.dudosas.en != "" {
		t.Fatal("cuenta lo que no se acaba de reconocer")
	}
	r.Cabecera = map[string][]string{"X-Sytue-Ocr-Paginas": {"1"}}
	fyne.DoAndWait(func() { p.contarDudosas(p.doc, r) })
	hasta(t, func() bool { return p.dudosas.en == "/Nóminas/copia.pdf" })
	fyne.DoAndWait(accionDe(t, w.Content(), "Repasar el texto reconocido (2)").AlPulsar)
	if abre != "/Nóminas/copia.pdf" {
		t.Fatalf("abre %q", abre)
	}
	// Y al abrirse, el panel ya está puesto.
	doc, err := AbrirDocumento(t.Context(), p.doc.pdf, "/Nóminas/Contrato.pdf")
	if err != nil {
		t.Fatal(err)
	}
	fyne.DoAndWait(func() { p.repasarEn = doc.Ruta(); p.Abrir(doc) })
	abierto(t, p)
	hasta(t, func() bool { return p.panel.repasoP != nil && p.panel.repasoP.elegida != nil })
	if p.panel.on != PanelRepaso || d.versiones("opaco-1") != 1 {
		t.Error("no se abre por el repaso")
	}
}

// El botón de Herramientas está si hay algo reconocido y se deja cambiar, haya OCR o no.
func TestRepasarDesdeHerramientas(t *testing.T) {
	respiroDe(t, time.Hour)
	p, _, w := abrirDeVerdad(t, reconocido(t, hojasEnBlanco(1), "uno?"))
	if slices.Contains(rotulosDeLaTira(p), "Repaso") {
		t.Error("la pestaña está sin haberlo pedido")
	}
	hay := func() bool {
		var si bool
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if a, ok := o.(*Accion); ok && a.Texto == "Repasar el texto reconocido" {
				si = true
			}
		})
		return si
	}
	fyne.DoAndWait(func() { p.abrirDialogo(DialogoHerramientas) })
	hasta(t, hay)
	fyne.DoAndWait(func() {
		p.Contenido.Permisos = Permisos{SoloConClaveDeDueno: true}
		p.dialogo.rehacer()
	})
	if hay() {
		t.Error("se ofrece en uno que no se deja cambiar")
	}
	fyne.DoAndWait(func() {
		p.Contenido.Permisos = Permisos{Modificar: true}
		p.dialogo.rehacer()
		accionDe(t, w.Canvas().Overlays().Top(), "Repasar el texto reconocido").AlPulsar()
	})
	repasado(t, p)
	if p.dialogo != nil || p.panel.on != PanelRepaso || !slices.Contains(rotulosDeLaTira(p), "Repaso") {
		t.Error("no lleva al panel")
	}
}
