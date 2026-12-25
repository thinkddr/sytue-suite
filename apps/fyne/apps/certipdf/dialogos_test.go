// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"image"
	"io"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Los casos de `tramos.test.ts`, uno a uno.
func TestLosTramosDelIndiceSonLosDeLaWeb(t *testing.T) {
	m := func(titulo string, pagina, nivel int) Marcador {
		return Marcador{Titulo: titulo, Pagina: pagina, Nivel: nivel}
	}
	for _, c := range []struct {
		indice []Marcador
		total  int
		quiero []tramo
	}{
		{[]Marcador{m("Uno", 0, 0), m("Dos", 4, 0), m("Tres", 9, 0)}, 20, []tramo{{"Uno", "1-4"}, {"Dos", "5-9"}, {"Tres", "10-20"}}},
		{[]Marcador{m("Uno", 0, 0), m("Uno.a", 1, 1), m("sin destino", -1, 0), m("Dos", 5, 0)}, 8, []tramo{{"Uno", "1-5"}, {"Dos", "6-8"}}},
		{[]Marcador{m("A", 0, 0), m("B", 2, 0), m("C", 3, 0)}, 4, []tramo{{"A", "1-2"}, {"B", "3"}, {"C", "4"}}},
		{nil, 10, []tramo{}},
	} {
		if got := tramosDelIndice(c.indice, c.total); !reflect.DeepEqual(got, c.quiero) {
			t.Errorf("tramosDelIndice(%v) = %v; la web, %v", c.indice, got, c.quiero)
		}
	}
}

// dialogoDePrueba abre un diálogo de la cinta sobre la pantalla a 1280×800 con el
// documento de la medida, y devuelve lo que hay en su capa.
func dialogoDePrueba(t *testing.T, d Dialogo) (*Pantalla, fyne.Window, []fyne.CanvasObject) {
	t.Helper()
	return dialogoA(t, d, fyne.NewSize(1280, 800))
}

// dialogoA es dialogoDePrueba en una ventana de otro tamaño (el móvil, 360×740).
func dialogoA(t *testing.T, d Dialogo, tam fyne.Size) (*Pantalla, fyne.Window, []fyne.CanvasObject) {
	t.Helper()
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	w.Resize(tam)
	p.PonerContenido(documentoDePrueba())
	w.Resize(fyne.NewSize(tam.Width, tam.Height+1))
	w.Resize(tam)
	p.doc = &Documento{}
	if d == DialogoCapas {
		p.doc = documentoQueNadaDice(t) // al abrirse pregunta cuáles hay puestas
	}
	p.abrirDialogo(d)
	capa := w.Canvas().Overlays().Top()
	if capa == nil || p.dialogo == nil {
		t.Fatal("el diálogo no se abre")
	}
	var objs []fyne.CanvasObject
	todos(capa, func(o fyne.CanvasObject) { objs = append(objs, o) })
	return p, w, objs
}

// documentoQueNadaDice es un documento cuyo motor contesta a todo un JSON vacío.
func documentoQueNadaDice(t *testing.T) *Documento {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "{}") }))
	t.Cleanup(srv.Close)
	return &Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-")}
}

func accionesDe(objs []fyne.CanvasObject) map[string][]*Accion {
	r := map[string][]*Accion{}
	for _, o := range objs {
		if a, ok := o.(*Accion); ok {
			r[a.Texto] = append(r[a.Texto], a)
		}
	}
	return r
}

// botonesDe son los botones de la suite por su rótulo: los del pie del diálogo.
func botonesDe(objs []fyne.CanvasObject) map[string]*ui.Boton {
	r := map[string]*ui.Boton{}
	for _, o := range objs {
		if b, ok := o.(*ui.Boton); ok {
			r[b.Texto] = b
		}
	}
	return r
}

func primero[T any](objs []fyne.CanvasObject) (T, bool) {
	for _, o := range objs {
		if x, ok := o.(T); ok {
			return x, true
		}
	}
	var cero T
	return cero, false
}

// TestOrganizarSeColocaComoEnLaWeb: Paneles.tsx real en Chromium, CSS1Compat,
// Figtree cargada y raíz de 16 px. Modal md de 560, cuerpo de 510; operaciones
// grid-cols-4 gap-2 de 121,5×30; campo de 510×32 y capítulos de 26 px de alto.
// «Cancelar» y «Aplicar», los de la suite en el pie del diálogo: re-medido el
// 2026-10-17 con el arnés del barrido (`medir-certipdf.mjs`), y con ellos todo el
// panel sube 5,5 px. La quinta operación, «Insertar» (2026-12-22), añade una fila de 30
// más `gap-2`: el diálogo crece 38 y, centrado, la mitad va a cada lado. Con «Cuáles» al lado
// de las páginas (2026-12-24, medido con ella), el campo se queda en la mitad: 251.
func TestOrganizarSeColocaComoEnLaWeb(t *testing.T) {
	_, w, objs := dialogoDePrueba(t, DialogoOrganizar)
	defer w.Close()
	acc := accionesDe(objs)
	for i, op := range []string{"Extraer", "Eliminar", "Girar", "Invertir el orden"} {
		a := acc[op]
		if len(a) != 1 {
			t.Fatalf("no está la operación «%s»", op)
		}
		// Modal md: 560 px; border + px-6 dejan 510. Grid de cuatro y gap-2.
		casiTexto(t, op+" x", absoluta(a[0]).X, []float32{385, 514.5, 644, 773.5}[i])
		cerca(t, op+" y", absoluta(a[0]).Y, 300.5)
		cerca(t, op+" ancho", a[0].Size().Width, 121.5)
		cerca(t, op+" alto", a[0].Size().Height, 30)
	}
	if acc["Extraer"][0].Fondo != "selected" || acc["Eliminar"][0].Fondo != "" {
		t.Error("la operación elegida al abrir es «Extraer», y solo ella lleva el fondo")
	}
	// `bg-selected` es translúcido: pintado dentro del borde, se aplana sobre la
	// superficie; si no, se ve el rectángulo del borde a través y sale gris oscuro.
	caja := test.WidgetRenderer(acc["Extraer"][0]).(*accionRenderer).caja.Objetos()
	if got, quiero := caja[1].(*canvas.Rectangle).FillColor, tokens.SobreSRGB(tema.Color("selected", tema.Claro), tema.Color("surface", tema.Claro)); got != quiero {
		t.Errorf("la opción elegida se pinta %v; `bg-selected` sobre la superficie es %v", got, quiero)
	}
	e, ok := primero[*ui.Entrada](objs)
	if !ok {
		t.Fatal("no está el campo de páginas")
	}
	cerca(t, "el campo x", absoluta(e).X, 385)
	cerca(t, "el campo y", absoluta(e).Y, 401.5)
	cerca(t, "el campo ancho", e.Size().Width, 251)
	cerca(t, "el campo alto", e.Size().Height, 32)
	var tramos []*Accion
	for _, o := range objs {
		if a, ok := o.(*Accion); ok && a.Texto == "" {
			tramos = append(tramos, a)
		}
	}
	if len(tramos) != 2 {
		t.Fatalf("hay %d capítulos; la web enseña dos", len(tramos))
	}
	cerca(t, "el primer capítulo y", absoluta(tramos[0]).Y, 469.5)
	casiTexto(t, "el primer capítulo ancho", tramos[0].Size().Width, 142.85625)
	casiTexto(t, "el segundo capítulo x", absoluta(tramos[1]).X, 531.85626)
	cerca(t, "el capítulo alto", tramos[0].Size().Height, 26)
	bot := botonesDe(objs)
	for _, b := range []struct {
		texto    string
		x, ancho float32
	}{{"Cancelar", 719.281, 89.422}, {"Aplicar", 816.703, 78.297}} {
		a := bot[b.texto]
		if a == nil {
			t.Fatalf("no está «%s» en el pie", b.texto)
		}
		casiTexto(t, b.texto+" x", absoluta(a).X, b.x)
		cerca(t, b.texto+" y", absoluta(a).Y, 544.5)
		casiTexto(t, b.texto+" ancho", a.Size().Width, b.ancho)
		cerca(t, b.texto+" alto", a.Size().Height, 36)
	}
}

