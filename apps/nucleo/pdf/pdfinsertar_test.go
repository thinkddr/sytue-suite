// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"slices"
	"strings"
	"testing"
)

func insertar(t *testing.T, d *PDFDoc, ins Insercion) *PDFDoc {
	t.Helper()
	out, err := InsertarPaginasPDF(d, ins)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// paginasDichas resume el texto de cada página; «-» es una en blanco.
func paginasDichas(t *testing.T, d *PDFDoc) string {
	t.Helper()
	dichas := make([]string, d.NumPaginas())
	for i := range dichas {
		txt, err := d.TextoPlano(i)
		if err != nil {
			t.Fatal(err)
		}
		if dichas[i] = strings.ReplaceAll(strings.TrimSpace(txt), " pagina ", ""); dichas[i] == "" {
			dichas[i] = "-"
		}
	}
	return strings.Join(dichas, " ")
}

// Insertar deja el mismo documento con más páginas: los marcadores y los enlaces
// siguen llevando a donde llevaban, los rótulos se corren y nada se pierde.
func TestInsertarConservaElDocumento(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		que      string
		ins      Insercion
		paginas  string
		indice   string
		rotulos  string
		adjuntos []string
	}{
		{
			"en blanco tras la 1",
			Insercion{Tras: 1, Blancas: 2},
			"uno1 - - uno2 uno3 uno4",
			"uno portada:0 uno capitulo:3 >uno apartado:4 uno anexo:5", "0:r1 4:D1",
			[]string{"datos.txt"},
		},
		{
			"en blanco delante",
			Insercion{Blancas: 1},
			"- uno1 uno2 uno3 uno4",
			"uno portada:1 uno capitulo:2 >uno apartado:3 uno anexo:4", "0:r1 3:D1",
			[]string{"datos.txt"},
		},
		{
			"repetir la 3 delante de la 1",
			Insercion{Repetidas: []int{2}},
			"uno3 uno1 uno2 uno3 uno4",
			"uno portada:1 uno capitulo:2 >uno apartado:3 uno anexo:4", "0:r1 3:D1",
			[]string{"datos.txt"},
		},
		{
			"otro al final",
			Insercion{Tras: 4, Otros: []*PDFDoc{libroDePrueba(t, "dos", "en")}},
			"uno1 uno2 uno3 uno4 dos1 dos2 dos3 dos4",
			"uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3 dos portada:4 dos capitulo:5 >dos apartado:6 dos anexo:7",
			"0:r1 2:D1",
			[]string{"datos.txt", "datos (2).txt"},
		},
		{
			"otro delante",
			Insercion{Otros: []*PDFDoc{libroDePrueba(t, "dos", "en")}},
			"dos1 dos2 dos3 dos4 uno1 uno2 uno3 uno4",
			"uno portada:4 uno capitulo:5 >uno apartado:6 uno anexo:7 dos portada:0 dos capitulo:1 >dos apartado:2 dos anexo:3",
			"0:r1 6:D1",
			[]string{"datos.txt", "datos (2).txt"},
		},
	} {
		d := insertar(t, libroDePrueba(t, "uno", "es"), c.ins)
		if got := paginasDichas(t, d); got != c.paginas {
			t.Errorf("%s: páginas %s; quería %s", c.que, got, c.paginas)
		}
		if got := indiceEscrito(d); got != c.indice {
			t.Errorf("%s: marcadores\n%s; quería\n%s", c.que, got, c.indice)
		}
		if got := rotulosEscritos(d); got != c.rotulos {
			t.Errorf("%s: rótulos %q; quería %q", c.que, got, c.rotulos)
		}
		if got := adjuntosEscritos(d); len(got) != len(c.adjuntos) {
			t.Errorf("%s: adjuntos %v; quería %v", c.que, got, c.adjuntos)
		}
		if l, _ := d.catalogo()["Lang"].(pdfString); string(l) != "es" {
			t.Errorf("%s: el idioma del documento es %q", c.que, l)
		}
		// Se abre donde se abría: en su última página.
		apertura := d.paginaDeDestino(d.catalogo()["OpenAction"], d.paginaPorObjeto())
		if txt, _ := d.TextoPlano(max(apertura, 0)); apertura < 0 || !strings.Contains(txt, "uno pagina 4") {
			t.Errorf("%s: se abre en la página %d", c.que, apertura)
		}
	}
}

