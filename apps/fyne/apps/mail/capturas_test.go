// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// LAS CAPTURAS DE LA APP: el cajón del teléfono con cuentas de correo externas, que es
// la captura del dueño de MAIL-15 (390 de ancho, el de un iPhone), y el carril de
// escritorio con las mismas cuentas. Sin `SYTUE_CAPTURAS` no guardan nada y solo
// comprueban que pintan.

// direccionLarga es la de la captura del dueño, que se cortaba en «…@outlook.cor».
const direccionLarga = "daniel.delgador@outlook.com"

// carpetasDeOutlook son las de la captura: Recibidos y Spam con dos sin leer, el resto
// a cero y la Bandeja de salida con su rol.
var carpetasDeOutlook = []api.ExternalMailFolder{
	{ID: "in", Name: "Inbox", Role: "inbox", Unread: 2},
	{ID: "dr", Name: "Drafts", Role: "drafts"},
	{ID: "se", Name: "Sent Items", Role: "sent"},
	{ID: "ar", Name: "Archive", Role: "archive"},
	{ID: "sp", Name: "Junk Email", Role: "junk", Unread: 2},
	{ID: "de", Name: "Deleted Items", Role: "trash"},
	{ID: "ob", Name: "Outbox", Role: "outbox"},
}

// cuentaExterna es una cuenta de Outlook conectada con esa dirección.
func cuentaExterna(id, direccion string) api.ExternalMailAccount {
	return api.ExternalMailAccount{
		InstanceID: id, Provider: "microsoft", Address: direccion, Connected: true, Services: []string{"mail"},
		Capabilities: api.ExternalMailCapabilities{Read: true, Send: true, Actions: true},
	}
}

// cajonConCuentas monta Mail en una ventana de `ancho`×`alto` con esas cuentas (todas
// con las carpetas de Outlook) y, en el teléfono, el cajón abierto.
func cajonConCuentas(t *testing.T, ancho, alto float32, cuentas ...api.ExternalMailAccount) (*Buzon, fyne.Window) {
	t.Helper()
	ui.SinMovimiento = true
	t.Cleanup(func() { ui.SinMovimiento = false })
	carpetas := map[string][]api.ExternalMailFolder{}
	for _, c := range cuentas {
		carpetas[c.InstanceID] = carpetasDeOutlook
	}
	s := &correoFalso{cuentas: api.ExternalMailAccounts{Items: cuentas}, carpetas: carpetas}
	b := correoDePrueba(t, s).b
	w := test.NewWindow(b.P.Objeto())
	w.SetPadded(false)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(ancho, alto))
	b.ponerCarpetas([]api.Mailbox{
		{ID: "sytue-inbox", Name: "Inbox", Role: "inbox", UnreadEmails: 3},
		{ID: "sytue-junk", Name: "Junk", Role: "junk", UnreadEmails: 24},
		{ID: "sytue-trash", Name: "Trash", Role: "trash", UnreadEmails: 2},
	})
	b.carpetaID, b.P.Menu.CarpetaID = "sytue-inbox", "sytue-inbox"
	b.cargarExternas()
	if ancho < ui.Estrecho {
		b.P.ponerCajon(true)
	}
	b.P.Refrescar()
	return b, w
}

// lateralDe es el menú montado en la ventana.
func lateralDe(t *testing.T, w fyne.Window) *ui.Lateral {
	t.Helper()
	var l *ui.Lateral
	recorrer(w.Content(), func(o fyne.CanvasObject) {
		if x, es := o.(*ui.Lateral); es && l == nil {
			l = x
		}
	})
	if l == nil {
		t.Fatal("no hay menú lateral")
	}
	return l
}

// recorrer visita el árbol: contenedores, desplazadores y lo que dibujan los widgets.
func recorrer(o fyne.CanvasObject, f func(fyne.CanvasObject)) {
	if o == nil || !o.Visible() {
		return
	}
	f(o)
	switch x := o.(type) {
	case *fyne.Container:
		for _, h := range x.Objects {
			recorrer(h, f)
		}
	case *container.Scroll:
		recorrer(x.Content, f)
	case fyne.Widget:
		for _, h := range test.WidgetRenderer(x).Objects() {
			recorrer(h, f)
		}
	}
}

func guardarCaptura(t *testing.T, img image.Image, nombre string) {
	t.Helper()
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, nombre+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("captura en %s/%s.png", dir, nombre)
}

