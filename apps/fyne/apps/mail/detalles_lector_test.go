// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// tarjetaConCuerpo es una tarjeta desplegada con ese cuerpo en una ventana de ese ancho.
func tarjetaConCuerpo(t *testing.T, c Cuerpo, conAdjunto bool, ancho float32) (*TarjetaMensaje, *tarjetaRenderer) {
	t.Helper()
	l := NuevoLector(traductor(t), "es")
	l.Cuerpo = func(string) (Cuerpo, bool) { return c, true }
	l.AlVerAdjunto = func(Mensaje, AdjuntoVisible) {}
	l.AlGuardarEnDrive = func(Mensaje, AdjuntoVisible) {}
	tj := nuevaTarjetaMensaje(l, MensajeDe(api.MailMessage{ID: "m1", From: "ana@ejemplo.eu", HasAttachment: conAdjunto}), true)
	tj.ancho = ancho
	w := test.NewWindow(tj)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, 900))
	tj.Refresh()
	tj.Resize(fyne.NewSize(ancho, MedidaTarjeta(tj, ancho)))
	return tj, test.WidgetRenderer(tj).(*tarjetaRenderer)
}

// TestLosAdjuntosVanEnDosColumnas: `grid-cols-1 sm:grid-cols-2`. Los de una fila miden lo mismo
// de alto, y ninguno se sale de la tarjeta ni pisa a otro.
//
// VISTO EN ROJO: salían de uno en uno, a todo lo ancho.
func TestLosAdjuntosVanEnDosColumnas(t *testing.T) {
	var c Cuerpo
	c.Texto = "Van tres."
	for i, tipo := range []string{"application/pdf", "application/zip", "application/pdf"} {
		c.Adjuntos = append(c.Adjuntos, eml.Adjunto{
			Nombre: fmt.Sprintf("un-nombre-bastante-largo-%d.pdf", i), Tipo: tipo, Datos: []byte("%PDF-1.4"),
		})
	}
	for _, caso := range []struct {
		ancho    float32
		columnas int
	}{{390, 1}, {639, 1}, {640, 2}, {1100, 2}} {
		tj, r := tarjetaConCuerpo(t, c, true, caso.ancho)
		if len(r.filasAdj) != 3 {
			t.Fatalf("a %v hay %d adjuntos", caso.ancho, len(r.filasAdj))
		}
		caja := func(i int) (fyne.Position, fyne.Size) {
			o := r.filasAdj[i].caja.Objetos()[0]
			return o.Position(), o.Size()
		}
		p0, t0 := caja(0)
		p1, t1 := caja(1)
		p2, t2 := caja(2)
		if caso.columnas == 1 {
			if p1.X != p0.X || p1.Y < p0.Y+t0.Height || p2.Y < p1.Y+t1.Height {
				t.Errorf("a %v no van uno debajo de otro: %v %v %v", caso.ancho, p0, p1, p2)
			}
		} else {
			if p1.Y != p0.Y || p1.X < p0.X+t0.Width || t1 != t0 {
				t.Errorf("a %v los dos primeros no van a la par: %v %v, %v %v", caso.ancho, p0, t0, p1, t1)
			}
			if p2.X != p0.X || p2.Y < p0.Y+t0.Height || t2.Width != t0.Width {
				t.Errorf("a %v el tercero no abre la segunda fila: %v %v", caso.ancho, p2, t2)
			}
		}
		if fin := p2.Y + t2.Height; fin > tj.Size().Height {
			t.Errorf("a %v el último acaba en %v y la tarjeta mide %v", caso.ancho, fin, tj.Size().Height)
		}
		for i, f := range r.filasAdj {
			p, tam := caja(i)
			fuera, dentro := f.caja.Objetos()[0].(*canvas.Rectangle), f.caja.Objetos()[1].(*canvas.Rectangle)
			if fuera.FillColor == dentro.FillColor {
				t.Errorf("a %v el adjunto %d no lleva borde", caso.ancho, i)
			}
			piezas := []fyne.CanvasObject{f.enlace}
			for _, b := range f.acciones {
				piezas = append(piezas, b)
			}
			for _, o := range piezas {
				if q, m := o.Position(), o.Size(); q.X < p.X || q.Y < p.Y || q.X+m.Width > p.X+tam.Width+0.01 || q.Y+m.Height > p.Y+tam.Height+0.01 {
					t.Errorf("a %v, algo del adjunto %d se sale de su caja: %v %v en %v %v", caso.ancho, i, q, m, p, tam)
				}
			}
		}
	}
}

