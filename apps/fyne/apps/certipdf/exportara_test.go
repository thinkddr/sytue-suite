// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// motorDeExportar da «convertido» a todo lo que se exporta, o ese fallo.
type motorDeExportar struct {
	motorDeCapas
	pedidos []map[string]string
	fallo   string
	estado  int
	// espera, si la hay, es a lo que espera para contestar.
	espera chan struct{}
}

func (m *motorDeExportar) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/v1/pdf/edit" {
		m.motorDeCapas.ServeHTTP(w, r)
		return
	}
	campos := map[string]string{}
	_ = r.ParseMultipartForm(1 << 20)
	for k, v := range r.MultipartForm.Value {
		campos[k] = v[0]
	}
	m.mu.Lock()
	m.pedidos = append(m.pedidos, campos)
	m.mu.Unlock()
	if m.espera != nil {
		<-m.espera
	}
	if m.fallo != "" {
		w.WriteHeader(m.estado)
		_, _ = io.WriteString(w, `{"error":{"code":"`+m.fallo+`","message":"no"}}`)
		return
	}
	_, _ = io.WriteString(w, "convertido")
}

// exportacion es el diálogo abierto, y lo que se ha pedido guardar.
type exportacion struct {
	*testing.T
	m       *motorDeExportar
	p       *Pantalla
	listo   chan struct{}
	objetos func() []fyne.CanvasObject
	// nombres son los que se han propuesto; ruta y err, lo que contesta el selector del sistema.
	nombres []string
	datos   string
	ruta    string
	err     error
}

func abrirExportar(t *testing.T, m *motorDeExportar) *exportacion {
	t.Helper()
	x := &exportacion{T: t, m: m, ruta: "/home/ana/Lo mío.docx"}
	antes := escribirComo
	t.Cleanup(func() { escribirComo = antes })
	escribirComo = func(titulo, nombre string, datos []byte, extensiones ...string) (string, error) {
		x.nombres, x.datos = append(x.nombres, titulo+": "+nombre+" "+strings.Join(extensiones, ",")), string(datos)
		return x.ruta, x.err
	}
	x.p, x.listo, x.objetos = dialogoConMotor(t, m, DialogoExportar)
	if x.p.dialogo == nil {
		t.Fatal("no se abre")
	}
	return x
}

func (x *exportacion) elegir(rotulo string, i int) {
	x.Helper()
	fyne.DoAndWait(func() {
		s := selectorLlamado(x.T, x.objetos(), rotulo)
		s.Elegida = i
		s.AlElegir(i)
	})
}

func (x *exportacion) marcar(rotulo string) {
	x.Helper()
	for _, c := range casillasDe(x.objetos()) {
		if c.rotulo == rotulo {
			fyne.DoAndWait(func() { test.Tap(c) })
			return
		}
	}
	x.Fatalf("no está la casilla %q", rotulo)
}

func (x *exportacion) pulsar() {
	x.Helper()
	fyne.DoAndWait(func() { test.Tap(botonesDe(x.objetos())["Exportar"]) })
}

