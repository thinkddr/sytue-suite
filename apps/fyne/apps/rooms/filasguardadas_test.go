// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// filasDe son las filas de mensaje que pinta el historial, por ID.
func filasDe(t *testing.T, h *Historial) map[string]*FilaMensaje {
	t.Helper()
	sc, ok := h.cuerpo.(*container.Scroll)
	if !ok {
		t.Fatal("el historial no es un desplazador")
	}
	out := map[string]*FilaMensaje{}
	for _, o := range sc.Content.(*fyne.Container).Objects {
		if f, es := o.(*FilaMensaje); es {
			out[f.Mensaje.ID] = f
		}
	}
	return out
}

// mismaImagen dice dónde difieren dos capturas, o "" si son iguales.
func mismaImagen(a, b image.Image) string {
	if a.Bounds() != b.Bounds() {
		return fmt.Sprintf("medidas %v y %v", a.Bounds(), b.Bounds())
	}
	if na, ok := a.(*image.NRGBA); ok {
		if nb, ok := b.(*image.NRGBA); ok && bytes.Equal(na.Pix, nb.Pix) {
			return ""
		}
	}
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return fmt.Sprintf("el píxel (%d, %d): %v y %v", x, y, a.At(x, y), b.At(x, y))
			}
		}
	}
	return ""
}

// TestLasFilasGuardadasPintanComoNuevas: el historial que reutiliza las filas que no
// cambian pinta, píxel a píxel, lo mismo que uno recién hecho con los mismos mensajes,
// paso a paso: mensajes que llegan, se editan, ganan reacciones o respuestas, se borran
// (y la de detrás deja de ir agrupada o empieza a ir), miniaturas y vistas previas que
// llegan, el reloj que avanza («hace 5 min», «Fuera de plazo»), el mensaje resaltado, el
// tema y el color de la suite. Y de verdad reutiliza: la mayoría de las filas pasan de un
// pintado al siguiente.
// VISTO EN ROJO sin el rótulo de la última respuesta en la clave, sin «Fuera de plazo»,
// sin si va agrupada, con RehacerFilas que no olvida nada, sin la variante del tema y
// sin lo elegido en vigor.
func TestLasFilasGuardadasPintanComoNuevas(t *testing.T) {
	tr := traductor(t)
	base := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	reloj := base.Add(3 * time.Hour)
	ahora := func() time.Time { return reloj }
	antesHilo, antesTarjetas := relojHilo, relojTarjetas
	relojHilo, relojTarjetas = ahora, ahora
	t.Cleanup(func() {
		relojHilo, relojTarjetas = antesHilo, antesTarjetas
		tema.Elegir("")
		tema.ElegirColor("")
	})
	miniaturas := map[string]image.Image{}
	vistas := map[string]bool{}
	foto := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	for i := range foto.Pix {
		foto.Pix[i] = 0x80
	}
	var mensajes []Mensaje
	resaltado := ""
	montar := func() (*Historial, fyne.Window) {
		h := NuevoHistorial(tr, "es")
		h.Estado, h.Ahora = Listo, ahora
		h.Mensajes, h.Resaltado = slices.Clone(mensajes), resaltado
		h.AlReaccionar = func(Mensaje, string) {}
		h.AlAbrirHilo = func(Mensaje) {}
		h.Menu = func(Mensaje) []fyne.CanvasObject { return nil }
		h.AdjuntosDe = func(_ Mensaje, v *VistaAdjuntos) {
			v.Miniatura = func(a Adjunto, poner func(image.Image)) {
				if img := miniaturas[a.ID]; img != nil {
					poner(img)
				}
			}
		}
		h.EnlacesDe = func(m Mensaje) []fyne.CanvasObject {
			var out []fyne.CanvasObject
			for _, e := range EnlacesDe(m.Cuerpo, 2) {
				if vistas[e] {
					out = append(out, NuevaTarjetaEnlace(tr, api.RoomsUnfurl{URL: e, Title: "Vista de " + e}, "", nil, nil))
				}
			}
			return out
		}
		w := test.NewTempWindow(t, h)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(480, 1300))
		// El primer pintado de un historial no es como los siguientes (deja puesto el
		// velo de arriba, que el primer repintado quita): se compara con uno repintado.
		w.Canvas().Capture()
		h.Refresh()
		return h, w
	}
	rng := rand.New(rand.NewPCG(4, 12))
	gente := []Autor{{ID: "ana", Nombre: "Ana Ruiz"}, {ID: "beto", Nombre: "Beto Sanz"}}
	n := 0
	nuevo := func() Mensaje {
		n++
		m := Mensaje{
			ID: fmt.Sprint("m", n), Autor: gente[rng.IntN(len(gente))],
			Creado: base.Add(time.Duration(n) * time.Minute), Cuerpo: fmt.Sprint("mensaje ", n),
		}
		switch rng.IntN(6) {
		case 0:
			m.Reacciones = []Reaccion{{Emoji: "👍", Veces: 1 + rng.IntN(3)}}
		case 1:
			m.Respuestas, m.Participantes = 1+rng.IntN(4), []string{"Ana Ruiz"}
			m.UltimaRespuesta = reloj.Add(-time.Duration(1+rng.IntN(50)) * time.Minute)
		case 2:
			// Vence pronto: el tiempo que pasa la deja fuera de plazo.
			m.Tarjeta = &Tarjeta{Tipo: "task", Asignado: "Ana", Vence: reloj.Add(time.Duration(1+rng.IntN(20)) * time.Minute)}
		case 3:
			m.Adjuntos = []Adjunto{{ID: fmt.Sprint("f", n), Nombre: "foto.png", Tipo: "image/png"}}
		case 4:
			m.Cuerpo = fmt.Sprint("mira https://sytue.eu/", n)
		}
		return m
	}
	for range 5 {
		mensajes = append(mensajes, nuevo())
	}
	a, wa := montar()
	reutilizadas, total := 0, 0
	for paso := range 45 {
		var que string
		switch eleccion := rng.IntN(11); {
		case eleccion == 0 || len(mensajes) < 3:
			que = "llega uno"
			mensajes = append(mensajes, nuevo())
		case eleccion == 1 && len(mensajes) > 3:
			que = "se borra uno"
			i := rng.IntN(len(mensajes))
			mensajes = slices.Delete(mensajes, i, i+1)
		case eleccion == 2:
			que = "se edita uno"
			i := rng.IntN(len(mensajes))
			mensajes[i].Cuerpo += " (editado)"
			mensajes[i].Editado = true
		case eleccion == 3:
			que = "reacciones"
			i := rng.IntN(len(mensajes))
			mensajes[i].Reacciones = append(slices.Clone(mensajes[i].Reacciones), Reaccion{Emoji: "🎉", Veces: 1})
		case eleccion == 4:
			que = "llegan miniaturas y vistas previas"
			for _, m := range mensajes {
				for _, ad := range m.Adjuntos {
					miniaturas[ad.ID] = foto
				}
				for _, e := range EnlacesDe(m.Cuerpo, 2) {
					vistas[e] = true
				}
			}
			a.RehacerFilas(func(m Mensaje) bool {
				return len(m.Adjuntos) > 0 || len(EnlacesDe(m.Cuerpo, 2)) > 0
			})
		case eleccion == 5:
			que = "pasa el tiempo"
			reloj = reloj.Add(time.Duration(1+rng.IntN(25)) * time.Minute)
		case eleccion == 6:
			que = "otro resaltado"
			resaltado = mensajes[rng.IntN(len(mensajes))].ID
			if rng.IntN(2) == 0 {
				resaltado = ""
			}
		case eleccion == 7:
			que = "otro tema"
			tema.Elegir([]string{"claro", "oscuro"}[rng.IntN(2)])
		case eleccion == 8:
			que = "otro color"
			tema.ElegirColor([]string{"", "cobalto"}[rng.IntN(2)])
		default:
			que = "llega uno"
			mensajes = append(mensajes, nuevo())
		}
		if len(mensajes) > 7 {
			mensajes = mensajes[len(mensajes)-7:]
		}
		previas := filasDe(t, a)
		a.Mensajes, a.Resaltado = slices.Clone(mensajes), resaltado
		a.Refresh()
		for id, f := range filasDe(t, a) {
			total++
			if previas[id] == f {
				reutilizadas++
			}
		}
		b, wb := montar()
		if alto := b.cuerpo.(*container.Scroll).Content.MinSize().Height; alto > wb.Canvas().Size().Height {
			t.Fatalf("paso %d: los mensajes miden %v y no caben en la ventana", paso, alto)
		}
		if d := mismaImagen(wa.Canvas().Capture(), wb.Canvas().Capture()); d != "" {
			t.Fatalf("paso %d (%s): con las filas guardadas no pinta lo mismo que de nuevo: %s", paso, que, d)
		}
	}
	if reutilizadas < total/2 {
		t.Fatalf("solo %d de %d filas pasaron de un pintado al siguiente", reutilizadas, total)
	}
}