func capturarCanvas(t *testing.T, w fyne.Window, nombre string) {
	t.Helper()
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		return
	}
	img := w.Canvas().Capture()
	if img.Bounds().Dx() == 0 {
		t.Fatal("la captura ha salido vacía")
	}
	guardarCaptura(t, img, nombre)
}

func TestLasCapturasDeLaApp(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	larga := cuentaExterna("larga", direccionLarga)
	casos := []struct {
		nombre      string
		ancho, alto float32
		modo        string
		cuentas     []api.ExternalMailAccount
	}{
		{"movil-cajon-cuenta-externa", 390, 844, "claro", []api.ExternalMailAccount{larga}},
		{"movil-estrecho-cajon-cuenta-externa", 300, 650, "claro", []api.ExternalMailAccount{larga}},
		{"movil-cajon-cuenta-externa-oscuro", 390, 844, "oscuro", []api.ExternalMailAccount{larga}},
		{"movil-cajon-tres-cuentas", 390, 844, "claro", []api.ExternalMailAccount{
			larga, cuentaExterna("trabajo", "ana@trabajo.eu"), cuentaExterna("otra", "una.direccion.muy.larga.de.verdad@empresa-con-nombre-largo.eu"),
		}},
		{"escritorio-cuenta-externa", 1280, 800, "claro", []api.ExternalMailAccount{larga}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			tema.Elegir(c.modo)
			_, w := cajonConCuentas(t, c.ancho, c.alto, c.cuentas...)
			img := w.Canvas().Capture()
			if img.Bounds().Dx() == 0 {
				t.Fatal("la captura ha salido vacía")
			}
			guardarCaptura(t, img, "mail-"+c.nombre)
		})
	}
	// La página de ajustes (`MailSettings.tsx`): en ancho, el botón a la derecha de cada
	// fila; en el teléfono, debajo de su texto.
	for _, c := range []struct {
		nombre      string
		ancho, alto float32
		modo        string
	}{
		{"escritorio-ajustes", 1280, 800, "claro"},
		{"escritorio-ajustes-oscuro", 1280, 800, "oscuro"},
		{"movil-ajustes", 390, 844, "claro"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			tema.Elegir(c.modo)
			s := servicioConTodas()
			fin := time.Now().AddDate(0, 0, 10)
			s.vacaciones = api.MailVacation{Enabled: true, Subject: "Fuera", EndsAt: &fin}
			b, w, _ := buzonConVentana(t, s, fyne.NewSize(c.ancho, c.alto))
			b.firma = "Ana"
			b.verAjustes()
			img := w.Canvas().Capture()
			if img.Bounds().Dx() == 0 {
				t.Fatal("la captura ha salido vacía")
			}
			guardarCaptura(t, img, "mail-"+c.nombre)
		})
	}
	// «Opciones de búsqueda» (MAIL-07), abierto con una consulta escrita: los campos
	// rellenos con lo que decía y colgando del embudo junto al buscador.
	for _, c := range []struct {
		nombre      string
		ancho, alto float32
		modo        string
	}{
		{"escritorio-opciones-busqueda", 1280, 800, "claro"},
		{"escritorio-opciones-busqueda-oscuro", 1280, 800, "oscuro"},
		{"movil-opciones-busqueda", 390, 844, "claro"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			tema.Elegir(c.modo)
			b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(c.ancho, c.alto))
			bandeja := b.P.Bandeja
			bandeja.Consulta = `from:ana subject:"informe anual" has:attachment after:2026-01-01 factura`
			r := test.WidgetRenderer(bandeja).(*bandejaRenderer)
			r.busqueda.PonerTexto(bandeja.Consulta)
			// Con la consulta puesta, el teléfono enseña la franja de búsqueda y en ella el
			// botón de opciones: sin volver a maquetar, el botón seguía oculto en (0,0) y el
			// panel salía anclado a la esquina, encima del título.
			bandeja.Refresh()
			bandeja.abrirOpcionesBusqueda(r.opciones)
			img := w.Canvas().Capture()
			if img.Bounds().Dx() == 0 {
				t.Fatal("la captura ha salido vacía")
			}
			guardarCaptura(t, img, "mail-"+c.nombre)
		})
	}
}

