// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// ComprobarRotacion gira un fixture real antes del recorrido.
// tactil recibe ui.TactilDePrueba desde la app para no introducir un ciclo con ui.
// Restaura modo táctil y tamaño antes de devolver el control al recorrido.
//
// La geometría comprueba mandos y viewports, no exige que el contenido de un Scroll
// quepa en él. Las capturas requieren revisión visual: la geometría no la sustituye.
// capturar elige una escena por app: SYTUE_ROTACION_CAPTURAS guarda solo los dos
// horizontales representativos, con nombres únicos de app/escena.
// preparacion termina el trabajo propio del fixture tras cada Resize y antes de pintar.
func ComprobarRotacion(t testing.TB, w fyne.Window, nombre string, tactil func(bool) func(), capturar bool, preparacion ...func()) {
	t.Helper()
	tamano := w.Canvas().Size()
	apariencia := fyne.CurrentApp().Settings().Theme()
	restaurar := tactil(true)
	defer func() {
		fallo := recover()
		restaurar()
		if fallo != nil {
			panic(fallo) // SetTheme puede conservar un mutex tomado tras el panic.
		}
		fyne.CurrentApp().Settings().SetTheme(apariencia)
		PonerDispositivo(w, Dispositivo{Tam: tamano})
		w.Canvas().Content().Refresh()
		fyne.DoAndWait(func() {})
	}()
	for paso, tam := range []fyne.Size{
		{Width: 320, Height: 700},
		{Width: 568, Height: 320},
		{Width: 844, Height: 390},
		{Width: 1024, Height: 768},
		{Width: 768, Height: 1024},
		{Width: 320, Height: 700},
	} {
		w.Resize(tam)
		w.Canvas().Content().Refresh()
		fyne.DoAndWait(func() {})
		for _, preparar := range preparacion {
			preparar()
		}
		controles, fallos := asentada(func() (int, []string) {
			controles, fallos := geometriaRotacion(w.Canvas())
			if w.Canvas().Size() != tam {
				fallos = append(fallos, fmt.Sprintf("viewport=%v; quiero %v", w.Canvas().Size(), tam))
			}
			if controles == 0 {
				fallos = append(fallos, "fixture sin mandos con área")
			}
			return controles, fallos
		})
		for _, fallo := range fallos {
			t.Errorf("rotación %s/%d %v: %s", nombre, paso, tam, fallo)
		}
		t.Logf("rotación %s/%d %v: %d mandos, %d fallos de geometría", nombre, paso, tam, controles, len(fallos))
		if capturar && (paso == 1 || paso == 3) && os.Getenv("SYTUE_ROTACION_CAPTURAS") != "" {
			guardarRotacion(t, w.Canvas(), w.Canvas().Capture(), nombre, paso, tam)
		}
	}
	comprobarDispositivos(t, w, nombre, preparacion...)
}

// comprobarDispositivos pasa la app por cada pantalla de Dispositivos, con lo que el sistema
// se queda en cada borde, y exige que los mandos quepan en lo útil. Pasar de una a otra es
// además lo que hace un plegable al abrirse. `SYTUE_DISPOSITIVOS_CAPTURAS=<dir>` las guarda,
// con la lista de la auditoría de cada una (auditoria.go).
func comprobarDispositivos(t testing.TB, w fyne.Window, nombre string, preparacion ...func()) {
	t.Helper()
	dir := os.Getenv("SYTUE_DISPOSITIVOS_CAPTURAS")
	var lista auditoria
	for _, d := range Dispositivos {
		PonerDispositivo(w, d)
		w.Canvas().Content().Refresh()
		fyne.DoAndWait(func() {})
		for _, preparar := range preparacion {
			preparar()
		}
		_, fallos := asentada(func() (int, []string) {
			controles, fallos := geometriaRotacion(w.Canvas())
			if _, util := w.Canvas().InteractiveArea(); util != d.Util() {
				fallos = append(fallos, fmt.Sprintf("lo útil mide %v; quiero %v", util, d.Util()))
			}
			return controles, append(fallos, Costuras(w.Canvas())...)
		})
		for _, fallo := range fallos {
			t.Errorf("%s en %s: %s", nombre, d.Nombre, fallo)
		}
		if dir != "" {
			lista.pantalla(w.Canvas(), guardarDispositivo(t, w.Canvas(), dir, nombre, d), d.Nombre)
		}
	}
	if dir != "" {
		if err := lista.guardar(filepath.Join(dir, limpiar(strings.ReplaceAll(nombre, "/", "-"))+".tsv")); err != nil {
			t.Fatal(err)
		}
	}
}

// plazoAsentar es lo que se espera a que una pantalla con fallos termine de rehacerse.
const plazoAsentar = 2 * time.Second

// asentada mide cuando la pantalla ya es la de este tamaño. Al cruzar un corte, las apps no la
// rehacen dentro del Layout: lo aplazan con `go fyne.Do(…)`, y hasta que esa rutina corre un
// DoAndWait no tiene nada que esperar. Se le deja sitio antes de medir, y lo que sale mal se
// vuelve a medir hasta plazoAsentar: un fallo de verdad sigue ahí. El plazo se mira antes de medir:
// medir una pantalla grande con la máquina cargada puede durar más que él, y lo que se da por malo
// tiene que haberse medido cuando ya había pasado.
func asentada(medir func() (int, []string)) (controles int, fallos []string) {
	for limite := time.Now().Add(plazoAsentar); ; {
		time.Sleep(time.Millisecond)
		fyne.DoAndWait(func() {})
		vencido := time.Now().After(limite)
		if controles, fallos = medir(); len(fallos) == 0 || vencido {
			return controles, fallos
		}
	}
}

