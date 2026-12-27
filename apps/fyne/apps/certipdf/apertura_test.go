// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// conApertura es ese PDF, que pide abrirse así.
func conApertura(t *testing.T, datos []byte, v motor.VistaInicial, titulo string) []byte {
	t.Helper()
	doc, err := motor.LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	if datos, err = motor.CambiarVistaInicialPDF(doc, v); err != nil {
		t.Fatal(err)
	}
	if titulo == "" {
		return datos
	}
	if doc, err = motor.LeerPDF(datos); err != nil {
		t.Fatal(err)
	}
	if datos, _, err = motor.EditarMetadatosPDF(doc, motor.Metadatos{Titulo: &titulo}); err != nil {
		t.Fatal(err)
	}
	return datos
}

func TestSeAbreComoPideElDocumento(t *testing.T) {
	var titulos []string
	datos := conApertura(t, paginasDeTexto(6, "texto"),
		motor.VistaInicial{Pagina: 3, Zoom: "150", Disposicion: "dos-continua", Panel: "marcadores", Titulo: true}, "Acta de la junta")
	a := memoriaDePrueba{}
	p, _, _ := abrirDeVerdad(t, datos, func(p *Pantalla) {
		p.Almacen = a
		p.AlTitulo = func(n string) { titulos = append(titulos, n) }
	})
	if p.PaginaActual != 4 || p.Ajuste != AjusteLibre || p.Zoom != zoomDe(150) || !p.DosPaginas || p.panel.Abierto() != PanelIndice {
		t.Errorf("se abre en la %d, ajuste %v al %g, dos páginas %v, panel %v", p.PaginaActual, p.Ajuste, p.Zoom, p.DosPaginas, p.panel.Abierto())
	}
	if y := p.arriba(4) - margenIrA; p.desplazar.Offset.Y != y {
		t.Errorf("está a %g y la página 4 empieza en %g", p.desplazar.Offset.Y, y)
	}
	if !slices.Equal(titulos, []string{"Acta de la junta"}) {
		t.Errorf("la ventana se llama %q", titulos)
	}
	p.apuntarSitio()
	if len(a) != 0 {
		t.Errorf("abrirlo no es haberlo leído, y se apunta %v", a)
	}
	// Lo que se dejó a medias gana; la disposición y el panel no se apuntan, y son los suyos.
	p.irSinApuntar(2)
	p.PonerAjuste(AjusteAncho)
	p.apuntarSitio()
	p.Abrir(p.doc)
	abierto(t, p)
	if p.PaginaActual != 2 || p.Ajuste != AjusteAncho || !p.DosPaginas || p.panel.Abierto() != PanelIndice {
		t.Errorf("al volver está en la %d, ajuste %v, dos páginas %v, panel %v", p.PaginaActual, p.Ajuste, p.DosPaginas, p.panel.Abierto())
	}
}

func TestLoQueSeEntiendeDeLaVistaInicial(t *testing.T) {
	c := documentoDePrueba()
	p, _ := pantallaConDocumento(t, c, PanelPaginas)
	for zoom, quiere := range map[string]sitio{
		"":       {Ajuste: "ancho", Zoom: p.Zoom},
		"ancho":  {Ajuste: "ancho", Zoom: p.Zoom},
		"pagina": {Ajuste: "pagina", Zoom: p.Zoom},
		"75":     {Ajuste: "libre", Zoom: 1},
		"6400":   {Ajuste: "libre", Zoom: zoomMaximo},
		"10000":  {Ajuste: "libre", Zoom: zoomMaximo},
		"8":      {Ajuste: "libre", Zoom: zoomMinimo},
	} {
		c.Apertura = &motor.VistaInicial{Zoom: zoom, Pagina: 1}
		quiere.Pagina = 2
		if got := p.sitioQuePide(); got != quiere {
			t.Errorf("%q se abre en %+v; quería %+v", zoom, got, quiere)
		}
	}
	for panel, quiere := range map[string]PanelActivo{
		"": PanelPaginas, "ninguno": PanelPaginas, "completa": PanelPaginas, "miniaturas": PanelPaginas,
		"adjuntos": PanelAdjuntos, "capas": PanelEditar,
	} {
		if got := panelQuePide(&Contenido{Apertura: &motor.VistaInicial{Panel: panel}}); got != quiere {
			t.Errorf("con %q se abre el %v", panel, got)
		}
	}
	// Sin título que enseñar, o sin pedirlo, el nombre del fichero.
	var dicho string
	p.doc = &Documento{fichero: api.File{Name: "a.pdf"}}
	p.AlTitulo = func(n string) { dicho = n }
	for _, x := range []struct {
		v      *motor.VistaInicial
		titulo string
	}{{nil, "Acta"}, {&motor.VistaInicial{}, "Acta"}, {&motor.VistaInicial{Titulo: true}, ""}} {
		dicho = ""
		c.Apertura, c.Huella.Titulo = x.v, x.titulo
		p.avisarTitulo()
		if dicho != "a.pdf" {
			t.Errorf("con %+v y %q la ventana se llama %q", x.v, x.titulo, dicho)
		}
	}
}

// encima son los objetos del diálogo que se ve.
func encima(w fyne.Window) (objs []fyne.CanvasObject) {
	if capa := w.Canvas().Overlays().Top(); capa != nil {
		todos(capa, func(o fyne.CanvasObject) { objs = append(objs, o) })
	}
	return objs
}

