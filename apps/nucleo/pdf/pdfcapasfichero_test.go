// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// hojaVacia es un documento de una página que se ve de 200×200, girada y con su caja lejos
// del origen.
func hojaVacia(t *testing.T, giro int) *PDFDoc {
	t.Helper()
	return reabrir(t, pdfMinimo(t, `<< /Size 5 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [-20 -20 400 400] /CropBox [50 30 250 230] /Rotate ` + strconv.Itoa(giro) + ` /Contents 4 0 R /Resources << >> >>`,
		flujoPDF("", []byte("0 1 1 rg 50 30 10 10 re f")),
	}))
}

// alrededorDe son las cuatro esquinas de una caja, por dentro, y el centro de cada lado, por fuera.
func alrededorDe(x0, y0, x1, y1 int) [][2]int {
	const d = 3
	mx, my := (x0+x1)/2, (y0+y1)/2
	return append(esquinasDeCaja(x0, y0, x1, y1), [2]int{mx, y1 + d}, [2]int{x1 + d, my}, [2]int{mx, y0 - d}, [2]int{x0 - d, my})
}

func TestLaCapaConUnaImagenVaDondeSeDice(t *testing.T) {
	t.Parallel()
	apaisada, dePie := pngDeDos(t, 80, 40), pngDeDos(t, 40, 80) // rojo arriba, azul abajo
	var foto, deColores bytes.Buffer
	if err := errors.Join(jpeg.Encode(&foto, dibujoDeDos(80, 160), &jpeg.Options{Quality: 100}), gif.Encode(&deColores, dibujoDeDos(80, 40), nil)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		nombre  string
		fichero []byte
		campos  map[string]string
		caja    [4]int
		quiere  string // sus esquinas, como se lee
	}{
		{"sin decir nada", apaisada, nil, [4]int{50, 75, 150, 125}, "RRAA"},
		{"de pie", dePie, map[string]string{"escala": "40", "posicion": "centro"}, [4]int{80, 60, 120, 140}, "RRAA"},
		{"GIF", deColores.Bytes(), nil, [4]int{50, 75, 150, 125}, "RRAA"},
		// La foto dice que hay que girarla a la derecha para verla: lo rojo queda a la derecha.
		{"una foto girada", conOrientacionEXIF(foto.Bytes(), 6), nil, [4]int{50, 75, 150, 125}, "ARAR"},
		// Los márgenes son los de las demás capas: aquí, 25.
		{"arriba a la izquierda", apaisada, map[string]string{"escala": "20", "posicion": "superior-izquierda"}, [4]int{25, 155, 65, 175}, "RRAA"},
		{"arriba en el centro", apaisada, map[string]string{"escala": "20", "posicion": "superior-centro"}, [4]int{80, 155, 120, 175}, "RRAA"},
		{"abajo a la derecha", apaisada, map[string]string{"escala": "20", "posicion": "inferior-derecha"}, [4]int{135, 25, 175, 45}, "RRAA"},
		// Con poco sitio, el margen se queda en lo que hay.
		{"casi entera, en una esquina", dePie, map[string]string{"escala": "90", "posicion": "inferior-derecha"}, [4]int{100, 10, 190, 190}, "RRAA"},
		{"un cuarto a la derecha", apaisada, map[string]string{"giro": "90", "escala": "40"}, [4]int{80, 60, 120, 140}, "ARAR"},
		{"y a la izquierda", apaisada, map[string]string{"giro": "-90", "escala": "40"}, [4]int{80, 60, 120, 140}, "RARA"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			campos := map[string]string{"opacidad": "100"}
			for k, v := range c.campos {
				campos[k] = v
			}
			for _, giro := range []int{0, 90, 180, 270} {
				d := conCapa(t, hojaVacia(t, giro), "marca-agua", campos, c.fichero...)
				if got := coloresEn(t, d, 0, alrededorDe(c.caja[0], c.caja[1], c.caja[2], c.caja[3])...); got != c.quiere+"...." {
					t.Errorf("en una página a %d°: se ve %s; quería %s", giro, got, c.quiere)
				}
			}
		})
	}
}

