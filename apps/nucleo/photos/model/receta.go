// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"unicode/utf8"
)

// La RECETA: qué se le hace a una foto, sin tocar el original.
//
// Es la pieza central de Sytue Photos y la única que usan las dos mitades del
// producto, así que conviene decir por qué es así.
//
// EDICIÓN NO DESTRUCTIVA. Editar no reescribe píxeles: añade un paso a una
// lista. El original sigue en Drive intacto, cualquier ajuste se deshace
// quitando su paso, y volver a la foto de origen es borrar la receta. Guardar el
// resultado en su lugar sería más simple y es exactamente lo que impide
// arrepentirse tres meses después.
//
// EL MISMO CÁLCULO EN LOS DOS LADOS. El navegador previsualiza sobre una copia
// reducida para responder al instante; el servidor exporta aplicando LA MISMA
// receta al original. Si los dos no coinciden, lo que se descarga no es lo que
// se vio, que es el peor fallo posible en un editor. De ahí que los pasos se
// definan con parámetros numéricos explícitos y no con «lo que haga la librería
// de turno»: el contrato es esta estructura, no una implementación.
//
// LA HUELLA IDENTIFICA EL RESULTADO. `Huella()` da un hash estable de (versión +
// pasos), y con él se nombran las derivadas: misma foto y misma receta ⇒ mismo
// fichero, así que la caché acierta sola y cambiar un deslizador invalida solo
// lo que cambió. Por eso la serialización tiene que ser CANÓNICA —claves
// ordenadas, números normalizados—: dos recetas iguales escritas distinto
// tendrían huellas distintas y se recalcularía todo sin motivo.

// VersionReceta es el formato. Sube cuando cambia el SIGNIFICADO de un paso, no
// cuando se añade uno nuevo: una receta guardada tiene que seguir dando la misma
// imagen dentro de tres años o la edición no destructiva es una promesa falsa.
const VersionReceta = 1

// TipoPaso es la operación. Cadena y no número: una receta se lee en la base de
// datos y en el log, y `"exposicion"` se entiende sin tabla de consulta. Es un ALIAS para
// que `api` y las apps nativas usen este mismo Paso: cuando tenían el suyo, copiarlo campo
// a campo perdía en silencio los que el otro no conocía.
type TipoPaso = string

// Los tipos de paso. Hay tres familias, y se aplican en este orden sea cual sea su puesto
// en la receta: el RETOQUE, sobre la foto tal como vino; la GEOMETRÍA; y las CAPAS, que
// son todo lo demás y van en el orden de la receta.
const (
	// Geometría.
	PasoRecorte     TipoPaso = "recorte"     // x, y, ancho, alto en fracción del lienzo
	PasoGiro        TipoPaso = "giro"        // grados: 90, 180, 270
	PasoEspejo      TipoPaso = "espejo"      // eje: "h" o "v"
	PasoEnderezar   TipoPaso = "enderezar"   // grados, -45..+45 (0, tal cual)
	PasoPerspectiva TipoPaso = "perspectiva" // vertical y horizontal, -1..+1
	PasoTamanyo     TipoPaso = "tamanyo"     // ancho y alto, en veces lo que mide; modo, en lienzo.go
	PasoLienzo      TipoPaso = "lienzo"      // como el recorte, y puede salirse de la foto

	// Retoque.
	PasoClonar    TipoPaso = "clonar"    // copia de (dx, dy) lo pintado con el pincel
	PasoCorregir  TipoPaso = "corregir"  // como clonar, con la luz y el color de alrededor
	PasoOjosRojos TipoPaso = "ojosrojos" // el círculo de una pupila
	PasoLicuar    TipoPaso = "licuar"    // el pincel empuja la foto; los modos, en retoques.go
	PasoLente     TipoPaso = "lente"     // lo que deforma y tiñe un objetivo

	// Luz y color.
	PasoExposicion  TipoPaso = "exposicion"  // pasos de diafragma, -5..+5
	PasoContraste   TipoPaso = "contraste"   // -1..+1
	PasoLuces       TipoPaso = "luces"       // -1..+1
	PasoSombras     TipoPaso = "sombras"     // -1..+1
	PasoBlancos     TipoPaso = "blancos"     // -1..+1
	PasoNegros      TipoPaso = "negros"      // -1..+1
	PasoTemperatura TipoPaso = "temperatura" // -1..+1 (frío→cálido)
	PasoTinte       TipoPaso = "tinte"       // -1..+1 (verde→magenta)
	PasoIntensidad  TipoPaso = "intensidad"  // -1..+1: satura más lo menos saturado
	PasoSaturacion  TipoPaso = "saturacion"  // -1..+1

	PasoNiveles    TipoPaso = "niveles"
	PasoCurvas     TipoPaso = "curvas" // con Puntos
	PasoTSL        TipoPaso = "tsl"    // tono, saturación y luminosidad de una banda
	PasoEquilibrio TipoPaso = "equilibrio"
	PasoByN        TipoPaso = "byn" // blanco y negro, con cuánto pesa cada canal
	PasoMezclador  TipoPaso = "mezclador"
	PasoDegradado  TipoPaso = "degradado" // la luminancia, a una escala de tres colores
	PasoVirado     TipoPaso = "virado"    // un tono en las sombras y otro en las luces
	PasoFiltro     TipoPaso = "filtro"    // un filtro de color delante de la lente
	PasoInvertir   TipoPaso = "invertir"
	PasoPosterizar TipoPaso = "posterizar"
	PasoUmbral     TipoPaso = "umbral"
	PasoVineta     TipoPaso = "vineta"
	PasoGrano      TipoPaso = "grano"
	PasoSelectivo  TipoPaso = "colorselectivo" // las tintas de una gama
	PasoLUT        TipoPaso = "lut"            // con Tabla
	PasoSemitono   TipoPaso = "semitono"

	// Los que miran alrededor de cada píxel. Los radios, en fracción del lado largo de la
	// foto: la previa del navegador y el original tienen que desenfocar lo mismo.
	PasoClaridad   TipoPaso = "claridad"
	PasoTextura    TipoPaso = "textura"
	PasoNeblina    TipoPaso = "neblina"
	PasoRuido      TipoPaso = "ruido"
	PasoNitidez    TipoPaso = "nitidez"
	PasoDesenfoque TipoPaso = "desenfoque"
	PasoMovimiento TipoPaso = "movimiento"
	PasoAlto       TipoPaso = "pasoalto"
	PasoResplandor TipoPaso = "resplandor"
	PasoPixelar    TipoPaso = "pixelar"
	PasoBokeh      TipoPaso = "desenfoquelente"
	PasoRadial     TipoPaso = "desenfoqueradial" // modo: 0 hacia el centro, 1 en giro
	PasoRelieve    TipoPaso = "relieve"
	PasoBordes     TipoPaso = "bordes"
	PasoDeformar   TipoPaso = "deformar" // modo: 0 remolino, 1 esfera, 2 ondas
	PasoHalos      TipoPaso = "halos"    // el borde de color que deja un objetivo

	// Lo que se pone encima, en fracción del marco YA recortado y girado.
	PasoRelleno TipoPaso = "relleno"
	PasoRampa   TipoPaso = "rampa" // un degradado; modo: 0 lineal, 1 radial, 2 cónico, 3 en cuadro
	PasoForma   TipoPaso = "forma" // figura: 0 rectángulo, 1 elipse, 2 línea, 3 flecha
	PasoTexto   TipoPaso = "texto" // con Texto
)

