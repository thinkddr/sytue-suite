// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// apuntes es lo que ha recibido cada producto de un binario, en orden: «quién enlace».
type apuntes struct {
	mu     sync.Mutex
	vistos []string
}

func (a *apuntes) de(quien string) func(*url.URL) {
	return func(u *url.URL) {
		a.mu.Lock()
		a.vistos = append(a.vistos, quien+" "+u.String())
		a.mu.Unlock()
	}
}

// tomar devuelve lo apuntado y empieza de cero.
func (a *apuntes) tomar() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.vistos
	a.vistos = nil
	return v
}

// suiteDeBinario abre la suite de un binario cuyo `FyneApp.toml` declara `esquema`. Sin
// identificador de paquete: con él, Abrir buscaría la copia ya abierta.
func suiteDeBinario(t *testing.T, esquema string) *Suite {
	t.Helper()
	aparte(t)
	a := test.NewApp()
	t.Cleanup(a.Quit)
	return Abrir(appDeWidget{App: a, esquema: esquema}, "sytue.eu")
}

// montador es el `alLlegar` de un anfitrión: apunta cada llegada y, la primera vez que
// llega algo a una sección, la monta (apunta su receptor) DENTRO de la llamada.
type montador struct {
	s        *Suite
	ap       *apuntes
	llegadas []string
	montadas map[string]bool
	// receptores son cuántos apunta cada sección al montarse (por defecto, uno).
	receptores int
}

func (m *montador) alLlegar(producto string) {
	m.llegadas = append(m.llegadas, producto)
	if m.montadas == nil {
		m.montadas = map[string]bool{}
	}
	if producto == m.s.productoBinario() || m.montadas[producto] {
		return
	}
	m.montadas[producto] = true
	for i := range max(m.receptores, 1) {
		quien := producto
		if m.receptores > 1 {
			quien += string(rune('1' + i))
		}
		m.s.AlAbrirURLDe(producto, m.ap.de(quien))
	}
}

// TestCadaEnlaceVaASuProducto: en Sytue One (el Hub es el principal, `sytue-one`) con
// Docus y Notes de secciones, cada enlace llega solo a los receptores de su producto. Lo
// que no es de una sección —el esquema antiguo del Hub, el de un producto que este
// binario no lleva— es del principal, como siempre. `alLlegar` se entera de cada uno,
// con la clave del producto que lo recibe.
//
// VISTO EN ROJO: con destinoLocked devolviendo siempre el principal, `sytue-docs:` y
// `sytue-notes:` llegan al Hub y no a su sección.
func TestCadaEnlaceVaASuProducto(t *testing.T) {
	s := suiteDeBinario(t, "sytue-one")
	ap := &apuntes{}
	var llegadas []string
	if s.ConSecciones(func(p string) { llegadas = append(llegadas, p) }, "docs", "notes", "one", "inventado", "", "docs") != s {
		t.Fatal("ConSecciones no devuelve la misma suite")
	}
	if !slices.Equal(s.conjunto.productos, []string{"docs", "notes"}) {
		t.Fatalf("secciones declaradas %v; quiero docs y notes (ni el principal ni lo que no es un producto)", s.conjunto.productos)
	}
	docs := s.Seccion("docs")
	if s.Seccion("one") != s || s.Seccion("") != s || s.Seccion("inventado") != s ||
		docs == s || s.Seccion("docs") != docs || docs.Seccion("one") != s || docs.Seccion("") != s {
		t.Fatal("Seccion no da siempre la misma vista de cada producto")
	}
	s.AlAbrirURL(ap.de("one"))
	s.AlAbrirURLDe("docs", ap.de("docs"))
	s.Seccion("notes").AlAbrirURL(ap.de("notes"))
	s.finArranque()

	for _, c := range []struct{ enlace, quien, llegada string }{
		{"sytue-docs:/edit?id=1", "docs", "docs"},
		{"sytue-notes:/notebooks/n1", "notes", "notes"},
		{"sytue-one:/inbox", "one", "one"},
		{"sytue-hub:/inbox", "one", "one"},        // el esquema de antes del principal
		{"sytue-sheets:/edit?id=2", "one", "one"}, // un producto que este binario no lleva
	} {
		llegadas = nil
		s.recibirURL(enlace(t, c.enlace))
		if got := ap.tomar(); !slices.Equal(got, []string{c.quien + " " + c.enlace}) {
			t.Errorf("%s llegó a %v; quiero solo a %s", c.enlace, got, c.quien)
		}
		if !slices.Equal(llegadas, []string{c.llegada}) {
			t.Errorf("%s: alLlegar(%v); quiero %q", c.enlace, llegadas, c.llegada)
		}
	}

	// «Abrir en la aplicación» de la web llega por el esquema de la sección.
	s.recibirURL(enlace(t, "sytue-docs://open?url="+url.QueryEscape("https://docus.sytue.eu/docus/edit?id=3")))
	if got := ap.tomar(); len(got) != 1 || got[0][:5] != "docs " {
		t.Errorf("la página de Docus de la web llegó a %v; quiero solo a docs", got)
	}
	// La búsqueda retirada del widget de una sección tampoco es un destino suyo.
	llegadas = nil
	s.recibirURL(enlace(t, "sytue-docs:/?action=search"))
	if got := ap.tomar(); len(got) != 0 || len(llegadas) != 0 {
		t.Errorf("la búsqueda antigua de Docus llegó a %v (alLlegar %v)", got, llegadas)
	}
}

