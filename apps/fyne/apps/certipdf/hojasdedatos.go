// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Los datos de varios formularios a una hoja de cálculo, y los de una hoja a un PDF relleno
// por fila (`HojasDeDatos.tsx` de la web). Lo que sale va a descargas: no se guarda en Drive.

// filaDeHojas son los dos botones del panel.
func (c *panelCampos) filaDeHojas(ancho float32) fyne.CanvasObject {
	reunir := botonPanel(c.t("pdf.data.gather"), tema.TextoXS, tema.Espacio(1.5), func() {
		c.abrirDatos("pdf.data.gather", func(d peticionDeDatos) pintaDialogo { return nuevoReunirDatos(d).vista })
	})
	repartir := botonPanel(c.t("pdf.data.fill"), tema.TextoXS, tema.Espacio(1.5), func() {
		c.abrirDatos("pdf.data.fill", func(d peticionDeDatos) pintaDialogo { return (&repartirDatos{peticionDeDatos: d}).vista })
	})
	reunir.Inerte, repartir.Inerte = c.l.trabajando(), c.l.trabajando()
	return container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), ancho: ancho}, reunir, repartir)
}

// abrirDatos guarda antes lo escrito en el formulario: lo que se lee es el documento.
func (c *panelCampos) abrirDatos(titulo string, armar func(peticionDeDatos) pintaDialogo) {
	p := c.l.pant
	if p == nil || p.doc == nil {
		return
	}
	p.conLasRespuestas(func() {
		p.montarDialogo(p.t(titulo), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo {
			return armar(peticionDeDatos{dialogoDePaginas: dialogoDePaginas{a: a}})
		})
	})
}

// peticionDeDatos es pedir y contar: lo que tarda, lo que falla y lo que no entró.
type peticionDeDatos struct {
	dialogoDePaginas
	trabajando bool
	// guardado es el fichero que ha quedado en descargas.
	guardado string
	informe  *motor.InformeDeDatos
}

// pedir la hace fuera del hilo de la pantalla y, si va bien, llama a listo en él. Sobre un
// documento firmado pregunta antes.
func (d *peticionDeDatos) pedir(campos map[string]string, hoja []byte, docs func(context.Context) ([]api.PDFFichero, []motor.DocumentoOmitido, error), listo func(datos []byte)) {
	a := d.a
	doc := a.p.doc
	if doc == nil || d.trabajando {
		return
	}
	d.trabajando, d.informe, d.guardado, a.fallo = true, nil, "", ""
	a.rehacer()
	campos["idioma"] = a.p.Idioma
	go func() {
		ctx, parar := context.WithTimeout(a.p.ctx, plazo)
		defer parar()
		datos, informe, err := doc.hojaDeDatos(ctx, campos, hoja, docs)
		fyne.Do(func() {
			d.trabajando = false
			if !a.abierto() {
				return
			}
			var e *api.Error
			if errors.As(err, &e) && e.Code() == "pdf_invalidates_signatures" && campos["invalidar_firmas"] == "" {
				a.rehacer()
				a.p.confirmar(a.t("pdf.signatures.invalidate.confirm"), a.t("pdf.signatures.invalidate.apply"), func() {
					campos["invalidar_firmas"] = "1"
					d.pedir(campos, hoja, docs, listo)
				})
				return
			}
			if err != nil {
				a.fallo = a.p.mensajeDeError(err, "pdf.error.apply")
			} else {
				d.informe = &informe
				listo(datos)
			}
			a.rehacer()
		})
	}()
}

// hojaDeDatos manda la petición con esos documentos o, sin ellos, con el abierto.
func (d *Documento) hojaDeDatos(ctx context.Context, campos map[string]string, hoja []byte, traer func(context.Context) ([]api.PDFFichero, []motor.DocumentoOmitido, error)) ([]byte, motor.InformeDeDatos, error) {
	var informe motor.InformeDeDatos
	doc, clave := d.paraElMotor()
	docs, omitidos := []api.PDFFichero{doc}, []motor.DocumentoOmitido(nil)
	if traer != nil {
		var err error
		if docs, omitidos, err = traer(ctx); err != nil {
			return nil, informe, err
		}
	}
	campos["clave"] = clave
	var partes []api.PDFParte
	if hoja != nil {
		partes = []api.PDFParte{{Campo: "datos", Nombre: "datos", Datos: hoja}}
	}
	r, err := d.pdf.Motor(ctx, "/pdf/form", campos, partes, docs...)
	if err != nil {
		return nil, informe, err
	}
	if h := r.Cabecera.Get("X-Sytue-Informe"); h != "" {
		err = json.Unmarshal([]byte(h), &informe)
	}
	informe.Omitidos = append(informe.Omitidos, omitidos...)
	return r.Datos, informe, err
}

