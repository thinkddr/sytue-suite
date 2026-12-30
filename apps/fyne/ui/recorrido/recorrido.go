// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package recorrido es el barrido de una persona impaciente, hecho test: en una ventana
// de pruebas pulsa todo lo pulsable que se ve —y lo que va apareciendo al pulsar—, y
// cada vez que algo se pone encima lo cierra con Escape, como lo haría quien lo ha
// abierto sin querer. Apunta los pánicos y las capas que no se dejan cerrar.
//
// Es lo que el barrido del 2026-09-25 no pudo hacer en las apps reales (sin dbus ni
// llavero en el contenedor, no había sesión): aquí cada app va contra el servicio falso
// de sus propios tests, que es una sesión con datos sin credenciales de nadie.
//
// Solo lo importan tests. No depende de `ui` para no crear un ciclo con sus tests.
package recorrido

import (
	"fmt"
	"image"
	"os"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// Informe es lo que ha pasado en un recorrido.
type Informe struct {
	// Pulsados y Modales cuentan lo que se ha pulsado y lo que, al pulsarlo, puso algo
	// encima.
	Pulsados, Modales int
	// Lista es lo pulsado, en orden, para ver qué se ha cubierto.
	Lista []string
	// Panicos y SinCerrar dicen qué se pulsó, con su texto, para buscarlo.
	Panicos, SinCerrar []string
	// SinPintar es lo que cambió al pulsar sin repintarse (repintado.go); Tapados, lo que
	// se ve y no recibe el toque; SinEfecto, lo que no cambió nada a la vista: puede ser una
	// llamada al servicio o copiar al portapapeles, así que se enseña y no se da por fallo.
	SinPintar, Tapados, SinEfecto []string
	// SinParar es lo que se pinta sin que nada cambie (sinparar.go).
	SinParar []string
}

// ponytail: una sola capa de profundidad. Dentro de un modal no se pulsa nada (enviaría
// formularios a medias); los modales que abren otros se ven cuando se abre el primero
// desde su propio test.

// Recorrer pulsa hasta `tope` cosas de la ventana, sin repetir ninguna. «Una» es su
// tipo, su texto y cuántas iguales van antes: una pantalla que se reconstruye al volver a
// ella trae widgets nuevos, y por puntero se pulsaría la misma pestaña sin fin.
func Recorrer(w fyne.Window, tope int) Informe { return recorrer(w, tope, 0) }

// recorrer mira además la pantalla en las `mirar` primeras pulsaciones.
func recorrer(w fyne.Window, tope, mirar int) Informe {
	c := w.Canvas()
	var inf Informe
	vistos := map[string]bool{}
	inf.sinParar(c, "al abrir")
	if mirar > 0 {
		inf.mirar(c, "al abrir", nil)
	}
	for inf.Pulsados < tope {
		o, tp, clave := siguiente(c.Content(), vistos)
		if o == nil {
			break
		}
		vistos[clave] = true
		inf.Pulsados++
		antes := len(c.Overlays().List())
		que := describir(o)
		inf.Lista = append(inf.Lista, que)
		var era image.Image
		if inf.Pulsados <= mirar {
			asomar(c.Content(), o)
			era = c.Capture()
		}
		if p := pulsar(tp); p != "" {
			inf.Panicos = append(inf.Panicos, que+": "+p)
			quitarEncima(c, antes)
			continue
		}
		inf.sinParar(c, que)
		if inf.Pulsados <= mirar {
			inf.mirar(c, que, era)
		}
		if len(c.Overlays().List()) <= antes {
			continue
		}
		inf.Modales++
		if dentroDeLasCapas() {
			inf.dentro(c, que, clave, antes)
			if len(c.Overlays().List()) <= antes {
				continue
			}
		}
		escape(c)
		if len(c.Overlays().List()) > antes {
			inf.SinCerrar = append(inf.SinCerrar, que+" abre "+nombre(c.Overlays().Top()))
			quitarEncima(c, antes)
		}
	}
	return inf
}

// dentroDeLasCapas: con `SYTUE_REPASO=dentro` se pulsa también lo de dentro de cada diálogo y
// de cada menú, que es donde están los ajustes. No va en la prueba de siempre: manda
// formularios a medias, y el servicio falso de cada app no contesta a todo.
func dentroDeLasCapas() bool { return os.Getenv("SYTUE_REPASO") == "dentro" }

// dentro pulsa lo de la capa de arriba y mira tras cada pulsación. Si algo la cierra, se
// vuelve a abrir desde `clave`, que es quien la abrió.
func (i *Informe) dentro(c fyne.Canvas, abre, clave string, antes int) {
	vistos := map[string]bool{}
	for reabierta := 0; reabierta < 20; {
		if len(c.Overlays().List()) <= antes {
			reabierta++
			tp := conClave(c.Content(), clave)
			if tp == nil || pulsar(tp) != "" || len(c.Overlays().List()) <= antes {
				return
			}
		}
		o, tp, k := siguiente(c.Overlays().Top(), vistos)
		if o == nil {
			return
		}
		vistos[k] = true
		que := abre + " › " + describir(o)
		i.Lista = append(i.Lista, que)
		asomar(c.Overlays().Top(), o)
		era := c.Capture()
		if p := pulsar(tp); p != "" {
			i.Panicos = append(i.Panicos, que+": "+p)
			quitarEncima(c, antes)
			continue
		}
		i.mirar(c, que, era)
		for n := 0; len(c.Overlays().List()) > antes+1 && n < 5; n++ {
			escape(c)
		}
		quitarEncima(c, antes+1)
	}
}

// asomar desplaza lo que contiene a `o` para que se vea: lo que cambia fuera de la vista no
// cambia nada en la captura.
func asomar(raiz, o fyne.CanvasObject) {
	d := fyne.CurrentApp().Driver()
	var ir func(fyne.CanvasObject) bool
	ir = func(p fyne.CanvasObject) bool {
		if p == o {
			return true
		}
		if p == nil || !p.Visible() || !slices.ContainsFunc(hijos(p), ir) {
			return false
		}
		if s, es := p.(*container.Scroll); es && s.Content != nil {
			en := d.AbsolutePositionForObject(o).Subtract(d.AbsolutePositionForObject(s.Content))
			s.ScrollToOffset(fyne.NewPos(max(en.X+o.Size().Width-s.Size().Width, 0), max(en.Y-(s.Size().Height-o.Size().Height)/2, 0)))
			// Desplazarlo a mano avisa y esto no: lo que acompaña al contenido —las reglas de un
			// PDF— se quedaba donde estaba y parecía un fallo de la app.
			if s.OnScrolled != nil {
				s.OnScrolled(s.Offset)
			}
		}
		return true
	}
	ir(raiz)
}

// conClave es el pulsable de esa clave (ver `siguiente`), o nil.
func conClave(raiz fyne.CanvasObject, clave string) (hallado fyne.Tappable) {
	pulsables(raiz, func(_ fyne.CanvasObject, tp fyne.Tappable, k string) {
		if k == clave {
			hallado = tp
		}
	})
	return hallado
}

// apuntar añade a `donde` cada cosa que no estuviera ya, con lo que se había pulsado.
func apuntar(donde *[]string, cosas []string, que string) {
	for _, x := range cosas {
		if !slices.ContainsFunc(*donde, func(y string) bool { return strings.HasPrefix(y, x+" — ") }) {
			*donde = append(*donde, x+" — "+que)
		}
	}
}

func (i *Informe) sinParar(c fyne.Canvas, que string) {
	fyne.DoAndWait(func() { apuntar(&i.SinParar, SinParar(c), que) })
}

// mirar apunta lo que se ve mal tras pulsar `que`. `era` es la pantalla de antes.
func (i *Informe) mirar(c fyne.Canvas, que string, era image.Image) {
	if era != nil && distintos(era, c.Capture()) == nil {
		i.SinEfecto = append(i.SinEfecto, que)
	}
	apuntar(&i.SinPintar, SinRepintar(c), que)
	apuntar(&i.Tapados, Tapados(c), que)
}

// Comprobar recorre la ventana y marca como error cada pánico y cada capa que no se
// cierra con Escape, y lo que se pinta sin parar. `testing.Verbose()` saca además lo pulsado, para ver qué se cubrió.
//
// Con `SYTUE_REPASO=1` mira también la pantalla tras cada pulsación (repintado.go); con
// `SYTUE_REPASO=dentro`, además, pulsa lo de dentro de cada diálogo, y
// `SYTUE_REPASO_TAM=390x844` elige la ventana. Es una herramienta y no parte de la prueba de
// siempre: lo que llega de otra rutina entre dos capturas también se ve distinto, y hay que
// mirar las imágenes (`SYTUE_REPASO_DIR`) para saber si es un fallo.
func Comprobar(t testing.TB, w fyne.Window, tope int) Informe {
	t.Helper()
	if os.Getenv("SYTUE_SOLO_ROTACION") == "1" {
		t.Log("solo rotación: el recorrido de pulsaciones se ejecuta en la validación completa")
		return Informe{}
	}
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		return Retratar(t, w, dir, tope)
	}
	mirar := 0
	if os.Getenv("SYTUE_REPASO") != "" {
		mirar = tope
	}
	var ancho, alto float32
	if n, _ := fmt.Sscanf(os.Getenv("SYTUE_REPASO_TAM"), "%fx%f", &ancho, &alto); n == 2 {
		w.Resize(fyne.NewSize(ancho, alto))
	}
	inf := recorrer(w, tope, mirar)
	t.Log(inf.Resumen())
	if testing.Verbose() {
		t.Log(strings.Join(inf.Lista, " · "))
	}
	if mirar > 0 {
		t.Log("sin efecto a la vista: " + strings.Join(inf.SinEfecto, " · "))
	}
	for _, p := range inf.SinPintar {
		t.Error("cambia sin repintarse: " + p)
	}
	for _, p := range inf.Tapados {
		t.Error("se ve y no recibe el toque: " + p)
	}
	for _, p := range inf.SinParar {
		t.Error("se pinta sin parar: " + p)
	}
	for _, p := range inf.Panicos {
		t.Error("pánico al pulsar " + p)
	}
	for _, m := range inf.SinCerrar {
		t.Error("no se cierra con Escape: " + m)
	}
	return inf
}