// Paso es una operación con sus parámetros.
//
// Los parámetros van en un mapa de números y no en campos por tipo: son medio centenar de
// operaciones y una estructura con otros tantos punteros nulos es ilegible. Lo que
// sostiene la corrección no es el tipo, es `Valida()` — y esa comprueba rangos, que es lo
// que de verdad se equivoca.
type Paso struct {
	Tipo   TipoPaso           `json:"tipo"`
	Params map[string]float64 `json:"params,omitempty"`
	// Eje solo lo usa el espejo. Aparte de Params porque no es un número y
	// meterlo como 0/1 obligaría a recordar cuál es cuál.
	Eje string `json:"eje,omitempty"`
	// Puntos son los de una curva, por parejas x, y en 0..1, o los números de un filtro que
	// lleva los suyos (numerosDePaso).
	Puntos []float64 `json:"puntos,omitempty"`
	// Texto es lo que escribe un paso de texto, o la fórmula de uno que la lleva.
	Texto string `json:"texto,omitempty"`
	// Tabla es la de color de un LUT, en base64: [LadoTabla]³ colores de tres bytes, con el
	// rojo cambiando primero, que es el orden de un fichero .cube.
	Tabla string `json:"tabla,omitempty"`
	// Mezcla es cómo se combina con lo de debajo; vacía, lo sustituye.
	Mezcla string `json:"mezcla,omitempty"`
	// Mascara dice dónde se nota; sin ella, en toda la foto.
	Mascara *Mascara `json:"mascara,omitempty"`
	// Oculto lo deja en la receta sin aplicarlo.
	Oculto bool `json:"oculto,omitempty"`

	// Lo de las capas (compuestas.go).

	// Pasos son las capas de dentro de un grupo, o lo que hace una de retoque.
	Pasos []Paso `json:"pasos,omitempty"`
	// Recorta la deja solo donde hay algo en la primera de debajo que no se recorta.
	Recorta bool     `json:"recorta,omitempty"`
	Efectos []Efecto `json:"efectos,omitempty"`
	Fusion  *Fusion  `json:"fusion,omitempty"`
	// Paradas son los colores de un degradado: [NumerosPorParada] números cada uno.
	Paradas []float64 `json:"paradas,omitempty"`

	// Lo que no cambia ni un píxel: cómo se llama, de qué color va marcada y si se puede tocar.
	Nombre   string `json:"nombre,omitempty"`
	Etiqueta int    `json:"etiqueta,omitempty"`
	Bloqueo  bool   `json:"bloqueo,omitempty"`
	// SinIman es que lo que se mueve no se pega a ella.
	SinIman bool `json:"siniman,omitempty"`
	// Enlace es el de las que cambian a la vez, menos en lo que dice Propios.
	Enlace  string   `json:"enlace,omitempty"`
	Propios []string `json:"propios,omitempty"`
	// Vistas dice, por cada estado guardado, si en él se ve.
	Vistas map[string]bool `json:"vistas,omitempty"`

	// Foto es otra de la galería, y Edicion, lo que llevaba hecho al ponerla (otras.go).
	Foto    string `json:"foto,omitempty"`
	Edicion []Paso `json:"edicion,omitempty"`
	// Trazos y Puntas son los de una capa de pintura (pintura.go).
	Trazos []Trazo `json:"trazos,omitempty"`
	Puntas []Punta `json:"puntas,omitempty"`
	// Figura y Curvas son la forma de un [PasoTrazado], y ParadasLinea, los colores del degradado de su
	// línea (trazado.go).
	Figura       string    `json:"figura,omitempty"`
	Curvas       []Curva   `json:"curvas,omitempty"`
	ParadasLinea []float64 `json:"paradaslinea,omitempty"`
}

