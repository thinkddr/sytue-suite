// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Crear una cartera (pdfportfoliocrear.go): lo que sale se lee con el lector de
// carteras de siempre, que es lo que dice que Acrobat y Foxit la verán igual.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"
)

func crearCartera(t *testing.T, ficheros []FicheroDeCartera, opts OpcionesCartera) *PDFDoc {
	t.Helper()
	salida, err := CrearCarteraPDF(ficheros, opts)
	if err != nil {
		t.Fatalf("CrearCarteraPDF: %v", err)
	}
	if !bytes.HasPrefix(salida, []byte("%PDF-1.7")) {
		t.Errorf("cabecera %q", salida[:8])
	}
	return reabrir(t, salida)
}

func TestCrearCarteraConCarpetas(t *testing.T) {
	contrato := pdftest.Minimo(t, "<< /Root 1 0 R /Size 4 >>", nil)
	ficheros := []FicheroDeCartera{
		{Nombre: "contrato.pdf", Datos: contrato, Descripcion: "El firmado"},
		{Nombre: "marzo.txt", Carpeta: "Facturas/2025", Datos: []byte("marzo")},
		{Nombre: "resumen.txt", Carpeta: "/Facturas/", Datos: []byte("resumen")},
		// Mismo nombre en la misma carpeta: los dos entran.
		{Nombre: "marzo.txt", Carpeta: `Facturas\2025`, Datos: []byte("otra")},
		{Nombre: "../../notas.txt", Carpeta: "Otros", Datos: []byte("n")},
	}
	antes := slices.Clone(ficheros)
	d := crearCartera(t, ficheros, OpcionesCartera{
		Titulo: "Expediente 42", Aviso: "Ábrala con un lector de carteras.",
		Columnas: []string{"Nombre", "Descripción", "", "Tamaño"}, Inicial: 1,
	})
	if !slices.EqualFunc(ficheros, antes, func(a, b FicheroDeCartera) bool { return a.Nombre == b.Nombre }) {
		t.Errorf("se tocó lo que llegaba: %v", ficheros)
	}

	p := d.PortfolioDelDocumento()
	if p == nil {
		t.Fatal("no salió una cartera")
	}
	if p.Vista != "detalles" || p.Inicial != "contrato.pdf" || p.InicialCual != 0 {
		t.Errorf("vista %q, inicial %q/%d", p.Vista, p.Inicial, p.InicialCual)
	}
	columnas := make([]string, 0, len(p.Columnas))
	for _, c := range p.Columnas {
		columnas = append(columnas, c.Nombre+":"+c.Tipo)
	}
	// La que no tiene nombre se queda con el inglés.
	if want := "Nombre:nombre Descripción:descripcion Modified:modificado Tamaño:tamano"; strings.Join(columnas, " ") != want {
		t.Errorf("columnas %q, quería %q", columnas, want)
	}
	if want := []string{"", "Facturas", "Facturas/2025", "Otros"}; !slices.Equal(p.Carpetas, want) {
		t.Errorf("carpetas %q, quería %q", p.Carpetas, want)
	}

	// En el orden de /Sort: por nombre.
	adjuntos := d.AdjuntosDelDocumento()
	lista := make([]string, 0, len(adjuntos))
	for _, a := range adjuntos {
		lista = append(lista, fmt.Sprintf("%s/%s#%d:%d:%s", a.Carpeta, a.Nombre, a.Cual, a.TamanoBytes, a.Descripcion))
	}
	want := []string{
		"/contrato.pdf#0:" + fmt.Sprint(len(contrato)) + ":El firmado",
		"Facturas/2025/marzo.txt#0:5:",
		"Facturas/2025/marzo.txt#1:4:",
		"Otros/notas.txt#0:1:",
		"Facturas/resumen.txt#0:7:",
	}
	if !slices.Equal(lista, want) {
		t.Errorf("adjuntos\n%q\nquería\n%q", lista, want)
	}
	for _, c := range []struct {
		nombre string
		cual   int
		datos  []byte
	}{{"contrato.pdf", 0, contrato}, {"marzo.txt", 0, []byte("marzo")}, {"marzo.txt", 1, []byte("otra")}} {
		got, err := d.ExtraerAdjunto(c.nombre, c.cual)
		if err != nil || !bytes.Equal(got, c.datos) {
			t.Errorf("%s#%d: %q, %v", c.nombre, c.cual, got, err)
		}
	}

	// La portada es el índice para un visor sin carteras.
	texto, err := d.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Expediente 42", "Ábrala con un lector de carteras.", "contrato.pdf", "Facturas/2025/marzo.txt", "Otros/notas.txt"} {
		if !strings.Contains(texto, s) {
			t.Errorf("la portada no dice %q:\n%s", s, texto)
		}
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if m, _ := d.resolver(raiz["PageMode"]).(pdfName); m != "UseAttachments" {
		t.Errorf("/PageMode %q", m)
	}
	ext, _ := d.resolver(raiz["Extensions"]).(pdfDict)
	adbe, _ := d.resolver(ext["ADBE"]).(pdfDict)
	if n, _ := comoEntero(d.resolver(adbe["ExtensionLevel"])); n != 3 {
		t.Errorf("las carpetas de 1.7 piden la extensión de Adobe de nivel 3: %v", ext)
	}
}

