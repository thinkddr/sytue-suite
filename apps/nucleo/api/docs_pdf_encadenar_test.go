// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package api

import (
	"bytes"
	"encoding/pem"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
	"git.sytue.eu/sytue/one/apps/nucleo/pkcs12"
)

func pemDePKCS12(t *testing.T, p12 []byte, clave string) string {
	t.Helper()
	cadena, _, err := pkcs12.Leer(p12, clave)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cadena[0].Raw}))
}

func pasoDePaginas(campos ...string) PDFCambio {
	c := PDFCambio{Op: "paginas", Campos: map[string]string{}}
	for i := 0; i < len(campos); i += 2 {
		c.Campos[campos[i]] = campos[i+1]
	}
	return c
}

func TestEncadenarPasaPorCadaPasoYCuentaPorDondeSigue(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "a.pdf", Datos: dosPaginas("Primera", "Segunda")}
	original := bytes.Clone(doc.Datos)
	e := PDFEncargo{Pasos: []PDFCambio{
		pasoDePaginas("op", "quitar-capas", "capas", "todas"), // no lleva ninguna: se sigue
		pasoDePaginas("op", "bates", "texto", "EXP-", "digitos", "3"),
		{Op: "tamano", Campos: map[string]string{"papel": "595.28,841.89", "contenido": "igual"}}, // ya miden eso
		{Op: "metadatos", Datos: map[string]string{"titulo": "Expediente"}},
	}}
	uno, err := pdf.Encadenar(t.Context(), doc, e)
	if err != nil {
		t.Fatal(err)
	}
	if texto := textoDe(t, uno.Datos); !strings.Contains(texto, "EXP-002") || uno.Hechos != 2 || uno.Numeros[1] != "3" {
		t.Fatal(texto, uno.Hechos, uno.Numeros)
	}
	if d, err := localpdf.LeerPDF(uno.Datos); err != nil || d.Huella().Titulo != "Expediente" {
		t.Fatal("el último paso parte de lo que dejó el anterior", err)
	}
	e.Numeros = uno.Numeros
	dos, err := pdf.Encadenar(t.Context(), doc, e)
	if err != nil {
		t.Fatal(err)
	}
	if texto := textoDe(t, dos.Datos); !strings.Contains(texto, "EXP-003") || !strings.Contains(texto, "EXP-004") || dos.Numeros[1] != "5" || uno.Numeros[1] != "3" {
		t.Fatal(texto, dos.Numeros, uno.Numeros)
	}
	if !bytes.Equal(doc.Datos, original) || e.Pasos[1].Campos["desde"] != "" {
		t.Fatal("ni el documento ni los pasos se tocan")
	}
	sinGuiones := PDFCambio{Op: "quitar-acciones", Datos: map[string][]string{"tipos": {"JavaScript"}}}
	e.Pasos = append(e.Pasos[:1], sinGuiones)
	if nada, err := pdf.Encadenar(t.Context(), doc, e); err != nil || nada.Hechos != 0 {
		t.Fatal("no había nada que hacer", nada.Hechos, err)
	}
}