// Mascara dice en qué parte de la foto se nota una capa. Va en coordenadas de la foto de
// PARTIDA (0..1 de su ancho y su alto; los radios, del lado largo): recortar o girar
// después no la mueve de lo que tapaba.
type Mascara struct {
	Tipo      string             `json:"tipo"`
	Params    map[string]float64 `json:"params,omitempty"`
	Trazos    []Trazo            `json:"trazos,omitempty"`
	Puntas    []Punta            `json:"puntas,omitempty"`
	Invertida bool               `json:"invertida,omitempty"`
	// Puntos es una curva de lo que sale a lo que tapa.
	Puntos []float64 `json:"puntos,omitempty"`
	// Partes son las de una compuesta; Op es cómo se junta cada una con las de antes.
	Partes []Mascara `json:"partes,omitempty"`
	Op     string    `json:"op,omitempty"`
	Oculta bool      `json:"oculta,omitempty"`
	// Pasos es la capa de una silueta.
	Pasos []Paso `json:"pasos,omitempty"`
	// Sitio la mueve, gira o estira entera, como se pone la foto de [PasoImagen]: la suya es la de
	// partida, y sin él está donde está.
	Sitio map[string]float64 `json:"sitio,omitempty"`
}

// Los tipos de máscara.
const (
	MascaraLineal = "lineal" // de x0, y0 (todo) a x1, y1 (nada)
	MascaraRadial = "radial"
	MascaraLuces  = "luces" // por la luminancia
	MascaraColor  = "color" // por el tono
	MascaraPincel = "pincel"
)

// Trazo es una pasada del pincel: sus puntos, por parejas x, y. Con radio cero es una ZONA,
// lo de dentro de la línea que cierran: así un lazo y un pincel son la misma máscara.
type Trazo struct {
	Radio  float64   `json:"radio"`
	Dureza float64   `json:"dureza"`
	Borrar bool      `json:"borrar,omitempty"`
	Puntos []float64 `json:"puntos,omitempty"`
	// Lo que solo sabe pintar el motor de Go (pintura.go). Linea son los puntos apretados, en vez de
	// Puntos, y Alcance, a cuántas fotos de la suya llegan (con cero, a una); Canales, lo que hacía la mano en cada uno; Punta, con cuál de las que hay al lado, desde
	// la 1; y Mezcla, cómo cae sobre lo ya pintado.
	Linea   []byte             `json:"linea,omitempty"`
	Alcance int                `json:"alcance,omitempty"`
	Canales map[string][]byte  `json:"canales,omitempty"`
	Punta   int                `json:"punta,omitempty"`
	Params  map[string]float64 `json:"params,omitempty"`
	Mezcla  string             `json:"mezcla,omitempty"`
}

// Topes de lo que no es un número suelto. El de los puntos es de la receta ENTERA: en la
// bóveda una receta es un registro de 40 KB (storage.MaxRecordBytes).
const (
	MaxPasos        = 256
	MaxPuntosPincel = 2000
	MaxPuntosCurva  = 16
	MaxTexto        = 500
	LadoTabla       = 17
	// PuntosDeTabla es lo que descuenta un LUT de los del pincel, que es lo que ocupa.
	PuntosDeTabla = 1000
)

type limites = map[string][2]float64

// enElMarco es dónde puede estar lo que va en partes del marco. Los mandos se quedan mucho más
// cerca: hace falta cuando se recorta la foto y lo que lleva encima queda fuera.
var enElMarco = [2]float64{-MaxAlcance, MaxAlcance + 1}

var (
	bipolar = limites{"valor": {-1, 1}}
	rgb     = limites{"r": {0, 1}, "g": {0, 1}, "b": {0, 1}}
)

func con(a, b limites) limites {
	c := maps.Clone(a)
	maps.Copy(c, b)
	return c
}

