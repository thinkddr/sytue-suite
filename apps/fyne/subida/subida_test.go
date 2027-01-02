// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subida

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func TestMain(m *testing.M) {
	test.NewApp().Settings().SetTheme(tema.Sytue{})
	tema.SistemaDeLosGuardianes()
	os.Exit(m.Run())
}

// equipo es lo guardado sin cuenta en una prueba: cada nombre, con cómo acaba.
type equipo struct {
	cosas map[string]func(context.Context) error
	orden []string

	copiadas atomic.Int32
	cerrados atomic.Int32
	recargas int
	abiertos atomic.Int32
}

func (q *equipo) lote() *subir.Lote {
	q.abiertos.Add(1)
	l := &subir.Lote{Cerrar: func() { q.cerrados.Add(1) }}
	for _, n := range q.orden {
		l.Elementos = append(l.Elementos, subir.Elemento{Clave: n, Nombre: n, Subir: func(ctx context.Context, _ *subir.Memoria) (subir.Resultado, error) {
			if f := q.cosas[n]; f != nil {
				if err := f(ctx); err != nil {
					return subir.Resultado{}, err
				}
			}
			q.copiadas.Add(1)
			return subir.Resultado{Destino: "alla-" + n}, nil
		}})
	}
	return l
}

// ofrecer monta una ventana y hace la oferta de esa app.
func ofrecer(t *testing.T, producto string, q *equipo, cambiar ...func(*Oferta)) (fyne.Window, Oferta, context.CancelFunc) {
	t.Helper()
	antes := espacioSinCuenta
	espacioSinCuenta = func(fyne.App) (*espacio.Espacio, error) { return &espacio.Espacio{ID: "aqui"}, nil }
	t.Cleanup(func() { espacioSinCuenta = antes })
	w := fyne.CurrentApp().NewWindow("")
	w.SetContent(container.NewStack())
	w.Resize(fyne.NewSize(900, 700))
	t.Cleanup(w.Close)
	vida, salir := context.WithCancel(t.Context())
	t.Cleanup(salir)
	o := Oferta{
		App: fyne.CurrentApp(), Ventana: w, Idioma: "es", Producto: producto, Vida: vida,
		Alcance:  storage.Scope{Tenant: "org", Subject: "ana", Product: producto},
		Abrir:    func(context.Context, *espacio.Espacio) (*subir.Lote, error) { return q.lote(), nil },
		AlCopiar: func() { q.recargas++ },
	}
	for _, f := range cambiar {
		f(&o)
	}
	return w, o, salir
}

func casa(t *testing.T) {
	t.Helper()
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(d, ".config"))
}

func esperar(t *testing.T, que string, si func() bool) {
	t.Helper()
	for fin := time.Now().Add(5 * time.Second); time.Now().Before(fin); time.Sleep(5 * time.Millisecond) {
		if enUI(si) {
			return
		}
	}
	t.Fatalf("no ha pasado: %s", que)
}

// enUI mira algo en el hilo de la interfaz, que es donde cambia.
func enUI(si func() bool) (ok bool) {
	fyne.DoAndWait(func() { ok = si() })
	return ok
}

// dicho es todo lo que se lee encima de la ventana.
func dicho(w fyne.Window) string {
	var out []string
	for _, o := range w.Canvas().Overlays().List() {
		for _, x := range test.LaidOutObjects(o) {
			if p, ok := x.(*ui.Parrafo); ok {
				out = append(out, p.Texto)
			}
		}
	}
	return strings.Join(out, "\n")
}

func boton(w fyne.Window, clave string) *ui.Boton {
	for _, o := range w.Canvas().Overlays().List() {
		for _, x := range test.LaidOutObjects(o) {
			if b, ok := x.(*ui.Boton); ok && b.Texto == Texto("es", clave) {
				return b
			}
		}
	}
	return nil
}

func pulsar(t *testing.T, w fyne.Window, clave string) {
	t.Helper()
	esperar(t, "el botón «"+Texto("es", clave)+"»", func() bool { return boton(w, clave) != nil })
	fyne.DoAndWait(func() { test.Tap(boton(w, clave)) })
}

func enElMenu(producto string) func() bool {
	return func() bool { return ui.AccionEnMenuDeCuenta(producto) != nil }
}

// TestSePreguntaYSeCopia: nada se copia hasta que la persona dice que sí; luego se dice
// cuánto, se vuelve a leer lo que se ve, se quita la entrada del menú, y la próxima vez no se
// ofrece otra vez.
func TestSePreguntaYSeCopia(t *testing.T) {
	casa(t)
	q := &equipo{orden: []string{"uno", "dos"}}
	w, o, _ := ofrecer(t, "contacts", q)
	Ofrecer(o)
	esperar(t, "la pregunta", func() bool { return strings.Contains(dicho(w), "Por copiar: 2") })
	if q.copiadas.Load() != 0 || !enUI(enElMenu("contacts")) {
		t.Error("ha copiado sin preguntar, o no está en el menú")
	}
	pulsar(t, w, "copiar")
	esperar(t, "el resultado", func() bool { return strings.Contains(dicho(w), "Copiado a tu cuenta: 2") })
	if q.recargas != 1 || enUI(enElMenu("contacts")) || boton(w, "reintentar") != nil {
		t.Errorf("recargas %d; menú %t", q.recargas, enUI(enElMenu("contacts")))
	}
	pulsar(t, w, "cerrar")
	esperar(t, "que se cierren los almacenes", func() bool { return q.cerrados.Load() == q.abiertos.Load() })

	Ofrecer(o)
	esperar(t, "que se mire otra vez", func() bool { return q.cerrados.Load() == 2 })
	if enUI(enElMenu("contacts")) || dicho(w) != "" {
		t.Error("lo vuelve a ofrecer")
	}
}

