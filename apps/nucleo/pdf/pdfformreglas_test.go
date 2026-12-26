// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Lo que se DIBUJA con cada formato de Acrobat; el valor guardado no cambia.
func TestFormatosDeAcrobat(t *testing.T) {
	for _, c := range []struct{ guion, valor, quiero string }{
		{`AFDate_FormatEx("dd/mm/yyyy");`, "1-2-26", "01/02/2026"},
		{`AFDate_FormatEx("dd/mm/yyyy");`, "2026-12-31", "31/12/2026"}, // guardada en ISO por otra herramienta
		{`AFDate_FormatEx("dd/mm/yyyy");`, "31/02/2026", "31/02/2026"}, // no existe: tal cual
		{`AFDate_FormatEx("dd/mm/yyyy");`, "", ""},
		{`AFDate_FormatEx("d mmmm yyyy")`, "31/12/2026", "31 December 2026"},
		{`AFDate_FormatEx("d mmm yy")`, "5 sep 2026", "5 Sep 26"},
		{`AFDate_Format(1);`, "12/31/2026", "12/31/26"},
		{`AFDate_Format(12);`, "12/31/26 14:05", "12/31/26 2:05 pm"},
		{`AFTime_Format(0);`, "2:5", "02:05"},
		{`AFTime_Format(1);`, "14:30", "2:30 pm"},
		{`AFTime_Format(1);`, "0:15", "12:15 am"},
		{`AFTime_FormatEx("HH:MM:ss");`, "9:05", "09:05:00"},
		{`AFSpecial_Format(0);`, "123456789", "12345"},
		{`AFSpecial_Format(1);`, "123456789", "12345-6789"},
		{`AFSpecial_Format(2);`, "5551234567", "(555) 123-4567"},
		{`AFSpecial_Format(2);`, "1234567", "123-4567"},
		{`AFSpecial_Format(3);`, "123456789", "123-45-6789"},
		{`AFNumber_Format(2, 2, 0, 0, " \u20AC", false);`, "1234.5", "1.234,50 €"},
		{`AFNumber_Format(0, 0, 2, 0, "$", true)`, "-12", "($12)"},
		{`AFPercent_Format(1, 2);`, "0.21", "21,0%"},
		{`AFPercent_Format(1, 0, false);`, "abc", "abc"},
		// Escritos a mano: lo que asignan a event.value.
		{`event.value = "Ref. " + event.value.toUpperCase();`, "ab-1", "Ref. AB-1"},
		{`if (event.value != "") event.value = event.value.toFixed(2) + " kg";`, "3.5", "3.50 kg"},
		{`var s = String(event.value); event.value = s.substr(0, 4) + "-" + s.substring(4);`, "12345678", "1234-5678"},
		// Lo que no se reconoce se dibuja tal cual.
		{`AFSpecial_Format(7);`, "12345", "12345"},
		{`AFDate_FormatEx(patron);`, "1/2/26", "1/2/26"},
		{`app.alert("x"); event.value = 1;`, "5", "5"},
		{`event.rc = false; event.value = 1;`, "5", "5"},
		{`event.value = this.getField("otro").value;`, "5", "5"},
	} {
		campo := CampoFormulario{Tipo: CampoTexto, guionFormato: c.guion}
		if got := campo.formatoVisible(c.valor); got != c.quiero {
			t.Errorf("%s con %q → %q, quería %q", c.guion, c.valor, got, c.quiero)
		}
	}
}

