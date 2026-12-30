// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"cmp"
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los pinceles de cada uno
//
// Los que alguien se hace van por clases, y se quedan en su dispositivo: no son de ninguna foto, y la
// que se pinta con ellos lleva una copia. La web guarda lo mismo y lo mueve igual
// (`editor/biblioteca.ts`), con los mismos casos en `testdata/biblioteca.json`.
//
// Nada de esto cambia lo que recibe: devuelve otra biblioteca.

// MaxClases son las que caben en una biblioteca.
const MaxClases = 64

// Propio es un pincel de la biblioteca de alguien.
type Propio struct {
	ID string `json:"id"`
	Pincel
}

// Clase son los que van juntos. Creada es cuándo se hizo, en milisegundos.
type Clase struct {
	ID       string   `json:"id"`
	Nombre   string   `json:"nombre"`
	Creada   int64    `json:"creada"`
	Pinceles []Propio `json:"pinceles"`
}

// Biblioteca son las clases de alguien, en el orden en que se ven.
type Biblioteca []Clase

// LeerBiblioteca es la guardada. Lo que no se entiende se deja fuera, pincel a pincel: uno estropeado
// no puede llevarse a los demás.
func LeerBiblioteca(crudo []byte) Biblioteca {
	var clases []struct {
		Clase
		Pinceles []json.RawMessage `json:"pinceles"`
	}
	b := Biblioteca{}
	if json.Unmarshal(crudo, &clases) != nil {
		return b
	}
	for _, c := range clases {
		uno := c.Clase
		if uno.Nombre = recortado(uno.Nombre); uno.ID == "" || uno.Nombre == "" || len(b) == MaxClases || b.clase(uno.ID) >= 0 {
			continue
		}
		uno.Pinceles = []Propio{}
		for _, suyo := range c.Pinceles {
			var p Propio
			if json.Unmarshal(suyo, &p) != nil || p.ID == "" || p.Punta.Valida() != nil || len(uno.Pinceles) == MaxPinceles {
				continue
			}
			p.Pincel = p.saneado()
			uno.Pinceles = append(uno.Pinceles, p)
		}
		b = append(b, uno)
	}
	return b
}

func (b Biblioteca) clase(id string) int {
	return slices.IndexFunc(b, func(c Clase) bool { return c.ID == id })
}

// Busca es el pincel con ese id y la clase en la que está.
func (b Biblioteca) Busca(id string) (p Propio, clase string, hay bool) {
	for _, c := range b {
		if i := slices.IndexFunc(c.Pinceles, func(p Propio) bool { return p.ID == id }); i >= 0 {
			return c.Pinceles[i], c.ID, true
		}
	}
	return p, "", false
}

// NombreLibre es ese nombre o, si ya hay una clase que se llama así, el mismo con un número.
func (b Biblioteca) NombreLibre(nombre string) string {
	nombre = recortado(nombre)
	libre := nombre
	for n := 2; slices.ContainsFunc(b, func(c Clase) bool { return c.Nombre == libre }); n++ {
		libre = fmt.Sprintf("%s %d", nombre, n)
	}
	return libre
}

// ConClase la añade, con un nombre que no tenga otra: detrás de `tras` o, si no está ahí, al final.
func (b Biblioteca) ConClase(c Clase, tras string) Biblioteca {
	if c.Nombre = b.NombreLibre(c.Nombre); len(b) >= MaxClases || c.Nombre == "" {
		return b
	}
	i := b.clase(tras) + 1
	if i == 0 {
		i = len(b)
	}
	return slices.Insert(slices.Clone(b), i, c)
}

// con cambia una clase.
func (b Biblioteca) con(clase string, hacer func(*Clase)) Biblioteca {
	b = slices.Clone(b)
	if i := b.clase(clase); i >= 0 {
		b[i].Pinceles = slices.Clone(b[i].Pinceles)
		hacer(&b[i])
	}
	return b
}

// Renombrada le cambia el nombre a una clase.
func (b Biblioteca) Renombrada(clase, nombre string) Biblioteca {
	if nombre = recortado(nombre); nombre == "" {
		return b
	}
	return b.con(clase, func(c *Clase) {
		if c.Nombre != nombre {
			c.Nombre = b.NombreLibre(nombre)
		}
	})
}

// SinClase la quita, con sus pinceles.
func (b Biblioteca) SinClase(clase string) Biblioteca {
	return slices.DeleteFunc(slices.Clone(b), func(c Clase) bool { return c.ID == clase })
}

// EnOrden pone las clases por su nombre o por cuándo se hicieron.
func (b Biblioteca) EnOrden(porNombre bool) Biblioteca {
	b = slices.Clone(b)
	slices.SortStableFunc(b, func(x, y Clase) int {
		if porNombre {
			return strings.Compare(buscar.Plegar(x.Nombre), buscar.Plegar(y.Nombre))
		}
		return cmp.Compare(x.Creada, y.Creada)
	})
	return b
}

