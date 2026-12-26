// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
)

/*
ABRIR CON CERTIFICADO: `PideCertificado` de `PdfApp.tsx`. Un PDF cifrado para unos
certificados (Adobe.PubSec, el «Proteger con certificado» de Acrobat y Foxit) no tiene
contraseña: se abre con el `.p12` de uno de sus destinatarios.

El `.p12` y su contraseña van UNA vez al motor, que devuelve la ficha de ESE documento;
la ficha es lo que se guarda como contraseña (`claveUsada`) y lo que viaja después en
cada operación. Los bytes del `.p12` se borran en cuanto el documento abre.
*/

// pideCertificado es lo que el formulario lleva entre recomposiciones: el fichero
// elegido y el campo de la contraseña, que no se pierde al elegir el fichero.
type pideCertificado struct {
	p12   ficheroElegido
	clave *ui.Entrada
}

func nuevoPideCertificado() *pideCertificado {
	c := ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(3), MargenY: tema.Espacio(2), Texto: tema.TextoSM, Borde: "border", MarcaDelTexto: true, Tactil: true,
	})
	c.Contrasena(true)
	c.Ancho = anchoFormularioClave
	return &pideCertificado{clave: c}
}

// olvidar borra el `.p12` de la memoria y la contraseña del campo.
func (f *pideCertificado) olvidar() {
	if f == nil {
		return
	}
	clear(f.p12.datos)
	f.p12 = ficheroElegido{}
	f.clave.PonerTexto("")
}

// olvidarCertificado quita el formulario y lo que llevaba: el documento ya abrió, o
// es otro.
func (p *Pantalla) olvidarCertificado() {
	p.cert.olvidar()
	p.cert, p.PideCertificado = nil, false
}

// formularioCertificado son el título, la explicación, el fichero, su contraseña, el
// error si lo hay y «Abrir», con las medidas del formulario de la contraseña.
func (p *Pantalla) formularioCertificado() fyne.CanvasObject {
	if p.cert == nil {
		p.cert = nuevoPideCertificado()
	}
	f := p.cert
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	elegir := NuevaAccion(p.t("pdf.open.pick"), p.elegirCertificado)
	elegir.Peso, elegir.PX, elegir.PY, elegir.Tinta, elegir.TintaEncima, elegir.FondoEncima = ui.Normal, 0, 0, "text-muted", "text", ""
	fila := []fyne.CanvasObject{elegir}
	if f.p12.nombre != "" {
		fila = append(fila, ui.NuevoRotulo(f.p12.nombre, tema.TextoXS, ui.Normal, "text-muted"))
	}
	abrir := NuevaAccion(p.t("pdf.password.open"), p.abrirConCertificado)
	abrir.Escalon, abrir.PX, abrir.PY = tema.TextoSM, tema.Espacio(3), tema.Espacio(2)
	abrir.Fondo, abrir.FondoEncima, abrir.Tinta = "primary", "primary-hover", "on-primary"
	abrir.Ancho = anchoFormularioClave
	f.clave.AlTeclear = func(e *fyne.KeyEvent) bool {
		if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
			p.abrirConCertificado()
			return true
		}
		return false
	}
	partes := []fyne.CanvasObject{
		ui.NuevoRotulo(p.t("pdf.certificate.title"), tema.TextoLG, ui.SemiNegrita, "text"),
		parrafoCentrado(p.t("pdf.certificate.help"), tema.TextoSM, "text-muted", anchoFormularioClave),
		conRotulo(p.t("pdf.dialog.firmar.p12"), container.New(ui.Fila{Hueco: tema.Espacio(1)}, fila...)),
		conRotulo(p.t("pdf.dialog.firmar.p12Clave"), f.clave),
	}
	if p.ErrorClave != "" {
		partes = append(partes, ui.NuevoParrafo(p.ErrorClave, tema.TextoSM, ui.Normal, "danger-text", v).A(anchoFormularioClave))
	}
	partes = append(partes, abrir)
	return container.New(centradoEnTodo{relleno: tema.Espacio(6)},
		container.New(ui.Columna{Hueco: tema.Espacio(4), Encaja: true}, partes...))
}

// elegirCertificado abre el selector del sistema con el `accept` de la web.
func (p *Pantalla) elegirCertificado() {
	go func() {
		rutas, err := ficheros.ElegirConTipos(p.t("pdf.dialog.firmar.p12"), "p12", "pfx")
		if err != nil || len(rutas) == 0 {
			return
		}
		datos, err := os.ReadFile(rutas[0])
		if err != nil {
			return
		}
		fyne.Do(func() {
			if p.cert == nil {
				clear(datos)
				return
			}
			clear(p.cert.p12.datos)
			p.cert.p12 = ficheroElegido{nombre: filepath.Base(rutas[0]), datos: datos}
			p.Recomponer()
		})
	}()
}

// abrirConCertificado pide la ficha al motor y abre con ella, como una contraseña.
func (p *Pantalla) abrirConCertificado() {
	doc, f := p.doc, p.cert
	if doc == nil || f == nil || f.p12.datos == nil || p.abriendoCert {
		return
	}
	p12, clave := f.p12.datos, f.clave.Texto()
	p.abriendoCert = true
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		ficha, err := doc.FichaDeCertificado(ctx, p12, clave)
		fyne.Do(func() {
			defer p.avisarRed()
			p.abriendoCert = false
			if p.doc != doc {
				return
			}
			if err != nil {
				p.ErrorClave = p.mensajeDeError(err, "pdf.error.open")
				p.Recomponer()
				return
			}
			p.cargar(ficha)
		})
	}()
}

// FichaDeCertificado abre con un `.p12` el documento cifrado para él: lo que vuelve es
// la ficha con que se abre desde entonces, en vez de una contraseña.
func (d *Documento) FichaDeCertificado(ctx context.Context, pkcs12 []byte, claveP12 string) (string, error) {
	doc, _ := d.paraElMotor()
	return d.pdf.FichaDeCertificado(ctx, doc, []api.PDFParte{{Campo: "pkcs12", Nombre: "certificado.p12", Datos: pkcs12}}, claveP12)
}
