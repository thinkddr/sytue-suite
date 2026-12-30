// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// unWAV es una voz de `ms` milisegundos: un tono de 440 Hz en un WAV mono de 16 bits, que es de
// lo que guarda el servicio.
func unWAV(t *testing.T, ms int) model.Medio {
	t.Helper()
	const hz = 16000
	n := hz * ms / 1000
	b := binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(36+2*n))
	b = append(b, "WAVEfmt "...)
	for _, v := range []uint32{16, 1 | 1<<16, hz, 2 * hz, 2 | 16<<16} {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	b = binary.LittleEndian.AppendUint32(append(b, "data"...), uint32(2*n))
	for i := range n {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(9000*math.Sin(2*math.Pi*440*float64(i)/hz))))
	}
	m, err := model.NuevoMedio(b)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// sonidoFalso apunta lo que le piden; acabar es que ha llegado al final.
type sonidoFalso struct {
	ruta               string
	suena, fin, cierra bool
	va                 time.Duration
	err                error
	avisar             func()
}

func (s *sonidoFalso) Reproducir()             { s.suena, s.fin = true, false }
func (s *sonidoFalso) Pausar()                 { s.suena = false }
func (s *sonidoFalso) Buscar(time.Duration)    {}
func (s *sonidoFalso) Posicion() time.Duration { return s.va }
func (s *sonidoFalso) Duracion() time.Duration { return time.Second }
func (s *sonidoFalso) Pausado() bool           { return !s.suena }
func (s *sonidoFalso) Terminado() bool         { return s.fin }
func (s *sonidoFalso) Err() error              { return s.err }
func (s *sonidoFalso) Cerrar()                 { s.suena, s.cierra = false, true }
func (s *sonidoFalso) acabar()                 { s.suena, s.fin = false, true; s.avisar() }

// conVoz es una presentación de tres diapositivas, la primera y la tercera con voz, y los
// sonidos que va abriendo.
func conVoz(t *testing.T) (*Presentacion, fyne.Window, *[]*sonidoFalso, map[string]model.Medio) {
	t.Helper()
	a, c := unWAV(t, 300), unWAV(t, 500)
	p, w := presentando(t, fmt.Sprintf(`{"slides":[`+
		`{"id":"a","boxes":[{"id":"t","x":10,"y":10,"w":40,"h":20,"html":"<p>uno</p>"}],"advance":0.3,"narration":{"media":%q,"type":"audio/wav","ms":300}},`+
		`{"id":"b","boxes":[]},`+
		`{"id":"c","boxes":[],"advance":2,"narration":{"media":%q,"type":"audio/wav","ms":500}}]}`, a.ID, c.ID))
	abiertos := &[]*sonidoFalso{}
	guardados := map[string]model.Medio{a.ID: a, c.ID: c}
	medios := &Medios{Traer: func(_ context.Context, id string) (model.Medio, error) {
		m, ok := guardados[id]
		if !ok {
			return m, model.ErrNotFound
		}
		return m, nil
	}}
	p.PonerVoz(medios, func(ruta string, avisar func()) (Sonido, error) {
		if _, err := os.Stat(ruta); err != nil {
			return nil, err
		}
		s := &sonidoFalso{ruta: ruta, avisar: avisar}
		*abiertos = append(*abiertos, s)
		return s, nil
	}, func(f func()) { f() })
	return p, w, abiertos, guardados
}

