// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// # Lo que Mail recuerda en este dispositivo
//
// La densidad de la lista, las conversaciones fijadas, los avisos de respuesta, las
// búsquedas, las firmas de más y los dominios de fuera a los que ya se ha dicho que sí. No
// va en la bóveda por lo mismo que la ventana de deshacer (`preferencias.go`): un tipo de
// documento nuevo dejaría sin buzón a una app sin actualizar. Se pierde que viaje de un
// equipo a otro, y donde se elige se dice («En este dispositivo»).
//
// Las formas y las reglas son las de `apps/frontend/apps/mail/src/client/enElDispositivo.ts`,
// y los casos de los dos están en `testdata/en-el-dispositivo.json`. Lo leído se normaliza:
// algo viejo o tocado a mano se queda en «nada», nunca rompe la lista.

// Las claves, las de la web sin el sufijo de persona.
const (
	ClaveDensidad    = "sytue.mail.densidad"
	ClaveFijadas     = "sytue.mail.fijadas"
	ClaveSeguimiento = "sytue.mail.seguimiento"
	ClaveBusquedas   = "sytue.mail.busquedas"
	ClaveFirmas      = "sytue.mail.firmas"
	ClaveDominios    = "sytue.mail.dominios"
)

// Los topes, los de la web.
const (
	TopeFijadas      = 20
	TopeRecientes    = 6
	TopeGuardadas    = 20
	TopeFirmas       = 10
	TopeSeguimientos = 50
	topeDominios     = 500
)

// DiasSeguimiento son los plazos que se ofrecen, en días.
var DiasSeguimiento = []int{3, 5, 7, 14}

// Las dos densidades de la lista.
const (
	DensidadComoda   = "comoda"
	DensidadCompacta = "compacta"
)

// Seguimiento es «Avisar si no responden»: una conversación que se envió y cuya respuesta
// se espera. Sin el asunto: aquí se guarda en claro, y se lee del buzón cuando toca avisar.
type Seguimiento struct {
	Hilo string `json:"hilo"`
	// Desde es cuándo se envió lo que espera respuesta (ISO).
	Desde string `json:"desde"`
	Dias  int    `json:"dias"`
}

// Busquedas son las hechas hace poco y las guardadas a propósito.
type Busquedas struct {
	Recientes []string `json:"recientes"`
	Guardadas []string `json:"guardadas"`
}

// FirmaExtra es una firma además de la de siempre. De es la dirección «De» con la que entra
// sola; vacía, solo si se elige.
type FirmaExtra struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Texto  string `json:"texto"`
	De     string `json:"de"`
}

// ---- Leer lo guardado ----

func comoTexto(v any) string {
	s, _ := v.(string)
	return s
}

func comoCampos(v any) []map[string]any {
	lista, _ := v.([]any)
	out := make([]map[string]any, 0, len(lista))
	for _, x := range lista {
		if m, es := x.(map[string]any); es {
			out = append(out, m)
		}
	}
	return out
}

// comoCadenas es `cadenas` de la web: textos sin repetir, hasta el tope.
func comoCadenas(v any, tope int) []string {
	lista, _ := v.([]any)
	out := []string{}
	for _, x := range lista {
		if s := comoTexto(x); s != "" && !slices.Contains(out, s) && len(out) < tope {
			out = append(out, s)
		}
	}
	return out
}

func normalizarDensidad(v any) string {
	if v == DensidadCompacta {
		return DensidadCompacta
	}
	return DensidadComoda
}

func normalizarBusquedas(v any) Busquedas {
	m, _ := v.(map[string]any)
	return Busquedas{
		Recientes: comoCadenas(m["recientes"], TopeRecientes),
		Guardadas: comoCadenas(m["guardadas"], TopeGuardadas),
	}
}

func normalizarSeguimientos(v any) []Seguimiento {
	out := []Seguimiento{}
	for _, m := range comoCampos(v) {
		dias, _ := m["dias"].(float64)
		s := Seguimiento{Hilo: comoTexto(m["hilo"]), Desde: comoTexto(m["desde"]), Dias: int(dias)}
		if _, ok := s.enviado(); ok && s.Hilo != "" && s.Dias > 0 && len(out) < TopeSeguimientos {
			out = append(out, s)
		}
	}
	return out
}

