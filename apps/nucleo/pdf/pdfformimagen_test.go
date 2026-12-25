// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const accionDeImagen = `/A << /S /JavaScript /JS (event.target.buttonImportIcon\(\);) >>`

func botonDeImagen(mk string) string {
	return `<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (foto) /TU (La foto) /Rect [100 100 300 200] /MK << ` + mk + ` >> ` + accionDeImagen + ` >>`
}

// cuatroColores lleva en sus esquinas rojo y verde, arriba, y azul y amarillo.
func cuatroColores(ancho, alto int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			img.SetRGBA(x, y, [4]color.RGBA{{220, 30, 30, 255}, {30, 180, 60, 255}, {30, 50, 210, 255}, {230, 200, 30, 255}}[2*(y*2/alto)+x*2/ancho])
		}
	}
	return img
}

func enPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// ponerImagen rellena «foto» y devuelve el documento.
func ponerImagen(t *testing.T, d *PDFDoc, fichero []byte) *PDFDoc {
	t.Helper()
	salida, err := rellenarTodo(d, loRellenado{imagenes: map[string][]byte{"foto": fichero}})
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, salida)
}

// dondeSeVen es la caja de cada color de cuatroColores en la hoja, en puntos.
func dondeSeVen(t *testing.T, d *PDFDoc) map[string][4]float64 {
	t.Helper()
	img := pintadaRGBA(t, d.buf)
	out := map[string][4]float64{}
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			px := img.RGBAAt(x, y)
			nombre := ""
			switch {
			case px.R > 190 && px.G < 80 && px.B < 80:
				nombre = "rojo"
			case px.R < 80 && px.G > 150 && px.B < 100:
				nombre = "verde"
			case px.R < 80 && px.G < 90 && px.B > 180:
				nombre = "azul"
			case px.R > 200 && px.G > 170 && px.B < 80:
				nombre = "amarillo"
			default:
				continue
			}
			c, hay := out[nombre]
			if !hay {
				c = [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
			}
			abajo := float64(img.Rect.Dy() - y - 1)
			out[nombre] = [4]float64{min(c[0], float64(x)), min(c[1], abajo), max(c[2], float64(x+1)), max(c[3], abajo+1)}
		}
	}
	return out
}

// La imagen queda donde dice el /IF, dentro del recuadro y girada como el campo.
func TestLaImagenDeUnCampoQuedaEnSuSitio(t *testing.T) {
	foto := enPNG(t, cuatroColores(40, 20))
	for mk, quiero := range map[string][4]float64{
		``:                                    {104, 102, 296, 198},
		`/TP 1 /IF << /FB true >>`:            {100, 100, 300, 200},
		`/IF << /S /A >>`:                     {102, 102, 298, 198},
		`/IF << /SW /N >>`:                    {180, 140, 220, 160},
		`/IF << /SW /N /A [0 1] >>`:           {102, 178, 142, 198},
		`/IF << /SW /B >>`:                    {180, 140, 220, 160},
		`/IF << /SW /S >>`:                    {104, 102, 296, 198},
		`/IF << /A [7 -1] /S /A >>`:           {102, 102, 298, 198},
		`/BC [0 0 0] /BG [0 1 1]`:             {104, 102, 296, 198},
		`/TP 4 /CA (Vale)`:                    {102, 106, 277, 194}, // el rótulo, a la derecha
		`/TP 4 /CA (Vale) /IF << /FB true >>`: {102, 106, 277, 194},
		`/TP 1 /CA (No se enseña)`:            {104, 102, 296, 198},
		`/TP 6 /CA (Vale) /IF << >>`:          {104, 102, 296, 198},
	} {
		d := ponerImagen(t, reabrir(t, formularioDe(t, botonDeImagen(mk))), foto)
		ven := dondeSeVen(t, d)
		todo := cajaDePuntos([][2]float64{
			{ven["rojo"][0], ven["azul"][1]}, {ven["verde"][2], ven["rojo"][3]},
		})
		for i := range todo {
			if math.Abs(todo[i]-quiero[i]) > 1.5 {
				t.Errorf("%s: se ve en %v, no en %v", mk, todo, quiero)
				break
			}
		}
		if ven["rojo"][0] >= ven["verde"][0] || ven["azul"][1] >= ven["rojo"][1] {
			t.Errorf("%s: no está derecha: %v", mk, ven)
		}
		if strings.Contains(mk, "/BG") {
			img := pintadaRGBA(t, d.buf)
			if fondo, borde := img.RGBAAt(102, 600-150), img.RGBAAt(100, 600-150); fondo.G < 200 || fondo.R > 60 || borde.G > 60 {
				t.Errorf("fondo %v, borde %v", fondo, borde)
			}
		}
	}

	ven := dondeSeVen(t, ponerImagen(t, reabrir(t, formularioDe(t, botonDeImagen(`/R 90`))), foto))
	// Contra el reloj: arriba de la imagen es la izquierda del campo.
	if rojo, amarillo := ven["rojo"], ven["amarillo"]; math.Abs(rojo[0]-176) > 1.5 || math.Abs(rojo[1]-102) > 1.5 || math.Abs(amarillo[2]-224) > 1.5 || math.Abs(amarillo[3]-198) > 1.5 {
		t.Errorf("girada, se ve en %v", ven)
	}
}