func TestComoSeAbreSeCambiaEnLasPropiedades(t *testing.T) {
	p, d, w := abrirDeVerdad(t, conApertura(t, paginasDeTexto(6, "texto"), motor.VistaInicial{Pagina: 2, Zoom: "130"}, ""))
	p.abrirDialogo(DialogoProteger)
	dlg := nuevoDialogoProteger(p.dialogo)
	f := dlg.apertura
	p.dialogo.pintar = dlg.vista
	p.dialogo.rehacer()
	objs := encima(w)
	if dice(objs, p.t("pdf.initial.other")) {
		t.Error("se avisa de una acción que no lleva")
	}
	zoom := selectorLlamado(t, objs, "Zoom")
	// Su zoom no es de los de la lista, y no se pierde.
	if s := zoom.Opciones[zoom.Elegida]; s != "130 %" || !slices.Contains(zoom.Opciones, "Tamaño real") {
		t.Errorf("el zoom dice %q de %q", s, zoom.Opciones)
	}
	if s := selectorLlamado(t, objs, "Panel abierto"); s.Opciones[s.Elegida] != "Lo decide el lector" {
		t.Errorf("el panel dice %q", s.Opciones[s.Elegida])
	}
	if f.pagina.Texto() != "3" {
		t.Errorf("la página dice %q", f.pagina.Texto())
	}
	for _, mal := range []string{"0", "7", "x"} {
		f.pagina.PonerTexto(mal)
		f.guardar()
		if p.Trabajando {
			t.Fatalf("se guarda la página %q", mal)
		}
	}
	f.pagina.PonerTexto("5")
	selectorLlamado(t, objs, "Disposición").AlElegir(5)
	selectorLlamado(t, objs, "Panel abierto").AlElegir(2)
	zoom.AlElegir(0)
	for _, c := range casillasDe(objs) {
		if c.rotulo == "Enseñar el título en vez del nombre del fichero" {
			c.AlPulsar()
		}
	}
	accionesDe(objs)["Guardar cómo se abre"][0].AlPulsar()
	hasta(t, func() bool { return d.versiones("opaco-1") == 2 && !p.Trabajando })
	_, doc := d.ultimo(t)
	if got, want := doc.VistaInicial(), (motor.VistaInicial{Pagina: 4, Disposicion: "dos-portada", Panel: "marcadores", Titulo: true}); got != want {
		t.Errorf("queda %+v; quería %+v", got, want)
	}
	if p.dialogo != nil || p.Aviso != "Guardado: así se abrirá el documento" || len(d.nombres()) != 1 {
		t.Errorf("al acabar dice %q, con %v", p.Aviso, d.nombres())
	}
}

// Una acción que no es ir a una página se avisa.
func TestSeAvisaDeOtraAccionAlAbrir(t *testing.T) {
	datos := strings.Replace(string(paginasDeTexto(1, "texto")), "/Type /Catalog", "/Type /Catalog /OpenAction << /S /JavaScript /JS (x) >>", 1)
	p, _, w := abrirDeVerdad(t, []byte(datos))
	if p.Contenido.Apertura == nil || !p.Contenido.Apertura.OtraAccion {
		t.Fatalf("el motor dice %+v", p.Contenido.Apertura)
	}
	p.abrirDialogo(DialogoProteger)
	if !dice(encima(w), p.t("pdf.initial.other")) {
		t.Error("no se avisa")
	}
}

// ---- Lo que ocupa ----

func TestEnQueSeVaElEspacioYCuantoSeAhorra(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(3, strings.Repeat("texto ", 200)))
	p.abrirDialogo(DialogoHerramientas)
	h := nuevoDialogoHerramientas(p.dialogo)
	p.dialogo.pintar = h.vista
	hasta(t, func() bool { return h.espacio != nil })
	h.espacio = &motor.EspacioDelDocumento{Total: 4096, Imagenes: 3072, Contenido: 512, Otros: 512}
	p.dialogo.rehacer()
	objs := encima(w)
	for _, x := range []string{"En qué se va el espacio · 4,0 KB", "Imágenes", "3,0 KB · 75 %", "Fuentes", "0 B · 0 %", "Adjuntos", "512 B · 12,5 %"} {
		if !dice(objs, strings.ReplaceAll(x, " %", "\u00a0%")) {
			t.Errorf("no dice %q", x)
		}
	}
	accionesDe(objs)["Comprimir"][0].AlPulsar()
	hasta(t, func() bool { return len(d.nombres()) == 2 && !p.Trabajando })
	if !strings.HasPrefix(p.Aviso, "Ocupa ") || !strings.Contains(p.Aviso, "\u00a0% menos · Guardado como «") {
		t.Errorf("al comprimir dice %q", p.Aviso)
	}
	for ahorro, quiere := range map[string]string{
		"37": "Ocupa 2,0 KB, un 37\u00a0% menos", "0": "Ya ocupaba lo menos posible", "": "",
	} {
		c := http.Header{}
		if ahorro != "" {
			c.Set("X-Sytue-Ahorro", ahorro)
			c.Set("X-Sytue-Bytes-Despues", "2048")
		}
		if got := p.avisoDe("comprimir", api.PDFAplicado{Cabecera: c}, ""); got != quiere {
			t.Errorf("con %q se dice %q", ahorro, got)
		}
	}
}
