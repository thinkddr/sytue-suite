// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func textoEnPDF(t *testing.T, texto string) *PDFDoc {
	t.Helper()
	out, _, err := TextoAPDF(texto)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// Cada línea es un párrafo, con su sangría, y lo que se lee es lo que se copió. Los saltos de
// línea pueden venir de cualquier sistema.
func TestUnTextoEnUnPDF(t *testing.T) {
	t.Parallel()
	d := textoEnPDF(t, "\ufeff\r\n\nLista de la compra\r\n\r\n  - pan\r\t- queso, ñandú y Ωμέγα\n\n")
	if d.NumPaginas() != 1 {
		t.Fatalf("son %d páginas", d.NumPaginas())
	}
	var dicho []string
	var trozos []trozoVisto
	for _, v := range trozosVistos(t, d, 0) {
		if strings.TrimSpace(v.texto) != "" {
			dicho, trozos = append(dicho, v.texto), append(trozos, v)
		}
	}
	quiero := []string{"Lista de la compra", "- pan", "- queso, ñandú y Ωμέγα"}
	if !slices.Equal(dicho, quiero) {
		t.Fatalf("dice %q", dicho)
	}
	primera, segunda, tercera := trozos[0].caja, trozos[1].caja, trozos[2].caja
	if primera[0] < margenPortada-1 || primera[0] > margenPortada+1 || primera[1] < margenPortada-3 || primera[1] > margenPortada+3 {
		t.Errorf("la primera línea empieza en %.1f, %.1f", primera[0], primera[1])
	}
	if a, b := segunda[0]-primera[0], tercera[0]-primera[0]; a < 4 || a > 8 || b < 1.5*a {
		t.Errorf("las sangrías son %.1f y %.1f", a, b)
	}
	if hueco, junto := segunda[1]-primera[1], tercera[1]-segunda[1]; math.Abs(hueco-2*junto) > 0.05 {
		t.Errorf("una línea en blanco baja %.1f, y una seguida, %.1f", hueco, junto)
	}
	documento := d.estructura().hijos[0].elemento
	if documento.tipo != etDocumento || len(documento.hijos) != 3 {
		t.Errorf("las etiquetas son %s con %d dentro", documento.tipo, len(documento.hijos))
	}
	if !d.estructuraSana() {
		t.Error("el árbol de etiquetas está mal")
	}
	// Todo lo escrito va dentro de su marca, y la hoja sabe de quién es cada una.
	b, err := d.contenidoDePagina(d.paginas[0])
	if err != nil {
		t.Fatal(err)
	}
	marcas := strings.Fields(string(b))
	marcas = slices.DeleteFunc(marcas, func(s string) bool { return s != "BDC" && s != "EMC" && s != "Tj" && s != "TJ" })
	if hay := strings.ReplaceAll(strings.Join(marcas, " "), "TJ", "Tj"); hay != "BDC Tj EMC BDC Tj EMC BDC Tj EMC" {
		t.Errorf("las marcas son %s", hay)
	}
	raiz, _ := d.resolver(d.catalogo()["StructTreeRoot"]).(pdfDict)
	arbol, _ := d.resolver(raiz["ParentTree"]).(pdfDict)
	nums, _ := d.resolver(arbol["Nums"]).(pdfArray)
	if len(nums) != 2 || nums[0] != d.resolver(d.paginas[0].dict["StructParents"]) {
		t.Fatalf("de qué hoja es cada marca: %v", nums)
	}
	if duenos, _ := d.resolver(nums[1]).(pdfArray); len(duenos) != 3 {
		t.Errorf("los dueños de las marcas son %v", duenos)
	}
}

// Un párrafo que sigue en la hoja siguiente es uno, y no se pierde ni se repite nada.
func TestUnTextoDeVariasHojas(t *testing.T) {
	t.Parallel()
	largo := strings.TrimSpace(strings.Repeat("palabras de un párrafo que no acaba ", 200))
	texto := "Título\n" + largo + "\nFin"
	d := textoEnPDF(t, texto)
	if d.NumPaginas() < 2 {
		t.Fatalf("son %d páginas", d.NumPaginas())
	}
	todo := make([]string, 0, 1500)
	for i := range d.NumPaginas() {
		txt, err := d.TextoPlano(i)
		if err != nil {
			t.Fatal(err)
		}
		todo = append(todo, strings.Fields(txt)...)
		for _, v := range trozosVistos(t, d, i) {
			if v.caja[0] < margenPortada-1 || v.caja[2] > anchoPortada-margenPortada+1 || v.caja[3] > altoPortada-margenPortada+4 {
				t.Errorf("página %d: %q se sale, %.0f", i+1, v.texto, v.caja)
			}
		}
	}
	if hay := strings.Join(todo, " "); hay != strings.Join(strings.Fields(texto), " ") {
		t.Errorf("se lee %d letras de %d", len(hay), len(texto))
	}
	hijos := d.estructura().hijos[0].elemento.hijos
	if len(hijos) != 3 {
		t.Fatalf("son %d párrafos", len(hijos))
	}
	paginas := make([]int, 0, len(hijos[1].elemento.hijos))
	for _, h := range hijos[1].elemento.hijos {
		paginas = append(paginas, h.pagina)
	}
	if len(paginas) != d.NumPaginas() || paginas[0] == paginas[1] {
		t.Errorf("el párrafo largo está en las páginas %v", paginas)
	}
}

