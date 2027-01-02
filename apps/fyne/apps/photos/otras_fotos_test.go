// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Las otras fotos de una edición, como las usa una persona. Las de la web, en
// `editor-fotos.test.tsx`.
// VISTO EN ROJO (2026-12-28) cada una, rompiendo a mano lo que mira.

var (
	roja = color.NRGBA{R: 255, A: 255}
	azul = color.NRGBA{B: 255, A: 255}
	gris = color.NRGBA{R: 100, G: 100, B: 100, A: 255}
)

func lisa(w, h int, c color.NRGBA) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	return m
}

// sobreGris abre el editor con una foto gris de 400×200; la segunda de la galería es roja, de
// 100×100, y la tercera, azul y de 200×100.
func sobreGris(t *testing.T) (*App, *servicioVivo, fyne.Window, *estadoEditor) {
	t.Helper()
	a, s, w, e := editorEnVentana(t)
	s.mu.Lock()
	s.imagenes[s.fotos[1].ID], s.imagenes[s.fotos[2].ID] = lisa(100, 100, roja), lisa(200, 100, azul)
	s.mu.Unlock()
	ponerFoto(a, lisa(400, 200, gris))
	return a, s, w, e
}

// seVeEn es el color de la foto ahí, en fracciones de ella.
func seVeEn(e *estadoEditor, x, y float64) color.NRGBA {
	m := test.WidgetRenderer(e.lienzo).(*lienzoEditorRenderer).generar(400, 200)
	return color.NRGBAModel.Convert(m.At(int(x*400), int(y*200))).(color.NRGBA)
}

// llegar deja que acaben de llegar las que están de camino.
func llegar() { fyne.DoAndWait(func() {}) }

// teselaParaPoner es la de esa foto en el diálogo de elegir.
func teselaParaPoner(x *elegirFoto, id string) *Miniatura {
	for i, f := range x.fotos {
		if f.ID == id {
			return x.teselas[i]
		}
	}
	return nil
}

// elegirla abre el diálogo para una capa de ese tipo y pulsa esa foto.
func elegirla(t *testing.T, a *App, tipo, id string) {
	t.Helper()
	a.ed.taller.elegirFoto(tipo)
	llegar()
	m := teselaParaPoner(a.ed.otras.eligiendo, id)
	if m == nil {
		t.Fatalf("no se ofrece %s", id)
	}
	m.AlPulsar()
	llegar()
}

func enCopias(p api.PasoReceta) string {
	b, _ := json.Marshal(p.Edicion)
	return string(b)
}

// TestPonerOtraFotoEncima: elegida en la galería, entra en su capa, centrada y con lo que tenía
// hecho; se mueve con el puntero, y deshacer la quita de una vez.
func TestPonerOtraFotoEncima(t *testing.T) {
	a, s, w, e := sobreGris(t)
	id := s.fotos[1].ID
	s.recetas[id] = `{"version":1,"pasos":[{"tipo":"saturacion","params":{"valor":-1}}]}`
	e.taller.usar(herramientaPincel)
	e.taller.anyadir(model.PasoImagen)
	llegar()
	x := e.otras.eligiendo
	if x == nil || len(x.teselas) != 3 || w.Canvas().Overlays().Top() == fyne.CanvasObject(e.capa) {
		t.Fatal("no se abre el diálogo con las fotos de la galería")
	}
	if len(e.receta.Pasos) != 0 {
		t.Fatal("abrirlo ya cambia la receta")
	}
	teselaParaPoner(x, id).AlPulsar()
	if m := teselaParaPoner(x, id); !m.Seleccionada || m.AlPulsar != nil || !teselaParaPoner(x, s.fotos[2].ID).Atenuada {
		t.Error("mientras se pone no se ve cuál, o se puede elegir otra")
	}
	llegar()
	if e.otras.eligiendo != nil || w.Canvas().Overlays().Top() != fyne.CanvasObject(e.capa) {
		t.Fatal("puesta, el diálogo sigue abierto")
	}
	p := e.elegida()
	if p == nil || p.Tipo != model.PasoImagen || p.Foto != id || p.Nombre != "IMG_1001" || enCopias(*p) != `[{"tipo":"saturacion","params":{"valor":-1}}]` {
		t.Fatalf("queda %+v", p)
	}
	// Cuadrada en una de 400×200: seis décimas del alto, que son tres del largo.
	if p.Params["x"] != 0.5 || p.Params["y"] != 0.5 || p.Params["ancho"] != 0.3 {
		t.Errorf("se pone en %v", p.Params)
	}
	if e.taller.puesta != herramientaMover || e.pestana != pestanaDeCapas {
		t.Error("no queda lista para moverla")
	}
	if c := seVeEn(e, 0.5, 0.5); c == gris || c.R != c.G { // la roja, sin color
		t.Errorf("se ve %v, y no la foto con lo que tenía hecho", c)
	}
	if seVeEn(e, 0.2, 0.5) != gris {
		t.Error("tapa más de la cuenta")
	}
	arrastrarFoto(e.lienzo, punto{0.5, 0.5}, punto{0.3, 0.5}, punto{0.2, 0.5})
	e.lienzo.DragEnd()
	if p = e.elegida(); !casi(p.Params["x"], 0.2) || seVeEn(e, 0.5, 0.5) != gris || seVeEn(e, 0.2, 0.5) == gris {
		t.Errorf("arrastrada queda en %v", p.Params)
	}
	validaLaReceta(t, e)
	a.deshacerEditor()
	a.deshacerEditor()
	if len(e.receta.Pasos) != 0 || seVeEn(e, 0.5, 0.5) != gris {
		t.Fatalf("deshacer deja %+v", e.receta.Pasos)
	}
	// Volver a ponerla no vuelve a pedirla.
	s.mu.Lock()
	antes := len(s.pedido)
	s.mu.Unlock()
	a.rehacerEditor()
	llegar()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.pedido) != antes || seVeEn(e, 0.5, 0.5) == gris {
		t.Errorf("rehacer pide %v", s.pedido[antes:])
	}
}