// TestLasCapturasDePosponerYSilenciar: el lector de un hilo pospuesto y silenciado con
// sus dos franjas, el menú del reloj abierto y Recibidos con lo vuelto de «Pospuestos»
// arriba (con su reloj y la hora de vuelta). Con SYTUE_CAPTURAS escribe los PNG.
func TestLasCapturasDePosponerYSilenciar(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	hasta := time.Date(2026, 12, 24, 8, 0, 0, 0, time.Local)
	for _, c := range []struct {
		nombre      string
		ancho, alto float32
		modo        string
		menu        bool
	}{
		{"escritorio-lector-franjas", 1280, 800, "claro", false},
		{"escritorio-lector-franjas-oscuro", 1280, 800, "oscuro", false},
		{"movil-lector-franjas", 390, 844, "claro", false},
		{"escritorio-lector-posponer-menu", 1280, 800, "claro", true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			tema.Elegir(c.modo)
			s := conPospuestos()
			s.estado = api.MailEstadoHilo{Muted: true, SnoozedUntil: &hasta}
			b, w, _ := buzonConVentana(t, s, fyne.NewSize(c.ancho, c.alto))
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			if textos, _ := franjasDelLector(t, b.P.Lector); len(textos) != 2 {
				t.Fatalf("el lector no enseña las dos franjas: %q", textos)
			}
			if c.menu {
				r := test.WidgetRenderer(b.P.Lector).(*lectorRenderer)
				var reloj *ui.Boton
				var buscar func(os []fyne.CanvasObject)
				buscar = func(os []fyne.CanvasObject) {
					for _, o := range os {
						switch v := o.(type) {
						case *ui.Boton:
							if v.Rotulo == "Cambiar la fecha" {
								reloj = v
							}
						case *fyne.Container:
							buscar(v.Objects)
						}
					}
				}
				buscar(r.barra.Objects)
				if reloj == nil {
					t.Fatal("no está el reloj de posponer en la barra")
				}
				reloj.Tapped(nil)
			}
			capturarCanvas(t, w, "mail-"+c.nombre)
		})
	}
	for _, c := range []struct {
		nombre      string
		ancho, alto float32
		modo        string
	}{
		{"escritorio-recibidos-vuelto-arriba", 1280, 800, "claro"},
		{"movil-recibidos-vuelto-arriba", 390, 844, "oscuro"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			tema.Elegir(c.modo)
			s := conPospuestos()
			volvio := hace.Add(-10 * time.Minute)
			vuelto := sobre("mv", "hv", "in", "Factura de marzo", false, 30*24*time.Hour)
			vuelto.UnsnoozedAt = &volvio
			s.paginas = map[string][]api.MailMessage{"": {
				vuelto,
				sobre("mn", "hn", "in", "Hoy", true, time.Hour),
				sobre("mo", "ho", "in", "Ayer", true, 26*time.Hour),
			}}
			s.siguiente = nil
			b, w, _ := buzonConVentana(t, s, fyne.NewSize(c.ancho, c.alto))
			if cs := b.P.Bandeja.Conversaciones; len(cs) == 0 || cs[0].HiloID != "hv" {
				t.Fatalf("lo vuelto no encabeza Recibidos: %+v", cs)
			}
			capturarCanvas(t, w, "mail-"+c.nombre)
		})
	}
}

