// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
)

// videoDePrueba empieza como un MP4 y lo demás no se comprime: así se busca dentro del PDF.
func videoDePrueba(semilla uint64) []byte {
	azar := rand.New(rand.NewPCG(semilla, 1)) //nolint:gosec // G404: es relleno de una prueba
	datos := []byte(cabezaMP4)
	for range 4 << 10 {
		datos = append(datos, byte(azar.Uint32()))
	}
	return datos
}

// lleva dice si algún flujo del documento, aunque nada lo enlace, es ese fichero.
func lleva(t *testing.T, pdf, datos []byte) bool {
	t.Helper()
	d := reabrir(t, pdf)
	for num := range d.xref {
		if st, ok := d.resolver(pdfRef{Num: num}).(*pdfStream); ok {
			if b, err := d.datosDeFlujo(st); err == nil && bytes.Equal(b, datos) {
				return true
			}
		}
	}
	return false
}

func ponerMedio(t *testing.T, d *PDFDoc, n MedioNuevo) *PDFDoc {
	t.Helper()
	out, err := PonerMultimediaPDF(d, n)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

func TestPonerUnVideo(t *testing.T) {
	t.Parallel()
	d := paginasDePrueba(t, 2)
	video := videoDePrueba(1)
	n := ponerMedio(t, d, MedioNuevo{Pagina: 1, Rect: [4]float64{20, 20, 120, 80}, Nombre: "Visita año", Datos: video})
	if !bytes.HasPrefix(n.buf, d.buf) {
		t.Error("no va anexado")
	}
	quiero := []Multimedia{{
		ID: "1.0", Pagina: 1, Rect: [4]float64{20, 20, 120, 80}, Clase: MedioVideo, Tipo: "video/mp4",
		Nombre: "Visita año.mp4", TamanoBytes: len(video), Reproducible: true,
	}}
	if hay := n.MultimediaDelDocumento(); len(hay) != 1 || hay[0] != quiero[0] {
		t.Fatalf("%+v", hay)
	}
	datos, nombre, err := n.ExtraerMultimedia("1.0")
	if err != nil || nombre != "Visita año.mp4" || !bytes.Equal(datos, video) {
		t.Fatal(nombre, len(datos), err)
	}
	// Lo que pide la norma, y PDF/UA, para que otro lector lo ponga al pulsarlo; y solo
	// al pulsarlo.
	ref, _ := arrayResuelto(n, n.paginas[1].dict["Annots"])[0].(pdfRef)
	ad, _ := n.resolver(ref).(pdfDict)
	accion, _ := ad["A"].(pdfDict)
	rendicion, _ := accion["R"].(pdfDict)
	clip, _ := rendicion["C"].(pdfDict)
	if ad["Subtype"] != pdfName("Screen") || ad["AA"] != nil || accion["S"] != pdfName("Rendition") || accion["OP"] != int64(0) ||
		accion["AN"] != ref || rendicion["S"] != pdfName("MR") || clip["S"] != pdfName("MCD") || string(clip["CT"].(pdfString)) != "video/mp4" ||
		n.alternativo(clip["Alt"]) != "Visita año.mp4" || ad["P"] != (pdfRef{Num: n.paginas[1].num}) {
		t.Errorf("%v", ad)
	}
	if len(n.AnotacionesDelDocumento()) != 0 {
		t.Error("un vídeo no es un comentario")
	}
	if caja, hay := tintaEn(pintada(t, n, 1), nil); !hay {
		t.Error("no se ve nada", caja)
	}
	// Sigue siendo el mismo al reescribir el documento.
	out, err := AnadirAnotacionesPDF(n, []Anotacion{{Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "ojo"}})
	if err != nil {
		t.Fatal(err)
	}
	if hay := reabrir(t, out).MultimediaDelDocumento(); len(hay) != 1 || hay[0] != quiero[0] {
		t.Errorf("tras anotar: %+v", hay)
	}
}

func TestNoSePoneComoMultimediaLoQueNoLoEs(t *testing.T) {
	t.Parallel()
	d := paginasDePrueba(t, 1)
	bien := MedioNuevo{Rect: [4]float64{20, 20, 120, 80}, Nombre: "a.mp4", Datos: videoDePrueba(1)}
	for nombre, cambia := range map[string]func(*MedioNuevo){
		"un programa":    func(n *MedioNuevo) { n.Datos = []byte("MZ\x90\x00 no es un vídeo") },
		"Flash":          func(n *MedioNuevo) { n.Datos = []byte(cabezaSWF) },
		"vacío":          func(n *MedioNuevo) { n.Datos = nil },
		"sin nombre":     func(n *MedioNuevo) { n.Nombre = " " },
		"sin sitio":      func(n *MedioNuevo) { n.Rect = [4]float64{100, 100, 100, 180} },
		"en otra página": func(n *MedioNuevo) { n.Pagina = 1 },
		"enorme":         func(n *MedioNuevo) { n.Datos = append([]byte(cabezaMP4), make([]byte, MaxAttachmentBytes)...) },
	} {
		n := bien
		cambia(&n)
		if _, err := PonerMultimediaPDF(d, n); err == nil {
			t.Errorf("%s: se ha puesto", nombre)
		}
	}
}

// Al estirarlo, el nombre y la portada se dibujan otra vez y no se deforman.
func TestMoverEstirarYPonerPortada(t *testing.T) {
	t.Parallel()
	d := ponerMedio(t, paginasDePrueba(t, 1), MedioNuevo{Rect: [4]float64{10, 10, 110, 70}, Nombre: "a.mp3", Datos: []byte(cabezaMP3)})
	cambiar := func(rect *[4]float64, portada []byte) {
		t.Helper()
		out, err := CambiarMultimediaPDF(d, "0.0", rect, portada)
		if err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, out)
	}
	caja := func() [4]float64 {
		ad, _ := d.resolver(arrayResuelto(d, d.paginas[0].dict["Annots"])[0]).(pdfDict)
		ap, _ := d.resolver(ad["AP"]).(pdfDict)
		st, _ := d.resolver(ap["N"]).(*pdfStream)
		r, _ := d.rectDeAnotacion(pdfDict{"Rect": st.Dict["BBox"]})
		return r
	}
	lejos := [4]float64{20, 140, 180, 190}
	cambiar(&lejos, nil)
	if m := d.MultimediaDelDocumento(); len(m) != 1 || m[0].Rect != lejos || m[0].Nombre != "a.mp3" || caja() != [4]float64{0, 0, 160, 50} {
		t.Fatalf("%+v %v", m, caja())
	}
	rojo := [3]uint8{255, 0, 0}
	if _, hay := tintaEn(pintada(t, d, 0), &rojo); hay {
		t.Fatal("ya había rojo")
	}
	cambiar(nil, pngDeDos(t, 40, 40))
	antes, hay := tintaEn(pintada(t, d, 0), &rojo)
	if ancho, alto := antes[2]-antes[0], antes[3]-antes[1]; !hay || ancho < 1.9*alto || ancho > 2.1*alto {
		t.Fatalf("la portada: %v %v", antes, hay)
	}
	mas := [4]float64{10, 0, 200, 200}
	cambiar(&mas, nil)
	luego, _ := tintaEn(pintada(t, d, 0), &rojo)
	if ancho, alto := luego[2]-luego[0], luego[3]-luego[1]; ancho < 1.9*(antes[2]-antes[0]) || ancho < 1.9*alto || ancho > 2.1*alto {
		t.Errorf("al estirarlo: %v, y antes %v", luego, antes)
	}
	if _, err := CambiarMultimediaPDF(d, "0.0", nil, []byte("no es una imagen")); err == nil {
		t.Error("una portada que no es una imagen")
	}
	if _, err := CambiarMultimediaPDF(d, "0.0", nil, nil); err == nil {
		t.Error("nada que cambiar")
	}
	if _, err := CambiarMultimediaPDF(d, "0.0", &[4]float64{10, 10, 10, 60}, nil); err == nil {
		t.Error("un recuadro sin ancho")
	}
	if _, err := CambiarMultimediaPDF(d, "0.7", &mas, nil); err == nil {
		t.Error("uno que no está")
	}
}

