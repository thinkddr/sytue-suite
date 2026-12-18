// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android

package espacio

import (
	"errors"
	"io"
	"os"
	"strings"

	"git.wow.st/gmp/jni"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// claseAjustes es el proveedor de los ajustes compartidos de Sytue Office
// (apps/fyne/android/java/eu/sytue/nativo/AjustesCompartidos.java). Sus métodos estáticos
// son el cliente: comprueban que la otra app es de la edición, que su proveedor es este y
// que está firmada con la misma clave antes de preguntarle nada.
const claseAjustes = "eu.sytue.nativo.AjustesCompartidos"

const (
	firmaCarpeta = "(Landroid/content/Context;)Ljava/lang/String;"
	firmaEstado  = "(Landroid/content/Context;Ljava/lang/String;)Ljava/lang/String;"
	firmaAbrir   = "(Landroid/content/Context;Ljava/lang/String;Ljava/lang/String;)I"
)

// paresMovil es el transporte de Android. Sin el puente de Java (un binario sin Fyne),
// compartirAjustes falla en la primera llamada y la app abre con sus ajustes.
func paresMovil() pares { return paresAndroid{} }

type paresAndroid struct{}

// cadena llama a un método estático de AjustesCompartidos que devuelve una cadena.
func (paresAndroid) cadena(metodo, firma string, args ...string) (string, error) {
	var out string
	err := sistema.Java(func(env jni.Env, ctx jni.Object) error {
		cls, err := sistema.CargarClase(env, ctx, claseAjustes)
		if err != nil {
			return err
		}
		vals := []jni.Value{jni.Value(ctx)}
		for _, a := range args {
			vals = append(vals, jni.Value(jni.JavaString(env, a)))
		}
		o, err := jni.CallStaticObjectMethod(env, cls, jni.GetStaticMethodID(env, cls, metodo, firma), vals...)
		if err != nil {
			return err
		}
		if o == 0 {
			return errors.New("espacio: AjustesCompartidos." + metodo + " no devolvió nada")
		}
		out = jni.GoString(env, jni.String(o))
		return nil
	})
	return out, err
}

func (p paresAndroid) carpeta() (string, error) { return p.cadena("carpeta", firmaCarpeta) }

func (p paresAndroid) lista() ([]string, error) {
	s, err := p.cadena("pares", firmaCarpeta)
	return strings.Fields(s), err
}

func (p paresAndroid) estado(par string) ([]byte, error) {
	s, err := p.cadena("estado", firmaEstado, par)
	return []byte(s), err
}

// abrir recibe el descriptor que el proveedor de la otra app abrió en solo lectura
// (`ParcelFileDescriptor.detachFd`): el fichero no pasa por una cadena de Java ni por el
// límite de una transacción de Binder.
func (paresAndroid) abrir(par, ruta string) (io.ReadCloser, error) {
	fd := -1
	err := sistema.Java(func(env jni.Env, ctx jni.Object) error {
		cls, err := sistema.CargarClase(env, ctx, claseAjustes)
		if err != nil {
			return err
		}
		fd, err = jni.CallStaticIntMethod(env, cls, jni.GetStaticMethodID(env, cls, "abrir", firmaAbrir),
			jni.Value(ctx), jni.Value(jni.JavaString(env, par)), jni.Value(jni.JavaString(env, ruta)))
		return err
	})
	if err != nil {
		return nil, err
	}
	if fd < 0 {
		return nil, errors.New("espacio: AjustesCompartidos.abrir no dio un descriptor")
	}
	return os.NewFile(uintptr(fd), ruta), nil
}
