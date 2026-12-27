// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"golang.org/x/image/tiff"

	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// La web y el escritorio salen a lo mismo y en los mismos viajes: los dos recorren este fichero.
func TestLasImagenesDeLosVectores(t *testing.T) {
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/certipdf-imagenes.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Salidas []struct {
			De    string       `json:"de"`
			Hojas [][2]float64 `json:"hojas"`
			PPP   int          `json:"ppp"`
			Una   bool         `json:"una"`
			Sale  int          `json:"sale"`
		} `json:"salidas"`
		Tandas []struct {
			De     string `json:"de"`
			Hojas  int    `json:"hojas"`
			PPP    int    `json:"ppp"`
			Una    bool   `json:"una"`
			Tandas []int  `json:"tandas"`
		} `json:"tandas"`
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Salidas) == 0 || len(v.Tandas) == 0 {
		t.Fatal(err, len(v.Salidas), len(v.Tandas))
	}
	for _, c := range v.Salidas {
		hojas := make([]Pagina, len(c.Hojas))
		for i, h := range c.Hojas {
			hojas[i] = Pagina{Numero: i + 1, Ancho: h[0], Alto: h[1]}
		}
		if sale := int(resolucionDeSalida(hojas, c.PPP, c.Una)); sale != c.Sale {
			t.Errorf("%s: a %d, y es %d", c.De, sale, c.Sale)
		}
	}
	for _, c := range v.Tandas {
		var salen []int
		todas := 0
		for _, tanda := range tandasDe(slices.Repeat([]Pagina{{Ancho: 612, Alto: 792}}, c.Hojas), c.PPP, c.Una) {
			salen, todas = append(salen, len(tanda)), todas+len(tanda)
		}
		if !slices.Equal(salen, c.Tandas) || todas != c.Hojas {
			t.Errorf("%s: %v, y son %v", c.De, salen, c.Tandas)
		}
	}
	if resolucionDeSalida(nil, 150, true) != 150 {
		t.Error("sin páginas, la que se pide")
	}
}

// Las opciones de una imagen, y a cuánto sale lo que no cabe.
func TestExportarEnImagenesMandaLoSuyo(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{})
	x.ruta = ""
	for i := range x.p.Contenido.Paginas {
		x.p.Contenido.Paginas[i].Numero = i + 1
	}
	pide := func(paginas, quiero string) {
		t.Helper()
		x.pulsar()
		esperarRed(t, x.listo)
		if p := x.m.pedidos[len(x.m.pedidos)-1]; p["paginas"] != paginas || p["exportar"] != quiero {
			t.Errorf("pide %v; quiero %s de %q", p, quiero, paginas)
		}
	}
	x.elegir("Formato", 6)
	casillasPNG := casillasDe(x.objetos())
	tieneEntrelazado, tieneSinImg := false, false
	for _, c := range casillasPNG {
		tieneEntrelazado = tieneEntrelazado || c.rotulo == x.p.t("pdf.export.interlaced")
		tieneSinImg = tieneSinImg || c.rotulo == x.p.t("pdf.export.noImages")
	}
	if len(casillasPNG) != 2 || tieneSinImg || !tieneEntrelazado {
		t.Errorf("en PNG esperaba entrelazado y una imagen, sin quitar imágenes: %d casillas", len(casillasPNG))
	}
	fyne.DoAndWait(func() { entradaLlamada(x.objetos(), "Páginas").PonerTexto("2,2") })
	x.elegir("Resolución", 4)
	pide("2", `{"formato":"png","ppp":300}`)
	fyne.DoAndWait(func() { entradaLlamada(x.objetos(), "Páginas").PonerTexto("") })
	x.elegir("Color", 1)
	x.marcar(x.p.t("pdf.export.interlaced"))
	x.marcar("Todas las páginas en una sola imagen")
	todas := rango(1, x.p.Contenido.Total)
	pide(todas, `{"formato":"png","ppp":300,"color":"gris","una":true,"entrelazado":true}`)
	x.elegir("Formato", 7)
	if len(casillasDe(x.objetos())) != 1 {
		t.Error("JPEG no debe enseñar PNG entrelazado ni quitar imágenes")
	}
	x.elegir("Calidad", 3)
	pide(todas, `{"formato":"jpg","ppp":300,"color":"gris","calidad":50,"una":true}`)
	x.elegir("Formato", 8)
	if len(casillasDe(x.objetos())) != 0 {
		t.Error("un TIFF ya las lleva todas")
	}
	x.elegir("Color", 2)
	pide(todas, `{"formato":"tiff","ppp":300,"color":"bn"}`)
	quiero := []string{"a-2.png png", "a.png png", "a.jpg jpg", "a.tiff tiff"}
	for i, n := range x.nombres {
		if n != "Exportar a otro formato: "+quiero[i] {
			t.Errorf("propone %q; quiero %q", n, quiero[i])
		}
	}
	const sale = "Para que quepa en una imagen, saldrá a %d ppp."
	avisa := func(ppp int, quiero bool) {
		t.Helper()
		if dice(x.objetos(), fmt.Sprintf(sale, ppp)) != quiero {
			t.Errorf("que saldrá a %d: %v, y tenía que ser %v", ppp, !quiero, quiero)
		}
	}
	avisa(300, false)
	fyne.DoAndWait(func() { x.p.Contenido.Paginas[1].Ancho = 36000; x.p.dialogo.rehacer() })
	avisa(130, true)
	x.elegir("Resolución", 0)
	avisa(130, false)
	x.elegir("Formato", 6)
	if dice(x.objetos(), "Calidad") {
		t.Error("un PNG no pierde calidad, y la pregunta")
	}
	x.elegir("Formato", 7)
	if !dice(x.objetos(), "Calidad") {
		t.Error("de un JPEG no pregunta la calidad")
	}
}