// Encima tapa y vela; detrás, lo escrito queda encima.
func TestLaCapaConUnFicheroVaEncimaODetras(t *testing.T) {
	t.Parallel()
	d := paginasDe200(t, "", []string{"0 1 1 rg 0 0 200 100 re f"})
	fichero := pngDeDos(t, 40, 40)
	en := [][2]int{{100, 150}, {100, 50}}
	for _, c := range []struct {
		op, opacidad, quiere string
	}{
		{"marca-agua", "100", "RA"},
		{"marca-agua", "", "(255 178 178)(0 179 255)"},
		{"fondo", "", "RC"},
		{"fondo", "40", "(255 153 153)C"},
	} {
		n := conCapa(t, d, c.op, map[string]string{"escala": EscalaDePagina, "opacidad": c.opacidad}, fichero...)
		if got := coloresEn(t, n, 0, en...); got != c.quiere {
			t.Errorf("%s al %q: se ve %s; quería %s", c.op, c.opacidad, got, c.quiere)
		}
	}
}

func imagenesEscritas(d *PDFDoc) int { return bytes.Count(d.buf, []byte("/Subtype /Image")) }

// Un solo recurso para todas las páginas, sean del tamaño que sean, y también tras cambiarla.
func TestElFicheroDeLaCapaVaUnaVez(t *testing.T) {
	t.Parallel()
	logo := pngDePrueba(t, 60, 40, false)
	tamano := func(paginas int) (int, *PDFDoc) {
		d := paginasDe200(t, "", slices.Repeat([]string{"0 g"}, paginas))
		n := conCapa(t, d, "fondo", nil, logo...)
		return len(n.buf) - len(reescribirPrueba(t, d).buf), n
	}
	una, _ := tamano(1)
	cien, d := tamano(100)
	if porPagina := (cien - una) / 99; porPagina > 400 || imagenesEscritas(d) != 1 {
		t.Errorf("cada página de más suma %d bytes, y hay %d imágenes", porPagina, imagenesEscritas(d))
	}

	mezcla := conCapa(t, d, "marca-agua", map[string]string{"nombre": "logo.png", "sustituye": d.CapasPuestas()[0].ID, "opacidad": "100", "escala": "20", "posicion": "superior-derecha"})
	c := mezcla.CapasPuestas()
	if len(c) != 1 || c[0].Clase != "marca-agua" || c[0].Texto != "logo.png" || c[0].Cuantas != 100 || imagenesEscritas(mezcla) != 1 {
		t.Errorf("tras cambiarla: %+v, con %d imágenes", c, imagenesEscritas(mezcla))
	}
}

// Al cambiar la opacidad, el sitio o las páginas no se vuelve a pedir el fichero, y sale lo
// mismo que si se hubiera puesto así.
func TestCambiarUnaCapaSinVolverADarElFichero(t *testing.T) {
	t.Parallel()
	original := paginasDe200(t, "", []string{"0 1 1 rg 0 0 40 40 re f", "0 g"})
	membrete := reescribirPrueba(t, libroDePrueba(t, "carta", "es")).buf
	for nombre, fichero := range map[string][]byte{"imagen": pngDeDos(t, 80, 40), "página de otro PDF": membrete} {
		puesta := conCapa(t, original, "marca-agua", map[string]string{"nombre": "x", "opacidad": "100", "giro": "15"}, fichero...)
		campos := map[string]string{"nombre": "x", "opacidad": "40", "escala": "30", "posicion": "inferior-derecha", "paginas": "2"}
		quiere := conCapa(t, original, "fondo", campos, fichero...)
		campos["sustituye"] = puesta.CapasPuestas()[0].ID
		cambiada := conCapa(t, puesta, "fondo", campos)
		for i := range 2 {
			if !bytes.Equal(pngDeLaVista(t, cambiada, i), pngDeLaVista(t, quiere, i)) {
				t.Errorf("%s: la página %d no se ve como puesta de primeras", nombre, i+1)
			}
		}
		if bytes.Equal(pngDeLaVista(t, cambiada, 1), pngDeLaVista(t, original, 1)) {
			t.Errorf("%s: no se ve", nombre)
		}
		if a, b := bytes.Count(cambiada.buf, []byte("/S /Transparency")), bytes.Count(quiere.buf, []byte("/S /Transparency")); a != b || a == 0 || bytes.Contains(puesta.buf, []byte("/S /Transparency")) {
			t.Errorf("%s: %d grupos de transparencia; de primeras, %d", nombre, a, b)
		}
		opaca := conCapa(t, cambiada, "fondo", map[string]string{"nombre": "x", "opacidad": "100", "sustituye": cambiada.CapasPuestas()[0].ID})
		if bytes.Contains(opaca.buf, []byte("/S /Transparency")) {
			t.Errorf("%s: opaca otra vez, sigue siendo un grupo de transparencia", nombre)
		}
	}
	// Y pasa a ser un texto, o una numeración, sin dejar nada del fichero.
	puesta := conCapa(t, original, "fondo", nil, pngDeDos(t, 80, 40)...)
	for op, texto := range map[string]string{"fondo": "BORRADOR", "numerar": ""} {
		n := conCapa(t, puesta, op, map[string]string{"texto": texto, "sustituye": puesta.CapasPuestas()[0].ID})
		if c := n.CapasPuestas(); len(c) != 1 || c[0].Clase != op || c[0].Campos["nombre"] != "" || imagenesEscritas(n) != 0 {
			t.Errorf("de un fichero a %s: %+v", op, c)
		}
	}
}

