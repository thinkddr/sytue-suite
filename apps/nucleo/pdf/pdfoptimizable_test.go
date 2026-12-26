// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func optimizable(t *testing.T, datos []byte) LoOptimizable {
	t.Helper()
	doc, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	return doc.OptimizablePDF()
}

func TestLoQueSePuedeDescartar(t *testing.T) {
	t.Parallel()
	hay := map[string]int{}
	descartes := optimizable(t, pdfConDeTodo(t)).Descartes
	orden := make([]string, 0, len(descartes))
	for _, x := range descartes {
		hay[x.Que] = x.Cuantos
		orden = append(orden, x.Que)
	}
	quiere := map[string]int{
		descarteFormulario: 1, descarteComentarios: 2, descarteMultimedia: 1, descarteAdjuntos: 2, descarteEnlaces: 3, descarteAcciones: 2,
		descarteCapas: 2, descarteMarcadores: 1, descarteMiniaturas: 2, descarteEtiquetas: 1, descarteDestinos: 2,
	}
	if fmt.Sprint(hay) != fmt.Sprint(quiere) || !slices.Equal(orden, QueSeDescarta) {
		t.Errorf("hay %v en el orden %v, y se esperaba %v", hay, orden, quiere)
	}
	// Quitado todo, no queda nada que descartar.
	_, limpio := optimizar(t, pdfConDeTodo(t), OpcionesDeOptimizar{Quitar: QueSeDescarta})
	if quedan := optimizable(t, limpio).Descartes; len(quedan) > 0 {
		t.Errorf("después de quitarlo todo queda %v", quedan)
	}
	if nada := optimizable(t, pdfMinimo(t, "/Root 1 0 R", []string{
		"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 9 9] >>",
	})); nada.Descartes == nil || len(nada.Descartes) > 0 || nada.Fuentes == nil {
		t.Errorf("de un documento vacío: %+v", nada)
	}
}

// Cada imagen se cuenta con el ajuste que luego la trata, aunque su diccionario diga otra cosa.
func TestLasImagenesPorClases(t *testing.T) {
	t.Parallel()
	img := func(dict string, datos []byte) string {
		return fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 8 /Height 8 %s /Length %d >>\nstream\n%s\nendstream", dict, len(datos), datos)
	}
	ceros := func(n int) []byte { return make([]byte, n) }
	imagenes := []string{
		/* 5 */ img("/ColorSpace /DeviceRGB /BitsPerComponent 8", ceros(192)),
		/* 6 */ img("/ColorSpace /DeviceCMYK /BitsPerComponent 8", ceros(256)),
		/* 7 */ img("/ColorSpace /DeviceGray /BitsPerComponent 8", ceros(64)),
		/* 8 */ img("/ColorSpace [/Separation /Tinta /DeviceGray << /FunctionType 2 /Domain [0 1] /N 1 /C0 [1] /C1 [0] >>] /BitsPerComponent 8", ceros(64)),
		/* 9 */ img("/ColorSpace [/Indexed /DeviceRGB 1 <000000 777777>] /BitsPerComponent 8", ceros(64)),
		/* 10 */ img("/ColorSpace [/Indexed /DeviceRGB 1 <000000 778877>] /BitsPerComponent 8", ceros(64)),
		/* 11 */ img("/ColorSpace /DeviceGray /BitsPerComponent 1", ceros(8)),
		/* 12 */ img("/ImageMask true", ceros(8)),
		/* 13 */ img("/ColorSpace [/Indexed /DeviceRGB 1 <000000 FF0000>] /BitsPerComponent 1", ceros(8)),
		/* 14 */ img("/ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode", jpegDePrueba(t, 8, 8)),
		/* 15 */ img("/ColorSpace /DeviceRGB /BitsPerComponent 1", ceros(24)),
	}
	var xobj, contenido strings.Builder
	for i := range imagenes {
		fmt.Fprintf(&xobj, "/I%d %d 0 R ", i, i+5)
		fmt.Fprintf(&contenido, "q 72 0 0 72 0 0 cm /I%d Do Q ", i)
	}
	contenido.WriteString("q 7.2 0 0 7.2 0 0 cm /I2 Do Q") // la vez que más grande se ve manda
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Resources << /XObject << %s >> >> >>", xobj.String()),
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", contenido.Len(), contenido.String()),
	}, imagenes...)
	objs = append(objs, img("/ColorSpace /DeviceRGB /BitsPerComponent 8", ceros(192))) // no la dibuja nadie
	got := optimizable(t, pdfMinimo(t, "/Root 1 0 R", objs))
	bytesDeJPEG := len(jpegDePrueba(t, 8, 8))
	for nombre, x := range map[string][2]ImagenesDeUnaClase{
		"color":  {got.Color, {Cuantas: 5, Bytes: 192 + 256 + 64 + 24 + bytesDeJPEG, PPP: 8}},
		"gris":   {got.Gris, {Cuantas: 3, Bytes: 192, PPP: 8}},
		"lineas": {got.Lineas, {Cuantas: 3, Bytes: 24, PPP: 8}},
	} {
		if x[0] != x[1] {
			t.Errorf("de %s hay %+v, y se esperaba %+v", nombre, x[0], x[1])
		}
	}
}

