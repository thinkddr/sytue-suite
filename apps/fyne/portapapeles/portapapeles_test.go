// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !ios && !js && !wasm

package portapapeles

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"golang.design/x/clipboard"
)

// falso cambia el portapapeles del sistema por uno de mentira: las pruebas no pueden pisar
// lo que tenga copiado quien las corre. `falla` es lo que contesta al escribir.
func falso(t *testing.T, falla error) *[]clipboard.Item {
	t.Helper()
	puesto := &[]clipboard.Item{}
	l, e := leer, escribir
	t.Cleanup(func() { leer, escribir = l, e })
	leer = func(_ context.Context, f clipboard.Format) ([]byte, error) {
		for _, p := range *puesto {
			if p.Format == f {
				return p.Bytes, nil
			}
		}
		return nil, clipboard.ErrNoData
	}
	escribir = func(_ context.Context, piezas ...clipboard.Item) error {
		if falla == nil {
			*puesto = piezas
		}
		return falla
	}
	return puesto
}

// TestCopiarConFormatoLlevaLosDos: el HTML va el primero —el programa de destino coge el
// primero que entiende— y el texto llano detrás. VISTO EN ROJO copiando solo el HTML: al
// pegar en un campo de texto no salía nada.
func TestCopiarConFormatoLlevaLosDos(t *testing.T) {
	a := test.NewTempApp(t)
	puesto := falso(t, nil)
	if err := CopiarConFormato("<b>añil</b> 🚲", "añil 🚲"); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return // su cabecera la prueba quien la escribe
	}
	p := *puesto
	if len(p) != 2 || p[0].Format != formatoHTML || !strings.HasSuffix(string(p[0].Bytes), "<b>añil</b> 🚲") ||
		p[1].Format != clipboard.FmtText || string(p[1].Bytes) != "añil 🚲" {
		t.Fatalf("se ha copiado %+v", p)
	}
	if !strings.Contains(string(p[0].Bytes), "utf-8") {
		t.Error("el HTML no dice su codificación: los acentos se pegarían rotos")
	}
	if a.Clipboard().Content() != "" {
		t.Error("el texto se ha copiado dos veces: la segunda copia borra el HTML")
	}
}

// TestSinHTMLQuedaElTexto: si el sistema no puede con el HTML, o no hay, se copia el texto
// como antes. VISTO EN ROJO devolviendo el fallo sin copiar nada.
func TestSinHTMLQuedaElTexto(t *testing.T) {
	a := test.NewTempApp(t)
	falso(t, errors.New("sin pantalla"))
	for _, html := range []string{"", "<b>hola</b>"} {
		a.Clipboard().SetContent("lo de antes")
		if err := CopiarConFormato(html, "hola"); err != nil || a.Clipboard().Content() != "hola" {
			t.Errorf("con %q queda %q (%v)", html, a.Clipboard().Content(), err)
		}
	}
}

// TestLosFicherosVanYVuelven: con espacios, acentos, almohadillas y porcentajes, que en una
// dirección significan otra cosa.
func TestLosFicherosVanYVuelven(t *testing.T) {
	falso(t, nil)
	dir := t.TempDir()
	rutas := []string{
		filepath.Join(dir, "Foto del año.jpg"), filepath.Join(dir, "50% #1.pdf"), filepath.Join(dir, "carpeta"),
	}
	if err := PonerFicheros(t.Context(), rutas); err != nil {
		t.Fatal(err)
	}
	if got := Ficheros(t.Context()); !slices.Equal(got, rutas) {
		t.Fatalf("vuelven %q, y se copiaron %q", got, rutas)
	}
	if err := PonerFicheros(t.Context(), []string{rutas[0], "relativa.txt"}); !errors.Is(err, ErrNoSePuede) {
		t.Errorf("con una ruta relativa se copia a medias: %v", err)
	}
	if err := PonerFicheros(t.Context(), nil); !errors.Is(err, ErrNoSePuede) {
		t.Errorf("sin ficheros se borra lo que hubiera: %v", err)
	}
}

// TestSoloFicherosDeEsteEquipo: la lista la escribe otro programa, y puede traer una web, un
// equipo de la red o basura. VISTO EN ROJO sin mirar el esquema ni el host.
func TestSoloFicherosDeEsteEquipo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("las rutas de la prueba son de Unix")
	}
	lista := "# comentario\r\nfile:///tmp/uno.txt\r\nhttps://ejemplo.eu/dos\r\ntrash:///dos\r\nfile://otro/tres\r\n" +
		"file://localhost/tmp/../tmp/cuatro%20bis\nfile:relativa\nfile:///tmp/con%00nulo\n\n"
	if got, quiero := rutasDeLista([]byte(lista)), []string{"/tmp/uno.txt", "/tmp/cuatro bis"}; !slices.Equal(got, quiero) {
		t.Errorf("salen %q, y se esperaba %q", got, quiero)
	}
	if got := rutasDeLista([]byte(strings.Repeat("file:///a\n", maxFicheros+5))); len(got) != maxFicheros {
		t.Errorf("salen %d", len(got))
	}
}

// TestLaListaDeGNOMEDiceCopiar: `copy` delante, una dirección por línea y sin salto al
// final, que Nemo tomaría por otro fichero.
func TestLaListaDeGNOMEDiceCopiar(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("las rutas de la prueba son de Unix")
	}
	uris, gnome := listaDeRutas([]string{"/tmp/a b", "/tmp/c"})
	if string(uris) != "file:///tmp/a%20b\r\nfile:///tmp/c\r\n" || string(gnome) != "copy\nfile:///tmp/a%20b\nfile:///tmp/c" {
		t.Errorf("%q\n%q", uris, gnome)
	}
}