// rangos declara qué parámetros admite cada paso y entre qué valores. Tabla y no
// un `switch`: añadir una operación es una línea aquí, y `Valida()` no cambia.
var rangos = map[TipoPaso]limites{
	PasoRecorte:     {"x": {0, 1}, "y": {0, 1}, "ancho": {0, 1}, "alto": {0, 1}},
	PasoGiro:        {"grados": {0, 270}},
	PasoEspejo:      {},
	PasoEnderezar:   {"grados": {-MaxEnderezar, MaxEnderezar}},
	PasoPerspectiva: {"vertical": {-1, 1}, "horizontal": {-1, 1}},
	PasoTamanyo:     {"ancho": {0.00005, 20000}, "alto": {0.00005, 20000}, "modo": {0, float64(len(Remuestreos) - 1)}},
	PasoLienzo:      {"x": {-MaxAlcance, MaxAlcance}, "y": {-MaxAlcance, MaxAlcance}, "ancho": {0, 2 * MaxAlcance}, "alto": {0, 2 * MaxAlcance}},

	PasoClonar:    {"dx": {-1, 1}, "dy": {-1, 1}},
	PasoCorregir:  {"dx": {-1, 1}, "dy": {-1, 1}},
	PasoOjosRojos: {"x": {0, 1}, "y": {0, 1}, "radio": {0.001, 0.25}},
	PasoLente:     {"distorsion": {-1, 1}, "rojocian": {-1, 1}, "azulamarillo": {-1, 1}, "esquinas": {-1, 1}},

	PasoExposicion:  {"valor": {-5, 5}},
	PasoContraste:   bipolar,
	PasoLuces:       bipolar,
	PasoSombras:     bipolar,
	PasoBlancos:     bipolar,
	PasoNegros:      bipolar,
	PasoTemperatura: bipolar,
	PasoTinte:       bipolar,
	PasoIntensidad:  bipolar,
	PasoSaturacion:  bipolar,

	PasoNiveles: {
		"canal": {0, 3}, "negro": {0, 1}, "blanco": {0, 1}, "gamma": {0.1, 10},
		"salidanegro": {0, 1}, "salidablanco": {0, 1},
	},
	PasoCurvas:     {"canal": {0, 3}},
	PasoTSL:        {"banda": {0, 6}, "tono": {-180, 180}, "saturacion": {-1, 1}, "luminosidad": {-1, 1}},
	PasoEquilibrio: {"rango": {0, 2}, "rojo": {-1, 1}, "verde": {-1, 1}, "azul": {-1, 1}},
	PasoByN:        {"rojo": {-2, 3}, "verde": {-2, 3}, "azul": {-2, 3}},
	PasoMezclador:  {"canal": {1, 3}, "rojo": {-2, 2}, "verde": {-2, 2}, "azul": {-2, 2}, "constante": {-1, 1}},
	PasoDegradado: {
		"r0": {0, 1}, "g0": {0, 1}, "b0": {0, 1},
		"r1": {0, 1}, "g1": {0, 1}, "b1": {0, 1},
		"r2": {0, 1}, "g2": {0, 1}, "b2": {0, 1},
	},
	PasoVirado: {
		"tonosombras": {0, 360}, "satsombras": {0, 1},
		"tonoluces": {0, 360}, "satluces": {0, 1}, "balance": {-1, 1},
	},
	PasoFiltro:     con(rgb, limites{"densidad": {0, 1}}),
	PasoInvertir:   {},
	PasoPosterizar: {"niveles": {2, 64}},
	PasoUmbral:     {"valor": {0, 1}},
	PasoVineta:     {"valor": {-1, 1}, "radio": {0, 1}, "suavidad": {0, 1}},
	PasoGrano:      {"valor": {0, 1}, "tamanyo": {1, 8}},
	PasoSelectivo:  {"gama": {0, 8}, "cian": {-1, 1}, "magenta": {-1, 1}, "amarillo": {-1, 1}, "negro": {-1, 1}},
	PasoLUT:        {},
	PasoSemitono:   {"tamanyo": {0.002, 0.1}, "angulo": {-180, 180}, "suavidad": {0, 1}},

	PasoClaridad:   bipolar,
	PasoTextura:    bipolar,
	PasoNeblina:    bipolar,
	PasoRuido:      {"valor": {0, 1}},
	PasoNitidez:    {"cantidad": {0, 5}, "radio": {0, 0.02}, "umbral": {0, 1}},
	PasoDesenfoque: {"radio": {0, 0.1}},
	PasoMovimiento: {"radio": {0, 0.1}, "angulo": {-180, 180}},
	PasoAlto:       {"radio": {0, 0.1}},
	PasoResplandor: {"cantidad": {0, 1}, "radio": {0, 0.1}, "umbral": {0, 1}},
	PasoPixelar:    {"tamanyo": {0.001, 0.2}},
	PasoBokeh:      {"radio": {0, 0.1}, "brillo": {0, 1}},
	PasoRadial:     {"modo": {0, 1}, "cantidad": {0, 1}, "x": enElMarco, "y": enElMarco},
	PasoRelieve:    {"radio": {0, 0.02}, "angulo": {-180, 180}, "cantidad": {0, 5}},
	PasoBordes:     {"radio": {0, 0.02}, "cantidad": {0, 5}},
	PasoDeformar:   {"modo": {0, 2}, "x": enElMarco, "y": enElMarco, "radio": {0.001, 2}, "cantidad": {-1, 1}},
	PasoHalos:      {"cantidad": {0, 1}, "tono": {0, 360}, "amplitud": {1, 180}},

	PasoRelleno: rgb,
	PasoRampa: {
		"modo": {0, 3}, "angulo": {-180, 180}, "inicio": {0, 1}, "fin": {0, 1},
		"r0": {0, 1}, "g0": {0, 1}, "b0": {0, 1}, "o0": {0, 1},
		"r1": {0, 1}, "g1": {0, 1}, "b1": {0, 1}, "o1": {0, 1},
	},
	PasoForma: con(rgb, limites{
		"figura": {0, 3}, "x": enElMarco, "y": enElMarco,
		"ancho": {-MaxAlcance, MaxAlcance}, "alto": {-MaxAlcance, MaxAlcance}, "grosor": {0, 4},
	}),
	PasoTexto: con(rgb, limites{
		"x": enElMarco, "y": enElMarco, "tamanyo": {0.0001, 20}, "fuente": {0, 2}, "angulo": {-180, 180},
	}),
}

var opacidad = limites{"opacidad": {0, 1}}

// efectos son el contorno y la sombra de una forma o un texto. Las distancias, en fracción
// del lado largo del marco.
var efectos = con(deCapa, limites{
	"borde": {0, 1}, "rb": {0, 1}, "gb": {0, 1}, "bb": {0, 1},
	"sombra": {0, 1}, "sombraradio": {0, 2}, "sombradistancia": {0, 4}, "sombraangulo": {-180, 180},
	"rs": {0, 1}, "gs": {0, 1}, "bs": {0, 1},
})

// opcionales son los que un paso puede llevar o no; el que falta vale 0, menos la opacidad,
// que vale 1.
func (p Paso) opcionales() limites {
	switch {
	case p.EsDeGeometria():
		return deGeometria[p.Tipo]
	case p.EsDeRetoque():
		return con(opacidad, deRetoqueMas[p.Tipo])
	case p.Tipo == PasoForma || p.Tipo == PasoTexto:
		return efectos
	case p.Tipo == PasoRampa:
		return deRampa
	case p.Tipo == PasoImagen:
		return deImagen
	case p.Tipo == PasoTrazado:
		return con(deTrazado, figuras[p.Figura])
	case p.Tipo == PasoCopia:
		return deCopia
	case p.Tipo == PasoSeparacion:
		return deSeparacion
	case p.Tipo == PasoProyeccion:
		return deProyeccion
	}
	if mas := deMas[p.Tipo]; mas != nil {
		return con(deCapa, mas)
	}
	return deCapa
}