// TestSiNoSePuedePonerSeDice: la que no llega lo dice en el diálogo, y se puede volver a probar.
func TestSiNoSePuedePonerSeDice(t *testing.T) {
	a, s, _, e := sobreGris(t)
	id := s.fotos[1].ID
	s.niega["GET "+id] = true
	elegirla(t, a, model.PasoImagen, id)
	x := e.otras.eligiendo
	if x == nil || len(e.receta.Pasos) != 0 || x.error == "" || !seLee(x.cuerpo, x.error) {
		t.Fatal("no se dice que no ha podido ser")
	}
	if m := teselaParaPoner(x, id); m.AlPulsar == nil {
		t.Error("después ya no se puede elegir")
	}
	delete(s.niega, "GET "+id)
	botonCon(x.cuerpo, a.v.Traduce("action.retry")).Tapped(nil)
	llegar()
	if e.otras.eligiendo != nil || len(e.receta.Pasos) != 1 {
		t.Fatal("reintentar no la pone")
	}
	s.sinEllas[s.fotos[2].ID] = true
	elegirla(t, a, deLaElegida, s.fotos[2].ID)
	if x = e.otras.eligiendo; x == nil || !seLee(x.cuerpo, a.v.Traduce("editor.photoMissing")) || e.elegida().Foto != id {
		t.Error("una que ya no está no se dice, o se ha puesto")
	}
}