func normalizarFirmas(v any) []FirmaExtra {
	out := []FirmaExtra{}
	for _, m := range comoCampos(v) {
		f := FirmaExtra{
			ID: comoTexto(m["id"]), Nombre: comoTexto(m["nombre"]), Texto: comoTexto(m["texto"]),
			De: strings.ToLower(comoTexto(m["de"])),
		}
		if f.ID != "" && f.Nombre != "" && f.Texto != "" && len(out) < TopeFirmas {
			out = append(out, f)
		}
	}
	return out
}

// ---- Las reglas ----

// alternarFijada fija o suelta un hilo. false si ya no caben más: fijarlo todo es no fijar
// nada.
func alternarFijada(fijadas []string, hilo string) ([]string, bool) {
	if i := slices.Index(fijadas, hilo); i >= 0 {
		return slices.Delete(slices.Clone(fijadas), i, i+1), true
	}
	if len(fijadas) >= TopeFijadas {
		return nil, false
	}
	return append([]string{hilo}, fijadas...), true
}

// delante pone q la primera, sin repetirla y hasta el tope.
func delante(lista []string, q string, tope int) []string {
	out := []string{q}
	for _, x := range lista {
		if x != q && len(out) < tope {
			out = append(out, x)
		}
	}
	return out
}

// anotar pone la búsqueda la primera de las recientes, sin repetirla; una guardada no se
// apunta.
func (b Busquedas) anotar(consulta string) Busquedas {
	q := strings.TrimSpace(consulta)
	if q == "" || slices.Contains(b.Guardadas, q) {
		return b
	}
	b.Recientes = delante(b.Recientes, q, TopeRecientes)
	return b
}

func sin(lista []string, q string) []string {
	return slices.DeleteFunc(slices.Clone(lista), func(x string) bool { return x == q })
}

// alternarGuardada guarda la búsqueda (y la quita de las recientes) o, si ya lo estaba, la
// olvida.
func (b Busquedas) alternarGuardada(consulta string) Busquedas {
	q := strings.TrimSpace(consulta)
	switch {
	case q == "":
		return b
	case slices.Contains(b.Guardadas, q):
		b.Guardadas = sin(b.Guardadas, q)
	default:
		b.Recientes, b.Guardadas = sin(b.Recientes, q), delante(b.Guardadas, q, TopeGuardadas)
	}
	return b
}

// firmaPara es la firma con la que se empieza a escribir desde `de`: la suya, o la de siempre.
func firmaPara(firmas []FirmaExtra, de, deSiempre string) string {
	quien := strings.ToLower(strings.TrimSpace(de))
	for _, f := range firmas {
		if quien != "" && f.De == quien {
			return f.Texto
		}
	}
	return deSiempre
}

func (s Seguimiento) enviado() (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, s.Desde)
	return t, err == nil
}

// avisa es cuándo toca avisar de que nadie ha contestado.
func (s Seguimiento) avisa() time.Time {
	t, _ := s.enviado()
	return t.Add(time.Duration(s.Dias) * 24 * time.Hour)
}

// vencidos son los seguimientos cuyo plazo ya pasó, el más antiguo primero.
func vencidos(seguimientos []Seguimiento, ahora time.Time) []Seguimiento {
	out := []Seguimiento{}
	for _, s := range seguimientos {
		if !s.avisa().After(ahora) {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b Seguimiento) int {
		x, _ := a.enviado()
		y, _ := b.enviado()
		return x.Compare(y)
	})
	return out
}

// escrito es quién escribió un mensaje y cuándo.
type escrito struct {
	de    string
	fecha time.Time
}

// contestado dice si ha contestado alguien después de enviarlo. Lo que uno mismo añada no
// cuenta.
func (s Seguimiento) contestado(mensajes []escrito, propias []string) bool {
	desde, _ := s.enviado()
	return slices.ContainsFunc(mensajes, func(m escrito) bool {
		return m.fecha.After(desde) && m.de != "" &&
			!slices.ContainsFunc(propias, func(p string) bool {
				return strings.EqualFold(strings.TrimSpace(p), strings.TrimSpace(m.de))
			})
	})
}

