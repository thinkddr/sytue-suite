// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// contrasteWCAG es la relación de contraste de WCAG 2 entre dos colores opacos.
func contrasteWCAG(a, b color.NRGBA) float64 {
	canal := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	lum := func(c color.NRGBA) float64 { return 0.2126*canal(c.R) + 0.7152*canal(c.G) + 0.0722*canal(c.B) }
	l1, l2 := lum(a), lum(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

// sobrePapel pone el cromo «papel» y lo deshace al acabar.
func sobrePapel(t *testing.T) {
	t.Helper()
	tema.ElegirCromo(tema.CromoPapel)
	t.Cleanup(func() { tema.ElegirCromo("") })
}

// TestElLectorPintaSuFondoEnLaHoja: el lector, vacío o con el hilo abierto, va en la zona
// de trabajo (`bg-bg` en MessageReader.tsx), y no en otro de los fondos que la rodean: ni
// el papel (`surface`) —el blanco de la banda del asunto y de cada mensaje, que con el
// lector también blanco dejan de leerse como tarjetas— ni el cromo (`frame-bg`).
//
// VISTO EN ROJO (2026-12-06): con el fondo en `surface` o en `frame-bg` fallan los dos
// casos, vacío y abierto.
func TestElLectorPintaSuFondoEnLaHoja(t *testing.T) {
	sobrePapel(t)
	hoja := tema.Color(ui.FondoHoja, tema.Claro)
	for _, otro := range []string{"surface", "frame-bg"} {
		if hoja == tema.Color(otro, tema.Claro) {
			t.Fatalf("la hoja y `%s` son del mismo color: la prueba no distingue nada", otro)
		}
	}
	for _, abierto := range []bool{false, true} {
		x := NuevoLector(traductor(t), "es")
		x.Ahora = reloj()
		if abierto {
			x.Estado, x.Conversacion = Listo, ejemplo()[0]
		}
		w := test.NewWindow(x)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(900, 600))
		w.Canvas().Capture()
		r := test.WidgetRenderer(x).(*lectorRenderer)
		if got := r.fondo.FillColor; got != hoja {
			t.Errorf("abierto=%v: el fondo del lector es %v y la hoja %v", abierto, got, hoja)
		}
		w.Close()
	}
}

// glifoFantasma comprueba que el glifo de un botón fantasma va en la tinta de su rótulo
// (`text-primary-text`, el `currentColor` del `ghost` de Button.tsx).
func glifoFantasma(t *testing.T, donde string, b *ui.Boton) {
	t.Helper()
	if b.Glifo == nil {
		t.Fatalf("%s: «%s» no lleva glifo", donde, b.Rotulo)
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if got, want := b.Glifo.Tinta(), tema.Color("primary-text", v); got != want {
		t.Errorf("%s: el glifo de «%s» es %v y su rótulo %v", donde, b.Rotulo, got, want)
	}
}

// TestLosGlifosDeLosFantasmasVanEnLaTintaDelRotulo: en la web el glifo de un `ghost` es
// `currentColor`, el del rótulo. En la cabecera del lector, el pie de cada mensaje, la
// tira de triaje de la fila, la barra de selección y el pie del redactor.
//
// VISTO EN ROJO (2026-11-06): los glifos de Mail iban en `text` (casi negro) y el rótulo,
// el galón y los «···» en `primary-text`: «Etiquetar» salía con la etiqueta negra y el
// rótulo y el galón verdes, y la barra mezclaba glifos negros con los «···» verdes. Las
// flechas de «Responder a todos» y «Reenviar» salían negras sobre el relleno de marca.
// Y «Programar envío» abierto no cambiaba de fondo.
func TestLosGlifosDeLosFantasmasVanEnLaTintaDelRotulo(t *testing.T) {
	tr := traductor(t)
	// Cabecera del lector y pie del mensaje: `botonCabecera` sin token es el del rótulo.
	for _, c := range []struct{ clave, d string }{
		{"action.label", EtiquetaD},
		{"action.moveTo", CarpetaD},
		{"action.archive", ArchivarD},
		{"reader.reply", ResponderD},
		{"reader.unsubscribe", BajaD},
	} {
		glifoFantasma(t, "cabecera", botonCabecera(tr.T(c.clave, nil), c.d, ui.Fantasma, "", false, false, iconos.Ninguno, nil))
	}
	// Y el secundario, que es de CONTORNO (`bg-surface text-text`): el glifo, igual que
	// el rótulo, y nunca del color de su relleno.
	//
	// VISTO EN ROJO (2026-11-29): seguía en `on-primary`, de cuando el secundario era el
	// relleno de marca. Sobre `surface` era blanco sobre blanco: «Responder a todos» y
	// «Reenviar» salían sin glifo, y en el teléfono eran dos cajas vacías.
	for _, modo := range []tema.Variante{tema.Claro, tema.Oscuro} {
		for _, c := range []struct{ clave, d string }{{"reader.replyAll", ResponderTodosD}, {"reader.forward", ReenviarD}} {
			tinta := tema.Color(tintaBoton(ui.Secundario), modo)
			if want := tema.Color("text", modo); tinta != want {
				t.Errorf("cabecera: el glifo de «%s» es %v y su rótulo %v", tr.T(c.clave, nil), tinta, want)
			}
			if fondo := tema.Color("surface", modo); contrasteWCAG(tinta, fondo) < 3 {
				t.Errorf("cabecera: el glifo de «%s» (%v) no se ve sobre el relleno del botón (%v): %.2f:1",
					tr.T(c.clave, nil), tinta, fondo, contrasteWCAG(tinta, fondo))
			}
		}
	}
	todos := botonCabecera(tr.T("reader.replyAll", nil), ResponderTodosD, ui.Secundario, "", false, false, iconos.Ninguno, nil)
	if got, want := todos.Glifo.Tinta(), tema.Color("text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())); got != want {
		t.Errorf("cabecera: el glifo montado de «%s» es %v y su rótulo %v", todos.Rotulo, got, want)
	}
	// La estrella de la cabecera, sin destacar, sale de `grupoTriaje` con su token.
	x := NuevoLector(tr, "es")
	x.Estado, x.Conversacion = Listo, ejemplo()[0]
	nada := func(Conversacion) {}
	x.Acciones = &Acciones{Destacar: nada, Archivar: nada, Papelera: nada}
	for _, o := range x.grupoTriaje(false).Objects {
		if bt, ok := o.(*ui.Boton); ok && bt.Glifo != nil {
			glifoFantasma(t, "triaje del lector", bt)
		}
	}
	glifoFantasma(t, "barra de selección", botonLote(tr.T("action.archive", nil), ArchivarD, nil))

	b, _ := bandejaConTriaje(t, nil)
	f := primeraFila(t, b)
	r := test.WidgetRenderer(f).(*filaRenderer)
	for _, bt := range r.triaje {
		if bt.token == "warning-text" {
			continue // la estrella de un destacado va en su ámbar, también en la web
		}
		glifoFantasma(t, "fila", &bt.Boton)
	}

	s := servicioConTodas()
	bz, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	bz.abrirRedactor(Borrador{Asunto: "Hola"})
	// La papelera del pie es la del catálogo: esa la tiñe el botón con la tinta de su rótulo,
	// también apagado (un `Glifo` a mano se quedaba encendido durante el envío).
	if x := bz.redaccion.descartar; x.Glifo != nil || x.Icono != iconos.Papelera || x.Variante != ui.Fantasma || x.Atenuado || x.Destructivo {
		t.Errorf("redactor: «%s» no lleva el glifo en la tinta de un fantasma", x.Rotulo)
	}
	// Formato y programar son `BotonIcono`, que tiñe el glifo con su `Trazo`.
	vistos := 0
	var visitar func(fyne.CanvasObject)
	visitar = func(o fyne.CanvasObject) {
		if bi, ok := o.(*ui.BotonIcono); ok && (bi.Rotulo == tr.T("compose.schedule", nil) || bi.Rotulo == tr.T("compose.formatting", nil)) {
			vistos++
			if bi.Trazo != "primary-text" {
				t.Errorf("redactor: «%s» lleva el glifo en %q y sus vecinos en primary-text", bi.Rotulo, bi.Trazo)
			}
			// Programar abierto es `bg-selected text-text` (ComposeModal.tsx).
			if bi.Rotulo == tr.T("compose.schedule", nil) && bi.FondoPulsado != "selected" {
				t.Errorf("redactor: «%s» abierto no se distingue (FondoPulsado %q)", bi.Rotulo, bi.FondoPulsado)
			}
		}
		for _, h := range hijos(o) {
			visitar(h)
		}
	}
	visitar(w.Canvas().Overlays().Top())
	if vistos != 2 {
		t.Fatalf("en el pie del redactor hay %d de los dos conmutadores (formato y programar)", vistos)
	}
}