// Cada formato manda sus opciones y ninguna de otro, y volver a uno las conserva.
func TestExportarMandaLasDelFormato(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{})
	x.ruta = "" // no elegir dónde deja el diálogo abierto
	pide := func(paginas, quiero string) {
		t.Helper()
		x.pulsar()
		esperarRed(t, x.listo)
		p := x.m.pedidos[len(x.m.pedidos)-1]
		if p["op"] != "exportar" || p["paginas"] != paginas || p["exportar"] != quiero || p["clave"] != "abre" {
			t.Errorf("pide %v; quiero %s de %q", p, quiero, paginas)
		}
	}
	const nombres = `"nombres":{"tabla":"Tabla","pagina":"Página {n}","texto":"Texto","documento":"a"}}`
	pide("", `{"formato":"docx"}`)
	x.elegir("Cómo queda", 1)
	x.marcar("Sin imágenes")
	if !dice(x.objetos(), "Cada cosa queda en su sitio de la hoja, en su propio marco.") {
		t.Error("no dice cómo queda")
	}
	fyne.DoAndWait(func() { entradaLlamada(x.objetos(), "Páginas").PonerTexto("2-3") })
	pide("2-3", `{"formato":"docx","como_la_hoja":true,"sin_imagenes":true}`)
	x.elegir("Formato", 1)
	pide("2-3", `{"formato":"rtf","como_la_hoja":true,"sin_imagenes":true}`) // con las opciones de Word
	if !dice(x.objetos(), "Cada cosa queda en su sitio de la hoja, en su propio marco.") {
		t.Error("el RTF no deja elegir cómo queda")
	}
	x.elegir("Formato", 2)
	if len(casillasDe(x.objetos())) != 1 {
		t.Error("Excel deja quitar las imágenes, que no lleva")
	}
	pide("2-3", `{"formato":"xlsx","hojas":"tabla",`+nombres)
	x.elegir("Hojas de cálculo", 2)
	x.marcar("Solo las tablas")
	pide("2-3", `{"formato":"xlsx","hojas":"una","solo_tablas":true,`+nombres)
	x.elegir("Formato", 3)
	pide("2-3", `{"formato":"pptx","sin_imagenes":true}`)
	x.elegir("Formato", 4)
	pide("2-3", `{"formato":"html","sin_imagenes":true,"nombres":{"documento":"a"}}`)
	x.elegir("Formato", 5)
	if len(casillasDe(x.objetos())) != 0 {
		t.Error("el texto tiene opciones")
	}
	pide("2-3", `{"formato":"txt"}`)
	x.elegir("Formato", 0)
	pide("2-3", `{"formato":"docx","como_la_hoja":true,"sin_imagenes":true}`)
	quiero := "Exportar a otro formato: a."
	if n := x.nombres; n[0] != quiero+"docx docx" || n[2] != quiero+"rtf rtf" || n[3] != quiero+"xlsx xlsx" || n[7] != quiero+"txt txt" || x.datos != "convertido" {
		t.Errorf("propone %q para %q", n, x.datos)
	}
	fyne.DoAndWait(func() { entradaLlamada(x.objetos(), "Páginas").PonerTexto("9") })
	if b := botonesDe(x.objetos())["Exportar"]; !b.Inerte {
		t.Error("exporta una página que no hay")
	}
}

// Se cierra al guardarlo, con el nombre que ha quedado; si no se elige dónde o no se puede
// guardar, sigue abierto.
func TestExportarSeGuardaDondeSeElige(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{})
	a := x.p.dialogo
	x.ruta = ""
	x.pulsar()
	esperarRed(t, x.listo)
	if x.p.dialogo != a || a.fallo != "" || x.p.Aviso != "" || botonesDe(x.objetos())["Exportar"].Inerte {
		t.Errorf("no elegir dónde: abierto %v, fallo %q, aviso %q", x.p.dialogo == a, a.fallo, x.p.Aviso)
	}
	x.err = errors.New("disco lleno")
	x.pulsar()
	esperarRed(t, x.listo)
	if x.p.dialogo != a || !dice(objetosDe(a.dlg.Pie), "No se pudo exportar") {
		t.Errorf("sin poder guardarlo: abierto %v, fallo %q", x.p.dialogo == a, a.fallo)
	}
	x.ruta, x.err = "/home/ana/Lo mío.docx", nil
	x.pulsar()
	if a.fallo != "" {
		t.Error("se vuelve a intentar y sigue diciendo que falló")
	}
	esperarRed(t, x.listo)
	if x.p.dialogo != nil || x.p.Aviso != "Exportado como Lo mío.docx." {
		t.Errorf("abierto %v, aviso %q", x.p.dialogo != nil, x.p.Aviso)
	}
}

func TestExportarNadaQueConvertir(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{fallo: "pdf_export_empty", estado: http.StatusUnprocessableEntity})
	falla := func(quiero string) {
		t.Helper()
		x.pulsar()
		esperarRed(t, x.listo)
		if a := x.p.dialogo; a == nil || !dice(objetosDe(a.dlg.Pie), quiero) {
			t.Errorf("no dice %q", quiero)
		}
	}
	vacio := "No hay nada que exportar en esas páginas. Si están escaneadas, reconoce antes su texto."
	falla(vacio)
	x.elegir("Formato", 2)
	if x.p.dialogo.fallo != "" {
		t.Error("el fallo de un formato se queda en el otro")
	}
	x.marcar("Solo las tablas")
	falla("No hay ninguna tabla en esas páginas.")
	x.elegir("Formato", 0)
	falla(vacio)
	x.elegir("Formato", 2)
	x.m.fallo = "otro"
	falla("No se pudo exportar")
	if len(x.nombres) != 0 {
		t.Errorf("pregunta dónde guardar lo que no hay: %q", x.nombres)
	}
}

