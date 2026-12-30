// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android

package escritorio

/*
#include <jni.h>
*/
import "C"

import (
	"encoding/json"
	"net/url"
	"unsafe"

	"git.wow.st/gmp/jni"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// Los avisos de Android los pone la clase propia de la APK `eu.sytue.nativo.AvisosSistema`
// (apps/fyne/android/java). Aquí se le dice qué, en JSON; hasta 2026-12 era todo JNI en C, que
// no podía atender ni una alarma ni un botón: las dos cosas le llegan a una clase.

const claseAvisosSistema = "eu.sytue.nativo.AvisosSistema"

// canalAndroid y avisoAndroid son lo que lee AvisosSistema.java.
type canalAndroid struct {
	Canal  string `json:"canal"`
	Nombre string `json:"nombre"`
	Alta   bool   `json:"alta,omitempty"`
}

type avisoAndroid struct {
	canalAndroid
	Clave    string         `json:"clave"`
	Titulo   string         `json:"titulo"`
	Cuerpo   string         `json:"cuerpo"`
	Enlace   string         `json:"enlace,omitempty"`
	Botones  []botonAndroid `json:"botones,omitempty"`
	Posponer string         `json:"posponer,omitempty"`
	Minutos  int            `json:"minutos,omitempty"`
	Exacto   bool           `json:"exacto,omitempty"`
}

type botonAndroid struct {
	Titulo string `json:"titulo"`
	Enlace string `json:"enlace"`
	Abre   bool   `json:"abre,omitempty"`
}

func canalDe(c Canal) canalAndroid { return canalAndroid{Canal: c.ID, Nombre: c.Nombre, Alta: c.Alta} }

// enAvisosSistema llama a un método estático `void (Context, String)` de la clase, o con
// `cuando`, `void (Context, String, long)`.
func enAvisosSistema(metodo string, v any, cuando ...int64) error {
	datos, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return sistema.Java(func(env jni.Env, ctx jni.Object) error {
		cls, err := sistema.CargarClase(env, ctx, claseAvisosSistema)
		if err != nil {
			return err
		}
		firma, args := "(Landroid/content/Context;Ljava/lang/String;)V", []jni.Value{jni.Value(ctx), jni.Value(jni.JavaString(env, string(datos)))}
		if len(cuando) > 0 {
			firma, args = "(Landroid/content/Context;Ljava/lang/String;J)V", append(args, jni.Value(cuando[0]))
		}
		return jni.CallStaticVoidMethod(env, cls, jni.GetStaticMethodID(env, cls, metodo, firma), args...)
	})
}

func prepararAvisos(canales []Canal) error {
	lista := make([]canalAndroid, len(canales))
	for i, c := range canales {
		lista[i] = canalDe(c)
	}
	return enAvisosSistema("preparar", lista)
}

// avisar pone el aviso con un PendingIntent que abre su [EnlaceDeAviso] en esta app, y
// de ahí vuelve a [Pulsado] por el receptor de enlaces, como en Windows. Si Android mató
// el proceso, el mismo enlace arranca la app (`GoNativeActivity.onCreate` lo entrega) y
// el aviso lleva su destino.
func avisar(a Aviso) error {
	if a.Esquema == "" {
		return ErrNoDisponible
	}
	clave := apuntar(a)
	enlace := EnlaceDeAviso(a.Esquema, clave, a.Destino)
	j := avisoAndroid{canalAndroid: canalDe(a.Canal), Clave: a.Clave, Titulo: a.Titulo, Cuerpo: a.Cuerpo, Enlace: enlace}
	if j.Clave == "" {
		j.Clave = clave // suelto: su propia clave al azar
	}
	for _, x := range accionesOfrecidas(a.Acciones) {
		j.Botones = append(j.Botones, botonAndroid{Titulo: x.Titulo, Enlace: EnlaceDeAccion(enlace, x.ID), Abre: x.Abre})
	}
	return enAvisosSistema("poner", j)
}

func retirar(_ string, claves []string) error { return enAvisosSistema("retirar", claves) }

func programar(p Programado) error {
	return enAvisosSistema("programar", avisoAndroid{
		canalAndroid: canalDe(p.Canal), Clave: p.Clave, Titulo: p.Titulo, Cuerpo: p.Cuerpo, Enlace: p.Enlace,
		Posponer: p.Posponer, Minutos: p.Minutos, Exacto: p.Exacto,
	}, p.Cuando.UnixMilli())
}

func desprogramar(_ string, claves []string) error { return enAvisosSistema("desprogramar", claves) }

func permisoDeAvisos() Permiso {
	r := PermisoDesconocido
	_ = sistema.Java(func(env jni.Env, ctx jni.Object) error {
		cls, err := sistema.CargarClase(env, ctx, claseAvisosSistema)
		if err != nil {
			return err
		}
		si, err := jni.CallStaticBooleanMethod(env, cls,
			jni.GetStaticMethodID(env, cls, "permitidos", "(Landroid/content/Context;)Z"), jni.Value(ctx))
		if err != nil {
			return err
		}
		r = PermisoNegado
		if si {
			r = PermisoDado
		}
		return nil
	})
	return r
}

func abrirAjustesDeAvisos(string) error {
	return sistema.Java(func(env jni.Env, ctx jni.Object) error {
		cls, err := sistema.CargarClase(env, ctx, claseAvisosSistema)
		if err != nil {
			return err
		}
		return jni.CallStaticVoidMethod(env, cls,
			jni.GetStaticMethodID(env, cls, "abrirAjustes", "(Landroid/content/Context;)V"), jni.Value(ctx))
	})
}

// Java_eu_sytue_nativo_AvisosSistema_boton es `AvisosSistema.boton(String)`: un botón que no
// abre la app. Dice si lo ha hecho, que solo puede ser si el aviso lo puso este proceso: con
// otra clave no se hace nada, y Java deja el aviso con su toque.
//
//export Java_eu_sytue_nativo_AvisosSistema_boton
func Java_eu_sytue_nativo_AvisosSistema_boton(env *C.JNIEnv, _ C.jclass, enlace C.jstring) C.jboolean { //nolint:revive // el nombre lo pone JNI
	u, err := url.Parse(jni.GoString(jni.EnvFor(uintptr(unsafe.Pointer(env))), jni.String(enlace)))
	if err != nil {
		return C.JNI_FALSE
	}
	q := u.Query()
	if u.Path != rutaAviso || !pulsar(q.Get("clave"), q.Get(parametroAccion), "") {
		return C.JNI_FALSE
	}
	return C.JNI_TRUE
}

// accionesDeAviso: botones sí; escribir en el aviso, todavía no.
//
// ponytail: `RemoteInput` pide un PendingIntent mutable y que Go esté vivo para contestar;
// se añade cuando Rooms conteste desde el teléfono.
func accionesDeAviso() (botones, texto bool) { return true, false }

// El lanzador pone el punto él solo mientras haya avisos en la bandeja.
func insignia(string, int) error { return nil }

func hayBandeja() bool { return true }
