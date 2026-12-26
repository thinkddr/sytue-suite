// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// driveDePrueba es una unidad de mentira en memoria, con sus versiones, para que las
// pruebas de esta tanda vayan contra el motor de verdad: lo que comprueban es el PDF que
// queda y no lo que se le pidió.
type driveDePrueba struct {
	api.DriveData
	mu       sync.Mutex
	ficheros []api.File
	// contenido son las versiones de cada uno, la primera la más vieja.
	contenido map[string][][]byte
	// alBajar, si está, se llama antes de dar uno.
	alBajar func(id string)
}

func (*driveDePrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "acme", Subject: "owner", Product: "drive"}
}

func (*driveDePrueba) Root(context.Context) (api.Folder, error) { return api.Folder{ID: "raiz"}, nil }

func (d *driveDePrueba) Children(_ context.Context, id, _ string) (api.Children, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if id == "raiz" {
		return api.Children{Folders: []api.Folder{{ID: "nominas", Name: "Nóminas"}, {ID: "pdf", Name: api.PDFCarpeta}}}, nil
	}
	return api.Children{Files: slices.DeleteFunc(slices.Clone(d.ficheros), func(f api.File) bool { return f.FolderID != id })}, nil
}

func (d *driveDePrueba) Download(_ context.Context, id string) (io.ReadCloser, error) {
	if d.alBajar != nil {
		d.alBajar(id)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	vs := d.contenido[id]
	if len(vs) == 0 {
		return nil, os.ErrNotExist
	}
	return io.NopCloser(bytes.NewReader(vs[len(vs)-1])), nil
}

func (d *driveDePrueba) Upload(_ context.Context, carpeta, nombre, _ string, r io.Reader, _ int64) (api.File, error) {
	datos, err := io.ReadAll(r)
	if err != nil {
		return api.File{}, err
	}
	return d.meterEn(carpeta, nombre, datos), nil
}

func (d *driveDePrueba) meter(nombre string, datos []byte) api.File {
	return d.meterEn("nominas", nombre, datos)
}

func (d *driveDePrueba) meterEn(carpeta, nombre string, datos []byte) api.File {
	d.mu.Lock()
	defer d.mu.Unlock()
	f := api.File{ID: fmt.Sprintf("opaco-%d", len(d.ficheros)+1), FolderID: carpeta, Name: nombre, ContentType: "application/pdf"}
	d.ficheros = append(d.ficheros, f)
	d.contenido[f.ID] = [][]byte{datos}
	return f
}

func (d *driveDePrueba) ReplaceFile(_ context.Context, f api.File, _ string, r io.Reader, _ int64) (api.File, error) {
	datos, err := io.ReadAll(r)
	if err != nil {
		return api.File{}, err
	}
	d.escribir(f.ID, datos)
	return f, nil
}

func (d *driveDePrueba) escribir(id string, datos []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.contenido[id] = append(d.contenido[id], datos)
}

func (d *driveDePrueba) Versions(_ context.Context, id, _ string) ([]api.DriveVersion, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []api.DriveVersion
	for i := len(d.contenido[id]); i > 0; i-- {
		out = append(out, api.DriveVersion{Version: i, IsCurrent: i == len(d.contenido[id])})
	}
	return out, "", nil
}

func (d *driveDePrueba) RestoreVersion(_ context.Context, id string, n int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.contenido[id] = append(d.contenido[id], d.contenido[id][n-1])
	return nil
}

// versiones son cuántas hay de ese.
func (d *driveDePrueba) versiones(id string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.contenido[id])
}

func (d *driveDePrueba) nombres() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, len(d.ficheros))
	for i, f := range d.ficheros {
		out[i] = f.Name
	}
	return out
}