// TestLoQueNoEsDeUnaSeccionEsDelPrincipal: en Sytue Mail (el principal es Mail) con
// Contactos de sección, `mailto:` es de Mail y no de Contactos; un enlace universal
// `https:` o cualquier otro esquema que el sistema le dé al binario, también del
// principal. Nada se pierde por no ser `sytue-<producto>`.
//
// VISTO EN ROJO: con destinoLocked dando la primera sección declarada a lo que no es de
// ninguna, `mailto:` acaba en Contactos.
func TestLoQueNoEsDeUnaSeccionEsDelPrincipal(t *testing.T) {
	s := suiteDeBinario(t, "sytue-mail")
	ap := &apuntes{}
	s.ConSecciones(nil, "contacts")
	s.AlAbrirURL(ap.de("mail"))
	s.AlAbrirURLDe("contacts", ap.de("contacts"))
	s.finArranque()
	for _, c := range []struct{ enlace, quien string }{
		{"mailto:ana@example.com?subject=Hola", "mail"},
		{"https://example.com/invitacion", "mail"},
		{"tel:+34600000000", "mail"},
		{"sytue-mail:/compose?to=ana", "mail"},
		{"sytue-contacts:/people/p1", "contacts"},
	} {
		s.recibirURL(enlace(t, c.enlace))
		if got := ap.tomar(); !slices.Equal(got, []string{c.quien + " " + c.enlace}) {
			t.Errorf("%s llegó a %v; quiero solo a %s", c.enlace, got, c.quien)
		}
	}
}