// MAIL-15: en el cajón del teléfono, más estrecho que los 260 del carril, una dirección
// larga se salía por la derecha y con ella el contenido entero del cuerpo: los galones
// quedaban fuera, los contadores debajo de la barra de desplazamiento («2» cortado en
// Recibidos y Spam) y el rótulo de la sección llegaba al borde. Ahora todo cabe en el
// cajón, la barra va en el canalón derecho y la dirección conserva su dominio.
//
// VISTO EN ROJO (2026-11-09) con el desplazador de antes (dentro de los dos canalones y
// tan ancho como su fila más ancha), y con la fila de la cuenta en dos líneas.
func TestElCajonDelTelefonoCabeConUnaCuentaLarga(t *testing.T) {
	// 300 de ancho: el cajón se queda en 244, como en la captura del dueño.
	b, w := cajonConCuentas(t, 300, 650, cuentaExterna("larga", direccionLarga))
	l := lateralDe(t, w)
	d := fyne.CurrentApp().Driver()
	borde := d.AbsolutePositionForObject(l).X + l.Size().Width
	canal := tema.Espacio(4)
	if l.Size().Width >= tema.AnchoLateral {
		t.Fatalf("el cajón mide %v: en este teléfono es más estrecho que el carril", l.Size().Width)
	}
	// El desplazador llega al borde: su barra se pinta en el canalón, no encima.
	var desplaza *container.Scroll
	recorrer(l, func(o fyne.CanvasObject) {
		if x, es := o.(*container.Scroll); es && desplaza == nil {
			desplaza = x
		}
	})
	if desplaza == nil {
		t.Fatal("el cuerpo del menú no desplaza")
	}
	if x := d.AbsolutePositionForObject(desplaza).X + desplaza.Size().Width; x != borde {
		t.Errorf("el desplazador acaba en x = %v y el cajón en %v: la barra pisa los contadores", x, borde)
	}
	var cuenta *ui.FilaLateral
	contadores := 0
	recorrer(l, func(o fyne.CanvasObject) {
		f, es := o.(*ui.FilaLateral)
		if !es {
			return
		}
		x := d.AbsolutePositionForObject(f).X + f.Size().Width
		if x > borde-canal+0.01 {
			t.Errorf("la fila %q acaba en x = %v, dentro del canalón de la barra (%v)", f.Rotulo, x, borde-canal)
		}
		if f.Contador != "" {
			contadores++
		}
		if f.Rotulo == direccionLarga {
			cuenta = f
		}
	})
	if cuenta == nil {
		t.Fatal("no está la cuenta en el cajón")
	}
	if contadores < 4 {
		t.Errorf("solo %d filas con contador: faltan los de la cuenta", contadores)
	}
	// La dirección en una línea, con el dominio entero y los puntos en medio.
	var textos []string
	for _, o := range test.WidgetRenderer(cuenta).Objects() {
		if txt, es := o.(*canvas.Text); es && txt.Visible() && txt.Text != "" {
			textos = append(textos, txt.Text)
		}
	}
	if len(textos) != 1 || !strings.HasSuffix(textos[0], "@outlook.com") {
		t.Errorf("la cuenta se pinta %q: en una línea y con «@outlook.com» entero", textos)
	}
	// Una sola cuenta: abierta, con sus carpetas a menos sangría que «Buzones».
	if !b.P.Menu.cuentaAbierta("larga") {
		t.Error("una cuenta sola arranca plegada")
	}
	_, hijos := ramaDe(t, b.P.Menu.seccionExternas(tema.Claro), direccionLarga)
	if len(hijos) != len(carpetasDeOutlook) {
		t.Fatalf("la cuenta abierta tiene %d carpetas", len(hijos))
	}
	if g := GlifoCarpeta("outbox"); g != BandejaSalidaD {
		t.Errorf("la Bandeja de salida lleva %q", g)
	}
	// Las carpetas a cero no pintan contador, pero se ven.
	for _, h := range hijos {
		if (h.Contador == "") != (h.Rotulo != b.P.T.T("folder.inbox", nil) && h.Rotulo != b.P.T.T("folder.junk", nil)) {
			t.Errorf("la carpeta %q lleva contador %q", h.Rotulo, h.Contador)
		}
	}
}

// correoParaMirar trae de todo lo que el lector enseña ahora: un enlace que dice una cosa y
// lleva a otra, un código, rastreadores y tres adjuntos.
func correoParaMirar(t *testing.T) string {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 320, 200))
	for i := range im.Pix {
		im.Pix[i] = uint8(i % 251)
	}
	var foto bytes.Buffer
	if err := png.Encode(&foto, im); err != nil {
		t.Fatal(err)
	}
	crudo, err := eml.Componer(eml.Salida{
		De: "avisos@tienda.example", Para: []string{"ada@example.org"}, Asunto: "Tu código de verificación es 482913",
		Texto: "Hola, Ada:\n\nTu código de verificación es 482913. Caduca en diez minutos.\n\nEntra en https://banco.example para usarlo.\n",
		HTML: `<p>Hola, Ada:</p><p>Tu código de verificación es <b>482913</b>. Caduca en diez minutos.</p>` +
			`<p>Entra en <a href="https://ladron.example/entrar">https://banco.example</a> para usarlo.</p><p><img src="https://img.tienda.example/portada.png" width="300" height="80"></p>` +
			`<img src="https://pixel.tienda.example/a.gif" width="1" height="1"><img src="https://pixel.tienda.example/b.gif" width="1" height="1">`,
		Adjuntos: []eml.Adjunto{
			{Nombre: "Presupuesto de la reforma de la cocina, segunda versión.png", Tipo: "image/png", Datos: foto.Bytes()},
			{Nombre: "leeme.txt", Tipo: "text/plain", Datos: []byte(strings.Repeat("Una línea del fichero de texto.\n", 60))},
			{Nombre: "datos.bin", Tipo: "application/octet-stream", Datos: make([]byte, 2048)},
		},
	}, hace)
	if err != nil {
		t.Fatal(err)
	}
	return "List-Unsubscribe: <mailto:baja+0123456789abcdef0123456789abcdef@lista.tienda.example?subject=baja>\r\n" + string(crudo)
}

