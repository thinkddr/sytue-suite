// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// driveConOriginales contesta el contenido de esos ficheros y apunta lo pedido.
func driveConOriginales(t *testing.T, ficheros map[string][]byte) (drive *api.Drive, pedidos *[]string) {
	t.Helper()
	pedidos = &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/files/"), "/content")
		*pedidos = append(*pedidos, id)
		datos, hay := ficheros[id]
		if !hay {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(datos)
	}))
	t.Cleanup(srv.Close)
	return api.NewDrive(srv.URL, nil, nil), pedidos
}

func rotulosDelMenu(elems []fyne.CanvasObject) []string {
	var out []string
	for _, e := range elems {
		if i, ok := e.(*ui.ElementoMenu); ok {
			out = append(out, i.Texto)
		} else {
			out = append(out, textosDePantalla(e)...)
		}
	}
	return out
}

// TestElMenuDeAlbumesDiceQueNoCargo: un fallo se dice, se puede reintentar y no se guarda
// como «no hay ninguno»; y «Álbum nuevo» va el primero.
func TestElMenuDeAlbumesDiceQueNoCargo(t *testing.T) {
	a, _ := appViva(t, 2)
	var estados []albumesDelMenu
	bien := a.cli
	a.cli = api.NewPhotos("http://127.0.0.1:1", nil, nil) // nadie escucha
	a.conAlbumes(func(al albumesDelMenu) { estados = append(estados, al) })
	fyne.DoAndWait(func() {})
	if len(estados) != 2 || !estados[0].Cargando || !estados[1].Fallo || a.albumes != nil {
		t.Fatalf("al fallar pasa por %+v y se guarda %v", estados, a.albumes)
	}
	a.cli = bien
	l := Lote{Suyas: 1, AlNuevoAlbum: func() {}, AlAnyadirA: func(api.Album) {}}
	quiero := []string{a.v.Traduce("gallery.newAlbum"), a.v.Traduce("albums.loadFailed"), a.v.Traduce("action.retry")}
	if got := rotulosDelMenu(menuDeAlbumes(a.v, l, estados[1], func() {})); !slices.Equal(got, quiero) {
		t.Errorf("el menú de la barra dice %q", got)
	}
	if got := rotulosDelMenu(menuDeAlbumes(a.v, l, estados[0], nil)); !slices.Contains(got, a.v.Traduce("ui.loading")) {
		t.Errorf("mientras llegan dice %q", got)
	}
	estados = nil
	a.conAlbumes(func(al albumesDelMenu) { estados = append(estados, al) })
	fyne.DoAndWait(func() {})
	if len(estados) != 2 || estados[1].Fallo || a.albumes == nil {
		t.Errorf("la segunda vez no lo vuelve a pedir: %+v", estados)
	}
}

// TestLaFichaDiceElArchivo: el nombre entero con su tipo, los megapíxeles y, leídos del
// original una sola vez, los ajustes de la toma.
func TestLaFichaDiceElArchivo(t *testing.T) {
	for _, c := range []struct {
		ancho, alto int
		quiero      string
	}{{4032, 3024, "12"}, {3840, 2160, "8,3"}, {300, 300, ""}, {2000, 1500, "3"}} {
		if got := megapixeles("es", c.ancho, c.alto); got != c.quiero {
			t.Errorf("%d × %d son %q MP y quiero %q", c.ancho, c.alto, got, c.quiero)
		}
	}
	for tipo, quiero := range map[string]string{"image/jpeg": "JPEG", "image/svg+xml": "SVG", "image/x-canon-cr2": "CANON-CR2", "": ""} {
		if got := tipoDeFoto(tipo); got != quiero {
			t.Errorf("%q es %q y quiero %q", tipo, got, quiero)
		}
	}

	var casos []struct{ Cabecera, ES string }
	casosDe(t, "toma.json", &casos)
	conToma := casos[slices.IndexFunc(casos, func(c struct{ Cabecera, ES string }) bool { return c.ES != "" })]
	cabecera, err := base64.StdEncoding.DecodeString(conToma.Cabecera)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := appViva(t, 2)
	drive, pedidos := driveConOriginales(t, map[string][]byte{"o1": cabecera, "o2": []byte("sin exif")})
	a.Drive = drive
	for i := range a.g.fotos {
		a.g.fotos[i].ContentType, a.g.fotos[i].DriveFileID = "image/jpeg", []string{"o1", "o2"}[i]
	}
	a.abrirVisor(desdeGaleria, 0)
	if len(*pedidos) != 0 {
		t.Fatal("con la ficha cerrada no se lee nada")
	}
	a.vis.conFicha = true
	ver := func() []string {
		a.pintarVisor()
		fyne.DoAndWait(func() {})
		f, _ := a.vis.foto()
		return textosConDesplazamiento(FichaDelVisor(a.v, a.datosVisor(a.vis, f)))
	}
	ver()
	if got := ver(); !slices.Contains(got, conToma.ES) || !slices.Contains(got, a.g.fotos[0].Name+" · JPEG") {
		t.Errorf("la ficha dice %q", got)
	}
	a.siguiente()
	if got := ver(); slices.Contains(got, a.v.Traduce("viewer.infoShot")) {
		t.Errorf("sin EXIF no hay fila: %q", got)
	}
	a.anterior()
	ver()
	if !slices.Equal(*pedidos, []string{"o1", "o2"}) {
		t.Errorf("se han leído %v: lo leído, también el «no trae», se recuerda", *pedidos)
	}
}

