// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"cmp"
	"context"
	"slices"
)

// Varias personas firman EN ORDEN (mig. 0034 de Docs): cada una recibe el PDF cuando la
// anterior lo ha firmado, ya con su firma. Con caducidad y recordatorios, que valen igual
// para una sola.

// PDFMaxFirmantes son las personas que caben en una cadena (store.MaxFirmantesEnCadena).
const PDFMaxFirmantes = 10

// Los estados que solo tienen sentido con turno o con caducidad.
const (
	PDFFirmaEnEspera = "en_espera"
	PDFFirmaVencida  = "caducada"
)

// PDFPedirFirma es lo que se pide sobre un PDF.
type PDFPedirFirma struct {
	// Firmantes son su correo o su @usuario, en el orden en que firman.
	Firmantes []string
	Mensaje   string
	// Confirmar es el `confirm` de [PDFFirmaDeFuera]: que el PDF salga por un enlace de
	// Drive hacia ESA persona de otra organización (ADR 0057). Solo con una.
	Confirmar string
	// CaducaDias es a los cuántos días deja de poder firmarse, y RecordarDias cada cuántos
	// se le recuerda a quien tiene el turno; 0, nunca.
	CaducaDias, RecordarDias int
}

// PedirFirma pide que firmen el PDF de `ruta`. Si la persona es de otra organización y no se
// confirmó, el servicio no crea nada y contesta con [PDFFirmaDeFuera].
func (p *PDF) PedirFirma(ctx context.Context, ruta string, x PDFPedirFirma) error {
	f, err := p.PorRuta(ctx, ruta)
	if err != nil {
		return err
	}
	cuerpo := map[string]any{
		"file_id": f.ID, "path": ruta, "message": x.Mensaje, "confirm": x.Confirmar,
		"expires_in_days": x.CaducaDias, "remind_every_days": x.RecordarDias,
	}
	if len(x.Firmantes) == 1 {
		cuerpo["email"] = x.Firmantes[0]
	} else {
		firman := make([]map[string]string, len(x.Firmantes))
		for i, quien := range x.Firmantes {
			firman[i] = map[string]string{"email": quien}
		}
		cuerpo["signers"] = firman
	}
	// Una sola contesta la petición y una cadena todas las suyas: la lista se vuelve a pedir.
	_, err = PostJSON[struct{}](ctx, p.motor, "/pdf/signature-requests", cuerpo)
	return err
}

// PedidasDe son las pedidas del fichero de `ruta`, agrupadas: cada cadena junta y en su
// orden, cada suelta sola; lo más reciente antes (`pedidasDe` de la web). Una cadena es de
// la ruta de su primera persona: las siguientes cambian de ruta al firmar la anterior.
func (ps PDFPeticionesFirma) PedidasDe(ruta string) [][]PDFPeticionFirma {
	cadenas := map[string][]PDFPeticionFirma{}
	for _, x := range ps.Pedidas {
		if x.Cadena != "" {
			cadenas[x.Cadena] = append(cadenas[x.Cadena], x)
		}
	}
	var grupos [][]PDFPeticionFirma
	for _, x := range ps.Pedidas {
		if x.Ruta != ruta || x.Turno != 0 {
			continue
		}
		grupo := []PDFPeticionFirma{x}
		if x.Cadena != "" {
			grupo = cadenas[x.Cadena]
			slices.SortStableFunc(grupo, func(a, b PDFPeticionFirma) int { return cmp.Compare(a.Turno, b.Turno) })
		}
		grupos = append(grupos, grupo)
	}
	slices.SortStableFunc(grupos, func(a, b []PDFPeticionFirma) int { return b[0].Creada.Compare(a[0].Creada) })
	return grupos
}