// TestLaMiniaturaQueLlegaRehaceSuFila: la miniatura de un adjunto llega después de pintar
// su fila; el repintado que pide la Sala la enseña aunque la fila venga del pintado
// anterior.
// VISTO EN ROJO sin RehacerFilas al llegar la miniatura: la fila guardada seguía con el
// hueco.
func TestLaMiniaturaQueLlegaRehaceSuFila(t *testing.T) {
	s := servicioConDos()
	s.mensajes["c1"][0].Attachments = []api.RoomsAttachment{{FileID: "img", Name: "foto.png", ContentType: "image/png"}}
	sa, relojes := salaDePrueba(t, s)
	sa.Ficheros = &ficherosFalso{}
	sa.Arrancar(context.Background())
	h := sa.P.Canal.Historial
	test.WidgetRenderer(filaDe(t, h, "m1"))
	repintar := relojes[0]
	if repintar == nil {
		t.Fatal("la miniatura llegó y la Sala no pidió repintar")
	}
	repintar()
	f := filaDe(t, h, "m1")
	test.WidgetRenderer(f)
	var con []*Miniatura
	var buscar func(fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *Miniatura:
			con = append(con, x)
		case *fyne.Container:
			for _, hijo := range x.Objects {
				buscar(hijo)
			}
		}
	}
	if f.adjuntos == nil || f.adjuntos.col == nil {
		t.Fatal("la fila no pinta sus adjuntos")
	}
	buscar(f.adjuntos.col)
	if len(con) != 1 || con[0].img == nil {
		t.Fatalf("la fila repintada tiene %d miniaturas, sin la imagen que ya ha llegado", len(con))
	}
}
