// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"path"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Descargar reducida y copiar la imagen (`lib/imagenLocal.ts` de la web).

// reducida es un tamaño de «Descargar reducida» y la variante del servicio que lo trae.
type reducida struct {
	lado     int
	variante string
}

var reducidas = []reducida{{2048, api.PhotoPreview}, {3200, api.PhotoLarge}}

// reducidasDe son las que son de verdad más pequeñas que la foto.
func reducidasDe(f api.Photo) []reducida {
	var out []reducida
	for _, r := range reducidas {
		if max(f.Width, f.Height) > r.lado {
			out = append(out, r)
		}
	}
	return out
}

// nombreReducido es «IMG_1.heic» → «IMG_1 (2048).jpg»: el tamaño en el nombre, para no
// confundirla con la entera.
func nombreReducido(nombre string, lado int, datos []byte) string {
	ext := "jpg"
	if bytes.HasPrefix(datos, []byte("\x89PNG")) {
		ext = "png"
	}
	return fmt.Sprintf("%s (%d).%s", strings.TrimSuffix(nombre, path.Ext(nombre)), lado, ext)
}

// descargarReducida guarda la foto a ese tamaño en la carpeta de descargas.
func (a *App) descargarReducida(f api.Photo, r reducida) {
	fuente := a.fuenteDe(f)
	if a.Guardar == nil || !fuente.disponible() {
		return
	}
	gen, huella := a.gen, a.Huella(f.ID)
	a.avisarVisor(a.v.T.T("gallery.downloadingNative", i18n.Vars{"count": 1}))
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		datos, err := fuente.reducida(c, f, huella, r)
		defer clear(datos)
		if err == nil {
			err = vida.Err()
		}
		if err == nil {
			_, err = a.Guardar(nombreReducido(f.Name, r.lado, datos), datos)
		}
		if err != nil {
			//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
			a.hilo(gen, func() { a.avisarVisor(a.v.Traduce("viewer.downloadReducedFailed")) })
		}
	})
}

// ponerImagen es portapapeles.PonerImagenPNG; las pruebas no tocan el del sistema.
var ponerImagen = portapapeles.PonerImagenPNG

// copiarImagen deja la foto, con su receta y al tamaño del visor, en el portapapeles.
func (a *App) copiarImagen(f api.Photo) {
	e, fuente := a.vis, a.fuenteDe(f)
	if e == nil || e.copiando || !fuente.disponible() {
		return
	}
	e.copiando = true
	a.pintarVisor()
	gen, huella := a.gen, a.Huella(f.ID)
	a.enSesion(func(vida context.Context) {
		c, fin := context.WithTimeout(vida, 2*time.Minute)
		defer fin()
		datos, err := fuente.reducida(c, f, huella, reducidas[len(reducidas)-1])
		if err == nil {
			datos, err = comoPNG(datos)
		}
		if err == nil {
			err = ponerImagen(c, datos)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.vis != e {
				return
			}
			e.copiando, e.aviso = false, a.v.Traduce("viewer.imageCopied")
			if err != nil {
				e.aviso = a.v.Traduce("viewer.copyImageFailed")
			}
			a.pintarVisor()
		})
	})
}

func comoPNG(datos []byte) ([]byte, error) {
	img, formato, err := image.Decode(bytes.NewReader(datos))
	if err != nil || formato == "png" {
		return datos, err
	}
	var out bytes.Buffer
	err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&out, img)
	return out.Bytes(), err
}
