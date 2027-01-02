// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Diálogos de los pasos de lote propios: exportar los datos del formulario y proteger con
// certificado de destinatarios (Adobe.PubSec).

const (
	opExportarFormulario  = "exportar-formulario"
	opProtegerCertificado = "proteger-certificado"
)

var (
	formatosFormularioLote = []string{"xfdf", "fdf", "json", "csv"}
	// permisosCertificadoLote son los siete permisos que acepta el motor de protección.
	permisosCertificadoLote = []string{"imprimir", "imprimir-alta", "modificar", "copiar", "anotar", "rellenar", "ensamblar"}
	// elegirCertificadosLote abre el selector de certificados del sistema; las pruebas lo sustituyen.
	elegirCertificadosLote = func(titulo string) ([]string, error) {
		return ficheros.ElegirConTipos(titulo, "cer", "crt", "pem", "der")
	}
)

// ---- Exportar datos de formulario ----

type dialogoExportarFormulario struct {
	dialogoDePaginas
	formato string
}

func nuevoDialogoExportarFormulario(a *dialogoAbierto) *dialogoExportarFormulario {
	formato := formatosFormularioLote[0]
	if a.paso != nil {
		if f := strings.ToLower(strings.TrimSpace(a.paso.Campos["formato"])); slices.Contains(formatosFormularioLote, f) {
			formato = f
		}
	}
	return &dialogoExportarFormulario{
		dialogoDePaginas: dialogoDePaginas{a: a},
		formato:          formato,
	}
}

func (d *dialogoExportarFormulario) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	opciones := make([]string, len(formatosFormularioLote))
	for i, f := range formatosFormularioLote {
		opciones[i] = strings.ToUpper(f)
	}
	elegido := max(0, slices.Index(formatosFormularioLote, d.formato))
	sel := selectorDialogo(opciones, elegido, ancho, func(i int) {
		d.formato = formatosFormularioLote[i]
		a.fallo = ""
	})
	sel.Rotulo = a.t("pdf.batch.exportFormFormat")
	d.pie(a.t("pdf.apply"), false, func() {
		a.aplicar(api.PDFCambio{
			Op: opExportarFormulario,
			Campos: map[string]string{
				"formato": d.formato,
				"idioma":  a.p.Idioma,
			},
		})
	})
	return d.montar(etiquetado(sel.Rotulo, ancho, sel))
}

// ---- Proteger con certificado ----

type dialogoProtegerCertificado struct {
	dialogoDePaginas
	pem        *ui.AreaTexto
	permitidos []string
}

func nuevoDialogoProtegerCertificado(a *dialogoAbierto) *dialogoProtegerCertificado {
	d := &dialogoProtegerCertificado{
		dialogoDePaginas: dialogoDePaginas{a: a},
		pem:              ui.NuevaAreaTexto(""),
		permitidos:       slices.Clone(permisosCertificadoLote),
	}
	d.pem.Filas = 5
	d.pem.ConPropia(campoDialogo())
	d.pem.Radio = tema.RadioMD
	d.pem.Rotulo = a.t("pdf.batch.protectCertLabel")
	if a.paso != nil {
		if certs := a.paso.Campos["certificados"]; certs != "" {
			d.pem.PonerTexto(certs)
		}
		if perms, hay := a.paso.Campos["permisos"]; hay {
			d.permitidos = opcionesEscritas(perms, ",")
		}
	}
	d.pem.AlCambiar(func(string) {
		a.fallo = ""
		a.apagar(strings.TrimSpace(d.pem.Texto()) == "")
	})
	return d
}

func rotuloPermisoLote(t func(string) string, p string) string {
	if p == "imprimir-alta" {
		return t("pdf.permission.imprimir") + " (" + t("pdf.dialog.comparar.visual.sens.alta") + ")"
	}
	return t("pdf.permission." + p)
}

