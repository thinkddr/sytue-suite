// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"testing"
)

// Un trozo del contenido que no se deja decodificar no deja la página sin pintar:
// se pinta el resto, como en Foxit y pdf.js. Censurar, en cambio, se sigue negando.
func TestPintarSaltaElFlujoIlegible(t *testing.T) {
	bueno := "0 0 1 rg 10 10 50 50 re f"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents [4 0 R 5 0 R] >>`,
		"<< /Length 6 /Filter /PlateDecode >>\nstream\nbasura\nendstream",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(bueno), bueno),
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("pintar: %v", err)
	}
	if c := img.RGBAAt(30, 70); c.B < 200 || c.R > 50 {
		t.Errorf("el cuadrado azul del trozo bueno no se pintó: %v", c)
	}
	if _, err := d.contenidoDePagina(d.paginas[0]); !errors.Is(err, ErrPDFNoSoportado) {
		t.Errorf("fuera de pintar el contenido ilegible tiene que seguir fallando: %v", err)
	}
}

// «/Flatedecode» (mayúscula equivocada) se lee como FlateDecode.
func TestFiltroConLaMayusculaEquivocada(t *testing.T) {
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	_, _ = z.Write([]byte("hola"))
	_ = z.Close()
	comprimido := b.Bytes()
	d := &PDFDoc{}
	st := &pdfStream{Dict: pdfDict{"Filter": pdfName("Flatedecode")}, Raw: comprimido}
	if datos, err := d.datosDeFlujo(st); err != nil || string(datos) != "hola" {
		t.Fatalf("datos = %q, %v", datos, err)
	}
	if filtroCanonico("PlateDecode") != "PlateDecode" {
		t.Error("un filtro que no existe no se adivina")
	}
}

// Una página más grande que el tope de píxeles se pinta a menos resolución en vez
// de negarse.
func TestPaginaGiganteSePintaReducida(t *testing.T) {
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 14400 14400] /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2})
	if err != nil {
		t.Fatalf("pintar: %v", err)
	}
	if b := img.Bounds(); b.Dx()*b.Dy() > maxPixelesRaster || b.Dx() < 1000 {
		t.Errorf("tamaño %v: tenía que caber en el tope y no quedarse en nada", b)
	}
	if escalaQueCabe(100, 100, 2) != 2 {
		t.Error("una página que cabe no se toca")
	}
}