// En varias tandas, cada una se pide como si fuera sola: solo las partes de un TIFF se siguen.
func TestLasTandasDeUnaImagen(t *testing.T) {
	x := abrirExportar(t, &motorDeExportar{})
	antes := elegirCarpeta
	t.Cleanup(func() { elegirCarpeta = antes })
	elegirCarpeta = func(string) (string, error) { return t.TempDir(), nil }
	fyne.DoAndWait(func() {
		x.p.Contenido.Total, x.p.Contenido.Paginas = 7, slices.Repeat([]Pagina{{Ancho: 612, Alto: 792}}, 7)
		for i := range x.p.Contenido.Paginas {
			x.p.Contenido.Paginas[i].Numero = i + 1
		}
		x.p.dialogo.cerrar()
		x.p.abrirDialogo(DialogoEnImagenes)
	})
	x.elegir("Resolución", 4)
	x.pulsar()
	esperarRed(t, x.listo)
	if p := x.m.pedidos[0]; p["paginas"] != "1-5" || p["exportar"] != `{"formato":"png","ppp":300}` {
		t.Errorf("la primera tanda pide %v", p)
	}
	// Todas en una son otra imagen, más alta: sale a menos.
	const sale = "Para que quepa en una imagen, saldrá a 490 ppp."
	x.elegir("Resolución", 5)
	if dice(x.objetos(), sale) {
		t.Error("cada una cabe, y dice que no")
	}
	x.marcar("Todas las páginas en una sola imagen")
	if !dice(x.objetos(), sale) {
		t.Errorf("no dice a cuánto salen juntas: %v", resolucionDeSalida(x.p.Contenido.Paginas, 600, true))
	}
}

