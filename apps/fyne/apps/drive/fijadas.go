// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"encoding/json"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// # Carpetas fijadas en el menú (`lib/fijadas.ts`)
//
// En este dispositivo se guardan, por persona, solo sus ids: el nombre de una carpeta va
// cifrado y no puede quedar escrito en claro. Los nombres se leen con la sesión abierta y
// viven en memoria.

// Almacen guarda preferencias pequeñas de quien ha entrado; lo cumple `sesion.PorPersona`
// (y `local.Personal` en Sytue Office). Nil: fijar no se ofrece.
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

const (
	claveFijadas = "drive-fijadas"
	maxFijadas   = 20
)

// LeerFijadas son los ids guardados; lo que no se entiende es que no hay ninguna.
func LeerFijadas(a Almacen) []string {
	if a == nil {
		return nil
	}
	var ids []string
	if json.Unmarshal([]byte(a.Leer(claveFijadas)), &ids) != nil {
		return nil
	}
	ids = slices.DeleteFunc(ids, func(id string) bool { return id == "" })
	return ids[:min(len(ids), maxFijadas)]
}

// alternarFijada pone o quita una. Con el tope lleno sale la más antigua.
func alternarFijada(ids []string, id string) []string {
	if i := slices.Index(ids, id); i >= 0 {
		return slices.Delete(slices.Clone(ids), i, i+1)
	}
	ids = append(slices.Clone(ids), id)
	return ids[max(len(ids)-maxFijadas, 0):]
}

// accionesFijar es «Fijar en el menú» o «Quitar del menú» de una carpeta.
func (p *Pantalla) accionesFijar(el Elemento) []accionMenu {
	if p.Almacen == nil || !el.Carpeta || el.ID == "" {
		return nil
	}
	clave := "files.pin"
	if slices.Contains(LeerFijadas(p.Almacen), el.ID) {
		clave = "files.unpin"
	}
	return []accionMenu{{texto: p.tr.T(clave, nil), icono: iconos.Clip, hacer: func() { p.fijar(el) }}}
}

// fijar pone la carpeta en el menú o la quita. Se llama en la rutina de la interfaz.
func (p *Pantalla) fijar(el Elemento) {
	ids, err := json.Marshal(alternarFijada(LeerFijadas(p.Almacen), el.ID))
	if err != nil {
		return
	}
	p.Almacen.Poner(claveFijadas, string(ids))
	p.enSegundoPlano(p.cargarFijadas)
}

// cargarFijadas trae el nombre de cada una. La que esté en la papelera o ya no exista no
// sale; si vuelve, vuelve. Corre fuera de la interfaz.
func (p *Pantalla) cargarFijadas() {
	if p.svc == nil || p.Almacen == nil {
		return
	}
	ids := LeerFijadas(p.Almacen)
	lista := make([]Elemento, 0, len(ids))
	for _, id := range ids {
		ctx, cancelar := p.ctx()
		f, err := p.svc.Folder(ctx, id)
		cancelar()
		if err == nil && f.DeletedAt == nil {
			lista = append(lista, DeCarpeta(f))
		}
	}
	enHilo(func() {
		// Si se fijó otra mientras tanto, lo de esta vuelta ya no vale.
		if !p.dentro || !slices.Equal(ids, LeerFijadas(p.Almacen)) ||
			slices.EqualFunc(lista, p.lateral.Fijadas, func(a, b Elemento) bool { return a.ID == b.ID && a.Nombre == b.Nombre }) {
			return
		}
		p.lateral.Fijadas = lista
		p.Repintar()
	})
}
