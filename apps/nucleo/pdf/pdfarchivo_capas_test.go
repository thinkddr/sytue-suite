// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image/png"
	"testing"
)

// Archivar conserva las capas como las admite PDF/A-2 (ISO 19005-2, §6.9). Sin
// ellas, la capa apagada de este documento —la roja— salía en la copia de
// archivo: pasaba en 9 documentos del corpus, como issue269_2 de pdf.js, que
// enseñaba a la vez las dos versiones de su tablero. Y las capas se escriben
// como pide la norma: cada configuración con un /Name que no repite otra, sin
// /AS y con todas las capas en su /Order.
func TestArchivarConservaLasCapas(t *testing.T) {
	t.Parallel()
	contenido := "/OC /A BDC 0 0 1 rg 0 0 50 100 re f EMC /OC /B BDC 1 0 0 rg 50 0 50 100 re f EMC"
	original := pdfMinimo(t, "<< /Size 7 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R 6 0 R] " +
			"/D << /OFF [6 0 R] /Order [5 0 R] /AS [<< /Event /View /OCGs [5 0 R 6 0 R] /Category [/View] >>] >> " +
			"/Configs [<< /Name (Otra) >> << /Name (Otra) /AS [] >>] >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R " +
			"/Resources << /Properties << /A 5 0 R /B 6 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		"<< /Type /OCG /Name (Azul) >>",
		"<< /Type /OCG /Name (Roja) >>",
	})
	salida, err := PrepararArchivoPDF(reabrir(t, original), OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(rasterizar(t, salida, OpcionesRender{Escala: 1})))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, _ := img.At(25, 50).RGBA(); r>>8 != 0 || g>>8 != 0 || b>>8 != 0xff {
		t.Errorf("la capa encendida sale (%d, %d, %d); quería azul", r>>8, g>>8, b>>8)
	}
	if r, g, b, _ := img.At(75, 50).RGBA(); r>>8 != 0xff || g>>8 != 0xff || b>>8 != 0xff {
		t.Errorf("la capa apagada sale (%d, %d, %d); quería el blanco del papel", r>>8, g>>8, b>>8)
	}

	d := reabrir(t, salida)
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	props, _ := d.resolver(raiz["OCProperties"]).(pdfDict)
	configs, _ := d.resolver(props["Configs"]).(pdfArray)
	nombres := map[string]bool{}
	for i, c := range append(pdfArray{props["D"]}, configs...) {
		config, _ := d.resolver(c).(pdfDict)
		if _, hay := config["AS"]; hay {
			t.Errorf("la configuración %d lleva /AS", i)
		}
		s, _ := d.resolver(config["Name"]).(pdfString)
		nombre := decodificarTextoPDF(s)
		if nombre == "" || nombres[nombre] {
			t.Errorf("la configuración %d se llama %q, vacío o repetido", i, nombre)
		}
		nombres[nombre] = true
	}
	def, _ := d.resolver(props["D"]).(pdfDict)
	orden, _ := d.resolver(def["Order"]).(pdfArray)
	vistas := map[int]bool{}
	d.capasDelOrden(orden, vistas, 0)
	if len(vistas) != 2 {
		t.Errorf("el /Order nombra %d capas; quería las 2", len(vistas))
	}
}