// ultimo es el PDF del último fichero guardado, leído por el motor.
func (d *driveDePrueba) ultimo(t *testing.T) (string, *motor.PDFDoc) {
	t.Helper()
	d.mu.Lock()
	f := d.ficheros[len(d.ficheros)-1]
	datos := d.contenido[f.ID][len(d.contenido[f.ID])-1]
	d.mu.Unlock()
	doc, err := motor.LeerPDF(datos)
	if err != nil {
		t.Fatalf("%s no se deja leer: %v", f.Name, err)
	}
	return f.Name, doc
}

// memoriaDePrueba es `sesion.PorPersona` en memoria.
type memoriaDePrueba map[string]string

func (a memoriaDePrueba) Leer(clave string) string  { return a[clave] }
func (a memoriaDePrueba) Poner(clave, valor string) { a[clave] = valor }

// abrirDeVerdad abre ese PDF como «Nóminas/Contrato.pdf» contra el motor del dispositivo.
func abrirDeVerdad(t *testing.T, datos []byte, antes ...func(*Pantalla)) (*Pantalla, *driveDePrueba, fyne.Window) {
	t.Helper()
	d := &driveDePrueba{contenido: map[string][][]byte{}}
	d.meter("Contrato.pdf", datos)
	pdf, err := api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil).WithPrivateDrive(d)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := AbrirDocumento(t.Context(), pdf, "/Nóminas/Contrato.pdf")
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductorES(t))
	p.Idioma = "es"
	for _, f := range antes {
		f(p)
	}
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(func() { p.Callar(); p.dejarDocumento(); soltar(p, w) })
	w.Resize(fyne.NewSize(1280, 800))
	p.Abrir(doc)
	abierto(t, p)
	return p, d, w
}

// soltar cierra la ventana y deja a la pantalla sin documento, que es con lo que se tira lo que aún
// venía de camino. Si no, una página que tarda se pinta durante la prueba siguiente, que puede no
// tener ya el tema de la suite, y es esa la que cae.
func soltar(p *Pantalla, w fyne.Window) {
	p.doc = nil
	w.Close()
}

// abierto espera a que el documento esté leído y su primera página, dibujada.
func abierto(t *testing.T, p *Pantalla) {
	t.Helper()
	hasta(t, func() bool {
		return p.Contenido != nil && !p.Trabajando && len(p.hojas) > 0 && p.hojas[p.PaginaActual-1].estado == HojaDibujada
	})
}

// paginasDeTexto es un PDF con «Página N» y esa línea en cada una.
func paginasDeTexto(n int, linea string) []byte {
	w := pdfsimple.Nuevo()
	for i := range n {
		if i > 0 {
			w.NuevaPagina()
		}
		w.Texto(fmt.Sprintf("Hoja %d", i+1), "F1", 14)
		w.Texto(linea, "F1", 12)
	}
	return w.Bytes()
}

// hojasDe es el número que lleva escrito cada página, para ver cuáles han quedado.
func hojasDe(t *testing.T, doc *motor.PDFDoc) string {
	t.Helper()
	out := make([]string, 0, doc.NumPaginas())
	for i := range doc.NumPaginas() {
		texto, err := doc.TextoPlano(i)
		if err != nil {
			t.Fatal(err)
		}
		var hay []string
		for _, m := range regexp.MustCompile(`Hoja (\d+)`).FindAllStringSubmatch(texto, -1) {
			hay = append(hay, m[1])
		}
		out = append(out, strings.Join(hay, "+"))
	}
	return strings.Join(out, ",")
}