// enteros son los parámetros que eligen de una lista: con decimales, cada motor los
// redondearía a su manera.
var enteros = []string{
	"canal", "banda", "rango", "figura", "fuente", "niveles", "modo", "gama",
	"alineacion", "relleno", "calado", "centro", "conserva", "invertir", "mezcla0", "mezcla1",
	"fuera", "numero", "octavas", "semilla", "redondo", "encolor", "invertirx", "invertiry",
	"motivo", "espejoh", "espejov", "encaje", "espacio", "modelo", "luz", "canales", "original",
	"metodo", "alta", "ver", "perfil", "hueco", "solotextura", "transparente",
	"cuadrada", "pixel", "texmodo", "texinvertida", "interpola", "mismopaso", "detras",
	"simetria", "espejo", "continuo", "suelto", "protege", "brocha", "ryb", "debajo",
	"columnas", "filas", "caras", "corta", "cuartos", "fijas", "rejilla", "plano", "medios", "partes1", "partes2",
	"partes3", "clase1", "clase2", "clase3", "clase4", "cuadra", "conescala", "divisiones", "estilo", "extremo1", "extremo2",
	"izquierdas", "lado", "lados", "lineatinta", "nivel", "parimpar", "picos", "porarco", "proporcion", "punta1", "punta2",
	"puntafuera", "remate", "suave", "sueltas", "tapon", "tinta", "union", "tintaguias", "tintacolumnas", "tintamargenes", "tintalineas", "tintapartes", "medida",
}

var rangosMascara = map[string]limites{
	MascaraLineal: {"x0": {-1, 2}, "y0": {-1, 2}, "x1": {-1, 2}, "y1": {-1, 2}},
	MascaraRadial: {
		"x": {-1, 2}, "y": {-1, 2}, "rx": {0.001, 2}, "ry": {0.001, 2},
		"angulo": {-180, 180}, "difuminado": {0, 1},
	},
	MascaraLuces:  {"min": {0, 1}, "max": {0, 1}, "suavidad": {0, 1}},
	MascaraColor:  {"tono": {0, 360}, "amplitud": {1, 180}, "suavidad": {0, 1}},
	MascaraPincel: {},
}

// opcionalesDePincel: difuminado, cuánto se deshace el borde de todo lo pintado.
var opcionalesDePincel = limites{"difuminado": {0, 1}}

// Mezclas son los modos de fusión, además del normal, que es no ponerlo.
var Mezclas = []string{
	"multiplicar", "trama", "superponer", "luzsuave", "luzfuerte", "luzlineal",
	"sobreexponer", "subexponer", "oscurecer", "aclarar", "diferencia", "exclusion",
	"sumar", "restar", "tono", "saturacion", "color", "luminosidad",
	"quemalineal", "colormasoscuro", "colormasclaro", "luzviva", "luzfocal", "mezcladura", "dividir",
	"media", "negacion", "reflejo", "brillo", "contranegado",
	"borrar", // quita lo de debajo, tanto como tape la capa
}

// EsDeGeometria dice si el paso mueve píxeles de sitio en vez de cambiar su color.
func (p Paso) EsDeGeometria() bool {
	switch p.Tipo {
	case PasoRecorte, PasoGiro, PasoEspejo, PasoEnderezar, PasoPerspectiva, PasoTamanyo, PasoLienzo:
		return true
	}
	return false
}

// EsDeRetoque dice si el paso arregla un trozo de la foto de partida.
func (p Paso) EsDeRetoque() bool {
	switch p.Tipo {
	case PasoClonar, PasoCorregir, PasoOjosRojos, PasoLicuar, PasoLente, PasoRellenar, PasoDedo:
		return true
	}
	return false
}

// EsCapa dice si el paso es una capa: ni geometría ni retoque.
func (p Paso) EsCapa() bool { return !p.EsDeGeometria() && !p.EsDeRetoque() }

// Clonar copia el paso para cambiarlo sin tocar el de quien lo tiene.
func (p Paso) Clonar() Paso {
	p.Params, p.Puntos, p.Paradas = maps.Clone(p.Params), slices.Clone(p.Puntos), slices.Clone(p.Paradas)
	p.Propios, p.Vistas = slices.Clone(p.Propios), maps.Clone(p.Vistas)
	p.Curvas, p.ParadasLinea = clonarCurvas(p.Curvas), slices.Clone(p.ParadasLinea)
	p.Trazos, p.Puntas = clonarTrazos(p.Trazos), clonarPuntas(p.Puntas)
	if p.Mascara != nil {
		m := p.Mascara.clonar()
		p.Mascara = &m
	}
	p.Pasos, p.Edicion, p.Efectos = clonarPasos(p.Pasos), clonarPasos(p.Edicion), slices.Clone(p.Efectos)
	for i, e := range p.Efectos {
		p.Efectos[i] = e.clonar()
	}
	if p.Fusion != nil {
		p.Fusion = p.Fusion.clonar()
	}
	return p
}

// Receta es la lista ORDENADA de pasos. El orden importa y no se toca: recortar
// y luego girar no da lo mismo que girar y luego recortar.
type Receta struct {
	Version int    `json:"version"`
	Pasos   []Paso `json:"pasos"`
	// Estados son las combinaciones de capas visibles que se han guardado.
	Estados []Estado `json:"estados,omitempty"`
	// Selecciones son las guardadas, y Seleccion, la que hay ahora en el editor: no se escribe en
	// ningún sitio.
	Selecciones []Seleccion `json:"selecciones,omitempty"`
	Seleccion   *Mascara    `json:"-"`
	Ayudas      *Ayudas     `json:"ayudas,omitempty"`
	// Capturas e Historia no son cómo se ve la foto, y no cuentan para la huella (archivo.go).
	Capturas []Captura `json:"capturas,omitempty"`
	Historia *Historia `json:"historia,omitempty"`
}

// Clonar copia la receta entera.
func (r Receta) Clonar() Receta {
	c := Receta{Version: r.Version, Pasos: clonarPasos(r.Pasos), Estados: slices.Clone(r.Estados), Selecciones: slices.Clone(r.Selecciones), Ayudas: r.Ayudas.Clonar(), Capturas: ClonarCapturas(r.Capturas), Historia: r.Historia.Clonar()}
	for i, s := range c.Selecciones {
		c.Selecciones[i].Mascara = s.Mascara.clonar()
	}
	if r.Seleccion != nil {
		k := r.Seleccion.clonar()
		c.Seleccion = &k
	}
	if c.Pasos == nil {
		c.Pasos = []Paso{}
	}
	return c
}

