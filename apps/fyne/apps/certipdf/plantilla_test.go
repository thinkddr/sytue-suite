// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

type driveConFalloAlSubir struct {
	driveDePrueba
}

func (*driveConFalloAlSubir) Upload(context.Context, string, string, string, io.Reader, int64) (api.File, error) {
	return api.File{}, errors.New("upload_failed")
}

// Con `pdf` en la portada aparece «Desde una plantilla» debajo de «En blanco», en escritorio y
// móvil; sin `pdf` ni `AlPlantilla` no altera el diseño clásico.
func TestPortadaMuestraPlantillasCuandoHayPDF(t *testing.T) {
	d := &driveDePrueba{contenido: map[string][][]byte{}}
	pdf, err := api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil).WithPrivateDrive(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, ancho := range []float32{1280, 360} {
		p := NuevaPantalla(traductorES(t))
		p.AlCrear, p.AlElegir, p.AlEscanear, p.AlPegar = func() {}, func() {}, func() {}, func() {}
		w := ventanaSinRelleno(p.Objeto())
		w.Resize(fyne.NewSize(ancho, 800))
		p.MostrarPortada(pdf, "es")
		p.Portada.Lista = recientesDePrueba()
		p.Portada.Recomponer()
		w.Resize(fyne.NewSize(ancho, 801))
		w.Resize(fyne.NewSize(ancho, 800))

		m := p.Portada.marco
		if m.accesoPlantilla == nil {
			t.Fatalf("a %g no aparece la tarjeta de plantillas", ancho)
		}
		a1, a2 := absoluta(m.acceso), absoluta(m.accesoPlantilla)
		if a2.Y < a1.Y+m.acceso.Size().Height || m.accesoPlantilla.Size().Width <= 0 || m.accesoPlantilla.Size().Height <= 0 {
			t.Errorf("a %g, accesoPlantilla mal colocado: blanco=%v (%v), plantilla=%v (%v)", ancho, a1, m.acceso.Size(), a2, m.accesoPlantilla.Size())
		}
		if ancho == 1280 {
			ab := absoluta(m.abrir)
			if a2.X+m.accesoPlantilla.Size().Width > ab.X {
				t.Errorf("a 1280, accesoPlantilla (%v, %v) pisa la zona de abrir (%v)", a2, m.accesoPlantilla.Size(), ab)
			}
		} else {
			ab := absoluta(m.abrir)
			if ab.Y < a2.Y+m.accesoPlantilla.Size().Height {
				t.Errorf("a 360, la zona de abrir (%v) pisa accesoPlantilla (%v, %v)", ab, a2, m.accesoPlantilla.Size())
			}
		}
		test.Tap(m.accesoPlantilla)
		if p.dialogo == nil || p.dialogo.dlg.Titulo != p.t("pdf.template.title") {
			t.Fatalf("a %g, pulsar plantilla abre %+v", ancho, p.dialogo)
		}
		p.dialogo.descartar()
		soltar(p, w)
	}
}