// Lo que admite cada función de pulsaciones de Acrobat al confirmar el valor.
func TestPulsacionesDeAcrobat(t *testing.T) {
	casos := map[string]map[string]bool{
		`AFNumber_Keystroke(2, 0, 0, 0, "", true);`: {
			"1234.5": true, "-3": true, ".5": true, " 12 ": true, "": true,
			"12,5": false, "1.234,5": false, "abc": false, "1e5": false, "12 3": false,
		},
		`AFNumber_Keystroke(2, 2, 0, 0, "\u20AC", false)`: {"12,5": true, "12.5": true, "1.234,5": false},
		`AFPercent_Keystroke(2, 0);`:                      {"0.25": true, "25%": false},
		`AFDate_KeystrokeEx("dd/mm/yyyy");`: {
			"31/12/2026": true, "1-2-26": true, "29/02/2024": true, "": true,
			"31/02/2026": false, "29/02/2026": false, "2026-12-31": false, "12/31/2026": false, "hoy": false,
			"1/2": false, "1/2/2026/4": false,
		},
		`AFDate_Keystroke(2);`:                    {"12/31/26": true, "31/12/26": false},
		`AFDate_KeystrokeEx("d-mmm-yyyy")`:        {"31-Dec-2026": true, "31-12-2026": true, "31-dic-2026": false, "31-Dec-12-2026": false},
		`AFTime_Keystroke(0);`:                    {"14:30": true, "2:30 pm": true, "14:30:05": true, "25:00": false, "14:60": false},
		`AFTime_Keystroke(2);`:                    {"14:30:05": true, "14:30": true, "14": false, "1:2:3:4": false},
		`AFTime_Keystroke("HH:MM:ss");`:           {"14:30:05": true, "2:30 pm": true, "14": false, "14:61": false},
		`AFTime_KeystrokeEx("h:MM tt")`:           {"2:30 pm": true, "13:30 pm": false},
		`AFSpecial_Keystroke(0);`:                 {"12345": true, "1234": false, "123456": false},
		`AFSpecial_Keystroke(1);`:                 {"12345-6789": true, "123456789": true, "12345-678": false},
		`AFSpecial_Keystroke(2);`:                 {"(555) 123-4567": true, "555-1234": true, "5551234567": true, "555-12": false},
		`AFSpecial_Keystroke(3);`:                 {"123-45-6789": true, "123456789": true, "12-345-6789": false},
		`AFSpecial_KeystrokeEx("AA-9999");`:       {"XY-1234": true, "XY1234": true, "X1-1234": false, "XY-123": false},
		`AFSpecial_KeystrokeEx("A*")`:             {"Bla bla": true, "B": true, "1abc": false},
		`AFSpecial_KeystrokeEx("OOO-X")`:          {"a1B-?": true, "a1B--": true, "a-1-x": false},
		`AFSpecial_KeystrokeEx("(99) 9.9");`:      {"(12) 3.4": true, "1234": true, "(12) 3x4": false},
		`AFSpecial_KeystrokeEx("99999999A")`:      {"12345678Z": true, "1234567Z": false, "12345678": false},
		`AFDate_KeystrokeEx("mmmm");`:             {"March": true, "3": true, "": true, "March 3": false},
		`AFTime_KeystrokeEx("HH:MM dd/mm/yyyy");`: {"14:30 31/12/2026": true, "31/12/2026": false},
	}
	for guion, valores := range casos {
		p, ok := pulsacionDeAcrobat(guion)
		if !ok {
			t.Errorf("%s no se reconoce", guion)
			continue
		}
		cliente := regexp.MustCompile(p.admite)
		for valor, quiero := range valores {
			if got := p.cumple(valor); got != quiero {
				t.Errorf("%s con %q → %v, quería %v", guion, valor, got, quiero)
			}
			// Lo que comprueba la pantalla es necesario: nunca rechaza lo que el motor admite.
			if quiero && valor != "" && !cliente.MatchString(valor) {
				t.Errorf("%s: la expresión de la pantalla %q rechaza %q, que el motor admite", guion, p.admite, valor)
			}
		}
	}
	for _, guion := range []string{
		`AFSpecial_KeystrokeEx(mascara);`, `AFNumber_Keystroke(2, 0);`, `AFDate_Keystroke(40);`,
		`AFSpecial_Keystroke(4);`, `AFSpecial_KeystrokeEx("");`, `AFDate_KeystrokeEx("dd/mm/yyyy"); app.beep(0);`,
		`AFTime_KeystrokeEx("` + strings.Repeat("9", 80) + `")`, `if (1) AFDate_KeystrokeEx("dd");`,
	} {
		if _, ok := pulsacionDeAcrobat(guion); ok {
			t.Errorf("%s no debería reconocerse", guion)
		}
	}
}

