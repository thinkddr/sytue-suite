// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLaFilaDelCanalLlegaA44ConElDedo: la fila, su «…» —fijo con el dedo— y «Ir a un
// canal…» con su filtro, que en la web llevan el `pointer-coarse` a 44. El «…» no se sale
// de la fila ni pisa el botón que abre el canal.
//
// ROJO DEDUCIDO con la fila de 40 y el «…» de 24.
func TestLaFilaDelCanalLlegaA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	if got := MedidaFilaCanal().Height; got != ui.SueloTactilBarra {
		t.Errorf("la fila mide %v de alto", got)
	}
	if got := MedidaIrACanal().Height; got != ui.SueloTactilBarra {
		t.Errorf("«Ir a un canal…» mide %v de alto", got)
	}
	l := &Lateral{T: traductor(t), Locale: "es", AlMenuCanal: func(Canal, fyne.CanvasObject) {}}
	f := l.fila(Canal{ID: "e", Nombre: "equipo"}, tema.Claro).(*FilaCanal)
	test.WidgetRenderer(f)
	f.Resize(fyne.NewSize(anchoUtilCarril, MedidaFilaCanal().Height))
	if f.menu.Hidden {
		t.Fatal("con el dedo el «…» tiene que estar a la vista")
	}
	if got := f.menu.Size(); got != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("el «…» mide %v", got)
	}
	if y := f.menu.Position().Y; y < 0 || y+f.menu.Size().Height > f.Size().Height {
		t.Errorf("el «…» va de %v a %v en una fila de %v", y, y+f.menu.Size().Height, f.Size().Height)
	}
	if fin := f.AnchoBotonFila(anchoUtilCarril); fin > f.menu.Position().X {
		t.Errorf("el botón de la fila acaba en %v y el «…» empieza en %v", fin, f.menu.Position().X)
	}
}

// TestDescartarUnBorradorLlegaA44SinSalirseDeLaFila: el IconButton de DraftsPanel.tsx, que
// con el dedo se come ancho del texto y no el margen de la fila.
//
// ROJO DEDUCIDO con `LadoDescartar` a pelo en el Layout.
func TestDescartarUnBorradorLlegaA44SinSalirseDeLaFila(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	f := NuevaFilaBorrador(traductor(t), Borrador{Canal: "c1", Texto: "a medias"}, "equipo", nil, nil)
	const ancho = 308
	test.WidgetRenderer(f)
	m := MedidaFilaBorrador(f, ancho)
	f.Resize(fyne.NewSize(ancho, m.Height))
	p, s := f.descarta.Position(), f.descarta.Size()
	if s != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("«Descartar» mide %v", s)
	}
	if p.X+s.Width != ancho-CanalonBorrador || p.Y+s.Height > m.Height {
		t.Errorf("«Descartar» va en %v con %v y la fila mide %v×%v", p, s, float32(ancho), m.Height)
	}
}

// seSale recorre lo pintado y devuelve los textos y botones que acaban más allá de `ancho`.
func seSale(o fyne.CanvasObject, x, ancho float32) []string {
	if !o.Visible() {
		return nil
	}
	x += o.Position().X
	var fuera []string
	mira := func(texto string, w float32) {
		if x < -0.5 || x+w > ancho+0.5 {
			fuera = append(fuera, fmt.Sprintf("«%s» de %v a %v", texto, x, x+w))
		}
	}
	var hijos []fyne.CanvasObject
	switch w := o.(type) {
	case *ui.Rotulo:
		mira(w.Texto, w.MinSize().Width)
	case *ui.Boton:
		mira(w.Texto, w.MinSize().Width)
	case *ui.Parrafo:
		mira(w.Texto, w.Size().Width)
	case *fyne.Container:
		hijos = w.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(w).Objects()
	}
	for _, h := range hijos {
		fuera = append(fuera, seSale(h, x, ancho)...)
	}
	return fuera
}