func invalido(formato string, args ...any) error {
	return fmt.Errorf("%w: "+formato, append([]any{ErrInvalidInput}, args...)...)
}

// numero rechaza NaN e infinito aparte: NO son «fuera de rango» —toda comparación con NaN
// es falsa—, así que sin esto se colarían y llegarían al motor de píxeles.
func numero(nombre string, v, lo, hi float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return invalido("%s no es un número", nombre)
	}
	if v < lo || v > hi {
		return invalido("%s = %g, fuera de [%g, %g]", nombre, v, lo, hi)
	}
	return nil
}

func validaParams(tipo string, params map[string]float64, esperados, opcionales limites) error {
	for nombre, v := range params {
		lim, ok := esperados[nombre]
		if !ok {
			lim, ok = opcionales[nombre]
		}
		if !ok {
			return invalido("%s no admite el parámetro %q", tipo, nombre)
		}
		if err := numero(tipo+"."+nombre, v, lim[0], lim[1]); err != nil {
			return err
		}
		if slices.Contains(enteros, nombre) && v != math.Trunc(v) {
			return invalido("%s.%s = %g, y es una opción de una lista", tipo, nombre, v)
		}
	}
	for nombre := range esperados {
		if _, ok := params[nombre]; !ok {
			return invalido("a %s le falta el parámetro %q", tipo, nombre)
		}
	}
	return nil
}

// Valida comprueba que el paso existe y que sus parámetros están en rango.
//
// SE RECHAZA LO QUE NO SE ENTIENDE, y aquí sí: un parámetro fuera de rango o
// desconocido no se puede «interpretar con sentido común» —el cliente y el
// servidor lo interpretarían distinto, que es justo lo que rompe el contrato—.
func (p Paso) Valida() error { return p.valida(0) }

func (p Paso) valida(nivel int) error {
	esperados, ok := rangos[p.Tipo]
	if !ok {
		return invalido("paso desconocido %q", p.Tipo)
	}
	if p.Tipo == PasoEspejo && p.Eje != "h" && p.Eje != "v" {
		return invalido("el espejo necesita eje «h» o «v», llegó %q", p.Eje)
	}
	if err := validaParams(p.Tipo, p.Params, esperados, p.opcionales()); err != nil {
		return err
	}
	if p.EsDeGeometria() && (p.Mezcla != "" || p.Mascara != nil || p.Oculto) {
		return invalido("%s es de geometría: ni mezcla, ni máscara, ni se oculta", p.Tipo)
	}
	if p.Mezcla != "" && !slices.Contains(Mezclas, p.Mezcla) && (p.Tipo != PasoGrupo || p.Mezcla != MezclaNormal) {
		return invalido("modo de fusión desconocido %q", p.Mezcla)
	}
	if err := p.validaMascara(); err != nil {
		return err
	}
	if err := p.validaCapa(nivel); err != nil {
		return err
	}
	if err := p.validaFoto(); err != nil {
		return err
	}
	if err := p.validaPintura(); err != nil {
		return err
	}
	if err := p.validaTrazado(); err != nil {
		return err
	}
	return p.validaLoSuyo()
}

// validaLoSuyo es lo que solo se le pide a algunos pasos.
//
//nolint:gocyclo // una rama por clase de paso
func (p Paso) validaLoSuyo() error {
	if p.Paradas != nil && p.Tipo != PasoRampa && p.Tipo != PasoDegradado && p.Tipo != PasoTrazado {
		return invalido("%s no lleva degradado", p.Tipo)
	}
	if err := validaParadas(p.Paradas); err != nil {
		return err
	}
	switch p.Tipo {
	case PasoRecorte, PasoTamanyo, PasoLienzo:
		if err := p.validaLienzo(); err != nil {
			return err
		}
	case PasoCurvas:
		return p.validaCurva()
	case PasoTexto, PasoEcuaciones, PasoProcedural, PasoAplicar:
		return p.validaTexto()
	case PasoCizalla:
		if len(p.Puntos) > 0 {
			return p.validaCurva()
		}
	case PasoLUT:
		return p.validaTabla()
	case PasoMalla, PasoPlanos, PasoProyeccion:
		if p.Texto != "" || p.Tabla != "" {
			return invalido("%s no lleva texto ni tabla", p.Tipo)
		}
		return p.validaForma()
	case PasoTrazado: // lo mira validaTrazado
		return nil
	}
	if p.Texto != "" || p.Tabla != "" {
		return invalido("%s no lleva texto ni tabla", p.Tipo)
	}
	if lista, hay := numerosDePaso[p.Tipo]; hay {
		return lista.valida(p.Tipo, p.Puntos)
	}
	if len(p.Puntos) > 0 {
		return invalido("%s no lleva puntos", p.Tipo)
	}
	return nil
}

func (p Paso) validaTabla() error {
	if len(p.Puntos) > 0 || p.Texto != "" || len(p.Colores()) != 3*LadoTabla*LadoTabla*LadoTabla {
		return invalido("un LUT son %d³ colores en base64", LadoTabla)
	}
	return nil
}

// Colores son los de la tabla de un LUT, tres bytes cada uno; nil si no se entiende.
func (p Paso) Colores() []byte {
	// Strict: la misma tabla escrita de dos maneras serían dos huellas.
	b, err := base64Estricto.DecodeString(p.Tabla)
	if err != nil || base64.StdEncoding.EncodeToString(b) != p.Tabla {
		return nil
	}
	return b
}