// La página repetida lleva sus propias notas: borrar la de una no borra la de la
// otra.
func TestInsertarRepetidaTieneSusNotas(t *testing.T) {
	t.Parallel()
	con, err := AnadirAnotacionesPDF(libroDePrueba(t, "uno", "es"), []Anotacion{
		{Pagina: 1, Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}, Texto: "revisar", Color: [3]float64{1, 0, 0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := insertar(t, reabrir(t, con), Insercion{Tras: 2, Repetidas: []int{1}})
	paginas := func(d *PDFDoc) (ps []int) {
		for _, a := range d.AnotacionesDelDocumento() {
			if a.Texto == "revisar" {
				ps = append(ps, a.Pagina)
			}
		}
		return ps
	}
	if got := paginas(d); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("la nota está en %v", got)
	}
	for i, a := range d.AnotacionesDelDocumento() {
		if a.Texto == "revisar" && a.Pagina == 1 {
			out, err := BorrarAnotacionesPDF(d, []int{i})
			if err != nil {
				t.Fatal(err)
			}
			if got := paginas(reabrir(t, out)); !slices.Equal(got, []int{2}) {
				t.Errorf("al borrar la de la original quedan en %v", got)
			}
		}
	}
}

// Las hojas en blanco miden lo que la de al lado, como se ve.
func TestInsertarEnBlancoDelTamanoDeLaDeAlLado(t *testing.T) {
	t.Parallel()
	d := insertar(t, paginaEnBlanco(t, "10 20 310 420", 90), Insercion{Tras: 1, Blancas: 1})
	for i, p := range d.paginas {
		if p.Ancho != 400 || p.Alto != 300 {
			t.Errorf("la página %d mide %g × %g", i+1, p.Ancho, p.Alto)
		}
	}
}

// Un documento protegido sigue protegido aunque su primera página sea nueva, y la
// declaración PDF/A se queda con hojas en blanco y se cae con páginas de otro.
func TestInsertarConservaLaProteccionYElArchivo(t *testing.T) {
	t.Parallel()
	protegido, err := ProtegerPDF(docDePrueba(t, "secreto"), OpcionesProteccion{ContrasenaUsuario: "abre", ContrasenaDueno: "manda", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	abierto, err := LeerPDFConClave(protegido, "abre")
	if err != nil {
		t.Fatal(err)
	}
	out, err := InsertarPaginasPDF(abierto, Insercion{Blancas: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerPDF(out); err == nil {
		t.Error("con una hoja delante, el documento protegido quedó en claro")
	}

	archivo, err := PrepararArchivoPDF(paginaEnBlanco(t, "0 0 200 200", 0), OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	if got := insertar(t, reabrir(t, archivo), Insercion{Blancas: 1}).DeclaraPDFA(); got == "" {
		t.Error("una hoja en blanco quitó la declaración PDF/A")
	}
	con := insertar(t, reabrir(t, archivo), Insercion{Otros: []*PDFDoc{docDePrueba(t, "de otro")}})
	if got := con.DeclaraPDFA(); got != "" {
		t.Errorf("con páginas de otro sigue declarando PDF/A-%s", got)
	}
}

func TestInsertarRechazaLoImposible(t *testing.T) {
	t.Parallel()
	for _, f := range []map[string]string{
		{},
		{"blancas": "0"},
		{"blancas": "-1"},
		{"blancas": "101"},
		{"blancas": "dos"},
		{"blancas": "1", "tras": "5"},
		{"blancas": "1", "tras": "-1"},
		{"paginas": "9"},
	} {
		if _, err := ApplyPageInsertion(PageInsertion, f, libroDePrueba(t, "uno", "es")); err == nil {
			t.Errorf("se insertó con %v", f)
		}
	}
	// Sin decir dónde, al final.
	out, err := ApplyPageInsertion(PageInsertion, map[string]string{"blancas": "1"}, libroDePrueba(t, "uno", "es"))
	if err != nil {
		t.Fatal(err)
	}
	if got := paginasDichas(t, reabrir(t, out)); got != "uno1 uno2 uno3 uno4 -" {
		t.Errorf("páginas %s", got)
	}
}