// Resumen es el informe en una línea, para el log del test.
func (i Informe) Resumen() string {
	return fmt.Sprintf("%d pulsados, %d modales, %d pánicos, %d sin cerrar",
		i.Pulsados, i.Modales, len(i.Panicos), len(i.SinCerrar))
}

// siguiente es el ÚLTIMO pulsable visible aún sin pulsar, en el orden del árbol: la
// navegación va antes que el contenido, así que con el último se recorre entera la
// pantalla a la que se llega antes de saltar a la siguiente.
func siguiente(raiz fyne.CanvasObject, vistos map[string]bool) (hallado fyne.CanvasObject, pulsable fyne.Tappable, clave string) {
	pulsables(raiz, func(o fyne.CanvasObject, tp fyne.Tappable, k string) {
		if !vistos[k] {
			hallado, pulsable, clave = o, tp, k
		}
	})
	return hallado, pulsable, clave
}

// pulsables recorre los pulsables visibles en el orden del árbol, cada uno con su clave: su
// tipo, su texto y cuántos iguales van antes.
func pulsables(raiz fyne.CanvasObject, cada func(o fyne.CanvasObject, tp fyne.Tappable, clave string)) {
	veces := map[string]int{}
	var ir func(fyne.CanvasObject)
	ir = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		if tp, es := o.(fyne.Tappable); es {
			if d, es := o.(fyne.Disableable); !es || !d.Disabled() {
				k := describir(o)
				veces[k]++
				cada(o, tp, fmt.Sprintf("%s#%d", k, veces[k]))
			}
		}
		for _, h := range hijos(o) {
			ir(h)
		}
	}
	ir(raiz)
}