// TestUnaSeccionSinMontarEsperaEnSuCola: lo que llega a una sección que no está montada
// espera en SU cola; `alLlegar` la monta, y cada receptor que apunta al montarse (dos,
// como las apps con ruta propia y AlAbrirFichero) lo recibe. Montada, lo siguiente va
// directo. Antes de Arrancar no se llama a `alLlegar`: al Arrancar, una vez por producto,
// en el orden de su última llegada. Y lo que entró por la línea de órdenes antes de
// ConSecciones se reparte ya con las secciones.
//
// VISTO EN ROJO: sin la cola de la sección (entregar sin `montando`), el enlace se
// entrega antes de montarla, no le llega a nadie y la sección dice «no encontrada».
func TestUnaSeccionSinMontarEsperaEnSuCola(t *testing.T) {
	t.Run("tras arrancar", func(t *testing.T) {
		s := suiteDeBinario(t, "sytue-one")
		m := &montador{s: s, ap: &apuntes{}, receptores: 2}
		s.ConSecciones(m.alLlegar, "docs", "slides")
		vistas := make(chan string, 4)
		s.AlNoEncontrar(func() { vistas <- "404" })
		s.AlAbrirURL(m.ap.de("one"))
		s.finArranque()

		s.recibirURL(enlace(t, "sytue-docs:/edit?id=1"))
		if got := m.ap.tomar(); !slices.Equal(got, []string{"docs1 sytue-docs:/edit?id=1", "docs2 sytue-docs:/edit?id=1"}) {
			t.Fatalf("al montar Docus le llegó %v", got)
		}
		s.recibirURL(enlace(t, "sytue-docs:/edit?id=2"))
		if got := m.ap.tomar(); !slices.Equal(got, []string{"docs1 sytue-docs:/edit?id=2", "docs2 sytue-docs:/edit?id=2"}) {
			t.Fatalf("montada, a Docus le llegó %v", got)
		}
		// La cola se cerró al montarla: quien se apunta después no recibe lo de antes.
		s.AlAbrirURLDe("docs", m.ap.de("tarde"))
		if got := m.ap.tomar(); len(got) != 0 {
			t.Fatalf("un receptor apuntado después recibió %v", got)
		}
		if !slices.Equal(m.llegadas, []string{"docs", "docs"}) {
			t.Fatalf("alLlegar(%v)", m.llegadas)
		}
		nada(t, vistas, "un enlace que su sección recogió al montarse")

		// Una sección que al montarse no apunta nada no tiene ese destino: su «no
		// encontrada» (la del principal, que es la de la barra), una vez.
		m.montadas = map[string]bool{"slides": true}
		s.recibirURL(enlace(t, "sytue-slides:/edit?id=p"))
		esperar(t, vistas)
		nada(t, vistas, "una segunda vez")
	})

	t.Run("antes de arrancar", func(t *testing.T) {
		s := suiteDeBinario(t, "sytue-one")
		m := &montador{s: s, ap: &apuntes{}}
		s.recibirURL(enlace(t, "sytue-docs:/edit?id=cli")) // la línea de órdenes, dentro de Abrir
		s.ConSecciones(m.alLlegar, "docs", "notes")
		s.AlAbrirURL(m.ap.de("one"))
		s.recibirURL(enlace(t, "sytue-notes:/notebooks/n1"))
		s.recibirURL(enlace(t, "sytue-one:/inbox"))
		s.recibirURL(enlace(t, "sytue-docs:/edit?id=2"))
		if got := m.ap.tomar(); !slices.Equal(got, []string{"one sytue-one:/inbox"}) {
			t.Fatalf("antes de arrancar llegó %v; quiero solo lo del Hub, a su receptor", got)
		}
		if len(m.llegadas) != 0 {
			t.Fatalf("alLlegar(%v) antes de arrancar", m.llegadas)
		}
		if s.finArranque() {
			t.Fatal("con todo recogido, el arranque dice que hay un destino que no existe")
		}
		if !slices.Equal(m.llegadas, []string{"notes", "one", "docs"}) {
			t.Fatalf("al arrancar, alLlegar(%v); quiero en el orden de la última llegada", m.llegadas)
		}
		got := m.ap.tomar()
		slices.Sort(got)
		if !slices.Equal(got, []string{"docs sytue-docs:/edit?id=2", "docs sytue-docs:/edit?id=cli", "notes sytue-notes:/notebooks/n1"}) {
			t.Fatalf("al montarse, las secciones recibieron %v", got)
		}
	})
}