// TestOrganizarMandaLoDeLaWeb: extraer lleva las páginas escritas; girar, además, los
// grados; combinar, las rutas en su orden y ninguna página. Sin lo `required`, nada.
func TestOrganizarMandaLoDeLaWeb(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoOrganizar)
	defer w.Close()
	o := nuevoDialogoOrganizar(p.dialogo)
	o.vista(516)
	if _, ok := o.cambio(); ok {
		t.Error("sin páginas no se manda nada: el campo es `required`")
	}
	o.paginas.poner("1-2")
	c, _ := o.cambio()
	if !maps.Equal(c.Campos, map[string]string{"op": "extraer", "paginas": "1-2"}) || c.Sufijo != "extraído" || c.Op != "paginas" {
		t.Errorf("extraer manda %+v", c)
	}
	o.op, o.grados = "rotar", 270
	if c, _ = o.cambio(); c.Campos["grados"] != "270" || c.Sufijo != "girado" {
		t.Errorf("girar manda %+v", c)
	}
	o.op = "combinar"
	o.vista(516)
	o.otros.texto.PonerTexto("/PDF/anexo.pdf\n\n  /Fotos/recibo.jpg ")
	if c, _ = o.cambio(); !slices.Equal(c.Rutas, []string{"/PDF/anexo.pdf", "/Fotos/recibo.jpg"}) || c.Campos["paginas"] != "" {
		t.Errorf("combinar manda %+v", c)
	}
	// Insertar (`camposDeInsertar`): detrás de la página que se mira y, según de dónde
	// salgan, cuántas en blanco, qué páginas se copian o qué ficheros. Solo lo suyo.
	p.PaginaActual = 2
	o.op, o.origen = "insertar", "blank"
	o.vista(516)
	if c, _ = o.cambio(); !maps.Equal(c.Campos, map[string]string{"op": "insertar", "tras": "2", "blancas": "1"}) || c.Rutas != nil || c.Sufijo != "ampliado" {
		t.Errorf("insertar en blanco manda %+v", c)
	}
	o.tras.PonerTexto(" 0 ")
	o.origen = "copy"
	if c, _ = o.cambio(); !maps.Equal(c.Campos, map[string]string{"op": "insertar", "tras": "0", "paginas": "1-2"}) || c.Rutas != nil {
		t.Errorf("insertar una copia manda %+v", c)
	}
	o.origen = "files"
	o.vista(516)
	if c, _ = o.cambio(); !maps.Equal(c.Campos, map[string]string{"op": "insertar", "tras": "0"}) || len(c.Rutas) != 2 {
		t.Errorf("insertar ficheros manda %+v", c)
	}
	o.de.PonerTexto(" 5 ")
	if c, _ = o.cambio(); !maps.Equal(c.Campos, map[string]string{"op": "insertar", "tras": "0", "de": "5"}) {
		t.Errorf("insertar una página de un fichero manda %+v", c)
	}
	// Reemplazar (`camposDeReemplazar`): las que se quitan y los ficheros; de ellos,
	// todas o las que se digan.
	o.op = "reemplazar"
	casilla, ok := primero[*casillaNativa](o.vista(516).(*fyne.Container).Objects)
	if !ok {
		t.Fatal("no está la casilla de conservar los campos")
	}
	casilla.AlCambiar(true)
	if c, _ = o.cambio(); !maps.Equal(c.Campos, map[string]string{"op": "reemplazar", "paginas": "1-2", "de": "5", "conservar": "1"}) ||
		len(c.Rutas) != 2 || c.Sufijo != "con páginas nuevas" {
		t.Errorf("reemplazar manda %+v", c)
	}
	o.conservar = false
	o.de.PonerTexto("")
	if c, _ = o.cambio(); !maps.Equal(c.Campos, map[string]string{"op": "reemplazar", "paginas": "1-2"}) {
		t.Errorf("reemplazar sin conservar manda %+v", c)
	}
	o.paginas.poner("")
	if _, ok := o.cambio(); ok {
		t.Error("sin decir qué páginas se quitan no se manda nada")
	}
}

// TestCrearCarteraMandaLoDeLaWeb es `CrearCartera` de Paneles.tsx (cartera.test.tsx):
// cada ruta con su carpeta —una línea sin «/» delante abre una—, el documento abierto
// el primero y la portada y las columnas en el idioma de quien la crea. Sin rutas
// también se manda: el documento abierto solo ya es una cartera.
func TestCrearCarteraMandaLoDeLaWeb(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoCartera)
	defer w.Close()
	d := &dialogoCartera{a: p.dialogo}
	d.vista(516)
	if c := d.cambio(); c.Op != "cartera" || len(c.Rutas) != 0 || c.Campos["inicial"] != "1" {
		t.Errorf("sin rutas manda %+v", c)
	}
	d.lista.PonerTexto("/Documentos/anexo.pdf\nFacturas/2025\n /Drive/marzo.pdf\n\n/Fotos/recibo.jpg")
	c := d.cambio()
	if !slices.Equal(c.Rutas, []string{"/Documentos/anexo.pdf", "/Drive/marzo.pdf", "/Fotos/recibo.jpg"}) ||
		!slices.Equal(c.Carpetas, []string{"", "Facturas/2025", "Facturas/2025"}) {
		t.Errorf("rutas %q, carpetas %q", c.Rutas, c.Carpetas)
	}
	if c.Campos["titulo"] != "Cartera PDF" || c.Campos["columnas"] != `["Nombre","Descripción","Modificado","Tamaño"]` ||
		c.Sufijo != "cartera" || !strings.HasPrefix(c.Campos["aviso"], "Este documento es una cartera PDF") {
		t.Errorf("manda %+v", c)
	}
}

