// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// lienzoDeEncabezado es uno en su ventana, en español: los nombres de los campos son texto.
func lienzoDeEncabezado(t *testing.T, libro string) *Lienzo {
	t.Helper()
	c := lienzoDePrueba()
	c.T = traductorDeParidad(t)
	if !c.Cargar(libro) {
		t.Fatal("no se carga")
	}
	w := test.NewWindow(c)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(900, 1000))
	return c
}

func (f *formEncabezado) textos() (out []string) {
	for _, s := range f.campos {
		for _, a := range s {
			out = append(out, a.Texto())
		}
	}
	return out
}

// marcar pulsa una casilla de «distinta».
func (f *formEncabezado) marcar(g int, si bool) {
	f.aparte[g].Marcada = si
	f.aparte[g].AlCambiar(si)
}

// TestCuadroDeEncabezado: se parte de los de serie, los campos van donde está el cursor y lo que se
// aplica es lo que se ve, sin tocar los saltos.
func TestCuadroDeEncabezado(t *testing.T) {
	c := lienzoDeEncabezado(t, `{"active":0,"sheets":[{"name":"Uno","print":{"rowBreaks":[3]},"cells":{"A1":"1"}}]}`)
	f := c.cuadroEncabezado(c.Libro.Impresion().HeaderFooter)
	if got, quiero := f.textos(), []string{"", "", "", "", "[Hoja]   [Página] / [Páginas]", ""}; !reflect.DeepEqual(got, quiero) {
		t.Fatalf("de serie: %q", got)
	}
	izq := f.campos[0][0]
	izq.AlEnfocar(true)
	izq.PonerTextoAlFinal("Pérez & Hijos ")
	f.insertar[strings.IndexByte(analisis.CamposZona, 'D')].AlPulsar()
	if izq.Texto() != "Pérez & Hijos [Fecha]" {
		t.Errorf("el campo no va donde el cursor: %q", izq.Texto())
	}
	f.aspectos[0].AlPulsar()
	if !f.aspectos[0].Activo {
		t.Error("la negrita de la zona no se ve puesta")
	}
	izq.PonerCursor(5)
	izq.ElegirAntes(0, 5)
	f.aspectos[1].AlPulsar()
	if izq.Texto() != "[i]Pérez[i] & Hijos [Fecha]" || f.aspectos[1].Activo {
		t.Errorf("la cursiva de lo elegido: %q", izq.Texto())
	}
	f.q.aceptar.AlPulsar()
	quiero := analisis.Impresion{RowBreaks: []int{3}, HeaderFooter: &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{
		Header: analisis.Zonas{"&B&IPérez&I && Hijos &D"}, Footer: analisis.EncabezadoDeSerie.Footer,
	}}}
	if got := c.Libro.Impresion(); !reflect.DeepEqual(got, quiero) {
		t.Fatalf("aplicado %+v", got.HeaderFooter)
	}
	// El cuadro de la impresión lo respeta.
	if p, _ := c.cuadroImpresion(c.Libro.Impresion(), "").leer(); !reflect.DeepEqual(p, quiero) {
		t.Errorf("«Configurar la impresión» lo pierde: %+v", p)
	}
	// Los de serie no se guardan.
	f = c.cuadroEncabezado(c.Libro.Impresion().HeaderFooter)
	f.restablecer.AlPulsar()
	f.q.aceptar.AlPulsar()
	if got := c.Libro.Impresion(); got.HeaderFooter != nil || got.RowBreaks == nil {
		t.Errorf("restablecido: %+v", got)
	}
	if !c.Libro.Deshacer() || c.Libro.Impresion().HeaderFooter == nil {
		t.Error("no se deshace")
	}
}

// TestEncabezadoDePrimeraYPares: las dos pueden llevar otros, también en blanco.
func TestEncabezadoDePrimeraYPares(t *testing.T) {
	c := lienzoDeEncabezado(t, `{"active":0,"sheets":[{"name":"Uno","cells":{"A1":"1"}}]}`)
	f := c.cuadroEncabezado(nil)
	f.campos[1][1].PonerTexto("todas")
	f.marcar(hfPares, true)
	if got := f.campos[1][1].Texto(); got != "[Hoja]   [Página] / [Páginas]" {
		t.Errorf("las pares parten de %q", got)
	}
	f.campos[1][1].PonerTexto("[página]")
	f.marcar(hfPrimera, true)
	if got := strings.Join(f.textos(), ""); got != "" {
		t.Errorf("la primera no parte de blanco: %q", got)
	}
	if !reflect.DeepEqual(f.gruposVer, []int{hfTodas, hfPares, hfPrimera}) || f.grupos.Elegida != 2 {
		t.Errorf("grupos %v, elegido %d", f.gruposVer, f.grupos.Elegida)
	}
	f.grupos.AlElegir(0)
	if got := f.campos[1][1].Texto(); got != "todas" {
		t.Errorf("al volver a todas: %q", got)
	}
	f.q.aceptar.AlPulsar()
	quiero := &analisis.EncabezadoHoja{
		CabeceraPie: analisis.CabeceraPie{Footer: analisis.Zonas{1: "todas"}},
		Even:        &analisis.CabeceraPie{Footer: analisis.Zonas{1: "&P"}},
		First:       &analisis.CabeceraPie{},
	}
	if got := c.Libro.Impresion().HeaderFooter; !reflect.DeepEqual(got, quiero) {
		t.Errorf("aplicado %+v", got)
	}
	// Se guarda y se vuelve a leer igual.
	otro := lienzoDeEncabezado(t, c.Libro.serializar())
	if got := otro.Libro.Impresion().HeaderFooter; !reflect.DeepEqual(got, quiero) {
		t.Errorf("guardado y leído %+v", got)
	}
}

// TestEncabezadoDemasiadoLargo: uno que Excel no abriría se dice y no se aplica.
func TestEncabezadoDemasiadoLargo(t *testing.T) {
	c := lienzoDeEncabezado(t, `{"active":0,"sheets":[{"name":"Uno","cells":{"A1":"1"}}]}`)
	f := c.cuadroEncabezado(nil)
	f.campos[0][0].PonerTexto(strings.Repeat("x", 200))
	f.campos[0][2].PonerTexto(strings.Repeat("x", 41))
	if !f.q.aceptar.Inerte || !f.campos[0][1].Invalida || f.campos[1][1].Invalida {
		t.Error("no se avisa del encabezado que no cabe")
	}
	f.campos[0][2].PonerTexto(strings.Repeat("x", 40))
	if f.q.aceptar.Inerte || f.campos[0][1].Invalida {
		t.Error("cabe y no deja aplicar")
	}
}
