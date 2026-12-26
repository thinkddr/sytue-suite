// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// LO QUE NO SE PUEDE LEER SE APARTA.
//
// Un solo registro que no era lo que se selló, que ya no estaba en el servidor o que esta
// versión no entiende cerraba el buzón ENTERO: no salía ni un mensaje. Ahora no sale él, se
// cuenta (Ilegibles) y la app lo dice. No se da por bueno, no se escribe encima y no se
// borra; una versión que lo entienda lo enseñará.
//
// No poder leer AHORA es otra cosa: sin red o con la sesión caducada se sigue diciendo que no
// se pudo, que con un buzón a medias nadie sabría lo que falta.

// ilegible dice si un fallo al leer un registro es suyo y para siempre.
func ilegible(ctx context.Context, err error) bool {
	return err != nil && ctx.Err() == nil &&
		(errors.Is(err, ErrRecord) || errors.Is(err, ErrNotFound) || errors.Is(err, api.ErrMailTooLarge) || pqvault.Unreadable(err))
}

// recorrer da a uno cada documento vivo de ese tipo y dice cuántos se han apartado: los que no
// se pueden leer, los que uno rechaza con ErrRecord y los que quedaron con versiones que no se
// supieron unir (a_la_vez.go).
func (r *Repository) recorrer(ctx context.Context, s storage.AtomicCatalogSnapshot, typ string, uno func(id string, raw []byte) error) (int, error) {
	apartados := 0
	for i := 0; i < len(s.Heads); {
		version, primera := s.Heads[i], i
		for i < len(s.Heads) && s.Heads[i].ObjectID == version.ObjectID {
			i++
		}
		h, err := decodeHeader(version)
		if err != nil || h.Type != typ {
			continue // de una versión más nueva (tiposConocidos), o sin cabecera (sinCabecera)
		}
		if i-primera > 1 {
			apartados++
			continue
		}
		if version.Commit.State == "deleted" {
			continue
		}
		raw, err := r.readDocument(ctx, version)
		if err == nil {
			err = uno(h.ID, raw)
			clear(raw)
		}
		if ilegible(ctx, err) {
			apartados++
			continue
		}
		if err != nil {
			return apartados, err
		}
	}
	return apartados, ctx.Err()
}

// sinCabecera cuenta los que no se sabe ni de qué son.
func sinCabecera(s storage.AtomicCatalogSnapshot) int {
	objetos := map[string]bool{}
	for _, version := range s.Heads {
		if _, err := decodeHeader(version); err != nil && !errors.Is(err, errTipoDesconocido) {
			objetos[version.ObjectID] = true
		}
	}
	return len(objetos)
}

// propio descodifica en value un documento que lleva dentro su propio id.
func propio(raw []byte, id string, value any) error {
	var de struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(raw, &de) != nil || de.ID != id || json.Unmarshal(raw, value) != nil {
		return ErrRecord
	}
	return nil
}

// Ilegibles es cuánto hay en el buzón que no se puede enseñar.
func (r *Repository) Ilegibles(parent context.Context) (int, error) {
	var out int
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		var err error
		out, err = r.ilegibles(ctx, s)
		return err
	})
	return out, err
}

func (r *Repository) ilegibles(ctx context.Context, s storage.AtomicCatalogSnapshot) (int, error) {
	total := sinCabecera(s)
	for typ, leer := range map[string]func(string, []byte) error{
		"message": func(id string, raw []byte) error {
			_, documento, err := decodeMessage(raw, id)
			clear(documento.Envelope)
			return err
		},
		"mailbox": func(id string, raw []byte) error { return propio(raw, id, &api.Mailbox{}) },
		"label":   func(id string, raw []byte) error { return propio(raw, id, &api.MailLabel{}) },
		"filter":  func(id string, raw []byte) error { _, _, err := reglaDe(raw, id); return err },
	} {
		apartados, err := r.recorrer(ctx, s, typ, leer)
		if err != nil {
			return total, err
		}
		total += apartados
	}
	return total, nil
}
