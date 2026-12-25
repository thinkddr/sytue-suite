// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// portLocalFixture es un puerto que cumple las interfaces opcionales de la edición local.
type portLocalFixture struct {
	privatePDFDataFixture
	rutas []string
}

func (f *portLocalFixture) FileByPath(_ context.Context, ruta string) (File, error) {
	f.rutas = append(f.rutas, ruta)
	if ruta == "/home/ana/contrato.pdf" {
		return File{ID: "suelto", Name: "contrato.pdf", Path: ruta}, nil
	}
	return File{}, noEsta404(ruta)
}

func (*portLocalFixture) ListPDFs(context.Context) ([]File, error) {
	return []File{{ID: "suelto", Name: "contrato.pdf", Path: "/home/ana/contrato.pdf"}}, nil
}

func (*portLocalFixture) PDFAuthorName() string { return "Ana Pérez" }

// sinRed falla la prueba si algo intenta salir al servicio.
func sinRed(t *testing.T) *http.Client {
	return &http.Client{Transport: intentTransport(func(r *http.Request) (*http.Response, error) {
		t.Errorf("salió una petición al servicio: %s", r.URL)
		return nil, errors.New("sin red")
	})}
}

func TestLocalPortsResolvePathsAndListWithoutTheService(t *testing.T) {
	data := &portLocalFixture{}
	pdf, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, sinRed(t)).WithPrivateDrive(data)
	if err != nil {
		t.Fatal(err)
	}
	f, err := pdf.PorRuta(t.Context(), "/home/ana/contrato.pdf")
	if err != nil || f.ID != "suelto" {
		t.Fatal("la ruta absoluta no se resolvió en el puerto", f, err)
	}
	var e *Error
	if _, err := pdf.PorRuta(t.Context(), "/PDF/no.pdf"); !errors.As(err, &e) || e.Status != http.StatusNotFound {
		t.Fatal("un fichero que no está debe ser 404", err)
	}
	lista, err := pdf.Lista(t.Context())
	if err != nil || len(lista) != 1 || lista[0].Path != "/home/ana/contrato.pdf" {
		t.Fatal("la portada no listó los recientes del puerto", lista, err)
	}
	if got := pdf.annotationAuthor(); got != "Ana Pérez" {
		t.Fatal("el autor de las anotaciones no es el del perfil", got)
	}
	// Sin las interfaces, el autor sigue siendo el sujeto, como antes.
	plain, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, sinRed(t)).WithPrivateDrive(&privatePDFDataFixture{})
	if err != nil {
		t.Fatal(err)
	}
	if got := plain.annotationAuthor(); got != "owner" {
		t.Fatal("cambió el autor del puerto sin nombre", got)
	}
	// El nombre se sabe después de abrir: se pregunta cada vez.
	nombre := ""
	plain.ConLocal(PDFLocal{Autor: func() string { return nombre }})
	if got := plain.annotationAuthor(); got != "owner" {
		t.Fatal("sin nombre todavía firma", got)
	}
	nombre = "Luis"
	if got := plain.annotationAuthor(); got != "Luis" {
		t.Fatal("con nombre firma", got)
	}
}

func dosPaginas(textos ...string) []byte {
	w := pdfsimple.Nuevo()
	for i, s := range textos {
		if i > 0 {
			w.NuevaPagina()
		}
		w.Texto(s, "F1", 14)
	}
	return w.Bytes()
}

