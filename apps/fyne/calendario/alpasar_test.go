// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LO QUE SALE AL DEJAR EL RATÓN ENCIMA (`title=` de la web, `alpasar.go`). Vistos en ROJO
// sin las pistas: no había ninguna en toda la app.

const tituloLargo = "Revisión trimestral de objetivos con el equipo de Barcelona y el de Lisboa"

func eventoDe(id, titulo string, desde, hasta time.Time, dia bool) Ocurrencia {
	return Ocurrencia{
		Instance: api.Instance{Start: desde, End: hasta, Event: api.Event{ID: id, Summary: titulo, AllDay: dia}},
		Color:    color.NRGBA{R: 0x1a, G: 0x6f, B: 0xbb, A: 0xff},
	}
}

// pistaDe es la pista que lleva dentro una pieza, o nil si aún no la ha necesitado.
func pistaDe(o fyne.Widget) *ui.Pista {
	for _, h := range test.WidgetRenderer(o).Objects() {
		if p, es := h.(*ui.Pista); es {
			return p
		}
	}
	return nil
}

// sinPista es la pieza que lleva dentro una pista suelta; lo demás se queda igual.
func sinPista(o fyne.CanvasObject) fyne.CanvasObject {
	if p, es := o.(*ui.Pista); es {
		return p.Hijo
	}
	return o
}

func TestElTituloCortadoSeLeeAlPasarElRaton(t *testing.T) {
	test.NewTempApp(t)
	el := func(dia, hora int) time.Time { return time.Date(2026, 9, dia, hora, 0, 0, 0, time.UTC) }
	m, _, _ := mesArrastrable(t,
		eventoDe("largo", tituloLargo, el(22, 8), el(22, 9), false),
		eventoDe("corto", "Pan", el(23, 8), el(23, 9), false),
		// Cruza del domingo 20 al lunes 21: el segundo tramo no lleva texto.
		eventoDe("viaje", "Viaje", el(19, 0), el(22, 0), true),
	)
	largo := pildoraArrastrableDe(t, m, "largo")
	largo.MouseIn(nil)
	p := pistaDe(largo)
	if p == nil || p.Rotulo != tituloLargo {
		t.Fatalf("la píldora cortada no enseña su título entero al pasar: %+v", p)
	}
	if p.Size().Height != 0 {
		t.Errorf("la pista mide %v y se queda con el puntero de la píldora", p.Size())
	}
	p.Abrir() // sin esperar los 300 ms
	arrastrarEnMes(largo, centroCelda(m, 22), centroCelda(m, 23))
	if p.Abierta() {
		t.Error("al arrastrar, la pista se queda donde estaba el evento")
	}
	largo.DragEnd()

	corto := pildoraArrastrableDe(t, m, "corto")
	corto.MouseIn(nil)
	if pistaDe(corto) != nil {
		t.Error("un título que ya se lee entero no se repite al pasar")
	}

	var tramos []*barraArrastrable
	recorrer(m, func(o fyne.CanvasObject) {
		if b, es := o.(*barraArrastrable); es {
			tramos = append(tramos, b)
		}
	})
	if len(tramos) != 2 {
		t.Fatalf("el viaje cruza una semana y tiene %d tramos", len(tramos))
	}
	for _, b := range tramos {
		b.MouseIn(nil)
		p := pistaDe(b)
		if b.t.SigueIzq != (p != nil) {
			t.Errorf("tramo que viene de antes=%v y pista=%v: solo el que no lleva texto la necesita", b.t.SigueIzq, p != nil)
			continue
		}
		if p == nil {
			continue
		}
		if p.Rotulo != "Viaje" {
			t.Errorf("la pista del tramo dice %q", p.Rotulo)
		}
		p.Abrir()
		b.Tapped(nil)
		if p.Abierta() {
			t.Error("al abrir la vista rápida, la pista se queda encima")
		}
	}
}