// Cada patrón y cada máscara de Acrobat: el ejemplo que se enseña lo admite el
// motor y la expresión de la pantalla. Un ejemplo que el propio campo rechazara
// sería peor que no enseñar ninguno.
func TestLosEjemplosSeAdmiten(t *testing.T) {
	guiones := make([]string, 0, len(formatosDeFecha)+len(formatosDeHora)+len(especialesAF)+4)
	for i := range formatosDeFecha {
		guiones = append(guiones, fmt.Sprintf("AFDate_Keystroke(%d)", i))
	}
	for i := range formatosDeHora {
		guiones = append(guiones, fmt.Sprintf("AFTime_Keystroke(%d)", i))
	}
	for i := range especialesAF {
		guiones = append(guiones, fmt.Sprintf("AFSpecial_Keystroke(%d)", i))
	}
	guiones = append(guiones, `AFNumber_Keystroke(2, 3, 0, 0, "", true)`, `AFPercent_Keystroke(1, 0)`,
		`AFSpecial_KeystrokeEx("AA-999-O*")`, `AFDate_KeystrokeEx("dddd d mmmm yyyy, HH:MM:ss")`)
	for _, g := range guiones {
		p, ok := pulsacionDeAcrobat(g)
		if !ok {
			t.Fatalf("%s no se reconoce", g)
		}
		if p.ejemplo == "" || !p.cumple(p.ejemplo) || !regexp.MustCompile(p.admite).MatchString(p.ejemplo) {
			t.Errorf("%s: el ejemplo %q no se admite (%s)", g, p.ejemplo, p.admite)
		}
	}
}

func TestRangoDeAcrobat(t *testing.T) {
	for guion, valores := range map[string]map[string]bool{
		`AFRange_Validate(true, 0, true, 100);`:  {"50": true, "0": true, "100": true, "50,5": true, "": true, "abc": true, "100.5": false, "-1": false},
		`AFRange_Validate(true, 18, false, 0)`:   {"17": false, "99": true},
		`AFRange_Validate(false, 0, true, -5);`:  {"-6": true, "0": false},
		`AFRange_Validate(true, -10, true, 10);`: {"-10": true, "-10.5": false},
		`AFRange_Validate(false, 0, false, 0);`:  {"-1000": true},
	} {
		minimo, maximo, ok := rangoDeAcrobat(guion)
		if !ok {
			t.Errorf("%s no se reconoce", guion)
			continue
		}
		for valor, quiero := range valores {
			if got := dentroDeRango(valor, minimo, maximo); got != quiero {
				t.Errorf("%s con %q → %v, quería %v", guion, valor, got, quiero)
			}
		}
	}
	for _, guion := range []string{`AFRange_Validate(true, 0, true);`, `AFRange_Validate(1, 0, 1, 10);`, `AFRange_Validate(true, "0", true, 10)`} {
		if _, _, ok := rangoDeAcrobat(guion); ok {
			t.Errorf("%s no debería reconocerse", guion)
		}
	}
}