// traductorDe es el de un idioma concreto: el alemán es el que aprieta.
func traductorDe(t *testing.T, l i18n.Locale) *i18n.Translator {
	t.Helper()
	tr, err := Traductor(l)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// TestLasPiezasDeRoomsLleganA44ConElDedo: lo que se pulsa y no es un botón del kit.
//
// ROJO DEDUCIDO con las medidas del ratón: 24 las reacciones y tu estado, 30 las filas del
// emergente y 32 «Seguir», las caras de la llamada y las fichas.
func TestLasPiezasDeRoomsLleganA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	for que, alto := range map[string]float32{
		"la reacción":              MedidaReaccion(Reaccion{Emoji: "👍", Veces: 2}).Height,
		"el «+» de reaccionar":     MedidaMasReaccion().Height,
		"«Seguir»":                 MedidaBotonBanda("Seguir").Height,
		"el botón de solo texto":   MedidaBotonBandaTexto("Reintentar").Height,
		"la fila del emergente":    MedidaFilaEmergente("Mañana a las 9:00").Height,
		"la sugerencia":            AltoFilaSugerencia(),
		"las caras de la llamada":  MedidaPilaCaras([]string{"Ana"}, "").Height,
		"«Ir a los recientes»":     altoBotonRecientes(),
		"la ficha que se quita":    NuevoChipQuitable("Ana", "Quitar a Ana", nil, func() {}).MinSize().Height,
		"la opción de la encuesta": NuevaOpcionEncuesta("Viernes", "", false, 0, false, func() {}).MinSize().Height,
	} {
		if alto < ui.SueloTactilBarra {
			t.Errorf("%s mide %v de alto", que, alto)
		}
	}
	if got := MedidaMasReaccion().Width; got < ui.SueloTactilBarra {
		t.Errorf("el «+» de reaccionar mide %v de ancho", got)
	}
	// Tu estado llega a 44 sin que crezca lo que ocupa.
	e := NuevoEstadoPropio(ui.EnLinea, "En línea", "Tu estado", func() {})
	c := container.New(sitioEstado{}, e)
	c.Resize(c.MinSize())
	if e.Size().Height != ui.SueloTactilBarra || c.MinSize().Height >= ui.SueloTactilBarra {
		t.Errorf("tu estado mide %v en un sitio de %v", e.Size(), c.MinSize())
	}
}

// TestLasReaccionesPartenEnRenglonesSinPisarse: en un teléfono de 360, ocho reacciones y su
// «+» ocupan los renglones que hagan falta, cada uno de 44.
//
// ROJO DEDUCIDO con la tira en una sola línea, que se salía de la fila por la derecha.
func TestLasReaccionesPartenEnRenglonesSinPisarse(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	m := Mensaje{ID: "m", Autor: Autor{Nombre: "Ana"}, Cuerpo: "hola"}
	for _, e := range []string{"👍", "❤️", "😄", "🎉", "👀", "🙏", "🔥", "✅"} {
		m.Reacciones = append(m.Reacciones, Reaccion{Emoji: e, Veces: 12})
	}
	f := NuevaFilaMensaje(traductor(t), "es", m, false, nil)
	f.AlEmojis = func(Mensaje, fyne.CanvasObject) {}
	cabe := f.cabe(360)
	ms := f.medidasTira(cabe)
	sitios, alto := repartirTira(ms, cabe)
	if len(ms) != 9 || alto < 2*ui.SueloTactilBarra {
		t.Fatalf("%d piezas en %v de alto", len(ms), alto)
	}
	for i, p := range sitios {
		if p.X+ms[i].Width > cabe {
			t.Errorf("la pieza %d acaba en %v y caben %v", i, p.X+ms[i].Width, cabe)
		}
		if i > 0 && p.Y > sitios[i-1].Y && p.Y < sitios[i-1].Y+ms[i-1].Height {
			t.Errorf("la pieza %d pisa el renglón de arriba", i)
		}
	}
}

// TestElAvatarCabeEnUnMensajeSinTexto: la raíz de un hilo que ya no se puede leer.
//
// ROJO DEDUCIDO contando solo el nombre: el filete de debajo cortaba la cara.
func TestElAvatarCabeEnUnMensajeSinTexto(t *testing.T) {
	test.NewTempApp(t)
	f := NuevaFilaMensaje(traductor(t), "es", Mensaje{ID: "m"}, false, nil)
	f.EnHilo = true
	arriba, abajo, _ := f.aires()
	if got, cara := MedidaFilaMensaje(f, 360).Height-arriba-abajo, AireAvatar+ui.MedidaAvatar(ui.AvatarSM).Height; got < cara {
		t.Errorf("dentro de la fila quedan %v y la cara pide %v", got, cara)
	}
}

// TestLosEmojiVanConSuCara: las reacciones rápidas de un mensaje y las de la llamada. La
// cara del texto no los trae y un teléfono no busca otra.
//
// ROJO DEDUCIDO con `ui.Texto`: en el teléfono salía medio pulgar, en negro.
func TestLosEmojiVanConSuCara(t *testing.T) {
	test.NewTempApp(t)
	b := nuevoBotonEmoji("👍", "Reaccionar con 👍", nil)
	test.WidgetRenderer(b)
	if b.texto.FontSource != tema.Emoji() {
		t.Error("la reacción rápida va con la cara del texto")
	}
	if tx, ok := emojiSuelto("🎉", tema.Texto2XL, tema.Claro).(*fyne.Container).Objects[0].(*canvas.Text); !ok || tx.FontSource != tema.Emoji() {
		t.Error("la reacción de la llamada va con la cara del texto")
	}
}