func TestElBloqueCortadoSeLeeAlPasarElRaton(t *testing.T) {
	p := pantallaDeMuestra(t)
	ini := time.Date(2026, 9, 22, 8, 0, 0, 0, time.UTC)
	o := eventoDe("largo", tituloLargo, ini, ini.Add(time.Hour), false)
	b := nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: o, Desde: 480, Hasta: 540}, 1, "(sin título)")
	w := test.NewWindow(b)
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(140, 60))
	b.MouseIn(nil)
	x := pistaDe(b)
	if x == nil || x.Rotulo != tituloLargo {
		t.Fatalf("el bloque cortado no enseña su título entero al pasar: %+v", x)
	}
	x.Abrir()
	b.Tapped(nil)
	if x.Abierta() {
		t.Error("al abrir la vista rápida, la pista se queda encima")
	}
}

// Los botones de la cabecera dicen su tecla, y el nombre accesible sigue sin ella.
func TestLosBotonesDeLaCabeceraDicenSuTecla(t *testing.T) {
	a, _ := appConVentana(t, &escrituras{})
	c := a.P.cabecera()
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(ventana, 60))
	quiero := map[string]string{
		a.P.t("header.today", nil): "(T)",
		a.P.t("nav.prev", nil):     "(P)",
		a.P.t("nav.next", nil):     "(N)",
	}
	vistos := 0
	recorrer(c, func(o fyne.CanvasObject) {
		if p, es := o.(*ui.Pista); es {
			if b, es := p.Hijo.(*ui.BotonIcono); es && b.Rotulo == a.P.t("search.events", nil) {
				vistos++
				if p.Rotulo != b.Rotulo+" (/)" {
					t.Errorf("la pista de buscar dice %q", p.Rotulo)
				}
			}
		}
		s, es := o.(*segmentoNavegacion)
		if !es {
			return
		}
		vistos++
		s.MouseIn(nil)
		tecla := quiero[s.AccessibilityLabel()]
		if p := pistaDe(s); tecla == "" || p == nil || p.Rotulo != s.rotulo+" "+tecla {
			t.Errorf("«%s» enseña %+v y va con su tecla %s", s.rotulo, p, tecla)
		}
	})
	if vistos != 4 {
		t.Errorf("de los cuatro botones con tecla se han visto %d", vistos)
	}
}

// En «Compartidos conmigo», la fila dice quién lo comparte; un identificador interno no.
func TestLaFilaCompartidaDiceQuienLaComparte(t *testing.T) {
	test.NewTempApp(t)
	p := &Pantalla{T: traductor(t)}
	for quien, quiero := range map[string]string{
		"ada@sytue.eu": p.t("nav.sharedBy", map[string]any{"name": "ada@sytue.eu"}),
		"3f0c-9a":      "",
		"":             "",
	} {
		f := p.filaDe(api.Calendar{ID: "suyo", DisplayName: "Equipo", Permission: "reader", SharedBy: quien}, true)
		w := test.NewWindow(f)
		w.Resize(fyne.NewSize(231, 60))
		f.MouseIn(nil)
		got := ""
		if x := pistaDe(f); x != nil {
			got = x.Rotulo
		}
		if got != quiero {
			t.Errorf("compartido por %q: al pasar sale %q y quiero %q", quien, got, quiero)
		}
		w.Close()
	}
}

// El enlace de la reunión suele ir al final de la descripción: con uno dentro, la vista
// rápida da ocho líneas en vez de tres. VISTO EN ROJO con tres siempre.
func TestLaVistaRapidaEnsenaElEnlaceDelFinal(t *testing.T) {
	a, _ := appConVentana(t, &escrituras{})
	a.P.AlAbrirEnlace = func(string) {}
	for _, c := range []struct {
		texto  string
		lineas int
	}{
		{"Uno\nDos\nTres\nCuatro\nCinco", 3},
		{"Uno\nDos\nTres\nCuatro\nhttps://rooms.sytue.eu/abc", 8},
	} {
		o := ocurrenciaDe(t, a, "e1")
		o.Event.Description = c.texto
		caja := container.NewWithoutLayout()
		caja.Objects = a.P.detalleVistaRapida(o, 260, nil)
		p := buscarParrafo(caja, c.texto)
		if p == nil {
			t.Fatalf("la descripción no está en %q", textosDe(caja))
		}
		if p.Lineas != c.lineas {
			t.Errorf("%q va en %d líneas y quiero %d", strings.ReplaceAll(c.texto, "\n", " / "), p.Lineas, c.lineas)
		}
	}
}

