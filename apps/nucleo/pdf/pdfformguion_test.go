// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strings"
	"testing"
)

func TestCalcularConGuion(t *testing.T) {
	campos := map[string]string{"uds": "3", "precio": "2.50", "nombre": "Ana", "vacio": "", "dto": "10"}
	valorDe := func(n string) (string, bool) { v, ok := campos[n]; return v, ok }
	casos := []struct {
		nombre, guion, quiere string
		ok                    bool
	}{
		{"producto", `event.value = this.getField("uds").value * this.getField("precio").value;`, "7.5", true},
		{"variables y if", `var u = this.getField("uds").value; var p = Number(this.getField("precio").value);
			if (u > 0) { event.value = u * p; } else { event.value = ""; }`, "7.5", true},
		{"rama else", `var u = getField("vacio").value; if (u > 0) event.value = 1; else event.value = "";`, "", true},
		{"ternario y toFixed", `var t = getField('uds').value * getField('precio').value;
			event.value = (t > 5 ? t * (1 - getField("dto").value / 100) : t).toFixed(2);`, "6.75", true},
		{"concatenar", `event.value = getField("nombre").valueAsString + " (" + getField("uds").value + ")";`, "Ana (3)", true},
		{"bucle for", `var s = 0; for (var i = 1; i <= 4; i++) { s += i; } event.value = s;`, "10", true},
		{"while y Math", `var n = 0; while (n < 3) n++; event.value = Math.max(n, 2) + Math.round(2.5);`, "6", true},
		{"comentarios", "// total\n/* con iva */ event.value = 100 * 1.21;", "121", true},
		{"logicos cortan", `event.value = (getField("vacio").value || 7) + (0 && noExiste);`, "7", true},
		{"sin asignar", `var a = 1;`, "", false},
		{"campo inexistente", `event.value = getField("nada").value;`, "", false},
		{"division por cero", `event.value = 1 / 0;`, "", false},
		{"NaN", `event.value = getField("nombre").value * 2;`, "", false},
		{"bucle sin fin", `while (true) { event.value = 1; }`, "", false},
		{"for sin fin", `for (;;) event.value = 1;`, "", false},
		{"funcion propia", `function f() { return 1; } event.value = f();`, "", false},
		{"app.alert", `app.alert("hola"); event.value = 1;`, "", false},
		{"asignar a campo", `this.getField("uds").value = 9; event.value = 1;`, "", false},
		{"corchetes", `var a = [1]; event.value = a[0];`, "", false},
		{"cadena que crece", `var s = "aaaaaaaaaaaaaaaa"; for (var i = 0; i < 20; i++) s += s; event.value = s;`, "", false},
		{"eval", `event.value = eval("1");`, "", false},
		{"variable sin declarar", `event.value = total;`, "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, ok := calcularConGuion(c.guion, "", valorDe)
			if ok != c.ok || got != c.quiere {
				t.Fatalf("calcularConGuion = %q, %v; quiere %q, %v", got, ok, c.quiere, c.ok)
			}
		})
	}
}

func TestGuionAcotado(t *testing.T) {
	nadie := func(string) (string, bool) { return "", false }
	hondo := "event.value = " + strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000) + ";"
	if _, ok := calcularConGuion(hondo, "", nadie); ok {
		t.Error("un guion con 5000 paréntesis anidados debería rechazarse")
	}
	bloques := strings.Repeat("{", 5000) + "event.value = 1;" + strings.Repeat("}", 5000)
	if _, ok := calcularConGuion(bloques, "", nadie); ok {
		t.Error("un guion con 5000 bloques anidados debería rechazarse")
	}
	if esGuionDeCalculo(`var a = 1;`) || !esGuionDeCalculo(`if (1) event.value = 2;`) {
		t.Error("esGuionDeCalculo: solo cuenta el guion que asigna event.value")
	}
}

func FuzzGuion(f *testing.F) {
	f.Add(`event.value = this.getField("a").value * 2;`)
	f.Add(`for (var i = 0; i < 9; i++) { event.value += i; }`)
	f.Add(`event!`) // se acababa a media expresión y se leía más allá de la ficha de fin
	f.Add(`event.value = util.printd("dd/mm/yyyy", util.scand("yyyy-mm-dd", "2026-12-31")).substr(0, 5);`)
	f.Add(`var s = String(this.getField("a").value).trim().toUpperCase(); event.value = s.charAt(0) + s.indexOf("\u00e9");`)
	f.Fuzz(func(_ *testing.T, guion string) {
		calcularConGuion(guion, "1", func(string) (string, bool) { return "2", true })
	})
}

// Un impreso con el cálculo escrito a mano: al rellenar los sumandos, el campo
// calculado sale al día y el que hace algo más que calcular se queda como estaba.
func TestRellenarEjecutaElCalculoEscritoAMano(t *testing.T) {
	tx := func(nombre, extra string) string {
		return fmt.Sprintf(`<< /Type /Annot /Subtype /Widget /FT /Tx /T (%s) /Rect [20 500 200 520] /DA (/Helv 10 Tf 0 g) %s >>`, nombre, extra)
	}
	js := func(codigo string) string {
		return fmt.Sprintf(`/AA << /C << /S /JavaScript /JS (%s) >> >>`, strings.NewReplacer(`(`, `\(`, `)`, `\)`).Replace(codigo))
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R] /CO [9 0 R 7 0 R 8 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Annots [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		tx("uds", ""), tx("precio", ""),
		tx("importe", js(`var u = this.getField("uds").value; var p = this.getField("precio").value;
if (u > 0 && p > 0) { event.value = (u * p).toFixed(2); } else { event.value = ""; }`)),
		// Depende de «importe», que va después de él en /CO... y antes que él está «con_iva».
		tx("aviso", `/V (antes) `+js(`app.alert("total"); event.value = 1;`)),
		tx("con_iva", js(`event.value = Math.round(this.getField("importe").value * 1.21 * 100) / 100;`)),
	}
	doc := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	if !campoDe(t, doc, "importe").Calculado || campoDe(t, doc, "aviso").Calculado {
		t.Fatal("se da por calculado justo el guion que se sabe ejecutar, y solo ese")
	}
	salida, err := RellenarFormularioPDF(doc, map[string]string{"uds": "3", "precio": "2.5"})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	// con_iva va ANTES que importe en /CO: en esta pasada ve el importe de antes
	// (vacío), igual que en Acrobat; lo que se comprueba es que no se rompe.
	for nombre, quiero := range map[string]string{"importe": "7.50", "aviso": "antes", "con_iva": "0"} {
		if c := campoDe(t, d2, nombre); c.Valor != quiero {
			t.Errorf("%s = %q, quería %q", nombre, c.Valor, quiero)
		}
	}
}