// ConPinceles los pone en una clase: detrás de `tras` o, si no está ahí, al final.
func (b Biblioteca) ConPinceles(clase, tras string, nuevos ...Propio) Biblioteca {
	return b.con(clase, func(c *Clase) {
		en := len(c.Pinceles)
		if i := slices.IndexFunc(c.Pinceles, func(p Propio) bool { return p.ID == tras }); i >= 0 {
			en = i + 1
		}
		c.Pinceles = slices.Insert(c.Pinceles, en, nuevos[:min(len(nuevos), MaxPinceles-len(c.Pinceles))]...)
	})
}

// ConPincel pone uno nuevo en esa clase, detrás de `tras`; si no es de las suyas, en la primera que
// tenga, y si no tiene ninguna, en `nueva`, que se estrena con él.
func (b Biblioteca) ConPincel(p Propio, clase string, nueva Clase, tras string) Biblioteca {
	if len(b) == 0 {
		nueva.Pinceles = []Propio{p}
		return b.ConClase(nueva, "")
	}
	if b.clase(clase) < 0 {
		clase = b[0].ID
	}
	return b.ConPinceles(clase, tras, p)
}

// Cambiado le cambia algo a un pincel.
func (b Biblioteca) Cambiado(id string, hacer func(*Pincel)) Biblioteca {
	_, clase, _ := b.Busca(id)
	return b.con(clase, func(c *Clase) {
		for i := range c.Pinceles {
			if c.Pinceles[i].ID == id {
				hacer(&c.Pinceles[i].Pincel)
				c.Pinceles[i].Pincel = c.Pinceles[i].saneado()
			}
		}
	})
}

// SinPincel lo quita.
func (b Biblioteca) SinPincel(id string) Biblioteca {
	_, clase, _ := b.Busca(id)
	return b.con(clase, func(c *Clase) {
		c.Pinceles = slices.DeleteFunc(c.Pinceles, func(p Propio) bool { return p.ID == id })
	})
}

// Llevado pasa un pincel a otra clase, al final; con `copia`, deja el que había y pone otro con ese id.
func (b Biblioteca) Llevado(id, clase, copia string) Biblioteca {
	p, suya, hay := b.Busca(id)
	i := b.clase(clase)
	if !hay || i < 0 || len(b[i].Pinceles) >= MaxPinceles || copia == "" && suya == clase {
		return b
	}
	if copia == "" {
		b = b.SinPincel(id)
	} else {
		p.ID = copia
	}
	return b.ConPinceles(clase, "", p)
}

// Devuelta pone lo que se le ha quitado a `antes` otra vez en su sitio; lo cambiado después, se queda.
func (b Biblioteca) Devuelta(antes Biblioteca) Biblioteca {
	b = slices.Clone(b)
	for i, c := range antes {
		if b.clase(c.ID) < 0 {
			c.Nombre = b.NombreLibre(c.Nombre)
			b = slices.Insert(b, min(i, len(b)), c)
			continue
		}
		for n, p := range c.Pinceles {
			if _, _, hay := b.Busca(p.ID); !hay {
				b = b.con(c.ID, func(c *Clase) { c.Pinceles = slices.Insert(c.Pinceles, min(n, len(c.Pinceles)), p) })
			}
		}
	}
	return b
}

// Propios son los de un fichero, cada uno con su id; al que no trae nombre se le pone el que se diga.
func (f Fichero) Propios(sinNombre string, id func() string) []Propio {
	suyos := make([]Propio, len(f.Pinceles))
	for i, p := range f.Pinceles {
		if p.Nombre == "" {
			p.Nombre = fmt.Sprintf("%s %d", sinNombre, i+1)
		}
		suyos[i] = Propio{ID: id(), Pincel: p}
	}
	return suyos
}

// EnFichero es una clase para llevársela.
func (c Clase) EnFichero() ([]byte, error) {
	f := Fichero{Version: 1, Nombre: c.Nombre, Pinceles: make([]Pincel, len(c.Pinceles))}
	for i, p := range c.Pinceles {
		f.Pinceles[i] = p.Pincel
	}
	return json.MarshalIndent(f, "", " ")
}

// NuevoRedondo y NuevoCuadrado son con los que se empieza uno desde cero.
func NuevoRedondo() Pincel { return Pincel{Radio: 0.03, Dureza: 0} }

// NuevoCuadrado es el de borde recto.
func NuevoCuadrado() Pincel {
	return Pincel{Radio: 0.03, Dureza: 1, Punta: model.Punta{Params: map[string]float64{"cuadrada": 1}}}
}

// deImagen es el de una imagen, a falta de ponérsela.
var deImagen = Pincel{Radio: 0.05, Dureza: 1, Punta: model.Punta{Params: map[string]float64{"separa": 0.25}}}

// NuevoDeImagen es uno con esa forma.
func NuevoDeImagen(img *image.NRGBA, color bool) (p Pincel, err error) {
	p = deImagen
	p.Punta, err = ConForma(p.Punta, 0, img, color)
	return p, err
}