// Cada respuesta de la bandeja dice qué pasa con tu agenda.
func TestLasRespuestasDicenQuePasaConTuAgenda(t *testing.T) {
	a, w := appConVentana(t, &escrituras{})
	a.abrirInvitaciones()
	pistas := map[string]string{}
	enCapas(w.Canvas(), func(o fyne.CanvasObject) {
		if p, es := o.(*ui.Pista); es {
			if b, es := p.Hijo.(*ui.Boton); es {
				pistas[b.Texto] = p.Rotulo
			}
		}
	})
	for _, r := range respuestas {
		if got, quiero := pistas[a.P.t(r.clave, nil)], a.P.t(r.pista, nil); got != quiero {
			t.Errorf("«%s» dice %q al pasar y quiero %q", a.P.t(r.clave, nil), got, quiero)
		}
	}
}

// En una ventana baja, la vista rápida no se sale: se queda dentro con sus 8 px y lo que
// no cabe se desplaza. VISTO EN ROJO: medía lo que pedía y «Editar» y «Eliminar» quedaban
// por debajo del borde.
func TestLaVistaRapidaCabeEnUnaVentanaBaja(t *testing.T) {
	a, w := appConVentana(t, &escrituras{})
	a.P.AlAbrirEnlace = func(string) {}
	const alto = 260
	w.Resize(fyne.NewSize(ventana, alto))
	o := reunion(t, a)
	o.Event.Description = "Uno\nDos\nTres\nCuatro\nCinco\nSeis\nhttps://rooms.sytue.eu/abc"
	ancla := container.NewWithoutLayout()
	ancla.Move(fyne.NewPos(700, 60))
	ancla.Resize(fyne.NewSize(140, 18))
	a.raiz.Add(container.NewWithoutLayout(ancla))
	a.abrirVistaRapida(o, ancla)
	w.Canvas().Capture()
	pos, tam := fyne.CurrentApp().Driver().AbsolutePositionForObject(a.vista), a.vista.Size()
	if pos.Y < MargenVistaRapida || pos.Y+tam.Height > alto-MargenVistaRapida {
		t.Fatalf("la vista rápida va de %v a %v en una ventana de %d", pos.Y, pos.Y+tam.Height, alto)
	}
	s, _ := buscarObjeto(a.vista, func(x fyne.CanvasObject) bool { _, es := x.(*container.Scroll); return es }).(*container.Scroll)
	if s == nil || s.Content.MinSize().Height <= s.Size().Height {
		t.Fatal("lo que no cabe no se puede desplazar")
	}
}

// «15 min» a secas no dice de qué son: el conmutador del imantado lo explica al pasar, y
// con el valor que tiene después de pulsarlo.
func TestElImantadoExplicaSusMinutos(t *testing.T) {
	test.NewTempApp(t)
	p := pantallaDeMuestra(t)
	b := nuevoBotonIman(p)
	w := test.NewWindow(container.NewCenter(b))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(400, 200))
	for _, minutos := range []int{PasoIman, PasoIman30} {
		b.MouseIn(nil)
		pista := pistaDe(b)
		if quiero := p.t("grid.snapTitle", i18n.Vars{"count": minutos}); pista == nil || pista.Rotulo != quiero {
			t.Fatalf("con %d minutos, al pasar enseña %+v y quiero %q", minutos, pista, quiero)
		}
		pista.Abrir()
		b.Tapped(nil)
		if pista.Abierta() {
			t.Error("al pulsar, la pista se queda con los minutos de antes")
		}
		b.MouseOut()
	}
}