// TestUnaSeccionNoDiceNoEncontradoDeLoAjeno: el AlAbrirFichero de Docus solo ve lo de
// Docus, así que un enlace de Notes no le parece «una ruta que no reconoce». Lo que sí es
// suyo y no existe enseña SU «no encontrada»; una sección sin la suya, la del principal.
//
// VISTO EN ROJO: con entregar dando cada enlace a los receptores de todos los productos
// (lo de antes: un solo juego por binario), el enlace de Notes le llega a Docus, que
// enseña su «no encontrada».
func TestUnaSeccionNoDiceNoEncontradoDeLoAjeno(t *testing.T) {
	s := suiteDeBinario(t, "sytue-one")
	ap := &apuntes{}
	s.ConSecciones(nil, "docs", "notes", "slides")
	vistas := make(chan string, 8)
	s.AlNoEncontrar(func() { vistas <- "principal" })
	s.Seccion("docs").AlNoEncontrar(func() { vistas <- "docs" })
	s.AlAbrirFicheroDe("docs", func(context.Context, api.Apertura) error { return nil })
	s.AlAbrirURLDe("notes", ap.de("notes"))
	s.finArranque()

	s.recibirURL(enlace(t, "sytue-notes:/notebooks/n1"))
	nada(t, vistas, "un enlace de Notes con Docus montada")
	if got := ap.tomar(); !slices.Equal(got, []string{"notes sytue-notes:/notebooks/n1"}) {
		t.Fatalf("Notes recibió %v", got)
	}
	s.recibirURL(enlace(t, "sytue-docs:/esto-no-existe"))
	if v := esperar(t, vistas); v != "docs" {
		t.Fatalf("una ruta de Docus que no existe enseñó la página de %s", v)
	}
	s.recibirURL(enlace(t, "sytue-slides:/edit?id=x"))
	if v := esperar(t, vistas); v != "principal" {
		t.Fatalf("una sección sin página propia enseñó la de %s", v)
	}
	nada(t, vistas, "una segunda vez")
}

// TestUnFicheroDeLaMaquinaVaAQuienLoAbre: un `file://` va a la sección que abre su
// formato (api.AppQueAbre); lo que no abre ninguna sección, y un `content://` de
// Android, al principal. Lo soltado sobre la ventana de una sección es de esa sección,
// aunque el formato sea de otra.
//
// VISTO EN ROJO: sin la rama de ficheroLocal en destinoLocked, el `.odt` y el `.ods` van
// al Hub.
func TestUnFicheroDeLaMaquinaVaAQuienLoAbre(t *testing.T) {
	s := suiteDeBinario(t, "sytue-one")
	ap := &apuntes{}
	s.ConSecciones(nil, "docs", "sheets")
	s.AlAbrirURL(ap.de("one"))
	s.AlAbrirURLDe("docs", ap.de("docs"))
	s.AlAbrirURLDe("sheets", ap.de("sheets"))
	s.finArranque()
	for _, c := range []struct{ enlace, quien string }{
		{"file:///tmp/acta.odt", "docs"},
		{"file:///tmp/cuentas.ods", "sheets"},
		{"file:///tmp/copia.zip", "one"},
		{"file:///tmp/foto.png", "one"}, // Photos no es una sección de este binario
		{"content://com.android.providers.downloads/document/7", "one"},
	} {
		s.recibirURL(enlace(t, c.enlace))
		if got := ap.tomar(); !slices.Equal(got, []string{c.quien + " " + c.enlace}) {
			t.Errorf("%s llegó a %v; quiero solo a %s", c.enlace, got, c.quien)
		}
	}
	s.Seccion("sheets").recibirURLPara(enlace(t, "file:///tmp/acta.odt"), true)
	if got := ap.tomar(); !slices.Equal(got, []string{"sheets file:///tmp/acta.odt"}) {
		t.Errorf("lo soltado sobre Calcus llegó a %v", got)
	}
}

