// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/json"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # La carpeta en la que se dejó Mail
//
// Mail se abre en la última carpeta que eligió la persona, y no siempre en Recibidos
// (`carpetaRecordada.ts` de la web, con los mismos casos en
// testdata/carpeta-recordada.json). Se recuerda lo que se elige en el lateral o con «g»
// y una letra: una carpeta de Sytue, la carpeta de una cuenta externa o un buzón
// unificado. Una etiqueta o un buzón compartido no son carpetas tuyas y no se
// recuerdan: se vuelve a la última que sí lo era.
//
// Va en el almacén por persona (Preferencias), como «Deshacer el envío»: con el correo
// en la bóveda el servicio no guarda nada del buzón personal. Lo que ya no se puede
// abrir —una carpeta borrada, una cuenta desconectada o que pide volver a iniciar
// sesión, el resumen de las cuentas que no contesta— abre Recibidos SIN borrar lo
// guardado: la próxima vez, si vuelve, se abre otra vez.

// ClaveCarpeta es la de la web (`CLAVE_CARPETA`), sin el sufijo de persona.
const ClaveCarpeta = "sytue.mail.carpeta"

// Los tipos de lo guardado, los de la web.
const (
	recordadaBuzon     = "buzon"
	recordadaCarpeta   = "carpeta"
	recordadaUnificado = "unificado"
)

// carpetaRecordada es lo guardado: una carpeta de Sytue por su id y, si es del sistema,
// su rol (el id cambia al pasar el correo a la bóveda); la carpeta de una cuenta; o un
// buzón unificado por su rol. El cero es «nada guardado».
type carpetaRecordada struct {
	Tipo    string `json:"tipo"`
	ID      string `json:"id,omitempty"`
	Rol     string `json:"rol,omitempty"`
	Cuenta  string `json:"cuenta,omitempty"`
	Carpeta string `json:"carpeta,omitempty"`
}

// leerCarpetaRecordada es `leerCarpetaRecordada` de la web: lo que no se entiende es
// nada guardado. Un campo que no es texto invalida lo guardado entero.
func leerCarpetaRecordada(crudo string) carpetaRecordada {
	var r carpetaRecordada
	if json.Unmarshal([]byte(crudo), &r) != nil {
		return carpetaRecordada{}
	}
	switch r.Tipo {
	case recordadaBuzon:
		if r.ID != "" || r.Rol != "" {
			return carpetaRecordada{Tipo: r.Tipo, ID: r.ID, Rol: r.Rol}
		}
	case recordadaCarpeta:
		if r.Cuenta != "" {
			return carpetaRecordada{Tipo: r.Tipo, Cuenta: r.Cuenta, Carpeta: r.Carpeta}
		}
	case recordadaUnificado:
		if esMezclado(r.Rol) {
			return carpetaRecordada{Tipo: r.Tipo, Rol: r.Rol}
		}
	}
	return carpetaRecordada{}
}

// esperaALasCuentas dice si lo guardado es de las cuentas externas: hay que esperar a
// su resumen para abrirlo.
func (r carpetaRecordada) esperaALasCuentas() bool {
	return r.Tipo == recordadaCarpeta || r.Tipo == recordadaUnificado
}

// aperturaCorreo es lo que se abre: una carpeta de Sytue por su id, o una vista externa.
type aperturaCorreo struct {
	Buzon   string
	Externa *VistaExterna
}