// TestDescargarDiceDondeQueda: al acabar, la carpeta; el original, con su nombre y sin
// tocar; y sin Sytue Drive no se ofrece.
func TestDescargarDiceDondeQueda(t *testing.T) {
	a, s := appViva(t, 3)
	guardado := map[string]string{}
	a.Guardar = func(nombre string, datos []byte) (string, error) {
		guardado[nombre] = string(datos)
		return filepath.Join(string(filepath.Separator)+"casa", "Descargas", nombre), nil
	}
	a.abrirVisor(desdeGaleria, 0)
	f, _ := a.vis.foto()
	if a.datosVisor(a.vis, f).AlOriginal != nil {
		t.Error("sin Drive se ofrece el original")
	}
	a.Drive, _ = driveConOriginales(t, map[string][]byte{"o1": []byte("tal cual")})
	a.g.fotos[0].DriveFileID = "o1"
	f, _ = a.vis.foto()
	a.datosVisor(a.vis, f).AlOriginal()
	fyne.DoAndWait(func() {})
	carpeta := filepath.Join(string(filepath.Separator)+"casa", "Descargas")
	if quiero := a.v.T.T("gallery.savedTo", i18n.Vars{"count": 1, "path": carpeta}); a.vis.aviso != quiero || guardado[f.Name] != "tal cual" {
		t.Errorf("dice %q y guarda %q", a.vis.aviso, guardado)
	}
	a.g.fotos[0].DriveFileID = "no-esta"
	f, _ = a.vis.foto()
	a.descargarOriginal(f)
	fyne.DoAndWait(func() {})
	if !slices.Contains([]string{a.v.Traduce("error.connection")}, a.vis.aviso) {
		t.Errorf("si falla dice %q", a.vis.aviso)
	}
	a.cerrarVisor()

	marcar(a, idsDe(s.fotos)[:2]...)
	a.descargarSeleccion()
	fyne.DoAndWait(func() {})
	if quiero := a.v.T.T("gallery.savedTo", i18n.Vars{"count": 2, "path": carpeta}); ultimoAviso(a).Titulo != quiero || a.g.aviso != "" {
		t.Errorf("la selección dice %q y se queda %q", ultimoAviso(a).Titulo, a.g.aviso)
	}
	casa, err := os.UserHomeDir()
	if err != nil {
		t.Skip("sin carpeta personal")
	}
	if got := carpetaDe(filepath.Join(casa, "Downloads", "a.jpg")); got != filepath.Join("~", "Downloads") {
		t.Errorf("la carpeta de la persona se escribe %q", got)
	}
}