func TestLasFuentesOptimizables(t *testing.T) {
	t.Parallel()
	const texto = "BT /F1 40 Tf 20 30 Td (Ni\\361o) Tj ET"
	entera := conFuentes(t, texto, "", simpleConPrograma("TrueType", "/Encoding /WinAnsiEncoding", "FontFile2", "", 32, liberation())...)
	got := optimizable(t, entera).Fuentes
	if len(got) != 1 || got[0].Nombre != "Entera" || !got[0].Sacable || got[0].Sobran < got[0].Bytes/2 || got[0].Sobran >= got[0].Bytes {
		t.Fatalf("la entera: %+v", got)
	}
	// Lo que dice que sobra es lo que se quita, contando lo que cambian los diccionarios.
	despues, _ := optimizado(t, entera, OpcionesDeOptimizar{SoloLetrasUsadas: true})
	if quita := len(entera) - len(despues); quita < got[0].Sobran-3000 || quita > got[0].Bytes {
		t.Errorf("dice que sobran %d bytes de %d y se quitan %d", got[0].Sobran, got[0].Bytes, quita)
	}
	if got := optimizable(t, despues).Fuentes; len(got) != 1 || got[0].Nombre != "Entera" || got[0].Sobran != 0 {
		t.Errorf("la recortada: %+v", got)
	}
	sin, _ := optimizado(t, entera, OpcionesDeOptimizar{SinFuente: []string{"Entera"}})
	if got := optimizable(t, sin).Fuentes; len(got) != 0 {
		t.Errorf("sin ella: %+v", got)
	}
	raras := conFuentes(t, texto, "", simpleConPrograma("TrueType", "", "FontFile2", "", 4, liberation())...)
	if got := optimizable(t, raras).Fuentes; len(got) != 1 || got[0].Sacable {
		t.Errorf("una que no dice qué letras son: %+v", got)
	}
	// En PDF/A-1 una recortada tendría que llevar su lista: no se recorta, y no se ofrece.
	for parte, sobran := range map[string]bool{"1": false, "2": true} {
		xmp := metadatosPDFA(parte)
		archivo := conFuentes(t, texto, "/Metadata 9 0 R", append(
			simpleConPrograma("TrueType", "/Encoding /WinAnsiEncoding", "FontFile2", "", 32, liberation()),
			fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(xmp), xmp))...)
		if got := optimizable(t, archivo).Fuentes; len(got) != 1 || got[0].Sobran > 0 != sobran {
			t.Errorf("en PDF/A-%s: %+v", parte, got)
		}
	}
}

func TestOptimizarComoHerramienta(t *testing.T) {
	t.Parallel()
	doc, err := LeerPDF(pdfConDeTodo(t))
	if err != nil {
		t.Fatal(err)
	}
	res, err := ApplyToolOperation(doc, map[string]string{"op": "optimizable"})
	var hay LoOptimizable
	if err != nil || res.ContentType != "application/json" || json.Unmarshal(res.Data, &hay) != nil || len(hay.Descartes) != len(QueSeDescarta) {
		t.Fatalf("%v: %s", err, res.Data)
	}
	aMedida := func(cambio, web string) (ToolOperationResult, error) {
		return ApplyToolOperation(doc, map[string]string{"op": "comprimir", "nivel": "a-medida", "cambio": cambio, "web": web})
	}
	res, err = aMedida(`{"quitar":["marcadores"]}`, "")
	if err != nil || res.Compression == nil || res.Compression.Antes != hay.Bytes || res.Compression.Despues != len(res.Data) {
		t.Fatalf("%v: %+v", err, res.Compression)
	}
	if sin, err := LeerPDF(res.Data); err != nil || strings.Contains(todoLoQueLleva(t, sin), "MARCADOR") {
		t.Errorf("%v: sigue con los marcadores", err)
	}
	if res, err = aMedida(`{}`, "1"); err != nil {
		t.Fatal(err)
	}
	if web, err := LeerPDF(res.Data); err != nil || !web.seVeAntes() {
		t.Errorf("%v: no queda ordenado para la web", err)
	}
	for cambio, donde := range map[string]string{`{"web":true}`: "JSON", "": "missing", `{"otra":1}`: "JSON", `{"quitar":["lo-que-sea"]}`: "lo-que-sea"} {
		_, err := aMedida(cambio, "")
		if fallo := DescribeOperationError(err); err == nil || fallo.Status != 400 || !strings.Contains(fallo.Message, donde) {
			t.Errorf("%q: %v", cambio, err)
		}
	}
}
