// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Snapshot the explicit selection, not the paths. Changing a file on disk
// while the draft is open cannot change the contents sent to the provider.
func leerArchivoExterno(ruta string, restante int64) (api.ArchivoFormulario, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return api.ArchivoFormulario{}, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > restante {
		return api.ArchivoFormulario{}, errors.New("invalid file")
	}
	data, err := io.ReadAll(io.LimitReader(f, restante+1))
	if err != nil || int64(len(data)) != info.Size() {
		return api.ArchivoFormulario{}, errors.New("file changed")
	}
	return api.ArchivoFormulario{Campo: "file", Nombre: filepath.Base(ruta), Datos: data}, nil
}

func (c *conversacionExterna) seleccionarAdjuntos() {
	if c.ocupado || c.cargando || c.incierto || c.edicion != "" || c.sa.ElegirFicheros == nil || !c.capacidades.Attachments {
		return
	}
	elegidos := slices.Clone(c.archivos)
	c.ocupado = true
	c.pintar()
	pedirEn(c.ctx, c.sa, func(ctx context.Context) ([]api.ArchivoFormulario, error) {
		rutas, err := c.sa.ElegirFicheros()
		if err != nil {
			return nil, err
		}
		if len(rutas)+len(elegidos) > api.ExternalChatMaxFiles {
			return nil, errors.New("too many files")
		}
		restante := int64(api.ExternalChatMaxMB << 20)
		for _, f := range elegidos {
			restante -= int64(len(f.Datos))
		}
		for _, ruta := range rutas {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			a, err := leerArchivoExterno(ruta, restante)
			if err != nil {
				return nil, err
			}
			restante -= int64(len(a.Datos))
			elegidos = append(elegidos, a)
		}
		return elegidos, nil
	}, func(fs []api.ArchivoFormulario, err error) {
		if c.cerrado {
			return
		}
		c.ocupado = false
		if err != nil {
			c.sa.P.Avisar(ui.AvisoPeligro, c.sa.P.T.T("composer.attachments", nil)+" · "+limitesAdjuntosExternos(c.sa.P.T.Locale()))
		} else {
			c.archivos = fs
		}
		c.pintar()
		c.programarLectura()
	})
}

func limitesAdjuntosExternos(l i18n.Locale) string {
	return i18n.FormatNumber(l, api.ExternalChatMaxFiles) + " · " + i18n.FormatBytes(l, api.ExternalChatMaxMB<<20)
}

func (c *conversacionExterna) adjuntosExternos() []fyne.CanvasObject {
	if c.edicion != "" || c.sa.ElegirFicheros == nil {
		return nil
	}
	if !c.capacidades.Attachments {
		if c.incierto || c.entrada.Texto() != "" || len(c.archivos) > 0 {
			return nil
		}
		return []fyne.CanvasObject{c.boton("appConnection.authorize", func() {
			c.volverALista()
			if !c.lector {
				c.autorizar()
			}
		})}
	}
	b := c.boton("composer.uploadFile", c.seleccionarAdjuntos)
	b.Inerte = b.Inerte || c.incierto || len(c.archivos) >= api.ExternalChatMaxFiles
	hijos := []fyne.CanvasObject{container.NewBorder(nil, nil, b, nil, c.texto(limitesAdjuntosExternos(c.sa.P.T.Locale())))}
	for i, a := range c.archivos {
		quitar := c.boton("action.remove", func() { c.archivos = slices.Delete(c.archivos, i, i+1); c.pintar() })
		quitar.Inerte = quitar.Inerte || c.incierto
		hijos = append(hijos, container.NewBorder(nil, nil, nil, quitar, c.texto(a.Nombre)))
	}
	return hijos
}

func (c *conversacionExterna) archivoRecibido(m api.ExternalChatMessage, a api.ExternalChatFile) fyne.CanvasObject {
	if a.ID == "" || strings.HasPrefix(m.ID, "upload-") {
		return c.texto(a.Name)
	}
	b := c.boton("attachment.file", func() {
		instancia, remoto, hilo := c.instancia, c.remoto, c.hilo
		pedirEn(c.ctx, c.sa, func(ctx context.Context) (string, error) {
			body, err := c.sa.CuentasApps.ExternalChatDownload(ctx, instancia, remoto, m.ID, a.ID, hilo)
			if err != nil {
				return "", err
			}
			return guardarAdjuntoDescargado(Adjunto{Nombre: a.Name}, body)
		}, func(ruta string, err error) {
			if c.cerrado {
				return
			}
			if err != nil {
				c.sa.P.Avisar(ui.AvisoPeligro, c.sa.P.T.T("message.loadFailed", nil))
				return
			}
			if c.sa.Revelar != nil {
				c.sa.Lanzar(func() { _ = c.sa.Revelar(ruta) })
			}
		})
	})
	b.Texto = c.sa.P.T.T("attachment.download", i18n.Vars{"name": a.Name})
	return b
}