// Las carpetas se escriben como §7.11.6.2: cada una con su /Parent, las hermanas
// por /Next y los ID distintos.
func TestCrearCarteraEstructuraDeCarpetas(t *testing.T) {
	d := crearCartera(t, []FicheroDeCartera{
		{Nombre: "a", Carpeta: "A/B", Datos: []byte("a")},
		{Nombre: "b", Carpeta: "C", Datos: []byte("b")},
		{Nombre: "c", Carpeta: "A", Datos: []byte("c")},
	}, OpcionesCartera{})
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	col, _ := d.resolver(raiz["Collection"]).(pdfDict)
	if _, ok := col["D"]; ok {
		t.Error("sin Inicial no hay documento inicial")
	}
	ids := map[int64]string{}
	var recorrer func(o, madre pdfObj, ruta string)
	recorrer = func(o, madre pdfObj, ruta string) {
		for o != nil {
			ref, indirecto := o.(pdfRef)
			c, _ := d.resolver(o).(pdfDict)
			if !indirecto || c == nil {
				t.Fatalf("%s: una carpeta va en un objeto propio: %v", ruta, o)
			}
			if tipo, _ := c["Type"].(pdfName); tipo != "Folder" {
				t.Errorf("%s: /Type %v", ruta, c["Type"])
			}
			id, _ := comoEntero(c["ID"])
			if ya, repe := ids[id]; repe {
				t.Errorf("/ID %d repetido en %q y %q", id, ya, ruta)
			}
			nombre := textoDelTitulo(d.resolver(c["Name"]))
			ids[id] = ruta + nombre
			if madre != nil && c["Parent"] != madre {
				t.Errorf("%s: /Parent %v, quería %v", nombre, c["Parent"], madre)
			}
			recorrer(c["Child"], ref, ruta+nombre+"/")
			if madre == nil {
				return // la raíz no tiene hermanas
			}
			o = c["Next"]
		}
	}
	recorrer(col["Folders"], nil, "")
	if len(ids) != 4 || ids[0] != "PDF Portfolio" {
		t.Errorf("carpetas %v", ids)
	}
	adjuntos := d.AdjuntosDelDocumento()
	lista := make([]string, 0, len(adjuntos))
	for _, a := range adjuntos {
		lista = append(lista, a.Carpeta+"/"+a.Nombre)
	}
	if want := []string{"A/B/a", "C/b", "A/c"}; !slices.Equal(lista, want) {
		t.Errorf("%q, quería %q", lista, want)
	}
}

// Sin carpetas no hay /Folders ni extensión: es un PDF 1.7 de los de siempre.
func TestCrearCarteraSinCarpetas(t *testing.T) {
	d := crearCartera(t, []FicheroDeCartera{{Nombre: "uno.txt", Carpeta: " / ", Datos: []byte("1")}}, OpcionesCartera{})
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	col, _ := d.resolver(raiz["Collection"]).(pdfDict)
	if col["Folders"] != nil || raiz["Extensions"] != nil {
		t.Errorf("/Folders %v, /Extensions %v", col["Folders"], raiz["Extensions"])
	}
	texto, _ := d.TextoPlano(0)
	if !strings.Contains(texto, "PDF Portfolio") || !strings.Contains(texto, "uno.txt") {
		t.Errorf("portada por defecto:\n%s", texto)
	}
}

// La Liberation no trae CJK: la portada no pinta .notdef. El título se queda en
// inglés y un nombre que no cabe en la letra sale con «?»; el fichero conserva
// el suyo.
func TestCrearCarteraEnOtraEscritura(t *testing.T) {
	d := crearCartera(t, []FicheroDeCartera{{Nombre: "請求書.txt", Datos: []byte("x")}},
		OpcionesCartera{Titulo: "PDFポートフォリオ", Aviso: "これは…"})
	texto, _ := d.TextoPlano(0)
	if !strings.Contains(texto, "PDF Portfolio") || !strings.Contains(texto, "???.txt") || strings.Contains(texto, "ポ") {
		t.Errorf("portada:\n%s", texto)
	}
	if a := d.AdjuntosDelDocumento(); len(a) != 1 || a[0].Nombre != "請求書.txt" {
		t.Errorf("%v", a)
	}
}