// En una página girada, el nombre se lee derecho: la apariencia va girada como ella.
func TestElNombreDeUnVideoEnUnaPaginaGirada(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "q Q", "/Rotate 90"))
	d = ponerMedio(t, d, MedioNuevo{Rect: [4]float64{10, 10, 60, 90}, Nombre: "a.mp4", Datos: videoDePrueba(1)})
	ad, _ := d.resolver(arrayResuelto(d, d.paginas[0].dict["Annots"])[0]).(pdfDict)
	ap, _ := d.resolver(ad["AP"]).(pdfDict)
	st, _ := d.resolver(ap["N"]).(*pdfStream)
	if caja, _ := d.rectDeAnotacion(pdfDict{"Rect": st.Dict["BBox"]}); caja != [4]float64{0, 0, 80, 50} || st.Dict["Matrix"] == nil {
		t.Errorf("%v", st.Dict)
	}
}

// El de otro programa conserva su aspecto al moverlo, y lo que pone un enlace no se toca.
func TestMoverElDeOtroPrograma(t *testing.T) {
	t.Parallel()
	const rend = `/A << /S /Rendition /R << /S /MR /C << /S /MCD /D 4 0 R >> >> >>`
	d := docConRecuadros(t, `6 0 R << `+recuadro+`/Subtype /Link /Rect [1 1 9 9] `+rend+` >>`,
		`<< /Type /Filespec /F (v.mp4) /EF << /F 5 0 R >> >>`, flujoCrudo("", cabezaMP4),
		`<< `+recuadro+`/Subtype /Screen /MK << /R 0 >> /AP << /N 7 0 R >> `+rend+` >>`,
		flujoCrudo("/Type /XObject /Subtype /Form /BBox [0 0 1 1]", "0 0 1 1 re f"))
	if m := d.MultimediaDelDocumento(); len(m) != 2 || m[0].Fijo || !m[1].Fijo {
		t.Fatalf("%+v", m)
	}
	rect := [4]float64{20, 20, 40, 40}
	out, err := CambiarMultimediaPDF(d, "0.0", &rect, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := reabrir(t, out)
	ad, _ := n.resolver(pdfRef{Num: 6}).(pdfDict)
	if ap, _ := ad["AP"].(pdfDict); n.MultimediaDelDocumento()[0].Rect != rect || ap["N"] != (pdfRef{Num: 7}) {
		t.Errorf("%v", ad)
	}
	if _, err := CambiarMultimediaPDF(d, "0.1", &rect, nil); err == nil {
		t.Error("ha movido un enlace")
	}
	if _, err := QuitarMultimediaPDF(d, "0.1"); err == nil {
		t.Error("ha quitado un enlace")
	}
}

// Al quitarlo no queda dentro, aunque el catálogo también lo nombre; y si es de alguien más,
// sigue.
func TestQuitarUnVideo(t *testing.T) {
	t.Parallel()
	video, otro := videoDePrueba(1), videoDePrueba(2)
	d := ponerMedio(t, paginasDePrueba(t, 2), MedioNuevo{Rect: [4]float64{20, 20, 120, 80}, Nombre: "uno.mp4", Datos: video})
	d = ponerMedio(t, d, MedioNuevo{Rect: [4]float64{20, 100, 120, 160}, Nombre: "dos.mp4", Datos: otro})
	out, err := QuitarMultimediaPDF(d, "0.0")
	if err != nil {
		t.Fatal(err)
	}
	if m := reabrir(t, out).MultimediaDelDocumento(); len(m) != 1 || m[0].Nombre != "dos.mp4" || lleva(t, out, video) || !lleva(t, out, otro) {
		t.Errorf("%+v", m)
	}

	const rend = `<< /S /MR /C << /S /MCD /D 4 0 R >> >>`
	objs := []string{
		`<< /Type /Filespec /F (v.mp4) /EF << /F 5 0 R >> >>`, flujoCrudo("", string(video)),
		`<< ` + recuadro + `/Subtype /Screen /A << /S /Rendition /AN 6 0 R /R ` + rend + ` >> >>`,
		`<< /Type /Annot /Rect [1 1 9 9] /Subtype /Link /A << /S /Rendition /AN 6 0 R /R ` + rend + ` >> >>`,
	}
	conNombres := docConPaginaYAdjuntos(t, `/Names << /Renditions << /Names [(v) `+rend+`] >> >>`, `/Annots [6 0 R 7 0 R]`, objs...)
	if out, err = QuitarMultimediaPDF(conNombres, "0.0"); err != nil || lleva(t, out, video) || len(reabrir(t, out).MultimediaDelDocumento()) != 0 {
		t.Error("sigue dentro", err)
	}
	adjunto := docConPaginaYAdjuntos(t, `/Names << /EmbeddedFiles << /Names [(v) 4 0 R] >> >>`, `/Annots [6 0 R]`, objs...)
	if out, err = QuitarMultimediaPDF(adjunto, "0.0"); err != nil || !lleva(t, out, video) || len(reabrir(t, out).AdjuntosDelDocumento()) != 1 {
		t.Error("se ha llevado el adjunto", err)
	}
}

func TestUnVideoYPDFA(t *testing.T) {
	t.Parallel()
	d := pdfADePrueba(t, "3", "B", 3, false)
	if d.DeclaraPDFA() == "" {
		t.Fatal("la prueba necesita un PDF/A")
	}
	n := ponerMedio(t, d, MedioNuevo{Rect: [4]float64{10, 10, 60, 60}, Nombre: "a.mp4", Datos: videoDePrueba(1)})
	if parte := n.DeclaraPDFA(); parte != "" {
		t.Errorf("con un vídeo en la página sigue diciendo que es PDF/A-%s", parte)
	}
}

// Por la operación, que es por donde llegan el servicio, el navegador y el escritorio.
func TestOperacionesDeMultimedia(t *testing.T) {
	t.Parallel()
	hacer := func(d *PDFDoc, fichero []byte, campos ...string) (*PDFDoc, error) {
		in := EditOperationInput{Fields: map[string]string{}}
		for i := 0; i < len(campos); i += 2 {
			in.Fields[campos[i]] = campos[i+1]
		}
		if campo, _ := EditOperationFile(in.Fields["op"]); (campo == "") != (fichero == nil) {
			t.Fatal("el fichero de", in.Fields["op"], campo)
		}
		in.SetFile(fichero)
		out, err := ApplyEditOperation(d, in)
		if err != nil {
			return nil, err
		}
		return reabrir(t, out.Data), nil
	}
	d, err := hacer(paginasDePrueba(t, 2), videoDePrueba(1), "op", "poner-multimedia", "pagina", "2", "rect", "[20,20,120,80]", "nombre", "a.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if d, err = hacer(d, pngDeDos(t, 4, 4), "op", "cambiar-multimedia", "multimedia", "1.0", "rect", "[100,100,150,190]"); err != nil {
		t.Fatal(err)
	}
	if m := d.MultimediaDelDocumento(); len(m) != 1 || m[0].Rect != [4]float64{100, 100, 150, 190} {
		t.Fatalf("%+v", m)
	}
	if d, err = hacer(d, nil, "op", "quitar-multimedia", "multimedia", "1.0"); err != nil || len(d.MultimediaDelDocumento()) != 0 {
		t.Fatal(err)
	}
	var fallo *OperationFailure
	if _, err = hacer(d, []byte("hola"), "op", "poner-multimedia", "pagina", "1", "rect", "[1,1,9,9]", "nombre", "a.mp4"); !errors.As(err, &fallo) || fallo.Code != "pdf_media_unknown" {
		t.Error(err)
	}
	firmado := reabrir(t, firmadoConFormulario(t))
	for _, op := range []string{"poner-multimedia", "cambiar-multimedia", "quitar-multimedia"} {
		if _, err := ApplyEditOperation(firmado, EditOperationInput{Fields: map[string]string{"op": op}}); !errors.Is(err, ErrInvalidaFirmas) {
			t.Error(op, "en un firmado:", err)
		}
	}
}

// El nombre cabe siempre: se acorta, y en un recuadro mínimo queda solo el triángulo.
func TestElLetreroDeUnVideoNoSeSale(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		ancho, alto float64
		letras      bool
	}{{300, 100, true}, {60, 40, true}, {12, 12, false}, {5, 200, false}} {
		letras := nuevoLetrero()
		b := letreroDeMedio(letras, "Un vídeo con un nombre larguísimo que no cabe.mp4", c.ancho, c.alto)
		if strings.Contains(b, "BT") != c.letras {
			t.Errorf("%v: %s", c, b)
		}
	}
}
