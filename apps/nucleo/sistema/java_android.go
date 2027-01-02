// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android

package sistema

import (
	"errors"
	"sync"

	"git.wow.st/gmp/jni"
)

// # La puerta a Java, sin toolkit
//
// El núcleo habla con Android por JNI —idioma, tema, el Keystore de la sesión— y para
// eso necesita la máquina de Java y un contexto de la app. Los tiene quien arranca la
// actividad, que es el toolkit: antes `gioui.org/app.JavaVM()` y `AppContext()`, que solo
// rellenaba la actividad de Gio y en una APK de Fyne valían cero. Ahora los pide
// `apps/fyne/sesion` con `driver.RunNative` y los deja aquí, así que `apps/nucleo` no
// importa ningún toolkit (ADR 0048).

var enAndroidMu sync.RWMutex

// EnAndroid ejecuta f con la máquina de Java, el entorno JNI del hilo que llama —ya
// enganchado a la máquina— y el contexto de la app. Lo pone quien tiene el toolkit al
// arrancar, antes de leer la sesión; hasta entonces es nil.
var EnAndroid func(f func(vm, env, ctx uintptr) error) error

// PonerEnAndroid sustituye [EnAndroid] bajo cerrojo.
func PonerEnAndroid(fn func(f func(vm, env, ctx uintptr) error) error) {
	enAndroidMu.Lock()
	EnAndroid = fn
	enAndroidMu.Unlock()
}

// ActualizarEnAndroid transforma [EnAndroid] de forma atómica bajo cerrojo.
func ActualizarEnAndroid(fn func(actual func(func(vm, env, ctx uintptr) error) error) func(func(vm, env, ctx uintptr) error) error) {
	enAndroidMu.Lock()
	EnAndroid = fn(EnAndroid)
	enAndroidMu.Unlock()
}

// HayAndroid dice si [EnAndroid] ya está disponible.
func HayAndroid() bool {
	enAndroidMu.RLock()
	ok := EnAndroid != nil
	enAndroidMu.RUnlock()
	return ok
}

// EjecutarEnAndroid invoca [EnAndroid] leyéndolo bajo cerrojo.
func EjecutarEnAndroid(f func(vm, env, ctx uintptr) error) error {
	enAndroidMu.RLock()
	fn := EnAndroid
	enAndroidMu.RUnlock()
	if fn == nil {
		return ErrSinJava
	}
	return fn(f)
}

// ErrSinJava es que todavía nadie ha puesto [EnAndroid].
var ErrSinJava = errors.New("sistema: el toolkit no ha dado todavía la máquina de Java")

// Java es [EnAndroid] con los tipos de `jni`.
func Java(f func(env jni.Env, ctx jni.Object) error) error {
	return EjecutarEnAndroid(func(_, env, ctx uintptr) error { return f(jni.EnvFor(env), jni.Object(ctx)) })
}

// CargarClase trae una clase con el cargador de la app: el de `FindClass` en un hilo
// que no es el de Java solo ve las del sistema, y el de la app ve las dos.
func CargarClase(env jni.Env, ctx jni.Object, nombre string) (jni.Class, error) {
	return jni.LoadClass(env, jni.ClassLoaderFor(env, ctx), nombre)
}
