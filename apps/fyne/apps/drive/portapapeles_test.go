// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// conPortapapeles cambia las puertas al del sistema durante la prueba.
func conPortapapeles(t *testing.T, hay []string, poner func([]string)) {
	t.Helper()
	t.Cleanup(func() {
		ficherosCopiados, imagenCopiada, ponerFicheros = portapapeles.Ficheros, portapapeles.ImagenPNG, portapapeles.PonerFicheros
	})
	ficherosCopiados = func(context.Context) []string { return hay }
	imagenCopiada = func(context.Context) ([]byte, error) { return nil, portapapeles.ErrSinImagen }
	fyne.CurrentApp().Clipboard().SetContent("") // lo que copiara otra prueba
	ponerFicheros = func(_ context.Context, rutas []string) error { poner(rutas); return nil }
}

// Ctrl/⌘+V con ficheros copiados los sube a la carpeta abierta, y una carpeta, con lo de
// dentro; sin nada copiado no pasa nada, y con un diálogo encima tampoco.
//
// VISTO EN ROJO (24-12-2026) sin el atajo en el lienzo y sin mirar si hay algo encima.
func TestPegarFicherosLosSube(t *testing.T) {
	var mu sync.Mutex
	var subidos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/folders/root":
			_, _ = io.WriteString(w, `{"id":"raiz","is_root":true}`)
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"folders":[],"files":[]}`)
		default:
			cuerpo, _ := io.ReadAll(r.Body)
			mu.Lock()
			for _, x := range []string{"acta.txt", "foto.txt", "Viaje"} {
				if strings.Contains(string(cuerpo)+r.URL.String(), x) {
					subidos = append(subidos, x)
				}
			}
			mu.Unlock()
			_, _ = io.WriteString(w, `{"id":"nuevo","name":"x"}`)
		}
	}))
	t.Cleanup(srv.Close)
	p := pantallaDePrueba(t, srv)
	p.explor.Fase = Exito
	p.win.SetContent(p.Objeto())
	c := &lienzoEspia{Canvas: p.win.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	con := func(fn func(*Pantalla)) { fn(p) }
	EngancharAtajos(c, con, con)
	p.aparte = func(f func()) { f() }
	pegar := func(hay ...string) []string {
		conPortapapeles(t, hay, nil)
		pulsarAtajo(c, &fyne.ShortcutPaste{})
		mu.Lock()
		defer mu.Unlock()
		r := subidos
		subidos = nil
		slices.Sort(r)
		return slices.Compact(r)
	}

	dir := t.TempDir()
	acta, viaje := filepath.Join(dir, "acta.txt"), filepath.Join(dir, "Viaje")
	_ = os.WriteFile(acta, []byte("a"), 0o600)
	_ = os.Mkdir(viaje, 0o700)
	_ = os.WriteFile(filepath.Join(viaje, "foto.txt"), []byte("f"), 0o600)
	if got := pegar(); len(got) != 0 {
		t.Errorf("sin nada copiado se sube %q", got)
	}
	if got := pegar(acta, viaje); !slices.Equal(got, []string{"Viaje", "acta.txt", "foto.txt"}) {
		t.Errorf("se sube %q", got)
	}
	p.verAtajos()
	if got := pegar(acta); len(got) != 0 {
		t.Errorf("con un diálogo encima se sube %q", got)
	}
}

// Sin ficheros copiados, ⌘/Ctrl+V sube la captura con su hora en el nombre, y un texto abre
// el editor con él, sin subir nada; con los dos, manda la captura.
//
// VISTO EN ROJO (27-12-2026) sin leer la imagen y sin mirar el texto.
func TestPegarUnaCapturaOUnTexto(t *testing.T) {
	var mu sync.Mutex
	var subido []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/folders/root":
			_, _ = io.WriteString(w, `{"id":"raiz","is_root":true}`)
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"folders":[],"files":[]}`)
		default:
			cuerpo, _ := io.ReadAll(r.Body)
			mu.Lock()
			subido = append(subido, r.URL.String()+"\n"+string(cuerpo))
			mu.Unlock()
			_, _ = io.WriteString(w, `{"id":"nuevo","name":"x"}`)
		}
	}))
	t.Cleanup(srv.Close)
	p := pantallaDePrueba(t, srv)
	p.explor.Fase = Exito
	p.win.SetContent(p.Objeto())
	p.aparte = func(f func()) { f() }
	conPortapapeles(t, nil, nil)
	copiado := fyne.CurrentApp().Clipboard()
	t.Cleanup(func() { copiado.SetContent("") })

	copiado.SetContent("una lista\r\nde la compra")
	imagenCopiada = func(context.Context) ([]byte, error) { return []byte("PNG-de-la-captura"), nil }
	p.PegarFicheros()
	mu.Lock()
	todo := strings.Join(subido, "\n")
	subido = nil
	mu.Unlock()
	if !strings.Contains(todo, "PNG-de-la-captura") {
		t.Errorf("la captura no sube: %q", todo)
	}
	if p.hayCapa() {
		t.Error("con una captura copiada se abre el editor de texto")
	}
	if got := p.nombreDeCaptura(time.Date(2026, 12, 27, 9, 5, 7, 0, time.UTC)); got != "Captura 2026-12-27 09.05.07.png" {
		t.Errorf("la captura se llama %q", got)
	}

	imagenCopiada = func(context.Context) ([]byte, error) { return nil, portapapeles.ErrSinImagen }
	p.PegarFicheros()
	if !p.hayCapa() {
		t.Fatal("con un texto copiado no se abre el editor")
	}
	if !hayAreaCon(p.win.Canvas().Overlays().Top(), "una lista\nde la compra") {
		t.Error("el editor no empieza con lo copiado")
	}
	if len(subido) != 0 {
		t.Errorf("pegar un texto sube algo sin guardarlo: %q", subido)
	}
}