// TestLasOtrasFotosDeLoGuardado: al abrir se traen solas; la que ya no está o no llega lo dice
// en su mando, y lo demás se sigue viendo y editando.
func TestLasOtrasFotosDeLoGuardado(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(s.fotos)
	s.imagenes[ids[0]], s.imagenes[ids[1]] = lisa(400, 200, gris), lisa(100, 100, roja)
	s.sinEllas[ids[2]], s.niega["GET "+ids[3]] = true, true
	puesta := func(id string, x float64) string {
		return fmt.Sprintf(`{"tipo":"imagen","params":{"x":%v,"y":0.5,"ancho":0.2},"foto":%q}`, x, id)
	}
	s.recetas[ids[0]] = `{"version":1,"pasos":[` + strings.Join([]string{puesta(ids[1], 0.2), puesta(ids[2], 0.5), puesta(ids[3], 0.8)}, ",") + `]}`
	w := test.NewTempWindow(t, nil)
	a.w = w
	w.SetContent(a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	e := abrirEditorVivo(t, a)
	llegar()
	if seVeEn(e, 0.2, 0.5) != roja || seVeEn(e, 0.5, 0.5) != gris || seVeEn(e, 0.8, 0.5) != gris {
		t.Fatalf("se ve %v, %v y %v", seVeEn(e, 0.2, 0.5), seVeEn(e, 0.5, 0.5), seVeEn(e, 0.8, 0.5))
	}
	e.pestana = pestanaDeCapas
	dice := func(i int, clave string) bool {
		e.taller.elegir(i)
		a.pintarEditor()
		return seLee(e.capa, a.v.Traduce(clave))
	}
	if dice(0, "editor.photoMissing") || dice(0, "editor.photoFailed") || !dice(1, "editor.photoMissing") || !dice(2, "editor.photoFailed") {
		t.Error("no se dice qué le pasa a cada una")
	}
	s.mu.Lock()
	delete(s.niega, "GET "+ids[3])
	s.imagenes[ids[3]] = lisa(10, 10, azul)
	s.mu.Unlock()
	pulsarNombrado(t, e, a.v.Traduce("action.retry"))
	llegar()
	if seVeEn(e, 0.8, 0.5) != azul || seLee(e.capa, a.v.Traduce("editor.photoFailed")) {
		t.Error("reintentar no la trae")
	}
	if e.sucia() {
		t.Error("traerlas cambia la receta")
	}
}

// TestPonerAlDiaLaOtraFoto: si la editan después, el mando lo dice y ofrece traer lo nuevo; en su
// sitio y con un solo «Deshacer».
func TestPonerAlDiaLaOtraFoto(t *testing.T) {
	a, s, _, e := sobreGris(t)
	id := s.fotos[1].ID
	elegirla(t, a, model.PasoImagen, id)
	vieja := a.v.Traduce("editor.photoStale")
	if seLee(e.capa, vieja) {
		t.Fatal("recién puesta ya está vieja")
	}
	sitio := e.elegida().Params
	s.recetas[id] = `{"version":1,"pasos":[{"tipo":"giro","params":{"grados":90}},{"tipo":"saturacion","params":{"valor":-1}}]}`
	a.enSesion(func(c context.Context) { a.llegaOtra(id, traerOtra(c, a.galeriaDelEditor(e), id, nil)) })
	a.pintarEditor()
	if !seLee(e.capa, vieja) || seVeEn(e, 0.5, 0.5) != roja {
		t.Fatal("no se dice que ha cambiado, o ya se ve cambiada")
	}
	pulsarNombrado(t, e, a.v.Traduce("editor.photoRefresh"))
	llegar()
	p := e.elegida()
	if len(p.Edicion) != 2 || seLee(e.capa, vieja) || seVeEn(e, 0.5, 0.5).G == 0 {
		t.Errorf("queda con %s", enCopias(*p))
	}
	for k, v := range sitio {
		if p.Params[k] != v {
			t.Errorf("se mueve: %s pasa de %v a %v", k, v, p.Params[k])
		}
	}
	a.deshacerEditor()
	if len(e.elegida().Edicion) != 0 || seVeEn(e, 0.5, 0.5) != roja {
		t.Error("deshacer no la deja como estaba")
	}
	s.mu.Lock()
	s.sinEllas[id] = true
	s.mu.Unlock()
	pulsarNombrado(t, e, a.v.Traduce("editor.photoRefresh"))
	llegar()
	if e.aviso != a.v.Traduce("editor.photoMissing") || seVeEn(e, 0.5, 0.5) != roja {
		t.Errorf("si entre medias se elimina, dice %q", e.aviso)
	}
}

// TestCambiarPorOtraFoto: se queda en su sitio; el nombre cambia si era el de su fichero, y si lo
// puso la persona, no.
func TestCambiarPorOtraFoto(t *testing.T) {
	a, s, _, e := sobreGris(t)
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["x"], p.Params["angulo"] = 0.25, 30 })
	pulsarNombrado(t, e, a.v.Traduce("editor.photoReplace"))
	llegar()
	teselaParaPoner(e.otras.eligiendo, s.fotos[2].ID).AlPulsar()
	llegar()
	if p := e.elegida(); len(e.receta.Pasos) != 1 || p.Foto != s.fotos[2].ID || p.Nombre != "IMG_1002" || p.Params["x"] != 0.25 || p.Params["angulo"] != 30 {
		t.Fatalf("queda %+v", p)
	}
	if seVeEn(e, 0.25, 0.5) != azul {
		t.Error("no se ve la nueva")
	}
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Nombre = "Mi foto" })
	elegirla(t, a, deLaElegida, s.fotos[1].ID)
	if n := e.elegida().Nombre; n != "Mi foto" {
		t.Errorf("pasa a llamarse %q", n)
	}
}

