// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"image"
	"net/http"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// altavozFalso es una tarjeta de sonido que no suena.
type altavozFalso struct{}

func (altavozFalso) Abrir(_, _ func([]int16)) (func(), error) { return func() {}, nil }

// salaDeVer es la sala de quien mira, con lo que se ve y si está recuperando la conexión.
type salaDeVer struct {
	salaFalsa
	imagen       image.Image
	reconectando bool
	audios       []llamada.Dispositivo
}

func (s *salaDeVer) Participantes() []llamada.Participante {
	return []llamada.Participante{{Yo: true}, {Identidad: "emisor", Video: s.imagen}}
}
func (s *salaDeVer) Reconectando() bool { return s.reconectando }
func (s *salaDeVer) CambiarAudio(d llamada.Dispositivo) error {
	s.audios = append(s.audios, d)
	return nil
}

// directoAbierto es la página de un directo con la sala de mentira.
type directoAbierto struct {
	*App
	s      *servicioFalso
	vaciar func(string, func() bool)
	salas  []*salaDeVer
	opc    []llamadaOpciones
	// esperas es lo que queda por hacer «al cabo de un rato», y cuánto se pidió esperar.
	esperas []func()
	ratos   []time.Duration
}

func abrirDirecto(t *testing.T) *directoAbierto {
	t.Helper()
	d := &directoAbierto{s: servicioCompleto()}
	d.App, _ = appDePrueba(t, d.s, true)
	d.vaciar = colaDeInterfaz(t, d.App)
	d.Audio = altavozFalso{}
	d.tras = func(r time.Duration, f func()) { d.ratos, d.esperas = append(d.ratos, r), append(d.esperas, f) }
	d.Conectar = func(_, _ string, o llamadaOpciones) (Sala, error) {
		d.salas, d.opc = append(d.salas, &salaDeVer{}), append(d.opc, o)
		return d.salas[len(d.salas)-1], nil
	}
	d.AbrirVideo("v10")
	d.vaciar("la sala", func() bool { return d.sala != nil })
	return d
}

// aviso es lo que se lee sobre el cuadro.
func (d *directoAbierto) aviso() string {
	c, ok := d.visor.aviso.(*fyne.Container)
	if !ok {
		return ""
	}
	for _, o := range c.Objects {
		if p, ok := o.(*ui.Parrafo); ok {
			return p.Texto
		}
	}
	return ""
}

func (d *directoAbierto) lee(t *testing.T, clave string) {
	t.Helper()
	quiero := ""
	if clave != "" {
		quiero = d.v.Traduce(clave)
	}
	d.vaciar(clave+" (se lee «"+d.aviso()+"»)", func() bool { return d.aviso() == quiero })
}

// pasaTodo espera a que pase lo que ya estaba en la cola de la interfaz.
func (d *directoAbierto) pasaTodo() {
	pasado := false
	d.enLaInterfaz(func() { pasado = true })
	d.vaciar("la cola", func() bool { return pasado })
}