// TestCapasSeColocaComoEnLaWeb: Paneles.tsx real en Chromium con raíz de 16 px y
// Figtree cargada. El select nativo de text-sm y line-height normal mide 31 px;
// el texto y los botones conservan sus contratos de required y operación. «Dónde y cómo»,
// plegado, son 46 más (34 y su `gap-3`) en un cuadro centrado: 23 arriba y 23 abajo de lo
// medido, por cuenta y no por otra medida en Chromium. «Contenido» son 65 más (16 de rótulo,
// 4, 33 del select y su `gap-3`): 32,5 y 32,5, y así sale medido en Chromium.
func TestCapasSeColocaComoEnLaWeb(t *testing.T) {
	p, w, objs := dialogoDePrueba(t, DialogoCapas)
	defer w.Close()
	s, ok := primero[*ui.Selector](objs)
	if !ok {
		t.Fatal("no está el selector")
	}
	cerca(t, "el selector y", absoluta(s).Y, 331.5-23-32.5)
	cerca(t, "el selector alto", s.Size().Height, 33)
	cerca(t, "el selector ancho", s.Size().Width, 510)
	e, _ := primero[*ui.Entrada](objs)
	cerca(t, "el texto y", absoluta(e).Y, 396.5-23+32.5)
	cerca(t, "«Aplicar» y", absoluta(botonesDe(objs)["Aplicar"]).Y, 505.5+23+32.5)

	k := nuevoDialogoCapas(p.dialogo, "marca-agua")
	k.vista(516)
	if _, ok := k.cambio(); ok {
		t.Error("una marca de agua sin texto no se aplica")
	}
	k.op = "numerar"
	if c, ok := k.cambio(); !ok || c.Campos["op"] != "numerar" || c.Sufijo != "sellado" {
		t.Errorf("numerar sin prefijo manda %+v, %v", c, ok)
	}
}

// TestProtegerSeColocaComoEnLaWeb: Paneles.tsx real en Chromium, CSS1Compat,
// Figtree cargada y raíz de 16 px. El cuerpo se desplaza; los seis permisos de
// flex-wrap gap-2 ocupan dos filas, y las propiedades text-xs miden 26 px de alto.
func TestProtegerSeColocaComoEnLaWeb(t *testing.T) {
	_, w, objs := dialogoDePrueba(t, DialogoProteger)
	defer w.Close()
	var entradas []*ui.Entrada
	var casillas []*casillaNativa
	for _, o := range objs {
		switch x := o.(type) {
		case *ui.Entrada:
			entradas = append(entradas, x)
		case *casillaNativa:
			casillas = append(casillas, x)
		}
	}
	if len(entradas) != 7 || len(casillas) != 7 {
		t.Fatalf("hay %d campos y %d casillas; la web pone siete y siete", len(entradas), len(casillas))
	}
	// El DOM medido conserva el cuerpo completo, incluso debajo de su zona de scroll.
	// Re-medido el 2026-10-17 con «Cancelar»/«Aplicar» en el pie (medir-certipdf.mjs,
	// contra el mismo arnés en main): lo que iba debajo de esa fila sube 46. Desde el
	// 2026-12-06 el formulario empieza por la tira «Con contraseña | Con certificado»,
	// la misma de Comparar (medida en Chromium el 2026-10-04: 24 + pb-2 + borde + gap-3
	// = 45): todo el cuerpo baja 45 y el pie no se mueve.
	for i, y := range []float32{193.40625, 277.40625, 616.40625, 666.40625, 716.40625, 766.40625} {
		cerca(t, "el campo y", absoluta(entradas[i]).Y, y)
		cerca(t, "el campo ancho", entradas[i].Size().Width, 510)
	}
	for i, c := range []struct{ x, y float32 }{{385, 341.40625}, {459.5, 341.40625}, {551.859, 341.40625}, {610.734, 341.40625}, {673.984, 341.40625}, {385, 365.40625}} {
		casiTexto(t, "la casilla x", absoluta(casillas[i]).X, c.x)
		cerca(t, "la casilla y", absoluta(casillas[i]).Y, c.y)
	}
	acc := accionesDe(objs)
	cerca(t, "«Aplicar» y", absoluta(botonesDe(objs)["Aplicar"]).Y, 688.59375)
	cerca(t, "«Quitar los metadatos» y", absoluta(acc["Quitar los metadatos"][0]).Y, 534.40625)
	casiTexto(t, "«Quitar los metadatos» ancho", acc["Quitar los metadatos"][0].Size().Width, 130.609)
	// Las personalizadas, sin ninguna puesta: su rótulo (16 + 2), «Añadir una propiedad» (24) y
	// el hueco (6), medido en Chromium el 2026-12-24.
	cerca(t, "«Guardar las propiedades» y", absoluta(acc["Guardar las propiedades"][0]).Y, 884.40625)
	if entradas[0].Texto() != "" || entradas[1].Texto() != "" || entradas[2].Texto() != "Contrato" {
		t.Error("las contraseñas empiezan vacías y el título es el del documento")
	}
}

// TestProtegerMandaLoDeLaWeb: los permisos en el orden de la lista —el que se vuelve a
// marcar va al final—, las dos contraseñas; y las propiedades, solo las que cambian.
func TestProtegerMandaLoDeLaWeb(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoProteger)
	defer w.Close()
	d := nuevoDialogoProteger(p.dialogo)
	d.vista(516)
	d.alternar("copiar", false)
	d.alternar("copiar", true)
	d.usuario.PonerTexto("abrir")
	c := d.cambioProteger()
	if !maps.Equal(c.Campos, map[string]string{"usuario": "abrir", "dueno": "", "permisos": "imprimir,modificar,anotar,rellenar,ensamblar,copiar"}) || c.Sufijo != "protegido" {
		t.Errorf("proteger manda %+v", c)
	}
	d.propiedades.deLaNorma[0].PonerTexto("")
	m := d.propiedades.cambio()
	if quiero := (motor.Metadatos{Titulo: new("")}); m.Op != "metadatos" || !reflect.DeepEqual(m.Datos, quiero) {
		t.Errorf("metadatos manda %+v", m)
	}
}