func (d *dialogoProtegerCertificado) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.pem.Ancho = ancho
	cargar := botonPanel(a.t("pdf.batch.protectCertPick"), tema.TextoXS, tema.Espacio(1.5), d.cargarFicheros)
	cargar.PX = tema.Espacio(3)

	casillas := make([]fyne.CanvasObject, len(permisosCertificadoLote))
	for i, p := range permisosCertificadoLote {
		perm := p
		k := nuevaCasillaNativa(rotuloPermisoLote(a.t, perm), slices.Contains(d.permitidos, perm), func(si bool) {
			d.alternar(perm, si)
		})
		k.esc, k.hueco, k.tinta = tema.TextoXS, tema.Espacio(1.5), "text"
		casillas[i] = k
	}

	d.pie(a.t("pdf.apply"), strings.TrimSpace(d.pem.Texto()) == "", d.aplicar)
	return d.montar(
		etiquetado(d.pem.Rotulo, ancho, d.pem, notaDialogo(a.t("pdf.batch.protectCertHint"), ancho)),
		container.New(alPrincipio{}, cargar),
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(a.t("pdf.dialog.proteger.allow"), tema.TextoXS, ui.Normal, "text-muted"),
			container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), ancho: ancho}, casillas...)),
		avisoAmbar(a.t("pdf.dialog.proteger.certTruth"), ancho),
		notaDialogo(a.t("pdf.batch.protectCertLast"), ancho),
	)
}

func (d *dialogoProtegerCertificado) alternar(p string, si bool) {
	r := make([]string, 0, len(d.permitidos)+1)
	for _, x := range d.permitidos {
		if x != p {
			r = append(r, x)
		}
	}
	if si {
		r = append(r, p)
	}
	d.permitidos = r
}

func leerCertificadosDeRutas(rutas []string) (leidos []string, malo string) {
	for _, r := range rutas {
		nombre := filepath.Base(r)
		datos, err := os.ReadFile(r)
		if err != nil {
			malo = nombre
			continue
		}
		if bloques, ok := certificadosEnPEM(datos); ok {
			leidos = append(leidos, bloques)
		} else {
			malo = nombre
		}
	}
	return leidos, malo
}

func unirPEM(actual string, nuevos []string) string {
	actual = strings.TrimSpace(actual)
	var b strings.Builder
	if actual != "" {
		b.WriteString(actual)
		b.WriteByte('\n')
	}
	for _, bloque := range nuevos {
		if !strings.Contains(actual, strings.TrimSpace(bloque)) {
			b.WriteString(bloque)
		}
	}
	return b.String()
}

func (d *dialogoProtegerCertificado) cargarFicheros() {
	a := d.a
	titulo := a.t("pdf.batch.protectCertPick")
	pedir := elegirCertificadosLote
	go func() {
		rutas, err := pedir(titulo)
		if err != nil || len(rutas) == 0 {
			return
		}
		leidos, malo := leerCertificadosDeRutas(rutas)
		fyne.Do(func() {
			if !a.abierto() {
				return
			}
			if texto := unirPEM(d.pem.Texto(), leidos); texto != "" {
				d.pem.PonerTexto(texto)
			}
			if malo != "" {
				a.fallo = a.p.tv("pdf.dialog.proteger.notCertificate", i18n.Vars{"v": malo})
			} else {
				a.fallo = ""
			}
			a.rehacer()
		})
	}()
}

func (d *dialogoProtegerCertificado) aplicar() {
	a := d.a
	bloques, ok := certificadosEnPEM([]byte(d.pem.Texto()))
	if !ok {
		a.fallo = a.p.tv("pdf.dialog.proteger.notCertificate", i18n.Vars{"v": "PEM"})
		a.rehacer()
		return
	}
	a.aplicar(api.PDFCambio{
		Op: opProtegerCertificado,
		Campos: map[string]string{
			"certificados": bloques,
			"permisos":     strings.Join(d.permitidos, ","),
		},
	})
}