func dominioDe(correo string) string {
	return strings.ToLower(strings.TrimSpace(correo[strings.LastIndexByte(correo, '@')+1:]))
}

// dominiosDeFuera son los dominios de fuera de la organización a los que se escribe por
// primera vez desde este dispositivo, en orden y sin repetir. Una vez por dominio y no en
// cada correo: preguntar siempre enseña a no leer la pregunta, y así salta también con un
// «gmial.com» mal escrito.
//
// Quien escribe desde un buzón personal (`gmail.com`, `sytue.eu`) no tiene «dentro»: nada
// que avisar.
func dominiosDeFuera(destinatarios, propias, conocidos []string) []string {
	dentro := map[string]bool{}
	for _, p := range propias {
		if d := dominioDe(p); d != "" && !model.BuzonPersonal(d) {
			dentro[casaDe(d)] = true
		}
	}
	fuera := []string{}
	if len(dentro) == 0 {
		return fuera
	}
	for _, p := range destinatarios {
		d := dominioDe(p)
		if d != "" && !dentro[casaDe(d)] && !slices.Contains(conocidos, d) && !slices.Contains(fuera, d) {
			fuera = append(fuera, d)
		}
	}
	return fuera
}

// ---- El almacén ----

// guardado es lo que hay en este dispositivo con esa clave, como lo lee la web. Sin
// almacén, lo de esta ventana.
func (b *Buzon) guardado(clave string) any {
	crudo := b.sinAlmacen[clave]
	if b.Preferencias != nil {
		crudo = b.Preferencias.Leer(clave)
	}
	var v any
	_ = json.Unmarshal([]byte(cmp.Or(crudo, "null")), &v)
	return v
}

func (b *Buzon) guardarAqui(clave string, v any) {
	datos, err := json.Marshal(v)
	if err != nil {
		return
	}
	if b.Preferencias != nil {
		b.Preferencias.Poner(clave, string(datos))
		return
	}
	if b.sinAlmacen == nil {
		b.sinAlmacen = map[string]string{}
	}
	b.sinAlmacen[clave] = string(datos)
}

func (b *Buzon) fijadas() []string {
	return comoCadenas(b.guardado(ClaveFijadas), TopeFijadas)
}

func (b *Buzon) busquedas() Busquedas { return normalizarBusquedas(b.guardado(ClaveBusquedas)) }

func (b *Buzon) firmasExtra() []FirmaExtra { return normalizarFirmas(b.guardado(ClaveFirmas)) }

func (b *Buzon) seguimientos() []Seguimiento {
	return normalizarSeguimientos(b.guardado(ClaveSeguimiento))
}

func (b *Buzon) dominiosVistos() []string {
	return comoCadenas(b.guardado(ClaveDominios), topeDominios)
}

// cambiarDensidad guarda la densidad de la lista y la aplica a la que hay debajo.
func (b *Buzon) cambiarDensidad(densidad string) {
	b.guardarAqui(ClaveDensidad, normalizarDensidad(densidad))
	b.P.Bandeja.Compacta = densidad == DensidadCompacta
	b.P.Bandeja.Refresh()
}

// firmaDe es la firma con la que se empieza a escribir desde esa dirección; vacía, la
// principal.
func (b *Buzon) firmaDe(de string) string {
	return firmaPara(b.firmasExtra(), cmp.Or(de, b.principal), b.firma)
}

// EsperaRecordar es lo que una búsqueda se queda quieta antes de pasar a las recientes: sin
// ella, buscar «factura» dejaba apuntadas «fac» y «factu».
const EsperaRecordar = 2 * time.Second

// recordarBusqueda apunta entre las recientes una búsqueda que ha dado algo y se ha quedado
// a la vista.
func (b *Buzon) recordarBusqueda(q string, conResultados bool) {
	if !conResultados {
		return
	}
	vista := b.vista
	b.Esperar(EsperaRecordar, func() {
		if vista == b.vista && b.consulta == q {
			b.guardarAqui(ClaveBusquedas, b.busquedas().anotar(q))
		}
	})
}
