// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

// El par de la declaración de exportación de Apple.
const (
	claveUso    = "ITSAppUsesNonExemptEncryption"
	claveCodigo = "ITSEncryptionExportComplianceCode"
)

// codigoValido es el código aprobado por Apple tal como lo admite App Store
// Connect: una cadena no vacía, sin espacios alrededor, sin caracteres de control y
// que no sea «[]» (lo que deja un secreto de GitHub vacío pasado por toJSON).
func codigoValido(v any) bool {
	s, ok := v.(string)
	if !ok || s == "[]" || strings.TrimFunc(s, espacioPy) != s || s == "" {
		return false
	}
	for _, r := range s {
		if r < 32 {
			return false
		}
	}
	return true
}

// cifrado es copiar_cifrado_apple: lleva la declaración de cifrado del Info.plist
// canónico (apps/fyne/xcode) al del artefacto antes de firmarlo, sin tocar nada más
// y en el formato (XML o binario) y el orden de claves que ya tenía.
func cifrado(_ *entorno, args []string) error {
	fuente, destino := args[0], args[1]
	canonico, err := leerDict(fuente)
	if err != nil {
		return err
	}
	_, hayCodigo := canonico[claveCodigo]
	exento := esFalse(canonico[claveUso]) && !hayCodigo
	documentado := esTrue(canonico[claveUso]) && codigoValido(canonico[claveCodigo])
	if !exento && !documentado {
		return salir("error: el plist canónico debe declarar FALSE sin código o TRUE con código aprobado")
	}
	original, err := os.ReadFile(destino) //nolint:gosec // G304: el Info.plist que pasa empaquetar.sh.
	if err != nil {
		return err
	}
	info, err := plist.DictOrdenado(original)
	if err != nil {
		return err
	}
	for _, clave := range []string{claveUso, claveCodigo} {
		info = info.Quitar(clave)
		if v, ok := canonico[clave]; ok {
			info = info.Poner(clave, v)
		}
	}
	escribir := plist.Escribir
	if bytes.HasPrefix(original, []byte("bplist00")) {
		escribir = plist.EscribirBinario
	}
	datos, err := escribir(info)
	if err != nil {
		return err
	}
	return escribirFichero(destino, datos)
}

// cifradoXcode es el preparar_cifrado de ci_post_clone.sh (Xcode Cloud): valida los
// dos Info.plist de apps/fyne/xcode y, con SYTUE_APP_ENCRYPTION_EXPORT_CODE, les
// pone TRUE y ese código. Valida los dos antes de escribir ninguno.
func cifradoXcode(e *entorno, args []string) error {
	raiz := args[0]
	valor := e.variable("SYTUE_APP_ENCRYPTION_EXPORT_CODE")
	if valor != "" && !codigoValido(valor) {
		return salir("error: SYTUE_APP_ENCRYPTION_EXPORT_CODE no contiene un código; se omite o se aporta el aprobado por Apple")
	}
	type infoPlist struct {
		ruta string
		info plist.Ordenado
	}
	var plists []infoPlist
	for _, plataforma := range []string{"ios", "macos"} {
		ruta := "apps/fyne/xcode/Info-" + plataforma + ".plist"
		datos, err := os.ReadFile(filepath.Join(raiz, ruta)) //nolint:gosec // G304: la raíz que pasa ci_post_clone.sh.
		if err != nil {
			return err
		}
		info, err := plist.DictOrdenado(datos)
		if err != nil {
			return err
		}
		uso, _ := info.Valor(claveUso)
		codigo, hayCodigo := info.Valor(claveCodigo)
		exento := esFalse(uso) && !hayCodigo
		documentado := esTrue(uso) && codigoValido(codigo)
		if !exento && !documentado {
			return salir(fmt.Sprintf("error: %s requiere FALSE sin código o el par TRUE + código no vacío; no se sube a Apple", ruta))
		}
		plists = append(plists, infoPlist{ruta, info})
	}
	for _, p := range plists {
		uso, _ := p.info.Valor(claveUso)
		codigo, _ := p.info.Valor(claveCodigo)
		// `nuevo != info`: solo se escribe lo que cambia.
		if valor == "" || (esTrue(uso) && codigo == valor) {
			continue
		}
		datos, err := plist.Escribir(p.info.Poner(claveUso, true).Poner(claveCodigo, valor))
		if err != nil {
			return err
		}
		if err := escribirFichero(filepath.Join(raiz, p.ruta), datos); err != nil {
			return err
		}
	}
	if valor != "" {
		fmt.Fprintln(e.salida, "Cifrado: código aportado por el workflow")
	} else {
		fmt.Fprintln(e.salida, "Cifrado: metadatos de exportación validados")
	}
	return nil
}
