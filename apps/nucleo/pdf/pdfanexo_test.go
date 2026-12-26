// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// firmadoConFormulario es el impreso de pdfConFormulario firmado ANEXANDO, para
// que el formulario siga ahí: lo que llega cuando una parte firma y la otra
// todavía tiene que rellenar.
func firmadoConFormulario(t *testing.T) []byte {
	t.Helper()
	certPEM, clavePEM := identidadDePrueba(t)
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatal(err)
	}
	firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatalf("firmar: %v", err)
	}
	return firmado
}

// conservaLaFirma comprueba lo que de verdad importa: la revisión firmada sigue
// byte a byte al principio del fichero nuevo, y la firma sigue siendo íntegra.
func conservaLaFirma(t *testing.T, que string, firmado, salida []byte) {
	t.Helper()
	if !bytes.HasPrefix(salida, firmado) {
		t.Fatalf("%s: se reescribió el documento firmado; tenía que anexarse", que)
	}
	if err := validarFirma(salida); err != nil {
		t.Errorf("%s: la firma dejó de validar: %v", que, err)
	}
}

// Anotar un PDF firmado lo reescribía entero y la firma dejaba de validar sin
// que nada lo dijera (284 de 472 salidas con firma la perdían, medido con
// scripts/certipdf-compat). Ahora se anexa.
func TestAnotarUnPDFFirmadoConservaLaFirma(t *testing.T) {
	firmado := firmadoConFormulario(t)
	d, err := LeerPDF(firmado)
	if err != nil {
		t.Fatal(err)
	}
	salida, err := AnadirAnotacionesPDF(d, []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "visto"}})
	if err != nil {
		t.Fatalf("anotar: %v", err)
	}
	conservaLaFirma(t, "anotar", firmado, salida)
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(d2.AnotacionesDelDocumento()); n != len(d.AnotacionesDelDocumento())+1 {
		t.Errorf("anotaciones = %d, quería una más que antes", n)
	}
}

func TestRellenarUnPDFFirmadoConservaLaFirma(t *testing.T) {
	firmado := firmadoConFormulario(t)
	d, err := LeerPDF(firmado)
	if err != nil {
		t.Fatal(err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Luis Gil", "acepto": "sí"})
	if err != nil {
		t.Fatalf("rellenar: %v", err)
	}
	conservaLaFirma(t, "rellenar", firmado, salida)
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range d2.CamposDelFormulario() {
		if c.Nombre == "nombre" && c.Valor != "Luis Gil" {
			t.Errorf("nombre = %q, quería «Luis Gil»", c.Valor)
		}
		if c.Nombre == "acepto" && c.Valor != "Marcado" {
			t.Errorf("acepto = %q, quería «Marcado»", c.Valor)
		}
	}
}

// Una certificación con /P 1 no admite ningún cambio. Ni se anexa ni se
// reescribe a escondidas: se dice, y solo con permiso explícito se reescribe.
func TestCertificacionSinCambiosPidePermiso(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	nota := []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "x"}}
	if _, err := AnadirAnotacionesPDF(d, nota); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("err = %v, quería ErrInvalidaFirmas", err)
	}
	d.PermitirInvalidarFirmas()
	if _, err := AnadirAnotacionesPDF(d, nota); err != nil {
		t.Fatalf("con permiso tenía que reescribirse: %v", err)
	}
}

