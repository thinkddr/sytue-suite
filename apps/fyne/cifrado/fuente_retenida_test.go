// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetest "fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

type bancoRetenida struct {
	t  *testing.T
	f  *fuenteRetenida
	ui chan func()
}

func nuevaBancoRetenida(t *testing.T, cfg FuenteRetenidaConfig) *bancoRetenida {
	t.Helper()
	fynetest.NewTempApp(t)
	cfg.Translate = func(k string) string { return k }
	b := &bancoRetenida{t: t, ui: make(chan func(), 4)}
	b.f = &fuenteRetenida{cfg: cfg, raiz: container.NewStack(), dispatch: func(f func()) { b.ui <- f }}
	b.f.pintar()
	return b
}

func (b *bancoRetenida) vacio() *ui.Vacio {
	b.t.Helper()
	v, ok := b.f.raiz.Objects[0].(*ui.Vacio)
	if !ok {
		b.t.Fatalf("la vista enseña %T", b.f.raiz.Objects[0])
	}
	return v
}

// partes son la casilla, el botón de soltar y, si lo hay, el aviso de fallo.
func (b *bancoRetenida) partes() (*ui.Eleccion, *ui.Boton, *ui.Parrafo) {
	b.t.Helper()
	accion, ok := b.vacio().Accion.(*fyne.Container)
	if !ok || len(accion.Objects) < 2 {
		b.t.Fatalf("sin casilla y botón: %#v", b.vacio().Accion)
	}
	casilla := accion.Objects[0].(*ui.Eleccion)
	boton := accion.Objects[1].(*fyne.Container).Objects[0].(*ui.Boton)
	var fallo *ui.Parrafo
	if len(accion.Objects) > 2 {
		fallo = accion.Objects[2].(*ui.Parrafo)
	}
	return casilla, boton, fallo
}

func (b *bancoRetenida) esperar() {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
	case <-time.After(5 * time.Second):
		b.t.Fatal("soltar no volvió")
	}
}

// Una fuente que se está construyendo no se puede soltar: lo dice y deja volver a mirar.
//
// VISTO EN ROJO (2026-12-06) tratándola como las demás: «dice "vault.retiredBody
// vault.releaseSignIn"».
func TestFuenteRetenidaConstruyendoseNoOfreceSoltar(t *testing.T) {
	reintentos := 0
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{
		Modo: FuenteConstruyendose, Reintentar: func() { reintentos++ },
		Soltar: func(context.Context) error { t.Fatal("soltó una fuente que se está construyendo"); return nil },
	})
	v := b.vacio()
	if v.Descripcion != "vault.releaseBuilding" {
		t.Fatalf("dice %q", v.Descripcion)
	}
	boton, ok := v.Accion.(*ui.Boton)
	if !ok {
		t.Fatalf("la acción es %T", v.Accion)
	}
	fynetest.Tap(boton)
	if reintentos != 1 {
		t.Fatal("«Reintentar» no vuelve a leer el modo")
	}
}

// Sin Soltar (One, la libreta de Mail) no hay botón de soltar: dice dónde se hace.
//
// VISTO EN ROJO (2026-12-06) sin el caso propio: decía «vault.retiredBody
// vault.releaseSignIn» con la casilla y el botón de soltar como acción.
func TestFuenteRetenidaSinSoltarDiceDonde(t *testing.T) {
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "frozen"})
	if v := b.vacio(); v.Descripcion != "vault.releaseElsewhere" {
		t.Fatalf("dice %q", v.Descripcion)
	}
	if _, soltar := b.vacio().Accion.(*fyne.Container); soltar {
		t.Fatal("ofrece soltar aquí")
	}
}

