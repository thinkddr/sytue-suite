// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Portfolios (pdfportfolio.go): carpetas, columnas, orden y documento inicial.
package pdf

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

// docPortfolio arma un Portfolio. `coleccion` es el cuerpo del /Collection y
// cada fichero es su clave en /EmbeddedFiles y su /CI; el nombre es la clave sin
// el prefijo de carpeta. Los objetos de `extra` se numeran desde 6+2·len(ficheros).
func docPortfolio(t *testing.T, coleccion string, ficheros [][2]string, extra ...string) *PDFDoc {
	t.Helper()
	objs := []string{"", "<< /Type /Collection " + coleccion + " >>"}
	var arbol strings.Builder
	for i, f := range ficheros {
		n := 6 + 2*i
		fmt.Fprintf(&arbol, "(%s) %d 0 R ", f[0], n)
		nombre := f[0][strings.IndexByte(f[0], '>')+1:]
		objs = append(objs,
			fmt.Sprintf("<< /Type /Filespec /F (%s) /EF << /F %d 0 R >> /CI << %s >> >>", nombre, n+1, f[1]),
			flujoAdjunto(nombre))
	}
	objs[0] = "<< /Names [" + arbol.String() + "] >>"
	return docConAdjuntos(t, `/Names << /EmbeddedFiles 4 0 R >> /Collection 5 0 R`, append(objs, extra...)...)
}

func nombresDeAdjuntos(d *PDFDoc) []string {
	lista := d.AdjuntosDelDocumento()
	out := make([]string, 0, len(lista))
	for _, a := range lista {
		out = append(out, a.Nombre)
	}
	return out
}

// Antes se veían la portada y los adjuntos en el orden del árbol de nombres:
// ni carpetas, ni columnas, ni el orden del autor.
func TestPortfolioConCarpetasYColumnas(t *testing.T) {
	d := docPortfolio(t, `/View /T /D (<1>b.pdf) /Sort << /S /Fecha /A false >>
		/Schema << /Type /CollectionSchema
			/Nombre << /Subtype /F /N (Nombre) /O 1 >>
			/Fecha << /Subtype /D /N (Fecha) /O 0 >>
			/Importe << /Subtype /N /N (Importe) /O 2 >>
			/Ref << /Subtype /S /N (Referencia) /O 3 /V false >>
			/Tam << /Subtype /Size /O 4 >>
			/Desc << /Subtype /Desc >>
			/Raro << /Subtype /X /N (No existe) >> >>
		/Folders << /Type /Folder /ID 0 /Name (Raiz) /Child <<
			/ID 1 /Name (Facturas) /Child << /ID 2 /Name (2025) >>
			/Next << /ID 3 /Name (Sin/\nnada) /Next << /ID 4 >> >> >> >>`,
		[][2]string{
			{"a.pdf", "/Fecha (D:20240105) /Importe 10 /Ref (X-1)"},
			{"<1>b.pdf", "/Fecha (D:20250301120000+01'00') /Importe 2.5 /Ref << /D (7) /P (Num. ) >>"},
			{"<2>c.txt", "/Importe (no es un numero) /Ref ()"},
			// Una carpeta que no existe: a la raíz, que es donde Acrobat lo enseña.
			{"<7>d.txt", "/Fecha (D:20241231) /Ref (D:2024)"},
			// La carpeta raíz también tiene /ID, y lo suyo va en la raíz.
			{"<0>e.txt", ""},
		})

	p := d.PortfolioDelDocumento()
	if p == nil {
		t.Fatal("no se reconoció el Portfolio")
	}
	if p.Vista != "iconos" || p.Inicial != "b.pdf" {
		t.Errorf("vista %q e inicial %q", p.Vista, p.Inicial)
	}
	columnas := make([]string, 0, len(p.Columnas))
	for _, c := range p.Columnas {
		columnas = append(columnas, c.Clave+":"+c.Nombre+":"+c.Tipo)
	}
	// En el orden de /O, sin la que no se ve ni la de un tipo que no existe; sin
	// /N, la clave.
	want := []string{"Fecha:Fecha:fecha", "Nombre:Nombre:nombre", "Importe:Importe:numero", "Tam:Tam:tamano", "Desc:Desc:descripcion"}
	if !slices.Equal(columnas, want) {
		t.Errorf("columnas %q", columnas)
	}
	// La barra de un nombre partiría la ruta, y una sin nombre se llama por su /ID.
	if want := []string{"", "Facturas", "Facturas/2025", "Sin_nada", "4"}; !slices.Equal(p.Carpetas, want) {
		t.Errorf("carpetas %q", p.Carpetas)
	}

	lista := d.AdjuntosDelDocumento()
	got := make([]string, 0, len(lista))
	for _, a := range lista {
		got = append(got, a.Carpeta+"|"+a.Nombre)
	}
	// Por fecha, de la más reciente a la más antigua, y lo que no tiene fecha detrás.
	if want := []string{"Facturas|b.pdf", "|d.txt", "|a.pdf", "Facturas/2025|c.txt", "|e.txt"}; !slices.Equal(got, want) {
		t.Errorf("lista %q", got)
	}
	b := lista[0].Valores
	if b["Fecha"] != "2025-03-01T12:00:00" || b["Importe"] != "2.5" || b["Nombre"] != "b.pdf" ||
		b["Ref"] != "Num. 7" || b["Tam"] != "5" {
		t.Errorf("valores de b.pdf %q", b)
	}
	// En una columna de números, el autor escribió un texto: se enseña el texto; uno
	// vacío no es un valor.
	if c := lista[3].Valores; c["Importe"] != "no es un numero" || len(c) != 3 {
		t.Errorf("valores de c.txt %q", c)
	}
	// En una de texto, lo que parece una fecha sigue siendo texto.
	if v := lista[1].Valores; v["Ref"] != "D:2024" || len(v) != 4 {
		t.Errorf("valores de d.txt %q", v)
	}

	datos, err := d.ExtraerAdjunto("c.txt", 0)
	if err != nil || string(datos) != "c.txt" {
		t.Errorf("el de la carpeta se extrae por su nombre: %q, %v", datos, err)
	}
}