// Mientras se convierte no se puede pedir otra vez, y cerrarlo es no quererlo.
func TestExportarSeDejaAMedias(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{espera: make(chan struct{})})
	x.pulsar()
	if b := botonesDe(x.objetos())["Trabajando…"]; b == nil || !b.Inerte {
		t.Fatal("se puede volver a pedir")
	}
	fyne.DoAndWait(x.p.dialogo.cerrar)
	close(x.m.espera)
	esperarRed(t, x.listo)
	if len(x.nombres) != 0 || x.p.Aviso != "" || x.p.dialogo != nil {
		t.Errorf("cerrado, pregunta %q y dice %q", x.nombres, x.p.Aviso)
	}

	// Cerrado mientras se elige dónde, se guarda, y lo que se haya abierto después se queda.
	fyne.DoAndWait(func() { x.p.abrirDialogo(DialogoExportar) })
	escribirComo = func(string, string, []byte, ...string) (string, error) {
		fyne.DoAndWait(func() { x.p.dialogo.cerrar(); x.p.abrirDialogo(DialogoRecuento) })
		return x.ruta, nil
	}
	x.pulsar()
	esperarQue(t, x.listo, "guardarlo", func() bool { return x.p.Aviso != "" })
	if x.p.Aviso != "Exportado como Lo mío.docx." || x.p.dialogo == nil {
		t.Errorf("dice %q, y queda abierto %v", x.p.Aviso, x.p.dialogo != nil)
	}
}

// Cuántas páginas van se dice mientras se hace: ni después de fallar, ni al empezar otra vez.
func TestPorCualVaLoExportado(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{})
	fyne.DoAndWait(func() {
		x.p.Contenido.Total, x.p.Contenido.Paginas = 2, []Pagina{{Numero: 1, Ancho: 100, Alto: 140}, {Numero: 2, Ancho: 100, Alto: 140}}
		x.p.dialogo.cerrar()
		x.p.abrirDialogo(DialogoExportar)
	})
	antes := elegirCarpeta
	t.Cleanup(func() { elegirCarpeta = antes })
	elegirCarpeta = func(string) (string, error) { return t.TempDir(), nil }
	x.elegir("Formato", 6)
	x.pulsar()
	esperarRed(t, x.listo)
	const va = "Guardando 2 de 2…"
	if a := x.p.dialogo; a == nil || a.fallo == "" || dice(x.objetos(), va) {
		t.Fatal("tras fallar no lo dice, o sigue diciendo por cuál va")
	}
	x.m.espera = make(chan struct{})
	x.pulsar()
	if dice(x.objetos(), va) {
		t.Error("al volver a empezar dice las de la otra vez")
	}
	close(x.m.espera)
	esperarRed(t, x.listo)
}

// Al cambiar un paso que exporta en imágenes sale con lo suyo, y del documento abierto no dice nada.
func TestUnPasoQueExportaEnImagenes(t *testing.T) {
	p, _, objetos := dialogoConMotor(t, &motorDeExportar{}, DialogoExportar)
	p.dialogo.cerrar()
	p.Contenido.Paginas[0].Ancho = 36000
	var sale pasoDeAccion
	suyas := pdfoficina.Opciones{Formato: pdfoficina.JPEG, PPP: 300, Calidad: 50}
	p.elegirPaso(pasoDeAccion{Op: opExportar, Exportar: &suyas}, true, func(y *pasoDeAccion) { sale = *y })
	for _, o := range objetos() {
		if x, ok := o.(*ui.Parrafo); ok && strings.HasPrefix(x.Texto, "Para que quepa en una imagen") {
			t.Errorf("dice %q", x.Texto)
		}
	}
	aplicarEl(t, p.dialogo)
	if sale.Exportar == nil || *sale.Exportar != suyas {
		t.Errorf("sale %+v", sale.Exportar)
	}
}

// Lo que se deja sin guardar en el formulario también sale.
func TestExportarGuardaAntesLasRespuestas(t *testing.T) {
	p, d, w := abrirDeVerdad(t, formularioDeDatos(t, "Ana"))
	antes := d.versiones(p.doc.ID())
	p.panel.respuestas().poner(p.Contenido.Campos[0], "Berta")
	p.barra.Elegir(PestOrganizar)
	accionesDe(objetosDe(w.Content()))["Exportar a…"][0].AlPulsar()
	hasta(t, func() bool { return p.dialogo != nil })
	if p.HayRespuestas() || d.versiones(p.doc.ID()) != antes+1 {
		t.Errorf("se abre con respuestas sin guardar: %v; versiones: %d", p.HayRespuestas(), d.versiones(p.doc.ID()))
	}
}