// Y, como dice que se suelta en otra app, deja volver a mirar: quien lo ha hecho allí
// no tiene que cerrar esta del todo para que se entere.
//
// VISTO EN ROJO (2026-12-06): «la acción es <nil>».
func TestFuenteRetenidaSinSoltarDejaVolverAMirar(t *testing.T) {
	reintentos := 0
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "frozen", Reintentar: func() { reintentos++ }})
	boton, ok := b.vacio().Accion.(*ui.Boton)
	if !ok {
		t.Fatalf("la acción es %T", b.vacio().Accion)
	}
	fynetest.Tap(boton)
	if reintentos != 1 {
		t.Fatal("«Reintentar» no vuelve a leer el modo")
	}
}

// Soltar pide la casilla antes del botón, manda UNA petición aunque se pulse dos veces
// y, si falla, lo dice y deja intentarlo otra vez.
//
// VISTO EN ROJO (2026-12-06), cada parte con su inversión:
//   - el botón sin esperar a la casilla: «el botón de soltar responde sin la casilla»;
//   - sin lo que frena el segundo clic (el botón inerte mientras tanto y la guarda de
//     soltar; quitar solo la guarda no basta, porque el botón ya está inerte): «2
//     peticiones por dos clics»;
//   - sin apuntar el fallo: «el fallo no se dice o no deja volver a intentarlo».
func TestFuenteRetenidaSoltarPideConfirmarYAvisaDelFallo(t *testing.T) {
	var llamadas atomic.Int32
	respuesta := make(chan error, 2)
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "private", Soltar: func(context.Context) error {
		llamadas.Add(1)
		return <-respuesta
	}})
	if v := b.vacio(); v.Descripcion != "vault.retiredBody vault.releaseSignIn" {
		t.Fatalf("dice %q", v.Descripcion)
	}
	casilla, boton, fallo := b.partes()
	if !boton.Inerte || fallo != nil {
		t.Fatal("el botón de soltar responde sin la casilla")
	}
	b.f.soltar()
	if llamadas.Load() != 0 {
		t.Fatal("soltó sin marcar la casilla")
	}
	fynetest.Tap(casilla)
	if _, boton, _ = b.partes(); boton.Inerte {
		t.Fatal("marcada la casilla, el botón sigue inerte")
	}
	fynetest.Tap(boton)
	// Mientras la petición está en marcha, otro clic no manda otra.
	_, boton, _ = b.partes()
	fynetest.Tap(boton)
	respuesta <- errors.New("sin red")
	b.esperar()
	if n := llamadas.Load(); n != 1 {
		t.Fatalf("%d peticiones por dos clics", n)
	}
	casilla, boton, fallo = b.partes()
	if fallo == nil || fallo.Texto != "vault.releaseFailed" || boton.Inerte || !casilla.Marcada {
		t.Fatal("el fallo no se dice o no deja volver a intentarlo")
	}
	fynetest.Tap(boton)
	respuesta <- nil
	b.esperar()
	if n := llamadas.Load(); n != 2 {
		t.Fatalf("el segundo intento no salió (%d)", n)
	}
}

// Si una fusión tiene cerrada la organización (api.ErrFusionEnCurso), no se soltó nada
// y no es culpa de nadie: lo dice con vault.releaseMerging en el tono de un aviso, no
// con vault.releaseFailed en rojo, y no repite solo; el botón queda para cuando acabe.
//
// VISTO EN ROJO (2026-12-13): sin distinguirla, «no dice que se está fusionando»
// (decía vault.releaseFailed con la tinta de danger-text); y con el texto bueno en
// danger-text, «la fusión sale en el tono de un error».
func TestFuenteRetenidaDuranteUnaFusionLoDiceSinError(t *testing.T) {
	var llamadas atomic.Int32
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "frozen", Soltar: func(context.Context) error {
		llamadas.Add(1)
		return fmt.Errorf("soltar: %w", api.ErrFusionEnCurso)
	}})
	casilla, boton, _ := b.partes()
	fynetest.Tap(casilla)
	fynetest.Tap(boton)
	b.esperar()
	casilla, boton, aviso := b.partes()
	if aviso == nil || aviso.Texto != "vault.releaseMerging" {
		t.Fatalf("no dice que se está fusionando: %#v", aviso)
	}
	variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if aviso.Tinta != tema.Color("text-muted", variante) {
		t.Fatal("la fusión sale en el tono de un error")
	}
	if boton.Inerte || !casilla.Marcada {
		t.Fatal("no deja volver a intentarlo cuando acabe")
	}
	select {
	case f := <-b.ui:
		f()
		t.Fatal("repitió solo")
	case <-time.After(50 * time.Millisecond):
	}
	if n := llamadas.Load(); n != 1 {
		t.Fatalf("%d peticiones por un clic", n)
	}
}