// TestLaFirmaVaAtenuada: lo que sigue a `-- ` va en `text-subtle`, menos sus enlaces. Dos guiones
// en medio del correo no abren nada.
//
// VISTO EN ROJO: salía con la tinta del cuerpo.
func TestLaFirmaVaAtenuada(t *testing.T) {
	texto := "Una línea que no cabe en su renglón y se parte en varios trozos al repartirla.\n\n--\nesto sigue\n-- \nAna Ruiz\nhttps://ejemplo.eu/ana"
	tj, r := tarjetaConCuerpo(t, Cuerpo{Texto: texto}, false, 320)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	type pinta struct {
		token string
		tam   float32
	}
	k := tj.escala()
	quiero := map[string]pinta{
		"esto sigue": {"text", tj.letra().Tam}, "Ana Ruiz": {"text-subtle", 13 * k}, "https://ejemplo.eu/ana": {"primary-text", 13 * k},
	}
	for _, l := range append(slices.Clone(r.parrafo), r.firma...) {
		if p, esta := quiero[l.Text]; esta {
			if l.Color != tema.Color(p.token, v) || l.TextSize != p.tam {
				t.Errorf("%q va a %v y no en %s a %v", l.Text, l.TextSize, p.token, p.tam)
			}
			delete(quiero, l.Text)
		}
	}
	if len(quiero) > 0 {
		t.Errorf("no se han pintado: %v", quiero)
	}
	// Su párrafo va `mt-3` por debajo, y se elige y se copia con el cuerpo.
	cuerpo := tj.elegidos.lineas[len(r.enLineas)-1]
	firma := tj.elegidos.lineas[len(r.enLineas)]
	if d := firma.y - cuerpo.y - tj.letra().Linea; d != aireFirma {
		t.Errorf("la firma empieza a %v del cuerpo", d)
	}
	tj.elector.ElegirTodo()
	if s, _ := tj.elector.Elegido(); s != texto {
		t.Errorf("se copia %q", s)
	}
}

// VISTO EN ROJO: desplegada, el canto de abajo del anillo cruzaba la dirección del remitente.
func TestElAnilloDeLaCabeceraNoCruzaLaDireccion(t *testing.T) {
	tj, r := tarjetaConCuerpo(t, Cuerpo{Texto: "Hola"}, false, 640)
	tj.FocusGained()
	fin := r.sub[0].Position().Y + r.sub[0].MinSize().Height
	for _, o := range r.aro.Objetos()[1:2] {
		if o.Position().Y+o.Size().Height-tema.AnilloFoco < fin {
			t.Errorf("el anillo acaba en %v y la dirección en %v", o.Position().Y+o.Size().Height, fin)
		}
	}
}

// TestElMenuMasVaComoEnLaWeb: el orden de `elementosDelMenu`, y el calendario y la campana en vez
// de un «+» y del reloj del seguimiento.
//
// VISTO EN ROJO: Reenviar iba detrás de las carpetas, y Rooms y la regla, debajo del todo.
func TestElMenuMasVaComoEnLaWeb(t *testing.T) {
	l, _ := lectorEnVentana(t, 390)
	nada := func() {}
	l.AlRecordar = func(time.Time) {}
	l.AlFijar, l.AlSeguir, l.AlCompartirEnRooms, l.AlCrearEvento = nada, nada, func(Mensaje) {}, func(Mensaje) {}
	l.Acciones.CrearRegla = func(Conversacion) {}
	l.Acciones.Silenciar = func(Conversacion, bool) {}
	l.Acciones.Spam = func(Conversacion) {}
	textos := textosDelMenu(l.menuMas(l.elementosDelPulgar()...).Elementos)
	antes := -1
	for _, clave := range []string{
		"reader.forward", "action.label", "reader.moveToFolder", "reader.createEvent", "action.markUnread", "find.action",
		"reader.shareToRooms", "reader.createRule", "action.pin", "followUp.action", "remind.action", "mute.action",
		"reader.copyAddress", "reader.searchFromSender", "action.spam",
	} {
		i := slices.Index(textos, l.T.T(clave, nil))
		if i <= antes {
			t.Errorf("«%s» va en %d y lo anterior en %d:\n%s", l.T.T(clave, nil), i, antes, strings.Join(textos, "\n"))
		}
		antes = i
	}
	if textos[1] != l.T.T("reader.forward", nil) {
		t.Errorf("tras la otra manera de responder va %q", textos[1])
	}
}
