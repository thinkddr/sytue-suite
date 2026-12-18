// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build darwin && tienda

package sesion

// vueltaPorEsquema: en la Mac App Store el login vuelve del navegador por el esquema
// propio de la app (`sytue-docs://auth/callback`, RFC 8252 §7.1, cliente `sytue-mobile`),
// igual que en iOS, y no al servidor efímero de 127.0.0.1:8921 (§7.3). Escuchar en un
// puerto, aunque sea de loopback, pide `com.apple.security.network.server`, y la revisión
// de Apple rechaza ese derecho en una app que no es un servidor (Guideline 2.4.5(i),
// mensaje automático del 17/10/2026). El esquema ya llega a la app en el Mac: es por
// donde entran los widgets y la vuelta de Matrix (incoming_urls_darwin.m del fork).
const vueltaPorEsquema = true