func TestLaCapaConUnFicheroSeListaPorSuNombre(t *testing.T) {
	t.Parallel()
	carta := reescribirPrueba(t, libroDePrueba(t, "carta", "es")).buf
	d := conCapa(t, libroDePrueba(t, "uno", "es"), "fondo", map[string]string{
		"nombre": "Membrete ñ.pdf", "texto": "no cuenta", "tamano": "9", "escala": "80", "giro": "-30", "opacidad": "50", "posicion": "superior-centro", "hoja": "2", "paginas": "1-2",
	}, carta...)
	for _, d := range []*PDFDoc{d, reescribirPrueba(t, d)} {
		puestas := d.CapasPuestas()
		puestas[0].ID = ""
		got, _ := json.Marshal(puestas)
		const quiere = `[{"id":"","clase":"fondo","texto":"Membrete ñ.pdf","paginas":"1-2","cuantas":2,` +
			`"campos":{"escala":"80","giro":"-30","nombre":"Membrete ñ.pdf","opacidad":"50","posicion":"superior-centro"}}]`
		if string(got) != quiere {
			t.Errorf("listada:\n%s\nquería:\n%s", got, quiere)
		}
	}
	if s := textoDeHoja(t, d, 0); !strings.Contains(s, "carta pagina 2") {
		t.Errorf("no es la página pedida: %q", s)
	}
	// Centrada lleva además los ajustes con que otros programas la reconocen.
	for giro, quiere := range map[string]string{
		"":   `<SourceFile name="CurrentImage"/><Scale value="-0.50"/><Rotation value="0.00"/><Opacity value="0.30"/><Location ontop="1"/>`,
		"90": `<SourceFile name="CurrentImage"/><Scale value="-0.50"/><Rotation value="-90.00"/><Opacity value="0.30"/><Location ontop="1"/>`,
	} {
		n := conCapa(t, libroDePrueba(t, "uno", "es"), "marca-agua", map[string]string{"giro": giro}, pngDeDos(t, 80, 40)...)
		if !bytes.Contains(n.buf, []byte(quiere)) || !bytes.Contains(n.buf, []byte("/ADBE_CompoundType")) {
			t.Errorf("girada %q: sin los ajustes %s", giro, quiere)
		}
	}
	if bytes.Contains(d.buf, []byte("/ADBE_CompoundType")) {
		t.Error("con un margen que no se sabe escribir, lleva ajustes")
	}
	// Sin decir cómo se llama, el que tenía; y de primeras, uno cualquiera.
	for _, x := range []struct {
		d      *PDFDoc
		quiere string
	}{{d, "Membrete ñ.pdf"}, {conCapa(t, d, "fondo", map[string]string{"sustituye": d.CapasPuestas()[0].ID}, pngDeDos(t, 8, 8)...), "Membrete ñ.pdf"}, {conCapa(t, libroDePrueba(t, "uno", "es"), "fondo", nil, carta...), "fichero"}} {
		n := conCapa(t, x.d, "fondo", map[string]string{"sustituye": x.d.CapasPuestas()[0].ID, "escala": "10"})
		if c := n.CapasPuestas(); len(c) != 1 || c[0].Texto != x.quiere || c[0].Campos["nombre"] != x.quiere {
			t.Errorf("sin nombre: %+v; quería %q", c, x.quiere)
		}
	}
	// Sin los metadatos se sigue pudiendo quitar.
	limpio, err := SanearMetadatosPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	if c := reabrir(t, limpio).CapasPuestas(); len(c) != 1 || c[0].Clase != "marca-agua" || c[0].Campos != nil {
		t.Errorf("tras limpiar los metadatos: %+v", c)
	}
	if n := sinCapas(t, reabrir(t, limpio), func(CapaPuesta) bool { return true }); strings.Contains(textoDeHoja(t, n, 0), "carta") {
		t.Error("no se quita")
	}
}