// TestCadaSeccionConsumeYVuelveComoSuProducto: dentro de Sytue One, Photos y CertiPDF
// leen el Drive de la cuenta como SU app (`matrix-native/photos`), no como el Hub; Drive
// lee lo suyo. La vuelta del navegador de Matrix y la del consentimiento llegan al flujo
// que espera la sección por su esquema, y no al del Hub.
//
// VISTO EN ROJO: con ConsumidorAlmacenamiento leyendo siempre el esquema del binario,
// las secciones consumen como "hub"; y con recibirMatrix mirando solo el flujo del
// principal, la vuelta de Photos se pierde.
func TestCadaSeccionConsumeYVuelveComoSuProducto(t *testing.T) {
	s := suiteDeBinario(t, "sytue-one")
	s.ConSecciones(nil, "pdf", "photos", "drive")
	for _, c := range []struct {
		vista    *Suite
		consumer string
	}{
		{s, "hub"},
		{s.Seccion("photos"), "photos"},
		{s.Seccion("pdf"), "pdf"},
		{s.Seccion("drive"), ""},
	} {
		if got, err := c.vista.ConsumidorAlmacenamiento("drive"); err != nil || got != c.consumer {
			t.Errorf("la vista de %q consume el Drive como %q, %v; quiero %q", c.vista.producto, got, err, c.consumer)
		}
	}
	if got, err := s.ConsumidorAlmacenamientoDe("photos", "drive"); err != nil || got != "photos" {
		t.Errorf("ConsumidorAlmacenamientoDe(photos) = %q, %v", got, err)
	}

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]string
		_ = json.NewDecoder(r.Body).Decode(&input)
		estado := "estado-" + input["native_consumer"]
		_ = json.NewEncoder(w).Encode(map[string]string{"native_consumer": input["native_consumer"], "product": input["product"], "state": estado, "authorize_url": "https://rooms.sytue.eu/rooms/matrix/native/start?state=" + estado})
	}))
	defer servidor.Close()
	rooms := api.NewRooms(servidor.URL, nil, servidor.Client())
	inicio := func(producto, consumidor string) api.MatrixNativeAuthorization {
		start, err := rooms.MatrixNativeStartForConsumer(t.Context(), producto, consumidor, storage.LegacyIdentity)
		if err != nil {
			t.Fatal(err)
		}
		return start
	}
	deFotos, deHub := inicio("drive", "photos"), inicio("drive", "hub")
	// La vuelta de Photos es por `sytue-photos`: la vista del Hub no la espera.
	if _, err := s.MatrixBrowserReturn(t.Context(), deFotos); !errors.Is(err, api.ErrMatrixSSO) {
		t.Fatalf("la vista del Hub esperó la vuelta de Photos: %v", err)
	}
	cancelado, cancelar := context.WithCancel(t.Context())
	cancelar()
	if _, err := s.Seccion("photos").MatrixBrowserReturn(cancelado, deFotos); !errors.Is(err, context.Canceled) {
		t.Fatalf("la vista de Photos no esperó su vuelta: %v", err)
	}
	fotos := &matrixAuthorization{start: deFotos, arrived: make(chan api.MatrixNativeCallback, 1)}
	hub := &matrixAuthorization{start: deHub, arrived: make(chan api.MatrixNativeCallback, 1)}
	s.mu.Lock()
	s.ranuraLocked("photos").matrixConsent, s.principal.matrixConsent = fotos, hub
	s.mu.Unlock()
	if !s.recibirMatrix(enlace(t, deFotos.ReturnScheme()+"://matrix/callback?state=estado-photos&ticket=t")) ||
		len(fotos.arrived) != 1 || len(hub.arrived) != 0 {
		t.Fatalf("la vuelta de Photos: a Photos %d, al Hub %d", len(fotos.arrived), len(hub.arrived))
	}
	if !s.recibirMatrix(enlace(t, "sytue-one://matrix/callback?state=estado-hub&ticket=t")) || len(hub.arrived) != 1 {
		t.Fatal("la vuelta del Hub no llegó a su flujo")
	}

	consentDrive := &autorizacionApp{start: api.OAuthAuthorization{State: "s"}, llegada: make(chan api.OAuthCallback, 1)}
	consentHub := &autorizacionApp{start: api.OAuthAuthorization{State: "s"}, llegada: make(chan api.OAuthCallback, 1)}
	s.mu.Lock()
	s.ranuraLocked("drive").consentimiento, s.principal.consentimiento = consentDrive, consentHub
	s.mu.Unlock()
	if !s.recibirConsentimiento(enlace(t, "sytue-drive://connect/callback?state=s&code=c")) ||
		len(consentDrive.llegada) != 1 || len(consentHub.llegada) != 0 {
		t.Fatalf("el consentimiento de Drive: a Drive %d, al Hub %d", len(consentDrive.llegada), len(consentHub.llegada))
	}
	// Y ninguna de las dos vueltas es un enlace para las pantallas.
	ap := &apuntes{}
	s.AlAbrirURL(ap.de("one"))
	s.AlAbrirURLDe("drive", ap.de("drive"))
	s.AlAbrirURLDe("photos", ap.de("photos"))
	s.finArranque()
	s.recibirURL(enlace(t, "sytue-photos://matrix/callback?state=otro&ticket=t"))
	s.recibirURL(enlace(t, "sytue-drive://connect/callback?state=otro&code=c"))
	if got := ap.tomar(); len(got) != 0 {
		t.Fatalf("una vuelta del navegador llegó a las pantallas: %v", got)
	}
}