// hayAreaCon dice si debajo de `o` hay un área de texto con ese contenido.
func hayAreaCon(o fyne.CanvasObject, texto string) bool {
	hay := false
	recorrer(o, func(x fyne.CanvasObject) {
		if a, ok := x.(*ui.AreaTexto); ok && a.Texto() == texto {
			hay = true
		}
	})
	return hay
}

// Copiar solo lo ofrece Sytue Office, y solo de lo que está en su disco: con algo de la nube en
// la selección no se copia la mitad.
//
// VISTO EN ROJO (24-12-2026) copiando lo que sí tenía ruta.
func TestCopiarFicherosSoloLosDelDisco(t *testing.T) {
	p, c := pantallaConAtajos(t, &servicioAtajos{})
	p.aparte = func(f func()) { f() }
	var puestas []string
	conPortapapeles(t, nil, func(r []string) { puestas = r })
	copiar := func(ids ...string) []string {
		puestas = nil
		p.explor.limpiarSeleccion()
		for _, id := range ids {
			p.marcar(id)
		}
		pulsarAtajo(c, &fyne.ShortcutCopy{})
		return puestas
	}
	if got := copiar("f1"); got != nil || len(p.atajosDelPortapapeles()) != 1 {
		t.Errorf("la conectada copia %q", got)
	}
	p.EnEquipo = &EnEquipo{RutaEnDisco: func(el Elemento) string {
		if el.ID == "f2" {
			return ""
		}
		return "/datos/" + el.Nombre
	}}
	if got := copiar("f1", "c1"); !slices.Equal(got, []string{"/datos/acta.odt", "/datos/Fotos"}) {
		t.Errorf("se copia %q", got)
	}
	if got := copiar("f1", "f2"); got != nil {
		t.Errorf("con uno de la nube se copia %q", got)
	}
	if got := copiar(); got != nil {
		t.Errorf("sin nada marcado se copia %q", got)
	}
	if filas := p.atajosDelPortapapeles(); len(filas) != 2 || filas[1].Descripcion != p.tr.T("ui.copy.copy", nil) {
		t.Errorf("la hoja dice %+v", filas)
	}
}