func TestEncadenarCambiaElPapelYHaceLaCopiaParaImprenta(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "acta.pdf", Datos: dosPaginas("Primera", "Segunda")}
	r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{
		{Op: "tamano", Campos: map[string]string{"papel": "612,792", "contenido": "ajustar"}},
		{Op: "imprenta", Campos: map[string]string{"condicion": "fogra47", "sangre": "0"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := localpdf.LeerPDF(r.Datos)
	if err != nil || r.Hechos != 2 || !bytes.Contains(r.Datos, []byte("GTS_PDFX")) || !bytes.Contains(r.Datos, []byte(">acta</rdf:li>")) {
		t.Fatal(err, r.Hechos)
	}
	p, err := d.Pagina(1)
	if err != nil {
		t.Fatal(err)
	}
	if ancho, alto := p.Caja[2]-p.Caja[0], p.Caja[3]-p.Caja[1]; math.Abs(ancho-612) > 0.01 || math.Abs(alto-792) > 0.01 {
		t.Errorf("la hoja mide %g×%g", ancho, alto)
	}
}

func TestEncadenarAcabaExportandolo(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "acta de mayo.PDF", Datos: dosPaginas("Primera", "Segunda")}
	exportar := PDFCambio{Op: "exportar", Datos: pdfoficina.Opciones{Formato: pdfoficina.HTML, Nombres: pdfoficina.Nombres{Documento: "otro"}}}
	bates := pasoDePaginas("op", "bates", "texto", "EXP-")
	r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{bates, exportar}})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{"<title>acta de mayo</title>", "Segunda", "EXP-"} {
		if !strings.Contains(string(r.Datos), x) {
			t.Errorf("no lleva %q:\n%s", x, r.Datos)
		}
	}
	if r.Extension != "html" || exportar.Datos.(pdfoficina.Opciones).Nombres.Documento != "otro" {
		t.Errorf("sale un %q; el paso queda %+v", r.Extension, exportar.Datos)
	}
	if r, err = pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{bates}}); err != nil || r.Extension != "pdf" {
		t.Errorf("sin exportarlo sale un %q, %v", r.Extension, err)
	}
	// Varias imágenes salen en un ZIP; una, en su fichero.
	for paginas, quiero := range map[string]string{"": "zip PK\x03\x04", "2": "png \x89PNG"} {
		aImagen := PDFCambio{Op: "exportar", Campos: map[string]string{"paginas": paginas}, Datos: pdfoficina.Opciones{Formato: pdfoficina.PNG, PPP: 20}}
		if r, err = pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{bates, aImagen}}); err != nil || r.Extension+" "+string(r.Datos[:4]) != quiero {
			t.Errorf("las páginas %q en imágenes salen en un %q, %v", paginas, r.Extension, err)
		}
	}
	// Ya no es un PDF: nada que vaya detrás puede con ello.
	if _, err = pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{exportar, bates}}); err == nil {
		t.Error("numera lo exportado")
	}
}

func TestEncadenarLlevaLaContrasenaPuesta(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "a.pdf", Datos: dosPaginas("Primera", "Segunda")}
	proteger := PDFCambio{Op: "proteger", Campos: map[string]string{"usuario": "uno", "permisos": "imprimir"}}
	girar := pasoDePaginas("op", "rotar", "grados", "90")
	r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Clave: "no hace falta", Pasos: []PDFCambio{proteger, girar}})
	if err != nil {
		t.Fatal(err)
	}
	doc.Datos = r.Datos
	quitar := PDFEncargo{Clave: "uno", Pasos: []PDFCambio{{Op: "sanear"}, {Op: "desproteger"}, girar}}
	if r, err = pdf.Encadenar(t.Context(), doc, quitar); err != nil || !strings.Contains(textoDe(t, r.Datos), "Primera") {
		t.Fatal(err)
	}
	quitar.Clave = "otra"
	if _, err = pdf.Encadenar(t.Context(), doc, quitar); !PDFPideClave(err) {
		t.Fatal(err)
	}
}

func TestEncadenarDiceQuePasoNoSeHaPodidoHacer(t *testing.T) {
	pdf := motorLocal(t)
	firmado, err := os.ReadFile(filepath.Join("..", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	doc := PDFFichero{Nombre: "firmado.pdf", Datos: firmado}
	e := PDFEncargo{Pasos: []PDFCambio{{Op: "metadatos", Datos: localpdf.Metadatos{}}, {Op: "grises"}}} // sin nada escrito, no cambia nada
	_, err = pdf.Encadenar(t.Context(), doc, e)
	var cual *PDFPasoError
	if !errors.As(err, &cual) || cual.Paso != 1 || !errorCon(err, "pdf_invalidates_signatures") {
		t.Fatal(cual, err)
	}
	e.Firmados = true
	if r, err := pdf.Encadenar(t.Context(), doc, e); err != nil || r.Hechos != 1 {
		t.Fatal(r.Hechos, err)
	}
	if _, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{{Op: "no está"}}}); err == nil {
		t.Fatal("una operación que no existe")
	}
}

