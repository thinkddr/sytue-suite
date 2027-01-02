// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package biblioteca

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los medios de una presentación (los audios de su narración, [model.Medio]) son ficheros al
// lado del documento, `<id>.medios/<huella>`: se borran con él y viajan dentro de un `.diapos`,
// un `.pptx` o un `.odp`.

var _ api.DocsMedios = (*Biblioteca)(nil)

func (b *Biblioteca) rutaMedios(id string) string { return filepath.Join(b.dir, id+".medios") }

// GuardarMedio guarda un medio en el documento id.
func (b *Biblioteca) GuardarMedio(_ context.Context, id string, m model.Medio) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, err := b.vivo(id); err != nil {
		return err
	}
	return b.guardarMedio(id, m)
}

// guardarMedio comprueba y escribe un medio. Con b.mu.
func (b *Biblioteca) guardarMedio(id string, m model.Medio) error {
	m, err := model.NuevoMedio(m.Data)
	if err != nil {
		return err
	}
	dir := b.rutaMedios(id)
	ocupado := int64(0)
	entradas, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, e := range entradas {
		if e.Name() == m.ID {
			return nil
		}
		if i, err := e.Info(); err == nil {
			ocupado += i.Size()
		}
	}
	if ocupado+int64(len(m.Data)) > model.MaxMediosDocumento {
		return model.ErrMediosLlenos
	}
	return EscribirAtomico(filepath.Join(dir, m.ID), m.Data)
}

// LeerMedio lee un medio del documento id.
func (b *Biblioteca) LeerMedio(_ context.Context, id, medio string) (model.Medio, error) {
	b.mu.Lock()
	_, err := b.vivo(id)
	b.mu.Unlock()
	if err != nil {
		return model.Medio{}, err
	}
	return b.leerMedio(id, medio)
}

func (b *Biblioteca) leerMedio(id, medio string) (model.Medio, error) {
	if !model.IDDeMedio(medio) {
		return model.Medio{}, model.ErrNotFound
	}
	datos, err := os.ReadFile(filepath.Join(b.rutaMedios(id), medio)) //nolint:gosec // G304: el nombre es una huella (IDDeMedio)
	if errors.Is(err, fs.ErrNotExist) {
		return model.Medio{}, model.ErrNotFound
	}
	if err != nil {
		return model.Medio{}, err
	}
	return model.NuevoMedio(datos)
}

// lectorDeMedios lee los del documento id, para [model.CargarMedios].
func (b *Biblioteca) lectorDeMedios(id string) func(string) (model.Medio, error) {
	return func(medio string) (model.Medio, error) { return b.leerMedio(id, medio) }
}

// copiarMedios lleva a otro documento los medios que cita st. Con b.mu.
func (b *Biblioteca) copiarMedios(st *model.State, origen, destino string) error {
	medios, err := b.mediosCitados(origen, st)
	if err != nil {
		return err
	}
	return b.guardarMedios(destino, medios)
}

// guardarMedios guarda en el documento id los de un fichero. Con b.mu.
func (b *Biblioteca) guardarMedios(id string, medios []model.Medio) error {
	for _, m := range medios {
		if err := b.guardarMedio(id, m); err != nil {
			return err
		}
	}
	return nil
}

// mediosCitados son los que cita st y siguen ahí.
func (b *Biblioteca) mediosCitados(id string, st *model.State) (out []model.Medio, err error) {
	for _, medio := range model.MediosDe(model.Kind(b.tipo), st) {
		m, err := b.leerMedio(id, medio)
		if errors.Is(err, model.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