// TestProtegerConCertificadoMandaLoDeLaWeb: en el modo «con certificado» van los
// certificados en PEM y los permisos, sin contraseñas (el motor rechaza las dos cosas a
// la vez); sin destinatarios «Aplicar» está apagado, y el mismo certificado en PEM y en
// DER es UN destinatario.
func TestProtegerConCertificadoMandaLoDeLaWeb(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoProteger)
	defer w.Close()
	d := nuevoDialogoProteger(p.dialogo)
	d.modo = "certificado"
	d.vista(516)
	if p.dialogo.botonAplicar == nil || !p.dialogo.botonAplicar.Inerte {
		t.Fatal("sin destinatarios se puede aplicar")
	}
	cert := certificadoDePrueba(t)
	enPEM, ok := certificadosEnPEM(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))
	enDER, okDER := certificadosEnPEM(cert.Raw)
	if !ok || !okDER || enPEM != enDER {
		t.Fatalf("PEM y DER del mismo certificado: %v %v", ok, okDER)
	}
	conClave := append(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1, 2, 3}}), cert.Raw...)
	if _, ok := certificadosEnPEM(conClave); ok {
		t.Error("una clave privada seguida de basura pasó por certificado")
	}
	if _, ok := certificadosEnPEM([]byte("hola")); ok {
		t.Error("«hola» pasó por certificado")
	}
	d.anadirDestinatarios([]destinatario{{"ana.pem", enPEM}, {"ana.cer", enDER}}, "notas.txt")
	d.vista(516)
	if len(d.destinatarios) != 1 || d.noEsCertificado != "notas.txt" || p.dialogo.botonAplicar.Inerte {
		t.Fatalf("destinatarios %d, no era %q, apagado %v", len(d.destinatarios), d.noEsCertificado, p.dialogo.botonAplicar.Inerte)
	}
	d.usuario.PonerTexto("no-viaja")
	c := d.cambioProteger()
	if !maps.Equal(c.Campos, map[string]string{"certificados": enPEM, "permisos": "imprimir,copiar,modificar,anotar,rellenar,ensamblar"}) || c.Op != "proteger" {
		t.Errorf("proteger con certificado manda %+v", c)
	}
}

// certificadoDePrueba es un certificado cualquiera: aquí solo se mira su forma.
func certificadoDePrueba(t *testing.T) *x509.Certificate {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Ana"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// herramientasDePrueba abre Herramientas con el reconocimiento disponible (una página
// sin texto; español, inglés y `osd`), las tres páginas dibujadas y el informe dado.
func herramientasDePrueba(t *testing.T, inf *InformeArchivo) (*dialogoHerramientas, fyne.Window) {
	t.Helper()
	p, w, _ := dialogoDePrueba(t, DialogoHerramientas)
	d := nuevoDialogoHerramientas(p.dialogo)
	d.ocr = &EstadoOCR{PaginasSinTexto: []int{3}, Total: 3, Disponible: true, Idiomas: []string{"spa", "eng", "osd"}}
	d.informe = inf
	for n := 1; n <= 3; n++ {
		p.ponerImagen(n, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	}
	p.dialogo.pintar = d.vista
	p.dialogo.rehacer()
	w.Resize(fyne.NewSize(1280, 801))
	w.Resize(fyne.NewSize(1280, 800))
	return d, w
}

// TestHerramientasSeColocaComoEnLaWeb: Paneles.tsx real en Chromium a 1280×800, con raíz de 16.
// Modal lg con cabecera de 61 y desplazamiento; cuerpo x305 de 670. «Recortar», «Escala de
// grises», «Mejorar escaneos» y «Tamaño de las páginas» se midieron otra vez el 2026-12-24, cada
// uno contando desde el botón de «Recortar»: 141 el de los grises, 310 los selectores de los
// escaneos y 571 el del papel, menos los 2 que aquí mide de menos el botón de los escaneos. El
// ajuste al papel va solo en su fila, que en un tercio del ancho no se lee. Desde que las páginas se
// sacan en imágenes en «Exportar a…», lo que iba detrás de esa sección sube los 158 que ocupaba. Las tres páginas están
// dibujadas, hay OCR y el informe cumple PDF/A: están todas las secciones de ese estado.
func TestHerramientasSeColocaComoEnLaWeb(t *testing.T) {
	_, w := herramientasDePrueba(t, &InformeArchivo{CumplePDFA: true, SePuede: true})
	defer w.Close()
	var objs []fyne.CanvasObject
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) { objs = append(objs, o) })
	var selectores []*ui.Selector
	var entradas []*ui.Entrada
	for _, o := range objs {
		switch x := o.(type) {
		case *ui.Selector:
			selectores = append(selectores, x)
		case *ui.Entrada:
			entradas = append(entradas, x)
		}
	}
	if len(selectores) != 12 || len(entradas) != 7 {
		t.Fatalf("hay %d selectores y %d campos; la web pone doce y siete", len(selectores), len(entradas))
	}
	const recortar = 556.4
	const reconocer = recortar + 950 // su selector
	for i, y := range []float32{
		154.4, recortar - 202, recortar - 61, // comprimir; la caja y cuáles
		recortar + 310, recortar + 310, recortar + 371, // los escaneos
		recortar + 569, recortar + 569, recortar + 630, recortar + 691, recortar + 752, // el tamaño
		reconocer,
	} {
		cerca(t, "el selector y", absoluta(selectores[i]).Y, y)
	}
	for i, y := range []float32{
		recortar - 141, recortar - 60, recortar + 372, recortar + 691, recortar + 753, reconocer + 81, reconocer + 378,
	} {
		cerca(t, "el campo y", absoluta(entradas[i]).Y, y)
	}
	casiTexto(t, "el idioma ancho", entradas[6].Size().Width, 554.188)
	acc := accionesDe(objs)
	for _, b := range []struct {
		texto       string
		x, y, ancho float32
	}{
		{"Comprimir", 305, 243.4, 82.203},
		{"Recortar", 305, recortar, 72.26563},
		{"Restablecer", 752.875, recortar, 90.25},
		{"Cambiar el tamaño", 305, recortar + 813, 127.64},
		{"Pasar a grises", 305, recortar + 141, 100.3125},
		{"Reconocer texto", 305, reconocer + 141, 113.359},
		{"Comprobar", 305, reconocer + 296, 86.438},
		{"Declarar PDF/A", 867.188, reconocer + 376, 107.812},
	} {
		a := acc[b.texto]
		if len(a) != 1 {
			t.Errorf("no está «%s»", b.texto)
			continue
		}
		casiTexto(t, b.texto+" x", absoluta(a[0]).X, b.x)
		cerca(t, b.texto+" y", absoluta(a[0]).Y, b.y)
		casiTexto(t, b.texto+" ancho", a[0].Size().Width, b.ancho)
	}
}