// Con «S» solo se agranda la que no llega y con «B» solo se encoge la que no cabe.
func TestCuandoCambiaDeTamanoUnaImagen(t *testing.T) {
	type caja = [4]float64
	entera, baja := caja{0, 0, 100, 50}, caja{40, 20, 60, 30}    // una de 20 × 10
	alta, encogida := caja{40, -25, 60, 75}, caja{45, 0, 55, 50} // una de 20 × 100
	for cuando, quiero := range map[string][2]caja{
		"A": {entera, encogida}, "B": {baja, encogida}, "S": {entera, alta}, "N": {baja, alta},
	} {
		h := HuecoDeImagen{En: entera, Cuando: cuando, X: 0.5, Y: 0.5}
		if got := [2]caja{h.Caja(20, 10), h.Caja(20, 100)}; got != quiero {
			t.Errorf("%s: %v, no %v", cuando, got, quiero)
		}
	}
}

// Lo que queda escrito es lo que ponen los demás programas, y el sitio que se le dice a la
// pantalla es el mismo.
func TestLoQueSeEscribeAlPonerUnaImagen(t *testing.T) {
	doc := reabrir(t, formularioDe(t, botonDeImagen(`/CA (Foto)`),
		strings.Replace(botonDeImagen(`/TP 1`), "/T (foto)", "/T (otra)", 1)))
	hueco := &HuecoDeImagen{En: [4]float64{2, 2, 198, 98}, Cuando: "A", X: 0.5, Y: 0.5}
	s := campoDe(t, doc, "foto").Sitios[0]
	if !reflect.DeepEqual(s.Imagen, hueco) || s.Accion.Hace != "imagen" {
		t.Errorf("antes, %+v", s.Imagen)
	}
	if otra := campoDe(t, doc, "otra").Sitios[0]; otra.Rotulo != nil || s.Rotulo == nil {
		t.Error("el que solo enseña la imagen no tiene texto, y el otro sí")
	}
	d := ponerImagen(t, doc, enPNG(t, cuatroColores(40, 20)))
	hueco.Hay = true
	if got := campoDe(t, d, "foto").Sitios[0].Imagen; !reflect.DeepEqual(got, hueco) {
		t.Errorf("después, %+v", got)
	}
	mk := d.resolver(objetoDeCampo(t, d, "foto")["MK"]).(pdfDict)
	icono, ok := d.resolver(mk["I"]).(*pdfStream)
	if !ok || d.matrizDe(icono.Dict) != (matriz{1, 0, 0, 1, -20, -10}) {
		t.Fatalf("/I = %+v", icono)
	}
	if tp, _ := comoEntero(mk["TP"]); tp != 1 || mk["IF"] == nil || mk["CA"] == nil {
		t.Errorf("/MK = %v", mk)
	}

	// Aplanado se sigue viendo.
	plano, err := AplanarFormularioPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	if ven := dondeSeVen(t, reabrir(t, plano)); len(ven) != 4 {
		t.Errorf("aplanado se ve %v", ven)
	}
}

