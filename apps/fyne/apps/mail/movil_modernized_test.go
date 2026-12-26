// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func conversacionesModernized(ahora time.Time) []Conversacion {
	hoy := func(h, m int) time.Time {
		return time.Date(ahora.Year(), ahora.Month(), ahora.Day(), h, m, 0, 0, ahora.Location())
	}
	ayer := func(h, m int) time.Time {
		d := ahora.AddDate(0, 0, -1)
		return time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, ahora.Location())
	}
	return []Conversacion{
		{
			HiloID: "gp-order", Total: 1, SinLeer: true, ConAdjunto: true,
			Ultimo: Mensaje{
				ID: "m1", HiloID: "gp-order",
				De:         []Direccion{{Nombre: "Google Play", Correo: "googleplay-noreply@google.com"}},
				Asunto:     "Your Google Play Order Receipt from Dec 19, 2026",
				Recibido:   hoy(19, 29),
				ConAdjunto: true,
			},
		},
		{
			HiloID: "gp-refund", Total: 2, SinLeer: true,
			Ultimo: Mensaje{
				ID: "m2", HiloID: "gp-refund",
				De:       []Direccion{{Nombre: "Google Play", Correo: "googleplay-noreply@google.com"}},
				Asunto:   "Your Google Play refund has been approved",
				Recibido: hoy(18, 47),
			},
		},
		{
			HiloID: "gh-pat", Total: 1, SinLeer: true,
			Ultimo: Mensaje{
				ID: "m3", HiloID: "gh-pat",
				De:       []Direccion{{Nombre: "GitHub", Correo: "noreply@github.com"}},
				Asunto:   "[GitHub] A fine-grained personal access token has been created",
				Recibido: hoy(17, 29),
			},
		},
		{
			HiloID: "amz-1", Total: 1, SinLeer: false,
			Ultimo: Mensaje{
				ID: "m4", HiloID: "amz-1",
				De:       []Direccion{{Nombre: "Amazon.es", Correo: "order-update@amazon.es"}},
				Asunto:   "Entregado: «ISDIN Bexident Fresh Breath…»",
				Recibido: hoy(14, 22),
				Leido:    true,
			},
		},
		{
			HiloID: "amz-2", Total: 1, SinLeer: true,
			Ultimo: Mensaje{
				ID: "m5", HiloID: "amz-2",
				De:       []Direccion{{Nombre: "Amazon.es", Correo: "shipment-tracking@amazon.es"}},
				Asunto:   "En reparto: «ISDIN Bexident Fresh Breath…»",
				Recibido: hoy(11, 34),
			},
		},
		{
			HiloID: "pp-1", Total: 1, SinLeer: false,
			Ultimo: Mensaje{
				ID: "m6", HiloID: "pp-1",
				De:       []Direccion{{Correo: "servicio@paypal.es"}},
				Asunto:   "Su reembolso de Google Payment Ireland Limited",
				Recibido: ayer(20, 15),
				Leido:    true,
			},
		},
		{
			HiloID: "hp-1", Total: 1, SinLeer: true,
			Ultimo: Mensaje{
				ID: "m7", HiloID: "hp-1",
				De:       []Direccion{{Nombre: "HP Instant Ink", Correo: "support@hp.com"}},
				Asunto:   "Cambio importante en el proceso de devolución de cartuchos",
				Recibido: ayer(18, 10),
			},
		},
		{
			HiloID: "g1-1", Total: 1, SinLeer: true,
			Ultimo: Mensaje{
				ID: "m8", HiloID: "g1-1",
				De:       []Direccion{{Nombre: "Google One", Correo: "googleone-noreply@google.com"}},
				Asunto:   "Explore your new Google AI Ultra plan, included storage",
				Recibido: ayer(16, 40),
			},
		},
		{
			HiloID: "yt-1", Total: 2, SinLeer: true, Destacada: true,
			Ultimo: Mensaje{
				ID: "m9", HiloID: "yt-1",
				De:        []Direccion{{Nombre: "YouTube", Correo: "noreply@youtube.com"}},
				Asunto:    "Welcome to your new YouTube Premium membership",
				Recibido:  ayer(12, 5),
				Destacado: true,
			},
		},
	}
}