func (p Paso) validaCurva() error {
	n := len(p.Puntos)
	if n%2 != 0 || n < 4 || n > 2*MaxPuntosCurva || p.Texto != "" || p.Tabla != "" {
		return invalido("una curva son de 2 a %d puntos", MaxPuntosCurva)
	}
	for i, v := range p.Puntos {
		if err := numero("curvas.puntos", v, 0, 1); err != nil {
			return err
		}
		if i%2 == 0 && i > 0 && v <= p.Puntos[i-2] {
			return invalido("los puntos de una curva van de izquierda a derecha")
		}
	}
	return nil
}

func (p Paso) validaTexto() error {
	n := utf8.RuneCountInString(p.Texto)
	opcional := p.Tipo == PasoAplicar
	if len(p.Puntos) > 0 || p.Tabla != "" || n == 0 && !opcional || n > MaxTexto || !utf8.ValidString(p.Texto) {
		return invalido("un texto lleva de 1 a %d caracteres", MaxTexto)
	}
	for _, c := range p.Texto {
		if c != '\n' && c < ' ' {
			return invalido("un texto no lleva caracteres de control")
		}
	}
	return nil
}

func (p Paso) validaMascara() error {
	if p.EsDeRetoque() {
		return p.validaDonde()
	}
	if p.Mascara == nil {
		if p.Tipo == PasoCopia {
			return invalido("%s necesita saber qué: le falta la máscara", p.Tipo)
		}
		return nil
	}
	return p.Mascara.valida(opcionalesDeMascaraDe(p.Mascara.Tipo), false)
}

func (m Mascara) valida(opcionales limites, dentro bool) error {
	esperados, ok := rangosMascara[m.Tipo]
	if !ok {
		return invalido("máscara desconocida %q", m.Tipo)
	}
	if err := validaParams("máscara "+m.Tipo, m.Params, esperados, opcionales); err != nil {
		return err
	}
	if m.Tipo != MascaraPincel && (len(m.Trazos) > 0 || len(m.Puntas) > 0) {
		return invalido("solo el pincel lleva trazos")
	}
	if err := validaPuntas(m.Puntas); err != nil {
		return err
	}
	for _, t := range m.Trazos {
		if err := t.valida(deTrazo, len(m.Puntas)); err != nil {
			return err
		}
	}
	return m.validaMas(dentro)
}

// EsZona dice si es lo de dentro de una línea cerrada, y no una pincelada.
func (t Trazo) EsZona() bool { return t.Radio == 0 }

func (t Trazo) valida(params limites, puntas int) error {
	if !t.EsZona() {
		if err := numero("trazo.radio", t.Radio, 0.0005, 0.5); err != nil {
			return err
		}
	}
	if err := numero("trazo.dureza", t.Dureza, 0, 1); err != nil {
		return err
	}
	if err := t.validaPuntos(); err != nil {
		return err
	}
	return t.validaMas(params, puntas)
}

// Valida comprueba la receta entera.
func (r Receta) Valida() error {
	if r.Version <= 0 || r.Version > VersionReceta {
		return fmt.Errorf("%w: versión de receta %d (esta compilación entiende hasta la %d)",
			ErrInvalidInput, r.Version, VersionReceta)
	}
	// UN TOPE, y no por rendimiento: una receta la escribe la interfaz paso a
	// paso, así que mil pasos significa que algo está en bucle. Sin tope, ese
	// bucle se guarda en la base de datos y se reproduce en cada render.
	if n := r.CuantosPasos(); n > MaxPasos {
		return invalido("%d pasos; el máximo es %d", n, MaxPasos)
	}
	if err := r.validaFotos(); err != nil {
		return err
	}
	if len(r.Estados) > MaxEstados {
		return invalido("%d estados de capas; el máximo es %d", len(r.Estados), MaxEstados)
	}
	for _, e := range r.Estados {
		if err := e.valida(); err != nil {
			return err
		}
	}
	if len(r.Selecciones) > MaxSelecciones {
		return invalido("%d selecciones guardadas; el máximo es %d", len(r.Selecciones), MaxSelecciones)
	}
	for _, s := range r.Selecciones {
		if err := s.valida(); err != nil {
			return err
		}
	}
	if err := r.Ayudas.valida(); err != nil {
		return err
	}
	if err := r.validaArchivo(); err != nil {
		return err
	}
	for i, p := range r.Pasos {
		if err := p.Valida(); err != nil {
			return fmt.Errorf("paso %d: %w", i, err)
		}
	}
	if puntos := r.PuntosDePincel(); puntos > MaxPuntosPincel {
		return invalido("%d puntos de pincel; el máximo es %d", puntos, MaxPuntosPincel)
	}
	if nudos := r.NudosDeCurva(); nudos > MaxNudosDeCurva {
		return invalido("%d nudos de curvas; el máximo es %d", nudos, MaxNudosDeCurva)
	}
	return nil
}

// NudosDeCurva son los que gasta la receta, de [MaxNudosDeCurva].
func (r Receta) NudosDeCurva() (n int) {
	recorrerTodo(r.enTodas(), 0, func(p Paso, _ int) { n += p.NudosDeCurva() })
	return n
}

// PuntosDePincel son los que gasta la receta, de [MaxPuntosPincel]. Un LUT cuenta como mil.
func (r Receta) PuntosDePincel() (n int) {
	recorrerTodo(r.enTodas(), 0, func(p Paso, _ int) {
		if p.Tabla != "" {
			n += PuntosDeTabla
		}
		n += costeDe(p.Trazos, p.Puntas) + p.Mascara.coste()
	})
	return n
}