// TestElOriginalQueNoCargaLoDice: a tamaño real, la que falla lo dice y se reintenta; la
// cifrada que pasa del tope, sin reintento.
func TestElOriginalQueNoCargaLoDice(t *testing.T) {
	a, _ := appViva(t, 2)
	bien := a.cli
	a.abrirVisor(desdeGaleria, 0)
	a.cli = api.NewPhotos("http://127.0.0.1:1", nil, nil)
	a.alternarTamanyoReal()
	fyne.DoAndWait(func() {})
	f, _ := a.vis.foto()
	d := a.datosVisor(a.vis, f)
	if d.FalloOriginal != "viewer.originalFailed" || d.AlReintentarOriginal == nil {
		t.Fatalf("dice %q", d.FalloOriginal)
	}
	if !seLee(PantallaVisor(a.v, d), a.v.Traduce("viewer.originalFailed")) {
		t.Error("no está escrito sobre la foto")
	}
	a.cli = bien
	d.AlReintentarOriginal()
	fyne.DoAndWait(func() {})
	if a.vis.falloOriginal != "" || a.vis.original == nil {
		t.Errorf("tras reintentar queda %q", a.vis.falloOriginal)
	}
	a.cerrarVisor()

	c := cifradaDePrueba("grande", time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC), false)
	c.Fichero.SizeBytes = render.MaxOriginal + 1
	_, a.cif.galeria = galeriaDePrueba(t, a)
	a.cif.indice.Fotos = []galeriacifrada.Foto{c}
	a.abrirVisor(desdeGaleria, 0)
	a.alternarTamanyoReal()
	fyne.DoAndWait(func() {})
	f, _ = a.vis.foto()
	if d := a.datosVisor(a.vis, f); d.FalloOriginal != "viewer.originalTooBig" || d.AlReintentarOriginal != nil {
		t.Errorf("la cifrada enorme dice %q", d.FalloOriginal)
	}
}

// TestLaDescripcionAMano: se escribe desde cero, Escape cierra solo la edición, pasar de
// foto no la pierde, Ctrl+Intro guarda y un fallo la deja en su sitio.
func TestLaDescripcionAMano(t *testing.T) {
	a, s := appViva(t, 3)
	for i := range a.g.fotos {
		a.g.fotos[i].Description, s.fotos[i].Description = "", ""
	}
	a.abrirVisor(desdeGaleria, 0)
	a.vis.conFicha = true
	a.pintarVisor()
	f, _ := a.vis.foto()
	if !seLeeEnBoton(FichaDelVisor(a.v, a.datosVisor(a.vis, f)), a.v.Traduce("viewer.writeDescription")) {
		t.Fatal("sin descripción no se ofrece escribirla")
	}
	a.editarDescripcion()
	campo := a.vis.campoDesc
	if campo.AccessibilityLabel() != a.v.Traduce("viewer.infoDescriptionTitle") {
		t.Errorf("el campo se llama %q", campo.AccessibilityLabel())
	}
	campo.PonerTexto("Una cala")
	if !campo.Editor.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape}) || a.vis == nil || a.vis.editandoDesc {
		t.Fatal("Escape cierra la edición, y nada más")
	}
	a.siguiente()
	if a.vis.editandoDesc {
		t.Error("la otra foto no se estaba editando")
	}
	a.anterior()
	if !a.vis.editandoDesc || campo.Texto() != "Una cala" {
		t.Fatalf("al volver, editando=%v con %q", a.vis.editandoDesc, campo.Texto())
	}
	intro := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl}
	s.niega["PUT "+f.ID] = true
	if !campo.Editor.Atajo(intro) {
		t.Fatal("Ctrl+Intro no guarda")
	}
	fyne.DoAndWait(func() {})
	if a.vis.aviso != a.v.Traduce("viewer.descriptionSaveFailed") || !a.vis.editandoDesc || campo.Texto() != "Una cala" {
		t.Fatalf("si falla: %q, editando=%v, %q", a.vis.aviso, a.vis.editandoDesc, campo.Texto())
	}
	delete(s.niega, "PUT "+f.ID)
	campo.Editor.Atajo(intro)
	fyne.DoAndWait(func() {})
	if a.vis.editandoDesc || a.g.fotos[0].Description != "Una cala" || len(a.vis.borradores) != 0 {
		t.Errorf("guardada: editando=%v %q %v", a.vis.editandoDesc, a.g.fotos[0].Description, a.vis.borradores)
	}
	a.editarDescripcion()
	campo.PonerTexto("Otra cosa")
	a.cancelarDescripcion()
	a.siguiente()
	a.anterior()
	if a.vis.editandoDesc {
		t.Error("«Cancelar» no olvida lo escrito")
	}
}

func seLeeEnBoton(o fyne.CanvasObject, rotulo string) bool {
	return buscarObjeto(o, func(o fyne.CanvasObject) bool {
		b, ok := o.(*ui.Boton)
		return ok && b.Texto == rotulo
	}) != nil
}