// TestLaEsquinaDeUnaFotoSePega: sin dejar su diagonal y, suelta, también a lo que miden las demás capas.
func TestLaEsquinaDeUnaFotoSePega(t *testing.T) {
	a, s, _, e := sobreGris(t)
	alt, mayus := altPulsada, mayusPulsada
	t.Cleanup(func() { altPulsada, mayusPulsada = alt, mayus })
	altPulsada, mayusPulsada = func() bool { return false }, func() bool { return false }
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["ancho"] = 0.4 })
	a.pintarEditor()
	esquina := func() punto { return e.lienzo.sobre.Asas[4].En }
	fija, de := e.lienzo.sobre.Asas[0].En, esquina()
	un := 1 / float64(e.lienzo.tamPx.Width) // un punto de la pantalla
	hasta := punto{fija[0] + 1.4*(de[0]-fija[0]), fija[1] + 1.4*(de[1]-fija[1])}
	guia := hasta[0] + 4*un
	e.taller.conAyudas("", func(y *model.Ayudas) { y.Verticales = []float64{guia} })
	arrastrarFoto(e.lienzo, de, punto{(de[0] + hasta[0]) / 2, (de[1] + hasta[1]) / 2}, hasta)
	e.lienzo.DragEnd()
	va := esquina()
	if alto := fija[1] + (de[1]-fija[1])*(guia-fija[0])/(de[0]-fija[0]); math.Abs(va[0]-guia) > 1e-4 || math.Abs(va[1]-alto) > 1e-4 {
		t.Errorf("la esquina va a %v, y no a %v", va, punto{guia, alto})
	}
	a.deshacerEditor()
	// La de girar no se pega: queda mirando a donde se deja.
	centro := punto{(fija[0] + de[0]) / 2, (fija[1] + de[1]) / 2}
	arrastrarFoto(e.lienzo, e.lienzo.enMarco(e.lienzo.dondeAsa(e.lienzo.sobre.Asas[8])), punto{centro[0] + 0.1, centro[1] - 0.2}, punto{guia - 4*un, centro[1] - 0.1})
	e.lienzo.DragEnd()
	tam := e.lienzo.tamPx
	mira := 90 - math.Atan2(0.1*float64(tam.Height), (guia-4*un-centro[0])*float64(tam.Width))*180/math.Pi
	if g := e.elegida().Params["angulo"]; math.Abs(g-mira) > 0.05 {
		t.Errorf("queda girada %v grados, y no %v", g, mira)
	}
	a.deshacerEditor()
	otra := formaEn(0.1, 0.9, 0.55, 0.05)
	r := e.receta
	r.Pasos, r.Ayudas = append([]api.PasoReceta{otra}, r.Pasos...), nil
	a.cambiarReceta(r)
	e.taller.elegir(1)
	e.taller.conPrefs(func(p *vistaDeAyudas) { p.Iman.Huecos, p.Iman.Cajas, p.Iman.Pagina = true, false, false })
	mayusPulsada = func() bool { return true }
	hasta = punto{fija[0] + 0.55 - 4*un, de[1]}
	arrastrarFoto(e.lienzo, de, punto{(de[0] + hasta[0]) / 2, de[1]}, hasta)
	e.lienzo.DragEnd()
	if ancho := esquina()[0] - fija[0]; math.Abs(ancho-0.55) > 1e-4 {
		t.Errorf("queda en %v de ancho", ancho)
	}
}

// TestUnMapaDeDesplazarEsUnaFoto: es opcional; al ponerla deja de empujar con nubes, y se quita.
func TestUnMapaDeDesplazarEsUnaFoto(t *testing.T) {
	a, s, _, e := sobreGris(t)
	e.pestana = pestanaDeCapas
	e.taller.anyadir(model.PasoDesplazar)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["modo"] = 2 })
	if !seLee(e.capa, a.v.Traduce("editor.photoNone")) {
		t.Fatal("sin foto no lo dice")
	}
	pulsarNombrado(t, e, a.v.Traduce("editor.photoPick"))
	llegar()
	teselaParaPoner(e.otras.eligiendo, s.fotos[2].ID).AlPulsar()
	llegar()
	if p := e.elegida(); p.Foto != s.fotos[2].ID || p.Params["modo"] != 0 {
		t.Fatalf("queda %+v", p)
	}
	validaLaReceta(t, e)
	pulsarNombrado(t, e, a.v.Traduce("editor.removeNamed", i18n.Vars{"name": "IMG_1002.jpg"}))
	if p := e.elegida(); p.Foto != "" || p.Edicion != nil {
		t.Errorf("quitada queda %+v", p)
	}
	validaLaReceta(t, e)
}

// TestLlenarOCaber: los dos botones la ponen en toda la foto, tapándola o entera.
func TestLlenarOCaber(t *testing.T) {
	a, s, _, e := sobreGris(t)
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	pulsarNombrado(t, e, a.v.Traduce("editor.fitFill"))
	if seVeEn(e, 0.01, 0.5) != roja || seVeEn(e, 0.99, 0.02) != roja {
		t.Errorf("llenar deja %v", e.elegida().Params)
	}
	pulsarNombrado(t, e, a.v.Traduce("editor.fitWhole"))
	if seVeEn(e, 0.01, 0.5) != gris || seVeEn(e, 0.5, 0.02) != roja || seVeEn(e, 0.27, 0.5) != roja {
		t.Errorf("entera deja %v", e.elegida().Params)
	}
}