// canonica serializa de forma estable: claves ordenadas y números normalizados.
//
// `encoding/json` ya ordena las claves de un `map[string]…`, pero NO normaliza
// los flotantes: `0.5` y `0.50000000000000001` saldrían distintos y darían dos
// huellas para la misma receta, o sea dos derivadas guardadas de la misma
// imagen. Se redondea a seis decimales, que es más resolución de la que tiene
// cualquier deslizador de la interfaz.
func (r Receta) canonica() ([]byte, error) {
	m := map[string]any{"version": r.Version, "pasos": pasosCanonicos(r.Pasos)}
	estados := make([]map[string]any, len(r.Estados))
	for i, e := range r.Estados {
		estados[i] = e.canonica()
	}
	poner(m, "estados", estados)
	selecciones := make([]map[string]any, len(r.Selecciones))
	for i, s := range r.Selecciones {
		selecciones[i] = map[string]any{"nombre": s.Nombre, "mascara": s.Mascara.canonica()}
	}
	poner(m, "selecciones", selecciones)
	if r.Ayudas.Hay() {
		m["ayudas"] = r.Ayudas.canonica()
	}
	return json.Marshal(m)
}

func pasosCanonicos(pasos []Paso) []map[string]any {
	c := make([]map[string]any, len(pasos))
	for i, p := range pasos {
		c[i] = p.canonica()
	}
	return c
}

// canonica no escribe lo que falta: así las recetas de antes conservan su huella.
func (p Paso) canonica() map[string]any {
	m := map[string]any{"tipo": p.Tipo}
	for nombre, v := range map[string]string{
		"eje": p.Eje, "texto": p.Texto, "tabla": p.Tabla, "mezcla": p.Mezcla, "nombre": p.Nombre, "enlace": p.Enlace,
		"foto": p.Foto, "figura": p.Figura,
	} {
		if v != "" {
			m[nombre] = v
		}
	}
	for nombre, v := range map[string]bool{"oculto": p.Oculto, "recorta": p.Recorta, "bloqueo": p.Bloqueo, "siniman": p.SinIman} {
		if v {
			m[nombre] = true
		}
	}
	poner(m, "params", fijos(p.Params))
	poner(m, "puntos", fijosDe(p.Puntos))
	poner(m, "paradas", fijosDe(p.Paradas))
	poner(m, "paradaslinea", fijosDe(p.ParadasLinea))
	curvas := make([]map[string]any, len(p.Curvas))
	for i, c := range p.Curvas {
		curvas[i] = c.canonica()
	}
	poner(m, "curvas", curvas)
	poner(m, "propios", p.Propios)
	poner(m, "pasos", pasosCanonicos(p.Pasos))
	poner(m, "edicion", pasosCanonicos(p.Edicion))
	poner(m, "trazos", trazosCanonicos(p.Trazos))
	poner(m, "puntas", puntasCanonicas(p.Puntas))
	if p.Etiqueta != 0 {
		m["etiqueta"] = p.Etiqueta
	}
	if len(p.Vistas) > 0 {
		m["vistas"] = p.Vistas
	}
	if p.Mascara != nil {
		m["mascara"] = p.Mascara.canonica()
	}
	efectos := make([]map[string]any, len(p.Efectos))
	for i, e := range p.Efectos {
		efectos[i] = e.canonica()
	}
	poner(m, "efectos", efectos)
	if p.Fusion != nil {
		m["fusion"] = p.Fusion.canonica()
	}
	return m
}

// Canonica es la de un paso suelto: dos con la misma hacen lo mismo y se llaman igual.
func (p Paso) Canonica() string {
	b, _ := json.Marshal(p.canonica())
	return string(b)
}

func (k Mascara) canonica() map[string]any {
	m := map[string]any{"tipo": k.Tipo}
	poner(m, "params", fijos(k.Params))
	poner(m, "puntos", fijosDe(k.Puntos))
	for nombre, v := range map[string]bool{"invertida": k.Invertida, "oculta": k.Oculta} {
		if v {
			m[nombre] = true
		}
	}
	if k.Op != "" {
		m["op"] = k.Op
	}
	poner(m, "trazos", trazosCanonicos(k.Trazos))
	poner(m, "puntas", puntasCanonicas(k.Puntas))
	partes := make([]map[string]any, len(k.Partes))
	for i, p := range k.Partes {
		partes[i] = p.canonica()
	}
	poner(m, "partes", partes)
	poner(m, "pasos", pasosCanonicos(k.Pasos))
	poner(m, "sitio", fijos(k.Sitio))
	return m
}

// fijo es el número como CADENA con seis decimales: así el redondeo queda hecho en el
// texto que se va a hashear, y no depende de cómo decida imprimir el flotante quien
// serialice.
func fijo(v float64) string { return fmt.Sprintf("%.6f", v) }

func fijos(params map[string]float64) map[string]string {
	m := make(map[string]string, len(params))
	for n, v := range params {
		m[n] = fijo(v)
	}
	return m
}

func fijosDe(v []float64) []string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = fijo(x)
	}
	return s
}

// Canonica es la serialización de la que sale la huella. Dos recetas con la misma dan la
// misma imagen; las capturas y el historial no están en ella.
func (r Receta) Canonica() string {
	b, _ := r.canonica()
	return string(b)
}

// Huella identifica el RESULTADO de aplicar esta receta. Con ella se nombran las
// derivadas: misma foto y misma huella ⇒ el fichero ya está calculado.
func (r Receta) Huella() (string, error) {
	b, err := r.canonica()
	if err != nil {
		return "", err
	}
	suma := sha256.Sum256(b)
	// Doce hexadecimales: entran en un nombre de fichero, se leen en un log y
	// 48 bits bastan de sobra para lo que esto distingue —las recetas de UNA
	// foto—, que son decenas, no millones.
	return hex.EncodeToString(suma[:])[:12], nil
}

// RecetaVacia es la de una foto sin editar. No es un caso especial: tiene su
// huella como cualquier otra, así que el original también se cachea por el
// mismo camino y no hace falta una rama aparte en el almacén.
func RecetaVacia() Receta { return Receta{Version: VersionReceta, Pasos: []Paso{}} }