// guardar deja lo hecho en descargas.
func (d *peticionDeDatos) guardar(nombre string, datos []byte) {
	ruta, err := guardarEnDescargas(nombre, datos)
	if err != nil {
		d.a.fallo = d.a.t("pdf.download.failed")
		return
	}
	d.guardado = filepath.Base(ruta)
}

// resultado cuenta lo que se ha hecho, dónde ha quedado y lo que no entró.
func (d *peticionDeDatos) resultado(resumen string, ancho float32) []fyne.CanvasObject {
	if d.informe == nil {
		return nil
	}
	if d.guardado != "" {
		resumen += " " + d.a.p.tv("pdf.download.done", i18n.Vars{"name": d.guardado})
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	partes := []fyne.CanvasObject{ui.NuevoParrafo(resumen, tema.TextoXS, ui.Medio, "text", v).A(ancho)}
	if lineas := loQueNoEntro(*d.informe, d.a.p.tv); len(lineas) > 0 {
		filas := make([]fyne.CanvasObject, len(lineas))
		for i, l := range lineas {
			filas[i] = textoDeDialogo(l, ancho-tema.Espacio(3))
		}
		lista := container.NewVScroll(container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...))
		partes = append(partes, container.New(topeAlto{alto: tema.Espacio(40)}, lista))
	}
	return partes
}

// loQueNoEntro es lo que hay que contar, una frase por línea.
func loQueNoEntro(x motor.InformeDeDatos, tv func(string, i18n.Vars) string) (out []string) {
	for _, o := range x.Omitidos {
		out = append(out, o.Nombre+": "+tv(cmp.Or(erroresPDF[o.Motivo], "pdf.error.unreadable"), nil))
	}
	for _, r := range x.Rechazados {
		motivo := r.Aviso
		switch {
		case r.Motivo == motor.NoEsOpcion:
			motivo = tv("pdf.data.reason.option", nil)
		case r.Motivo == motor.NoCabe:
			motivo = tv("pdf.data.reason.long", nil)
		case motivo == "":
			motivo = tv("pdf.fields.invalid.format", nil)
		}
		out = append(out, tv("pdf.data.rows", i18n.Vars{"rows": r.Filas})+" · "+r.Campo+": "+motivo)
	}
	if len(x.Sobrantes) > 0 {
		out = append(out, tv("pdf.data.unused", i18n.Vars{"columns": strings.Join(x.Sobrantes, ", ")}))
	}
	if x.Mas > 0 {
		out = append(out, tv("pdf.data.more", i18n.Vars{"n": x.Mas}))
	}
	return out
}

// rotuloDeEnviar es el del botón que hace el trabajo.
func (d *peticionDeDatos) rotuloDeEnviar() string {
	if d.trabajando {
		return d.a.t("pdf.working")
	}
	return d.a.t("pdf.menu.download")
}

// ---- Reunir ----

type reunirDatos struct {
	peticionDeDatos
	porDonde
	formato int
}

var formatosDeHoja = []struct{ id, nombre string }{{"csv", "CSV"}, {"xlsx", "Excel (.xlsx)"}}

func nuevoReunirDatos(d peticionDeDatos) *reunirDatos {
	r := &reunirDatos{peticionDeDatos: d}
	r.porDonde = nuevoPorDonde(d.a, d.a.p.doc.Ruta(), 4, func() { d.a.apagar(r.ninguno()) })
	return r
}

func (d *reunirDatos) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	formato := selectorDialogo([]string{formatosDeHoja[0].nombre, formatosDeHoja[1].nombre}, d.formato, ancho, func(i int) { d.formato = i })
	formato.Rotulo = a.t("pivot.format")
	partes := append([]fyne.CanvasObject{textoDeDialogo(a.t("pdf.data.gather.help"), ancho)}, d.campos(ancho)...)
	partes = append(partes, etiquetado(formato.Rotulo, ancho, formato))
	if x := d.informe; x != nil {
		partes = append(partes, d.resultado(a.p.tv("pdf.data.gathered", i18n.Vars{"docs": x.Documentos, "fields": x.Campos}), ancho)...)
	}
	d.pie(d.rotuloDeEnviar(), d.trabajando || d.ninguno(), d.reunir)
	return d.montar(partes...)
}