// TestElDirectoVuelveTrasUnCorte: un corte de la red NO es que el directo haya terminado:
// se dice que se está reconectando y a los cuatro segundos se entra con un token nuevo.
func TestElDirectoVuelveTrasUnCorte(t *testing.T) {
	d := abrirDirecto(t)
	d.lee(t, "live.waiting")
	d.salas[0].imagen = image.NewRGBA(image.Rect(0, 0, 4, 4))
	d.opc[0].AlFotograma()
	d.lee(t, "")

	// Un corte corto lo arregla LiveKit solo.
	d.salas[0].reconectando = true
	d.opc[0].AlCambiar()
	d.lee(t, "live.reconnecting")
	d.salas[0].reconectando = false
	d.opc[0].AlCambiar()
	d.lee(t, "")

	// Quien emite apaga la cámara: se espera, no se queda la última imagen como si nada.
	d.salas[0].imagen = nil
	d.opc[0].AlCambiar()
	d.lee(t, "live.waiting")

	// La sala se cae entera y, además, un rato sin servicio.
	d.opc[0].AlSalir("desconectado")
	d.lee(t, "live.reconnecting")
	d.vaciar("la espera", func() bool { return len(d.esperas) == 1 })
	d.s.mu.Lock()
	d.s.falla = http.StatusBadGateway
	d.s.mu.Unlock()
	d.esperas[0]()
	d.vaciar("otra espera", func() bool { return len(d.esperas) == 2 })
	if d.aviso() != d.v.Traduce("live.reconnecting") || len(d.salas) != 1 {
		t.Fatalf("sin servicio se lee %q con %d salas", d.aviso(), len(d.salas))
	}
	d.s.mu.Lock()
	d.s.falla = 0
	d.s.mu.Unlock()
	d.esperas[1]()
	d.vaciar("la segunda sala", func() bool { return d.sala != nil && len(d.salas) == 2 })
	d.lee(t, "live.waiting")
	tokens := 0
	for _, p := range d.s.vistas() {
		if strings.Contains(p, "v10/play") {
			tokens++
		}
	}
	if tokens != 2 || d.ratos[0] != 4*time.Second {
		t.Errorf("entra con %d tokens tras %v", tokens, d.ratos)
	}
	// Lo que diga la sala vieja ya no cuenta.
	d.salas[0].imagen = image.NewRGBA(image.Rect(0, 0, 4, 4))
	d.opc[0].AlFotograma()
	d.opc[0].AlSalir("tarde")
	d.pasaTodo()
	if d.sala == nil || d.aviso() != d.v.Traduce("live.waiting") {
		t.Errorf("la sala vieja manda: %q", d.aviso())
	}
}

// TestElDirectoQueTerminaLoDiceElServicio: si la sala se cierra porque ha terminado, se
// dice en el acto, sin la marca «En directo» y sin volver a entrar.
func TestElDirectoQueTerminaLoDiceElServicio(t *testing.T) {
	d := abrirDirecto(t)
	d.s.mu.Lock()
	d.s.directos[0].Status = api.CastStatusEnded
	d.s.mu.Unlock()
	d.opc[0].AlSalir("sala cerrada")
	termino := d.v.Traduce("watch.ended.title")
	d.vaciar("el final", func() bool { return strings.HasPrefix(d.aviso(), termino) })
	if len(d.esperas) != 0 || d.visor.Directo {
		t.Errorf("terminado, %d esperas y «En directo» %v", len(d.esperas), d.visor.Directo)
	}
}

// TestSilenciarElDirecto: el botón del altavoz de un directo calla el directo.
func TestSilenciarElDirecto(t *testing.T) {
	d := abrirDirecto(t)
	d.alternarSilencio()
	d.alternarSilencio()
	d.alternarSilencio()
	if a := d.salas[0].audios; len(a) != 3 || a[0] != nil || a[1] == nil || a[2] != nil || !d.visor.SinSonido {
		t.Fatalf("la sala recibe %v; se dice silenciado %v", a, d.visor.SinSonido)
	}
	// Al volver a entrar sigue como se dejó.
	d.opc[0].AlSalir("desconectado")
	d.vaciar("la espera", func() bool { return len(d.esperas) == 1 })
	d.esperas[0]()
	d.vaciar("la segunda sala", func() bool { return len(d.opc) == 2 && d.sala != nil })
	if d.opc[1].Audio != nil {
		t.Error("al reconectar vuelve a sonar")
	}
}

// TestElDirectoAlFondoNoVuelveSolo: en el teléfono, un corte y la app al fondo: no se entra
// en la sala hasta volver.
func TestElDirectoAlFondoNoVuelveSolo(t *testing.T) {
	d := abrirDirecto(t)
	d.Movil = true
	d.opc[0].AlSalir("desconectado")
	d.vaciar("la espera", func() bool { return len(d.esperas) == 1 })
	d.AlFondo()
	lanzar := d.lanzar
	d.lanzar = func(f func()) { f() } // seguido: si volviera a entrar, se vería ya aquí
	d.esperas[0]()
	for range 4 {
		d.pasaTodo()
	}
	d.lanzar = lanzar
	if len(d.salas) != 1 {
		t.Fatal("entra en la sala con la app al fondo")
	}
	d.AlVolver()
	d.vaciar("la sala al volver", func() bool { return len(d.salas) == 2 && d.sala != nil })
}
