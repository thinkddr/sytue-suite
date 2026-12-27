// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// Las páginas en imágenes. Las hace el motor, pero no todas de una vez: un libro a 300 ppp tarda
// minutos. Se piden de tanda en tanda, se dice por cuál va y, si cada página es una imagen, se
// guardan según llegan en la carpeta que se elija; donde no se eligen carpetas —el móvil—, van en
// un ZIP. Es `enImagenes.ts`, y los dos recorren `vectores/certipdf-imagenes.json`.

var (
	formatosDeImagen     = []pdfoficina.Formato{pdfoficina.PNG, pdfoficina.JPEG, pdfoficina.TIFF}
	resolucionesDeImagen = []int{72, 96, 150, 200, 300, 600}
	coloresDeImagen      = []string{"", pdfoficina.EnGrises, pdfoficina.EnBlancoYNegro}
	calidadesDeImagen    = []int{95, pdfoficina.CalidadDeSiempre, 70, 50}
)

// pixelesDeTanda son los de las imágenes que se piden a la vez: unos segundos.
const pixelesDeTanda = 48 << 20

// elegirCarpeta pregunta en cuál; las pruebas la cambian.
var elegirCarpeta = ficheros.ElegirCarpeta

func esImagen(f pdfoficina.Formato) bool { return slices.Contains(formatosDeImagen, f) }

// resolucionQueCabe es a cuántos ppp cabe una imagen con esas páginas.
func resolucionQueCabe(ppp int, hojas ...Pagina) float64 {
	medidas := make([][2]float64, len(hojas))
	for i, h := range hojas {
		medidas[i] = [2]float64{h.Ancho, h.Alto}
	}
	return motor.ResolucionDeImagen(medidas, float64(ppp))
}

// resolucionDeSalida son los ppp a los que sale la imagen que menos admite; en `una` van todas juntas.
func resolucionDeSalida(hojas []Pagina, ppp int, una bool) float64 {
	if una {
		return resolucionQueCabe(ppp, hojas...)
	}
	sale := float64(ppp)
	for _, h := range hojas {
		sale = min(sale, resolucionQueCabe(ppp, h))
	}
	return sale
}

// tandasDe son las que van en cada petición. Las de una sola imagen no se pueden repartir.
func tandasDe(hojas []Pagina, ppp int, una bool) [][]Pagina {
	if una {
		return [][]Pagina{hojas}
	}
	var tandas [][]Pagina
	van := 0.0
	for _, h := range hojas {
		pixeles := h.Ancho * h.Alto * math.Pow(resolucionQueCabe(ppp, h)/72, 2)
		if len(tandas) == 0 || van+pixeles > pixelesDeTanda {
			tandas, van = append(tandas, nil), 0
		}
		ultima := len(tandas) - 1
		tandas[ultima] = append(tandas[ultima], h)
		van += pixeles
	}
	return tandas
}

// exportador es lo que hace falta para exportar fuera de la rutina de la interfaz.
type exportador struct {
	ctx            context.Context
	doc            *Documento
	o              pdfoficina.Opciones
	titulo, nombre string // el del documento, sin «.pdf»
	total          int    // las páginas que tiene
	escribir       func(titulo, nombre string, datos []byte, extensiones ...string) (string, error)
	carpeta        func(titulo string) (string, error)
	// sigue dice cuántas páginas van hechas, y si el diálogo aún está abierto.
	sigue func(hechas int) bool
}

// errAlGuardar no lleva código: sale como «No se pudo exportar».
var errAlGuardar = &api.Error{}

func (e *exportador) pedir(paginas string, o pdfoficina.Opciones) ([]byte, error) {
	ctx, parar := context.WithTimeout(e.ctx, plazoDeUnTurno)
	defer parar()
	opciones, _ := json.Marshal(o)
	campos := map[string]string{"op": opExportar, "exportar": string(opciones)}
	if paginas != "" {
		campos["paginas"] = paginas
	}
	return e.doc.Binario(ctx, "/pdf/edit", campos)
}