// Las validaciones y las pulsaciones escritas a mano: event.rc = false rechaza y
// el texto de app.alert es lo que se le dice a la persona.
func TestValidarConGuion(t *testing.T) {
	campos := map[string]string{"desde": "10/01/2026", "x": "otro"}
	valorDe := func(n string) (string, bool) { v, ok := campos[n]; return v, ok }
	rango := `if (event.value != "" && (event.value < 1 || event.value > 10)) { app.alert("Entre 1 y 10"); event.rc = false; }`
	arroba := `var v = event.value.toLowerCase(); if (v.indexOf("@") < 0) { app.alert("Falta la arroba en " + event.value, 1); event.rc = false; }`
	fechas := `var a = util.scand("dd/mm/yyyy", this.getField("desde").value); var b = util.scand("dd/mm/yyyy", event.value);
		if (b == null || b < a) { app.alert("La fecha final es anterior a la inicial"); event.rc = false; }`
	casos := []struct {
		nombre, guion, valor string
		tecleo               bool
		acepta               bool
		aviso                string
		entendido            bool
	}{
		{"rango fuera", rango, "11", false, false, "Entre 1 y 10", true},
		{"rango dentro", rango, "5", false, true, "", true},
		{"rango vacío", rango, "", false, true, "", true},
		{"largo", `if (event.value.length != 9) event.rc = false;`, "12345678", false, false, "", true},
		{"largo bien", `if (event.value.length != 9) event.rc = false;`, "123456789", false, true, "", true},
		{"arroba", arroba, "a.b", false, false, "Falta la arroba en a.b", true},
		{"arroba bien", arroba, "a@b", false, true, "", true},
		{"fecha anterior", fechas, "05/01/2026", false, false, "La fecha final es anterior a la inicial", true},
		{"fecha posterior", fechas, "20/01/2026", false, true, "", true},
		{"fecha ilegible", fechas, "mañana", false, false, "La fecha final es anterior a la inicial", true},
		{"año", `var d = util.scand("dd/mm/yyyy", event.value); if (!d || d.getFullYear() < 2000 || d.getMonth() == 11) event.rc = false;`, "01/12/2001", false, false, "", true},
		{"printd", `if (util.printd("yyyy", util.scand("d/m/yy", event.value)) != "2026") event.rc = false;`, "1/2/26", false, true, "", true},
		{"cadena", `var v = event.value.trim().replace("-", ""); if (v.substr(0, 2) != "ES" || v.charAt(2) == "0") event.rc = false;`, " ES-12 ", false, true, "", true},
		{"cadena mala", `var v = event.value.trim().replace("-", ""); if (v.substr(0, 2) != "ES" || v.charAt(2) == "0") event.rc = false;`, "ES-01", false, false, "", true},
		{"toUpperCase", `if (event.value != event.value.toUpperCase()) event.rc = false;`, "AbC", false, false, "", true},
		{"AFMakeNumber", `var n = AFMakeNumber(event.value); if (n == null || n > 3) event.rc = false;`, "2,5", false, true, "", true},
		{"AFMakeNumber nulo", `var n = AFMakeNumber(event.value); if (n == null || n > 3) event.rc = false;`, "x", false, false, "", true},
		{"aviso con campo", `app.alert("Ya está " + this.getField("x").value); event.rc = false;`, "1", false, false, "Ya está otro", true},
		{"solo rechaza", `event.rc = false;`, "lo que sea", false, false, "", true},
		{"cero es falso", `event.rc = 0;`, "1", false, false, "", true},
		// Pulsaciones: se teclea letra a letra y luego se confirma.
		{"solo cifras", `if (!event.willCommit && "0123456789".indexOf(event.change) < 0) event.rc = false;`, "12a3", true, false, "", true},
		{"solo cifras bien", `if (!event.willCommit && "0123456789".indexOf(event.change) < 0) event.rc = false;`, "123", true, true, "", true},
		{"al confirmar", `if (event.willCommit && event.value.length > 0 && event.value.length < 5) { app.alert("Mínimo 5"); event.rc = false; }`, "123", true, false, "Mínimo 5", true},
		{"AFMergeChange", `var v = AFMergeChange(event); if (v.length > 4) event.rc = false;`, "12345", true, false, "", true},
		{"AFMergeChange bien", `var v = AFMergeChange(event); if (v.length > 4) event.rc = false;`, "1234", true, true, "", true},
		{"selección", `if (!event.willCommit && event.selStart != event.value.length) event.rc = false;`, "abc", true, true, "", true},
		{"una letra", `if (event.change == "x") event.rc = false;`, "axb", true, false, "", true},
		// Lo que no se entiende no decide nada.
		{"cambia el valor", `event.value = event.value.toUpperCase();`, "abc", false, true, "", false},
		{"objeto", `app.alert({cMsg: "x"}); event.rc = false;`, "1", false, true, "", false},
		{"pregunta", `app.alert("¿Seguro?", 2, 2); event.rc = false;`, "1", false, true, "", false},
		{"otra cosa de app", `app.launchURL("http://x"); event.rc = false;`, "1", false, true, "", false},
		{"aviso calculado", `app.alert(String(event.value)); event.rc = false;`, "1", false, true, "", false},
		{"expresión regular", `if (!/^\d+$/.test(event.value)) event.rc = false;`, "a", false, true, "", false},
		{"dólar", `if (event.value.replace("a", "$&") == "") event.rc = false;`, "a", false, true, "", false},
		{"sin fin", `while (true) { event.rc = false; }`, "1", false, true, "", false},
		{"sin fin al teclear", `while (!event.willCommit) {} if (event.value == "no") event.rc = false;`, "no", true, false, "", true},
		{"variable sin declarar", `if (nada) event.rc = false;`, "1", false, true, "", false},
		{"sin event", `app.alert("hola");`, "1", false, true, "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v, entendido := validarConGuion(c.guion, c.valor, c.tecleo, valorDe)
			if entendido != c.entendido || (entendido && (v.acepta != c.acepta || v.aviso != c.aviso)) {
				t.Fatalf("validarConGuion = %+v, %v; quería acepta=%v aviso=%q, %v", v, entendido, c.acepta, c.aviso, c.entendido)
			}
		})
	}
}

