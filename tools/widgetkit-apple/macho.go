// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"debug/macho"
	"errors"
	"slices"
)

// rodaja es lo que la herramienta mira de cada arquitectura de un Mach-O: lo que antes
// leía de `otool -hv` (el tipo), `lipo -archs` (el nombre), `vtool -show-build` (el
// mínimo), `otool -L` y `otool -l` (lo que enlaza y sus rpath) y `nm -gU` (los símbolos
// globales definidos). Se lee con debug/macho, sin lanzar nada: en el Mac del CI esas
// herramientas, lanzadas con `xcrun` desde Go, devolvían la salida vacía con código 0
// (ci-desktop 50768984344 y 50770353946) y ni la extensión de macOS ni el puente
// pasaban.
type rodaja struct {
	arquitectura string
	tipo         macho.Type
	// minimos son los de LC_BUILD_VERSION y LC_VERSION_MIN_*, como los escribe vtool:
	// [13, 0] o, con parche, [13, 0, 1].
	minimos [][]int
	// bibliotecas son las de LC_LOAD_DYLIB y sus variantes; rpaths, las de LC_RPATH.
	bibliotecas, rpaths []string
	// globales son los símbolos externos definidos de la tabla de símbolos.
	globales []string
}

// Las órdenes de carga que se leen (mach-o/loader.h).
const (
	lcVersionMinMacOSX   macho.LoadCmd = 0x24
	lcVersionMinIPhoneOS macho.LoadCmd = 0x25
	lcBuildVersion       macho.LoadCmd = 0x32
	lcRpath              macho.LoadCmd = 0x8000001c
)

// Las órdenes que cargan una biblioteca: LC_LOAD_DYLIB, LC_LOAD_WEAK_DYLIB,
// LC_REEXPORT_DYLIB, LC_LAZY_LOAD_DYLIB y LC_LOAD_UPWARD_DYLIB.
var ordenesDeBiblioteca = []macho.LoadCmd{0xc, 0x80000018, 0x8000001f, 0x20, 0x80000023}

// Los bits de n_type (mach-o/nlist.h).
const (
	nStab = 0xe0
	nType = 0x0e
	nExt  = 0x01
)

// leerMachO lee las rodajas de un Mach-O fino o universal, en el orden del fichero
// (el de `lipo -archs`).
func leerMachO(ruta string) ([]rodaja, error) {
	gordo, err := macho.OpenFat(ruta)
	if err == nil {
		defer gordo.Close()
		rodajas := make([]rodaja, 0, len(gordo.Arches))
		for _, a := range gordo.Arches {
			rodajas = append(rodajas, rodajaDe(a.File))
		}
		return rodajas, nil
	}
	if !errors.Is(err, macho.ErrNotFat) {
		return nil, err
	}
	fino, err := macho.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer fino.Close()
	return []rodaja{rodajaDe(fino)}, nil
}

func rodajaDe(f *macho.File) rodaja {
	r := rodaja{arquitectura: nombreArquitectura(f.Cpu, f.SubCpu), tipo: f.Type}
	for _, l := range f.Loads {
		crudo := l.Raw()
		if len(crudo) < 12 {
			continue
		}
		orden := macho.LoadCmd(f.ByteOrder.Uint32(crudo))
		switch {
		case orden == lcBuildVersion && len(crudo) >= 16: // cmd, cmdsize, platform, minos…
			r.minimos = append(r.minimos, versionEmpaquetada(f.ByteOrder.Uint32(crudo[12:])))
		case orden == lcVersionMinMacOSX || orden == lcVersionMinIPhoneOS: // cmd, cmdsize, version, sdk
			r.minimos = append(r.minimos, versionEmpaquetada(f.ByteOrder.Uint32(crudo[8:])))
		case orden == lcRpath: // cmd, cmdsize, desplazamiento de la ruta
			r.rpaths = append(r.rpaths, cadenaDe(crudo, f.ByteOrder.Uint32(crudo[8:])))
		case slices.Contains(ordenesDeBiblioteca, orden): // cmd, cmdsize, desplazamiento del nombre…
			r.bibliotecas = append(r.bibliotecas, cadenaDe(crudo, f.ByteOrder.Uint32(crudo[8:])))
		}
	}
	if f.Symtab != nil {
		for _, s := range f.Symtab.Syms {
			if s.Type&nStab == 0 && s.Type&nExt != 0 && s.Type&nType != 0 {
				r.globales = append(r.globales, s.Name)
			}
		}
	}
	return r
}

// cadenaDe es la cadena terminada en NUL que empieza en `desde` dentro de la orden.
func cadenaDe(crudo []byte, desde uint32) string {
	if int(desde) >= len(crudo) {
		return ""
	}
	cadena := crudo[desde:]
	if fin := bytes.IndexByte(cadena, 0); fin >= 0 {
		cadena = cadena[:fin]
	}
	return string(cadena)
}

// versionEmpaquetada es X.Y.Z de xxxx.yy.zz, sin el parche cuando es 0 (como vtool).
func versionEmpaquetada(v uint32) []int {
	partes := []int{int(v >> 16), int(v >> 8 & 0xff)}
	if parche := int(v & 0xff); parche != 0 {
		partes = append(partes, parche)
	}
	return partes
}

// nombreArquitectura es el nombre que daría `lipo -archs`.
func nombreArquitectura(cpu macho.Cpu, sub uint32) string {
	sub &^= 0xff000000 // las capacidades (CPU_SUBTYPE_LIB64, PAC) no cambian el nombre
	switch {
	case cpu == macho.CpuArm64 && sub == 2:
		return "arm64e"
	case cpu == macho.CpuArm64:
		return "arm64"
	case cpu == macho.CpuAmd64 && sub == 8:
		return "x86_64h"
	case cpu == macho.CpuAmd64:
		return "x86_64"
	case cpu == macho.Cpu386:
		return "i386"
	case cpu == macho.CpuArm:
		return "arm"
	}
	return cpu.String()
}