// guardarComo pregunta dónde; la ruta va vacía si no se ha elegido.
func (e *exportador) guardarComo(nombre string, datos []byte, extension string) (string, error) {
	ruta, err := e.escribir(e.titulo, nombre, datos, extension)
	if err != nil {
		slog.Info("certipdf: no se ha podido guardar lo exportado", "error", err)
		return "", errAlGuardar
	}
	return ruta, nil
}

// enSuFormato lo convierte de una vez y pregunta dónde se guarda: si no hay nada que convertir, no
// hay nada que preguntar.
func (e *exportador) enSuFormato(paginas string) (string, error) {
	datos, err := e.pedir(paginas, e.o)
	if err != nil || !e.sigue(0) {
		return "", err
	}
	extension := string(e.o.Formato)
	return e.guardarComo(e.nombre+"."+extension, datos, extension)
}

// enImagenes las saca y las guarda: una imagen o un TIFF donde se elija, y varias en una carpeta.
func (e *exportador) enImagenes(hojas []Pagina) (ruta string, sueltas int, err error) {
	extension := string(e.o.Formato)
	if e.o.Una || e.o.Formato == pdfoficina.TIFF || len(hojas) == 1 {
		var b bytes.Buffer
		if sigue, err := e.porTandas(hojas, func(_ []Pagina, datos []byte) error { _, err := b.Write(datos); return err }); err != nil || !sigue {
			return "", 0, err
		}
		nombre := e.nombre + "." + extension
		if len(hojas) == 1 && e.total > 1 {
			nombre = nombreDePagina(e.nombre, hojas[0].Numero, e.total, extension)
		}
		ruta, err = e.guardarComo(nombre, b.Bytes(), extension)
		return ruta, 0, err
	}
	carpeta, err := e.carpeta(e.titulo)
	var enZip bytes.Buffer
	z := zip.NewWriter(&enZip)
	guardar := func(nombre string, datos io.Reader) error {
		_, err := ficheros.Guardar(carpeta, nombre, datos)
		return err
	}
	switch {
	case errors.Is(err, ficheros.ErrNoDisponible):
		guardar = func(nombre string, datos io.Reader) error {
			w, err := z.CreateHeader(&zip.FileHeader{Name: nombre, Method: zip.Store, Modified: time.Now()})
			if err == nil {
				_, err = io.Copy(w, datos)
			}
			return err
		}
	case err != nil:
		slog.Info("certipdf: no se ha podido elegir carpeta", "error", err)
		return "", 0, errAlGuardar
	case carpeta == "":
		return "", 0, nil
	}
	sigue, err := e.porTandas(hojas, func(tanda []Pagina, datos []byte) error {
		imagenes, err := imagenesDe(datos, len(tanda))
		for i := 0; i < len(imagenes) && err == nil; i++ {
			err = guardar(nombreDePagina(e.nombre, tanda[i].Numero, e.total, extension), bytes.NewReader(imagenes[i]))
		}
		if err != nil {
			slog.Info("certipdf: no se han podido guardar las imágenes", "error", err)
			return errAlGuardar
		}
		return nil
	})
	if err != nil || !sigue {
		return "", 0, err
	}
	if carpeta != "" {
		return carpeta, len(hojas), nil
	}
	if err := z.Close(); err != nil {
		return "", 0, err
	}
	ruta, err = e.guardarComo(e.nombre+".zip", enZip.Bytes(), "zip")
	return ruta, 0, err
}

// porTandas pide las páginas de tanda en tanda y da lo que sale de cada una; false si por el camino
// se ha cerrado el diálogo.
func (e *exportador) porTandas(hojas []Pagina, dar func(tanda []Pagina, datos []byte) error) (bool, error) {
	tandas := tandasDe(hojas, e.o.PPP, e.o.Una)
	hechas, llevamos := 0, int64(0)
	for i, tanda := range tandas {
		o := e.o
		if o.Formato == pdfoficina.TIFF {
			// Las partes de un TIFF se ponen en fila: cada una sabe dónde empieza y si le sigue otra.
			o.Desde, o.Sigue = llevamos, i < len(tandas)-1
		}
		numeros := make([]int, len(tanda))
		for k, h := range tanda {
			numeros[k] = h.Numero
		}
		datos, err := e.pedir(comoRangos(numeros), o)
		if err != nil {
			return false, err
		}
		if hechas += len(tanda); !e.sigue(hechas) {
			return false, nil
		}
		if err := dar(tanda, datos); err != nil {
			return false, err
		}
		llevamos += int64(len(datos))
	}
	return true, nil
}