// Al cambiarla o quitarla, la de antes no se queda en el fichero.
func TestCambiarYQuitarLaImagenDeUnCampo(t *testing.T) {
	d := ponerImagen(t, reabrir(t, formularioDe(t,
		`<< /FT /Btn /Ff 65536 /T (foto) /Kids [6 0 R 7 0 R] >>`,
		strings.Replace(botonDeImagen(`/BC [0 0 0] /TP 1 /CA (WWWWWWWW)`), "/T (foto)", "/Parent 5 0 R", 1),
		strings.Replace(botonDeImagen(`/CA (Tu foto) /TP 2`), "/T (foto) /TU (La foto) /Rect [100 100 300 200]", "/Parent 5 0 R /Rect [100 300 300 400]", 1),
	)), jpegDePrueba(t, 30, 30))
	if n := len(imagenesDelFichero(t, d.buf)); n != 1 {
		t.Fatalf("hay %d imágenes, para dos sitios", n)
	}
	d = ponerImagen(t, d, enPNG(t, cuatroColores(40, 20)))
	if n := len(imagenesDelFichero(t, d.buf)); n != 1 {
		t.Errorf("cambiada, hay %d imágenes", n)
	}
	if ven := dondeSeVen(t, d); ven["rojo"][3] < 390 || ven["azul"][1] > 104 {
		t.Errorf("no se ve en los dos sitios: %v", ven)
	}
	d = ponerImagen(t, d, nil)
	if n := len(imagenesDelFichero(t, d.buf)); n != 0 {
		t.Errorf("quitada, quedan %d", n)
	}
	for _, s := range campoDe(t, d, "foto").Sitios {
		if s.Imagen == nil || s.Imagen.Hay {
			t.Errorf("quitada, %+v", s.Imagen)
		}
	}
	oscuros := func(x0, y0, x1, y1 int) (n int) {
		img := pintadaRGBA(t, d.buf)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if img.RGBAAt(x, 600-y).R < 100 {
					n++
				}
			}
		}
		return n
	}
	if marco, rotulo := oscuros(100, 98, 300, 202), oscuros(100, 300, 300, 400); marco < 400 || rotulo < 20 {
		t.Errorf("sin imagen se ven %d del recuadro y %d del rótulo", marco, rotulo)
	}
	if n := oscuros(110, 110, 290, 190); n != 0 {
		t.Errorf("enseña el rótulo de uno que es solo para la imagen: %d", n)
	}
}

// Una foto de móvil sale derecha.
func TestLaFotoDeUnCampoSaleDerecha(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, cuatroColores(40, 20), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	ven := dondeSeVen(t, ponerImagen(t, reabrir(t, formularioDe(t, botonDeImagen(``))), conOrientacionEXIF(buf.Bytes(), 6)))
	// 6 es girada a la derecha: 20 de ancho y 40 de alto, con el rojo arriba a la derecha.
	if rojo, azul := ven["rojo"], ven["azul"]; rojo[0] <= azul[0] || math.Abs(rojo[2]-224) > 2 || math.Abs(azul[0]-176) > 2 {
		t.Errorf("se ve en %v", ven)
	}
}