// Sin firmas no cambia nada: se sigue reescribiendo, que es lo que quita el
// historial (pdfwrite.go, claveQueNoViaja).
func TestSinFirmasSeSigueReescribiendo(t *testing.T) {
	original := pdfConFormulario(t)
	d, err := LeerPDF(original)
	if err != nil {
		t.Fatal(err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"nombre": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.HasPrefix(salida, original) {
		t.Error("un documento sin firmas no tiene por qué anexarse")
	}
}

// Firmar REESCRIBIENDO (cuando no se puede anexar) borra las firmas que haya:
// sin permiso explícito se niega, igual que anotar o rellenar.
func TestReescribirParaFirmarUnFirmadoPidePermiso(t *testing.T) {
	d, err := LeerPDF(firmadoConFormulario(t))
	if err != nil {
		t.Fatal(err)
	}
	certPEM, clavePEM := identidadDePrueba(t)
	opts := OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Luis"}
	if _, err := FirmarConCertificadoPDF(d, opts); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("err = %v, quería ErrInvalidaFirmas", err)
	}
	d.PermitirInvalidarFirmas()
	if _, err := FirmarConCertificadoPDF(d, opts); err != nil {
		t.Fatalf("con permiso tenía que firmarse: %v", err)
	}
}

// roto apunta el último startxref a otro sitio, como un fichero retocado a mano
// o cortado y recompuesto: hay que reconstruir la tabla al abrirlo.
func roto(t *testing.T, datos []byte) *PDFDoc {
	t.Helper()
	i := bytes.LastIndex(datos, []byte("startxref"))
	if i < 0 {
		t.Fatal("sin startxref")
	}
	d, err := LeerPDF(append(slices.Clip(datos[:i]), "startxref\n9\n%%EOF\n"...))
	if err != nil {
		t.Fatal(err)
	}
	if !d.EstabaDanado() {
		t.Fatal("el documento de prueba no salió roto")
	}
	return d
}

// Un fichero que hubo que reparar al abrirlo no tiene una tabla a la que
// encadenar lo anexado. Antes, cambiar el título, crear campos, poner índice,
// adjuntar o responder se negaban; Foxit y Acrobat lo guardan entero, reparado.
// Aquí se reescribe y se anexa a esa copia.
func TestAnexarAUnFicheroReparado(t *testing.T) {
	t.Parallel()
	// El autor va en un objeto aparte: en la copia reescrita, ese número sería
	// otro objeto, o ninguno.
	base := pdfConContenido(t, "BT /F1 12 Tf 10 50 Td (texto de antes) Tj ET",
		"/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> /Annots [5 0 R]",
		"<< /Type /Annot /Subtype /Text /Rect [10 10 30 30] /Contents (nota) >>",
		"<< /Author 7 0 R /CreationDate (D:20200101000000Z) >>", "(Ana)")
	base = bytes.Replace(base, []byte("/Root 1 0 R >>"), []byte("/Root 1 0 R /Info 6 0 R >>"), 1)
	casos := map[string]func(*PDFDoc) ([]byte, error){
		"metadatos": func(d *PDFDoc) ([]byte, error) {
			salida, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Nuevo")})
			return salida, err
		},
		"campos": func(d *PDFDoc) ([]byte, error) {
			return AnadirCamposPDF(d, []CampoNuevo{{Tipo: CampoTexto, Nombre: "c", Pagina: 0, Rect: [4]float64{10, 60, 90, 80}}})
		},
		"indice": func(d *PDFDoc) ([]byte, error) {
			return EscribirIndicePDF(d, []Marcador{{Titulo: "Inicio", Pagina: 0}})
		},
		"rotulos": func(d *PDFDoc) ([]byte, error) {
			return EscribirRotulosPDF(d, []TramoDeRotulos{{Desde: 1, Estilo: "r", Primero: 1}})
		},
		"adjuntar": func(d *PDFDoc) ([]byte, error) {
			return AdjuntarFicheroPDF(d, "a.txt", []byte("hola"), "")
		},
		"adjuntar en página": func(d *PDFDoc) ([]byte, error) {
			return AdjuntarFicheroEnPaginaPDF(d, "a.txt", []byte("hola"), "", AdjuntoEnPagina{Pagina: 0, X: 50, Y: 50})
		},
		"responder": func(d *PDFDoc) ([]byte, error) {
			return ResponderAAnotacionPDF(d, 0, "de acuerdo", "Luis")
		},
	}
	for nombre, hacer := range casos {
		salida, err := hacer(roto(t, base))
		if err != nil {
			t.Errorf("%s: %v", nombre, err)
			continue
		}
		d, err := LeerPDF(salida)
		if err != nil {
			t.Errorf("%s: no abre: %v", nombre, err)
			continue
		}
		if d.EstabaDanado() {
			t.Errorf("%s: lo guardado sigue roto", nombre)
		}
		if texto, _ := d.TextoPlano(0); !strings.Contains(texto, "texto de antes") {
			t.Errorf("%s: se perdió el texto: %q", nombre, texto)
		}
		var hecho bool
		switch nombre {
		case "metadatos":
			h := d.Huella()
			hecho = h.Titulo == "Nuevo" && h.Autor == "Ana"
		case "campos":
			hecho = len(d.CamposDelFormulario()) == 1
		case "indice":
			hecho = len(d.IndiceDelDocumento()) == 1
		case "rotulos":
			hecho = rotulosEscritos(d) == "0:r1"
		case "adjuntar", "adjuntar en página":
			hecho = len(d.AdjuntosDelDocumento()) == 1
		case "responder":
			hecho = len(d.AnotacionesDelDocumento()) == 2
		}
		if !hecho {
			t.Errorf("%s: el cambio no está en lo guardado", nombre)
		}
	}
}

// Con una firma no hay copia posible: reescribirlo la invalidaría.
func TestAnexarAUnFicheroReparadoYFirmado(t *testing.T) {
	t.Parallel()
	_, _, err := EditarMetadatosPDF(roto(t, firmadoConFormulario(t)), Metadatos{Titulo: new("Nuevo")})
	if !errors.Is(err, ErrNoIncremental) {
		t.Errorf("con una firma, sobre un fichero reparado dio %v; quería ErrNoIncremental", err)
	}
}

// Tras una certificación /P 3 se puede comentar, pero no con lo que tapa la
// página: texto libre, sellos ni censura (comentarioAdmitido). Con ellos,
// quien comenta cambia lo que se lee sin que la certificación lo acuse: es el
// «Evil Annotation Attack», y bad-cert-p3-stamp.pdf, de las pruebas de firma
// de LibreOffice, es justo eso. CertiPDF lo pregunta antes de escribirlo, y el
// verificador lo acusa si lo escribió otro.
//
// VISTO EN ROJO: con comentarioAdmitido igual a esAnotacionLibre, el sello, el
// texto libre y la censura nuevos y la nota hecha sello salen válidos, y anotar
// con texto libre o un sello se anexa sin preguntar.
func TestCertificacionP3NoAdmiteLoQueTapaLaPagina(t *testing.T) {
	e := nuevoEscenario(t)
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	caja := [4]float64{20, 20, 120, 60}
	// Con una nota puesta antes de certificar, para probar también a editarla.
	base, err := AnadirAnotacionesPDF(docDePrueba(t, "contrato"), []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: caja, Texto: "previa"}})
	if err != nil {
		t.Fatal(err)
	}
	cert := firmarPara(t, reabrir(t, base), id, e.sello(t, time.Now()), func(o *OpcionesFirma) { o.Bloquear, o.permisos = true, 3 })
	if d := reabrir(t, cert); d.permisoDocMDP(d.camposDeFirma()[0]) != 3 {
		t.Fatal("el documento de prueba no quedó certificado con /P 3")
	}
	// Válida, y con los comentarios a la vista: quien lee tiene que saber que lo
	// que ve ya no es solo lo certificado.
	valida := func(pdf []byte) (bool, FirmaVerificada) {
		f := unaFirma(t, verificar(t, pdf, e.opciones(time.Now())))
		return f.Veredicto == VeredictoValida && !slices.Contains(f.Motivos, MotivoCertificacion) &&
			slices.Equal(f.Cambios.Comentarios, []int{1}), f
	}
	if f := unaFirma(t, verificar(t, cert, e.opciones(time.Now()))); f.Veredicto != VeredictoValida || f.Cambios.Comentarios != nil {
		t.Fatalf("la certificación sola: %s %v %+v", f.Veredicto, f.Motivos, f.Cambios)
	}

	for _, tipo := range []TipoAnotacion{AnotNota, AnotResaltado, AnotRectangulo, AnotTinta} {
		salida, err := AnadirAnotacionesPDF(reabrir(t, cert), []Anotacion{{
			Pagina: 0, Tipo: tipo, Rect: caja, Texto: "visto",
			Cuadros: [][4]float64{caja}, Trazos: [][][2]float64{{{20, 20}, {120, 60}}},
		}})
		if err != nil {
			t.Fatalf("%s tras /P 3: %v", tipo, err)
		}
		if !bytes.HasPrefix(salida, cert) {
			t.Errorf("%s tras /P 3: se reescribió el documento; tenía que anexarse", tipo)
		}
		if ok, f := valida(salida); !ok {
			t.Errorf("%s tras /P 3: %s %v", tipo, f.Veredicto, f.Motivos)
		}
	}
	for _, tipo := range []TipoAnotacion{AnotTextoLibre, AnotSello} {
		d := reabrir(t, cert)
		anots := []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: caja}, {Pagina: 0, Tipo: tipo, Rect: caja, Texto: "1000 euros", Etiqueta: "PAGADO"}}
		if _, err := AnadirAnotacionesPDF(d, anots); !errors.Is(err, ErrInvalidaFirmas) || !strings.Contains(err.Error(), "sellos ni texto libre") {
			t.Errorf("%s tras /P 3: err = %v; quería ErrInvalidaFirmas", tipo, err)
		}
		d.PermitirInvalidarFirmas()
		if _, err := AnadirAnotacionesPDF(d, anots); err != nil {
			t.Errorf("%s con permiso tenía que reescribirse: %v", tipo, err)
		}
	}

	// Lo mismo escrito por otro programa: la nota anexada, y la de antes de
	// certificar, redefinidas como cada tipo.
	conNota, err := AnadirAnotacionesPDF(reabrir(t, cert), []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: caja}})
	if err != nil {
		t.Fatal(err)
	}
	refs := func(pdf []byte) []int {
		d := reabrir(t, pdf)
		pag, _ := d.resolver(pdfRef{Num: d.paginas[0].num}).(pdfDict)
		var nums []int
		for _, x := range arrayResuelto(d, pag["Annots"]) {
			if r, ok := x.(pdfRef); ok {
				if a, _ := d.resolver(r).(pdfDict); a["Subtype"] == pdfName("Text") {
					nums = append(nums, r.Num)
				}
			}
		}
		return nums
	}
	previa, ambas := refs(cert), refs(conNota)
	if len(previa) != 1 || len(ambas) != 2 {
		t.Fatalf("notas: %v antes y %v después; quería una y dos", previa, ambas)
	}
	nueva := ambas[1]
	if nueva == previa[0] {
		nueva = ambas[0]
	}
	// La página sin la nota de antes: quitar un comentario también es comentar.
	d := reabrir(t, conNota)
	pagina := pdfRef{Num: d.paginas[0].num}
	pag := copiaLlana(d.resolver(pagina).(pdfDict))
	pag["Annots"] = slices.DeleteFunc(arrayResuelto(d, pag["Annots"]), func(x pdfObj) bool { return x == pdfRef{Num: previa[0]} })
	sinLaPrevia := string(serializarSinCifrar(objetoSalida{valor: pag}))
	anot := func(resto string) string {
		return "<< /Type /Annot /Rect [20 20 120 60] /F 4 " + resto + " >>"
	}
	for _, c := range []struct {
		nombre string
		num    int
		cuerpo string
		vale   bool
	}{
		{"una nota nueva", nueva, anot("/Subtype /Text /Contents (otra)"), true},
		{"un cuadrado nuevo", nueva, anot("/Subtype /Square /C [1 0 0]"), true},
		{"un sello nuevo", nueva, anot("/Subtype /Stamp /Name /Approved"), false},
		{"texto libre nuevo", nueva, anot("/Subtype /FreeText /DA (/Helv 12 Tf 0 g) /Contents (1000 euros)"), false},
		{"una censura nueva", nueva, anot("/Subtype /Redact"), false},
		{"la nota de antes, editada", previa[0], anot("/Subtype /Text /Contents (otra)"), true},
		{"la nota de antes, hecha sello", previa[0], anot("/Subtype /Stamp /Name /Approved"), false},
		{"la nota de antes, hecha texto libre", previa[0], anot("/Subtype /FreeText /DA (/Helv 12 Tf 0 g)"), false},
		{"la nota de antes, quitada", pagina.Num, sinLaPrevia, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			// Con otro cambio la noticia es ese, y los comentarios no se cuentan.
			if ok, f := valida(anexarRevision(t, conNota, c.num, c.cuerpo)); ok != c.vale || !c.vale && f.Cambios.Comentarios != nil {
				t.Errorf("%s %v %+v", f.Veredicto, f.Motivos, f.Cambios)
			}
		})
	}
}