// imagenesDe son las que ha dado el motor: la única, o las de su ZIP, en su orden.
func imagenesDe(datos []byte, cuantas int) ([][]byte, error) {
	if cuantas == 1 {
		return [][]byte{datos}, nil
	}
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, err
	}
	if len(z.File) != cuantas {
		return nil, errors.New("no están todas las imágenes")
	}
	salen := make([][]byte, cuantas)
	for i, f := range z.File {
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		salen[i], err = io.ReadAll(r)
		if err := cmp.Or(err, r.Close()); err != nil {
			return nil, err
		}
	}
	return salen, nil
}

// deImagen son las opciones de una imagen.
func (d *dialogoExportar) deImagen(ancho float32, elegir func(rotulo string, opciones []string, elegida int, f func(int), nota ...fyne.CanvasObject) fyne.CanvasObject) []fyne.CanvasObject {
	a := d.a
	conPPP := func(n int) string { return a.p.tv("pdf.press.dpi", i18n.Vars{"n": n}) }
	resoluciones := make([]string, len(resolucionesDeImagen))
	for i, n := range resolucionesDeImagen {
		resoluciones[i] = conPPP(n)
	}
	var nota []fyne.CanvasObject
	if a.paso == nil {
		if sale := resolucionDeSalida(d.hojas(), d.PPP, d.enUna()); sale < float64(d.PPP) {
			nota = append(nota, notaDialogo(a.p.tv("pdf.export.lowered", i18n.Vars{"dpi": conPPP(int(sale))}), ancho))
		}
	}
	partes := []fyne.CanvasObject{
		elegir("pdf.optimize.resolution", resoluciones, slices.Index(resolucionesDeImagen, d.PPP), func(i int) {
			d.PPP = resolucionesDeImagen[i]
			a.rehacer()
		}, nota...),
		elegir("filtro.color", []string{a.t("pdf.export.color.all"), a.t("pdf.tools.gray"), a.t("pdf.export.color.bw")},
			slices.Index(coloresDeImagen, d.Color), func(i int) { d.Color = coloresDeImagen[i] }),
	}
	if d.Formato == pdfoficina.JPEG {
		calidades := make([]string, len(calidadesDeImagen))
		for i, c := range []string{"max", "high", "medium", "low"} {
			calidades[i] = a.t("pdf.optimize.quality." + c)
		}
		partes = append(partes, elegir("pdf.optimize.quality", calidades, slices.Index(calidadesDeImagen, d.Calidad), func(i int) { d.Calidad = calidadesDeImagen[i] }))
	}
	if d.Formato == pdfoficina.PNG {
		partes = append(partes, casillaDeDialogo(a.t("pdf.export.interlaced"), d.Entrelazado, ancho, func(si bool) {
			d.Entrelazado = si
		}))
	}
	if d.Formato != pdfoficina.TIFF {
		partes = append(partes, casillaDeDialogo(a.t("pdf.export.oneImage"), d.Una, ancho, func(si bool) {
			d.Una = si
			a.rehacer()
		}))
	}
	return partes
}

// enUna es que van todas las páginas en la misma imagen: un TIFF ya las lleva todas.
func (d *dialogoExportar) enUna() bool { return d.Una && d.Formato != pdfoficina.TIFF }

// hojas son las páginas elegidas, sin repetir ninguna.
func (d *dialogoExportar) hojas() []Pagina {
	var salen []Pagina
	vistas := map[int]bool{}
	for _, n := range d.paginas.elegidas() {
		if todas := d.a.p.Contenido.Paginas; !vistas[n] && n <= len(todas) {
			salen = append(salen, todas[n-1])
		}
		vistas[n] = true
	}
	return salen
}
