// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// pdfConMultimedia lleva en su página un sonido, una animación en Flash y un vídeo que se
// quedó fuera.
func pdfConMultimedia() []byte {
	recuadro := func(x int, resto string) string {
		return fmt.Sprintf("<< /Type /Annot /Rect [%d 100 %d 200] %s >>", x, x+90, resto)
	}
	flash := "FWS\x06 una animación"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 400 300] >>",
		"<< /Type /Page /Parent 2 0 R /Annots [" +
			recuadro(10, "/Subtype /Sound /Contents (Himno) /Sound 4 0 R") +
			recuadro(110, "/Subtype /RichMedia /RichMediaContent << /Assets << /Names [(a.swf) << /Type /Filespec /F (a.swf) /EF << /F 5 0 R >> >>] >> >>") +
			recuadro(210, "/Subtype /Movie /Movie << /F (viaje.avi) >>") + "] >>",
		"<< /Type /Sound /R 8000 /Length 4 >>\nstream\nabcd\nendstream",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(flash), flash),
	}
	var b strings.Builder
	b.WriteString("%PDF-1.7\n")
	var tabla strings.Builder
	for i, o := range objs {
		fmt.Fprintf(&tabla, "%010d 00000 n \n", b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF",
		len(objs)+1, tabla.String(), len(objs)+1, b.Len())
	return []byte(b.String())
}

// Lo que hay en la página se ve y se pulsa, y según qué sea se ofrece abrirlo, guardarlo o
// nada. Hasta que se pide no sale nada del documento.
func TestMultimediaDeLaPagina(t *testing.T) {
	dir := t.TempDir()
	carpetaDescargas = func() (string, error) { return dir, nil }
	var abiertos []string
	abrirConElSistema = func(ruta string) error { abiertos = append(abiertos, filepath.Base(ruta)); return nil }
	defer func() { carpetaDescargas, abrirConElSistema = ficheros.Carpeta, ficheros.Abrir }()
	p, _, w := abrirDeVerdad(t, pdfConMultimedia())

	enDescargas := func() (out []string) {
		es, _ := os.ReadDir(dir)
		for _, e := range es {
			out = append(out, e.Name())
		}
		return out
	}
	// pulsar da la zona con ese nombre y devuelve los botones de lo que se pregunta.
	pulsar := func(nombre string) map[string]*ui.Boton {
		t.Helper()
		for _, o := range p.hojas[0].enlaces {
			if z, ok := o.(*enlaceHoja); ok && z.Nombre == nombre {
				fyne.DoAndWait(z.AlPulsar)
				botones := map[string]*ui.Boton{}
				todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
					if b, ok := o.(*ui.Boton); ok {
						botones[b.Texto] = b
					}
				})
				return botones
			}
		}
		t.Fatalf("no hay dónde pulsar %q", nombre)
		return nil
	}
	guardar, abrir, cerrar := p.t("pdf.attachments.save"), p.t("pdf.media.open"), p.t("pdf.close")

	var clases []ClaseMarca
	for _, m := range p.hojas[0].marcas {
		if m.Clase == MarcaReproducir || m.Clase == MarcaFichero {
			clases = append(clases, m.Clase)
		}
	}
	if !slices.Equal(clases, []ClaseMarca{MarcaReproducir, MarcaFichero, MarcaFichero}) {
		t.Errorf("se ven %v", clases)
	}

	fuera := pulsar("Qué es viaje.avi")
	if fuera[guardar] != nil || fuera[abrir] != nil {
		t.Error("de uno que no va dentro se ofrece sacarlo")
	}
	fyne.DoAndWait(fuera[cerrar].AlPulsar)

	flash := pulsar("Qué es a.swf")
	if flash[abrir] != nil {
		t.Error("una animación en Flash se ofrece abrir")
	}
	if len(enDescargas()) != 0 {
		t.Errorf("sin pedirlo han salido %v", enDescargas())
	}
	fyne.DoAndWait(flash[guardar].AlPulsar)
	hasta(t, func() bool { return p.Aviso != "" })
	if got := fmt.Sprint(enDescargas(), abiertos); got != "[a.swf] []" {
		t.Errorf("al guardar: %s", got)
	}

	fyne.DoAndWait(func() { p.Aviso = "" })
	fyne.DoAndWait(pulsar("Abrir Himno")[abrir].AlPulsar)
	hasta(t, func() bool { return p.Aviso != "" })
	if got := fmt.Sprint(enDescargas(), abiertos); got != "[a.swf audio.wav] [audio.wav]" {
		t.Errorf("al abrir: %s", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "audio.wav")); !strings.HasPrefix(string(b), "RIFF") || !strings.HasSuffix(string(b), "abcd") {
		t.Errorf("se guarda %q", b)
	}

	// Uno que ya no está se dice, y no se abre nada.
	fyne.DoAndWait(func() { p.sacarMultimedia(motor.Multimedia{ID: "9.9", Nombre: "nada.mp4"}, true) })
	hasta(t, func() bool { return p.Error != "" })
	if !strings.Contains(p.Error, "nada.mp4") || len(abiertos) != 1 {
		t.Errorf("dice %q y abre %v", p.Error, abiertos)
	}
}

// El icono de un sonido puede no medir nada: se agranda alrededor de su sitio, y uno que ya
// se puede pulsar queda como está.
func TestMultimediaSinTamano(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	p.Contenido = &Contenido{Multimedia: []motor.Multimedia{{Rect: [4]float64{50, 60, 50, 64}}, {Rect: [4]float64{0, 0, 90, 30}}, {Pagina: 1}}}
	ms := p.marcasDeMultimedia(Pagina{Numero: 1})
	if len(ms) != 2 || ms[0].Rect != (Rect{38, 50, 62, 74}) || ms[1].Rect != (Rect{0, 0, 90, 30}) {
		t.Errorf("salen %+v", ms)
	}
}

// El panel de adjuntos los cuenta y los lista, los lleva a su página y los guarda.
func TestMultimediaEnElPanel(t *testing.T) {
	dir := t.TempDir()
	carpetaDescargas = func() (string, error) { return dir, nil }
	defer func() { carpetaDescargas = ficheros.Carpeta }()
	p, _, _ := abrirDeVerdad(t, pdfConMultimedia())
	for _, x := range tiraDelPanel(p.Contenido) {
		if x.id == PanelAdjuntos && x.n != 3 {
			t.Errorf("la pestaña cuenta %d", x.n)
		}
	}
	idas := 0
	var ir, guardar []*Accion
	fyne.DoAndWait(func() {
		p.panel.Abrir(PanelAdjuntos)
		p.panel.AlIrA = func(n int) { idas += n }
		todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
			if a, ok := o.(*Accion); ok {
				switch a.Texto {
				case "Ir a la página 1":
					ir = append(ir, a)
				case "Guardar el fichero":
					guardar = append(guardar, a)
				}
			}
		})
	})
	if len(ir) != 3 || len(guardar) != 2 {
		t.Fatalf("%d llevan a la página y %d se guardan", len(ir), len(guardar))
	}
	fyne.DoAndWait(ir[2].AlPulsar)
	fyne.DoAndWait(guardar[0].AlPulsar)
	hasta(t, func() bool { return p.Aviso != "" })
	if _, err := os.Stat(filepath.Join(dir, "audio.wav")); err != nil || idas != 1 {
		t.Errorf("guardar: %v; ir: %d", err, idas)
	}
}
