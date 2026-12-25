// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// El resumen de comentarios sale en otro fichero, en español, y el documento se queda igual.
func TestElResumenDeComentariosSaleEnOtroPDF(t *testing.T) {
	doc, err := motor.LeerPDF(paginasDeTexto(2, "texto"))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := motor.AnadirAnotacionesPDF(doc, []motor.Anotacion{
		{Tipo: motor.AnotNota, Rect: [4]float64{10, 170, 30, 190}, Texto: "Falta la fecha", Autor: "Ana", Pagina: 1},
		{Tipo: motor.AnotRectangulo, Rect: [4]float64{40, 170, 90, 190}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc, err = motor.LeerPDF(datos); err != nil {
		t.Fatal(err)
	}
	if datos, err = motor.MarcarComentarioPDF(doc, 1, "Accepted", "Luis"); err != nil {
		t.Fatal(err)
	}
	p, d, w := abrirDeVerdad(t, datos)
	objetos := func(raiz fyne.CanvasObject) (objs []fyne.CanvasObject) {
		todos(raiz, func(o fyne.CanvasObject) { objs = append(objs, o) })
		return objs
	}
	p.barra.Elegir(PestOrganizar)
	accionesDe(objetos(w.Content()))["Comentarios y texto marcado"][0].AlPulsar()
	a := p.dialogo
	pulsarDelPie(t, a)
	nombre, r := guardadoCon(t, p, d, 2)
	texto, err := r.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	texto = strings.Join(strings.Fields(texto), " ")
	if nombre != "Contrato (comentarios).pdf" || r.NumPaginas() != 1 {
		t.Errorf("%s, de %d páginas", nombre, r.NumPaginas())
	}
	for _, x := range []string{"Comentarios de Contrato", "Página 1 1 Sin firmar Rectángulo", "Página 2 2 Ana Comentario", "Falta la fecha", "Aceptado"} {
		if !strings.Contains(texto, x) {
			t.Errorf("no dice %q:\n%s", x, texto)
		}
	}

	a = abrirElDeVista(t, p, DialogoResumen)
	v := nuevoDialogoResumen(a)
	v.que, v.grupo = resumenPaginas, 3
	a.pintar = v.vista
	a.rehacer()
	if s := selectorDe(t, a, p.t("pdf.report.what")); s.Valor() != p.t("pdf.report.pages") {
		t.Errorf("no se ve qué lleva: %q", s.Valor())
	}
	if s := selectorDe(t, a, "Agrupar por"); s.Valor() != "Tipo" {
		t.Error("no se ve por qué se agrupa")
	}
	pulsarDelPie(t, a)
	if _, r = guardadoCon(t, p, d, 3); r.NumPaginas() != 2 || !strings.Contains(hojasDe(t, r), "1,2") {
		t.Errorf("con las páginas: %d hojas", r.NumPaginas())
	}
	a = abrirElDeVista(t, p, DialogoResumen)
	paginas := entradaDe(t, a, p.t("pdf.dialog.organizar.pages"))
	paginas.PonerTexto("9")
	pulsarDelPie(t, a)
	if !a.abierto() {
		t.Error("manda unas páginas que no hay")
	}
	paginas.PonerTexto("2")
	pulsarDelPie(t, a)
	_, r = guardadoCon(t, p, d, 4)
	if texto, err = r.TextoPlano(0); err != nil || strings.Contains(texto, "Rectángulo") || !strings.Contains(texto, "Ana") {
		t.Errorf("de la segunda sale %q %v", texto, err)
	}
}

func TestSinComentariosNoHayResumen(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	a := abrirElDeVista(t, p, DialogoResumen)
	if !a.botonAplicar.Inerte || !strings.Contains(textoDe(a.cuerpo), p.t("pdf.comments.empty")) {
		t.Error("deja pedir el resumen de nada")
	}
	selectorDe(t, a, p.t("pdf.report.what")).AlElegir(resumenHoja)
	hasta(t, func() bool { return strings.Contains(textoDe(a.cuerpo), p.t("pdf.comments.empty")) })
}

// En una hoja, una respuesta va detrás de lo que contesta y dice que lo es.
func TestLasRespuestasEnUnaHoja(t *testing.T) {
	doc, err := motor.LeerPDF(paginasDeTexto(1, "texto"))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := motor.AnadirAnotacionesPDF(doc, []motor.Anotacion{{Tipo: motor.AnotNota, Rect: [4]float64{10, 170, 30, 190}, Texto: "Falta la fecha", Autor: "Ana"}})
	if err != nil {
		t.Fatal(err)
	}
	if doc, err = motor.LeerPDF(datos); err != nil {
		t.Fatal(err)
	}
	if datos, err = motor.ResponderAAnotacionPDF(doc, 0, "Ya está", "Luis"); err != nil {
		t.Fatal(err)
	}
	p, _, _ := abrirDeVerdad(t, datos)
	a := abrirElDeVista(t, p, DialogoResumen)
	selectorDe(t, a, p.t("pdf.report.what")).AlElegir(resumenHoja)
	hasta(t, func() bool { return !a.botonAplicar.Inerte })
	lista, _ := primero[*ui.AreaTexto](objetosDe(a.cuerpo))
	if filas := strings.Split(lista.Texto(), "\n"); len(filas) < 3 || !strings.HasPrefix(filas[1], "1;1;Comentario;Ana;") || !strings.HasPrefix(filas[2], "1;1;Respuesta;Luis;") {
		t.Errorf("sale %q", filas)
	}
}

// Lo marcado se ve, se copia y se guarda en el formato que se elija.
func TestElTextoMarcado(t *testing.T) {
	doc, err := motor.LeerPDF(paginasDeTexto(2, "una linea de texto"))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := motor.AnadirAnotacionesPDF(doc, []motor.Anotacion{
		{Tipo: motor.AnotResaltado, Rect: [4]float64{0, 0, 600, 850}, Cuadros: [][4]float64{{0, 0, 600, 850}}, Color: [3]float64{0.976, 0.725, 0.137}, Texto: "Falta la fecha", Autor: "Ana", Pagina: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _, _ := abrirDeVerdad(t, datos)
	dir := t.TempDir()
	carpetaDescargas = func() (string, error) { return dir, nil }
	t.Cleanup(func() { carpetaDescargas = ficheros.Carpeta })
	a := abrirElDeVista(t, p, DialogoResumen)
	selectorDe(t, a, p.t("pdf.report.what")).AlElegir(resumenMarcado)
	hasta(t, func() bool { return !a.botonAplicar.Inerte })
	copiado := func() string {
		botonesDe(objetosDe(a.cuerpo))[p.t("pdf.ai.copy")].AlPulsar()
		return fyne.CurrentApp().Clipboard().Content()
	}
	if s := copiado(); !strings.HasPrefix(s, "Comentarios de Contrato\n\nPágina 2\n\nHoja 2 una linea de texto\n  Resaltado, Ámbar · Ana: Falta la fecha\n") {
		t.Errorf("en texto: %q", s)
	}
	if !strings.Contains(textoDe(a.cuerpo), p.t("ai.copied")) {
		t.Error("no dice que se ha copiado")
	}
	selectorDe(t, a, p.t("pivot.format")).AlElegir(1)
	if !a.botonAplicar.Inerte {
		t.Error("deja guardar la lista de antes")
	}
	hasta(t, func() bool { return !a.botonAplicar.Inerte })
	if s := copiado(); s != "\ufeffPágina;Texto marcado;Tipo;Color;Autor;Comentario\n2;Hoja 2 una linea de texto;Resaltado;Ámbar;Ana;Falta la fecha\n" {
		t.Errorf("en csv: %q", s)
	}
	pulsarDelPie(t, a)
	hasta(t, func() bool { return p.Aviso != "" })
	escrito, err := os.ReadFile(filepath.Join(dir, "Contrato - Texto marcado.csv"))
	if err != nil || !strings.HasSuffix(string(escrito), "Falta la fecha\n") || a.abierto() {
		t.Errorf("no se guarda: %v %q %q", err, escrito, p.Error)
	}

	// Y todos los comentarios en una hoja, solo los de las páginas que se pidan.
	antes := esperaAlEscribir
	esperaAlEscribir = time.Millisecond
	defer func() { esperaAlEscribir = antes }()
	p.Aviso = ""
	a = abrirElDeVista(t, p, DialogoResumen)
	selectorDe(t, a, p.t("pdf.report.what")).AlElegir(resumenHoja)
	hasta(t, func() bool { return !a.botonAplicar.Inerte })
	hoy := time.Now().UTC().Format(time.DateOnly)
	if s := regexp.MustCompile(` \d\d:\d\d;`).ReplaceAllString(copiado(), ";"); s != "\ufeffN.º;Página;Tipo;Autor;Fecha;Estado de revisión;Color;Texto marcado;Comentario\n1;2;Resaltado;Ana;"+hoy+";;Ámbar;Hoja 2 una linea de texto;Falta la fecha\n" {
		t.Errorf("en una hoja: %q", s)
	}
	paginas := entradaDe(t, a, p.t("pdf.dialog.organizar.pages"))
	paginas.PonerTexto("9")
	for range 40 { // lo que tardaría en pedirse y en contestar
		time.Sleep(10 * time.Millisecond)
		fyne.DoAndWait(func() {})
	}
	if dice := textoDe(a.cuerpo); !a.botonAplicar.Inerte || a.fallo != "" || strings.Contains(dice, p.t("pdf.ai.working")) || strings.Contains(dice, p.t("pdf.report.none")) {
		t.Error("pide unas páginas que no hay")
	}
	paginas.PonerTexto("1")
	hasta(t, func() bool { return strings.Contains(textoDe(a.cuerpo), p.t("pdf.report.none")) })
	paginas.PonerTexto("2")
	hasta(t, func() bool { return !a.botonAplicar.Inerte })
	pulsarDelPie(t, a)
	hasta(t, func() bool { return p.Aviso != "" })
	if _, err := os.Stat(filepath.Join(dir, "Contrato - Comentarios.csv")); err != nil {
		t.Error(err)
	}
}

func TestSinPermisoDeCopiaNoHayTextoMarcado(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.Contenido.Permisos.Copiar, p.Contenido.Permisos.SoloConClaveDeDueno = false, true
	a := abrirElDeVista(t, p, DialogoResumen)
	if n := len(selectorDe(t, a, p.t("pdf.report.what")).Opciones); n != 3 {
		t.Errorf("%d opciones", n)
	}
	p.Contenido.Permisos.Copiar = true
	a = abrirElDeVista(t, p, DialogoResumen)
	selectorDe(t, a, p.t("pdf.report.what")).AlElegir(resumenMarcado)
	hasta(t, func() bool { return strings.Contains(textoDe(a.cuerpo), p.t("pdf.report.marked.none")) })
	if !a.botonAplicar.Inerte {
		t.Error("deja guardar una lista vacía")
	}
}