// TestLasAsasDeLaOtraFoto: las ocho la estiran sin mover lo de enfrente —la esquina, con su
// proporción y con Mayús sin ella—, y la de arriba la gira.
func TestLasAsasDeLaOtraFoto(t *testing.T) {
	a, s, _, e := sobreGris(t)
	antes := mayusPulsada
	t.Cleanup(func() { mayusPulsada = antes })
	mayus := false
	mayusPulsada = func() bool { return mayus }
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	// De 0,35 a 0,65 del ancho y de 0,2 a 0,8 del alto.
	tirar := func(de, a punto) map[string]float64 {
		arrastrarFoto(e.lienzo, de, punto{(de[0] + a[0]) / 2, (de[1] + a[1]) / 2}, a)
		e.lienzo.DragEnd()
		return e.elegida().Params
	}
	if n := len(e.lienzo.sobre.Asas); n != 9 {
		t.Fatalf("hay %d asas", n)
	}
	if p := tirar(punto{0.65, 0.8}, punto{0.5, 0.5}); !casi(p["ancho"], 0.15) || p["estirar"] != 0 || !casi(p["x"], 0.425) || !casi(p["y"], 0.35) {
		t.Errorf("la esquina a la mitad deja %v", p)
	}
	a.deshacerEditor()
	mayus = true
	if p := tirar(punto{0.65, 0.8}, punto{0.65, 0.5}); !casi(p["ancho"], 0.3) || !casi(p["estirar"], 0.5) || !casi(p["y"], 0.35) {
		t.Errorf("con Mayús deja %v", p)
	}
	a.deshacerEditor()
	mayus = false
	if p := tirar(punto{0.35, 0.5}, punto{0.05, 0.5}); !casi(p["ancho"], 0.6) || !casi(p["x"], 0.35) || !casi(p["estirar"], 0.5) {
		t.Errorf("el lado deja %v", p)
	}
	a.deshacerEditor()

	// La de girar se separa del borde: se coge donde se ve, y no en el borde.
	girar := e.lienzo.sobre.Asas[slices.IndexFunc(e.lienzo.sobre.Asas, func(x asaPuesta) bool { return x.Fuera != punto{} })]
	donde, borde := e.lienzo.dondeAsa(girar), e.lienzo.desdeMarco(girar.En)
	if casi(float64(donde.Y), float64(borde.Y)) || !casi(float64(donde.X), float64(borde.X)) {
		t.Fatalf("la de girar está en %v, y el borde en %v", donde, borde)
	}
	centro := e.lienzo.desdeMarco(punto{0.5, 0.5})
	llevar := func(grados float64) {
		sen, cos := math.Sincos(grados * math.Pi / 180)
		hasta := centro.AddXY(float32(80*sen), float32(-80*cos))
		e.lienzo.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: hasta}, Dragged: fyne.NewDelta(hasta.X-donde.X, hasta.Y-donde.Y)})
		e.lienzo.DragEnd()
	}
	llevar(40)
	if p := e.elegida().Params; math.Abs(p["angulo"]-40) > 0.5 || p["x"] != 0.5 {
		t.Errorf("girar deja %v", p)
	}
	a.deshacerEditor()
	mayus = true
	llevar(40)
	if g := e.elegida().Params["angulo"]; g != 45 {
		t.Errorf("con Mayús gira %v", g)
	}
	validaLaReceta(t, e)
}

// TestElMarcoSigueALaInclinada: una inclinada se coge donde se ve, y no donde estaría derecha.
func TestElMarcoSigueALaInclinada(t *testing.T) {
	a, s, _, e := sobreGris(t)
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["inclinar"] = 45 })
	// Mide 120×120 px: arriba se va 60 a la izquierda, y abajo, a la derecha.
	for donde, dentro := range map[punto]bool{{0.27, 0.3}: true, {0.6, 0.3}: false, {0.73, 0.7}: true, {0.4, 0.7}: false} {
		if (seVeEn(e, donde[0], donde[1]) == roja) != dentro {
			t.Fatalf("en %v se ve %v", donde, seVeEn(e, donde[0], donde[1]))
		}
		if (e.lienzo.asaEn(e.lienzo.desdeMarco(donde)) != sinAsa) != dentro {
			t.Errorf("en %v se puede coger: %v", donde, !dentro)
		}
	}
	m := e.lienzo.sobre.dibujar(800, 400, 1, recuadroDeFoto{200, 100, 400, 200, 0})
	hay := func(x, y int) bool {
		for d := -2; d <= 2; d++ {
			if m.RGBAAt(x+d, y).A != 0 {
				return true
			}
		}
		return false
	}
	// A media altura los lados caen donde sin inclinar; arriba, sesenta más a la izquierda.
	if !hay(200+140, 200) || !hay(200+140-50, 150) || hay(200+140, 150) {
		t.Error("el marco no se inclina con ella")
	}
}

// TestLoDeEncimaSeSaleDeLaFoto: el marco de una que asoma se dibuja también fuera de la foto, y
// el asa que no cabe en el lienzo no está.
func TestLoDeEncimaSeSaleDeLaFoto(t *testing.T) {
	a, s, _, e := sobreGris(t)
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["y"] = 0 })
	r := test.WidgetRenderer(e.lienzo).(*lienzoEditorRenderer).encima
	if r.lineas.Size() != e.lienzo.Size() {
		t.Errorf("las líneas ocupan %v de %v", r.lineas.Size(), e.lienzo.Size())
	}
	visibles := func() (n int) {
		for _, c := range r.asas {
			if !c.Hidden {
				n++
			}
		}
		return n
	}
	antes := visibles()
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["y"], p.Params["ancho"] = -2, 0.3 })
	if n := visibles(); antes < 6 || n != 0 {
		t.Errorf("se ven %d asas, y lejos de la foto, %d", antes, n)
	}
}