func TestMovilModernizedCabeceraCategoriasYDocks(t *testing.T) {
	tr := traductor(t)
	ahora := time.Date(2026, 12, 19, 19, 48, 0, 0, time.UTC)

	p := NuevaPantalla(tr, "es")
	p.Reloj(func() time.Time { return ahora })
	p.Bandeja.Titulo = "Bandeja de entrada"
	p.Bandeja.Rol = "inbox"
	p.Bandeja.Estado = Listo
	p.Bandeja.Conversaciones = conversacionesModernized(ahora)
	p.Bandeja.TotalNoLeidos = 128
	p.Bandeja.CategoriaNoLeidos = map[CategoriaBandeja]int{
		CategoriaPrincipal:   7,
		CategoriaSocial:      3,
		CategoriaPromociones: 0,
		CategoriaBoletines:   1,
	}

	var destacada, seleccionada, abierta string
	var redactar int
	p.Acciones.Destacar = func(c Conversacion) { destacada = c.HiloID }
	p.Bandeja.AlMarcar = func(c Conversacion, _ int) { seleccionada = c.HiloID }
	p.Bandeja.AlElegir = func(c Conversacion) { abierta = c.HiloID }
	p.Menu.AlRedactar = func() { redactar++ }

	barra, parar := ui.BarraSuiteDePrueba(tr, iconos.Mail)
	t.Cleanup(parar)

	w := test.NewTempWindow(t, barra.Montar(p.Objeto()))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))
	p.Refrescar()

	if !p.Bandeja.ModoMovil {
		t.Fatal("a 390×844 la bandeja tiene que activar ModoMovil")
	}
	if p.Movil.Size().Height != ui.AltoBarraMovilCircular {
		t.Fatalf("cabecera móvil mide %.0f y debe medir %.0f", p.Movil.Size().Height, ui.AltoBarraMovilCircular)
	}
	if barra.Position().X < 300 {
		t.Fatalf("BarraSuite en cabecera limpia debe ocupar solo el hueco derecho de cuenta, está en x=%.0f", barra.Position().X)
	}
	if !p.pildoraNoLeidos.Visible() || !p.btnBuscarMovil.Visible() || !p.btnRedactarMovil.Visible() {
		t.Fatal("el muelle inferior móvil («No leídos», buscar, redactar) debe verse en la lista a 390×844")
	}
	if p.pildoraNoLeidos.NoLeidos != 128 {
		t.Fatalf("píldora No leídos = %d, quiero 128", p.pildoraNoLeidos.NoLeidos)
	}
	if !p.Bandeja.r.tiraCategorias.Visible() {
		t.Fatal("la tira de categorías móvil tiene que estar visible en la bandeja de entrada")
	}
	if !p.Bandeja.r.chipsCat[0].Activo || !p.Bandeja.r.chipsCat[1].ConPunto {
		t.Fatal("Principal debe estar activa y Social debe mostrar el punto de no leídos")
	}
	if p.Bandeja.r.cabecera.Visible() || p.Bandeja.r.tiraFiltros.Visible() {
		t.Fatal("en móvil se ocultan la cabecera repetida y la franja de filtros de escritorio")
	}

	// Captura oscura y clara a 390×844 cuando SYTUE_CAPTURAS está definido.
	t.Cleanup(func() { tema.Elegir("") })
	tema.Elegir("oscuro")
	barra.Refresh()
	p.Refrescar()
	guardarCaptura(t, w.Canvas().Capture(), "movil-modernized-oscuro")

	tema.Elegir("claro")
	barra.Refresh()
	p.Refrescar()
	guardarCaptura(t, w.Canvas().Capture(), "movil-modernized-claro")
	tema.Elegir("")
	barra.Refresh()
	p.Refrescar()

	// Interacciones del muelle y filas.
	test.Tap(p.pildoraNoLeidos)
	if p.Bandeja.Filtro != FiltroNoLeidas {
		t.Fatal("pulsar «No leídos» debe activar FiltroNoLeidas")
	}
	test.Tap(p.pildoraNoLeidos)
	if p.Bandeja.Filtro != FiltroTodas {
		t.Fatal("volver a pulsar «No leídos» debe volver a FiltroTodas")
	}

	test.Tap(p.btnRedactarMovil)
	if redactar != 1 {
		t.Fatalf("botón redactar móvil disparó %d veces, quiero 1", redactar)
	}

	test.Tap(p.btnBuscarMovil)
	if !p.Bandeja.BusquedaMovilAbierta || p.pildoraNoLeidos.Visible() {
		t.Fatal("pulsar la lupa móvil debe abrir la búsqueda y esconder el muelle inferior")
	}
	test.Tap(p.Bandeja.r.cerrarBusqueda)
	if p.Bandeja.BusquedaMovilAbierta || !p.pildoraNoLeidos.Visible() {
		t.Fatal("cerrar la búsqueda móvil debe devolver el muelle inferior")
	}

	// Estrella y selección por avatar squircle en una fila móvil.
	var fila *FilaConversacion
	recorrer(p.Bandeja, func(o fyne.CanvasObject) {
		if f, ok := o.(*FilaConversacion); ok && fila == nil {
			fila = f
		}
	})
	if fila == nil || !fila.Movil {
		t.Fatal("no se encontró ninguna FilaConversacion en modo móvil")
	}
	var estrella *botonEstrellaFila
	recorrer(fila, func(o fyne.CanvasObject) {
		if b, ok := o.(*botonEstrellaFila); ok && estrella == nil {
			estrella = b
		}
	})
	if estrella == nil {
		t.Fatal("la fila móvil debe tener su botón interactivo de estrella")
	}
	test.Tap(estrella)
	if destacada != fila.Conv.HiloID || abierta != "" {
		t.Fatalf("tocar estrella: destacada=%q abierta=%q", destacada, abierta)
	}
	fila.Tapped(&fyne.PointEvent{Position: fyne.NewPos(margenFilaMovil+10, AltoFilaMovil/2)})
	if seleccionada != fila.Conv.HiloID || abierta != "" {
		t.Fatalf("tocar el avatar squircle debe marcar sin abrir: seleccionada=%q abierta=%q", seleccionada, abierta)
	}
	fila.Tapped(&fyne.PointEvent{Position: fyne.NewPos(200, AltoFilaMovil/2)})
	if abierta != fila.Conv.HiloID {
		t.Fatalf("tocar el texto de la fila debe abrir la conversación: abierta=%q", abierta)
	}

	// Al ensanchar a escritorio vuelve el diseño de escritorio y el «+» clásico.
	w.Resize(fyne.NewSize(1280, 800))
	if p.Bandeja.ModoMovil {
		t.Fatal("a 1280×800 ModoMovil debe desactivarse")
	}
	if p.pildoraNoLeidos.Visible() {
		t.Fatal("a 1280×800 el muelle inferior móvil debe ocultarse")
	}
}

