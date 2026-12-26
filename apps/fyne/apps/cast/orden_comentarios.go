// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// Ordenar y buscar comentarios: la pareja de `ordenarHilos` en lib/comentarios.ts, con
// los mismos casos (testdata/comentarios.json).

const ordenMinuto = "minuto"

// Hilo es un comentario con sus respuestas.
type Hilo struct {
	Raiz       api.CastComment
	Respuestas []api.CastComment
}

// EnHilos agrupa los comentarios por el que abre cada hilo. Un hueco borrado sin
// respuestas no dice nada y no sale.
func EnHilos(lista []api.CastComment) []Hilo {
	respuestas := map[string][]api.CastComment{}
	for _, c := range lista {
		if c.ReplyTo != "" {
			respuestas[c.ReplyTo] = append(respuestas[c.ReplyTo], c)
		}
	}
	var out []Hilo
	for _, c := range lista {
		if c.ReplyTo == "" && (!c.Deleted || len(respuestas[c.ID]) > 0) {
			out = append(out, Hilo{Raiz: c, Respuestas: respuestas[c.ID]})
		}
	}
	return out
}

var marca = regexp.MustCompile(`(?:(\d{1,2}):)?(\d{1,2}):(\d{2})`)

// MinutoDe es el primer minuto del que habla un comentario; false si no nombra ninguno.
func MinutoDe(cuerpo string) (time.Duration, bool) {
	pegado := func(i int) bool {
		return i >= 0 && i < len(cuerpo) && (cuerpo[i] == ':' || (cuerpo[i] >= '0' && cuerpo[i] <= '9'))
	}
	for _, m := range marca.FindAllStringSubmatchIndex(cuerpo, -1) {
		if pegado(m[0]-1) || pegado(m[1]) {
			continue
		}
		h := ""
		if m[2] >= 0 {
			h = cuerpo[m[2]:m[3]]
		}
		if d, ok := segundosDe(h, cuerpo[m[4]:m[5]], cuerpo[m[6]:m[7]]); ok {
			return d, true
		}
	}
	return 0, false
}

// OrdenarHilos son los hilos que casan con lo buscado (en su texto, sus respuestas o quien
// los escribe), en ese orden. «Por minuto» es el del vídeo: los que no nombran ninguno, al
// final. Un hilo no se parte: una respuesta sin su pregunta no se entiende.
func OrdenarHilos(hilos []Hilo, orden, busqueda string) []Hilo {
	q := buscar.Plegar(strings.TrimSpace(busqueda))
	casa := func(c api.CastComment) bool {
		nombre := c.Author.Name
		if c.Deleted {
			nombre = ""
		}
		return strings.Contains(buscar.Plegar(c.Body+"\n"+nombre), q)
	}
	out := slices.DeleteFunc(slices.Clone(hilos), func(h Hilo) bool {
		return q != "" && !casa(h.Raiz) && !slices.ContainsFunc(h.Respuestas, casa)
	})
	minuto := func(h Hilo) time.Duration {
		if d, ok := MinutoDe(h.Raiz.Body); ok {
			return d
		}
		return math.MaxInt64
	}
	slices.SortStableFunc(out, func(x, y Hilo) int {
		fecha := x.Raiz.CreatedAt.Compare(y.Raiz.CreatedAt)
		switch orden {
		case ordenRecientes:
			return -fecha
		case ordenMinuto:
			return cmp.Or(cmp.Compare(minuto(x), minuto(y)), fecha)
		default:
			return fecha
		}
	})
	return out
}