// TestLasCapturasDeLasFuncionesNuevas: cada función nueva en ancho y en el teléfono, en
// claro y en oscuro. Con SYTUE_CAPTURAS escribe los PNG, que hay que mirar.
func TestLasCapturasDeLasFuncionesNuevas(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	ui.SinMovimiento = true
	t.Cleanup(func() { ui.SinMovimiento = false; tema.Elegir("") })
	alAleman := func(b *Buzon) {
		tr, err := Traductor("de")
		if err != nil {
			t.Fatal(err)
		}
		b.P.T, b.P.Locale, b.P.Lector.T, b.P.Bandeja.T = tr, "de", tr, tr
	}
	reglas := func(b *Buzon) { b.verReglas(nil) }
	firmas := func(b *Buzon) *dialogoFirmas {
		b.guardarAqui(ClaveFirmas, []FirmaExtra{
			{ID: "1", Nombre: "Ventas", Texto: "Equipo de ventas\nAcme", De: "ventas@example.org"},
			{ID: "2", Nombre: "Una firma con un nombre bastante largo para probar el recorte", Texto: "A."},
		})
		return b.editarFirma()
	}
	escenas := []struct {
		nombre string
		abrir  func(t *testing.T, b *Buzon, w fyne.Window)
	}{
		{"lista", func(t *testing.T, b *Buzon, _ fyne.Window) { b.fijar("h2") }},
		{"lista-compacta", func(t *testing.T, b *Buzon, _ fyne.Window) { b.fijar("h2"); b.cambiarDensidad(DensidadCompacta) }},
		{"lector", func(t *testing.T, b *Buzon, _ fyne.Window) { mensajeAbierto(t, b, "h2") }},
		{"lector-formato", func(t *testing.T, b *Buzon, _ fyne.Window) { mensajeAbierto(t, b, "h2") }},
		{"lector-mas", func(t *testing.T, b *Buzon, w fyne.Window) {
			mensajeAbierto(t, b, "h2")
			ofrece(w, b.P.T.T("reader.messageActions", nil)).Tapped(nil)
		}},
		{"lector-hilo-mas", func(t *testing.T, b *Buzon, w fyne.Window) {
			mensajeAbierto(t, b, "h2")
			ofrece(w, b.P.T.T("reader.moreActions", nil)).Tapped(nil)
		}},
		{"lector-adjunto", func(t *testing.T, b *Buzon, _ fyne.Window) {
			m := mensajeAbierto(t, b, "h2")
			b.verAdjunto(m, AdjuntoVisible{Adjunto: b.cuerpos[m.ID].Adjuntos[0]})
		}},
		{"lector-adjunto-texto", func(t *testing.T, b *Buzon, _ fyne.Window) {
			m := mensajeAbierto(t, b, "h2")
			b.verAdjunto(m, AdjuntoVisible{Adjunto: b.cuerpos[m.ID].Adjuntos[1]})
		}},
		{"lector-original", func(t *testing.T, b *Buzon, _ fyne.Window) { b.verOriginal(mensajeAbierto(t, b, "h2")) }},
		{"baja", func(t *testing.T, b *Buzon, _ fyne.Window) { b.darseDeBaja(mensajeAbierto(t, b, "h2")) }},
		{"seguimiento", func(t *testing.T, b *Buzon, _ fyne.Window) { b.elegirSeguimiento(mensajeAbierto(t, b, "h2"), 0) }},
		{"busquedas", func(t *testing.T, b *Buzon, w fyne.Window) {
			b.guardarAqui(ClaveBusquedas, Busquedas{Recientes: []string{"factura", "from:ana subject:\"informe anual\" has:attachment"}, Guardadas: []string{"is:unread from:direccion"}})
			b.pintarLista()
			b.P.Bandeja.abrirOpcionesBusqueda(test.WidgetRenderer(b.P.Bandeja).(*bandejaRenderer).opciones)
		}},
		{"redactor", func(t *testing.T, b *Buzon, w fyne.Window) {
			firmas(b).d.Cerrar()
			b.Redactar()
			if x := ofrece(w, b.P.T.T("signature.title", nil)); x != nil {
				x.Tapped(nil)
			}
		}},
		{"redactor-pie", func(t *testing.T, b *Buzon, _ fyne.Window) {
			firmas(b).d.Cerrar()
			b.Redactar()
		}},
		{"redactor-minimizado", func(t *testing.T, b *Buzon, _ fyne.Window) {
			b.abrirRedactor(Borrador{Para: "ana@example.org", Asunto: "Presupuesto de la reforma de la cocina, segunda versión"})
			b.minimizar(b.redaccion)
		}},
		{"redactor-minimizado-lector", func(t *testing.T, b *Buzon, _ fyne.Window) {
			b.abrirRedactor(Borrador{Para: "ana@example.org", Asunto: "Informe"})
			b.minimizar(b.redaccion)
			mensajeAbierto(t, b, "h2")
		}},
		{"redactor-fuera", func(t *testing.T, b *Buzon, _ fyne.Window) {
			b.abrirRedactor(Borrador{Para: "ana@otra.eu, bea@tercera.eu", Asunto: "Hola", Cuerpo: "Qué tal."})
			b.enviar(b.redaccion, avisosVistos{})
		}},
		{"firmas", func(t *testing.T, b *Buzon, _ fyne.Window) { firmas(b) }},
		{"firmas-editar", func(t *testing.T, b *Buzon, _ fyne.Window) { firmas(b).escribir(b.firmasExtra()[0]) }},
		{"reglas", func(t *testing.T, b *Buzon, _ fyne.Window) { reglas(b) }},
		{"reglas-aleman", func(t *testing.T, b *Buzon, _ fyne.Window) { alAleman(b); reglas(b) }},
		{"firmas-aleman", func(t *testing.T, b *Buzon, _ fyne.Window) { alAleman(b); firmas(b).escribir(b.firmasExtra()[0]) }},
		{"reglas-aplicar", func(t *testing.T, b *Buzon, _ fyne.Window) {
			g := b.verReglas(nil)
			g.confirmarAplicar(g.lista[0])
		}},
	}
	for _, e := range escenas {
		for _, v := range []struct {
			nombre      string
			ancho, alto float32
			modo        string
		}{
			{"escritorio", 1280, 800, "claro"},
			{"escritorio-oscuro", 1280, 800, "oscuro"},
			{"movil", 390, 844, "claro"},
			{"movil-oscuro", 390, 844, "oscuro"},
		} {
			t.Run(e.nombre+"-"+v.nombre, func(t *testing.T) {
				tema.Elegir(v.modo)
				base := servicioConTodas()
				base.firma, base.alias = "Ada Lovelace\nAcme", []string{"ventas@example.org"}
				base.crudo["m2"] = correoParaMirar(t)
				for i := range base.paginas[""] {
					if x := &base.paginas[""][i]; x.ID == "m2" {
						x.HasAttachment, x.From = true, "avisos@tienda.example"
						x.Subject = "Tu código de verificación es 482913"
					}
				}
				base.reglas = []api.MailFilter{
					{ID: "r1", Name: "Boletines", Enabled: true, MatchFrom: "newsletter@", MoveTo: "ar", MarkRead: true},
					{ID: "r2", MatchFrom: "direccion@example.org", MatchSubject: "informe trimestral", MarkFlagged: true},
				}
				enviado := sobre("e1", "h7", "se", "Presupuesto de la reforma", true, 5*24*time.Hour)
				enviado.From = "ada@example.org"
				s, _ := enBoveda(base)
				s.otros = map[string][]api.MailMessage{"h7": {enviado}}
				b, w, _ := buzonConVentana(t, s, fyne.NewSize(v.ancho, v.alto))
				if strings.HasPrefix(e.nombre, "lector-formato") {
					b.ConFormato()
				}
				b.Preferencias = almacenAjustesFalso{ClaveSeguimiento: `[{"hilo":"h7","desde":"` + enviado.ReceivedAt.UTC().Format(time.RFC3339Nano) + `","dias":3}]`}
				b.Refrescar()
				e.abrir(t, b, w)
				capturarCanvas(t, w, "nueva-"+e.nombre+"-"+v.nombre)
			})
		}
	}
}
