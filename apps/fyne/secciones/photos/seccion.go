// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package photos es Sytue Photos como sección (`apps/fyne/conjunto`): lo que era
// `cmd/photos/main.go` menos lo que es del proceso. `cmd/photos` la ejecuta sola
// (`conjunto.SoloCon`, con su identificador y su tarea en fondo); Sytue One, en las
// tiendas de Apple, la lleva dentro.
//
// Habla con syphotos en directo y con el token de la sesión transversal, sin pasar por
// el BFF de la web, y con Drive —donde viven los originales— para subir. Con la cuenta
// ya migrada a Matrix (ADR 0086), con su repositorio privado.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, con `s`, `a`, `w` y
// `tr` sacados del Contexto. La copia de seguridad con la app cerrada
// (`sesion.TareaEnFondoEscritorio`) es del proceso y se queda en `cmd/photos`: la
// sección no la conoce.
package photos

import (
	"context"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// anchoInicial es el ancho con el que la galería calcula su primera rejilla: el de la
// ventana que abre conjunto.Solo, el mismo con el que se midió la web (1280×800).
const anchoInicial = 1280

func init() { catalogos.Registrar("photos", catalogos.Photos) }

// Seccion es Sytue Photos.
var Seccion = conjunto.Seccion{
	Producto:  "photos",
	Marca:     iconos.Photos,
	Traductor: photos.Traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// montar es el `main` de Sytue Photos entre la ventana y la barra.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor

	host, err := newPhotosStorage(s, a, w, tr)
	if err != nil {
		return nil, err
	}
	host.alFrente = c.Activa
	s.RutaPropiaDe(c.Producto, func(u *url.URL) bool {
		return photos.TokenDeEnlace(u) != "" || photos.AlbumDeEnlace(u) != "" || photos.AlbumPropioDeEnlace(u) != "" || api.LeerAccion("photos", u) == "upload"
	})
	// Un álbum (también la fila de un widget) o «Añadir fotos» del widget; si llega
	// con la app arrancando, al montar la galería.
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) { fyne.Do(func() { host.atender(u) }) })
	s.AlAbrirFicheroDe(c.Producto, host.OpenDriveFile)
	soltar.AlArrastrar(w, func(active bool) {
		if current := host.presenter.Load(); current != nil {
			current.app.Arrastrando(active)
		}
	})
	s.AlFondo(func() {
		if current := host.presenter.Load(); current != nil {
			current.app.AlFondo()
		}
	})
	s.AlVolver(func() {
		if current := host.presenter.Load(); current != nil {
			current.app.AlVolver()
		}
	})
	montada := &conjunto.Montada{
		Objeto: host.slot,
		// Con interfaz: lanzada por iOS solo para el widget no se pide la fototeca, ni se
		// toca la galería del sistema.
		Arrancar: host.photos.Start,
		Cerrar:   host.Close,
	}
	if necesitaResidente(a.Metadata().ID) {
		montada.Bucle = func() { ejecutarPhotosResidente(a, w, s, host) }
	}
	return montada, nil
}

// guardarEnGaleria deja los bytes en un fichero temporal y de ahí en la galería del
// sistema, que pide un fichero.
func guardarEnGaleria(p *photos.App, nombre string, datos []byte) error {
	f, err := os.CreateTemp("", "sytue-guardar-*"+filepath.Ext(nombre))
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(datos)
	if cerrar := f.Close(); err == nil {
		err = cerrar
	}
	if err != nil {
		return err
	}
	c, fin := context.WithTimeout(context.Background(), 2*time.Minute)
	defer fin()
	return p.GuardarEnGaleria(c, f.Name(), nombre)
}

// leer trae entera una variante: la Fototeca guarda los bytes, no el flujo.
func leer(r io.ReadCloser, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	return io.ReadAll(r)
}