func guardarDispositivo(t testing.TB, c fyne.Canvas, dir, nombre string, d Dispositivo) image.Image {
	t.Helper()
	img := c.Capture()
	datos, err := imagenPNG(img)
	if err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(dir, d.Nombre)
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone quien lanza el test
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, limpiar(strings.ReplaceAll(nombre, "/", "-"))+".png")
	if err := os.WriteFile(ruta, datos, 0o600); err != nil { //nolint:gosec // G703: ver arriba
		t.Fatal(err)
	}
	return img
}

// PrepararCaptura termina la descarga y la tesela del tamaño actual. La primera
// pintura pide los bytes; la segunda prepara sus píxeles. No espera al reloj.
// esperar y repintar son los de la fototeca y la app que conserva el fixture.
func PrepararCaptura(w fyne.Window, esperar, repintar func()) {
	c := w.Canvas()
	escala := c.Scale()
	if escala <= 0 {
		escala = 1
	}
	var activar func(fyne.CanvasObject)
	activar = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		if r, ok := o.(*canvas.Raster); ok {
			if r.Generator != nil {
				s := r.Size()
				if s.Width > 0 && s.Height > 0 {
					r.Generator(max(1, int(math.Round(float64(s.Width*escala)))), max(1, int(math.Round(float64(s.Height*escala)))))
				}
			}
			return
		}
		for _, h := range hijos(o) {
			activar(h)
		}
	}
	for range 2 {
		fyne.DoAndWait(func() {})
		activar(c.Content())
		for _, o := range c.Overlays().List() {
			activar(o)
		}
		esperar()
		repintar()
	}
}

func guardarRotacion(t testing.TB, c fyne.Canvas, img image.Image, nombre string, paso int, tam fyne.Size) {
	t.Helper()
	dir := os.Getenv("SYTUE_ROTACION_CAPTURAS")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone quien lanza el test
		t.Fatal(err)
	}
	nombre = limpiar(strings.ReplaceAll(nombre, "/", "-"))
	ruta := filepath.Join(dir, fmt.Sprintf("native-rotacion-%s-%d-%gx%g.png", nombre, paso, tam.Width, tam.Height))
	datos, err := imagenPNG(img)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, datos, 0o600); err != nil { //nolint:gosec // G703: la ruta procede del entorno del test
		t.Fatal(err)
	}
	if os.Getenv("SYTUE_CAPTURAS_VOLCADO") != "" {
		if err := Volcar(c, strings.TrimSuffix(ruta, ".png")+".json"); err != nil {
			t.Fatal(err)
		}
	}
}

type sondaRotacion struct {
	util   caja // lo que el sistema le deja a la app
	mandos int
	fallos []string
	camino []string // de quién cuelga lo que se mira: un `canvas.Rectangle` a secas no dice nada
}

// donde es el objeto con los seis de los que cuelga, el más cercano al final.
func (s *sondaRotacion) donde(o fyne.CanvasObject) string {
	return strings.Join(append(slices.Clone(s.camino[max(len(s.camino)-6, 0):]), nombre(o)), " › ")
}

func geometriaRotacion(c fyne.Canvas) (int, []string) {
	pos, util := c.InteractiveArea()
	s := sondaRotacion{util: caja{pos.X, pos.Y, pos.X + util.Width, pos.Y + util.Height}}
	raiz := c.Content()
	if raiz == nil || raiz.Size().Width <= 0 || raiz.Size().Height <= 0 {
		return 0, []string{"contenido raíz sin área"}
	}
	s.ir(raiz, fyne.Position{}, false)
	return s.mandos, s.fallos
}

func (s *sondaRotacion) ir(o fyne.CanvasObject, base fyne.Position, dentroScroll bool) {
	if o == nil || !o.Visible() {
		return
	}
	p, tam := base.Add(o.Position()), o.Size()
	if !geometriaFinita(p, tam) {
		s.fallos = append(s.fallos, fmt.Sprintf("%s tiene geometría inválida: %v/%v", s.donde(o), p, tam))
		return
	}
	// El pintor de Fyne recorta también desplazadores propios de la suite:
	// no todos son container.Scroll (la cinta usa fyne.Scrollable).
	_, scroll := o.(fyne.Scrollable)
	if tam.Width > 0 && tam.Height > 0 && (scroll || esMando(o)) {
		s.mandos++
		if !dentroScroll && (p.X < s.util.x0-1 || p.Y < s.util.y0-1 || p.X+tam.Width > s.util.x1+1 || p.Y+tam.Height > s.util.y1+1) {
			s.fallos = append(s.fallos, fmt.Sprintf("%s fuera del viewport: %v/%v en %v", s.donde(o), p, tam, s.util))
		}
	}
	s.camino = append(s.camino, fmt.Sprintf("%s %v", nombre(o), tam))
	for _, h := range hijos(o) {
		s.ir(h, p, dentroScroll || scroll)
	}
	s.camino = s.camino[:len(s.camino)-1]
}

func esMando(o fyne.CanvasObject) bool {
	switch o.(type) {
	case fyne.Tappable, fyne.Focusable:
		return true
	}
	return false
}

func geometriaFinita(p fyne.Position, tam fyne.Size) bool {
	for _, valor := range []float32{p.X, p.Y, tam.Width, tam.Height} {
		if math.IsNaN(float64(valor)) || math.IsInf(float64(valor), 0) {
			return false
		}
	}
	return tam.Width >= 0 && tam.Height >= 0
}