// TestLoQueYaNoCabe: si con su edición no cabe se pone sin ella y se dice; si ni así, no se pone.
func TestLoQueYaNoCabe(t *testing.T) {
	a, s, _, e := sobreGris(t)
	id := s.fotos[1].ID
	pasos := make([]string, 200)
	for i := range pasos {
		pasos[i] = `{"tipo":"contraste","params":{"valor":0.1}}`
	}
	s.recetas[id] = `{"version":1,"pasos":[` + strings.Join(pasos, ",") + `]}`
	elegirla(t, a, model.PasoImagen, id)
	if len(e.elegida().Edicion) != 200 || e.aviso != "" {
		t.Fatalf("la primera cabe: %d pasos y %q", len(e.elegida().Edicion), e.aviso)
	}
	elegirla(t, a, model.PasoImagen, id)
	if len(e.receta.Pasos) != 2 || len(e.elegida().Edicion) != 0 || e.aviso != a.v.Traduce("editor.photoPlain") {
		t.Fatalf("la segunda queda con %d pasos y %q", len(e.elegida().Edicion), e.aviso)
	}
	a.deshacerEditor()
	a.deshacerEditor()
	muchas := api.RecetaVacia()
	for i := range model.MaxFotos {
		muchas.Pasos = append(muchas.Pasos, api.PasoReceta{
			Tipo: model.PasoImagen, Params: map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.1}, Foto: fmt.Sprint("otra", i),
		})
	}
	a.cambiarReceta(muchas)
	elegirla(t, a, model.PasoImagen, id)
	if len(e.receta.Pasos) != model.MaxFotos || e.aviso != a.v.Traduce("editor.photoTooMany") {
		t.Errorf("quedan %d, y dice %q", len(e.receta.Pasos), e.aviso)
	}
}

// editorConDrive es el de un servicio con Drive detrás: lo subido queda en la galería como
// «nueva», y es azul.
func editorConDrive(t *testing.T) (*App, *servicioVivo, *driveFalso, *estadoEditor) {
	t.Helper()
	a, s, _, e := sobreGris(t)
	s.mu.Lock()
	s.fotos = append(s.fotos, api.Photo{ID: "nueva", Name: "playa.png"})
	s.imagenes["nueva"] = lisa(200, 100, azul)
	s.mu.Unlock()
	d := &driveFalso{resto: s, subidos: map[string]string{}, t: t}
	srv := httptest.NewServer(http.HandlerFunc(d.ServeHTTP))
	t.Cleanup(srv.Close)
	a.cli, a.Drive = api.NewPhotos(srv.URL, nil, nil), api.NewDrive(srv.URL, nil, nil)
	return a, s, d, e
}