// TestLasCeldasDeEmojiMiden44EnUnTelefonoDe360: siete columnas pegadas en los 309 útiles
// de la hoja.
//
// ROJO DEDUCIDO con las ocho del ratón, que se quedaban en 37.
func TestLasCeldasDeEmojiMiden44EnUnTelefonoDe360(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	celdas := make([]fyne.CanvasObject, 0, 2*ColumnasEmojiDedo)
	for range 2 * ColumnasEmojiDedo {
		celdas = append(celdas, canvas.NewRectangle(nil))
	}
	const ancho = 309
	c := container.New(rejillaEmoji{}, celdas...)
	c.Resize(fyne.NewSize(ancho, c.MinSize().Height))
	for i, o := range celdas {
		if s := o.Size(); s.Width < ui.SueloTactilBarra || s.Height < ui.SueloTactilBarra || o.Position().X+s.Width > ancho+0.5 {
			t.Fatalf("la celda %d mide %v en %v", i, s, o.Position())
		}
	}
}

// TestNadaSeSaleEnUnTelefonoDe360: las pantallas con frases largas, en español y en alemán.
//
// ROJO DEDUCIDO con los textos en `ui.NuevoRotulo`, que es de una línea —el subtítulo de la
// antesala medía 500—, y con los botones del panel de participantes en `ui.Fila`.
func TestNadaSeSaleEnUnTelefonoDe360(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	for _, l := range []i18n.Locale{"es", "de"} {
		tr := traductorDe(t, l)
		revisa := func(que string, o fyne.CanvasObject, tam fyne.Size) {
			t.Helper()
			if w, ok := o.(fyne.Widget); ok {
				test.WidgetRenderer(w)
			}
			o.Resize(tam)
			if fuera := seSale(o, 0, tam.Width); len(fuera) > 0 {
				t.Errorf("%s (%s): %v", que, l, fuera)
			}
		}

		a := NuevaAntesala(tr, "Revisión trimestral de resultados con todo el equipo")
		a.Aviso, a.RotuloAccion = tr.T("dm.externalClosed", nil), tr.T("action.retry", nil)
		revisa("la antesala", a, fyne.NewSize(360, 480))
		if a.desliza.Content.Size().Height <= a.desliza.Size().Height {
			t.Errorf("la antesala (%s) no desplaza en 480 de alto", l)
		}

		c := NuevoCompartir(tr, l, "drive")
		c.Estado, c.Texto = Listo, "Acta.pdf"
		for i := range 30 {
			c.Canales = append(c.Canales, Canal{ID: fmt.Sprint(i), Nombre: "equipo"})
		}
		revisa("compartir", c, fyne.NewSize(360, 640))
		if c.desliza.Content.Size().Height <= c.desliza.Size().Height {
			t.Errorf("compartir (%s) no desplaza con 30 canales", l)
		}

		d := NuevoNuevoDirecto(tr, nil)
		d.Fallo, d.FalloFuera = true, true
		revisa("«Nuevo mensaje» con su error", d, fyne.NewSize(312, d.AltoPara(312)))

		h := NuevoAvisoHilo(tr.T("thread.loadFailed", nil), tr.T("action.retry", nil), func() {})
		revisa("el aviso del hilo", h, fyne.NewSize(360, h.AltoPara(360)))
		if r := h.reintentar; r.Size().Height < ui.SueloTactilBarra || r.Position().X+r.Size().Width > 360 {
			t.Errorf("«Reintentar» (%s) va en %v con %v", l, r.Position(), r.Size())
		}

		v := NuevaVistaLlamada(tr, "Revisión", &enCursoFalsa{ps: []llamada.Participante{{Identidad: "ana", Nombre: "Ana Ruiz"}}}, false)
		v.Modera, v.SalaDeEspera = true, true
		v.Cola = []api.RoomsKnock{{Identity: "beto", Name: "Beto Fernández de la Vega"}}
		revisa("el panel de participantes", v.panelParticipantes(tema.Claro),
			fyne.NewSize(AnchoPanelLlamada-tema.Borde-2*tema.Espacio(3), 400))
	}
}

// TestLaOpcionLargaDeUnaEncuestaSeLeeEntera: `break-words`, y la tarjeta crece con ella.
//
// ROJO DEDUCIDO con la opción en una línea acabada en «…».
func TestLaOpcionLargaDeUnaEncuestaSeLeeEntera(t *testing.T) {
	test.NewTempApp(t)
	alto := func(opcion string) float32 {
		return MedidaTarjeta(&VistaTarjeta{T: traductor(t), Locale: "es", Tarjeta: &Tarjeta{Tipo: "poll", Opciones: []string{opcion}}}, 280).Height
	}
	larga := strings.Repeat("el viernes por la tarde ", 4)
	if corta, got := alto("viernes"), alto(larga); got < corta+tema.TextoBase.Linea {
		t.Errorf("la tarjeta mide %v con la opción corta y %v con la larga", corta, got)
	}
}