// TestHerramientasMandaLoDeLaWeb: los idiomas que se ofrecen, las páginas del OCR solo
// si se escriben, y los nombres de las imágenes con sus ceros.
func TestHerramientasMandaLoDeLaWeb(t *testing.T) {
	for locale, quiero := range map[i18n.Locale][]string{
		"es": {"spa+eng", "ell+eng", "spa", "ell", "eng"},
		"el": {"ell+eng", "spa+eng", "ell", "spa", "eng"},
		"en": {"eng", "spa", "ell", "spa+eng", "ell+eng"},
		"pl": {"spa+eng", "ell+eng", "spa", "ell", "eng"}, // el suyo no está instalado
	} {
		if got := opcionesDeIdioma([]string{"spa", "ell", "eng", "osd"}, locale); !slices.Equal(got, quiero) {
			t.Errorf("en %s se ofrecen %v, no %v", locale, got, quiero)
		}
	}
	for _, l := range i18n.Locales {
		if n := nombreDeIdioma(idiomaOCR[l]); n != i18n.Names[l] {
			t.Errorf("el idioma %s del reconocedor se llama %q", l, n)
		}
	}
	if nombreDeIdioma("spa+eng") != "Español + English" {
		t.Error("el par se nombra en su lengua")
	}
	d, w := herramientasDePrueba(t, nil)
	defer w.Close()
	if c := d.cambioOCR(); !maps.Equal(c.Campos, map[string]string{"idiomas": "spa+eng"}) || c.Op != "reconocer-texto" {
		t.Errorf("sin páginas, OCR manda %+v", c)
	}
	d.paginasOCR.PonerTexto(" 26-50 ")
	if c := d.cambioOCR(); c.Campos["paginas"] != "26-50" {
		t.Errorf("con páginas, OCR manda %+v", c)
	} // Sin páginas sin texto, lo reconocido aquí se rehace: la capa nueva sustituye a la
	// anterior. Lo escrito a mano manda.
	d.ocr = &EstadoOCR{PaginasReconocidas: []int{0, 2}, Total: 3, Disponible: true, Idiomas: []string{"spa", "eng"}}
	if c := d.cambioOCR(); c.Campos["paginas"] != "26-50" {
		t.Errorf("con páginas escritas, rehacer manda %+v", c)
	}
	d.paginasOCR.PonerTexto("")
	if c := d.cambioOCR(); c.Campos["paginas"] != "1,3" {
		t.Errorf("rehacer manda %+v", c)
	}
	d.ocr = nil

	if got := nombreDePagina("contrato", 7, 120, "jpeg"); got != "contrato-007.jpeg" {
		t.Errorf("nombreDePagina = %q", got)
	}
}

// Una copia PDF/A se ofrece si se puede hacer, aunque el documento todavía no cumpla, y lo que
// se resuelve al hacerla va marcado.
func TestQueSeDiceDeUnDocumentoParaArchivo(t *testing.T) {
	fuente := IncumplimientoArchivo{Codigo: "fuenteSinIncrustar", Detalle: "Arial", Arreglable: true}
	for _, c := range []struct {
		inf           InformeArchivo
		dice, detalle string
		ofrece        bool
	}{
		{InformeArchivo{CumplePDFA: true, SePuede: true}, "Este documento se puede declarar PDF/A.", "", true},
		{
			InformeArchivo{SePuede: true, Problemas: []IncumplimientoArchivo{fuente}},
			"Se puede guardar una copia PDF/A. Lo marcado con ✓ se resuelve al hacerla:",
			"✓ Estas tipografías no van dentro del fichero: la copia llevará letras parecidas, como las que se ven aquí (Arial)", true,
		},
		{InformeArchivo{Problemas: []IncumplimientoArchivo{fuente, {Codigo: "cifrado"}}}, "Este documento todavía no se puede declarar PDF/A.", "• Está protegido con contraseña", false},
		{
			InformeArchivo{Problemas: []IncumplimientoArchivo{{Codigo: "fuenteSinIncrustar", Detalle: "Wingdings"}}},
			"Este documento todavía no se puede declarar PDF/A.",
			"• Estas tipografías no van dentro del fichero (Wingdings)", false,
		},
	} {
		_, w := herramientasDePrueba(t, &c.inf)
		var objs []fyne.CanvasObject
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) { objs = append(objs, o) })
		if !dice(objs, c.dice) || c.detalle != "" && !dice(objs, c.detalle) {
			t.Errorf("con %+v no dice «%s» y «%s»", c.inf, c.dice, c.detalle)
		}
		if ofrece := len(accionesDe(objs)["Declarar PDF/A"]) > 0; ofrece != c.ofrece {
			t.Errorf("con %+v, la copia se ofrece: %v", c.inf, ofrece)
		}
		w.Close()
	}
}