// Una hoja solo con líneas en blanco se queda en blanco, y sin marcas.
func TestUnTextoConUnaHojaEnBlanco(t *testing.T) {
	t.Parallel()
	d := textoEnPDF(t, "a"+strings.Repeat("\n", 120)+"b")
	if d.NumPaginas() != 3 {
		t.Fatalf("son %d páginas", d.NumPaginas())
	}
	if b, err := d.contenidoDePagina(d.paginas[1]); err != nil || strings.TrimSpace(string(b)) != "" {
		t.Errorf("en la del medio se escribe %q, %v", b, err)
	}
}

// En hebreo se escribe pegado a la derecha, y lo que ninguna letra tiene no lo estropea.
func TestUnTextoDeDerechaAIzquierda(t *testing.T) {
	t.Parallel()
	d := textoEnPDF(t, "שלום עולם")
	trozos := trozosVistos(t, d, 0)
	if fin := trozos[len(trozos)-1].caja[2]; fin < anchoPortada-margenPortada-3 {
		t.Errorf("acaba en %.1f", fin)
	}
	if txt, _ := d.TextoPlano(0); strings.TrimSpace(txt) != "שלום עולם" {
		t.Errorf("se lee %q", txt)
	}
}

func TestUnTextoQueNoSePuedePoner(t *testing.T) {
	t.Parallel()
	enBlanco := " \n\t\r\n "
	for texto, codigo := range map[string]string{
		"":                               "pdf_text_empty",
		enBlanco:                         "pdf_text_empty",
		strings.Repeat("a", 1<<20) + "a": "payload_too_large",
		"a" + strings.Repeat("\n", 200_000) + "b": "payload_too_large",
	} {
		_, _, err := TextoAPDF(texto)
		if fallo, ok := errors.AsType[*OperationFailure](err); !ok || fallo.Code != codigo {
			t.Errorf("%d letras: %v, y tenía que ser %s", len(texto), err, codigo)
		}
	}
	// Lo que ninguna letra nuestra tiene se dice, y si es casi todo, no se hace.
	out, completo, err := TextoAPDF("Hecho 🎉 ya")
	if txt, _ := reabrir(t, out).TextoPlano(0); err != nil || completo || strings.TrimSpace(txt) != "Hecho ? ya" {
		t.Errorf("con un emoji: %q, %v, %v", txt, completo, err)
	}
	if _, completo, err := TextoAPDF("Sin 1 sola\u200b falta ✓ 日本 ❤\ufe0f"); err != nil || !completo {
		t.Errorf("sin nada que falte: %v, %v", completo, err)
	}
	// Lo que no se ve no cuenta ni como letra ni como que falte.
	for _, texto := range []string{"a: مرحبا بالعالم", "🎉🎉" + strings.Repeat(" ", 20) + "a"} {
		if _, _, err := TextoAPDF(texto); !errors.Is(err, ErrLetraSinSustituto) {
			t.Errorf("%q: %v", texto, err)
		}
	}
	for _, texto := range []string{"a\u200b\u200b\u200b", "a\U000e0041\U000e0041\U000e0041", "a\ufe0f\ufe0f\ufe0f"} {
		if _, completo, err := TextoAPDF(texto); err != nil || !completo {
			t.Errorf("%q: %v, %v", texto, completo, err)
		}
	}
	// Lo que no es UTF-8 no impide lo demás.
	if txt, _ := textoEnPDF(t, "antes \xff después").TextoPlano(0); !strings.Contains(txt, "antes") || !strings.Contains(txt, "después") {
		t.Errorf("se lee %q", txt)
	}
}

// Un megabyte sin un solo espacio —una imagen en base64, por ejemplo— no se mide entero en cada
// línea.
func TestUnTextoSinEspacios(t *testing.T) {
	t.Parallel()
	antes := time.Now()
	d := textoEnPDF(t, strings.Repeat("0123456789abcdef", 1<<16))
	if d.NumPaginas() < 100 || d.NumPaginas() > 400 {
		t.Errorf("son %d páginas", d.NumPaginas())
	}
	if tardo := time.Since(antes); tardo > 60*time.Second {
		t.Errorf("ha tardado %v", tardo)
	}
}