// aperturaRecordada es `aperturaRecordada` de la web: dónde se abre Mail con lo
// guardado, las carpetas de Sytue en el orden del lateral y el árbol de buzones (nil si
// el resumen de las cuentas no contestó). Lo que no se puede abrir cae en Recibidos; sin
// Recibidos, en la primera carpeta; sin carpetas, en nada.
func aperturaRecordada(r carpetaRecordada, carpetas []api.Mailbox, arbol *ArbolDeBuzones) (aperturaCorreo, bool) {
	if arbol != nil && r.Tipo == recordadaUnificado {
		i := slices.IndexFunc(arbol.Unificados, func(u BuzonUnificado) bool { return u.Rol == r.Rol })
		if i >= 0 && slices.ContainsFunc(arbol.Unificados[i].Fuentes, func(f FuenteDeBuzon) bool { return f.Cuenta != cuentaSytue }) {
			return aperturaCorreo{Externa: &VistaExterna{Unificado: r.Rol}}, true
		}
	}
	if arbol != nil && r.Tipo == recordadaCarpeta {
		i := slices.IndexFunc(arbol.Cuentas, func(c CuentaDeBuzones) bool { return c.ID == r.Cuenta })
		if i >= 0 && arbol.Cuentas[i].Estado == "ok" && (r.Carpeta == "" ||
			slices.ContainsFunc(arbol.Cuentas[i].Carpetas, func(f api.ExternalMailFolder) bool { return f.ID == r.Carpeta })) {
			return aperturaCorreo{Externa: &VistaExterna{Cuenta: r.Cuenta, Carpeta: r.Carpeta}}, true
		}
	}
	// Sin cuentas externas, «Todos los enviados» es la carpeta de Enviados de Sytue.
	propia := -1
	if r.Tipo == recordadaBuzon {
		propia = slices.IndexFunc(carpetas, func(m api.Mailbox) bool { return m.ID == r.ID })
	}
	if propia < 0 && r.Rol != "" && (r.Tipo == recordadaBuzon || r.Tipo == recordadaUnificado) {
		propia = slices.IndexFunc(carpetas, func(m api.Mailbox) bool { return m.Role == r.Rol })
	}
	if propia < 0 {
		propia = slices.IndexFunc(carpetas, func(m api.Mailbox) bool { return m.Role == "inbox" })
	}
	if propia < 0 && len(carpetas) > 0 {
		propia = 0
	}
	if propia < 0 {
		return aperturaCorreo{}, false
	}
	return aperturaCorreo{Buzon: carpetas[propia].ID}, true
}

// recordarCarpeta guarda la carpeta elegida. Sin almacén vale lo que dure la ventana,
// que es lo que ya hace la selección.
func (b *Buzon) recordarCarpeta(r carpetaRecordada) {
	b.esperandoCarpeta = false
	if b.Preferencias == nil {
		return
	}
	datos, _ := json.Marshal(r)
	b.Preferencias.Poner(ClaveCarpeta, string(datos))
}

// laRecordada es lo guardado en este dispositivo, o nada.
func (b *Buzon) laRecordada() carpetaRecordada {
	if b.Preferencias == nil {
		return carpetaRecordada{}
	}
	return leerCarpetaRecordada(b.Preferencias.Leer(ClaveCarpeta))
}

// sinVista dice si no hay nada a la vista: ni carpeta, ni etiqueta, ni vista externa,
// ni buzón compartido. Solo entonces se abre lo recordado.
func (b *Buzon) sinVista() bool {
	return b.carpetaID == "" && b.etiquetaID == "" && b.externa == nil && b.compartido == nil
}

// abrirLaRecordada abre, al cargar las carpetas, la última elegida en este dispositivo.
// La de una cuenta externa, o un buzón unificado, espera al resumen de las cuentas
// (cargarExternas la vuelve a llamar): abrir Recibidos y saltar luego pediría una lista
// para nada. Lo que cae en Recibidos porque no se pudo abrir no pisa lo guardado. Dice
// si abrió algo.
func (b *Buzon) abrirLaRecordada() bool {
	r := b.laRecordada()
	resumen := b.P.Menu.EstadoExternas == Listo
	if r.esperaALasCuentas() && b.CorreoExterno != nil && !resumen && b.P.Menu.EstadoExternas != Error {
		b.esperandoCarpeta = true
		return false
	}
	b.esperandoCarpeta = false
	var arbol *ArbolDeBuzones
	if resumen {
		a := arbolDeBuzones(b.P.Locale, b.carpetas, b.resumenExternas)
		arbol = &a
	}
	a, ok := aperturaRecordada(r, b.carpetas, arbol)
	switch {
	case !ok:
		b.P.Bandeja.Estado = Vacio // ni una carpeta: no hay lista que esperar
		return false
	case a.Externa != nil:
		b.abrirVistaExterna(*a.Externa)
	default:
		i := slices.IndexFunc(b.carpetas, func(m api.Mailbox) bool { return m.ID == a.Buzon })
		b.verCarpeta(carpetaDe(b.carpetas[i]))
	}
	return true
}

// alLlegarElResumen abre la carpeta recordada que esperaba al resumen de las cuentas, si
// nadie ha elegido otra cosa mientras tanto.
func (b *Buzon) alLlegarElResumen() {
	if !b.esperandoCarpeta {
		return
	}
	b.esperandoCarpeta = false
	if b.sinVista() && !b.abrirLaRecordada() {
		b.P.Refrescar()
	}
}