// Lo que no cabe en la página se corta con «…»; la cartera los lleva todos.
func TestCrearCarteraConMuchosFicheros(t *testing.T) {
	ficheros := make([]FicheroDeCartera, 0, maxAdjuntos)
	for i := range maxAdjuntos {
		ficheros = append(ficheros, FicheroDeCartera{Nombre: fmt.Sprintf("f%03d.txt", i), Datos: []byte{byte(i)}})
	}
	ficheros[0].Nombre = strings.Repeat("nombre larguísimo ", 20) + ".txt"
	d := crearCartera(t, ficheros, OpcionesCartera{Titulo: strings.Repeat("Título que no cabe ", 30)})
	if n := len(d.AdjuntosDelDocumento()); n != maxAdjuntos {
		t.Errorf("%d adjuntos", n)
	}
	frags, err := d.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	l := nuevaLetraAnot()
	lineas := make([]string, 0, len(frags))
	for _, f := range frags {
		if ancho := l.ancho(f.Texto, f.Tamano); f.X+ancho > anchoPortada-margenPortada+0.5 || f.Y < margenPortada-12 {
			t.Errorf("se sale de la página: %q en %.1f,%.1f ancho %.1f", f.Texto, f.X, f.Y, ancho)
		}
		lineas = append(lineas, f.Texto)
	}
	if !slices.Contains(lineas, "…") || slices.Contains(lineas, "f199.txt") {
		t.Errorf("la lista no se cortó: %d líneas", len(lineas))
	}
}

func TestCrearCarteraRechaza(t *testing.T) {
	uno := []FicheroDeCartera{{Nombre: "a", Datos: []byte("a")}}
	hondo := strings.Repeat("x/", maxProfundidadCarpetas+1)
	anchas := make([]FicheroDeCartera, 0, maxCarpetas+1)
	for i := range maxCarpetas + 1 {
		anchas = append(anchas, FicheroDeCartera{Nombre: "a", Carpeta: fmt.Sprint(i)})
	}
	grande := make([]byte, MaxAttachmentBytes+1)
	for _, c := range []struct {
		que      string
		ficheros []FicheroDeCartera
		opts     OpcionesCartera
		codigo   string
	}{
		{"ninguno", nil, OpcionesCartera{}, ""},
		{"demasiados", make([]FicheroDeCartera, maxAdjuntos+1), OpcionesCartera{}, ""},
		{"inicial que no está", uno, OpcionesCartera{Inicial: 2}, ""},
		{"inicial negativo", uno, OpcionesCartera{Inicial: -1}, ""},
		{"sin nombre", []FicheroDeCartera{{Nombre: " ../ "}}, OpcionesCartera{}, ""},
		{"carpetas muy hondas", []FicheroDeCartera{{Nombre: "a", Carpeta: hondo}}, OpcionesCartera{}, ""},
		{"demasiadas carpetas", anchas, OpcionesCartera{}, ""},
		{"fichero grande", []FicheroDeCartera{{Nombre: "a", Datos: grande}}, OpcionesCartera{}, "payload_too_large"},
	} {
		_, err := CrearCarteraPDF(c.ficheros, c.opts)
		var entrada *InputError
		var fallo *OperationFailure
		switch {
		case c.codigo == "" && !errors.As(err, &entrada):
			t.Errorf("%s: %v, quería un error de entrada", c.que, err)
		case c.codigo != "" && (!errors.As(err, &fallo) || fallo.Code != c.codigo):
			t.Errorf("%s: %v, quería %s", c.que, err, c.codigo)
		}
	}
	// Justo en el límite sí entra.
	justo := strings.Repeat("x/", maxProfundidadCarpetas)
	if _, err := CrearCarteraPDF([]FicheroDeCartera{{Nombre: "a", Carpeta: justo}}, OpcionesCartera{}); err != nil {
		t.Errorf("%d niveles: %v", maxProfundidadCarpetas, err)
	}
}

// Lo que llega de un formulario: las carpetas en paralelo a los ficheros.
func TestCarteraDesdeCampos(t *testing.T) {
	ficheros := []FicheroDeCartera{{Nombre: "a.txt", Datos: []byte("a")}, {Nombre: "b.txt", Datos: []byte("b")}}
	salida, err := CarteraDesdeCampos(ficheros, map[string]string{
		"carpetas": `["", "Anexos"]`, "columnas": `["Nom"]`, "inicial": "2", "titulo": "Dossier", "aviso": "Ouvrez-le.",
	})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, salida)
	p := d.PortfolioDelDocumento()
	if p == nil || p.Inicial != "b.txt" || p.Columnas[0].Nombre != "Nom" || !slices.Equal(p.Carpetas, []string{"", "Anexos"}) {
		t.Fatalf("%+v", p)
	}
	if ficheros[1].Carpeta != "" {
		t.Error("se tocó lo que llegaba")
	}
	if texto, _ := d.TextoPlano(0); !strings.Contains(texto, "Dossier") || !strings.Contains(texto, "Anexos/b.txt") {
		t.Errorf("portada:\n%s", texto)
	}
	for _, campos := range []map[string]string{
		{"carpetas": `["", "", "de más"]`},
		{"carpetas": `"Anexos"`},
		{"columnas": `{}`},
		{"inicial": "uno"},
	} {
		var entrada *InputError
		if _, err := CarteraDesdeCampos(ficheros, campos); !errors.As(err, &entrada) {
			t.Errorf("%v: %v", campos, err)
		}
	}
}