// Tras una certificación /P 2 o /P 3 se puede firmar, pero una firma visible en
// un campo nuevo puede tapar lo certificado («Sneaky Signature Attack», Rohlmann
// et al., IEEE S&P 2021): el verificador la juzga un cambio del documento, como
// pyHanko, y quien firma con CertiPDF lo sabe antes (ErrInvalidaFirmas). Sin
// recuadro se firma sin más; con permiso, se anexa y la certificación lo acusa.
//
// VISTO EN ROJO: sin firmaQueTapa, la certificación seguía válida con el recuadro
// nuevo encima; sin firmaAdmitida, se firmaba sin preguntar; y sin mirar /F, una
// firma oculta rompía la certificación sin pintar nada.
func TestFirmaConRecuadroNuevoTrasCertificar(t *testing.T) {
	e := nuevoEscenario(t)
	ana := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	beto := e.firmantes.emitir(t, "Beto", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	for _, p := range []int{2, 3} {
		t.Run("P"+string(rune('0'+p)), func(t *testing.T) {
			cert := firmarPara(t, docDePrueba(t, "contrato"), ana, nil, func(o *OpcionesFirma) { o.Bloquear, o.permisos = true, p })
			certificacion := func(pdf []byte) FirmaVerificada {
				t.Helper()
				fs := verificar(t, pdf, e.opciones(time.Now()))
				if len(fs) != 2 || fs[0].Certificacion != p {
					t.Fatalf("firmas: %+v", fs)
				}
				return fs[0]
			}
			admitida := func(f FirmaVerificada) bool {
				return f.Veredicto == VeredictoValida && f.Cambios.Alcance == AlcancePermitidos
			}

			invisible := firmarPara(t, reabrir(t, cert), beto, nil, func(o *OpcionesFirma) { o.Rect = [4]float64{} })
			if f := certificacion(invisible); !admitida(f) {
				t.Errorf("sin recuadro: %s %v %s", f.Veredicto, f.Motivos, f.Cambios.Alcance)
			}

			o := opcionesPEM(t, beto)
			o.Rect = [4]float64{80, 80, 300, 150}
			if _, err := FirmarIncrementalPDF(reabrir(t, cert), o); !errors.Is(err, ErrInvalidaFirmas) {
				t.Fatalf("con recuadro nuevo y sin permiso: err = %v", err)
			}
			d := reabrir(t, cert)
			d.PermitirInvalidarFirmas()
			visible := firmarPara(t, d, beto, nil)
			if !bytes.HasPrefix(visible, cert) {
				t.Error("con permiso, la firma no se anexó")
			}
			if f := certificacion(visible); f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoCertificacion) {
				t.Errorf("con recuadro nuevo: %s %v %s", f.Veredicto, f.Motivos, f.Cambios.Alcance)
			}

			// El mismo recuadro, oculto (/F 2), no tapa nada.
			dv, previos := reabrir(t, visible), map[pdfObj]bool{}
			for _, x := range arrayResuelto(reabrir(t, cert), reabrir(t, cert).paginas[0].dict["Annots"]) {
				previos[x] = true
			}
			var widget int
			for _, x := range arrayResuelto(dv, dv.paginas[0].dict["Annots"]) {
				if r, ok := x.(pdfRef); ok && !previos[x] {
					widget = r.Num
				}
			}
			w, _ := dv.resolver(pdfRef{Num: widget}).(pdfDict)
			if w == nil {
				t.Fatal("no se encuentra el widget de la segunda firma")
			}
			w = copiaLlana(w)
			w["F"] = int64(2)
			oculta := anexarRevision(t, visible, widget, string(serializarSinCifrar(objetoSalida{valor: w})))
			if f := certificacion(oculta); !admitida(f) {
				t.Errorf("con el recuadro oculto: %s %v %s", f.Veredicto, f.Motivos, f.Cambios.Alcance)
			}
		})
	}
}

// Dibujar una rúbrica sobre un PDF con firma digital la borraba sin avisar:
// la rúbrica se aplana, y aplanar reescribe el documento. Ahora se pregunta
// antes (409), como en cualquier cambio que no se puede anexar.
//
// VISTO EN ROJO: sin la guardia, FirmarDibujadoPDF devolvía el documento sin
// su campo de firma y sin error.
func TestFirmarDibujadoSobreUnFirmadoPidePermiso(t *testing.T) {
	d, err := LeerPDF(firmadoConFormulario(t))
	if err != nil {
		t.Fatal(err)
	}
	rubrica := Firma{Rect: [4]float64{100, 100, 300, 160}, Trazos: [][][2]float64{{{110, 120}, {150, 145}, {190, 110}}}}
	if _, err := FirmarDibujadoPDF(d, rubrica); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("err = %v, quería ErrInvalidaFirmas", err)
	}
	d.PermitirInvalidarFirmas()
	if _, err := FirmarDibujadoPDF(d, rubrica); err != nil {
		t.Fatalf("con permiso tenía que reescribirse: %v", err)
	}
}