// Las columnas que salen del fichero y no del /CI.
func TestPortfolioColumnasDelFichero(t *testing.T) {
	d := docConAdjuntos(t, `/Names << /EmbeddedFiles 4 0 R >> /Collection 5 0 R`,
		`<< /Names [(a.txt) 6 0 R] >>`,
		`<< /Schema << /Comp << /Subtype /CompressedSize >> /Mod << /Subtype /ModDate >>
			/Creado << /Subtype /CreationDate >> /Desc << /Subtype /Desc >> /Tam << /Subtype /Size >> >> >>`,
		// /UF, en Unicode, manda sobre /F.
		`<< /Type /Filespec /F (a.txt) /UF <FEFF00E1002E007400780074> /Desc (Hola) /EF << /F 7 0 R >> >>`,
		"<< /Type /EmbeddedFile /Length 5 /Params << /Size 99 /ModDate (D:20240102030405Z) "+
			"/CreationDate (D:20230101) >> >>\nstream\nhello\nendstream")
	lista := d.AdjuntosDelDocumento()
	if len(lista) != 1 {
		t.Fatalf("%+v", lista)
	}
	if lista[0].Nombre != "á.txt" {
		t.Errorf("nombre %q", lista[0].Nombre)
	}
	want := map[string]string{"Comp": "5", "Mod": "2024-01-02T03:04:05", "Creado": "2023-01-01T00:00:00", "Desc": "Hola", "Tam": "99"}
	if !maps.Equal(lista[0].Valores, want) {
		t.Errorf("%q", lista[0].Valores)
	}
}

func TestPortfolioOrden(t *testing.T) {
	const esquema = `/Schema << /Nombre << /Subtype /F >> /Ref << /Subtype /S >> /Importe << /Subtype /N >>
		/Grupo << /Subtype /S >> /Fecha << /Subtype /D >> >>`
	ficheros := [][2]string{
		// El prefijo /P se enseña delante y no cuenta para ordenar.
		{"uno", "/Ref << /D (b) /P (zz) >> /Importe 10 /Grupo (x) /Fecha (D:2025)"},
		{"dos", "/Ref (C) /Importe 2.5 /Grupo (y) /Fecha (no es una fecha)"},
		{"tres", "/Importe 1 /Grupo (x)"},
		{"cuatro", "/Ref (a) /Grupo (y) /Fecha (D:2024)"},
	}
	for _, c := range []struct {
		orden string
		want  []string
	}{
		// Sin distinguir mayúsculas, y lo que no tiene valor, detrás.
		{`/S /Ref`, []string{"cuatro", "uno", "dos", "tres"}},
		{`/S /Ref /A false`, []string{"dos", "uno", "cuatro", "tres"}},
		// Por su valor: «10» no va delante de «2.5».
		{`/S /Importe`, []string{"tres", "dos", "uno", "cuatro"}},
		// Empates de la primera, por la segunda y al revés.
		{`/S [/Grupo /Ref] /A [true false]`, []string{"uno", "tres", "dos", "cuatro"}},
		// Un booleano solo vale para todas.
		{`/S [/Grupo /Ref] /A false`, []string{"dos", "cuatro", "uno", "tres"}},
		{`/S /Nombre`, []string{"cuatro", "dos", "tres", "uno"}},
		// Una fecha que no se entiende cuenta como texto, y va detrás de las fechas.
		{`/S /Fecha`, []string{"cuatro", "uno", "dos", "tres"}},
		// Lo que no está en el esquema no ordena: el del documento.
		{`/S /Otra`, []string{"uno", "dos", "tres", "cuatro"}},
		{``, []string{"uno", "dos", "tres", "cuatro"}},
	} {
		t.Run(c.orden, func(t *testing.T) {
			d := docPortfolio(t, esquema+` /Sort << `+c.orden+` >>`, ficheros)
			if got := nombresDeAdjuntos(d); !slices.Equal(got, c.want) {
				t.Errorf("orden %q", got)
			}
		})
	}
}