// Es de imagen solo el que hace exactamente eso.
func TestReconocerElGuionDeImagen(t *testing.T) {
	for guion, quiero := range map[string]bool{
		`event.target.buttonImportIcon();`:                                       true,
		"\n event.target . buttonImportIcon ( ) ":                                true,
		"// Prompt user to select file\r\revent.target.buttonImportIcon();":      true,
		"/* foto */ event.target.buttonImportIcon();\r\n":                        true,
		`// event.target.buttonImportIcon();`:                                    false,
		`event.target.buttonImportIcon("/c/foto.pdf");`:                          false,
		`event.target.buttonImportIcon(); app.launchURL("https://example.org");`: false,
		`event.target.buttonImportIcon(); event.target.buttonImportIcon();`:      false,
		"// foto\u2028app.beep();\nevent.target.buttonImportIcon();":             false,
		`"event".target.buttonImportIcon();`:                                     false,
		`this.getField("x").buttonImportIcon();`:                                 false,
		`event.target.buttonImportIcon()` + strings.Repeat(" ", maxLlamadaAF):    false,
		``: false,
	} {
		if got := esGuionDeImagen(guion); got != quiero {
			t.Errorf("%q: %v", guion, got)
		}
	}
	d := reabrir(t, formularioDe(t, botonDeImagen(``),
		strings.Replace(strings.Replace(botonDeImagen(``), "/T (foto)", "/T (dos)", 1), `\(\);)`, `\(\);) /Next << /S /ResetForm >>`, 1)))
	if a := campoDe(t, d, "dos").Sitios[0].Accion; a.Hace != "otra" {
		t.Errorf("con algo más detrás, %q", a.Hace)
	}
	if a := d.AccionesPDF().Acciones; len(a) == 0 || !a[0].Entendida {
		t.Errorf("acciones = %v", a)
	}
	if _, err := rellenarTodo(d, loRellenado{imagenes: map[string][]byte{"dos": enPNG(t, cuatroColores(4, 4))}}); err == nil {
		t.Error("pone una imagen en un botón que no es de imagen")
	}
}

func TestCrearUnCampoDeImagen(t *testing.T) {
	d, err := LeerPDF(formularioDe(t))
	if err != nil {
		t.Fatal(err)
	}
	out, err := AnadirCamposPDF(d, []CampoNuevo{{Tipo: CampoBoton, Imagen: true, Nombre: "foto", Etiqueta: "La foto", Rect: [4]float64{100, 100, 300, 200}}})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	campo := objetoDeCampo(t, d, "foto")
	mk := d.resolver(campo["MK"]).(pdfDict)
	quiero := pdfDict{"SW": pdfName("A"), "S": pdfName("P"), "A": pdfArray{0.5, 0.5}}
	if tp, _ := comoEntero(mk["TP"]); tp != 1 || !reflect.DeepEqual(mk["IF"], quiero) || mk["CA"] != nil {
		t.Errorf("/MK = %v", mk)
	}
	if a := d.resolver(campo["A"]).(pdfDict); a["S"] != pdfName("JavaScript") || d.textoDeGuion(a["JS"]) != "event.target.buttonImportIcon();" {
		t.Errorf("/A = %v", a)
	}
	c := campoDe(t, d, "foto")
	if s := c.Sitios[0]; c.Tipo != CampoBoton || s.Rotulo != nil || s.Accion.Hace != "imagen" || s.Imagen == nil {
		t.Errorf("se lee %+v", s)
	}
	if ven := dondeSeVen(t, ponerImagen(t, d, enPNG(t, cuatroColores(40, 20)))); len(ven) != 4 {
		t.Errorf("se ve %v", ven)
	}
}

