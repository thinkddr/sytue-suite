// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"math"
	"strconv"
	"strings"
)

// AnchosInsercion son los que se ofrecen; el primero es el de siempre, el del oEmbed.
var AnchosInsercion = []int{640, 480, 960, 1280}

// OpcionesInsercion son las del código de inserción (lib/incrustar.ts): cómo empieza el
// reproductor y cuánto mide. El valor cero es el código de siempre. Autoplay va sin
// sonido, que es como los navegadores lo dejan.
type OpcionesInsercion struct {
	// Inicio es el segundo en que empieza; 0, desde el principio.
	Inicio          int
	Autoplay, Bucle bool
	// Ancho es uno de AnchosInsercion; 0, el primero.
	Ancho int
}

// CodigoInsercion es el `<iframe>` de /cast/embed/<id>, el mismo que da oEmbed, con las
// opciones en la dirección. `ancho` y `alto` son los del vídeo (0, 16:9). Lo recorren con
// la web los casos de testdata/insercion.json.
func CodigoInsercion(web, id, titulo string, ancho, alto int, o OpcionesInsercion) string {
	src := strings.Replace(web, "/watch/"+id, "/embed/"+id, 1)
	var q []string
	if o.Inicio > 0 {
		q = append(q, "t="+strconv.Itoa(o.Inicio))
	}
	if o.Autoplay {
		q = append(q, "autoplay=1")
	}
	if o.Bucle {
		q = append(q, "loop=1")
	}
	if len(q) > 0 {
		src += "?" + strings.Join(q, "&")
	}
	w := o.Ancho
	if w == 0 {
		w = AnchosInsercion[0]
	}
	if ancho <= 0 || alto <= 0 {
		ancho, alto = 16, 9
	}
	h := int(math.Round(float64(w*alto) / float64(ancho)))
	escapar := strings.NewReplacer(`&`, "&amp;", `"`, "&quot;", `<`, "&lt;", `>`, "&gt;")
	return `<iframe src="` + escapar.Replace(src) + `" width="` + strconv.Itoa(w) + `" height="` + strconv.Itoa(h) + `" frameborder="0" ` +
		`allow="autoplay; fullscreen; picture-in-picture" allowfullscreen title="` + escapar.Replace(titulo) + `"></iframe>`
}