// Lo de validar no se cuela al calcular ni al dar formato.
func TestCadaUsoTocaLoSuyo(t *testing.T) {
	for guion, usos := range map[string][3]bool{
		`event.value = 1;`:                          {true, true, false},
		`event.rc = false;`:                         {false, false, true},
		`app.alert("x"); event.rc = false;`:         {false, false, true},
		`if (event.willCommit) event.rc = false;`:   {false, false, true},
		`var v = AFMergeChange(event);`:             {false, false, true},
		`var x = event.change;`:                     {false, false, true},
		`event.change = "x";`:                       {false, false, false},
		`event.willCommit = false;`:                 {false, false, false},
		`var f = event;`:                            {false, false, false},
		`AFMergeChange(this);`:                      {false, false, false},
		`event.value = util.printd("yy", 1);`:       {true, true, false},
		`event.value = event.value.substr(1, 2);`:   {true, true, false},
		`event.value = event.value.toSource();`:     {false, false, false},
		`event.value = event.value.constructor(1);`: {false, false, false},
	} {
		for i, uso := range []usoDeGuion{usoCalculo, usoFormato, usoValidacion} {
			_, err := analizarGuion(guion, uso)
			if (err == nil) != usos[i] {
				t.Errorf("%s en el uso %d: entendido=%v, quería %v", guion, uso, err == nil, usos[i])
			}
		}
	}
}