// TestAhoraNo: no se vuelve a preguntar por lo mismo, pero sigue en el menú de la cuenta, y
// desde él se copia. Con algo nuevo se pregunta otra vez.
func TestAhoraNo(t *testing.T) {
	casa(t)
	q := &equipo{orden: []string{"uno"}}
	w, o, _ := ofrecer(t, "notes", q)
	Ofrecer(o)
	pulsar(t, w, "ahora_no")
	esperar(t, "que se cierre", func() bool { return dicho(w) == "" && q.cerrados.Load() == 1 })

	Ofrecer(o)
	esperar(t, "que se mire otra vez", func() bool { return q.cerrados.Load() == 2 })
	if dicho(w) != "" || !enUI(enElMenu("notes")) {
		t.Errorf("pregunta otra vez, o no está en el menú: %q", dicho(w))
	}
	fyne.DoAndWait(ui.AccionEnMenuDeCuenta("notes"))
	esperar(t, "la pregunta desde el menú", func() bool { return boton(w, "copiar") != nil })
	pulsar(t, w, "ahora_no")

	q.orden = append(q.orden, "nuevo")
	Ofrecer(o)
	esperar(t, "que pregunte por lo nuevo", func() bool { return strings.Contains(dicho(w), "Por copiar: 2") })
}

// TestSeCancelaYSeSigueUsandoLaApp: el progreso se puede cerrar sin parar la copia, el menú lo
// vuelve a enseñar, y cancelar deja lo que falte para otra vez.
func TestSeCancelaYSeSigueUsandoLaApp(t *testing.T) {
	casa(t)
	parado := func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	q := &equipo{orden: []string{"uno", "dos", "tres"}, cosas: map[string]func(context.Context) error{"dos": parado}}
	w, o, _ := ofrecer(t, "drive", q)
	Ofrecer(o)
	pulsar(t, w, "copiar")
	esperar(t, "por dónde va", func() bool { return strings.Contains(dicho(w), "1 de 3") })
	pulsar(t, w, "seguir")
	if enUI(func() bool { return w.Canvas().Overlays().Top() != nil }) || q.cerrados.Load() != 0 {
		t.Fatal("no deja seguir usando la app, o se ha parado")
	}
	fyne.DoAndWait(ui.AccionEnMenuDeCuenta("drive"))
	esperar(t, "por dónde va, otra vez", func() bool { return strings.Contains(dicho(w), "1 de 3") })
	pulsar(t, w, "cancelar")
	esperar(t, "el resultado", func() bool { return strings.Contains(dicho(w), "Copiado a tu cuenta: 1") })
	if d := dicho(w); !strings.Contains(d, "Queda por copiar: 2") || strings.Contains(d, Texto("es", "fallo")) {
		t.Errorf("dice %q", d)
	}
	if !enUI(enElMenu("drive")) {
		t.Error("queda algo y no está en el menú")
	}
	q.cosas = nil
	pulsar(t, w, "reintentar")
	pulsar(t, w, "copiar")
	esperar(t, "lo que faltaba", func() bool { return strings.Contains(dicho(w), "Copiado a tu cuenta: 2") })
	if q.copiadas.Load() != 3 {
		t.Errorf("se han copiado %d", q.copiadas.Load())
	}
}

// TestLoQueNoSePuedeCopiarSeDice con su nombre y por qué.
func TestLoQueNoSePuedeCopiarSeDice(t *testing.T) {
	casa(t)
	sinRed := &url.Error{Op: "Post", URL: "https://x", Err: &net.OpError{Op: "dial", Err: errors.New("no hay ruta")}}
	for _, c := range []struct {
		por  error
		dice string
	}{
		{&api.Error{Status: http.StatusBadRequest}, "No se ha podido copiar: 2"},
		{&api.Error{Status: http.StatusInsufficientStorage}, Texto("es", "sitio")},
		{sinRed, Texto("es", "parado")},
	} {
		falla := func(context.Context) error { return c.por }
		q := &equipo{orden: []string{"uno", "dos"}, cosas: map[string]func(context.Context) error{"uno": falla, "dos": falla}}
		w, o, salir := ofrecer(t, "bases", q)
		Ofrecer(o)
		pulsar(t, w, "copiar")
		esperar(t, c.dice, func() bool { return strings.Contains(dicho(w), c.dice) })
		if d := dicho(w); !strings.Contains(d, "• uno") || q.recargas != 0 || !enUI(enElMenu("bases")) {
			t.Errorf("%v: dice %q", c.por, d)
		}
		salir()
		esperar(t, "que se retire del menú al salir de la cuenta", func() bool { return ui.AccionEnMenuDeCuenta("bases") == nil })
	}
}

