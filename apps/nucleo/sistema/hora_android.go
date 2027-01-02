// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android

package sistema

import (
	"time"
	_ "time/tzdata" // por si este Android guarda sus zonas donde Go no las busca

	"git.wow.st/gmp/jni"
)

// zonaDelTelefono pregunta a Android su zona y su desfase de ahora:
//
//	TimeZone.getDefault().getID()                              // "Europe/Madrid"
//	TimeZone.getDefault().getOffset(System.currentTimeMillis())
//
// El sistema la renueva en las apps abiertas cuando cambia.
func zonaDelTelefono() (nombre string, desfase int) {
	_ = Java(func(env jni.Env, ctx jni.Object) error {
		clase, err := CargarClase(env, ctx, "java/util/TimeZone")
		if err != nil {
			return err
		}
		zona, err := jni.CallStaticObjectMethod(env, clase,
			jni.GetStaticMethodID(env, clase, "getDefault", "()Ljava/util/TimeZone;"))
		if err != nil {
			return err
		}
		id, err := jni.CallObjectMethod(env, zona, jni.GetMethodID(env, clase, "getID", "()Ljava/lang/String;"))
		if err != nil {
			return err
		}
		nombre = jni.GoString(env, jni.String(id))
		ms, err := jni.CallIntMethod(env, zona, jni.GetMethodID(env, clase, "getOffset", "(J)I"), jni.Value(time.Now().UnixMilli()))
		desfase = int(ms) / 1000
		return err
	})
	return nombre, desfase
}