// TestCadaProductoTieneSuWidgetYSalirLosBorraTodos: el Hub, principal de Sytue One, sigue
// publicando en `eu.sytue.one.json`; Notes, sección, en `eu.sytue.one.notes.json`, con
// su producto. Un aviso del Hub de Notes despierta solo al de Notes. Salir borra los dos.
//
// VISTO EN ROJO: con un solo publicador por binario, el de Notes sustituye al del Hub y
// los dos escriben `eu.sytue.one.json`; y con clearSnapshots mirando solo los
// `<bundle>.json`, el de Notes sobrevive a la salida.
func TestCadaProductoTieneSuWidgetYSalirLosBorraTodos(t *testing.T) {
	t.Cleanup(widgets.SimularLector(true))
	aparte(t)
	app := test.NewApp()
	defer app.Quit()
	s := suiteConSesion(t, appDeWidget{App: app, id: "eu.sytue.one", esquema: "sytue-one"}, "ana")
	s.ConSecciones(nil, "notes")
	reloj := widgets.NuevoRelojDePrueba(time.Now())
	s.ProbarWidgetsCon(reloj.Opciones(widgets.OpcionesPublicador{}))
	var mu sync.Mutex
	lecturas := map[string]int{}
	fuente := func(producto string, n int64) widgets.Fuente {
		return func(context.Context) (widgets.Detail, error) {
			mu.Lock()
			lecturas[producto]++
			mu.Unlock()
			return conDocumentos(n), nil
		}
	}
	tomar := func() map[string]int {
		mu.Lock()
		defer mu.Unlock()
		l := lecturas
		lecturas = map[string]int{}
		return l
	}
	deHub := s.PublicadorWidget(fuente("one", 1))
	deNotas := s.Seccion("notes").PublicadorWidget(fuente("notes", 2))
	if deHub == nil || deNotas == nil || deHub == deNotas ||
		s.PublicadorWidgetDe("one") != deHub || s.PublicadorWidgetDe("notes") != deNotas || s.PublicadorWidgetDe("docs") != nil {
		t.Fatal("cada producto no tiene su publicador")
	}
	s.iniciarWidgets(t.Context())
	avanzar := func() {
		fyne.DoAndWait(func() {})
		reloj.Avanzar(10 * time.Second)
	}
	avanzar()
	if l := tomar(); l["one"] != 1 || l["notes"] != 1 {
		t.Fatalf("al arrancar con sesión, lecturas %v; quiero una de cada uno", l)
	}
	if hub, err := widgets.Read("eu.sytue.one"); err != nil || hub.Product != "one" || hub.Counters[0].Value != 1 {
		t.Fatalf("el del Hub = %+v, %v; quiero el suyo en eu.sytue.one.json", hub, err)
	}
	if notas, err := widgets.ReadSeccion("eu.sytue.one", "notes"); err != nil || notas.Product != "notes" || notas.Counters[0].Value != 2 {
		t.Fatalf("el de Notes = %+v, %v; quiero el suyo en eu.sytue.one.notes.json", notas, err)
	}

	s.AvisoDelHub("notes")
	avanzar()
	if l := tomar(); l["one"] != 0 || l["notes"] != 1 {
		t.Fatalf("un aviso del Hub de Notes: lecturas %v; quiero solo la de Notes", l)
	}

	guardar(t, "", "")
	s.aplicar(ajustes.Leer())
	avanzar()
	esperarBorrado(t, "eu.sytue.one")
	for range 200 {
		// El fichero, no lo que se deja leer: sin sesión, el lector ya no lo enseña.
		if _, err := widgets.ReadSeccion("eu.sytue.one", "notes"); errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("al salir, el widget de Notes sigue ahí")
}

// TestElConjuntoAbreSusSeccionesDentro: con api.EnElConjunto = AbrirDentro, abrir un
// documento de Docus desde Drive en Sytue One no sale al sistema (que podría elegir la
// app suelta instalada al lado): llega a la sección, con su `alLlegar`. Lo de un
// producto que el binario no lleva sigue al sistema. Sin secciones, AbrirDentro no
// atiende nada.
//
// VISTO EN ROJO: con AbrirDentro devolviendo false, el enlace de Docus llega al sistema.
func TestElConjuntoAbreSusSeccionesDentro(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()
	espia := nuevaEspia(appDeWidget{App: a, esquema: "sytue-one"})
	s := Abrir(espia, "sytue.eu")
	if s.AbrirDentro(enlace(t, "sytue-one:/inbox")) {
		t.Fatal("sin secciones, AbrirDentro atendió un enlace")
	}
	m := &montador{s: s, ap: &apuntes{}}
	s.ConSecciones(m.alLlegar, "docs")
	s.AlAbrirURL(m.ap.de("one"))
	s.finArranque()
	antes := api.EnElConjunto
	api.EnElConjunto = s.AbrirDentro
	t.Cleanup(func() { api.EnElConjunto = antes })

	if !api.AbrirFichero(espia, "sytue.eu", "", "acta.odt", api.Referencia{ID: "abc"}) {
		t.Fatal("el documento no se abrió")
	}
	if err := api.AbrirEn(espia, "sytue.eu", "one", "", "/inbox"); err != nil {
		t.Fatal(err)
	}
	if got := m.ap.tomar(); !slices.Equal(got, []string{"docs sytue-docs:/open-from-drive?file=abc&volver=", "one sytue-one:/inbox"}) {
		t.Fatalf("dentro llegó %v", got)
	}
	if !slices.Equal(m.llegadas, []string{"docs", "one"}) {
		t.Fatalf("alLlegar(%v)", m.llegadas)
	}
	if got := espia.abiertas(); len(got) != 0 {
		t.Fatalf("lo de las secciones salió al sistema: %v", got)
	}
	if err := api.AbrirEn(espia, "sytue.eu", "mail", "", "/inbox"); err != nil {
		t.Fatal(err)
	}
	if got := espia.abiertas(); len(got) != 1 || got[0] != "sytue-mail:/inbox" {
		t.Fatalf("Mail, que este binario no lleva, debía ir al sistema: %v", got)
	}
}