// Con el motor de verdad: una imagen por página en la carpeta elegida, y sin carpetas, en un ZIP.
func TestLasPaginasEnImagenes(t *testing.T) {
	const paginas = 7 // a 300 ppp van en dos tandas
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(paginas, "una linea"))
	carpetaDe, escribir := elegirCarpeta, escribirComo
	t.Cleanup(func() { elegirCarpeta, escribirComo = carpetaDe, escribir })
	carpeta, noHay := t.TempDir(), error(nil)
	var nombre string
	var datos []byte
	escribirComo = func(_, n string, b []byte, _ ...string) (string, error) { nombre, datos = n, b; return n, nil }
	var alElegir func(*dialogoAbierto)
	sale := func(o pdfoficina.Opciones, cuales string) string {
		t.Helper()
		nombre, datos, p.Aviso = "", nil, ""
		a := abrirElDeVista(t, p, DialogoEnImagenes)
		d := nuevoDialogoExportar(a)
		a.pintar = d.vista
		d.Opciones = o
		d.paginas.entrada.PonerTexto(cuales)
		var dichas []int
		rehacer := a.pintar
		a.pintar = func(ancho float32) fyne.CanvasObject {
			o := rehacer(ancho)
			if d.haciendo && d.hechas > 0 {
				dichas = append(dichas, d.hechas)
				if va := fmt.Sprintf("Guardando %d de %d…", d.hechas, len(d.hojas())); !dice(objetosDe(o), va) {
					t.Errorf("no dice «%s»", va)
				}
			}
			return o
		}
		elegirCarpeta = func(string) (string, error) {
			if alElegir != nil {
				fyne.DoAndWait(func() { alElegir(a) })
			}
			return carpeta, noHay
		}
		d.exportar()
		hasta(t, func() bool { return !d.haciendo })
		fallo := a.fallo
		if a.abierto() {
			a.cerrar()
		}
		if !slices.IsSorted(dichas) {
			t.Errorf("va diciendo %v", dichas)
		}
		return fmt.Sprint(fallo+p.Aviso, " ", dichas)
	}
	mide := func(b []byte, ancho int) {
		t.Helper()
		if c, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width != ancho {
			t.Errorf("mide %d (%v); quiero %d", c.Width, err, ancho)
		}
	}
	ancho := func(ppp int) int { return int(math.Ceil(p.Contenido.Paginas[0].Ancho * float64(ppp) / 72)) }

	png := pdfoficina.Opciones{Formato: pdfoficina.PNG, PPP: 300, Calidad: 82}
	if dice := sale(png, ""); dice != "Imágenes guardadas: 7 [5 7]" || nombre != "" {
		t.Errorf("a la carpeta: %q, %q", dice, nombre)
	}
	hay, _ := filepath.Glob(carpeta + "/*")
	for i := range hay {
		hay[i] = filepath.Base(hay[i])
	}
	if strings.Join(hay, " ") != "Contrato-1.png Contrato-2.png Contrato-3.png Contrato-4.png Contrato-5.png Contrato-6.png Contrato-7.png" {
		t.Errorf("en la carpeta hay %q", hay)
	}
	b, _ := os.ReadFile(filepath.Join(carpeta, "Contrato-7.png"))
	mide(b, ancho(300))

	jpg := pdfoficina.Opciones{Formato: pdfoficina.JPEG, PPP: 72, Calidad: 82}
	noHay = ficheros.ErrNoDisponible
	carpeta = ""
	if dice := sale(jpg, "2-3,7"); dice != "Exportado como Contrato.zip. [3]" {
		t.Errorf("en un ZIP: %q", dice)
	}
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil || len(z.File) != 3 || z.File[2].Name != "Contrato-7.jpg" {
		t.Fatal(err, nombre)
	}
	dentro, err := imagenesDe(datos, 3)
	if err != nil {
		t.Fatal(err)
	}
	mide(dentro[2], ancho(72))
	if _, err := imagenesDe(datos, 4); err == nil {
		t.Error("falta una y no lo dice")
	}

	// Cancelar no guarda nada, y si no se puede elegir se dice.
	noHay = nil
	if dice := sale(jpg, ""); dice != " []" || nombre != "" {
		t.Errorf("cancelado: %q, %q", dice, nombre)
	}
	// Si el diálogo se cierra por el camino, no se guarda nada ni se cierra lo que se haya abierto.
	carpeta = t.TempDir()
	alElegir = func(a *dialogoAbierto) { a.cerrar(); p.abrirDialogo(DialogoRecuento) }
	if dice := sale(jpg, ""); dice != " []" || p.dialogo == nil {
		t.Errorf("cerrado por el camino: %q, y queda %v", dice, p.dialogo)
	}
	if hay, _ := filepath.Glob(carpeta + "/*"); len(hay) != 0 {
		t.Errorf("cerrado por el camino, guarda %q", hay)
	}
	p.dialogo.cerrar()
	alElegir, carpeta = nil, ""
	noHay = errors.New("sin permiso")
	if dice := sale(jpg, ""); dice != "No se pudo exportar []" {
		t.Errorf("sin poder elegir: %q", dice)
	}
	noHay, carpeta = nil, filepath.Join(t.TempDir(), "fichero")
	if err := os.WriteFile(carpeta, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if dice := sale(jpg, ""); dice != "No se pudo exportar [7]" {
		t.Errorf("sin poder guardar: %q", dice)
	}

	// Un TIFF por partes es uno solo.
	if dice := sale(pdfoficina.Opciones{Formato: pdfoficina.TIFF, PPP: 300, Color: pdfoficina.EnBlancoYNegro, Calidad: 82}, ""); dice != "Exportado como Contrato.tiff. [5 7]" {
		t.Errorf("en TIFF: %q", dice)
	}
	if c, err := tiff.DecodeConfig(bytes.NewReader(datos)); err != nil || c.Width != ancho(300) {
		t.Errorf("el TIFF mide %d (%v)", c.Width, err)
	}
	hojas := 0
	for en := binary.LittleEndian.Uint32(datos[4:]); en != 0; hojas++ {
		en = binary.LittleEndian.Uint32(datos[int(en)+2+12*int(binary.LittleEndian.Uint16(datos[en:])):])
	}
	if hojas != paginas {
		t.Errorf("el TIFF tiene %d páginas", hojas)
	}
	una := jpg
	una.Una = true
	if dice := sale(una, "1-3"); dice != "Exportado como Contrato.jpg. [3]" {
		t.Errorf("en una: %q", dice)
	}
	if c, _, err := image.DecodeConfig(bytes.NewReader(datos)); err != nil || c.Height < 3*c.Width {
		t.Errorf("las tres juntas miden %d×%d (%v)", c.Width, c.Height, err)
	}
}
