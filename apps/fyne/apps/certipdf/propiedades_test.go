// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Los mismos vectores que mira la web (`PropiedadesDelDocumento.test.tsx`).
func TestCambiosDePropias(t *testing.T) {
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/certipdf-propiedades.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectores []struct {
		Dice              string
		Antes, Filas, Van []motor.Propiedad
	}
	if err := json.Unmarshal(crudo, &vectores); err != nil || len(vectores) == 0 {
		t.Fatal(len(vectores), err)
	}
	for _, v := range vectores {
		if van := cambiosDePropias(v.Antes, v.Filas); !slices.Equal(van, v.Van) {
			t.Errorf("%s: van %q, no %q", v.Dice, van, v.Van)
		}
	}
}

func TestLasPropiedadesPersonalizadas(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoProteger)
	defer w.Close()
	p.dialogo.descartar()
	p.Contenido.Huella.Propias = []motor.Propiedad{{Nombre: "Company", Valor: "ACME"}, {Nombre: "Copias", Valor: "3"}, {Nombre: "Revisado", Valor: "sí\nno"}}
	p.Contenido.Huella.Asunto = "uno\r\ndos\rtres"
	p.abrirDialogo(DialogoProteger)
	a := p.dialogo
	filas := func() (r [][2]string) {
		var suyos []*ui.Entrada
		todos(a.cuerpo, func(o fyne.CanvasObject) {
			if e, es := o.(*ui.Entrada); es {
				suyos = append(suyos, e)
			}
		})
		// Delante van las dos contraseñas y las cuatro de siempre.
		for i := 6; i+1 < len(suyos); i += 2 {
			r = append(r, [2]string{suyos[i].Texto(), suyos[i+1].Texto()})
			if x, y := absoluta(suyos[i]), absoluta(suyos[i+1]); x.Y != y.Y || y.X < x.X+suyos[i].Size().Width || suyos[i+1].Size().Width <= suyos[i].Size().Width {
				t.Errorf("la fila %d queda en %v y %v", i, x, y)
			}
		}
		return r
	}
	if f := filas(); !slices.Equal(f, [][2]string{{"Company", "ACME"}, {"Copias", "3"}, {"Revisado", "sí no"}}) {
		t.Fatalf("salen %q", f)
	}
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if e, es := o.(*ui.Entrada); es && e.Texto() == "ACME" {
			e.PonerTexto("Otra")
		}
	})
	iconoDe(t, a, "Quitar la propiedad «Copias»").AlPulsar()
	anadir := func() *Accion { return accionDe(t, a.cuerpo, "Añadir una propiedad") }
	if w.Canvas().Focused() != fyne.Focusable(anadir()) {
		t.Errorf("al quitar una, el foco va a %T", w.Canvas().Focused())
	}
	anadir().AlPulsar()
	nombre, es := w.Canvas().Focused().(*ui.Entrada)
	if !es || nombre.Texto() != "" || nombre.Rotulo != "" {
		t.Fatalf("al añadir una, el foco va a %T", w.Canvas().Focused())
	}
	nombre.PonerTexto(" Expediente ")
	valor := entradaDe(t, a, "Expediente")
	iconoDe(t, a, "Quitar la propiedad «Expediente»")
	valor.PonerTexto("X-14")
	if f := filas(); !slices.Equal(f, [][2]string{{"Company", "Otra"}, {"Revisado", "sí no"}, {" Expediente ", "X-14"}}) {
		t.Errorf("quedan %q", f)
	}
	// Lo que no se toca no va: en un campo no caben sus saltos de línea ni un texto muy largo.
	f := &formularioDePropiedades{a: a}
	f.vista(300)
	if m := f.cambio().Datos; f.deLaNorma[2].Texto() != "uno dos tres" || !reflect.DeepEqual(m, motor.Metadatos{}) {
		t.Errorf("con el asunto %q, sin tocar nada va %+v", f.deLaNorma[2].Texto(), m)
	}
	f.filas = f.filas[1:]
	f.filas[0].valor.PonerTexto("4")
	if m, _ := f.cambio().Datos.(motor.Metadatos); m.Asunto != nil || !slices.Equal(m.Propias, []motor.Propiedad{{Nombre: "Company"}, {Nombre: "Copias", Valor: "4"}}) {
		t.Errorf("va %+v", m)
	}
}

