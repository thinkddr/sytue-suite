// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// ordenFotos es en qué orden se ven las fotos de un álbum. Es de lectura y de este
// dispositivo: la portada, el enlace público y lo que ve otra persona no cambian. La web
// hace lo mismo en `lib/ordenFotos.ts`, con los mismos casos (`testdata/album.json`).
type ordenFotos string

// Los cuatro, en el orden del selector.
const (
	fotosAnyadidas ordenFotos = "anyadidas" // el del servicio, el de siempre
	fotosNuevas    ordenFotos = "nuevas"
	fotosAntiguas  ordenFotos = "antiguas"
	fotosNombre    ordenFotos = "nombre"
)

// ordenesFotos son las opciones y cómo se llama cada una.
var ordenesFotos = []struct {
	orden ordenFotos
	clave string
}{
	{fotosAnyadidas, "album.sort.added"},
	{fotosNuevas, "album.sort.newest"},
	{fotosAntiguas, "album.sort.oldest"},
	{fotosNombre, "albums.sort.title"},
}

// ordenarFotos devuelve una copia en ese orden. A igualdad, el id menor: dos fotos iguales
// no pueden bailar entre recargas.
func ordenarFotos(fotos []api.Photo, orden ordenFotos, l i18n.Locale) []api.Photo {
	out := slices.Clone(fotos)
	var f func(a, b api.Photo) int
	switch orden {
	case fotosNuevas:
		f = func(a, b api.Photo) int { return b.TakenAt.Compare(a.TakenAt) }
	case fotosAntiguas:
		f = func(a, b api.Photo) int { return a.TakenAt.Compare(b.TakenAt) }
	case fotosNombre:
		porTexto := comparadorDeTitulos(l)
		f = func(a, b api.Photo) int { return porTexto(a.Name, b.Name) }
	default:
		return out
	}
	slices.SortStableFunc(out, func(a, b api.Photo) int { return cmp.Or(f(a, b), strings.Compare(a.ID, b.ID)) })
	return out
}

// buscarEnAlbum son las que coinciden con lo escrito en el nombre, la descripción o las
// etiquetas.
func buscarEnAlbum(fotos []api.Photo, texto string) []api.Photo {
	if strings.TrimSpace(texto) == "" {
		return fotos
	}
	out := make([]api.Photo, 0, len(fotos))
	for _, f := range fotos {
		if coincide(texto, append([]string{f.Name, f.Description}, f.Tags...)...) {
			out = append(out, f)
		}
	}
	return out
}

// ordenesGuardados son los órdenes elegidos, por álbum.
func (a *App) ordenesGuardados() map[string]ordenFotos {
	guardados := map[string]ordenFotos{}
	if json.Unmarshal([]byte(a.leerPersonal(claveOrdenFotos)), &guardados) != nil || guardados == nil {
		return map[string]ordenFotos{}
	}
	return guardados
}

// ordenDeFotos es el de ese álbum, o el de siempre.
func (a *App) ordenDeFotos(album string) ordenFotos {
	o := a.ordenesGuardados()[album]
	if slices.Contains([]ordenFotos{fotosNuevas, fotosAntiguas, fotosNombre}, o) {
		return o
	}
	return fotosAnyadidas
}

// ponerOrdenDeFotos lo recuerda. El de siempre no se guarda: se borra su entrada.
func (a *App) ponerOrdenDeFotos(album string, o ordenFotos) {
	guardados := a.ordenesGuardados()
	if o == fotosAnyadidas {
		delete(guardados, album)
	} else {
		guardados[album] = o
	}
	a.ponerJSON(claveOrdenFotos, guardados)
}