func hijos(o fyne.CanvasObject) []fyne.CanvasObject {
	switch v := o.(type) {
	case *fyne.Container:
		return v.Objects
	case fyne.Widget:
		return test.WidgetRenderer(v).Objects()
	}
	return nil
}

// pulsar devuelve el pánico, con su primera línea de la app, o "".
func pulsar(o fyne.Tappable) (panico string) {
	defer func() {
		if r := recover(); r != nil {
			panico = fmt.Sprintf("%v @ %s", r, lineaDeLaSuite(string(debug.Stack())))
		}
	}()
	test.Tap(o)
	fyne.DoAndWait(func() {}) // lo que la pulsación dejó encolado
	return ""
}

func lineaDeLaSuite(pila string) string {
	for l := range strings.SplitSeq(pila, "\n") {
		l = strings.TrimSpace(l)
		if strings.Contains(l, "/apps/fyne/") && !strings.Contains(l, "/recorrido/") && strings.Contains(l, ".go:") {
			return strings.Fields(l)[0]
		}
	}
	return "?"
}

// escape es la tecla tal como la entrega el driver: al enfocado, o sin foco a la ranura
// del lienzo (`ui.asegurarTeclas` pone ahí la subida a `Descartar`).
func escape(c fyne.Canvas) {
	k := &fyne.KeyEvent{Name: fyne.KeyEscape}
	if f := c.Focused(); f != nil {
		f.TypedKey(k)
	} else if t := c.OnTypedKey(); t != nil {
		t(k)
	}
	fyne.DoAndWait(func() {})
}

// quitarEncima deja la pila como estaba para seguir recorriendo lo de debajo.
func quitarEncima(c fyne.Canvas, hasta int) {
	for len(c.Overlays().List()) > hasta {
		c.Overlays().Remove(c.Overlays().Top())
	}
}

// describir es el tipo y el primer texto que se ve dentro, que es como se busca a mano.
func describir(o fyne.CanvasObject) string {
	texto := ""
	var ir func(fyne.CanvasObject)
	ir = func(o fyne.CanvasObject) {
		if texto != "" || o == nil {
			return
		}
		if t, es := o.(*canvas.Text); es && strings.TrimSpace(t.Text) != "" {
			texto = t.Text
			return
		}
		for _, h := range hijos(o) {
			ir(h)
		}
	}
	ir(o)
	if texto == "" {
		return nombre(o)
	}
	return fmt.Sprintf("%s «%s»", nombre(o), texto)
}

func nombre(o any) string { return reflect.TypeOf(o).String() }