// En una acción: salen las guardadas, y una sin valor no se toca.
func TestLasPersonalizadasDeUnPaso(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoProteger)
	defer w.Close()
	p.Contenido.Huella.Propias = []motor.Propiedad{{Nombre: "Company", Valor: "ACME"}}
	guardado := `{"op":"metadatos","datos":{"autor":"Ada","propias":[{"nombre":"Expediente","valor":"X-14"},{"nombre":"Copias","valor":"3"}]}}`
	var paso, sale pasoDeAccion
	if err := json.Unmarshal([]byte(guardado), &paso); err != nil {
		t.Fatal(err)
	}
	p.elegirPaso(paso, true, func(y *pasoDeAccion) { sale = *y })
	entradaDe(t, p.dialogo, "Copias").PonerTexto("")
	aplicarEl(t, p.dialogo)
	quiero := &motor.Metadatos{Autor: new("Ada"), Propias: []motor.Propiedad{{Nombre: "Expediente", Valor: "X-14"}}}
	if !reflect.DeepEqual(sale.Datos, quiero) {
		t.Errorf("sale %+v", sale.Datos)
	}

	// Vacío del todo también es un paso: no se cierra como si se hubiera cancelado.
	sale = pasoDeAccion{}
	p.elegirPaso(pasoDeAccion{Op: "metadatos"}, true, func(y *pasoDeAccion) { sale = *y })
	aplicarEl(t, p.dialogo)
	if sale.Op != "metadatos" || !reflect.DeepEqual(sale.cambio().Datos, motor.Metadatos{}) {
		t.Errorf("sin nada escrito sale %+v", sale)
	}
	if x := (pasoDeAccion{Op: "metadatos"}).cambio().Datos; !reflect.DeepEqual(x, motor.Metadatos{}) {
		t.Errorf("uno sin propiedades pone %+v", x)
	}
}

// Uno que no vale se dice en el diálogo, que se queda con lo escrito; y sin nada que cambiar, se
// cierra sin tocar el documento.
func TestGuardarLasPropiedades(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	guardar := func() { accionDe(t, p.dialogo.cuerpo, "Guardar las propiedades").AlPulsar() }
	datos := func() []byte { return slices.Clone(p.doc.datos) }
	antes := datos()
	p.abrirDialogo(DialogoProteger)
	guardar()
	if p.dialogo != nil || !slices.Equal(datos(), antes) {
		t.Fatal("sin nada que cambiar se ha tocado")
	}
	p.abrirDialogo(DialogoProteger)
	a := p.dialogo
	accionDe(t, a.cuerpo, "Añadir una propiedad").AlPulsar()
	nombre, _ := w.Canvas().Focused().(*ui.Entrada)
	nombre.PonerTexto("Author")
	entradaDe(t, a, "Author").PonerTexto("Ada")
	guardar()
	esperarElFallo(t, a)
	if p.dialogo != a || a.fallo != p.t("pdf.error.propertyName") || nombre.Texto() != "Author" {
		t.Fatalf("queda %q con %q", a.fallo, nombre.Texto())
	}
	p.Trabajando = true
	a.rehacer()
	if !accionDe(t, a.cuerpo, "Guardar las propiedades").Inerte {
		t.Error("mientras se guarda deja guardar otra vez")
	}
	p.Trabajando = false
	a.rehacer()
	nombre.PonerTexto("Autoría")
	nombre.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !p.Trabajando {
		t.Fatal("con Intro no se guarda")
	}
	hasta(t, func() bool { return p.dialogo == nil && len(p.Contenido.Huella.Propias) > 0 })
	if suyas := p.Contenido.Huella.Propias; !slices.Equal(suyas, []motor.Propiedad{{Nombre: "Autoría", Valor: "Ada"}}) {
		t.Errorf("vuelven %q", suyas)
	}
}