// Un botón cualquiera pasa a ser de imagen y vuelve, con su texto.
func TestUnBotonPasaASerDeImagen(t *testing.T) {
	d := reabrir(t, formularioDe(t, `<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (foto) /Rect [100 100 300 200] /MK << /CA (Vale) >> /A << /S /ResetForm >> >>`))
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "foto", Accion: &AccionDeBoton{Hace: "imagen"}})
	if s := campoDe(t, d, "foto").Sitios[0]; s.Imagen == nil || s.Rotulo != nil {
		t.Fatalf("de imagen, %+v", s)
	}
	vuelve := cambiarCampos(t, d, CampoCambiado{Nombre: "foto", Accion: &AccionDeBoton{Hace: "imprimir"}})
	if s := campoDe(t, vuelve, "foto").Sitios[0]; s.Imagen != nil || s.Rotulo == nil || *s.Rotulo != "Vale" {
		t.Errorf("de vuelta, %+v", s)
	}

	// Al cambiarle la forma, la imagen no se estira; y sigue ahí si el botón hace otra cosa.
	d = ponerImagen(t, d, enPNG(t, cuatroColores(40, 20)))
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "foto", Rect: &[4]float64{100, 100, 200, 300}, Accion: &AccionDeBoton{Hace: "imprimir"}})
	ven := dondeSeVen(t, d)
	if rojo, amarillo := ven["rojo"], ven["amarillo"]; math.Abs(rojo[0]-102) > 1.5 || math.Abs(rojo[3]-224) > 1.5 || math.Abs(amarillo[2]-198) > 1.5 || math.Abs(amarillo[1]-176) > 1.5 {
		t.Errorf("con otra forma, se ve en %v", ven)
	}
}

// En la operación va como texto, y se dice lo que no vale.
func TestLaOperacionDePonerImagenes(t *testing.T) {
	rellenar := func(imagenes any) (*PDFDoc, error) {
		cuerpo, err := json.Marshal(imagenes)
		if err != nil {
			t.Fatal(err)
		}
		if s, ok := imagenes.(string); ok {
			cuerpo = []byte(s)
		}
		r, err := ApplyFormOperation(reabrir(t, formularioDe(t, botonDeImagen(``), `<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /Rect [100 300 300 320] >>`)),
			FormOperationInput{Fields: map[string]string{"op": "rellenar", "valores": `{}`, "imagenes": string(cuerpo)}})
		if err != nil {
			return nil, err
		}
		return reabrir(t, r.Data), nil
	}
	foto := enPNG(t, cuatroColores(40, 20))
	d, err := rellenar(map[string]string{"foto": base64.StdEncoding.EncodeToString(foto)})
	if err != nil {
		t.Fatal(err)
	}
	if !campoDe(t, d, "foto").Sitios[0].Imagen.Hay {
		t.Error("no la pone")
	}
	if !slices.Contains(FormFields, "imagenes") {
		t.Error("los que traen la operación de fuera no la dejan pasar")
	}
	for _, mal := range []any{
		`{"foto":"no es base64"}`, map[string][]byte{"nadie": foto}, map[string][]byte{"nombre": foto}, map[string][]byte{"foto": []byte("%PDF-1.7")}, `{}`,
	} {
		if _, err := rellenar(mal); err == nil {
			t.Errorf("%v tenía que fallar", mal)
		}
	}
	_, err = rellenar(map[string][]byte{"foto": append(foto, make([]byte, MaxOperationFileBytes)...)})
	if f := DescribeOperationError(err); f.Status != 413 || f.Code != "payload_too_large" {
		t.Errorf("demasiado grande: %+v", f)
	}
}

// Quien compruebe la firma no da por bueno el cambio del /MK: se pregunta antes.
func TestPonerUnaImagenEnUnDocumentoFirmado(t *testing.T) {
	base := cambiarCampos(t, reabrir(t, formularioParaFirmar(t)), CampoCambiado{Nombre: "Oculto", Borrar: true}).buf
	con, err := AnadirCamposPDF(reabrir(t, base), []CampoNuevo{{Tipo: CampoBoton, Imagen: true, Nombre: "foto", Rect: [4]float64{100, 100, 300, 200}}})
	if err != nil {
		t.Fatal(err)
	}
	firmado, err := firmarEnCampo(t, con, "Cliente", nil)
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, firmado)
	pide := loRellenado{imagenes: map[string][]byte{"foto": enPNG(t, cuatroColores(40, 20))}}
	if _, err := rellenarTodo(d, pide); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("err = %v", err)
	}
	d.PermitirInvalidarFirmas()
	out, err := rellenarTodo(d, pide)
	if err != nil {
		t.Fatal(err)
	}
	if !campoDe(t, reabrir(t, out), "foto").Sitios[0].Imagen.Hay {
		t.Error("con permiso, no la pone")
	}
}