// Una hoja escaneada por las dos caras lleva las traseras en blanco: una tanda entera sin nada
// que leer no puede dejar sin reconocer las siguientes.
func TestEncadenarReconoceTodasLasTandas(t *testing.T) {
	pdf := motorLocal(t)
	hojas := make([]PDFFichero, 0, maxPaginasOCRLocal+2)
	for i := range maxPaginasOCRLocal + 2 {
		var foto bytes.Buffer
		hoja := image.NewRGBA(image.Rect(0, 0, 200, 150))
		draw.Draw(hoja, hoja.Bounds(), image.White, image.Point{}, draw.Src)
		if i > maxPaginasOCRLocal {
			draw.Draw(hoja, image.Rect(20, 20, 120, 60), image.Black, image.Point{}, draw.Src)
		}
		if err := png.Encode(&foto, hoja); err != nil {
			t.Fatal(err)
		}
		hojas = append(hojas, PDFFichero{Nombre: "hoja.png", Datos: foto.Bytes()})
	}
	escaneo, err := pdf.Motor(t.Context(), "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, hojas...)
	if err != nil {
		t.Fatal(err)
	}
	rec := &reconocedorFalso{}
	pdf.ConLocal(PDFLocal{Reconocedor: rec})
	e := PDFEncargo{Pasos: []PDFCambio{{Op: "reconocer-texto", Campos: map[string]string{"idiomas": "spa"}}}}
	r, err := pdf.Encadenar(t.Context(), PDFFichero{Nombre: "a.pdf", Datos: escaneo.Datos}, e)
	if err != nil || r.Hechos != 1 || rec.idiomas != "spa" || !strings.Contains(textoDe(t, r.Datos), "Escaneado") {
		t.Fatal(r.Hechos, rec, err)
	}
	// Reconocido ya, y con texto propio en todas: nada que hacer.
	con := PDFFichero{Nombre: "b.pdf", Datos: dosPaginas("Primera", "Segunda")}
	if r, err = pdf.Encadenar(t.Context(), con, e); err != nil || r.Hechos != 0 {
		t.Fatal(r.Hechos, err)
	}
}

func TestEncadenarExportarFormularioYOmiteSinCampos(t *testing.T) {
	pdf := motorLocal(t)
	// Crear un PDF con un campo relleno.
	base := dosPaginas("Solicitud", "Anexo")
	conCampo, err := pdf.Motor(t.Context(), "/pdf/form", map[string]string{
		"op":     "crear",
		"campos": `[{"tipo":"texto","nombre":"Cliente","pagina":0,"rect":[20,20,180,45]}]`,
	}, nil, PDFFichero{Nombre: "solicitud.pdf", Datos: base})
	if err != nil {
		t.Fatal(err)
	}

	// Lote: rellenar → exportar-formulario en xfdf, fdf, json y csv.
	rellenar := PDFCambio{Op: "rellenar", Datos: map[string]string{"Cliente": "Ana & Sol"}}
	for _, c := range []struct {
		formato, ext, contiene string
	}{
		{"", "xfdf", "<xfdf"},
		{"fdf", "fdf", "%FDF-1.2"},
		{"json", "json", `"Cliente":"Ana \u0026 Sol"`},
		{"csv", "csv", "Ana & Sol"},
	} {
		campos := map[string]string{}
		if c.formato != "" {
			campos["formato"] = c.formato
		}
		r, err := pdf.Encadenar(t.Context(), PDFFichero{Nombre: "solicitud.pdf", Datos: conCampo.Datos}, PDFEncargo{
			Pasos: []PDFCambio{rellenar, {Op: "exportar-formulario", Campos: campos}},
		})
		if err != nil {
			t.Fatalf("formato %q: %v", c.formato, err)
		}
		if r.Hechos != 2 || r.Extension != c.ext || !strings.Contains(string(r.Datos), c.contiene) {
			t.Errorf("formato %q: hechos=%d ext=%q datos=%q", c.formato, r.Hechos, r.Extension, r.Datos)
		}
	}

	// Un PDF sin campos de formulario se omite en lugar de abortar el lote.
	sinForm := PDFFichero{Nombre: "normal.pdf", Datos: base}
	soloExportar, err := pdf.Encadenar(t.Context(), sinForm, PDFEncargo{
		Pasos: []PDFCambio{{Op: "exportar-formulario"}},
	})
	if err != nil || soloExportar.Hechos != 0 || soloExportar.Extension != "pdf" {
		t.Fatalf("sin campos solo exportar: hechos=%d ext=%q err=%v", soloExportar.Hechos, soloExportar.Extension, err)
	}
	conBates, err := pdf.Encadenar(t.Context(), sinForm, PDFEncargo{
		Pasos: []PDFCambio{pasoDePaginas("op", "bates", "texto", "DOC-"), {Op: "exportar-formulario"}},
	})
	if err != nil || conBates.Hechos != 1 || conBates.Extension != "pdf" || !strings.Contains(textoDe(t, conBates.Datos), "DOC-000001") {
		t.Fatalf("sin campos tras bates: hechos=%d ext=%q err=%v", conBates.Hechos, conBates.Extension, err)
	}
}

func TestEncadenarProtegerConCertificado(t *testing.T) {
	pdf := motorLocal(t)
	p12, err := os.ReadFile(filepath.Join("..", "pkcs12", "testdata", "moderno.p12"))
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pemDePKCS12(t, p12, "secreta")
	doc := PDFFichero{Nombre: "contrato.pdf", Datos: dosPaginas("Cláusula primera", "Cláusula segunda")}

	modos := []struct {
		nombre string
		paso   PDFCambio
	}{
		{"en Campos", PDFCambio{Op: "proteger-certificado", Campos: map[string]string{"certificados": certPEM, "permisos": "imprimir"}}},
		{"en Partes", PDFCambio{Op: "proteger-certificado", Campos: map[string]string{"permisos": "imprimir"}, Partes: []PDFParte{{Campo: "certificado", Nombre: "dest.pem", Datos: []byte(certPEM)}}}},
		{"en Datos", PDFCambio{Op: "proteger-certificado", Datos: map[string]string{"certificados": certPEM, "permisos": "imprimir"}}},
	}
	for _, m := range modos {
		t.Run(m.nombre, func(t *testing.T) {
			r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{
				Pasos: []PDFCambio{
					pasoDePaginas("op", "bates", "texto", "SEC-", "digitos", "3"),
					{Op: "metadatos", Datos: map[string]string{"titulo": "Confidencial"}},
					m.paso,
				},
			})
			if err != nil || r.Hechos != 3 || r.Extension != "pdf" {
				t.Fatalf("Encadenar: hechos=%d ext=%q err=%v", r.Hechos, r.Extension, err)
			}
			// Debe estar cifrado con certificado (Adobe.PubSec).
			if _, err := localpdf.LeerPDF(r.Datos); !errors.Is(err, localpdf.ErrPDFCertificadoNecesario) {
				t.Fatalf("sin certificado: %v", err)
			}
			// Se abre con la clave privada del destinatario y conserva los pasos previos.
			ficha, err := pdf.FichaDeCertificado(t.Context(), PDFFichero{Nombre: "contrato.pdf", Datos: r.Datos},
				[]PDFParte{{Campo: "pkcs12", Nombre: "moderno.p12", Datos: p12}}, "secreta")
			if err != nil {
				t.Fatalf("FichaDeCertificado: %v", err)
			}
			abierto, err := localpdf.LeerPDFConClave(r.Datos, ficha)
			if err != nil {
				t.Fatal(err)
			}
			if abierto.Huella().Titulo != "Confidencial" {
				t.Errorf("título = %q", abierto.Huella().Titulo)
			}
			if txt, err := abierto.TextoPlano(0); err != nil || !strings.Contains(txt, "SEC-001") {
				t.Errorf("texto página 1 = %q (%v)", txt, err)
			}
			if !abierto.PermisosDelDocumento().Imprimir || abierto.PermisosDelDocumento().Modificar {
				t.Errorf("permisos = %+v", abierto.PermisosDelDocumento())
			}
		})
	}
}

func TestDePlantillaYTextoPorPaginaLocal(t *testing.T) {
	pdf := motorLocal(t)
	raw, err := pdf.DePlantilla(t.Context(), localpdf.OpcionesPlantilla{
		Plantilla: "informe",
		Paginas:   2,
		Titulo:    "Informe anual",
	})
	if err != nil {
		t.Fatalf("DePlantilla: %v", err)
	}
	paginas, err := pdf.TextoPorPagina(t.Context(), PDFFichero{Nombre: "informe.pdf", Datos: raw}, "")
	if err != nil || len(paginas) != 2 || !strings.Contains(paginas[0], "Informe anual") {
		t.Fatalf("TextoPorPagina = %v, %v", paginas, err)
	}
}