// La voz suena al llegar a su diapositiva y se calla al irse, y se puede parar y volver a oír.
func TestLaNarracionSuenaConSuDiapositiva(t *testing.T) {
	p, w, abiertos, _ := conVoz(t)
	if len(*abiertos) != 1 || !(*abiertos)[0].suena || !strings.HasSuffix((*abiertos)[0].ruta, ".wav") {
		t.Fatalf("al empezar suenan %d", len(*abiertos))
	}
	uno := (*abiertos)[0]
	boton := p.mandos.voz
	if !p.tieneVoz() || boton.icono != iconos.EdPausa || boton.AccessibilityLabel() != p.t("slides.narration.quiet", nil) {
		t.Errorf("el botón dice %q mientras suena", boton.AccessibilityLabel())
	}
	guarda(t, "narracion-suena.png", w.Canvas().Capture())
	test.Tap(boton)
	if uno.suena || boton.icono != iconos.EdVolumen || p.Diapo != 0 {
		t.Error("el botón la calla, y no pasa de diapositiva")
	}
	test.Tap(boton)
	if !uno.suena {
		t.Error("y la deja seguir")
	}

	// Lo que tapa la diapositiva la calla, y sigue donde iba al quitarse.
	for nombre, tapar := range map[string]func(){
		"la pantalla en negro": func() { p.Runa('b') },
		"la cuadrícula":        func() { p.Runa('g') },
		"la lista de teclas":   func() { p.Runa('?') },
	} {
		tapar()
		if uno.suena {
			t.Errorf("%s no la calla", nombre)
		}
		tapar()
		if !uno.suena {
			t.Errorf("al quitar %s no sigue", nombre)
		}
	}
	// Pero si estaba en pausa, en pausa se queda.
	test.Tap(boton)
	p.Runa('b')
	p.Runa('b')
	if uno.suena {
		t.Error("estaba en pausa y ha seguido sola")
	}
	test.Tap(boton)

	p.Ir(1, 0)
	if uno.suena || !uno.cierra || len(*abiertos) != 1 || p.tieneVoz() {
		t.Error("al irse se calla, y la segunda no lleva voz")
	}
	p.Ir(2, 0)
	if len(*abiertos) != 2 || !(*abiertos)[1].suena {
		t.Fatal("la tercera no suena")
	}
	(*abiertos)[1].acabar()
	if p.voz.queda() || p.mandos.voz.icono != iconos.EdVolumen {
		t.Error("ha acabado y sigue diciendo que suena")
	}
	p.mandos.voz.alPulsar()
	if !(*abiertos)[1].suena {
		t.Error("acabada, su botón la vuelve a poner")
	}
	p.terminar()
	if !(*abiertos)[1].cierra {
		t.Error("al salir sigue sonando")
	}
}

// Avanzando sola, de una diapositiva con voz no se va hasta que la voz acaba, tarde lo que
// tarde. Pasando a mano, sí.
func TestElAvanceEsperaALaNarracion(t *testing.T) {
	p, _, abiertos, _ := conVoz(t)
	var pendiente func()
	p.Programar = func(_ time.Duration, f func()) func() { pendiente = f; return func() { pendiente = nil } }
	p.Avance = TiemposEnsayados
	p.ArmarAvance()
	pendiente()
	if p.Diapo != 0 {
		t.Fatal("ha pasado con la voz a medias")
	}
	(*abiertos)[0].acabar()
	if p.Diapo != 1 {
		t.Fatalf("ha acabado la voz y está en la %d", p.Diapo+1)
	}
	// A mano no espera, y lo que esperaba se olvida.
	p.Ir(0, 0)
	pendiente()
	p.Avanzar(1)
	if p.Diapo != 1 {
		t.Fatal("a mano se pasa cuando se quiere")
	}
	(*abiertos)[1].acabar()
	if p.Diapo != 1 {
		t.Error("la voz de la que se ha dejado ha movido la presentación")
	}
	// En un bucle de segundos fijos, lo mismo.
	p.Avance = 5
	p.Ir(0, 0)
	pendiente()
	if p.Diapo != 0 {
		t.Error("con segundos fijos no ha esperado")
	}
	(*abiertos)[2].acabar()
	if p.Diapo != 1 {
		t.Error("con segundos fijos no ha pasado al acabar")
	}
}

// Las animaciones salen cuando salieron al grabar, y si la voz se para la esperan.
func TestLasAnimacionesSiguenALaNarracion(t *testing.T) {
	p, _, abiertos, _ := conVoz(t)
	d := &p.M.Diapos[0]
	d.Cajas[0].Anims = []Anim{{Tipo: "appear", Orden: 1}, {Tipo: "disappear", Orden: 2}}
	d.Narracion.Pasos = []float64{100, 250}
	var pendiente func()
	var espera time.Duration
	p.Programar = func(d time.Duration, f func()) func() {
		espera, pendiente = d, f
		return func() { pendiente = nil }
	}
	p.Avance = TiemposEnsayados
	p.ArmarAvance()
	voz := (*abiertos)[0]
	for i, paso := range []struct {
		va, quedan time.Duration // dónde va la voz al tocar, y lo que se espera entonces
		en         int
	}{
		{30 * time.Millisecond, 70 * time.Millisecond, 0}, // se ha parado a los 30 ms
		{100 * time.Millisecond, 150 * time.Millisecond, 1},
		{260 * time.Millisecond, 50 * time.Millisecond, 2}, // y luego, lo que quede de la diapositiva
	} {
		voz.va = paso.va
		pendiente()
		if p.Diapo != 0 || p.Paso != paso.en || espera != paso.quedan {
			t.Fatalf("%d: está en %d/%d y espera %v", i, p.Diapo, p.Paso, espera)
		}
	}
	pendiente()
	if p.Diapo != 0 {
		t.Fatal("ha pasado con la voz a medias")
	}
	voz.acabar()
	if p.Diapo != 1 {
		t.Fatal("ha acabado la voz y no ha pasado")
	}
	// Yendo a mano por delante de la voz, la siguiente sale también en su momento.
	p.Ir(0, 0)
	(*abiertos)[1].va = 20 * time.Millisecond
	p.Ir(0, 1)
	if espera != 230*time.Millisecond {
		t.Errorf("la segunda espera %v", espera)
	}
}