func firmado(t *testing.T) []byte {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("..", "..", "..", "nucleo", "pdf", "testdata", "pdf", "firma-valida-rsa.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// ---- 1. Los hallazgos sobre la hoja ----

func TestLoBuscadoSeMarcaYSePasaDeUnoAOtro(t *testing.T) {
	antes := esperaAlEscribir
	esperaAlEscribir = 0
	defer func() { esperaAlEscribir = antes }()
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(5, "El Cliente y el clientela"))
	p.panel.Abrir(PanelBuscar)
	b := p.panel.buscarP
	b.campo.PonerTexto("cliente")
	hasta(t, func() bool { return len(p.halla.lista) == 10 })
	clases := func(n int) (normales, actuales int) {
		for _, m := range p.hojas[n-1].marcas {
			switch m.Clase {
			case MarcaHallazgo:
				normales++
			case MarcaHallazgoActual:
				actuales++
			case MarcaAnotacion, MarcaCensura, MarcaCampo, MarcaReproducir, MarcaFichero:
			}
		}
		return normales, actuales
	}
	if n, a := clases(1); n != 1 || a != 1 {
		t.Errorf("en la primera hoja hay %d marcas y %d actuales", n, a)
	}
	// F3 dentro del campo, y con la hoja delante.
	b.campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF3})
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyF3})
	if p.halla.cual != 2 || p.PaginaActual != 2 {
		t.Errorf("tras dos F3 va por el %d en la página %d", p.halla.cual, p.PaginaActual)
	}
	if _, a := clases(1); a != 0 {
		t.Error("el que se dejó sigue marcado como el que se mira")
	}
	p.moverHallazgo(-1)
	p.moverHallazgo(-1)
	p.moverHallazgo(-1)
	if p.halla.cual != 9 {
		t.Errorf("del primero hacia atrás no da la vuelta: %d", p.halla.cual)
	}
	// Palabra entera y mayúsculas cambian lo que hay.
	p.halla.entera = true
	p.pedirHallazgos()
	hasta(t, func() bool { return !p.halla.buscando && len(p.halla.lista) == 5 })
	// Lo que el documento lleva fuera de la página no se pinta sobre la de al lado.
	pag := p.Contenido.Paginas[0]
	fuera := hallazgos{lista: []ZonaEncontrada{{Zonas: []Rect{{10, -40, 50, -20}, {10, -10, 50, 10}}}}}
	if m := fuera.marcas(pag, func(ZonaEncontrada) bool { return true }); len(m) != 1 || m[0].Rect != (Rect{10, pag.Caja[1], 50, 10}) {
		t.Errorf("de una zona fuera y otra a medias se pinta %+v", m)
	}
	p.panel.Abrir(PanelPaginas)
	if n, a := clases(1); n+a != 0 || p.halla.hay() {
		t.Error("al salir del buscador las marcas se quedan en la hoja")
	}
}