// atajoEn busca en lo que enseña `o` el botón que dice `etiqueta`.
func atajoEn(o fyne.CanvasObject, etiqueta string) *ui.Boton {
	switch v := o.(type) {
	case *ui.Boton:
		if v.Texto == etiqueta {
			return v
		}
	case *ui.Vacio:
		for _, accion := range []fyne.CanvasObject{v.Accion, v.AccionSecundaria} {
			if b := atajoEn(accion, etiqueta); b != nil {
				return b
			}
		}
	case *fyne.Container:
		for _, hijo := range v.Objects {
			if b := atajoEn(hijo, etiqueta); b != nil {
				return b
			}
		}
	}
	return nil
}

// Lo que no depende de los datos retenidos (en el Hub, «Mi cuenta» y «Tus datos») sale
// en los tres casos de la vista, debajo de la salida, y no suelta nada: tampoco
// mientras «Soltar» está en marcha, cuando sigue respondiendo.
//
// VISTO EN ROJO (2026-12-07) con el campo sin pintar: «building: no encuentra el
// atajo».
//
// Sin atajos la vista no cambia de forma, y lo vigilan las cuatro de arriba. VISTO EN
// ROJO (2026-12-07), envolviendo la acción también sin atajos: «la acción es
// *fyne.Container» y «ofrece soltar aquí».
func TestFuenteRetenidaEnseñaLosAtajosSinSoltarNada(t *testing.T) {
	for _, c := range []struct {
		nombre string
		modo   string
		soltar bool
	}{
		{"building", FuenteConstruyendose, true},
		{"frozen sin Soltar", "frozen", false},
		{"frozen con Soltar", "frozen", true},
	} {
		var abiertos, soltadas atomic.Int32
		cfg := FuenteRetenidaConfig{
			Modo: c.modo, Reintentar: func() {},
			Atajos: []AtajoRetenida{{Etiqueta: "Tus datos", Abrir: func() { abiertos.Add(1) }}},
		}
		if c.soltar {
			cfg.Soltar = func(context.Context) error { soltadas.Add(1); return nil }
		}
		b := nuevaBancoRetenida(t, cfg)
		atajo := atajoEn(b.vacio(), "Tus datos")
		if atajo == nil {
			t.Fatalf("%s: no encuentra el atajo", c.nombre)
		}
		fynetest.Tap(atajo)
		if abiertos.Load() != 1 || soltadas.Load() != 0 {
			t.Fatalf("%s: el atajo abrió %d veces y soltó %d", c.nombre, abiertos.Load(), soltadas.Load())
		}
	}

	// Con «Soltar» en marcha el atajo sigue respondiendo, y no manda otra petición.
	var abiertos, soltadas atomic.Int32
	respuesta := make(chan error, 1)
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{
		Modo:   "frozen",
		Soltar: func(context.Context) error { soltadas.Add(1); return <-respuesta },
		Atajos: []AtajoRetenida{{Etiqueta: "Tus datos", Abrir: func() { abiertos.Add(1) }}},
	})
	b.f.marcada = true
	b.f.soltar()
	if !b.f.ocupada {
		t.Fatal("soltar no está en marcha")
	}
	atajo := atajoEn(b.vacio(), "Tus datos")
	if atajo == nil || atajo.Inerte {
		t.Fatal("con «Soltar» en marcha el atajo no está o no responde")
	}
	fynetest.Tap(atajo)
	respuesta <- nil
	b.esperar()
	if abiertos.Load() != 1 || soltadas.Load() != 1 {
		t.Fatalf("con «Soltar» en marcha el atajo abrió %d veces y se soltó %d", abiertos.Load(), soltadas.Load())
	}
}