func TestLocalMotorComparesVerifiesAndExtractsOnDevice(t *testing.T) {
	pdf, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, sinRed(t)).WithPrivateDrive(&privatePDFDataFixture{})
	if err != nil {
		t.Fatal(err)
	}
	a := PDFFichero{Nombre: "a.pdf", Datos: dosPaginas("Primera hoja", "Segunda hoja")}
	b := PDFFichero{Nombre: "b.pdf", Datos: dosPaginas("Primera hoja", "Otra cosa distinta")}

	r, err := pdf.Motor(t.Context(), "/pdf/compare", nil, nil, a, b)
	if err != nil {
		t.Fatal(err)
	}
	var texto struct {
		Diferencias []struct {
			Pagina int `json:"pagina"`
		} `json:"diferencias"`
		Iguales bool `json:"iguales"`
	}
	if err := json.Unmarshal(r.Datos, &texto); err != nil || texto.Iguales || len(texto.Diferencias) != 1 || texto.Diferencias[0].Pagina != 2 {
		t.Fatal("comparar texto", string(r.Datos), err)
	}
	r, err = pdf.Motor(t.Context(), "/pdf/compare", nil, nil, a, a)
	if err != nil || !strings.Contains(string(r.Datos), `"iguales":true`) {
		t.Fatal("un documento consigo mismo debe ser igual", string(r.Datos), err)
	}
	r, err = pdf.Motor(t.Context(), "/pdf/compare", map[string]string{"modo": "visual", "tolerancia": "16"}, nil, a, b)
	if err != nil || !strings.Contains(string(r.Datos), `"modo":"visual"`) || !strings.Contains(string(r.Datos), `"iguales":false`) {
		t.Fatal("comparar píxeles", string(r.Datos), err)
	}
	if _, err = pdf.Motor(t.Context(), "/pdf/compare", map[string]string{"modo": "visual", "tolerancia": "900"}, nil, a, b); err == nil {
		t.Fatal("una tolerancia fuera de rango se rechaza")
	}
	if _, err = pdf.Motor(t.Context(), "/pdf/compare", nil, nil, a); err == nil {
		t.Fatal("comparar pide dos documentos")
	}
	var fallo *Error
	if _, err = pdf.Motor(t.Context(), "/pdf/compare", map[string]string{"modo": "lado", "firma": "1"}, nil, a); !errors.As(err, &fallo) || !strings.Contains(fallo.Body, "pdf_signed_version") {
		t.Fatal("lo que se firmó de uno sin firmar", err)
	}
	// Dos con su contraseña: la que se dice vale para el que no lleva la suya.
	proteger := func(f PDFFichero, clave string) PDFFichero {
		r, err := pdf.Motor(t.Context(), "/pdf/protect", map[string]string{"op": "proteger", "usuario": clave}, nil, f)
		if err != nil {
			t.Fatal(err)
		}
		return PDFFichero{Nombre: f.Nombre, Datos: r.Datos}
	}
	conUna, conOtra := proteger(a, "una clave"), proteger(b, "otra clave")
	conOtra.Clave = "otra clave"
	r, err = pdf.Motor(t.Context(), "/pdf/compare", map[string]string{"clave": "una clave"}, nil, conUna, conOtra)
	if err != nil || !strings.Contains(string(r.Datos), `"iguales":false`) {
		t.Fatal("comparar dos, cada uno con su contraseña", string(r.Datos), err)
	}

	r, err = pdf.Motor(t.Context(), "/pdf/verify", nil, nil, a)
	if err != nil || !strings.Contains(string(r.Datos), `"anclas":false`) {
		t.Fatal("verificar", string(r.Datos), err)
	}

	_, err = pdf.Motor(t.Context(), "/pdf/attachment", map[string]string{"nombre": "factura.xml"}, nil, a)
	var e *Error
	if !errors.As(err, &e) || e.Status != http.StatusNotFound {
		t.Fatal("un adjunto que no está es 404", err)
	}
	if _, err = pdf.Motor(t.Context(), "/pdf/attachment", nil, nil, a); !errors.As(err, &e) || e.Status != http.StatusBadRequest {
		t.Fatal("sin nombre de adjunto es 400", err)
	}
}

// El multimedia de una página, sin red: se lista con el documento y se saca por su id.
func TestLocalMotorListsAndExtractsPageMedia(t *testing.T) {
	pdf, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, sinRed(t)).WithPrivateDrive(&privatePDFDataFixture{})
	if err != nil {
		t.Fatal(err)
	}
	doc := PDFFichero{Nombre: "a.pdf", Datos: []byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 100 100] >>\nendobj\n" +
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /Annots [<< /Type /Annot /Subtype /Sound /Rect [0 0 9 9] /Sound 4 0 R >>] >>\nendobj\n" +
		"4 0 obj\n<< /Type /Sound /R 8000 /Length 4 >>\nstream\nabcd\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>")}
	r, err := pdf.Motor(t.Context(), "/pdf/content", nil, nil, doc)
	if err != nil || !strings.Contains(string(r.Datos), `"multimedia":[{"id":"0.0"`) {
		t.Fatal("contenido", string(r.Datos), err)
	}
	r, err = pdf.Motor(t.Context(), "/pdf/attachment", map[string]string{"multimedia": "0.0"}, nil, doc)
	if err != nil || !strings.HasPrefix(string(r.Datos), "RIFF") {
		t.Fatal("extraer", string(r.Datos), err)
	}
}