// Una voz que no se puede traer lo dice, y no deja la presentación parada.
func TestUnaNarracionQueNoSuenaLoDiceYNoPara(t *testing.T) {
	p, w, _, guardados := conVoz(t)
	clear(guardados)
	_ = os.Remove(p.voz.suena.(*sonidoFalso).ruta)
	var pendiente func()
	p.Programar = func(_ time.Duration, f func()) func() { pendiente = f; return func() { pendiente = nil } }
	p.Avance = TiemposEnsayados
	p.Ir(1, 0)
	p.Ir(0, 0)
	aviso := p.t("slides.narration.playFailed", nil)
	if !p.vozFalla() || !strings.Contains(p.AccessibilityLabel(), aviso) || p.r.aviso.Text != aviso {
		t.Fatal("no dice que la voz no suena")
	}
	guarda(t, "narracion-falla.png", w.Canvas().Capture())
	pendiente()
	if p.Diapo != 1 {
		t.Error("se ha quedado esperando a una voz que no suena")
	}
}

// Un ensayo es sin voz: se cronometra a quien habla.
func TestEnsayandoNoSuenaNada(t *testing.T) {
	sinTic(t)
	p, _, abiertos, _ := conVoz(t)
	p.Ensayar(nil)
	p.voz.empezar()
	if (*abiertos)[0].suena || len(*abiertos) != 1 || p.tieneVoz() {
		t.Error("en el ensayo suena la narración")
	}
	p.terminar()
}

