// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): lo que ya pasó, en tenue, y lo que he rechazado, tachado,
// en todas las vistas, como en la web (`components/apagados.test.tsx`). Antes, a las seis
// de la tarde, la reunión de las nueve de la mañana se pintaba igual que la de las siete,
// y un evento rechazado (con «Mostrar los eventos que he rechazado») igual que uno
// aceptado.

// TestCuandoTerminaUnEvento: el fin exclusivo del día completo, el evento sin fin y el
// que llega con el fin antes del inicio, como `lib/apagados.test.ts`.
func TestCuandoTerminaUnEvento(t *testing.T) {
	h := func(d, hh int) time.Time { return time.Date(2026, 12, d, hh, 0, 0, 0, time.UTC) }
	reunion := conHoras("reunion", h(5, 9), h(5, 10))
	if yaTermino(reunion, h(5, 9).Add(59*time.Minute), time.UTC) || !yaTermino(reunion, h(5, 10), time.UTC) {
		t.Error("un evento con hora no termina en su fin")
	}
	diaCompleto := func(e *api.Event) { e.AllDay = true }
	congreso := conHoras("congreso", h(8, 0), h(11, 0), diaCompleto) // del 8 al 10
	if yaTermino(congreso, h(10, 18), time.UTC) || !yaTermino(congreso, h(11, 0), time.UTC) {
		t.Error("el último día de un día completo no sigue vivo hasta medianoche")
	}
	if got := finDe(conHoras("suelto", h(5, 0), time.Time{}, diaCompleto), time.UTC); !got.Equal(h(6, 0)) {
		t.Errorf("un día completo sin fin acaba %v", got)
	}
	if got := finDe(conHoras("sinfin", h(5, 9), time.Time{}), time.UTC); !got.Equal(h(5, 9)) {
		t.Errorf("uno con hora y sin fin acaba %v", got)
	}
}

// TestConPasadasSoloCambiaLaListaSiAlgoTermina: la rejilla del mes reconoce su lista por
// el primero y cuántos, así que mientras nada termine la lista tiene que ser LA MISMA (si
// no, cada repintado rehacía el mes), y cuando algo termina, una nueva sin tocar la vieja.
func TestConPasadasSoloCambiaLaListaSiAlgoTermina(t *testing.T) {
	h := func(hh int) time.Time { return time.Date(2026, 12, 5, hh, 0, 0, 0, time.UTC) }
	eventos := []Ocurrencia{conHoras("a", h(9), h(10)), conHoras("b", h(11), h(12))}
	marcadas := conPasadas(eventos, h(10), time.UTC)
	if &marcadas[0] == &eventos[0] || eventos[0].Pasada {
		t.Fatal("marcar tocó la lista de antes")
	}
	if !marcadas[0].Pasada || marcadas[1].Pasada {
		t.Fatalf("a las 10: %v / %v", marcadas[0].Pasada, marcadas[1].Pasada)
	}
	if otra := conPasadas(marcadas, h(10).Add(30*time.Minute), time.UTC); &otra[0] != &marcadas[0] {
		t.Error("sin nada que termine se rehízo la lista")
	}
	if !cambianPasadas(marcadas, h(12), time.UTC) {
		t.Error("a las 12 termina la segunda y el reloj no lo ve")
	}
}

// TestLaAppMarcaLoPasadoYLoRechazado: la fusión de la App pone las dos marcas. Lo
// rechazado solo llega a la vista con el ajuste encendido, y solo si es MI respuesta.
func TestLaAppMarcaLoPasadoYLoRechazado(t *testing.T) {
	h := func(hh int) time.Time { return time.Date(2026, 12, 5, hh, 0, 0, 0, time.UTC) }
	rechazo := func(e *api.Event) {
		e.Attendees = []api.Attendee{{Email: "mailto:ana@sytue.eu", PartStat: "DECLINED"}}
	}
	p := &Pantalla{
		T: traductor(t), Cursor: h(12), Zona: time.UTC,
		Calendarios: []api.Calendar{{ID: "c", Color: "#1a6fbb"}},
		Ahora:       func() time.Time { return h(10) },
	}
	a := &App{P: p, Correo: "Ana@sytue.eu", porCal: map[string][]api.Instance{"c": {
		conHoras("hecho", h(8), h(9)).Instance,
		conHoras("comite", h(11), h(12), rechazo).Instance,
	}}}
	ev := a.eventosFundidos()
	if len(ev) != 2 {
		t.Fatalf("con el ajuste por defecto hay %d eventos", len(ev))
	}
	if !ev[0].Pasada || ev[1].Pasada {
		t.Errorf("a las 10: «hecho» pasada=%v, «comite» pasada=%v", ev[0].Pasada, ev[1].Pasada)
	}
	if ev[0].Rechazada || !ev[1].Rechazada {
		t.Errorf("rechazada: «hecho»=%v, «comite»=%v", ev[0].Rechazada, ev[1].Rechazada)
	}
	if otra := a.eventosFundidos(); &otra[0] != &ev[0] {
		t.Error("sin cambios, la App rehízo la lista (el mes se reconstruiría en cada repintado)")
	}
}

// tintas lee lo que pinta un widget de la rejilla: el color de cada texto y si va
// tachado, y los rellenos de sus rectángulos.
func tintas(w fyne.Widget) (textos map[string]*canvas.Text, rects []*canvas.Rectangle) {
	textos = map[string]*canvas.Text{}
	for _, o := range test.WidgetRenderer(w).Objects() {
		switch x := o.(type) {
		case *canvas.Text:
			textos[x.Text] = x
		case *canvas.Rectangle:
			rects = append(rects, x)
		}
	}
	return textos, rects
}

