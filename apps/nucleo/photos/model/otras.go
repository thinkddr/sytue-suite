// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "strings"

// # Otras fotos dentro de una foto
//
// Una capa puede llevar OTRA foto de la misma galería: puesta encima, aplicada con una cuenta o
// como mapa de un desplazamiento. En la receta van su identificador (`Foto`) y una COPIA de los
// pasos que tenía al ponerla (`Edicion`), y no «la que tenga ahora»: la huella nombra un
// resultado que se guarda para siempre, y si editar una foto cambiara otra, el fichero con esa
// huella dejaría de ser el de esa receta. Quien quiera la de ahora la vuelve a copiar.
const (
	// PasoImagen pone una foto. Su centro, en fracción del marco; su ancho, del lado largo; el
	// alto sale de su proporción, por `estirar`. motivo: 0 una sola vez, 1 repetida, 2 cada una
	// del revés que la de al lado, 3 con su borde hasta el infinito.
	PasoImagen TipoPaso = "imagen"
	// PasoAplicar junta la foto de debajo con otra, o con ella misma si no la lleva, píxel a
	// píxel: con Texto, por una fórmula en el espacio de color que diga. encaje: 0 estirada, 1 la
	// llena, 2 cabe entera.
	PasoAplicar TipoPaso = "aplicar"
)

// Los espacios de color de [PasoAplicar], en el orden de su parámetro `espacio`.
const (
	EspacioRGB = iota
	EspacioGris
	EspacioCMYK
	EspacioLab
)

const (
	// MaxFotos son las que puede llevar una receta: en el servicio cada una es un original que
	// hay que traer y decodificar.
	MaxFotos = 16
	// MaxFotosDentro es cuántas puede haber una dentro de otra: la de una foto que ya llevaba otra.
	MaxFotosDentro = 3
	maxIDDeFoto    = 128
)

var deImagen = con(deCapa, limites{
	"angulo": {-180, 180}, "estirar": {0.05, 20}, "inclinar": {-75, 75},
	"espejoh": {0, 1}, "espejov": {0, 1}, "motivo": {0, 3},
})

func init() {
	rangos[PasoImagen] = limites{"x": enElMarco, "y": enElMarco, "ancho": {0.0001, 100}}
	rangos[PasoAplicar] = limites{"encaje": {0, 2}, "espacio": {0, 3}}
}

// LimiteDeImagen es entre qué dos valores va un parámetro de [PasoImagen].
func LimiteDeImagen(p string) [2]float64 {
	if l, hay := rangos[PasoImagen][p]; hay {
		return l
	}
	return deImagen[p]
}

// LlevaFoto dice si a un paso de ese tipo se le puede dar otra foto.
func LlevaFoto(tipo TipoPaso) bool {
	return tipo == PasoImagen || tipo == PasoAplicar || tipo == PasoDesplazar
}

// IDDeFoto dice si puede ser el identificador de una: los de la galería y los de la cifrada.
func IDDeFoto(id string) bool {
	return id != "" && len(id) <= maxIDDeFoto && !strings.ContainsFunc(id, func(c rune) bool {
		return (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_'
	})
}

func (p Paso) validaFoto() error {
	if p.Foto == "" {
		if p.Edicion != nil && p.Tipo != PasoAntes {
			return invalido("%s lleva la edición de una foto que no dice cuál es", p.Tipo)
		}
		if err := p.validaEdicion(); err != nil {
			return err
		}
		if p.Tipo == PasoImagen {
			return invalido("a %s le falta la foto", p.Tipo)
		}
		return nil
	}
	if !LlevaFoto(p.Tipo) {
		return invalido("%s no lleva otra foto", p.Tipo)
	}
	if !IDDeFoto(p.Foto) {
		return invalido("eso no es el identificador de una foto")
	}
	return p.validaEdicion()
}

func (p Paso) validaEdicion() error {
	for _, d := range p.Edicion {
		if err := d.Valida(); err != nil {
			return err
		}
	}
	return nil
}

// recorrerTodo es [Recorrer] y además lo que llevan editado las otras fotos y las capas de las que
// una máscara coge la silueta; `dentro` es en cuántas fotos está metido cada paso.
func recorrerTodo(pasos []Paso, dentro int, una func(p Paso, dentro int)) {
	Recorrer(pasos, func(p Paso) {
		una(p, dentro)
		recorrerTodo(p.Edicion, dentro+1, una)
		recorrerTodo(p.Mascara.Siluetas(), dentro, una)
	})
}

// CuantosPasos son los que cuentan para [MaxPasos].
func (r Receta) CuantosPasos() (n int) {
	recorrerTodo(r.enTodas(), 0, func(Paso, int) { n++ })
	return n
}

// Fotos son las otras que lleva la receta, sin repetir, también las de dentro de otra.
func (r Receta) Fotos() (ids []string) {
	visto := map[string]bool{}
	recorrerTodo(r.enTodas(), 0, func(p Paso, _ int) {
		if p.Foto != "" && !visto[p.Foto] {
			visto[p.Foto] = true
			ids = append(ids, p.Foto)
		}
	})
	return ids
}

// LlevaOtra dice si el paso necesita que se prepare antes una foto: otra, o esta como estaba.
func (p Paso) LlevaOtra() bool { return p.Foto != "" || p.Tipo == PasoAntes }

// LlevaFotos dice si alguno lo necesita.
func (r Receta) LlevaFotos() (si bool) {
	recorrerTodo(r.enTodas(), 0, func(p Paso, _ int) { si = si || p.LlevaOtra() })
	return si
}

func (r Receta) validaFotos() error {
	n, hondo := 0, 0
	recorrerTodo(r.enTodas(), 1, func(p Paso, dentro int) {
		if p.LlevaOtra() {
			n, hondo = n+1, max(hondo, dentro)
		}
	})
	if n > MaxFotos {
		return invalido("%d fotos dentro de otra; el máximo es %d", n, MaxFotos)
	}
	if hondo > MaxFotosDentro {
		return invalido("más de %d fotos, una dentro de otra", MaxFotosDentro)
	}
	return nil
}