// TestFirmarSeColocaComoEnLaWeb: Paneles.tsx real en Chromium, CSS1Compat,
// Figtree cargada y raíz de 16 px. Pestañas de 24 px; canvas de 510×158,625 por
// width=480/height=148 con borde; la página ocupa w-16 (64 px). Aplicar sigue
// desactivado mientras no haya firma.
//
// Desde CERT-03 debajo va «Posición» (`PosicionDeFirma`): leyenda de 16 + `mb-1.5`, la
// rejilla de 2×2 a `gap-1` y la miniatura `w-20` de un A4 (80×113,203 en Chromium), a
// `gap-3` de la fila de las casillas. El diálogo crece 147,203 y, centrado, sube la
// mitad: lo de arriba se midió antes y se corrige con la cuenta de Chromium.
func TestFirmarSeColocaComoEnLaWeb(t *testing.T) {
	_, w, objs := dialogoDePrueba(t, DialogoFirmar)
	defer w.Close()
	acc := accionesDe(objs)
	for _, b := range []struct {
		texto    string
		x, ancho float32
	}{{"A mano", 385, 61.34375}, {"Desde imagen", 450.656, 96.78125}, {"Con certificado", 552.422, 104.15625}, {"Con mi aplicación oficial", 659.28125, 151.65625}} {
		a := acc[b.texto]
		if len(a) != 1 {
			t.Fatalf("no está la pestaña «%s»", b.texto)
		}
		casiTexto(t, b.texto+" x", absoluta(a[0]).X, b.x)
		cerca(t, b.texto+" y", absoluta(a[0]).Y, 149.58594) // con el pie, el panel sube 5,5
		cerca(t, b.texto+" alto", a[0].Size().Height, 24)
	}
	l, ok := primero[*lienzoFirma](objs)
	if !ok {
		t.Fatal("no está el lienzo")
	}
	cerca(t, "el lienzo y", absoluta(l).Y, 218.58594)
	cerca(t, "el lienzo ancho", l.Size().Width, 510)
	cerca(t, "el lienzo alto", l.Size().Height, 158.625)
	cerca(t, "«Borrar» y", absoluta(acc["Borrar y volver a empezar"][0]).Y, 385.21094)
	var pagina *ui.Entrada
	var casillas []*casillaNativa
	for _, o := range objs {
		switch x := o.(type) {
		case *ui.Entrada:
			if x.Texto() == "1" {
				pagina = x
			}
		case *casillaNativa:
			casillas = append(casillas, x)
		}
	}
	if pagina == nil || len(casillas) != 2 {
		t.Fatalf("la fila del recuadro no está: página %v, %d casillas", pagina != nil, len(casillas))
	}
	// 828,453 con «Firmar en todas las páginas»; el rótulo de ahora es 16,8 más estrecho en Chromium.
	casiTexto(t, "la página x", absoluta(pagina).X, 811.7)
	cerca(t, "la página y", absoluta(pagina).Y, 413.21094)
	cerca(t, "la página ancho", pagina.Size().Width, 64)
	casiTexto(t, "la segunda casilla x", absoluta(casillas[1]).X, 574.906)
	cerca(t, "la primera casilla y", absoluta(casillas[0]).Y, 418.21094)
	selectorDePosicionComoLaWeb(t, objs, absoluta(pagina).Y+pagina.Size().Height+tema.Espacio(3), 385, 207, 32)
	ap := botonesDe(objs)["Aplicar"]
	cerca(t, "«Aplicar» y", absoluta(ap).Y, 667.41406)
	if !ap.Inerte {
		t.Error("sin firma, «Aplicar» tiene que estar apagado")
	}
}

// TestFirmarMandaLoDeLaWeb: a mano, los trazos llevados a la página con el eje vertical
// al derecho; sin recuadro, el rectángulo a cero; con un .p12, el fichero y su clave.
func TestFirmarMandaLoDeLaWeb(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoFirmar)
	defer w.Close()
	d := nuevoDialogoFirmar(p.dialogo)
	if d.listo() {
		t.Error("sin trazos no hay nada que firmar")
	}
	d.lienzo.trazos = [][][2]float64{{{0, 0}, {480, 148}}}
	if !d.listo() {
		t.Error("con un trazo de dos puntos se puede firmar")
	}
	c := d.cambio()
	datos, _ := c.Datos.(map[string]any)
	trazos, _ := datos["trazos"].([][][2]float64)
	if c.Op != "firmar" || len(trazos) != 1 || trazos[0][0] != [2]float64{56, 130} || trazos[0][1] != [2]float64{296, 56} {
		t.Errorf("a mano se manda %+v", c)
	}
	if datos["rect"] != (Rect{56, 56, 296, 130}) || datos["pagina"] != 0 || datos["grosor"] != 1.6 {
		t.Errorf("los datos son %+v", datos)
	}
	d.visible = false
	if datos, _ = d.cambio().Datos.(map[string]any); datos["rect"] != [4]float64{} {
		t.Errorf("sin recuadro el rectángulo es %v", datos["rect"])
	}
	d.modo, d.visible = "certificado", true
	d.pkcs12 = ficheroElegido{nombre: "yo.p12", datos: []byte("P12")}
	d.claveP12.PonerTexto("secreta")
	c = d.cambio()
	if c.Op != "firmar-certificado" || len(c.Partes) != 1 || c.Partes[0].Campo != "pkcs12" || c.Campos["clave_p12"] != "secreta" {
		t.Errorf("con certificado se manda %+v", c)
	}
	if datos, _ = c.Datos.(map[string]any); datos["Rect"] != (Rect{56, 56, 296, 130}) || datos["Bloquear"] != false {
		t.Errorf("los datos del certificado son %+v", datos)
	}
}

// TestLosBotonesDelDialogoVanSobreSuPanel: en oscuro el panel del Modal
// (`surface-raised`) no es la superficie de los paneles (`surface`). Una opción
// con borde y sin fondo, como «Eliminar» en Organizar, deja ver el panel; pintada con la
// superficie salía más oscura que en la web.
func TestLosBotonesDelDialogoVanSobreSuPanel(t *testing.T) {
	tema.Elegir("oscuro")
	defer tema.Elegir("")
	_, w, objs := dialogoDePrueba(t, DialogoOrganizar)
	defer w.Close()
	e := accionesDe(objs)["Eliminar"]
	if len(e) != 1 {
		t.Fatal("no está «Eliminar»")
	}
	caja := test.WidgetRenderer(e[0]).(*accionRenderer).caja.Objetos()
	if got, quiero := caja[1].(*canvas.Rectangle).FillColor, tema.Color("surface-raised", tema.Oscuro); got != quiero {
		t.Errorf("«Eliminar» se pinta %v; el panel del diálogo es %v", got, quiero)
	}
}

