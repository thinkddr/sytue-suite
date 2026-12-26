// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package certipdf

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// conDiccionario pone en el sistema uno de un idioma inventado.
func conDiccionario(t *testing.T, idioma string) {
	t.Helper()
	c := t.TempDir()
	t.Setenv("XDG_DATA_HOME", c)
	t.Setenv("XDG_DATA_DIRS", c)
	t.Setenv("XDG_CONFIG_HOME", c)
	if err := os.MkdirAll(filepath.Join(c, "hunspell"), 0o700); err != nil {
		t.Fatal(err)
	}
	for ext, s := range map[string]string{".aff": "SET UTF-8\n", ".dic": "2\nbien\nsilla\n"} {
		if err := os.WriteFile(filepath.Join(c, "hunspell", idioma+ext), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// subrayadas son las faltas que se señalan en ese campo.
func subrayadas(o fyne.CanvasObject) (n int) {
	todos(o, func(o fyne.CanvasObject) {
		if _, es := o.(*canvas.Raster); es {
			n++
		}
	})
	return n
}

// campoQueDice es el que tiene ese texto en lo que se ve.
func campoQueDice(o fyne.CanvasObject, texto string) (de fyne.CanvasObject) {
	todos(o, func(o fyne.CanvasObject) {
		if e, es := o.(interface{ Texto() string }); es && de == nil && e.Texto() == texto {
			de = o
		}
	})
	return de
}

const conFalta = "bien silal"

// Lo que se escribe en el documento se revisa en el idioma que declara.
func TestDondeSeRevisaLaOrtografia(t *testing.T) {
	conDiccionario(t, "qac")
	seRevisa := func(listo <-chan struct{}, que string, o fyne.CanvasObject) {
		t.Helper()
		if o == nil {
			t.Fatalf("no está %s", que)
		}
		esperarQue(t, listo, "revisar "+que, func() bool { return subrayadas(o) == 1 })
	}

	p, w, _, listo := conHerramientaDeTexto(t)
	p.Contenido.Huella.Idioma = "qac"
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto(conFalta)
	w.Canvas().Unfocus()
	seRevisa(listo, "el texto de la página", e.editor)
	e.cerrar()

	d := documentoComentado()
	d.Huella.Idioma, d.Anotaciones[0].Texto = "qac", conFalta
	p, w = pantallaConDocumento(t, d, PanelComentarios)
	defer w.Close()
	c := p.panel.comentariosP
	c.corregir(0)
	fyne.DoAndWait(func() {})
	w.Canvas().Unfocus()
	seRevisa(nil, "un comentario", c.correccion)
	c.respondiendo = 0
	c.rehacer()
	c.replica.PonerTexto(conFalta)
	seRevisa(nil, "una respuesta", c.replica)

	p, a, _, _ := conAccesibilidad(t, informeConFotos())
	p.Contenido.Huella.Idioma = "qac"
	a.informe.Titulo = conFalta
	a.deArriba.empezar()
	a.deArriba.empezar() // el que hay es de antes
	a.deAbajo.empezar()
	for que, o := range map[string]fyne.CanvasObject{
		"el título":       a.campoDelTitulo(false),
		"una descripción": a.campoDeDescripcion(elementoAccesible{Tipo: "Figure", Alt: conFalta}, false),
	} {
		test.NewTempWindow(t, o).Resize(fyne.NewSize(300, 200))
		seRevisa(nil, que, campoQueDice(o, conFalta))
	}
}

func TestEnQueCamposSeRevisa(t *testing.T) {
	conDiccionario(t, "qad")
	for nombre, c := range map[string]struct {
		pone func(*Campo)
		si   bool
	}{
		"una línea":       {func(*Campo) {}, true},
		"varias":          {func(x *Campo) { x.VariasLineas = true }, true},
		"sin corrector":   {func(x *Campo) { x.SinCorrector = true }, false},
		"varias sin él":   {func(x *Campo) { x.SinCorrector, x.VariasLineas = true, true }, false},
		"contraseña":      {func(x *Campo) { x.Contrasena = true }, false},
		"con formato":     {func(x *Campo) { x.Formato = &FormatoCampo{} }, false},
		"en casillas":     {func(x *Campo) { x.Peine, x.MaxLongitud = true, 20 }, false},
		"de solo lectura": {func(x *Campo) { x.SoloLectura = true }, false},
		"calculado":       {func(x *Campo) { x.Calculado = true }, false},
	} {
		t.Run(nombre, func(t *testing.T) {
			x := Campo{Nombre: "uno", Tipo: "texto", Valor: conFalta, Sitios: []SitioDeCampo{{Rect: Rect{50, 50, 250, 120}}}}
			c.pone(&x)
			p, w, listo := abrirFormulario(t, &motorDeRelleno{campos: []Campo{x}, idioma: "qad"})
			p.abrirPanel(PanelCampos)
			mirar := func(donde string, o fyne.CanvasObject) {
				t.Helper()
				if o == nil {
					t.Fatalf("no está en %s", donde)
				}
				if c.si {
					esperarQue(t, listo, "revisar "+donde, func() bool { return subrayadas(o) == 1 })
					return
				}
				time.Sleep(50 * time.Millisecond)
				fyne.DoAndWait(func() {})
				if n := subrayadas(o); n != 0 {
					t.Errorf("subraya %d en %s", n, donde)
				}
			}
			mirar("el panel", campoQueDice(p.panel.camposP.vista, conFalta))
			if x.SoloLectura || x.Calculado {
				return // en la página no se escribe
			}
			p.ponerCampos(p.hojas[0]) // el motor fingido no la dibuja
			z := zona(t, p, "uno", 0)
			test.Tap(z)
			w.Canvas().Unfocus()
			mirar("la página", z.de)
		})
	}
}