func (d *reunirDatos) reunir() {
	formato := formatosDeHoja[d.formato].id
	campos := map[string]string{
		"op": motor.ReunirDatos, "formato": formato, "fichero": d.a.t("file.menu"), "firmado": d.a.t("pdf.fields.signed"),
	}
	pdf, rutas, equipo := d.a.p.doc.pdf, d.escritas(), slices.Clone(d.equipo)
	traer := func(ctx context.Context) ([]api.PDFFichero, []motor.DocumentoOmitido, error) {
		return traerFormularios(ctx, pdf, rutas, equipo)
	}
	d.pedir(campos, nil, traer, func(datos []byte) {
		if d.informe.Documentos > 0 {
			d.guardar(d.a.t("pdf.data.gather.file")+"."+formato, datos)
		}
	})
}

// pdfEnDrive es uno, por la ruta que llega a él.
type pdfEnDrive struct {
	api.File
	ruta string
	// deCarpeta: no se ha pedido él, sino la carpeta donde está.
	deCarpeta bool
}

// buscarEnDrive son los de esas rutas, sin repetir, y las que no están. Una acabada en «/» es
// una carpeta, y sus PDF van en el orden en que se leen: «acta 2» antes que «acta 10».
func buscarEnDrive(ctx context.Context, pdf *api.PDF, rutas []string) (hay []pdfEnDrive, faltan []string) {
	for _, r := range rutas {
		var suyos []pdfEnDrive
		if strings.HasSuffix(r, "/") {
			todos, err := pdf.PDFsDeCarpeta(ctx, r)
			if err != nil {
				faltan = append(faltan, r)
			}
			orden := collate.New(language.Und, collate.Numeric)
			slices.SortFunc(todos, func(a, b api.File) int { return orden.CompareString(a.Name, b.Name) })
			for _, f := range todos {
				suyos = append(suyos, pdfEnDrive{File: f, ruta: r + f.Name, deCarpeta: true})
			}
		} else if f, err := pdf.PorRuta(ctx, r); err != nil {
			faltan = append(faltan, r)
		} else {
			suyos = append(suyos, pdfEnDrive{File: f, ruta: r})
		}
		for _, f := range suyos {
			if !slices.ContainsFunc(hay, func(o pdfEnDrive) bool { return o.ID == f.ID }) {
				hay = append(hay, f)
			}
		}
	}
	return hay, faltan
}

// traerFormularios trae los de esas rutas de Drive —una acabada en «/» es una carpeta— y los
// del equipo. Del que no llega se dice cuál, y siguen los demás.
func traerFormularios(ctx context.Context, pdf *api.PDF, rutas, equipo []string) (docs []api.PDFFichero, omitidos []motor.DocumentoOmitido, err error) {
	faltan := func(nombre, motivo string) {
		omitidos = append(omitidos, motor.DocumentoOmitido{Nombre: nombre, Motivo: motivo})
	}
	filas, noEstan := buscarEnDrive(ctx, pdf, rutas)
	for _, r := range noEstan {
		faltan(r, "download_failed")
	}
	if n := len(filas) + len(equipo); n > motor.MaxFormulariosReunidos {
		return nil, nil, &api.Error{Status: 422, Body: fmt.Sprintf(`{"error":{"code":"pdf_too_many_documents","params":{"max":"%d"}}}`, motor.MaxFormulariosReunidos)}
	}
	total := 0
	meter := func(nombre, siFalla string, datos []byte, err error) {
		if err != nil {
			faltan(nombre, siFalla)
			return
		}
		total += len(datos)
		docs = append(docs, api.PDFFichero{Nombre: nombre, Datos: datos})
	}
	for _, f := range filas {
		if ctx.Err() != nil || total > api.PDFMaxBytes {
			break
		}
		datos, err := pdf.Descargar(ctx, f.ID)
		meter(f.Name, "download_failed", datos, err)
	}
	for _, r := range equipo {
		if total > api.PDFMaxBytes {
			break
		}
		datos, err := ficheros.LeerLocalSeguroHasta(r, api.PDFMaxBytes)
		meter(filepath.Base(r), "pdf_unreadable", datos, err)
	}
	switch {
	case ctx.Err() != nil:
		return nil, nil, ctx.Err()
	case total > api.PDFMaxBytes:
		return nil, nil, api.ErrPDFGrande
	case len(docs) == 0:
		return nil, nil, &api.Error{Status: 404, Body: `{"error":{"code":"download_failed"}}`}
	}
	return docs, omitidos, nil
}