// TestFirmarAlEstrechoEsElDeLaWeb: Paneles.tsx real en Chromium a 360×740, con
// Figtree cargada y raíz de 16 px. Desde el 2026-10-15 el diálogo del teléfono es la
// hoja: 360 de ancho, sin filetes a los lados y cuerpo de 312, apoyada abajo. Las
// casillas envuelven en tres líneas (48 px); el canvas conserva width=480/height=148,
// incluido su borde: 312×97,578.
//
// Las pestañas, desde el 2026-12-20, son la tira que se desliza (`PestanasDeModo`, con
// `shrink-0 whitespace-nowrap`): miden 24, cada una con el ancho de su rótulo como en
// escritorio, y «Con mi aplicación oficial» asoma por la derecha. Antes encogían y
// partían el rótulo en dos o tres líneas (56 px; «A / mano»): todo lo de debajo sube los
// 32 de diferencia sobre lo medido en Chromium (el lienzo, de 231 a 199).
//
// Con «Posición» debajo (147,203 más), la hoja apoyada abajo sube eso entero. Las
// opciones bajan al suelo táctil, `max(44px,2.75rem)`, en columnas de 108. La quinta,
// «Dibujar en la página», va a lo ancho debajo (44 + 4): la rejilla pasa de 92 a 140, más
// alta que la miniatura, y la hoja sube los 19,219 que le quedaban hasta su alto máximo.
func TestFirmarAlEstrechoEsElDeLaWeb(t *testing.T) {
	_, w, objs := dialogoA(t, DialogoFirmar, fyne.NewSize(360, 740))
	defer w.Close()
	acc := accionesDe(objs)
	for _, b := range []struct {
		texto    string
		x, ancho float32
	}{{"A mano", 24, 61.65625}, {"Desde imagen", 89.65625, 97.76563}, {"Con certificado", 191.42188, 102.90625}, {"Con mi aplicación oficial", 298.32813, 152.89063}} {
		a := acc[b.texto]
		if len(a) != 1 {
			t.Fatalf("no está la pestaña «%s»", b.texto)
		}
		casiTexto(t, b.texto+" x", absoluta(a[0]).X, b.x)
		casiTexto(t, b.texto+" ancho", a[0].Size().Width, b.ancho)
		cerca(t, b.texto+" y", absoluta(a[0]).Y, 113.99999) // con el pie y «Dibujar en la página», la hoja llega arriba
		cerca(t, b.texto+" alto", a[0].Size().Height, 24)
	}
	l, ok := primero[*lienzoFirma](objs)
	if !ok {
		t.Fatal("no está el lienzo")
	}
	cerca(t, "el lienzo y", absoluta(l).Y, 231-32)
	// A 360 la hoja va a todo el ancho y sin filetes a los lados: el px-6 deja 312.
	cerca(t, "el lienzo ancho", l.Size().Width, 312)
	casiTexto(t, "el lienzo alto", l.Size().Height, 97.57813)
	var casillas []*casillaNativa
	var pagina *ui.Entrada
	for _, o := range objs {
		switch x := o.(type) {
		case *casillaNativa:
			casillas = append(casillas, x)
		case *ui.Entrada:
			if x.Texto() == "1" {
				pagina = x
			}
		}
	}
	if len(casillas) != 2 || pagina == nil {
		t.Fatalf("la fila del recuadro no está: %d casillas, página %v", len(casillas), pagina != nil)
	}
	// Por debajo de `sm` las casillas y la página van una debajo de otra (`max-sm:flex-col
	// gap-2`), cada una en un renglón: en fila eran tres columnas con el rótulo partido en
	// tres (auditoría del 2026-11-24).
	y := absoluta(casillas[0]).Y
	cerca(t, "la primera casilla y", y, 364.57813-32)
	for i, c := range casillas {
		casiTexto(t, "la casilla x", absoluta(c).X, 24)
		cerca(t, "la casilla y", absoluta(c).Y, y)
		if alto := c.Size().Height; alto > tema.TextoXS.Linea+1 {
			t.Errorf("la casilla %d mide %v de alto: su rótulo se parte", i, alto)
		}
		y += c.Size().Height + tema.Espacio(2)
	}
	if absoluta(pagina).X <= 24 || absoluta(pagina).Y < y-tema.Espacio(2) {
		t.Errorf("«En la página» está en %v; va en su renglón, bajo las casillas (y ≥ %v)", absoluta(pagina), y-tema.Espacio(2))
	}
	fin := absoluta(pagina).Y + pagina.Size().Height
	selectorDePosicionComoLaWeb(t, objs, fin+tema.Espacio(3), 24, 108, 44)
}

// selectorDePosicionComoLaWeb mide `PosicionDeFirma` contra Chromium: el fieldset
// empieza en `arriba` (en x `izq`); la leyenda y su `mb-1.5` son 22; las opciones van en
// dos columnas de `col` a `gap-1`, de `alto` cada una; y la miniatura de 80×113,203 a
// `gap-3` de la rejilla, arriba del todo de la fila.
func selectorDePosicionComoLaWeb(t *testing.T, objs []fyne.CanvasObject, arriba, izq, col, alto float32) {
	t.Helper()
	ops := posicionesDe(objs)
	if len(ops) != 4 {
		t.Fatalf("hay %d posiciones", len(ops))
	}
	y := arriba + 22
	for i, o := range ops {
		x := izq + float32(i%2)*(col+4)
		cerca(t, o.Texto+" x", absoluta(o).X, x)
		cerca(t, o.Texto+" y", absoluta(o).Y, y+float32(i/2)*(alto+4))
		cerca(t, o.Texto+" ancho", o.Size().Width, col)
		cerca(t, o.Texto+" alto", o.Size().Height, alto)
	}
	m, ok := primero[*miniaturaFirma](objs)
	if !ok {
		t.Fatal("no está la miniatura")
	}
	cerca(t, "la miniatura x", absoluta(m).X, izq+2*col+4+12)
	cerca(t, "la miniatura y", absoluta(m).Y, y)
	cerca(t, "la miniatura ancho", m.Size().Width, 80)
	casiTexto(t, "la miniatura alto", m.Size().Height, 113.20313)
	// El recuadro de siempre, [56 56 296 130] en un A4, sobre los 78×111,2 de dentro.
	pos, tam := m.cajaRecuadro()
	interior := m.Size().Height - 2
	casiTexto(t, "el recuadro x", pos.X, 1+78*56/595.0)
	casiTexto(t, "el recuadro y", pos.Y, 1+interior*712/842)
	casiTexto(t, "el recuadro ancho", tam.Width, 78*240/595.0)
	casiTexto(t, "el recuadro alto", tam.Height, interior*74/842)
}