// Con el motor de verdad: sale el fichero, solo con las páginas pedidas.
func TestExportarConElMotor(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "una linea con seis palabras justas"))
	sale := func(armar func(*dialogoExportar)) (nombre string, datos []byte, fallo string) {
		t.Helper()
		antes := escribirComo
		defer func() { escribirComo = antes }()
		escribirComo = func(_, n string, b []byte, _ ...string) (string, error) { nombre, datos = n, b; return n, nil }
		a := abrirElDeVista(t, p, DialogoExportar)
		d := nuevoDialogoExportar(a)
		a.pintar = d.vista
		armar(d)
		d.exportar()
		hasta(t, func() bool { return !d.haciendo })
		if a.abierto() {
			a.cerrar()
		}
		return nombre, datos, a.fallo
	}
	for _, x := range []struct {
		o     pdfoficina.Opciones
		parte string
	}{
		{pdfoficina.Opciones{Formato: pdfoficina.DOCX}, "word/document.xml"},
		{pdfoficina.Opciones{Formato: pdfoficina.DOCX, ComoLaHoja: true}, "word/document.xml"},
		{pdfoficina.Opciones{Formato: pdfoficina.PPTX}, "ppt/slides/slide1.xml"},
	} {
		nombre, datos, fallo := sale(func(d *dialogoExportar) { d.Opciones = x.o; d.paginas.entrada.PonerTexto("2") })
		texto := ""
		if z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos))); err == nil {
			if r, err := z.Open(x.parte); err == nil {
				b, _ := io.ReadAll(r)
				texto = string(b)
			}
		}
		if nombre != "Contrato."+string(x.o.Formato) || fallo != "" || !strings.Contains(texto, "Hoja 2") || strings.Contains(texto, "Hoja 1") {
			t.Errorf("%+v: %q, fallo %q, %.300s", x.o, nombre, fallo, texto)
		}
	}
	vacio := pdfsimple.Nuevo()
	vacio.NuevaPagina()
	p.dejarDocumento()
	p, _, _ = abrirDeVerdad(t, vacio.Bytes())
	if _, _, fallo := sale(func(*dialogoExportar) {}); fallo != p.t("pdf.export.empty") {
		t.Errorf("sin nada: fallo %q", fallo)
	}
}

func TestExportarSinPermisoDeCopiar(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	mirar := func() (inerte, porQue bool) {
		p.barra.Elegir(PestOrganizar)
		for _, o := range objetosDe(w.Content()) {
			if x, ok := o.(*ui.Pista); ok && x.Rotulo == "Este documento pide que no se copie su contenido." {
				a, _ := sinPista(x).(*Accion)
				porQue = porQue || a.Texto == "Exportar a…"
			}
		}
		return accionesDe(objetosDe(w.Content()))["Exportar a…"][0].Inerte, porQue
	}
	if inerte, porQue := mirar(); inerte || porQue {
		t.Errorf("con permiso: apagado %v, con motivo %v", inerte, porQue)
	}
	p.Contenido.Permisos = Permisos{SoloConClaveDeDueno: true}
	if inerte, porQue := mirar(); !inerte || !porQue {
		t.Errorf("sin permiso: apagado %v, con motivo %v", inerte, porQue)
	}
}

// TestExportarPNGEntrelazado comprueba de extremo a extremo que el motor escribe PNG Adam7
// (byte 28 del IHDR == 1) cuando se marca la casilla de entrelazado y 0 cuando no.
func TestExportarPNGEntrelazado(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "entrelazado"))
	for _, entrelazado := range []bool{false, true} {
		antes := escribirComo
		var datos []byte
		escribirComo = func(_, _ string, b []byte, _ ...string) (string, error) {
			datos = b
			return "out.png", nil
		}
		a := abrirElDeVista(t, p, DialogoExportar)
		d := nuevoDialogoExportar(a)
		a.pintar = d.vista
		d.Formato = pdfoficina.PNG
		d.PPP = 72
		d.Entrelazado = entrelazado
		d.exportar()
		hasta(t, func() bool { return !d.haciendo })
		escribirComo = antes
		if a.abierto() {
			a.cerrar()
		}
		// Cabecera PNG: 8 bytes de firma + 4 longitud IHDR + 4 "IHDR" + 13 datos IHDR (el byte 12 de IHDR, índice 28, es el método de entrelazado).
		if len(datos) < 29 || string(datos[12:16]) != "IHDR" {
			t.Fatalf("entrelazado=%v: PNG inválido (%d bytes)", entrelazado, len(datos))
		}
		quiere := byte(0)
		if entrelazado {
			quiere = 1
		}
		if got := datos[28]; got != quiere {
			t.Errorf("entrelazado=%v: byte IHDR[12] = %d; quería %d", entrelazado, got, quiere)
		}
	}
}