func tieneRelleno(rects []*canvas.Rectangle, c color.NRGBA) bool {
	for _, r := range rects {
		if f, ok := r.FillColor.(color.NRGBA); ok && mismoColor(f, c) {
			return true
		}
	}
	return false
}

// TestCadaPiezaPintaLasMarcas: la píldora y la barra del mes, el bloque de la semana y la
// fila de la agenda leen las dos marcas, y el lector de pantalla oye «No asistirá».
func TestCadaPiezaPintaLasMarcas(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(tema.Sytue{})
	v := tema.Claro
	p := pantallaDeMuestra(t)
	base := p.Eventos[0]
	pasada, rechazada := base, base
	pasada.Pasada = true
	rechazada.Rechazada = true
	muted, texto := tema.Color("text-muted", v), tema.Color("text", v)

	m := NuevoMes(p.locale(), p.Cursor)
	m.Rechazado = p.t("guests.status.declined", nil)
	t.Run("píldora", func(t *testing.T) {
		tx, rects := tintas(nuevaPildora(m, pasada, v))
		if got := tx[base.Event.Summary].Color; got != muted {
			t.Errorf("el título de lo pasado sale %v y no `text-muted`", got)
		}
		fondoPasada, _ := pinturaPildora(pasada, false, v)
		if !tieneRelleno(rects, mezclar(fondoPasada, base.Color, 0.5)) {
			t.Error("el punto de lo pasado no va a media tinta sobre el fondo de la píldora")
		}
		pi := nuevaPildora(m, rechazada, v)
		tx, _ = tintas(pi)
		if !tx[base.Event.Summary].TextStyle.Strikethrough || tx[base.Event.Summary].Color != texto {
			t.Error("lo rechazado no va tachado (o se apagó sin haber pasado)")
		}
		if got := pi.AccessibilityLabel(); !strings.HasSuffix(got, " · No asistirá") {
			t.Errorf("el lector de pantalla oye %q", got)
		}
	})
	t.Run("barra", func(t *testing.T) {
		b := nuevaBarraEvento(Tramo[Ocurrencia]{Item: pasada, Ancho: 1}, "Congreso", "Congreso", nil)
		tx, rects := tintas(b)
		if !tieneRelleno(rects, mezclar(tema.Color("surface", v), base.Color, 0.4)) {
			t.Error("la barra de lo pasado no mezcla su color con la superficie")
		}
		if got := tx["Congreso"].Color; got != texto {
			t.Errorf("el rótulo sobre la mezcla sale %v y no `text`", got)
		}
		tx, _ = tintas(nuevaBarraEvento(Tramo[Ocurrencia]{Item: rechazada, Ancho: 1}, "Viaje", "Viaje", nil))
		if !tx["Viaje"].TextStyle.Strikethrough {
			t.Error("la barra de lo rechazado no va tachada")
		}
		if got := m.nombreBarra(Tramo[Ocurrencia]{Item: rechazada}); got != base.Event.Summary+" · No asistirá" {
			t.Errorf("el nombre de la barra rechazada es %q", got)
		}
	})
	t.Run("bloque", func(t *testing.T) {
		tx, rects := tintas(nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: pasada, Desde: 600, Hasta: 660}, 0, "(sin título)"))
		if got := tx[base.Event.Summary].Color; got != muted {
			t.Errorf("el título del bloque pasado sale %v", got)
		}
		fondoBloque, _ := pinturaBloque(pasada, false, v)
		if !tieneRelleno(rects, mezclar(fondoBloque, base.Color, 0.5)) {
			t.Error("la franja del bloque pasado no va a media tinta sobre el fondo del bloque")
		}
		b := nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: rechazada, Desde: 600, Hasta: 660}, 0, "(sin título)")
		tx, _ = tintas(b)
		if !tx[base.Event.Summary].TextStyle.Strikethrough || !strings.HasSuffix(b.AccessibilityLabel(), " · No asistirá") {
			t.Error("el bloque rechazado no va tachado o no lo dice")
		}
	})
	t.Run("agenda", func(t *testing.T) {
		tx, rects := tintas(p.nuevaFilaAgenda(pasada))
		if got := tx[base.Event.Summary].Color; got != muted {
			t.Errorf("el título de la fila pasada sale %v", got)
		}
		if !tieneRelleno(rects, mezclar(tema.Color("surface", v), base.Color, 0.5)) {
			t.Error("el punto de la fila pasada no va a media tinta")
		}
		f := p.nuevaFilaAgenda(rechazada)
		tx, _ = tintas(f)
		if !tx[base.Event.Summary].TextStyle.Strikethrough || !strings.HasSuffix(f.AccessibilityLabel(), " · No asistirá") {
			t.Error("la fila rechazada no va tachada o no lo dice")
		}
	})
}

// TestCapturaDeLoPasadoYLoRechazado deja, con SYTUE_CAPTURAS, el mes y la semana con lo
// pasado en tenue y un rechazado tachado, para mirarlos al lado de la web.
func TestCapturaDeLoPasadoYLoRechazado(t *testing.T) {
	p := pantallaDeMuestra(t)
	for i := range p.Eventos[:2] {
		p.Eventos[i].Pasada = true
	}
	p.Eventos[2].Rechazada = true
	img := pintar(t, p)
	guardar(t, img, "apagados-mes")
	p.Vista, p.Cursor = VistaSemana, time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC)
	guardar(t, pintar(t, p), "apagados-semana")
}