// Lo que conteste una búsqueda de antes no pisa a la nueva, ni pinta en otro documento.
func TestUnaBusquedaViejaNoPisaALaNueva(t *testing.T) {
	antes := esperaAlEscribir
	esperaAlEscribir = 0
	defer func() { esperaAlEscribir = antes }()
	llega, sigue := make(chan string, 4), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		switch r.URL.Path {
		case "/api/v1/pdf/content":
			_, _ = io.WriteString(w, `{"paginas":[{"numero":1,"ancho":100,"alto":140,"caja":[0,0,100,140]}],"total":1}`)
		case "/api/v1/pdf/edit":
			llega <- r.FormValue("busqueda")
			if strings.Contains(r.FormValue("busqueda"), "vieja") {
				<-r.Context().Done()
				return
			}
			<-sigue
			_, _ = io.WriteString(w, `{"coincidencias":[{"pagina":0,"texto":"nueva","zonas":[[1,1,9,9]]}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	listo := make(chan struct{}, 16)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(&Documento{
		pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{ID: "x", Name: "a.pdf"}, datos: []byte("%PDF-"),
	})
	esperarRed(t, listo) // el contenido
	esperarRed(t, listo) // el primer lote
	p.resaltar("vieja")
	<-llega
	p.resaltar("nueva")
	<-llega
	esperarRed(t, listo) // la vieja, cortada
	if !p.halla.buscando || p.halla.fallo {
		t.Error("la búsqueda cortada da por acabada la nueva")
	}
	close(sigue)
	hasta(t, func() bool { return !p.halla.buscando && len(p.halla.lista) == 1 })
	p.resaltar("vieja otra vez")
	<-llega
	p.dejarDocumento()
	esperarRed(t, listo)
	if p.halla.buscando || p.halla.fallo || p.halla.hay() || p.halla.reloj != nil {
		t.Error("al dejar el documento queda algo de lo buscado")
	}
}

// ---- 4. Deshacer ----

func TestDeshacerVuelveALaVersionDeAntesYNoPisaLoDeOtro(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	id := p.doc.ID()
	p.deshacer()
	if d.versiones(id) != 1 {
		t.Fatal("sin haber cambiado nada, deshacer escribe")
	}
	poner := func() {
		n, antes := d.versiones(id), p.Contenido
		p.comentar([]AnotacionNueva{{Tipo: "rectangulo", Rect: &Rect{10, 10, 60, 60}, Grosor: 1}})
		hasta(t, func() bool {
			return d.versiones(id) == n+1 && p.vuelta.previa > 0 && !p.Trabajando && p.Contenido != antes
		})
		abierto(t, p)
	}
	poner()
	if len(p.Contenido.Anotaciones) != 1 || !p.ofreceDeshacer() {
		t.Fatalf("hay %d anotaciones y ofrece deshacer: %v", len(p.Contenido.Anotaciones), p.ofreceDeshacer())
	}
	p.deshacer()
	hasta(t, func() bool { return d.versiones(id) == 3 && !p.Trabajando && len(p.Contenido.Anotaciones) == 0 })
	if p.Aviso != p.t("pdf.undo.done") {
		t.Errorf("dice %q", p.Aviso)
	}
	abierto(t, p)
	// Ya deshecho, otra vez no hace nada.
	p.deshacer()
	if d.versiones(id) != 3 {
		t.Error("deshacer dos veces ha vuelto a escribir")
	}
	// Y si alguien ha guardado después, no se le pisa.
	poner()
	d.escribir(id, paginasDeTexto(2, "lo de otra persona"))
	p.deshacer()
	hasta(t, func() bool { return p.Aviso == p.t("pdf.undo.changed") && !p.Trabajando })
	if d.versiones(id) != 5 {
		t.Errorf("hay %d versiones: se ha pisado lo de otra persona", d.versiones(id))
	}
}

// ---- 5. Seguir donde se dejó ----

// Lo que se recuerda de un documento de la unidad va por su identificador: ni su nombre ni
// su carpeta salen de ella. Y al volver a abrirlo se está donde se dejó.
func TestElSitioSeRecuerdaSinNombreNiCarpeta(t *testing.T) {
	a := memoriaDePrueba{}
	con := func(p *Pantalla) { p.Almacen = a }
	datos := paginasDeTexto(12, "texto")
	p, _, _ := abrirDeVerdad(t, datos, con)
	p.dejarDocumento()
	if a[claveSitios] != "" {
		t.Errorf("la página 1 a lo ancho se apunta: %s", a[claveSitios])
	}
	doc := p.doc
	p.irSinApuntar(7)
	p.Cargar()
	guardado := a[claveSitios]
	var lista []map[string]any
	if err := json.Unmarshal([]byte(guardado), &lista); err != nil || len(lista) != 1 {
		t.Fatalf("lo guardado es %q (%v)", guardado, err)
	}
	if lista[0]["documento"] != "opaco-1" || lista[0]["pagina"] != float64(7) || lista[0]["ajuste"] != "ancho" || len(lista[0]) != 4 {
		t.Errorf("se guarda %v", lista[0])
	}
	todo, _ := json.Marshal(a)
	for _, x := range []string{"Contrato", "Nóminas", "N\\u00f3minas", ".pdf", "/"} {
		if strings.Contains(string(todo), x) {
			t.Errorf("en lo guardado aparece %q: %s", x, todo)
		}
	}
	p.Abrir(doc)
	abierto(t, p)
	if p.PaginaActual != 7 || p.desplazar.Offset.Y < p.arriba(7)-margenIrA-1 {
		t.Errorf("al volver a abrirlo está en la %d, a %v", p.PaginaActual, p.desplazar.Offset.Y)
	}
}

// En Sytue Office son ficheros del disco de la persona, y se reconocen por su ruta.
func TestElSitioDeUnFicheroDelDiscoVaPorSuRuta(t *testing.T) {
	a := memoriaDePrueba{}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(4, "texto"), func(p *Pantalla) { p.Almacen, p.SitioPorRuta = a, true })
	p.irSinApuntar(3)
	p.dejarDocumento()
	if s := leerSitios(a[claveSitios]); len(s) != 1 || s[0].Documento != "/Nóminas/Contrato.pdf" || s[0].Pagina != 3 {
		t.Errorf("se guarda %q", a[claveSitios])
	}
}

// lienzoConAtajos apunta los que se enganchan: el de las pruebas no los tiene.
type lienzoConAtajos struct {
	fyne.Canvas
	atajos map[string]func(fyne.Shortcut)
}

func (l *lienzoConAtajos) AddShortcut(s fyne.Shortcut, f func(fyne.Shortcut)) {
	l.atajos[s.ShortcutName()] = f
}

// ---- 6. Volver a donde se estaba ----

func TestAltConLasFlechasVaPorDondeSeHaPasado(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(12, "texto"))
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	p.Atajos(c)
	alt := func(k fyne.KeyName) {
		s := &desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierAlt}
		c.atajos[s.ShortcutName()](s)
	}
	p.IrA(9)
	p.IrA(10) // la de al lado no es un salto
	p.IrA(3)
	alt(fyne.KeyLeft)
	if p.PaginaActual != 10 {
		t.Errorf("atrás lleva a la %d", p.PaginaActual)
	}
	alt(fyne.KeyLeft)
	if p.PaginaActual != 1 {
		t.Errorf("otra vez atrás lleva a la %d", p.PaginaActual)
	}
	alt(fyne.KeyRight)
	alt(fyne.KeyRight)
	alt(fyne.KeyRight)
	if p.PaginaActual != 3 {
		t.Errorf("adelante del todo lleva a la %d", p.PaginaActual)
	}
}

// ---- 11. El color del papel ----

func TestElPapelTineLaHojaYNoLoQueSale(t *testing.T) {
	a := memoriaDePrueba{}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"), func(p *Pantalla) { p.Almacen = a })
	h := p.hojas[0]
	ancho, alto := MedidaPapel(h.vista(), h.zoom)
	esquina := func() color.NRGBA {
		return color.NRGBAModel.Convert(h.generar(int(ancho), int(alto)).At(3, 3)).(color.NRGBA)
	}
	if c := esquina(); c != ColorPapel {
		t.Fatalf("de fábrica el papel es %v", c)
	}
	antes := slices.Clone(h.imagen.(*image.RGBA).Pix)
	p.ponerPapel(papelNoche)
	if c := esquina(); c != papelNoche.color() || a[claveModo] != "noche" {
		t.Errorf("de noche es %v y se guarda %q", c, a[claveModo])
	}
	p.ponerPapel(papelSepia)
	if c := esquina(); c != papelSepia.color() || a[claveModo] != "sepia" {
		t.Errorf("en sepia es %v y se guarda %q", c, a[claveModo])
	}
	if !bytes.Equal(antes, h.imagen.(*image.RGBA).Pix) {
		t.Error("teñir ha cambiado el dibujo de la página: saldría así en lo que se copia")
	}
	p.ponerPapel(papelBlanco)
	if c := esquina(); c != ColorPapel || a[claveModo] != "" {
		t.Errorf("de vuelta en blanco es %v y se guarda %q", c, a[claveModo])
	}
	// Los colores siguen siendo los suyos: un rojo de noche es rojo.
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.NRGBA{R: 200, G: 20, B: 20, A: 255})
	pintarPapel(img, papelNoche)
	if c := img.RGBAAt(0, 0); c.R <= c.G || c.R <= c.B {
		t.Errorf("un rojo de noche es %v", c)
	}
}

// ---- 18. El giro de la vista ----

func TestGirarLaVistaNoTocaElDocumentoYSeEndereza(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	recta := p.hojas[0].MinSize()
	p.girarVista()
	h := p.hojas[0]
	if m := h.MinSize(); m.Width <= m.Height || h.giro != 90 {
		t.Errorf("girada mide %v (derecha, %v)", m, recta)
	}
	if h.dibujoGirado().Bounds().Dx() <= h.dibujoGirado().Bounds().Dy() {
		t.Error("el dibujo no ha girado con la hoja")
	}
	if d.versiones(p.doc.ID()) != 1 || len(d.nombres()) != 1 {
		t.Error("girar la vista ha escrito en la unidad")
	}
	elegir(p, Rectangulo)
	if p.giro != 0 || h.giro != 0 || p.Aviso != p.t("pdf.view.straight") {
		t.Errorf("con una herramienta sigue girada %d° y dice %q", p.giro, p.Aviso)
	}
	if m := p.hojas[0].MinSize(); m != recta {
		t.Errorf("enderezada mide %v y no %v", m, recta)
	}
}

func TestGirarLaImagenYLaCajaVanIguales(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 30, 20))
	img.Set(4, 6, color.Black)
	for _, g := range []int{90, 180, 270} {
		c := girarCaja(CajaSVG{X: 4, Y: 6, Ancho: 1, Alto: 1}, g, 30, 20)
		if _, _, _, a := girarImagen(img, g).At(int(c.X), int(c.Y)).RGBA(); a == 0 {
			t.Errorf("a %d° el punto no está donde dice su caja (%v)", g, c)
		}
	}
}

// ---- 19. La bajada sola ----

func TestLaBajadaSolaSeParaSiSeMueveLaHoja(t *testing.T) {
	antes := relojDeBajada
	relojDeBajada = func(<-chan struct{}, func(float32)) {}
	defer func() { relojDeBajada = antes }()
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(4, "texto"))
	p.alternarBajada()
	p.bajarUnPoco(1)
	p.bajarUnPoco(1)
	if y := p.desplazar.Offset.Y; diferentes(y, 2*velocidadesDeBajada[1]) || !p.bajada.activa {
		t.Errorf("en dos segundos ha bajado %v", y)
	}
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 500)) // la rueda
	p.bajarUnPoco(1)
	if p.bajada.activa || diferentes(p.desplazar.Offset.Y, 500) {
		t.Error("al mover la hoja a mano sigue bajando")
	}
	p.alternarBajada()
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if p.bajada.activa {
		t.Error("Escape no la para")
	}
	p.alternarBajada()
	p.bajarUnPoco(1e6)
	if p.bajada.activa {
		t.Error("al llegar al final sigue en marcha")
	}
}

// Con el teclado o bajando sola también se sabe por qué página se va, y se dibuja.
func TestAlMoverseSinLaRuedaSeSigueLaPagina(t *testing.T) {
	antes := relojDeBajada
	relojDeBajada = func(<-chan struct{}, func(float32)) {}
	defer func() { relojDeBajada = antes }()
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(30, "texto"))
	// aLaVista espera a que la del centro sea la que se dice, pase de n y esté dibujada.
	aLaVista := func(n int) {
		t.Helper()
		hasta(t, func() bool {
			h := p.hojas[p.PaginaActual-1]
			centro := p.desplazar.Offset.Y + p.desplazar.Size().Height/2
			return p.PaginaActual > n && h.Position().Y <= centro && h.Position().Y+h.Size().Height >= centro && h.estado == HojaDibujada
		})
	}
	for range 25 {
		fyne.DoAndWait(func() { p.Tecla(&fyne.KeyEvent{Name: fyne.KeySpace}) })
	}
	aLaVista(5)
	fyne.DoAndWait(func() {
		p.alternarBajada()
		p.bajarUnPoco(200)
	})
	aLaVista(12)
}
