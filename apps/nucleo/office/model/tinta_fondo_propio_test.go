// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// TestTintaSobreFondoPropio: con fondo propio, la tinta del tema se queda si se lee (3:1);
// si no, y el fondo del tema se lee mejor, el par se invierte. Sin fondo propio no cambia.
func TestTintaSobreFondoPropio(t *testing.T) {
	t.Parallel()
	casos := []struct {
		nombre, fondo, temaFondo, tinta, quiero string
	}{
		{"Carbón sobre azul claro", "#BFDBFE", "0A0A0A", "FFFFFF", "0A0A0A"},
		{"Carbón sobre su propio negro", "#0A0A0A", "0A0A0A", "FFFFFF", "FFFFFF"},
		{"Pizarra sobre azul claro", "#BFDBFE", "475569", "FFFFFF", "475569"},
		{"Cielo sobre negro", "#0A0A0A", "BFDBFE", "0A0A0A", "BFDBFE"},
		{"Papel sobre azul claro", "#BFDBFE", "FFFFFF", "0A0A0A", "0A0A0A"},
		{"con almohadilla", "#bfdbfe", "#0A0A0A", "#FFFFFF", "#0A0A0A"},
		{"sin fondo propio", "", "0A0A0A", "FFFFFF", "FFFFFF"},
		{"transparente", "transparent", "0A0A0A", "FFFFFF", "FFFFFF"},
		{"fondo que no es un color", "url(x)", "0A0A0A", "FFFFFF", "FFFFFF"},
		// Un tema propio de poco contraste: invertir no ganaría nada.
		{"invertir no mejora", "#FFFFFF", "FEFEFE", "EEEEEE", "EEEEEE"},
	}
	for _, c := range casos {
		if got := TintaSobreFondoPropio(c.fondo, c.temaFondo, c.tinta); got != c.quiero {
			t.Errorf("%s: %q, quiero %q", c.nombre, got, c.quiero)
		}
	}
}

// presentacionInvertida es Carbón (blanco sobre negro) con la primera diapositiva sobre
// azul claro, donde el blanco no se lee, y la segunda con el fondo del tema.
const presentacionInvertida = `{"theme":"carbon","slides":[` +
	`{"id":"a","bg":"#BFDBFE","boxes":[{"id":"t","x":5,"y":5,"w":90,"h":30,"kind":"text","html":"<h1>Ciclo y reparto</h1>"}],` +
	`"connectors":[{"id":"c","from":{"x":10,"y":80},"to":{"x":90,"y":80}}]},` +
	`{"id":"b","boxes":[{"id":"u","x":5,"y":5,"w":90,"h":30,"kind":"text","html":"<p>Resto</p>"}]}]}`

// TestPptxInvierteLosColoresDeLaDiapositivaConFondoClaro: el texto del .pptx sale del tx1
// del esquema; la diapositiva de fondo claro lo invierte con su overrideClrMapping, y la
// otra sigue el patrón.
func TestPptxInvierteLosColoresDeLaDiapositivaConFondoClaro(t *testing.T) {
	t.Parallel()
	parts := zipParts(t, exportarPptx(t, presentacionInvertida))
	mustContain(t, "slide1.xml", parts["ppt/slides/slide1.xml"], `<a:overrideClrMapping bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2"`)
	mustContain(t, "slide2.xml", parts["ppt/slides/slide2.xml"], `<a:masterClrMapping/>`)
	if strings.Contains(parts["ppt/slides/slide2.xml"], "overrideClrMapping") {
		t.Error("la diapositiva con el fondo del tema no tiene por qué invertir nada")
	}
}

// TestOdpTintaInvertidaEnLaDiapositivaConFondoClaro: en el .odp, la tinta va en el estilo
// «standard»; las cajas y los conectores de la diapositiva de fondo claro cuelgan de uno
// con la tinta invertida.
func TestOdpTintaInvertidaEnLaDiapositivaConFondoClaro(t *testing.T) {
	t.Parallel()
	parts := zipParts(t, exportarOdp(t, presentacionInvertida))
	estilos, contenido := parts["styles.xml"], parts["content.xml"]
	mustContain(t, "styles.xml", estilos, `<style:style style:name="Sytue_20_tinta_20_invertida" style:family="graphic" style:parent-style-name="standard">`+
		`<style:text-properties fo:color="#0A0A0A"/></style:style>`)
	_, resto := tras(t, contenido, `draw:name="Diapositiva 1"`)
	pag, pag2 := tras(t, resto, `draw:name="Diapositiva 2"`)
	_, marco := tras(t, pag, `<draw:frame draw:style-name="`)
	marco, _ = tras(t, marco, `"`)
	mustContain(t, "content.xml", contenido, `style:name="`+marco+`" style:family="graphic" style:parent-style-name="Sytue_20_tinta_20_invertida"`)
	_, conector := tras(t, pag, `<draw:connector draw:style-name="`)
	conector, _ = tras(t, conector, `"`)
	_, estilo := tras(t, contenido, `style:name="`+conector+`"`)
	estilo, _ = tras(t, estilo, `</style:style>`)
	if !strings.Contains(estilo, `svg:stroke-color="#0A0A0A"`) {
		t.Errorf("el conector de la diapositiva clara no lleva la tinta invertida: %s", estilo)
	}
	if strings.Contains(pag2, "invertid") {
		t.Error("la diapositiva con el fondo del tema no tiene por qué invertir nada")
	}
}

// tras parte s en lo de antes y lo de después de sep; falla si no está.
func tras(t *testing.T, s, sep string) (antes, despues string) {
	t.Helper()
	antes, despues, ok := strings.Cut(s, sep)
	if !ok {
		t.Fatalf("falta %q", sep)
	}
	return antes, despues
}

// TestMiniaturaEscribeConLaTintaQueSeLee: la miniatura de Drive escribe el título de la
// diapositiva clara en oscuro, no en el blanco del tema que no se ve.
func TestMiniaturaEscribeConLaTintaQueSeLee(t *testing.T) {
	t.Parallel()
	img := miniaturaDe(t, KindPresentation, presentacionInvertida)
	oscuros := 0
	for y := 13; y < 94; y++ {
		for x := 24; x < 456; x++ {
			if p := rgb(img, x, y); int(p[0])+int(p[1])+int(p[2]) < 200 {
				oscuros++
			}
		}
	}
	if oscuros < 300 {
		t.Errorf("el título sobre azul claro no se lee: %d píxeles oscuros", oscuros)
	}
}