// El guion no cabe en un PDF/A, ni la transparencia en un PDF/A-1.
func TestUnCampoDeImagenEnPDFA(t *testing.T) {
	boton := CampoNuevo{Tipo: CampoBoton, Nombre: "foto", Rect: [4]float64{10, 10, 60, 40}}
	for _, parte := range []string{"1", "2"} {
		con := boton
		con.Imagen = true
		salida, err := AnadirCamposPDF(pdfADePrueba(t, parte, "B", 3, false), []CampoNuevo{con})
		if got := releerPDFA(t, salida, err); got != "" {
			t.Errorf("con el guion, declara %q", got)
		}
	}
	poner := func(foto []byte) string {
		t.Helper()
		salida, err := AnadirCamposPDF(pdfADePrueba(t, "1", "B", 3, false), []CampoNuevo{boton})
		if err != nil {
			t.Fatal(err)
		}
		d := reabrir(t, salida)
		objetoDeCampo(t, d, "foto")["A"] = pdfDict{"S": pdfName("JavaScript"), "JS": pdfString(guionDeImagen)}
		salida, err = rellenarTodo(d, loRellenado{imagenes: map[string][]byte{"foto": foto}})
		return releerPDFA(t, salida, err)
	}
	if con, sin := poner(pngDePrueba(t, 20, 20, true)), poner(pngDePrueba(t, 20, 20, false)); con != "" || sin != "1b" {
		t.Errorf("con transparencia declara %q, y sin ella %q", con, sin)
	}
}

// El formato de un campo también es un guion; pero rellenar uno que ya lo tenía no lo cambia.
func TestUnCampoConGuionEnPDFA(t *testing.T) {
	fecha := []CampoNuevo{{Tipo: CampoTexto, Nombre: "nombre", Rect: [4]float64{10, 10, 60, 40}}}
	base, err := AnadirCamposPDF(pdfADePrueba(t, "2", "B", 3, false), fecha)
	if got := releerPDFA(t, base, err); got != "2b" {
		t.Fatalf("uno corriente: %q", got)
	}
	cambiado, err := CambiarCamposPDF(reabrir(t, base), []CampoCambiado{{Nombre: "nombre", Formato: &FormatoPuesto{Clase: "fecha", Patron: "dd/mm/yyyy"}}})
	if got := releerPDFA(t, cambiado, err); got != "" {
		t.Errorf("con formato declara %q", got)
	}
	for parte, quiero := range map[string]bool{"1": false, "2": true} {
		if got := campoConAccion(pdfDict{"Subtype": pdfName("Widget"), "A": pdfDict{"S": pdfName("GoTo")}}, parte); got != quiero {
			t.Errorf("ir a una página, en la parte %s: %v", parte, got)
		}
	}
	d := reabrir(t, base)
	e, err := nuevoAnexo(d)
	if err != nil {
		t.Fatal(err)
	}
	num := campoDe(t, d, "nombre").objeto
	con := pdfDict{"Subtype": pdfName("Widget"), "F": int64(4), "AA": pdfDict{}}
	if e.incumpleObjeto(num, objetoSalida{valor: con}, "2", 3) == "" {
		t.Error("no ve que el guion es nuevo")
	}
	if e.origenAnexo = reabrir(t, bytes.Replace(base, []byte("/FT /Tx"), []byte("/FT /Tx /AA << >>"), 1)); e.incumpleObjeto(num, objetoSalida{valor: con}, "2", 3) != "" {
		t.Error("el guion ya estaba")
	}
}