// La página de otro PDF va derecha, con sus comentarios y sin lo que su autor apagó.
func TestLaCapaConUnaPaginaDeOtroPDF(t *testing.T) {
	t.Parallel()
	otro := pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R 7 0 R] /D << /OFF [7 0 R] >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		// Se ve de 200×100, con lo rojo arriba.
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 300] /CropBox [50 50 150 250] /Rotate 90 /Contents 4 0 R /Annots [5 0 R]
/Resources << /Properties << /Si 6 0 R /No 7 0 R >> /XObject << /Et 9 0 R >> >> >>`,
		flujoPDF("", []byte("1 0 0 rg 0 0 100 300 re f 0 0 1 rg 100 0 100 300 re f /OC /Si BDC 0 1 0 rg 50 50 20 20 re f EMC /OC /No BDC 0 g 50 230 20 20 re f EMC")),
		`<< /Type /Annot /Subtype /Square /Rect [130 230 150 250] /F 4 /AP << /N 8 0 R >> >>`,
		`<< /Type /OCG /Name (Si) >>`,
		`<< /Type /OCG /Name (No) >>`,
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 20 20]", []byte("1 1 0 rg 0 0 20 20 re f")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 20 20] /StructParents 0", []byte("0 0 20 20 re n")),
	})
	for _, d := range []*PDFDoc{hojaVacia(t, 0), hojaVacia(t, 270), reabrir(t, pdfConCapas(t))} {
		antes := len(d.CapasDelDocumento())
		d = conCapa(t, d, "fondo", nil, otro...)
		// Ajustada a la hoja: (0, 50) a (200, 150). El verde, arriba a la izquierda; el comentario, abajo a la derecha.
		if got := coloresEn(t, d, 0, alrededorDe(0, 50, 200, 150)[:5]...) + coloresEn(t, d, 0, [2]int{100, 140}, [2]int{100, 60}); got != "VRAY.RA" {
			t.Errorf("se ve %s", got)
		}
		if bytes.Contains(d.buf, []byte("/StructParents 0")) {
			t.Error("se lleva los números de su etiquetado, que aquí son de otra cosa")
		}
		if capas := d.CapasDelDocumento(); len(capas) != antes+2 || capas[len(capas)-1].Visible {
			t.Errorf("las capas del documento: %+v", capas)
		}
	}
}

func TestLosErroresDelFicheroDeLaCapa(t *testing.T) {
	t.Parallel()
	d := libroDePrueba(t, "uno", "es")
	protegido, err := ProtegerPDF(reabrir(t, pdfConFormulario(t)), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	soloPermisos, err := ProtegerPDF(libroDePrueba(t, "dos", "es"), OpcionesProteccion{ContrasenaDueno: "x"})
	if err != nil {
		t.Fatal(err)
	}
	ajeno := pdfMinimo(t, `<< /Size 4 /Root 1 0 R /Encrypt << /Filter /De.Otro >> >>`, []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R >>"})
	logo := pngDeDos(t, 40, 40)
	enorme := append([]byte("GIF89a"), 0xff, 0xff, 0xff, 0xff, 0, 0, 0) // 65535 × 65535
	for _, c := range []struct {
		nombre  string
		fichero []byte
		campos  map[string]string
		codigo  string
	}{
		{"no es una imagen", []byte("hola, esto es un texto"), nil, "pdf_layer_file_unreadable"},
		{"vacío", []byte{}, nil, "pdf_layer_file_unreadable"},
		{"a medias", logo[:len(logo)/2], nil, "pdf_layer_file_unreadable"},
		{"un PDF roto", []byte("%PDF-1.7\nnada"), nil, "pdf_layer_file_unreadable"},
		{"demasiados píxeles", enorme, nil, "pdf_layer_file_too_large"},
		{"demasiados bytes", make([]byte, MaxLayerFileBytes+1), nil, "pdf_layer_file_too_large"},
		{"con contraseña", protegido, nil, "pdf_layer_file_protected"},
		{"con certificado", leerPubSec(t, "AESkeylength128.pdf"), nil, "pdf_layer_file_protected"},
		{"con la protección de otro fabricante", ajeno, nil, "pdf_layer_file_protected"},
		{"solo con permisos", soloPermisos, nil, ""},
		{"una página que no tiene", pdfConFormulario(t), map[string]string{"hoja": "2"}, "pdf_layer_file_page"},
		// Sus firmas dan igual: de él solo se copia el dibujo.
		{"firmado", firmadoConFormulario(t), nil, ""},
		{"escala", logo, map[string]string{"escala": "101"}, "bad_request"},
		{"giro", logo, map[string]string{"giro": "400"}, "bad_request"},
		{"opacidad", logo, map[string]string{"opacidad": "0"}, "bad_request"},
		{"páginas", logo, map[string]string{"paginas": "9"}, "pdf_page_missing"},
	} {
		_, err := ApplyLayerOperation("marca-agua", d, c.campos, c.fichero)
		if err == nil && c.codigo == "" {
			continue
		}
		if err == nil || DescribeOperationError(err).Code != c.codigo {
			t.Errorf("%s: %v; quería %q", c.nombre, err, c.codigo)
		}
	}
	for _, op := range []string{"encabezado", "bates"} {
		if _, err := ApplyLayerOperation(op, d, nil, logo); err == nil {
			t.Errorf("%s con un fichero: sin error", op)
		}
	}
	// Una de texto no se cambia por un fichero que nadie ha dado.
	texto := conCapa(t, d, "fondo", map[string]string{"texto": "x"})
	if _, err := ApplyLayerOperation("fondo", texto, map[string]string{"sustituye": texto.CapasPuestas()[0].ID}, nil); err == nil || DescribeOperationError(err).Message != "The text to be written is missing." {
		t.Errorf("sin texto ni fichero: %v", err)
	}
	// Ni la que lleva uno que no se puede leer: sin medidas, o que no está.
	for _, romper := range []func(puesta *PDFDoc, recursos pdfDict){
		func(puesta *PDFDoc, recursos pdfDict) {
			delete(puesta.resolver(recursos[contenidoDeCapa]).(*pdfStream).Dict, "BBox")
		},
		func(puesta *PDFDoc, recursos pdfDict) { recursos[contenidoDeCapa] = pdfRef{Num: 9999} },
	} {
		puesta := conCapa(t, d, "fondo", nil, logo...)
		paso := puesta.resolver(puesta.paginas[0].dict["Resources"]).(pdfDict)
		capa := puesta.resolver(puesta.resolver(paso["XObject"]).(pdfDict)["SytueCapa"]).(*pdfStream)
		romper(puesta, puesta.resolver(puesta.resolver(capa.Dict["Resources"]).(pdfDict)["XObject"]).(pdfDict))
		if _, err := ApplyLayerOperation("fondo", puesta, map[string]string{"sustituye": puesta.CapasPuestas()[0].ID}, nil); !errors.Is(err, errCapaIlegible) {
			t.Errorf("con lo que dibuja estropeado: %v", err)
		}
	}
	if _, err := ApplyLayerOperation("fondo", reabrir(t, firmadoConFormulario(t)), nil, logo); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("en un documento firmado: %v", err)
	}
}

// La marca de PDF/A se queda solo si lo puesto cumple, y de otro PDF nadie lo ha comprobado.
func TestLaCapaConUnFicheroYElPDFA(t *testing.T) {
	t.Parallel()
	var gris bytes.Buffer
	if err := png.Encode(&gris, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	otro := paginasDe200(t, recursosCuadro, []string{"q 40 0 0 40 20 100 cm /Im0 Do Q"}, cuadro).buf
	for _, c := range []struct {
		nombre, parte string
		intencion     int
		fichero       []byte
		opacidad      string
		quiere        string
	}{
		{"gris, opaca", "1", 3, gris.Bytes(), "100", "1b"},
		{"gris, velada, en la 1", "1", 3, gris.Bytes(), "50", ""},
		{"gris, velada, en la 2", "2", 3, gris.Bytes(), "50", "2b"},
		{"en color con intención de salida", "2", 3, pngDeDos(t, 8, 8), "100", "2b"},
		{"en color sin ella", "2", 0, pngDeDos(t, 8, 8), "100", ""},
		{"con transparencia, en la 1", "1", 3, pngDePrueba(t, 8, 8, true), "100", ""},
		{"de otro PDF", "2", 3, otro, "100", ""},
	} {
		d := conCapa(t, pdfADePrueba(t, c.parte, "B", c.intencion, false), "fondo", map[string]string{"opacidad": c.opacidad}, c.fichero...)
		if got := d.DeclaraPDFA(); got != c.quiere {
			t.Errorf("%s: declara %q; quería %q", c.nombre, got, c.quiere)
		}
		if c.parte == "1" && c.quiere != "" && bytes.Contains(d.buf, []byte("/Transparency")) {
			t.Errorf("%s: un grupo de transparencia, que PDF/A-1 no admite", c.nombre)
		}
	}
}
