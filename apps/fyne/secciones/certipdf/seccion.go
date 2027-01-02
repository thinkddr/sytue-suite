// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package certipdf es Sytue CertiPDF como sección (`apps/fyne/conjunto`): lo que era
// `cmd/certipdf` menos lo que es del proceso. `cmd/certipdf` la ejecuta sola
// (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la lleva dentro.
//
// Es la CUARTA de la ofimática, con Docus, Calcus y Diapos. Comparte con ellas el
// catálogo de idioma ([catalogos.Docs]) porque en la web montan el mismo paquete
// (`@sytue/office`); NO comparte el cromo del editor, y el porqué está en el comentario
// del paquete `apps/certipdf`.
//
// Los documentos viven en el repositorio PRIVADO de Drive del dispositivo verificado:
// aquí ya no se construye el cliente legible del servicio de transformación. Abrir,
// guardar, copiar, renombrar, papelera, texto, render, formularios, anotaciones,
// protección, censura, compresión, recorte, imágenes y PDF/A se ejecutan en LOCAL; lo
// que no tiene implementación local sigue BLOQUEADO, sin caer al servicio. Sin
// dispositivo verificado no hay portada legible.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, como en
// `secciones/bases`; el resto (private.go, control.go) se ha movido tal cual.
package certipdf

import (
	"log/slog"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/certipdf"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func init() { catalogos.Registrar("pdf", catalogos.Docs) }

// Seccion es Sytue CertiPDF.
var Seccion = conjunto.Seccion{
	Producto: "pdf",
	Marca:    iconos.PDF,
	// El catálogo de la ofimática, el de Docus, Calcus y Diapos.
	Traductor: func(l i18n.Locale) (*i18n.Translator, error) {
		return i18n.New(l, i18n.Common(), catalogos.Docs())
	},
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// montar es el `main` de Sytue CertiPDF entre la ventana y la barra. Sin almacenamiento
// no apunta nada: el `main` tampoco lo hacía.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor

	storage, err := newPDFStorage(s, a, w, tr)
	if err != nil {
		return nil, err
	}
	storage.alFrente = c.Activa
	// La paleta de la suite es la de la barra, que con otra sección al frente es de esa.
	var paletaDeLaBarra func() *ui.PaletaDeLaSuite
	storage.paleta = func() *ui.PaletaDeLaSuite {
		if paletaDeLaBarra == nil || !c.Activa() {
			return nil
		}
		return paletaDeLaBarra()
	}
	// Un PDF pulsado en Drive llega como `sytue-pdf:/pdf?path=…&volver=…`: CertiPDF
	// abre por RUTA y no por identificador, que es lo que acepta su página en la
	// web. Sin repositorio montado el fallo es explícito, como el de Photos.
	s.AlAbrirFicheroDe(c.Producto, storage.abrirFichero)
	// Mientras se arrastra por encima, la zona de abrir de la portada se enciende.
	soltar.AlArrastrar(w, func(activa bool) {
		if vista := storage.vista.Load(); vista != nil {
			vista.pantalla.ArrastrarEncima(activa)
		}
	})
	// Un PDF de la máquina —soltado en la ventana, con «Abrir con» o en los
	// argumentos— se sube a la carpeta «PDF» del repositorio privado y se abre,
	// como «abrir un PDF del ordenador».
	s.AceptarFicheros(w, tr.T("pdf.error.open", nil), tr.T("pdf.error.upload", nil))
	return &conjunto.Montada{
		Objeto: storage.Objeto(),
		// CertiPDF sirve sin sesión (abre PDF del equipo) y lo dice su portada.
		Barra:        func(b *ui.BarraSuite) { b.ConSinSesionPropia(); paletaDeLaBarra = b.Paleta },
		AlActivar:    storage.usarPaleta,
		AlDesactivar: storage.soltarPaleta,
		// Con interfaz: lanzada por iOS solo para el widget no se pide nada.
		Arrancar: storage.Start,
		// Con respuestas del formulario sin guardar se pregunta, con la sección a la vista,
		// y al descartarlas se cierra.
		AntesDeCerrar: func() bool {
			vista := storage.vista.Load()
			if vista == nil || !vista.pantalla.HayRespuestas() {
				return true
			}
			if !c.Activa() {
				if err := c.Abrir(c.Producto, ""); err != nil {
					slog.Info("certipdf: no se ha podido pasar al frente", "error", err)
				}
			}
			vista.pantalla.PreguntarSiHayRespuestas(c.Cerrar)
			return false
		},
		// La voz del sistema no se calla sola al cerrar: sigue en su propio proceso.
		Cerrar: storage.Close,
	}, nil
}