// Lo que se guarda en la diapositiva no se cree sin mirarlo.
func TestNarracionDe(t *testing.T) {
	id := strings.Repeat("ab", 32)
	for crudo, vale := range map[string]bool{
		`{"media":"` + id + `","type":"audio/mp4","ms":1500.4}`: true,
		`{"media":"` + id + `","type":"audio/mp4"}`:             true,
		`{"media":"` + id + `","type":"video/mp4","ms":1}`:      false,
		`{"media":"../` + id + `","type":"audio/mp4"}`:          false,
		`{"media":"","type":"audio/mp4"}`:                       false,
	} {
		m, err := Leer([]byte(`{"slides":[{"id":"a","boxes":[],"narration":` + crudo + `}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if n, ok := NarracionDe(m.Diapos[0]); ok != vale || (ok && n.MS != nil && *n.MS != 1500) {
			t.Errorf("%s: %+v %v", crudo, n, ok)
		}
	}
}

// Quitarla se lleva el tiempo que daba la voz, pero no uno puesto a mano.
func TestQuitarLaNarracion(t *testing.T) {
	e, _, _ := montar(t, fmt.Sprintf(`{"slides":[{"id":"a","boxes":[],"advance":1.5,"narration":{"media":%q,"type":"audio/mp4","ms":1520}},`+
		`{"id":"b","boxes":[],"advance":9,"narration":{"media":%q,"type":"audio/mp4","ms":1520}}]}`,
		strings.Repeat("a", 64), strings.Repeat("b", 64)))
	if e.ctx.SoloLectura {
		t.Fatal("una presentación narrada se abre en solo lectura")
	}
	e.abajo = abajoAnim
	e.recomponer()
	quitar := func() {
		t.Helper()
		for _, b := range buscar[*ui.Boton](e.panel) {
			if b.Texto == e.t("slides.narration.remove") {
				test.Tap(b)
				return
			}
		}
		t.Fatal("no hay con qué quitar la narración")
	}
	quitar()
	if d := e.m.Diapos[0]; d.Narracion != nil || d.Avance != nil {
		t.Errorf("queda %s", comoJSON(d))
	}
	e.Elegir(1)
	quitar()
	if d := e.m.Diapos[1]; d.Narracion != nil || d.Avance == nil || *d.Avance != 9 {
		t.Errorf("el tiempo puesto a mano no se toca: %s", comoJSON(d))
	}
	e.Deshacer(false)
	if e.m.Diapos[1].Narracion == nil {
		t.Error("deshacer no la devuelve")
	}
}

// Las diapositivas reutilizadas traen su voz a este documento; la que no se puede traer entra
// sin ella y se dice.
func TestReutilizarTraeLaVoz(t *testing.T) {
	a, b := unWAV(t, 200), unWAV(t, 400)
	otra, err := Leer(fmt.Appendf(nil, `{"slides":[{"id":"a","boxes":[],"advance":0.2,"narration":{"media":%q,"type":"audio/wav","ms":200}},`+
		`{"id":"b","boxes":[],"narration":{"media":%q,"type":"audio/wav","ms":400}},{"id":"c","boxes":[]}]}`, a.ID, b.ID))
	if err != nil {
		t.Fatal(err)
	}
	e, _, _ := montar(t, `{"slides":[{"id":"x","boxes":[]}]}`)
	e.Lanzar = func(f func()) { f() }
	guardados := map[string]bool{}
	e.Medios = &Medios{Guardar: func(_ context.Context, m model.Medio) error {
		if m.ID == b.ID {
			return errors.New("no cabe")
		}
		guardados[m.ID] = true
		return nil
	}}
	e.ReutilizarDiapositivas()
	d := e.reutiliza
	d.leer(func(context.Context) (presentacionLeida, error) {
		return presentacionLeida{titulo: "Otra", contenido: comoJSON(otra), medios: mediosDeFichero([]model.Medio{a, b})}, nil
	})
	d.traer([]int{0, 1, 2})
	if len(e.m.Diapos) != 4 || d.dlg.Abierto() {
		t.Fatalf("hay %d diapositivas", len(e.m.Diapos))
	}
	if n, ok := NarracionDe(e.m.Diapos[1]); !ok || n.Medio != a.ID || !guardados[a.ID] {
		t.Error("la primera no trae su voz")
	}
	if _, ok := NarracionDe(e.m.Diapos[2]); ok {
		t.Error("la segunda cita una voz que este documento no tiene")
	}
	if n := len(e.avisos.Avisos()); n != 1 {
		t.Errorf("hay %d avisos", n)
	}
}

// La miniatura de una diapositiva con voz lo enseña y lo dice.
func TestLaMiniaturaDiceQueLlevaVoz(t *testing.T) {
	e, _, w := montar(t, fmt.Sprintf(`{"slides":[{"id":"a","boxes":[],"narration":{"media":%q,"type":"audio/mp4","ms":1520}},{"id":"b","boxes":[]}]}`, strings.Repeat("a", 64)))
	con, sin := e.carril.pila.Objects[0].(*Miniatura), e.carril.pila.Objects[1].(*Miniatura)
	if !strings.Contains(con.AccessibilityLabel(), e.t("slides.narration.has")) || strings.Contains(sin.AccessibilityLabel(), e.t("slides.narration.has")) {
		t.Errorf("dicen %q y %q", con.AccessibilityLabel(), sin.AccessibilityLabel())
	}
	guarda(t, "narracion-carril.png", w.Canvas().Capture())
}

// El sonido de verdad se abre en pausa y dice lo que dura; no se pone a sonar aquí, que saldría
// por el altavoz de quien lanza las pruebas.
func TestAbrirSonido(t *testing.T) {
	webm := filepath.Join("..", "video", "testdata", "dos-segundos.webm")
	casos := map[string]time.Duration{webm: 2 * time.Second}
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		wav := filepath.Join(t.TempDir(), "voz.wav")
		if err := os.WriteFile(wav, unWAV(t, 700).Data, 0o600); err != nil {
			t.Fatal(err)
		}
		casos[wav] = 700 * time.Millisecond
	}
	for ruta, dura := range casos {
		s, err := abrirSonido(ruta, func() {})
		if err != nil {
			t.Errorf("%s: %v", ruta, err)
			continue
		}
		if d := s.Duracion(); !s.Pausado() || d < dura-50*time.Millisecond || d > dura+100*time.Millisecond {
			t.Errorf("%s dura %v y se abre en pausa: %v", ruta, d, s.Pausado())
		}
		s.Cerrar()
		s.Cerrar()
	}
	if _, err := abrirSonido(filepath.Join("testdata", "no-existe.m4a"), func() {}); err == nil {
		t.Error("abre un fichero que no está")
	}
}