func TestPortfolioVistaEInicial(t *testing.T) {
	for _, c := range []struct {
		coleccion, vista, inicial string
	}{
		{`/View /H /D <FEFF0062>`, "oculta", "b"},
		{`/View /C /D (nadie)`, "detalles", ""},
		{``, "detalles", ""},
	} {
		d := docPortfolio(t, c.coleccion, [][2]string{{"a", ""}, {"b", ""}})
		p := d.PortfolioDelDocumento()
		if p == nil || p.Vista != c.vista || p.Inicial != c.inicial || !slices.Equal(p.Carpetas, []string{""}) {
			t.Errorf("%s: %+v", c.coleccion, p)
		}
	}
	if p := docConAdjuntos(t, "").PortfolioDelDocumento(); p != nil {
		t.Errorf("un PDF sin /Collection no es un Portfolio: %+v", p)
	}
}

// Una carpeta que vuelve sobre sí misma por /Next o por /Child se recorre una
// vez y la lectura acaba.
func TestPortfolioCarpetasEnBucle(t *testing.T) {
	d := docPortfolio(t, `/Folders 8 0 R`, [][2]string{{"<1>a", ""}},
		`<< /ID 0 /Child 9 0 R >>`, `<< /ID 1 /Name (A) /Next 9 0 R /Child 9 0 R >>`)
	p := d.PortfolioDelDocumento()
	if p == nil || len(p.Carpetas) > maxProfundidadCarpetas+1 || p.Carpetas[1] != "A" {
		t.Fatalf("%+v", p)
	}
	if a := d.AdjuntosDelDocumento(); len(a) != 1 || a[0].Carpeta != "A" {
		t.Errorf("%+v", a)
	}
}

func TestLeerFechaPDF(t *testing.T) {
	for s, want := range map[string]string{
		"D:2025":                  "2025-01-01T00:00:00Z",
		"D:20250301":              "2025-03-01T00:00:00Z",
		"20250301":                "2025-03-01T00:00:00Z",
		"D:20250301120000Z":       "2025-03-01T12:00:00Z",
		"D:20250301120000Z00'00'": "2025-03-01T12:00:00Z",
		"D:20250301120000+01'00'": "2025-03-01T12:00:00+01:00",
		"D:20250301120000-0530":   "2025-03-01T12:00:00-05:30",
		"D:20250301120000+01'00":  "2025-03-01T12:00:00+01:00",
		"D:20250301120000+05'30'": "2025-03-01T12:00:00+05:30",
		"D:20250301120000+05":     "2025-03-01T12:00:00+05:00",
		"D:202503Z":               "2025-03-01T00:00:00Z",
		"":                        "",
		"D:2025023":               "",
		"D:20250231":              "",
		"D:20251301":              "",
		"D:20250301250000":        "",
		"D:20250301120000+25'00'": "",
		"D:202":                   "",
		"hola":                    "",
		// Con espacios alrededor, como la escriben algunos productores.
		"\tD:202503011200\n":        "2025-03-01T12:00:00Z",
		"D:20250301120000+01'00'xx": "2025-03-01T12:00:00+01:00",
	} {
		got := ""
		if f, ok := leerFechaPDF(s); ok {
			got = f.Format(time.RFC3339)
		}
		if got != want {
			t.Errorf("%q: %q, no %q", s, got, want)
		}
	}
}

// Un «informe.pdf» en cada carpeta: antes se veía uno, y «Abrir» o «Guardar» daban
// siempre el primero.
func TestPortfolioDosFicherosConElMismoNombre(t *testing.T) {
	d := docConAdjuntos(t, `/Names << /EmbeddedFiles 4 0 R >> /Collection 5 0 R`,
		`<< /Names [(<1>informe.pdf) 6 0 R (<2>informe.pdf) 8 0 R] >>`,
		`<< /Type /Collection /D (<2>informe.pdf) /Folders << /Type /Folder /ID 0 /Name (R)
			/Child << /ID 1 /Name (2024) /Next << /ID 2 /Name (2025) >> >> >> >>`,
		`<< /Type /Filespec /F (informe.pdf) /EF << /F 7 0 R >> >>`,
		flujoAdjunto("del 2024"),
		`<< /Type /Filespec /F (informe.pdf) /EF << /F 9 0 R >> >>`,
		flujoAdjunto("del 2025"))

	porCarpeta := map[string]Adjunto{}
	for _, a := range d.AdjuntosDelDocumento() {
		porCarpeta[a.Carpeta] = a
	}
	if len(porCarpeta) != 2 || porCarpeta["2024"].Cual != 0 || porCarpeta["2025"].Cual != 1 {
		t.Fatalf("%+v", porCarpeta)
	}
	if p := d.PortfolioDelDocumento(); p.Inicial != "informe.pdf" || p.InicialCual != 1 {
		t.Errorf("inicial %q %d, quería el de 2025", p.Inicial, p.InicialCual)
	}
	for carpeta, a := range porCarpeta {
		if datos, err := d.ExtraerAdjunto(a.Nombre, a.Cual); err != nil || string(datos) != "del "+carpeta {
			t.Errorf("%s: %q, %v", carpeta, datos, err)
		}
	}
}