// TestNoSeInterrumpe: con otra cosa delante, o con otra app al frente, no se pregunta; queda en
// el menú.
func TestNoSeInterrumpe(t *testing.T) {
	casa(t)
	q := &equipo{orden: []string{"uno"}}
	w, o, _ := ofrecer(t, "cast", q)
	fyne.DoAndWait(func() { ui.NuevoDialogo("Otra cosa", ui.NuevoVacio("", "")).Mostrar(w.Canvas()) })
	Ofrecer(o)
	esperar(t, "que se mire", func() bool { return q.cerrados.Load() == 1 })
	detras, p, _ := ofrecer(t, "photos", q, func(o *Oferta) { o.AlFrente = func() bool { return false } })
	Ofrecer(p)
	esperar(t, "que se mire", func() bool { return q.cerrados.Load() == 2 })
	if boton(w, "copiar") != nil || boton(detras, "copiar") != nil {
		t.Error("se pone encima de lo que se está haciendo")
	}
	if !enUI(enElMenu("cast")) || !enUI(enElMenu("photos")) {
		t.Error("no queda en el menú")
	}
}

// TestAlSalirDeLaCuentaSeRetira: la pregunta que nadie ha contestado se va con ella.
func TestAlSalirDeLaCuentaSeRetira(t *testing.T) {
	casa(t)
	q := &equipo{orden: []string{"uno"}}
	w, o, salir := ofrecer(t, "calendar", q)
	Ofrecer(o)
	esperar(t, "la pregunta", func() bool { return boton(w, "copiar") != nil })
	salir()
	esperar(t, "que se retire", func() bool {
		return w.Canvas().Overlays().Top() == nil && ui.AccionEnMenuDeCuenta("calendar") == nil && q.cerrados.Load() == 1
	})
}

// TestSinNadaGuardadoNoSeNota: quien nunca usó la app sin cuenta no ve nada, ni se crea nada.
func TestSinNadaGuardadoNoSeNota(t *testing.T) {
	casa(t)
	miradas := atomic.Int32{}
	w, o, _ := ofrecer(t, "sheets", &equipo{}, func(o *Oferta) {
		o.Abrir = func(context.Context, *espacio.Espacio) (*subir.Lote, error) { miradas.Add(1); return nil, nil } //nolint:nilnil // nunca se usó
	})
	Ofrecer(o)
	esperar(t, "que se mire", func() bool { return miradas.Load() == 1 })
	espacioSinCuenta = func(fyne.App) (*espacio.Espacio, error) { miradas.Add(1); return nil, nil } //nolint:nilnil // no hay espacio
	Ofrecer(o)
	esperar(t, "que se mire", func() bool { return miradas.Load() == 2 })
	time.Sleep(20 * time.Millisecond)
	if enUI(enElMenu("sheets")) || dicho(w) != "" {
		t.Error("ofrece copiar nada")
	}
	if hay, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "*", "subido")); len(hay) != 0 {
		t.Errorf("ha creado %v", hay)
	}
}

func TestLosTextosEstanEnTodosLosIdiomas(t *testing.T) {
	for _, f := range propiosSubida.Faltan() {
		t.Error(f)
	}
}

// TestTodaAppSinCuentaOfreceCopiar: la app conectada que también trabaja sin cuenta ofrece
// copiar lo de aquí. Las que no, están dichas con su porqué.
//
// VISTO EN ROJO (2026-12-29) quitando la oferta de secciones/bases.
func TestTodaAppSinCuentaOfreceCopiar(t *testing.T) {
	no := map[string]string{
		"hub":   "no guarda nada suyo",
		"mail":  "el correo vive en sus cuentas",
		"rooms": "las notas propias perderían su fecha",
		"erp":   "una factura emitida no se vuelve a emitir",
	}
	vistas := 0
	for _, patron := range []string{"../secciones/*", "../cmd/*"} {
		dirs, err := filepath.Glob(patron)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range dirs {
			codigo := fuente(t, d)
			if !strings.Contains(codigo, "SinCuenta:") && !strings.Contains(codigo, "sincuenta.Correr(") {
				continue
			}
			vistas++
			app := filepath.Base(d)
			_, exenta := no[app]
			if ofrece := strings.Contains(codigo, "subida.Ofrecer("); ofrece == exenta {
				t.Errorf("%s: ofrece copiar %t; ¿falta la oferta, o su porqué aquí?", d, ofrece)
			}
		}
	}
	if vistas < 13 {
		t.Errorf("solo se han visto %d apps que trabajen sin cuenta", vistas)
	}
}

func fuente(t *testing.T, dir string) string {
	t.Helper()
	fs, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fs = slices.DeleteFunc(fs, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
	var b strings.Builder
	for _, f := range fs {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(raw)
	}
	return b.String()
}