func TestLeerYEscribirFechas(t *testing.T) {
	fecha := func(s string) time.Time {
		t.Helper()
		f, err := time.Parse("2006-01-02 15:04:05", s)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	for _, c := range []struct {
		patron, texto, quiero string
	}{
		{"dd/mm/yyyy", "31.12.2026", "2026-12-31 00:00:00"},
		{"dd/mm/yyyy", "1/2/49", "2049-02-01 00:00:00"},
		{"dd/mm/yyyy", "1/2/50", "1950-02-01 00:00:00"},
		{"m/d", "2/29", "2000-02-29 00:00:00"},
		{"mm/yy", "12/26", "2026-12-01 00:00:00"},
		{"yyyymmdd", "2026 12 31", "2026-12-31 00:00:00"},
		{"dddd, d mmmm yyyy", "Thursday, 31 December 2026", "2026-12-31 00:00:00"},
		{"h:MM tt", "12:00 am", "2000-01-01 00:00:00"},
		{"h:MM tt", "12:00 PM", "2000-01-01 12:00:00"},
		{"m/d/yy h:MM tt", "1/2/26", "2026-01-02 00:00:00"},
		{"\\d\\a\\y d", "day 5", "2000-01-05 00:00:00"},
	} {
		got, ok := leerFecha(c.patron, c.texto)
		if !ok || !got.Equal(fecha(c.quiero)) {
			t.Errorf("leerFecha(%q, %q) = %v, %v; quería %s", c.patron, c.texto, got, ok, c.quiero)
		}
	}
	ref := fecha("2026-03-07 09:05:03")
	for patron, quiero := range map[string]string{
		"d/m/yy":                        "7/3/26",
		"dd/mm/yyyy HH:MM:ss":           "07/03/2026 09:05:03",
		"ddd d mmm, h:M tt":             "Sat 7 Mar, 9:5 am",
		"dddd d mmmm yyyy":              "Saturday 7 March 2026",
		"yyyy-mm-ddTHH:MM":              "2026-03-07T09:05",
		"\\d\\d: dd, y":                 "dd: 07, y",
		"t":                             "a",
		strings.Repeat("d", 80):         "",
		"yyyy" + strings.Repeat("y", 3): "2026",
	} {
		if got := escribirFecha(patron, ref); got != quiero {
			t.Errorf("escribirFecha(%q) = %q, quería %q", patron, got, quiero)
		}
	}
}

// formularioConReglas: un impreso con una pieza de cada clase de guion de
// pulsaciones y de validación, y dos que no se entienden.
func formularioConReglas(t *testing.T) []byte {
	t.Helper()
	tx := func(nombre, extra string) string {
		return fmt.Sprintf(`<< /Type /Annot /Subtype /Widget /FT /Tx /T (%s) /Rect [20 500 200 520] /DA (/Helv 10 Tf 0 g) %s >>`, nombre, extra)
	}
	js := func(claves ...string) string {
		var sb strings.Builder
		sb.WriteString("/AA <<")
		for i := 0; i+1 < len(claves); i += 2 {
			fmt.Fprintf(&sb, ` /%s << /S /JavaScript /JS (%s) >>`, claves[i], strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`).Replace(claves[i+1]))
		}
		return sb.String() + " >>"
	}
	campos := []string{
		tx("fecha", js("K", `AFDate_KeystrokeEx("dd/mm/yyyy");`, "F", `AFDate_FormatEx("dd/mm/yyyy");`)),
		tx("importe", js("K", `AFNumber_Keystroke(2, 2, 0, 0, "", true);`, "F", `AFNumber_Format(2, 2, 0, 0, " \u20AC", false);`)),
		tx("edad", js("V", `AFRange_Validate(true, 18, true, 99);`)),
		tx("nif", js("K", `AFSpecial_KeystrokeEx("99999999A");`)),
		// La tilde va escapada como en los impresos reales: un literal del PDF
		// se lee en PDFDocEncoding, y unos bytes UTF-8 saldrían cambiados.
		tx("codigo", js("V", `if (event.value.substr(0, 2) != "ES") { app.alert("El c\u00f3digo empieza por ES"); event.rc = false; }`)),
		tx("raro", js("K", `app.beep(0); event.rc = false;`)),
		tx("previo", `/V (abc) `+js("K", `AFNumber_Keystroke(0, 0, 0, 0, "", true);`)),
		tx("total", `/V (0) `+js("C", `AFSimple_Calculate("SUM", new Array("importe"));`, "K", `AFNumber_Keystroke(0, 0, 0, 0, "", true);`)),
		tx("hora", js("F", `AFTime_Format(1);`)),
	}
	refs := make([]string, len(campos))
	for i := range campos {
		refs[i] = fmt.Sprintf("%d 0 R", i+5)
	}
	objs := append([]string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [` + strings.Join(refs, " ") + `] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Annots [` + strings.Join(refs, " ") + `] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}, campos...)
	return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
}

// Rellenar con lo que el formulario admite escribe el valor como se dio y lo
// dibuja con su formato; con lo que no admite, no escribe nada y dice qué campo.
func TestRellenarRechazaLoQueElFormularioNoAdmite(t *testing.T) {
	doc := reabrir(t, formularioConReglas(t))
	salida, err := RellenarFormularioPDF(doc, map[string]string{
		"fecha": "1-2-26", "importe": "1234,5", "edad": "40", "nif": "12345678Z", "codigo": "ES12",
		"raro": "lo que sea", "previo": "abc", "total": "no se mira",
	})
	if err != nil {
		t.Fatalf("lo que el formulario admite se rechaza: %v", err)
	}
	d2 := reabrir(t, salida)
	for nombre, quiero := range map[string][2]string{
		"fecha":   {"1-2-26", "01/02/2026"},
		"importe": {"1234,5", "1.234,50 €"},
		"total":   {"1234.5", "1234.5"},
	} {
		c := campoDe(t, d2, nombre)
		if c.Valor != quiero[0] || c.formatoVisible(c.Valor) != quiero[1] {
			t.Errorf("%s: guardado %q, enseñado %q; quería %q", nombre, c.Valor, c.formatoVisible(c.Valor), quiero)
		}
		_, dibujo := dibujoDe(t, d2, objetoDeCampo(t, d2, nombre))
		if m := reGlifos.FindStringSubmatch(dibujo); len(m) != 2 || len(m[1]) != 4*len([]rune(quiero[1])) {
			t.Errorf("%s no se dibuja como %q:\n%s", nombre, quiero[1], dibujo)
		}
	}

	for _, c := range []struct {
		campo, valor, aviso string
	}{
		{"fecha", "31/02/2026", ""},
		{"fecha", "mañana", ""},
		{"importe", "1.234,50", ""},
		{"edad", "17", ""},
		{"edad", "99,5", ""},
		{"nif", "1234567Z", ""},
		{"codigo", "FR12", "El código empieza por ES"},
	} {
		_, err := RellenarFormularioPDF(doc, map[string]string{"edad": "30", c.campo: c.valor})
		var r *CampoRechazado
		if !errors.Is(err, ErrValorDeCampo) || !errors.As(err, &r) || r.Campo != c.campo || r.Aviso != c.aviso {
			t.Errorf("%s = %q: error %v; quería ErrValorDeCampo en %q con aviso %q", c.campo, c.valor, err, c.campo, c.aviso)
			continue
		}
		f := DescribeOperationError(err)
		if f.Code != "pdf_field_invalid" || f.Status != 422 || f.Params["field"] != c.campo || f.Params["alert"] != c.aviso {
			t.Errorf("%s: se describe como %+v", c.campo, f)
		}
		if d := DescribeDeviceError(err); d.Code != f.Code || d.Params["field"] != c.campo {
			t.Errorf("%s: en el dispositivo se describe como %+v", c.campo, d)
		}
	}
}

// Lo que la pantalla recibe para avisar al vuelo y enseñar un ejemplo.
func TestFormatoQueLlegaALaPantalla(t *testing.T) {
	doc := reabrir(t, formularioConReglas(t))
	cien, dieciocho := 99.0, 18.0
	for nombre, quiero := range map[string]*FormatoCampo{
		"fecha":   {Clase: "fecha", Patron: "dd/mm/yyyy", Ejemplo: "31/12/2026", Admite: admiteFecha("dd/mm/yyyy")},
		"importe": {Clase: "numero", Ejemplo: "1234,56 → 1.234,56 €", Admite: admiteNumeroComa},
		"edad":    {Minimo: &dieciocho, Maximo: &cien},
		"nif":     {Clase: "mascara", Patron: "99999999A", Ejemplo: "12345678A", Admite: admiteMascara("99999999A")},
		"hora":    {Clase: "hora", Patron: "h:MM tt", Ejemplo: "2:30 pm"},
		"codigo":  nil,
		"raro":    nil,
	} {
		got := campoDe(t, doc, nombre).Formato
		if textoDeFormato(got) != textoDeFormato(quiero) {
			t.Errorf("%s: %s, quería %s", nombre, textoDeFormato(got), textoDeFormato(quiero))
		}
	}
}

func textoDeFormato(f *FormatoCampo) string {
	if f == nil {
		return "nil"
	}
	extremo := func(v *float64) string {
		if v == nil {
			return "-"
		}
		return fmt.Sprint(*v)
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s", f.Clase, f.Patron, f.Ejemplo, f.Admite, extremo(f.Minimo), extremo(f.Maximo))
}

// Un aviso desmesurado se recorta: es texto del documento, no del programa, y
// acaba en la pantalla y en el cuerpo del error.
func TestAvisoLargoSeRecorta(t *testing.T) {
	largo := strings.Repeat("a", maxAvisoCampo+100)
	c := CampoFormulario{Nombre: "x", Tipo: CampoTexto, validacion: `app.alert("` + largo + `"); event.rc = false;`}
	var rechazo *CampoRechazado
	if err := c.rechazo("1", nil); !errors.As(err, &rechazo) {
		t.Fatalf("rechazo = %v", err)
	}
	if got := []rune(rechazo.Aviso); len(got) != maxAvisoCampo+1 || got[maxAvisoCampo] != '…' {
		t.Errorf("el aviso tiene %d letras", len(got))
	}
}

func FuzzValidacionGuion(f *testing.F) {
	f.Add(`if (event.value.length != 9) { app.alert("Nueve: " + event.value); event.rc = false; }`, "12345678")
	f.Add(`var v = AFMergeChange(event); if (v.substr(-2, 1) == "x") event.rc = false;`, "abxc")
	f.Add(`var d = util.scand("dd/mm/yyyy", event.value); if (d < util.scand("d/m/y", "1/1/2026")) event.rc = 0;`, "31/12/2025")
	f.Add(`AFSpecial_KeystrokeEx("(999) AAA-*");`, "(123) abc-loquesea")
	f.Add(`AFDate_KeystrokeEx("dddd d mmmm yyyy h:MM:ss tt");`, "Monday 1 June 2026 1:02:03 pm")
	f.Add(`AFDate_KeystrokeEx("s0");`, "450")
	f.Add(`event.value = event.value.replace("\u20AC", "").indexOf("\x41");`, "1 €")
	f.Fuzz(func(t *testing.T, guion, valor string) {
		valorDe := func(string) (string, bool) { return valor, true }
		validarConGuion(guion, valor, true, valorDe)
		validarConGuion(guion, valor, false, valorDe)
		formatearConGuion(guion, valor)
		if p, ok := pulsacionDeAcrobat(guion); ok {
			// Una expresión que no compila rechazaría todo: sería inventar un rechazo.
			cliente, err := regexp.Compile(p.admite)
			if err != nil {
				t.Fatalf("%s: la expresión %q no compila: %v", guion, p.admite, err)
			}
			if p.cumple(valor) && valor != "" && !cliente.MatchString(valor) {
				t.Fatalf("%s: la pantalla rechazaría %q, que el motor admite", guion, valor)
			}
			if !p.cumple(p.ejemplo) {
				t.Fatalf("%s: el ejemplo %q no se admite", guion, p.ejemplo)
			}
		}
		formatoDeAcrobat(guion, valor)
		formatoEsperado(guion, guion, guion)
		if t, ok := leerFecha(guion, valor); ok {
			escribirFecha(guion, t)
		}
		conMascara(guion, valor)
	})
}

// El ejemplo es un valor que se admite: si el rango de AFRange_Validate deja
// fuera el de siempre, se enseña el extremo del que se sale, y nada si el rango
// no admite ningún número (xfdfJavaScriptForms.pdf de iText: de 1 a 4).
func TestEjemploDentroDelRango(t *testing.T) {
	for _, c := range []struct{ formato, pulsacion, validacion, quiero string }{
		{`AFNumber_Format(3, 3, 0, 0, "$ ", true);`, `AFNumber_Keystroke(3, 3, 0, 0, "$ ", true);`, `AFRange_Validate(true, 1, true, 4);`, "4 → $ 4,000"},
		{`AFNumber_Format(2, 0, 0, 0, "", true);`, "", `AFRange_Validate(true, 5000, false, 0);`, "5000 → 5,000.00"},
		{"", `AFPercent_Keystroke(1, 0);`, `AFRange_Validate(false, 0, true, 0.1);`, "0.1"},
		{"", `AFNumber_Keystroke(2, 2, 0, 0, "", true);`, `AFRange_Validate(true, -2.5, true, -1);`, "-1"},
		{"", `AFNumber_Keystroke(2, 2, 0, 0, "", true);`, `AFRange_Validate(true, 0, true, 9999);`, "1234,56"},
		{"", `AFNumber_Keystroke(2, 2, 0, 0, "", true);`, `AFRange_Validate(true, 10, true, 5);`, ""},
		{"", "", `AFRange_Validate(true, 1, true, 4);`, ""},
	} {
		f := formatoEsperado(c.formato, c.pulsacion, c.validacion)
		if f == nil || f.Ejemplo != c.quiero {
			t.Errorf("%s %s: ejemplo %s, quería %q", c.pulsacion, c.validacion, textoDeFormato(f), c.quiero)
			continue
		}
		if ej, _, _ := strings.Cut(f.Ejemplo, " → "); !dentroDeRango(ej, f.Minimo, f.Maximo) {
			t.Errorf("%s: el ejemplo %q se sale del rango", c.validacion, ej)
		}
	}
}
