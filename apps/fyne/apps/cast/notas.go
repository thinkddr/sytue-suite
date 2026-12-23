// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// Nota es una nota privada de un vídeo, con su minuto. No sale de este dispositivo ni la
// ve nadie más, tampoco quien subió el vídeo; por eso existe exportarlas a un .txt. Es la
// pareja de lib/notas.ts, con los mismos casos (testdata/notas.json).
type Nota struct {
	ID string `json:"id"`
	// S es el segundo del vídeo.
	S     int    `json:"s"`
	Texto string `json:"texto"`
}

const (
	// NotasMax son las de un vídeo, y NotaMax lo que cabe en una.
	NotasMax = 200
	NotaMax  = 1000
)

// PonerNota es la lista con esa nota nueva o cambiada (mismo id), por su minuto y, en el
// mismo, en el orden en que se escribieron. Vacía, la quita.
func PonerNota(notas []Nota, n Nota) []Nota {
	out := slices.DeleteFunc(slices.Clone(notas), func(x Nota) bool { return x.ID == n.ID })
	n.Texto = recortar(strings.TrimSpace(n.Texto), NotaMax)
	if n.Texto != "" {
		out = append(out, n)
	}
	slices.SortStableFunc(out, func(x, y Nota) int { return cmp.Compare(x.S, y.S) })
	return out
}

// recortar deja como mucho n caracteres.
func recortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// TextoDeNotas son las notas como texto: el título y una línea «1:23 …» por nota.
func TextoDeNotas(titulo string, notas []Nota) string {
	var b strings.Builder
	b.WriteString(titulo + "\n\n")
	for _, n := range notas {
		b.WriteString(Duracion(time.Duration(n.S)*time.Second) + " " + strings.ReplaceAll(n.Texto, "\n", "\n    ") + "\n")
	}
	return b.String()
}

// notasDe son las de cada vídeo de quien está dentro, por id.
func (a *App) todasLasNotas() map[string][]Nota {
	todas := map[string][]Nota{}
	_ = json.Unmarshal([]byte(a.leerDe(claveNotas)), &todas)
	return todas
}

// guardarNotas cambia las de un vídeo sin tocar las de los demás.
func (a *App) guardarNotas(video string, notas []Nota) {
	todas := a.todasLasNotas()
	if len(notas) == 0 {
		delete(todas, video)
	} else {
		todas[video] = notas
	}
	a.guardarEn(claveNotas, todas)
}
