// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// # Llegar al redactor desde otra app
//
// «Adjuntar a un correo» de Sytue Drive —y el ERP, que deja escrito el correo de una
// factura— abren Sytue Mail por su esquema con `action=compose` y lo que haya que poner:
// destinatario, asunto, cuerpo y ficheros de Drive (`api.LeerRedactar`). Es el
// `useEffect` de MailApp.tsx que atiende ese enlace. Los ficheros llegan como los de
// «Adjuntar desde Drive» (elegirdrive.go): por REFERENCIA, en fichas sin tamaño.

// Resolutor es lo que hace falta para pintar un fichero que llega solo con su id. Lo
// cumple *api.Drive, que es el mismo de `ConDrive`.
type Resolutor interface {
	File(ctx context.Context, id string) (api.File, error)
}

var _ Resolutor = (*api.Drive)(nil)

// topeDrive es el de `/api/drive-files`: lo que tiene sentido adjuntar de una vez, y sin
// tope un enlace fabricado a mano encargaría cientos de consultas con un clic.
const topeDrive = 20

// RedactarDesde abre el redactor con lo que trae el enlace. Los ids de Drive se resuelven
// antes a nombre y enlace con el token de quien abre, en paralelo y dejando fuera los que
// ya no existen o no puede ver. Si no se resuelve NINGUNO, no se abre un redactor vacío
// fingiendo que funcionó: se dice que no se pudo (`compose.driveIntentFailed`).
//
// Los adjuntos con sus bytes (Sytue Office: lo que otra app de este equipo deja para
// Mail) van al borrador como los del equipo; si el enlace pedía alguno que no se pudo
// recoger, se dice (`compose.attachFailed`) y el redactor se abre con lo demás.
func (b *Buzon) RedactarDesde(r api.Redactar) {
	br := Borrador{Para: r.Para, Cc: r.Cc, Asunto: r.Asunto, Cuerpo: ConFirma(r.Cuerpo, b.firmaDe(""), false)}
	for _, a := range r.Adjuntos {
		br.Adjuntos = append(br.Adjuntos, eml.Adjunto{Nombre: a.Nombre, Tipo: a.Tipo, Datos: a.Datos})
	}
	if r.SinAdjuntar > 0 {
		b.avisar(ui.AvisoPeligro, "compose.attachFailed", nil)
	}
	if len(r.Drive) == 0 {
		b.empezar(br)
		return
	}
	ids := r.Drive[:min(len(r.Drive), topeDrive)]
	if b.driveCifrado != nil {
		dc := b.driveCifrado
		pedir(b, func(ctx context.Context) ([]eml.Adjunto, error) {
			out := make([]eml.Adjunto, len(ids))
			var wg sync.WaitGroup
			for i, id := range ids {
				wg.Go(func() {
					if a, err := dc.bajarPorID(ctx, id); err == nil {
						out[i] = a
					}
				})
			}
			wg.Wait()
			return slices.DeleteFunc(out, func(a eml.Adjunto) bool { return a.Nombre == "" }), nil
		}, func(as []eml.Adjunto, _ error) {
			if len(as) == 0 {
				b.avisar(ui.AvisoPeligro, "compose.driveIntentFailed", nil)
				return
			}
			br.Adjuntos = append(br.Adjuntos, as...)
			b.empezar(br)
		})
		return
	}
	res, ok := b.Explorador.(Resolutor)
	if !ok || b.URLDrive == "" {
		b.avisar(ui.AvisoPeligro, "compose.driveIntentFailed", nil)
		return
	}
	pedir(b, func(ctx context.Context) ([]EnlaceDrive, error) {
		out := make([]EnlaceDrive, len(ids))
		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Go(func() {
				if f, err := res.File(ctx, id); err == nil {
					out[i] = EnlaceDrive{Nombre: f.Name, URL: EnlaceDeFichero(b.URLDrive, id)}
				}
			})
		}
		wg.Wait()
		return slices.DeleteFunc(out, func(e EnlaceDrive) bool { return e.URL == "" }), nil
	}, func(ds []EnlaceDrive, _ error) {
		if len(ds) == 0 {
			b.avisar(ui.AvisoPeligro, "compose.driveIntentFailed", nil)
			return
		}
		br.Drive = ds
		b.empezar(br)
	})
}