// En un teléfono, los atajos no mueven lo que ya cabía sin ellos: la casilla de
// «Entiendo…», con su rótulo largo, y el aviso de fallo siguen donde estaban, dentro de
// los 360 de ancho, y los botones de los atajos tampoco se salen.
//
// VISTO EN ROJO (2026-12-07) con la acción dentro de container.NewCenter, y también
// quitando a mano el Tope de ui.Columna: «la casilla se sale de la pantalla: de -23.6 a
// 383.6 en 360», «los atajos movieron la casilla: de [24 336] a [-23.640625
// 383.64062]» y lo mismo el aviso de fallo.
func TestFuenteRetenidaConAtajosCabeEnUnTelefono(t *testing.T) {
	const ancho = 360
	// colocar pinta la fuente con la casilla de verdad y el fallo, en un teléfono, y
	// devuelve dónde quedan sus piezas: de qué x a qué x.
	colocar := func(atajos []AtajoRetenida) map[string][2]float32 {
		b := nuevaBancoRetenida(t, FuenteRetenidaConfig{
			Modo: "frozen", Soltar: func(context.Context) error { return nil }, Atajos: atajos,
		})
		// El rótulo de verdad de la casilla, que es lo que la hace más ancha que la
		// pantalla.
		b.f.cfg.Translate = func(k string) string {
			if k == "vault.releaseUnderstood" {
				return "Entiendo que se pierde todo lo escrito después de pasar al cifrado"
			}
			return k
		}
		b.f.fallo = true
		b.f.pintar()
		w := fynetest.NewWindow(b.f.raiz)
		t.Cleanup(w.Close)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(ancho, 900))

		casilla, _, fallo := partesEn(t, b.vacio().Accion)
		piezas := map[string]fyne.CanvasObject{"la casilla": casilla, "el aviso de fallo": fallo}
		for _, a := range atajos {
			piezas["el atajo "+a.Etiqueta] = atajoEn(b.vacio(), a.Etiqueta)
		}
		donde := map[string][2]float32{}
		for nombre, o := range piezas {
			x := fyne.CurrentApp().Driver().AbsolutePositionForObject(o).X
			donde[nombre] = [2]float32{x, x + o.Size().Width}
		}
		return donde
	}
	sin := colocar(nil)
	con := colocar([]AtajoRetenida{{Etiqueta: "Mi cuenta", Abrir: func() {}}, {Etiqueta: "Tus datos", Abrir: func() {}}})
	for nombre, x := range con {
		if x[0] < 0 || x[1] > ancho {
			t.Errorf("%s se sale de la pantalla: de %.1f a %.1f en %d", nombre, x[0], x[1], ancho)
		}
		if antes, ok := sin[nombre]; ok && antes != x {
			t.Errorf("los atajos movieron %s: de %v a %v", nombre, antes, x)
		}
	}
}

// partesEn encuentra, con atajos o sin ellos, la casilla, el botón de soltar y el aviso
// de fallo dentro de la acción del estado vacío.
func partesEn(t *testing.T, o fyne.CanvasObject) (*ui.Eleccion, *ui.Boton, *ui.Parrafo) {
	t.Helper()
	c, ok := o.(*fyne.Container)
	if !ok || len(c.Objects) == 0 {
		t.Fatalf("sin casilla y botón: %#v", o)
	}
	if casilla, ok := c.Objects[0].(*ui.Eleccion); ok {
		var fallo *ui.Parrafo
		if len(c.Objects) > 2 {
			fallo, _ = c.Objects[2].(*ui.Parrafo)
		}
		return casilla, c.Objects[1].(*fyne.Container).Objects[0].(*ui.Boton), fallo
	}
	return partesEn(t, c.Objects[0])
}
