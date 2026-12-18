// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// ¿Cuánto hace esperar Drive al entrar? La sonda de la puerta de la bóveda
// (`repro-mail-desbloqueo.mjs`) con Drive: dos pasadas con la cuenta de auditoría contra
// producción —un navegador limpio y VOLVER A ENTRAR en el mismo—, y de cada una cuánto
// tardó la puerta y qué pidió la página.
//
// Drive y Mail son las dos apps que guardan sus datos en la bóveda y enseñan
// «Desbloqueando tus datos cifrados…» hasta que abre; las demás pintan ya y abren la
// suya en segundo plano. Fichero aparte porque el paso `reproductor` de `mobile.yml`
// solo acepta un nombre:
//
//   reproductor=repro-drive-desbloqueo.mjs
process.env.SYTUE_SONDA_APP = 'drive';
await import('./repro-mail-desbloqueo.mjs');