func enUnFichero(t *testing.T, nombre string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), nombre)
	if err := os.WriteFile(ruta, pngDe(lisa(4, 4, azul)), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// TestSubirUnaParaPonerla: desde el diálogo se elige un fichero, y al acabar de subir está
// puesto. Con el Drive en la bóveda no se sube, y se dice por qué.
func TestSubirUnaParaPonerla(t *testing.T) {
	a, _, d, e := editorConDrive(t)
	ruta := enUnFichero(t, "playa.png")
	a.Elegir = func() ([]string, error) { return []string{filepath.Join(t.TempDir(), "notas.txt"), ruta}, nil }
	e.taller.elegirFoto(model.PasoImagen)
	llegar()
	botonConfirmar(e.otras.eligiendo.d).Tapped(nil)
	esperar(t, "no se pone lo subido", func() bool { return len(e.receta.Pasos) == 1 && e.otras.eligiendo == nil })
	if len(d.subidos) != 1 || d.subidos["playa.png"] == "" || e.elegida().Foto != "nueva" || e.elegida().Nombre != "playa" {
		t.Errorf("sube %d y queda %+v", len(d.subidos), e.elegida())
	}
	privada, err := api.NewDrive("http://drive.invalid", nil, nil).WithPrivateData(bovedaEnMemoria{})
	if err != nil {
		t.Fatal(err)
	}
	a.DriveDeSubida = func(context.Context) (*api.Drive, error) { return privada, nil }
	e.taller.elegirFoto(model.PasoImagen)
	llegar()
	x := e.otras.eligiendo
	botonConfirmar(x.d).Tapped(nil)
	esperar(t, "no se dice que iría cifrada", func() bool { return seLee(x.cuerpo, a.v.Traduce("editor.photoVault")) })
	if len(d.subidos) != 1 || len(e.receta.Pasos) != 1 {
		t.Error("se ha subido")
	}
}

// TestSoltarYPegarEnElEditor: lo soltado o pegado sube y se pone encima, y no se queda debajo en
// la galería; con un diálogo delante no pasa nada.
func TestSoltarYPegarEnElEditor(t *testing.T) {
	a, _, d, e := editorConDrive(t)
	soltar := func(rutas ...string) {
		uris := make([]fyne.URI, len(rutas))
		for i, r := range rutas {
			uris[i] = storage.NewFileURI(r)
		}
		a.soltado(fyne.Position{}, uris)
		llegar()
		llegar()
		llegar()
	}
	soltar(enUnFichero(t, "una.png"), enUnFichero(t, "notas.txt"), enUnFichero(t, "dos.png"))
	if len(e.receta.Pasos) != 2 || len(d.subidos) != 2 || a.sub != nil || e.aviso != "" {
		t.Fatalf("quedan %d capas y %d ficheros; aviso %q", len(e.receta.Pasos), len(d.subidos), e.aviso)
	}
	antes := leerImagenPegada
	t.Cleanup(func() { leerImagenPegada = antes })
	leerImagenPegada = func(context.Context) ([]byte, error) { return pngDe(lisa(4, 4, azul)), nil }
	t.Setenv("TMPDIR", t.TempDir())
	pegar := func() {
		a.pegarImagen()
		llegar()
		llegar()
	}
	pegar()
	if len(e.receta.Pasos) != 3 || len(d.subidos) != 3 {
		t.Errorf("pegada, quedan %d capas y %d ficheros", len(e.receta.Pasos), len(d.subidos))
	}
	e.taller.elegirFoto(model.PasoImagen)
	llegar()
	pegar()
	if len(e.receta.Pasos) != 3 {
		t.Error("con el diálogo delante también se pone")
	}
	if restos, _ := os.ReadDir(os.TempDir()); len(restos) != 0 {
		t.Errorf("queda el temporal: %v", restos)
	}
}

// TestLasDeUnaCifradaSonCifradas: solo se ofrecen las de la bóveda, se abren aquí y al servicio
// no se le pide nada.
func TestLasDeUnaCifradaSonCifradas(t *testing.T) {
	test.NewTempApp(t)
	pedidas := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		pedidas++
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(srv.Close)
	a := Nueva(api.NewPhotos(srv.URL, nil, nil), vistaDePrueba(t, NuevaFototeca()), nil)
	a.lanzar, a.espera = func(f func()) { f() }, 0
	a.GaleriaCifrada = func(context.Context, bool) (*api.Drive, error) { return nil, ErrDriveCifradoCerrado }
	almacen, _ := galeriaDePrueba(t, a)
	otra, err := almacen.Upload(t.Context(), a.cif.indice.Fotos[0].Fichero.FolderID, "otra.jpg", "image/jpeg", bytes.NewReader(jpegDePrueba(t, 12, 12)), 0)
	if err != nil {
		t.Fatal(err)
	}
	a.cif.indice.Fotos = append(a.cif.indice.Fotos, galeriacifrada.Foto{Fichero: otra})
	a.abrirEditorCifrado(a.cif.indice.Fotos[0])
	e, antes := a.ed, pedidas
	e.taller.elegirFoto(model.PasoImagen)
	llegar()
	x := e.otras.eligiendo
	if len(x.fotos) != 2 {
		t.Fatalf("se ofrecen %q", idsDeLinea(x.fotos))
	}
	teselaParaPoner(x, idDeLinea(otra.ID)).AlPulsar()
	llegar()
	p := e.elegida()
	if p == nil || p.Foto != otra.ID || p.Nombre != "otra" {
		t.Fatalf("queda %+v (%s)", p, x.error)
	}
	if c := seVeEn(e, 0.5, 0.5); c.B < 60 || c.B > 100 {
		t.Errorf("no se ve: %v", c)
	}
	if pedidas != antes {
		t.Errorf("se han pedido %d cosas al servicio", pedidas-antes)
	}
	validaLaReceta(t, e)
}

// TestLoQueSeCuentaLlevaLasOtrasFotos: el histograma y las ondas son de lo que se ve.
func TestLoQueSeCuentaLlevaLasOtrasFotos(t *testing.T) {
	a, s, _, e := sobreGris(t)
	a.alternarHistograma()
	luces := func() int { return histograma(e.taller.luz.hecho.cuenta).Luces }
	if luces() != 0 {
		t.Fatalf("en la gris hay un %d %% quemado", luces())
	}
	s.imagenes[s.fotos[1].ID] = lisa(100, 100, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	pulsarNombrado(t, e, a.v.Traduce("editor.fitFill"))
	if luces() < 90 {
		t.Errorf("tapada con una blanca cuenta %d %%", luces())
	}
	a.enSesion(func(context.Context) { a.llegaOtra(s.fotos[1].ID, otraFoto{fallo: errSinFoto}) })
	a.pintarEditor()
	if luces() != 0 {
		t.Errorf("sin ella sigue contando %d %%", luces())
	}

	contraste := func() (n int) {
		for i := 0; i < len(e.taller.ondas.img.Pix); i += 4 {
			n += int(e.taller.ondas.img.Pix[i])
		}
		return n
	}
	a.enSesion(func(context.Context) { a.llegaOtra(s.fotos[1].ID, otraFoto{img: ajedrez(64, 4), conocida: true}) })
	e.taller.anyadir(model.PasoFrecuencias)
	esperar(t, "no se cuentan las ondas", func() bool { return e.taller.ondas.img != nil })
	con := contraste()
	a.llegaOtra(s.fotos[1].ID, otraFoto{fallo: errSinFoto})
	a.pintarEditor()
	esperar(t, "al irse la foto no se vuelven a contar", func() bool { return contraste() < con/2 })
}

func ajedrez(lado, casilla int) *image.NRGBA {
	m := lisa(lado, lado, color.NRGBA{A: 255})
	for y := range lado {
		for x := range lado {
			if (x/casilla+y/casilla)%2 == 0 {
				m.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}
	return m
}

// TestAplicarSinFormulaEsPonerla: borrar la fórmula la quita, y el campo se queda vacío.
func TestAplicarSinFormulaEsPonerla(t *testing.T) {
	a, s, _, e := sobreGris(t)
	elegirla(t, a, model.PasoAplicar, s.fotos[1].ID)
	if e.elegida().Texto != "" || seVeEn(e, 0.5, 0.5) != roja {
		t.Fatalf("recién puesta queda %+v", e.elegida())
	}
	campo := enElEditor(t, e, func(x *AreaFicha) bool { return x.Rotulo == a.v.Traduce("editor.formula") })
	campo.PonerTexto("r = 0\nb = sr")
	if seVeEn(e, 0.5, 0.5) != (color.NRGBA{G: 100, B: 255, A: 255}) {
		t.Errorf("con fórmula se ve %v", seVeEn(e, 0.5, 0.5))
	}
	campo.PonerTexto("")
	if e.elegida().Texto != "" || campo.Texto() != "" || seVeEn(e, 0.5, 0.5) != roja {
		t.Errorf("borrada queda %q, y el campo, %q", e.elegida().Texto, campo.Texto())
	}
	validaLaReceta(t, e)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["espacio"] = model.EspacioCMYK })
	mandos := catalogo().Mandos[model.PasoAplicar]
	nombres := mandos[slices.IndexFunc(mandos, func(m mandoDeCapa) bool { return m.Que == mandoFormula })].Variables[model.EspacioCMYK]
	if !seLee(e.capa, a.v.Traduce("editor.formulaNames", i18n.Vars{"names": nombres})) {
		t.Error("en CMYK la ayuda no dice sus canales")
	}
}

// TestSinEditorNoLlegaNada: lo que se estaba eligiendo o trayendo se tira al cerrar el editor.
func TestSinEditorNoLlegaNada(t *testing.T) {
	a, s, w, e := sobreGris(t)
	var luego []func()
	e.taller.elegirFoto(model.PasoImagen)
	llegar()
	x := e.otras.eligiendo
	a.lanzar = func(f func()) { luego = append(luego, f) }
	teselaParaPoner(x, s.fotos[1].ID).AlPulsar()
	a.cerrarEditor()
	if e.otras.eligiendo != nil || w.Canvas().Overlays().Top() != nil {
		t.Fatal("el diálogo sigue abierto sin el editor")
	}
	for _, f := range luego {
		f()
	}
	llegar()
	if len(e.receta.Pasos) != 0 {
		t.Error("se ha puesto en un editor cerrado")
	}
}

// TestLaDePartidaSeVePorDebajoDeLoHecho: la capa que enseña cómo estaba la foto la saca de la que se
// edita, sin pedir ninguna.
func TestLaDePartidaSeVePorDebajoDeLoHecho(t *testing.T) {
	a, s, _, e := sobreGris(t)
	s.mu.Lock()
	antes := len(s.pedido)
	s.mu.Unlock()
	a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{
		{Tipo: model.PasoInvertir, Params: map[string]float64{"opacidad": 1}},
		{Tipo: model.PasoAntes, Mascara: &model.Mascara{Tipo: model.MascaraPincel, Trazos: []model.Trazo{{Radio: 0.1, Dureza: 1, Puntos: []float64{0.5, 0.5}}}}},
	}})
	if c := seVeEn(e, 0.5, 0.5); c != gris {
		t.Errorf("donde se ha pasado se ve %v", c)
	}
	if c := seVeEn(e, 0.2, 0.5); c.R != 255-gris.R {
		t.Errorf("y fuera, %v", c)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.pedido) != antes {
		t.Errorf("ha pedido %v", s.pedido[antes:])
	}
}
