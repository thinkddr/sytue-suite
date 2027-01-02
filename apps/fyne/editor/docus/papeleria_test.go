// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
)

const origenDePrueba = `{"fields":["Nombre","Calle"],"records":[{"Nombre":"Ana","Calle":"Mayor 1"},{"Nombre":"Luis","Calle":""},{"Nombre":"Eva","Calle":"Real 3"}]}`

func lineasDe(textos ...string) string {
	return papeleria.Lineas(strings.Join(textos, "\n"), []string{"Nombre", "Calle"})
}

// TestHacerUnSobre por el cuadro: lo que hubiera se sustituye después de preguntar, se queda el origen
// de datos, el folio pasa a ser del tamaño del sobre, y todo se deshace de una vez.
func TestHacerUnSobre(t *testing.T) {
	f, w := conVentana(t, "<p>Una carta</p>", fyne.NewSize(1280, 900))
	f.ctx.Mandar(cmdOrigen, origenDePrueba)
	antes, pagina := htmlDe(f), f.pagina
	x := abrirPieza(f.ctx, f)
	if x == nil || x.antes != nil || x.guardar.Inerte || x.guardar.Texto != "Insertar" || x.tipo.Elegida != enSobre {
		t.Fatalf("de entrada, un sobre corriente: %+v", x)
	}
	x.remite.PonerTextoAlFinal("Sytue\nMadrid")
	x.meterCampo(1)
	x.destino.Pegar("\n")
	x.meterCampo(2)
	if got := x.destino.Texto(); got != "«Nombre»\n«Calle»" || x.campo.Elegida != 0 {
		t.Fatalf("los campos donde está el cursor: %q", got)
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_SOBRE_CUADRO")
	x.hacer()
	if htmlDe(f) != antes {
		t.Fatal("con algo escrito, antes se pregunta")
	}
	confirmar := botonConTexto(w, "Reemplazar documento")
	if confirmar == nil {
		t.Fatal("no se pregunta")
	}
	confirmar.Tapped(nil)
	p := papeleria.SobreDe(220, 110)
	if got := htmlDe(f); !strings.HasPrefix(got, p.CapaPagina()) || !strings.Contains(got, "data-sytue-mailmerge") ||
		!strings.HasSuffix(got, p.Tabla([]string{lineasDe("Sytue", "Madrid"), lineasDe("«Nombre»", "«Calle»")})) || !f.doc.Guardable() {
		t.Fatalf("el sobre:\n%s", got)
	}
	if ancho, alto := f.pagina.medidas(); abs(ancho-831.5) > 0.1 || abs(alto-415.75) > 0.1 {
		t.Errorf("el folio mide %.2f × %.2f", ancho, alto)
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_SOBRE_FOLIO")
	f.deshacer()
	if htmlDe(f) != antes || f.pagina != pagina {
		t.Errorf("deshacer: %s, %+v", htmlDe(f), f.pagina)
	}
}

// botonConTexto es el botón a la vista con ese rótulo, o nil.
func botonConTexto(w fyne.Window, texto string) *ui.Boton {
	for _, o := range (&camara{w: w}).todos() {
		if b, ok := o.(*ui.Boton); ok && b.Texto == texto {
			return b
		}
	}
	return nil
}

// TestCambiarUnasEtiquetas: el cuadro se abre con lo que hay, el texto que no se toca conserva su
// formato, y de unas etiquetas se pasa a un sobre sin perderlo.
func TestCambiarUnasEtiquetas(t *testing.T) {
	p := papeleria.Medidas[12]
	negrita := "<p><b>Ana</b></p><p>Mayor 1</p>"
	f, _ := conVentana(t, p.CapaPagina()+p.Tabla(slices.Repeat([]string{negrita}, 24)), fyne.NewSize(1280, 900))
	x := abrirPieza(f.ctx, f)
	if x.antes == nil || x.tipo.Elegida != enEtiquetas || x.medida[enEtiquetas].Elegida != 12 || x.destino.Texto() != "Ana\nMayor 1" || x.guardar.Texto != "Actualizar" {
		t.Fatalf("no se abre con lo que hay: %+v", x)
	}
	x.medida[enEtiquetas].Elegida = 0
	x.elegir(0)
	x.hacer()
	if got, quiero := htmlDe(f), papeleria.Medidas[0].CapaPagina()+papeleria.Medidas[0].Tabla([]string{negrita, negrita}); got != quiero {
		t.Fatalf("con otra medida:\n%s\n%s", got, quiero)
	}

	x = abrirPieza(f.ctx, f)
	x.tipo.Elegida = enSobre
	x.tipo.AlElegir(enSobre)
	x.remite.PonerTextoAlFinal("Sytue")
	x.hacer()
	sobre := papeleria.SobreDe(220, 110)
	if got, quiero := htmlDe(f), sobre.CapaPagina()+sobre.Tabla([]string{lineasDe("Sytue"), negrita}); got != quiero {
		t.Fatalf("de etiquetas a sobre:\n%s\n%s", got, quiero)
	}
}

// TestUnaHojaDeEtiquetasEmpezada: se dice en cuál se sigue, las de antes se quedan en blanco y no se
// llevan ningún registro, y unas ya combinadas se corren sin perder ninguna.
func TestUnaHojaDeEtiquetasEmpezada(t *testing.T) {
	f, w := conVentana(t, "<p><br></p>", fyne.NewSize(1280, 900))
	f.ctx.Mandar(cmdOrigen, origenDePrueba)
	x := abrirPieza(f.ctx, f)
	x.tipo.Elegida = enEtiquetas
	x.tipo.AlElegir(enEtiquetas)
	x.medida[enEtiquetas].Elegida = 1 // cuatro por hoja
	x.elegir(1)
	x.destino.PonerTextoAlFinal("«Nombre»")
	for _, mala := range []string{"", "0", "5", "1,5", "x"} {
		x.desde.PonerTexto(mala)
		if !x.guardar.Inerte || !x.desde.Invalida {
			t.Errorf("%q vale", mala)
		}
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ETIQUETAS_MAL")
	x.desde.PonerTexto("3")
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ETIQUETAS_EMPEZADA")
	x.hacer()
	p := papeleria.Medidas[1]
	ficha := lineasDe("«Nombre»")
	if got := htmlDe(f); !strings.HasSuffix(got, p.Tabla([]string{"", "", ficha, ficha})) {
		t.Fatalf("la hoja:\n%s", got)
	}
	pieza := f.doc.PiezaDe()
	if pieza.Gastadas != 2 {
		t.Errorf("gastadas: %d", pieza.Gastadas)
	}

	linea := func(s string) string { return papeleria.Lineas(s, nil) }
	f.Cargar(p.CapaPagina() + p.Tabla([]string{"", "", linea("Ana"), linea("Luis"), linea("Eva")}))
	x = abrirPieza(f.ctx, f)
	if x.desde.Texto() != "3" || x.destino.Texto() != "Ana" {
		t.Fatalf("se abre con lo que hay: %q %q", x.desde.Texto(), x.destino.Texto())
	}
	x.desde.PonerTexto("2")
	x.hacer()
	if got := htmlDe(f); !strings.HasSuffix(got, p.Tabla([]string{"", linea("Ana"), linea("Luis"), linea("Eva")})) {
		t.Fatalf("corridas:\n%s", got)
	}
}

// TestElRemiteSeRecuerda si se pide, y se olvida al dejar de pedirlo.
func TestElRemiteSeRecuerda(t *testing.T) {
	alm := almacenDePrueba{}
	antes := editor.Personal
	editor.Personal = alm
	t.Cleanup(func() { editor.Personal = antes })
	abrir := func() *dialogoPieza {
		f, _ := conVentana(t, "<p><br></p>", fyne.NewSize(1280, 900))
		return abrirPieza(f.ctx, f)
	}
	x := abrir()
	x.remite.PonerTextoAlFinal("Sytue\nMadrid")
	x.hacer()
	if editor.Remite() != "" {
		t.Fatal("sin pedirlo no se guarda")
	}
	x = abrir()
	x.remite.PonerTextoAlFinal("Sytue\nMadrid")
	x.recordar.AlCambiar(true)
	x.hacer()
	if x = abrir(); x.remite.Texto() != "Sytue\nMadrid" || !x.recordar.Marcada {
		t.Fatalf("no se recuerda: %q", x.remite.Texto())
	}
	x.recordar.AlCambiar(false)
	x.hacer()
	if editor.Remite() != "" {
		t.Error("al dejar de pedirlo se olvida")
	}
}

// TestUnaPiezaQueNoCabe se dice y no se puede guardar; con los decimales de aquí se entiende.
func TestUnaPiezaQueNoCabe(t *testing.T) {
	f, w := conVentana(t, "<p><br></p>", fyne.NewSize(1280, 900))
	x := abrirPieza(f.ctx, f)
	x.tipo.Elegida = enEtiquetas
	x.tipo.AlElegir(enEtiquetas)
	x.medida[enEtiquetas].Elegida = len(papeleria.Medidas)
	x.elegir(len(papeleria.Medidas))
	columnas := x.numeros[enEtiquetas][2]
	for _, mal := range []string{"4", "2.5", "", "x", "NaN", "Inf", "-1"} {
		columnas.PonerTexto(mal)
		if x.vale || !x.guardar.Inerte || !columnas.Invalida || !x.aviso.Visible() {
			t.Errorf("%q columnas no valen", mal)
		}
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ETIQUETAS_CUADRO")
	columnas.PonerTexto("2")
	x.numeros[enEtiquetas][0].PonerTexto("70,5")
	if !x.vale || x.guardar.Inerte || columnas.Invalida || x.aviso.Visible() || x.pieza.Ancho != 70.5 {
		t.Fatalf("70,5 de ancho sí vale: %+v", x.pieza)
	}
	x.hacer() // vacío: sin preguntar
	if p := f.doc.PiezaDe(); p == nil || p.Columnas != 2 || len(f.cajas) != 16 {
		t.Errorf("la hoja a medida: %+v", p)
	}
}

// TestLasEtiquetasEnElFolio: cada celda en su sitio y de su medida, con su registro en la vista previa,
// y combinar deja una etiqueta por registro.
func TestLasEtiquetasEnElFolio(t *testing.T) {
	f, w := conVentana(t, "<p><br></p>", fyne.NewSize(1280, 900))
	f.ctx.Mandar(cmdOrigen, origenDePrueba)
	x := abrirPieza(f.ctx, f)
	x.tipo.Elegida = enEtiquetas
	x.tipo.AlElegir(enEtiquetas)
	x.destino.PonerTextoAlFinal("«Nombre»\n«Calle»\nEspaña")
	x.hacer()
	p := papeleria.Medidas[12]
	tm := f.cajas[0].tabla
	if tm == nil || len(tm.celdas) != 24 || !tm.guias {
		t.Fatalf("no se maqueta como una hoja de etiquetas: %+v", tm)
	}
	for i, cm := range tm.celdas {
		x, y := papeleria.PX(p.Ancho)*float64(i%3), papeleria.PX(p.Alto)*float64(i/3)
		if math.Abs(float64(cm.x)-x) > 0.1 || math.Abs(float64(cm.y)-y) > 0.1 || math.Abs(float64(cm.w)-papeleria.PX(p.Ancho)) > 0.1 ||
			math.Abs(float64(cm.h)-papeleria.PX(p.Alto)) > 0.1 {
			t.Fatalf("la etiqueta %d en (%.2f, %.2f), de %.2f × %.2f", i, cm.x, cm.y, cm.w, cm.h)
		}
	}
	if _, total := f.paginas(); total != 1 {
		t.Errorf("una hoja ocupa %d páginas", total)
	}
	f.VistaPrevia(1)
	var nombres []string
	for _, b := range f.bloques {
		for _, tr := range b.Tramos {
			if tr.Campo == "Nombre" {
				nombres = append(nombres, tr.Rotulo)
			}
		}
	}
	if !slices.Equal(nombres[:4], []string{"Luis", "Eva", "", ""}) {
		t.Errorf("la vista previa desde el segundo: %q", nombres[:4])
	}
	f.VistaPrevia(0)
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ETIQUETAS_FOLIO")
	f.VistaPrevia(-1)
	f.ctx.Mandar(cmdReemplazar, "")
	pieza := f.doc.PiezaDe()
	if pieza == nil || !slices.Equal(pieza.Textos[:4], []string{"Ana\nMayor 1\nEspaña", "Luis\nEspaña", "Eva\nReal 3\nEspaña", ""}) || strings.Contains(htmlDe(f), "data-page-break") {
		t.Fatalf("combinado: %+v", pieza)
	}
}

// TestUnaPiezaNoSustituyeLoAjeno: con una sección que solo cambian otros no se pone, y se dice.
func TestUnaPiezaNoSustituyeLoAjeno(t *testing.T) {
	const html = `<section data-sytue-seccion="s1"><p>De otra persona</p></section><p>Mío</p>`
	f := folioCon(t, html)
	f.Ajeno = true
	avisos := 0
	f.AvisarAjena = func() { avisos++ }
	f.Mandar(editor.SobresEtiquetas, `{"pieza":"sobre 220 110 110 55","celdas":["",""]}`)
	if htmlDe(f) != html || avisos != 1 {
		t.Errorf("%d avisos: %s", avisos, htmlDe(f))
	}
	// Una macro escrita a mano no mete lo que no se entiende.
	f = folioCon(t, `<p>x</p>`)
	for _, mal := range []string{"", "{", `{"pieza":"sobre 1 1 1 1"}`, `{"pieza":"sobre 220 110 110 55","celdas":["<script>x</script>"]}`} {
		f.Mandar(editor.SobresEtiquetas, mal)
		if htmlDe(f) != `<p>x</p>` {
			t.Errorf("%s: %s", mal, htmlDe(f))
		}
	}
}

// TestLasEtiquetasEnElTelefono caben a lo ancho, y el cuadro también.
func TestLasEtiquetasEnElTelefono(t *testing.T) {
	p := papeleria.Medidas[12]
	f, w := conVentana(t, p.CapaPagina()+p.Tabla(slices.Repeat([]string{lineasDe("Ana Pérez", "Mayor 1", "28001 Madrid")}, 24)), fyne.NewSize(390, 844))
	if !f.enReflujo() {
		t.Fatal("no fluye")
	}
	if tm := f.cajas[0].tabla; tm.ancho > f.anchoTexto()+0.5 || len(tm.celdas) != 24 {
		t.Errorf("mide %.1f y caben %.1f", tm.ancho, f.anchoTexto())
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ETIQUETAS_TELEFONO")
	if abrirPieza(f.ctx, f) == nil {
		t.Fatal("no se abre")
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ETIQUETAS_TELEFONO_CUADRO")
}