// ---- Repartir ----

type repartirDatos struct {
	peticionDeDatos
	hoja ficheroElegido
	trae struct {
		Columnas  []string `json:"columnas"`
		Filas     int      `json:"filas"`
		Sobrantes []string `json:"sobrantes"`
	}
	// columna es la que da nombre a cada PDF; vacía, van con un número.
	columna string
	unir    bool
}

func (d *repartirDatos) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	zona, _ := zonaDeElegir(a.t("pdf.data.fill.pick"), d.hoja.nombre, "border", ancho, d.elegir)
	partes := []fyne.CanvasObject{textoDeDialogo(a.t("pdf.data.fill.help"), ancho), zona}
	if d.hoja.nombre != "" {
		trae := a.p.tv("pdf.data.fill.sheet", i18n.Vars{"rows": d.trae.Filas, "n": len(d.trae.Columnas) - len(d.trae.Sobrantes)})
		if len(d.trae.Sobrantes) > 0 {
			trae += " " + a.p.tv("pdf.data.unused", i18n.Vars{"columns": strings.Join(d.trae.Sobrantes, ", ")})
		}
		columnas := slices.DeleteFunc(slices.Clone(d.trae.Columnas), func(c string) bool { return c == "" })
		nombre := selectorDialogo(append([]string{a.t("pdf.data.fill.number")}, columnas...), slices.Index(columnas, d.columna)+1, ancho, func(i int) {
			d.columna = ""
			if i > 0 {
				d.columna = columnas[i-1]
			}
		})
		nombre.Rotulo = a.t("pdf.data.fill.name")
		nombre.Inerte(d.unir)
		partes = append(partes, textoDeDialogo(trae, ancho), etiquetado(nombre.Rotulo, ancho, nombre),
			casillaDeDialogo(a.t("pdf.data.fill.join"), d.unir, ancho, func(m bool) { d.unir = m; a.rehacer() }))
	}
	if x := d.informe; x != nil && d.guardado != "" {
		partes = append(partes, d.resultado(a.p.tv("pdf.data.filled", i18n.Vars{"docs": x.Documentos}), ancho)...)
	}
	d.pie(d.rotuloDeEnviar(), d.trabajando || d.hoja.nombre == "", d.repartir)
	return d.montar(partes...)
}

// elegirHoja la pide con el selector del sistema; las pruebas lo cambian.
var elegirHoja = func(titulo string, listo func(nombre string, datos []byte, err error)) {
	leerElegido(func() ([]string, error) { return ficheros.ElegirConTipos(titulo, "csv", "tsv", "txt") }, listo)
}

func (d *repartirDatos) elegir() {
	elegirHoja(d.a.t("pdf.data.fill.pick"), func(nombre string, datos []byte, err error) {
		d.hoja, d.columna = ficheroElegido{}, ""
		if err != nil || !d.a.abierto() {
			d.a.fallo = d.a.t("pdf.error.sheet.unreadable")
			d.a.rehacer()
			return
		}
		d.pedir(map[string]string{"op": motor.MirarHoja}, datos, nil, func(trae []byte) {
			d.trae.Columnas, d.trae.Filas, d.trae.Sobrantes = nil, 0, nil
			if json.Unmarshal(trae, &d.trae) == nil {
				d.hoja = ficheroElegido{nombre: nombre, datos: datos}
			}
		})
	})
}

func (d *repartirDatos) repartir() {
	campos := map[string]string{"op": motor.RepartirDatos, "columna": d.columna}
	extension := "zip"
	if d.unir {
		campos["unir"], extension = "1", "pdf"
	}
	nombre := d.a.p.nombreSinExtension() + " - " + d.a.t("pdf.suffix.form") + "." + extension
	d.pedir(campos, d.hoja.datos, nil, func(datos []byte) { d.guardar(nombre, datos) })
}