// TestLosDialogosAlEstrechoSonLosDeLaWeb: Paneles.tsx real en Chromium a 360×740,
// CSS1Compat, Figtree cargada y raíz de 16 px, medido otra vez el 2026-10-15 con la hoja
// del teléfono (360 de ancho, cuerpo de 312, apoyada abajo): Organizar usa dos columnas
// de 152 —cada fila de más, la última del 2026-12-24, sube las otras 38—, y desde el
// 2026-12-24 el campo de las páginas comparte la fila con «Cuáles»;
// Proteger envuelve los permisos en dos filas; Comparar conserva la altura de 32
// y Herramientas se mide desde el borde del Modal.
func TestLosDialogosAlEstrechoSonLosDeLaWeb(t *testing.T) {
	movil := fyne.NewSize(360, 740)
	t.Run("organizar", func(t *testing.T) {
		_, w, objs := dialogoA(t, DialogoOrganizar, movil)
		defer w.Close()
		acc := accionesDe(objs)
		for _, b := range []struct {
			texto string
			x, y  float32
		}{{"Extraer", 24, 340}, {"Eliminar", 184, 340}, {"Girar", 24, 378}, {"Invertir el orden", 184, 378}, {"Combinar", 24, 416}, {"Reemplazar", 24, 454}} {
			a := acc[b.texto][0]
			cerca(t, b.texto+" x", absoluta(a).X, b.x)
			cerca(t, b.texto+" y", absoluta(a).Y, b.y)
			cerca(t, b.texto+" ancho", a.Size().Width, 152)
		}
		e, _ := primero[*ui.Entrada](objs)
		cerca(t, "el campo y", absoluta(e).Y, 517)
		cerca(t, "el campo ancho", e.Size().Width, 152)
		// El pie de la hoja: «Cancelar | Aplicar» a partes iguales, 152×44.
		ap := botonesDe(objs)["Aplicar"]
		casiTexto(t, "«Aplicar» x", absoluta(ap).X, 184)
		cerca(t, "«Aplicar» y", absoluta(ap).Y, 676)
		cerca(t, "«Aplicar» ancho", ap.Size().Width, 152)
	})
	t.Run("proteger", func(t *testing.T) {
		_, w, objs := dialogoA(t, DialogoProteger, movil)
		defer w.Close()
		var casillas []*casillaNativa
		for _, o := range objs {
			if c, ok := o.(*casillaNativa); ok {
				casillas = append(casillas, c)
			}
		}
		if len(casillas) != 7 { // los seis permisos y la de enseñar el título
			t.Fatalf("hay %d casillas", len(casillas))
		}
		// +45 desde el 2026-12-06: la tira de modos de arriba (ver TestProtegerSeColocaComoEnLaWeb).
		for i, c := range []struct{ x, y float32 }{{24, 343}, {98.5, 343}, {190.859, 343}, {249.734, 343}, {24, 367}, {160.531, 367}} {
			casiTexto(t, "el permiso x", absoluta(casillas[i]).X, c.x)
			cerca(t, "el permiso y", absoluta(casillas[i]).Y, c.y)
		}
	})
	t.Run("herramientas", func(t *testing.T) {
		_, w, objs := dialogoA(t, DialogoHerramientas, movil)
		defer w.Close()
		// Sin páginas dibujadas ni reconocimiento, el diálogo es más corto que el de la
		// web y no llega al tope: se mide desde su borde, con el mismo CSS del formulario.
		s, _ := primero[*ui.Selector](objs)
		d, _ := primero[*ui.Dialogo](objs)
		cerca(t, "el primer select x", absoluta(s).X, 24)
		cerca(t, "el primer select desde el borde", absoluta(s).Y-absoluta(d).Y, 100)
		cerca(t, "el primer select ancho", s.Size().Width, 312)
	})
}

// TestIntroEnviaElDialogo: Intro en un campo de una línea es el `onSubmit` del `<form>`
// de la web. El de páginas de Organizar lo lleva puesto; en un cuerpo cualquiera llega a
// los campos anidados y deja en paz el que ya atiende Intro.
func TestIntroEnviaElDialogo(t *testing.T) {
	_, w, objs := dialogoDePrueba(t, DialogoOrganizar)
	defer w.Close()
	if e, ok := primero[*ui.Entrada](objs); !ok || e.AlTeclear == nil {
		t.Fatal("el campo de páginas de Organizar no envía con Intro")
	}

	enviado := 0
	suelto, propio := ui.NuevaEntrada(""), ui.NuevaEntrada("")
	propio.AlTeclear = func(*fyne.KeyEvent) bool { return true }
	conIntro(container.NewVBox(container.NewHBox(suelto), propio), func() { enviado++ })
	intro := &fyne.KeyEvent{Name: fyne.KeyReturn}
	if !suelto.AlTeclear(intro) || enviado != 1 {
		t.Errorf("Intro en un campo anidado envía %d veces", enviado)
	}
	if suelto.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyA}) || enviado != 1 {
		t.Error("otra tecla también envía")
	}
	propio.AlTeclear(intro)
	if enviado != 1 {
		t.Error("se ha pisado el Intro de un campo que ya lo atendía")
	}
}

// Herramientas real, Paneles.tsx, Chromium/Figtree y rem16 (2026-10-04): el
// rótulo de márgenes ocupa32px a278 y16px a670. No impone su ancho natural290px
// a los selectores del resto de secciones. Oráculo: herramientas-360/1280.json. Desde el
// 2026-10-15 el teléfono lleva la hoja a todo el ancho: a 312 el rótulo cabe en una
// línea (medido otra vez en Chromium).
func TestElRotuloDeMargenesSeReparteSinEnsancharHerramientas(t *testing.T) {
	for _, c := range []struct {
		ventana     fyne.Size
		ancho, alto float32
	}{
		{fyne.NewSize(360, 740), 312, 16}, {fyne.NewSize(1280, 800), 670, 16},
	} {
		p, w, objs := dialogoA(t, DialogoHerramientas, c.ventana)
		var rotulo *ui.Parrafo
		for _, o := range objs {
			if x, ok := o.(*ui.Parrafo); ok && x.Texto == p.t("pdf.tools.crop.margins") {
				rotulo = x
				break
			}
		}
		if rotulo == nil {
			w.Close()
			t.Fatal("falta el párrafo del rótulo de márgenes")
		}
		cerca(t, "ancho del rótulo de márgenes", rotulo.Size().Width, c.ancho)
		cerca(t, "alto del rótulo de márgenes", rotulo.Size().Height, c.alto)
		s, ok := primero[*ui.Selector](objs)
		if !ok {
			w.Close()
			t.Fatal("falta el selector de compresión")
		}
		cerca(t, "selector de otra sección", s.Size().Width, c.ancho)
		w.Close()
	}
}

// En alemán «Invertir el orden» no cabe en su casilla: va en dos renglones, y las de su fila con él.
func TestUnaOpcionLargaVaEnDosRenglones(t *testing.T) {
	test.NewTempApp(t)
	fila := opcionesDeRadio([]string{"Drehen", "Reihenfolge umkehren", "Einfügen"}, 0, 2, 251, func(int) {})
	fila.Resize(fila.MinSize())
	casillas := fila.(*fyne.Container).Objects
	for i, alto := range []float32{46, 46, 30} {
		cerca(t, "el alto", casillas[i].Size().Height, alto)
	}
	if hay := lineasAccion(casillas[1].(*Accion)); !slices.Equal(hay, []string{"Reihenfolge", "umkehren"}) {
		t.Errorf("se parte en %q", hay)
	}
}