func TestMovilModernizedSelectorDeAppsEnConjunto(t *testing.T) {
	tr := traductor(t)
	p := NuevaPantalla(tr, "es")
	p.Bandeja.Titulo = "Bandeja de entrada"
	p.Bandeja.Estado = Listo

	barra, parar := ui.BarraSuiteDePrueba(tr, iconos.Mail)
	t.Cleanup(parar)
	pulsado := 0
	barra.AlPulsarMarcaEnBarra("Secciones", func() { pulsado++ })

	w := test.NewTempWindow(t, barra.Montar(p.Objeto()))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))
	p.Refrescar()

	disp := barra.DisparadorMarca()
	if disp == nil || !disp.Visible() {
		t.Fatal("en un conjunto el selector circular con el icono de la app debe estar visible en móvil")
	}
	tap, ok := disp.(fyne.Tappable)
	if !ok {
		t.Fatalf("DisparadorMarca() = %T no es Tappable", disp)
	}
	test.Tap(tap)
	if pulsado != 1 {
		t.Fatalf("pulsar el selector circular llamó %d veces; quiero 1", pulsado)
	}
	if p.Movil.ReservaDer < 100 {
		t.Fatalf("BarraMovil.ReservaDer = %v; con selector + cuenta debe reservar al menos 100 px", p.Movil.ReservaDer)
	}
}
