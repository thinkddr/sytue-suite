// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"fmt"
	"io"
	"os"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// camposRecibo son los campos de cada destino que se vuelven a publicar: nunca
// la ruta del perfil ni nada más que traiga el JSONL.
var camposRecibo = []string{"app", "app_id", "platform", "profile_type", "profile_ready", "certificate_verified", "created"}

// comprobarRecibo coteja el recibo JSONL del preparador con todos los destinos
// del catálogo, sin API ni llavero: exige un perfil listo, de la plataforma y
// con el certificado verificado por destino (y, con soloExistentes, ninguno
// creado). Escribe en salida los campos seguros de cada destino y un resumen.
//
//nolint:gocyclo // cada rechazo en el orden del guion original.
func ComprobarRecibo(ruta string, cat *catalogo.Catalogo, plataforma string, soloExistentes bool, salida io.Writer) {
	esperados := map[string]string{}
	total := 0
	for _, app := range cat.Apps {
		for _, d := range Destinos(app) {
			esperados[app.ID+d.sufijo] = app.Clave
			total++
		}
	}
	if len(esperados) == 0 || len(esperados) != total {
		capacidades.Lanzar(capacidades.ErrValor, "el catálogo de destinos está vacío o repite App IDs")
	}
	lineas, errTexto := lineasRecibo(capacidades.Debe(os.ReadFile(ruta))) //nolint:gosec // G304: el recibo que se pide comprobar.
	orden := make([]string, 0, len(lineas))
	recibos := map[string]pyjson.Objeto{}
	for _, linea := range lineas {
		v, err := pyjson.LeerOrdenado([]byte(sinNoNumeros(linea)))
		if err != nil {
			capacidades.Lanzar(capacidades.ErrValor, "el recibo no contiene JSONL válido")
		}
		dato, ok := v.(pyjson.Objeto)
		if !ok {
			capacidades.Lanzar(capacidades.ErrValor, "el recibo contiene una entrada inválida")
		}
		identificador, ok := capacidades.Get(dato, "app_id", nil).(string)
		if _, repetido := recibos[identificador]; !ok || esperados[identificador] == "" || repetido {
			capacidades.Lanzar(capacidades.ErrValor, "el recibo contiene una identidad ajena o repetida")
		}
		_, creadoBool := capacidades.Get(dato, "created", nil).(bool)
		if !capacidades.Igual(capacidades.Get(dato, "app", nil), esperados[identificador]) ||
			!capacidades.Igual(capacidades.Get(dato, "platform", nil), plataforma) ||
			!capacidades.Igual(capacidades.Get(dato, "profile_type", nil), tipos[plataforma]) ||
			capacidades.Get(dato, "profile_ready", nil) != true || capacidades.Get(dato, "certificate_verified", nil) != true ||
			!creadoBool {
			capacidades.Lanzar(capacidades.ErrValor, "el recibo no acredita el tipo, certificado y perfil de cada destino")
		}
		if soloExistentes && capacidades.Item(dato, "created") != false {
			capacidades.Lanzar(capacidades.ErrValor, "el recibo de sólo existentes contiene un perfil creado")
		}
		seguro := make(pyjson.Objeto, 0, len(camposRecibo))
		for _, campo := range camposRecibo {
			seguro = append(seguro, pyjson.Par{Clave: campo, Valor: capacidades.Item(dato, campo)})
		}
		recibos[identificador] = seguro
		orden = append(orden, identificador)
	}
	capacidades.Debe(0, errTexto)
	if len(recibos) != len(esperados) {
		capacidades.Lanzar(capacidades.ErrValor, "el recibo está incompleto: se exige un perfil válido por destino declarado")
	}
	creados := 0
	for _, identificador := range orden {
		fmt.Fprintln(salida, pyjson.DebeCon(recibos[identificador], pyjson.Opciones{Unicode: true}))
		if v, _ := recibos[identificador].Valor("created"); v == true {
			creados++
		}
	}
	fmt.Fprintln(salida, pyjson.Debe(pyjson.O("platform", plataforma, "profile_count", len(recibos),
		"ready_count", len(recibos), "created_count", creados), false))
}

// trozoTexto es lo que lee de una vez el TextIOWrapper de Python (_CHUNK_SIZE).
const trozoTexto = 8192

// lineasRecibo son las líneas del recibo como las da `for linea in
// open(ruta, encoding="utf-8")`: con los saltos universales y la última aunque
// no acabe en salto. Si hay bytes que no son UTF-8, son solo las líneas que
// Python ya había decodificado (lee en trozos de 8192 bytes) antes de dar con
// ellos, y su UnicodeDecodeError, con la posición contada como la cuenta él.
func lineasRecibo(contenido []byte) ([]string, error) {
	inicio, fin, motivo, hay := comopython.ErrorUTF8(contenido)
	if !hay {
		return partirLineas(string(contenido), true), nil
	}
	// El trozo cuya decodificación falla: el del byte que delata la secuencia (el
	// inicial si no puede empezar ninguna; el siguiente al tramo si no continúa)
	// o, si el fichero acaba a medias, la lectura vacía final.
	delator := fin
	if motivo == "invalid start byte" {
		delator = inicio
	}
	trozo := delator / trozoTexto * trozoTexto
	if motivo == "unexpected end of data" {
		trozo = len(contenido)
	}
	// Lo decodificado antes: sin la secuencia incompleta que arrastra el
	// decodificador ni el \r final, que espera a ver si sigue un \n.
	base := trozo - incompleta(contenido[:trozo])
	previo := strings.TrimSuffix(string(contenido[:base]), "\r")
	return partirLineas(previo, false), &errorTexto{comopython.TextoErrorUTF8(contenido, inicio, fin, base, motivo)}
}

// incompleta es cuántos bytes del final de b son el principio, válido, de un
// carácter que sigue en el trozo siguiente.
func incompleta(b []byte) int {
	for n := 1; n <= 3 && n <= len(b); n++ {
		if c := b[len(b)-n]; c < 0x80 || c >= 0xC0 {
			if _, _, motivo, hay := comopython.ErrorUTF8(b[len(b)-n:]); hay && motivo == "unexpected end of data" {
				return n
			}
			return 0
		}
	}
	return 0
}

// partirLineas parte el texto en líneas con los saltos universales, cada una
// con su \n; con todas, también la última sin salto.
func partirLineas(texto string, todas bool) []string {
	lineas := strings.SplitAfter(saltosUniversales(texto), "\n")
	if ultima := lineas[len(lineas)-1]; ultima == "" || !todas {
		lineas = lineas[:len(lineas)-1]
	}
	return lineas
}

// sinNoNumeros cambia por null los NaN, Infinity y -Infinity que json.loads
// admite y Go no. Ninguno vale en un recibo, igual que null: así un recibo con
// ellos falla con el mismo motivo que en Python.
func sinNoNumeros(linea string) string {
	var b strings.Builder
	enCadena, escapado := false, false
	for i := 0; i < len(linea); i++ {
		c := linea[i]
		if enCadena {
			switch {
			case escapado:
				escapado = false
			case c == '\\':
				escapado = true
			case c == '"':
				enCadena = false
			}
			b.WriteByte(c)
			continue
		}
		if c == '"' {
			enCadena = true
		}
		hecho := false
		for _, nombre := range []string{"-Infinity", "Infinity", "NaN"} {
			if strings.HasPrefix(linea[i:], nombre) {
				b.WriteString("null")
				i += len(nombre) - 1
				hecho = true
				break
			}
		}
		if !hecho {
			b.WriteByte(c)
		}
	}
	return b.String()
}