// TestVerEnLaGaleria: desde un álbum, `G` lleva a la galería, en el día de la foto, y pide
// páginas hasta dar con ella; en la galería sin búsqueda no se ofrece.
func TestVerEnLaGaleria(t *testing.T) {
	a, s := appViva(t, 9)
	s.porPagina = 2
	ids := idsDe(s.fotos)
	a.abrirVisor(desdeGaleria, 0)
	f, _ := a.vis.foto()
	if a.datosVisor(a.vis, f).AlVerEnGaleria != nil {
		t.Error("en la galería se ofrece ir a la galería")
	}
	abrirAlbum(t, a, s, "m1", ids[7])
	a.abrirVisor(desdeAlbum, 0)
	f, _ = a.vis.foto()
	s.pedido = nil
	a.runaVisor('g')
	fyne.DoAndWait(func() {})
	if a.vis != nil || a.ruta != RutaFotos || a.g.desde != f.TakenAt.UTC().Format("2006-01-02") {
		t.Fatalf("ruta %v desde %q", a.ruta, a.g.desde)
	}
	if posicion(a.g.fotos, ids[7]) < 0 || a.g.buscada != "" {
		t.Errorf("con %d cargadas no ha llegado a ella", len(a.g.fotos))
	}
	if !strings.Contains(strings.Join(s.vistas(), "\n"), "desde=") {
		t.Errorf("no ha pedido el día: %q", s.vistas())
	}
	// Una que no aparece: cinco páginas más, y se queda ahí.
	a.irCon(RutaFotos, estadoGaleria{buscada: "no-esta", masPaginas: 1})
	fyne.DoAndWait(func() {})
	if a.g.buscada != "" || len(a.g.fotos) != 4 {
		t.Errorf("buscando una que no está ha cargado %d", len(a.g.fotos))
	}
}

// TestUnRecuerdoSePasaYSeGuarda: el visor pasa por las de ese año aunque no estén en la
// línea; lo tirado sale del recuerdo y «Deshacer» lo devuelve ahí, no a la línea.
func TestUnRecuerdoSePasaYSeGuarda(t *testing.T) {
	a, s := appViva(t, 4)
	viejas := fotosDelServicio(3)
	for i := range viejas {
		viejas[i].ID = "vieja" + viejas[i].ID
		viejas[i].Favorite = false
	}
	s.fotos = append(s.fotos, viejas...)
	a.rec.lista = []api.Memory{{Year: 2019, Items: slices.Clone(viejas)}, {Year: 2020, Items: viejas[:1]}}
	a.pasarRecuerdo(2020)
	if a.vis != nil {
		t.Fatal("de una sola foto no hay presentación")
	}
	a.pasarRecuerdo(2019)
	if a.vis == nil || !a.vis.pase || !slices.Equal(idsDe(a.vis.lista()), idsDe(viejas)) {
		t.Fatal("la presentación no pasa por las de ese año")
	}
	a.alternarPase()
	a.teclaVisor(&fyne.KeyEvent{Name: fyne.KeyDelete})
	fyne.DoAndWait(func() {})
	if a.vis == nil || len(a.fotosDelRecuerdo(2019)) != 2 {
		t.Fatalf("quedan %v", idsDe(a.fotosDelRecuerdo(2019)))
	}
	antes := len(a.g.fotos)
	deshacerUltimo(t, a)
	if !slices.Equal(idsDe(a.fotosDelRecuerdo(2019)), idsDe(viejas)) || len(a.g.fotos) != antes {
		t.Errorf("deshacer deja %v y %d en la línea", idsDe(a.fotosDelRecuerdo(2019)), len(a.g.fotos))
	}
	a.runaVisor('f')
	fyne.DoAndWait(func() {})
	if !slices.ContainsFunc(a.fotosDelRecuerdo(2019), func(f api.Photo) bool { return f.Favorite }) {
		t.Error("el corazón no llega al recuerdo")
	}
	a.cerrarVisor()
	a.guardarRecuerdo(2019)
	fyne.DoAndWait(func() {})
	if av := ultimoAviso(a); av.RotuloAccion != a.v.Traduce("gallery.viewAlbum") {
		t.Errorf("al guardarlo como álbum dice %q (%q)", av.Titulo, a.g.error)
	}
}