// Crear un PDF desde una plantilla valida las opciones, genera el PDF con el motor, lo sube a
// /PDF/ y lo abre con el número de páginas, tamaño y orientación pedidos.
func TestCrearPDFDesdePlantilla(t *testing.T) {
	d := &driveDePrueba{contenido: map[string][][]byte{}}
	pdf, err := api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil).WithPrivateDrive(d)
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductorES(t))
	p.Idioma = "es"
	p.AlCrear, p.AlElegir, p.AlEscanear, p.AlPegar = func() {}, func() {}, func() {}, func() {}
	var abiertas []string
	p.AlAbrirRuta = func(ruta string) {
		abiertas = append(abiertas, ruta)
		p.Cargar()
		doc, err := AbrirDocumento(t.Context(), pdf, ruta)
		if err != nil {
			p.FalloAlAbrir(err)
			return
		}
		p.Abrir(doc)
	}
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(func() { p.Callar(); p.dejarDocumento(); soltar(p, w) })
	w.Resize(fyne.NewSize(1280, 800))
	p.MostrarPortada(pdf, "es")

	test.Tap(p.Portada.marco.accesoPlantilla)
	hasta(t, func() bool { return p.dialogo != nil })
	a := p.dialogo

	// Están las ocho plantillas y los cuatro tamaños de papel.
	selPlantilla := selectorDe(t, a, p.t("pdf.template.pick"))
	esperadas := make([]string, len(motor.PlantillasPDF()))
	for i, id := range motor.PlantillasPDF() {
		esperadas[i] = p.t("pdf.template.kind." + id)
	}
	if !slices.Equal(selPlantilla.Opciones, esperadas) {
		t.Errorf("plantillas = %q, quiero %q", selPlantilla.Opciones, esperadas)
	}
	selTamano := selectorDe(t, a, p.t("pdf.template.size"))
	if quiero := []string{p.t("layout.size.a4"), p.t("layout.size.letter"), "A5", "A3"}; !slices.Equal(selTamano.Opciones, quiero) {
		t.Errorf("tamaños = %q, quiero %q", selTamano.Opciones, quiero)
	}

	// Validación del número de páginas (1..20).
	campoPaginas := entradaDe(t, a, p.t("pdf.template.pages"))
	for _, malo := range []string{"0", "21", "abc", ""} {
		campoPaginas.PonerTexto(malo)
		if !campoPaginas.Invalida || !a.botonAplicar.Inerte {
			t.Errorf("con %q páginas debería desactivar crear (invalida=%v, inerte=%v)", malo, campoPaginas.Invalida, a.botonAplicar.Inerte)
		}
	}
	campoPaginas.PonerTexto("2")
	if campoPaginas.Invalida || a.botonAplicar.Inerte {
		t.Error("con 2 páginas debería dejar crear")
	}

	// Elegir factura, Carta, horizontal, 2 páginas y título propio.
	elegirDe(t, a, p.t("pdf.template.pick"), p.t("pdf.template.kind.factura"))
	elegirDe(t, a, p.t("pdf.template.size"), p.t("layout.size.letter"))
	marcarEn(t, a, p.t("pdf.template.landscape"))
	entradaDe(t, a, p.t("pdf.template.docTitle")).PonerTexto("Factura Abril")

	pulsarDelPie(t, a)
	abierto(t, p)
	if p.dialogo != nil {
		t.Error("el diálogo sigue abierto tras crear la plantilla")
	}
	if !slices.Equal(abiertas, []string{"/PDF/Factura Abril.pdf"}) {
		t.Errorf("se abrió %q", abiertas)
	}
	if p.Contenido == nil || p.Contenido.Total != 2 {
		t.Fatalf("páginas abiertas = %+v", p.Contenido)
	}
	pag := p.Contenido.Paginas[0]
	if pag.Ancho <= pag.Alto || pag.Ancho < 790 || pag.Alto < 610 {
		t.Errorf("esperaba Carta horizontal (~792×612), salió %.1f×%.1f", pag.Ancho, pag.Alto)
	}
	if texto := textoDelPDF(t, d.datosDe(t, "Factura Abril.pdf"), ""); !strings.Contains(texto, "Factura Abril") {
		t.Errorf("el PDF creado no lleva el título: %q", texto)
	}
}

// Si falla la subida, el diálogo avisa sin cerrarse y vuelve a dejar intentarlo.
func TestPlantillaFallaSinColgar(t *testing.T) {
	d := &driveConFalloAlSubir{driveDePrueba: driveDePrueba{contenido: map[string][][]byte{}}}
	pdf, err := api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil).WithPrivateDrive(d)
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductorES(t))
	p.Idioma = "es"
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(func() { p.Callar(); p.dejarDocumento(); soltar(p, w) })
	w.Resize(fyne.NewSize(1280, 800))
	p.MostrarPortada(pdf, "es")

	p.AbrirPlantilla(pdf)
	hasta(t, func() bool { return p.dialogo != nil })
	a := p.dialogo
	pulsarDelPie(t, a)
	hasta(t, func() bool { return a.fallo != "" && !a.botonAplicar.Inerte })
	if p.dialogo != a {
		t.Error("un fallo al crear cierra el diálogo")
	}
}
