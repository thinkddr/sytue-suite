// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"io"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// # El Drive de la bóveda en el buzón privado (ADR 0086)
//
// Con el correo en la bóveda, «Guardar en Drive» y «Adjuntar de Drive» van al Drive de
// la bóveda de la persona, no al del servidor: lo que se guarda sale de un mensaje ya
// descifrado y no puede acabar en claro en el servidor, y lo que se adjunta baja
// descifrado de este dispositivo. Ese Drive no está abierto de antemano: se abre la
// primera vez que hace falta, y quien lo pide ESPERA a que abra (`abrir`), así que la
// acción que pulsó la persona se completa sola. Por eso cada operación empieza
// pidiéndolo, en vez de llevar un cliente fijo desde el arranque.
//
// Un fichero de la bóveda no tiene enlace que nadie más pueda abrir —el servidor no lo
// puede leer—, así que «Adjuntar de Drive» lo baja entero y lo adjunta con sus bytes,
// como «Adjuntar del equipo», y no como enlace.

// driveCifrado es el Drive de la bóveda como Guardador y ExploradorDrive.
type driveCifrado struct {
	// abrir da el Drive de la bóveda abierto, esperando a que abra si hace falta.
	abrir func(context.Context) (*api.Drive, error)
	// motivo es, de un error de abrir, la clave del texto que dice por qué no abrió
	// ("" si no lo sabe).
	motivo func(error) string
}

var (
	_ Guardador       = (*driveCifrado)(nil)
	_ ExploradorDrive = (*driveCifrado)(nil)
)

// GuardarAdjunto lo deja en «Attachments» del Drive de la bóveda, con un nombre libre.
func (d *driveCifrado) GuardarAdjunto(ctx context.Context, nombre, tipo string, contenido []byte) (api.Referencia, error) {
	drive, err := d.abrir(ctx)
	if err != nil {
		return api.Referencia{}, err
	}
	return drive.GuardarAdjunto(ctx, nombre, tipo, contenido)
}

func (d *driveCifrado) Root(ctx context.Context) (api.Folder, error) {
	drive, err := d.abrir(ctx)
	if err != nil {
		return api.Folder{}, err
	}
	return drive.Root(ctx)
}

func (d *driveCifrado) Children(ctx context.Context, carpeta, cursor string) (api.Children, error) {
	drive, err := d.abrir(ctx)
	if err != nil {
		return api.Children{}, err
	}
	return drive.Children(ctx, carpeta, cursor)
}

// bajar es el fichero entero, descifrado en este dispositivo, como adjunto: con el tipo
// que guardó Drive y, si no lo sabe, el de su extensión.
func (d *driveCifrado) bajar(ctx context.Context, f api.File) (eml.Adjunto, error) {
	if f.SizeBytes > topeAdjunto {
		return eml.Adjunto{}, errAdjuntoMuyGrande
	}
	drive, err := d.abrir(ctx)
	if err != nil {
		return eml.Adjunto{}, err
	}
	r, err := drive.Download(ctx, f.ID)
	if err != nil {
		return eml.Adjunto{}, err
	}
	defer r.Close()
	datos, err := io.ReadAll(io.LimitReader(r, topeAdjunto+1))
	if err != nil {
		return eml.Adjunto{}, err
	}
	if int64(len(datos)) > topeAdjunto {
		return eml.Adjunto{}, errAdjuntoMuyGrande
	}
	tipo := f.ContentType
	if tipo == "" {
		tipo = tipoPorExtension(f.Name)
	}
	return eml.Adjunto{Nombre: f.Name, Tipo: tipo, Datos: datos}, nil
}

// bajarPorID resuelve el fichero por identificador en el Drive de la bóveda y lo descarga
// descifrado como adjunto.
func (d *driveCifrado) bajarPorID(ctx context.Context, id string) (eml.Adjunto, error) {
	drive, err := d.abrir(ctx)
	if err != nil {
		return eml.Adjunto{}, err
	}
	f, err := drive.File(ctx, id)
	if err != nil {
		return eml.Adjunto{}, err
	}
	return d.bajar(ctx, f)
}

// ConDriveCifrado engancha el Drive de la bóveda (el buzón privado): «Guardar en Drive»
// guarda en su «Attachments» y «Adjuntar de Drive» lo navega y adjunta el fichero
// descifrado. abrir lo da abierto, esperando a que abra; motivo dice, de un error suyo,
// la clave del texto que explica por qué no abrió ("" si no lo sabe), y es lo que se
// cuenta en vez de «inténtalo de nuevo» cuando reintentar no lo arregla.
func (b *Buzon) ConDriveCifrado(abrir func(context.Context) (*api.Drive, error), motivo func(error) string) *Buzon {
	if abrir == nil {
		return b.ConDrive(nil)
	}
	d := &driveCifrado{abrir: abrir, motivo: motivo}
	b.ConDrive(d)
	// Sin URL pública: un enlace al Drive del servidor apuntaría a otro Drive.
	b.driveCifrado, b.URLDrive = d, ""
	return b
}

// motivoDrive es, de un fallo del Drive de la bóveda, la clave del texto que dice por
// qué no abrió; "" con el Drive del servidor o sin motivo conocido.
func (b *Buzon) motivoDrive(err error) string {
	if b.driveCifrado == nil || b.driveCifrado.motivo == nil || err == nil {
		return ""
	}
	return b.driveCifrado.motivo(err)
}
