/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de gestión de personas de Sytue Admin (acceso efectivo,
 * sesiones, bajas recuperables, lotes, export del directorio, dispositivos,
 * auditoría y roles): traducción del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hu: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Mit tehet, és miért',
  'gestion.acceso.ver': 'Megjelenítés',
  'gestion.acceso.error': 'A tényleges hozzáférés nem tölthető be.',
  'gestion.acceso.ayuda':
    'A Sytue ID ugyanazzal a szabállyal számolja, amellyel engedélyez. Minden jogosultságnál látszik, honnan származik; ha eltávolítja a forrást, nézze át az itt felsorolt többit is.',
  'gestion.acceso.sinPermisos': 'Nincs adminisztrációs jogosultság.',
  'gestion.acceso.fuente.integrado': 'Beépített szerepkör: {role}',
  'gestion.acceso.fuente.rol': 'Szerepkör: {name}',
  'gestion.acceso.fuente.elevacion': 'Emelt szint: {name}, eddig: {when}',
  'gestion.acceso.pendientes': 'Jóváhagyásra váró emelések',
  'gestion.acceso.pendiente': '{role}, kérve: {when}',
  'gestion.acceso.grupos': 'Csoportok',
  'gestion.acceso.sinGrupos': 'Egyetlen csoportnak sem tagja.',
  'gestion.acceso.calculado': 'Számítva: {when}',
  'gestion.sesiones.titulo': 'Nyitott munkamenetek',
  'gestion.sesiones.ver': 'Megjelenítés',
  'gestion.sesiones.error': 'A munkamenetek nem tölthetők be.',
  'gestion.sesiones.vacia': 'Nincs nyitott munkamenet.',
  'gestion.sesiones.inicio': 'bejelentkezve: {when}',
  'gestion.sesiones.caduca': 'lejár: {when}',
  'gestion.sesiones.mfa': 'Második faktor',
  'gestion.sesiones.sinMfa': 'Csak jelszó',
  'gestion.sesiones.total': 'Nyitott munkamenetek: {count}',
  'gestion.bajas.titulo': 'Lezárt fiókok, amelyek még visszaállíthatók',
  'gestion.bajas.ayuda':
    'A lezárt fiók {days} napig megőrzi az adatait. A visszaállítás felfüggesztve hozza vissza: a hozzáféréshez aktiválja újra a címtárban.',
  'gestion.bajas.cerrada': 'lezárva: {when}',
  'gestion.bajas.motivo': 'ok: {reason}',
  'gestion.bajas.quedan': 'Hátralévő napok: {count}',
  'gestion.bajas.restaurar': 'Visszaállítás',
  'gestion.bajas.confirmarTitulo': 'Visszaállítja: {name}?',
  'gestion.bajas.confirmar':
    'A fiók felfüggesztve, az adataival tér vissza. Senki sem léphet be vele, amíg újra nem aktiválja.',
  'gestion.bajas.restaurada': '{name} visszaállítva',
  'gestion.bajas.reactivar': 'Fel van függesztve: a hozzáféréshez aktiválja a címtárban.',
  'gestion.bajas.fallo': 'A fiókot nem sikerült visszaállítani',
  'gestion.retenidas.titulo': 'Távozott személyek visszatartott alkalmazásai',
  'gestion.retenidas.ayuda':
    'Amikor valaki egy alkalmazást a privát széfjébe helyezett, az adatainak szerveren lévő másolata befagyott. Ha már nincs itt, hogy feloldja, visszaállíthatja a szerveren lévő adatokra. A Mail innen soha nem oldható fel.',
  'gestion.retenidas.personales':
    'A(z) {drive} és a(z) {hub} a személyé: itt csak akkor oldhatók fel, ha a fiók már nem térhet vissza.',
  'gestion.retenidas.situacion.former_member': 'Már nem tag',
  'gestion.retenidas.situacion.deleted': 'Fiók törölve',
  'gestion.retenidas.situacion.erasing': 'Fiók törlése folyamatban',
  'gestion.retenidas.situacion.closed': 'Fiók lezárva',
  'gestion.retenidas.situacion.restorable': 'Lezárva, még visszaállítható',
  'gestion.retenidas.situacion.unknown': 'Ismeretlen fiók',
  'gestion.retenidas.desde': 'befagyasztva ekkor óta: {when}',
  'gestion.retenidas.noSoltable': 'innen nem oldható fel',
  'gestion.retenidas.salio': 'Távozott a szervezetből: {when}.',
  'gestion.retenidas.salioAntes': 'Távozott a szervezetből: {date} előtt.',
  'gestion.retenidas.gracia':
    'Ha {date} előtt visszatér, az alkalmazásait úgy találja, ahogy hagyta. A mostani feloldás nem várja meg azt a napot, és nem vonható vissza.',
  'gestion.retenidas.soltar': 'Feloldás',
  'gestion.retenidas.confirmarTitulo':
    'Visszaállítja {name} alkalmazásait a szerveren lévő adatokra?',
  'gestion.retenidas.confirmar':
    'Visszatérnek a szerveren lévő adatokhoz, ahogy a befagyasztáskor voltak: {products}. A személy értesítést kap, ha a fiókja még nyitva van, és egy másik szervezethez tartozik.',
  'gestion.retenidas.entiendo':
    'Tudomásul veszem, hogy elvész, amit a befagyasztás után csak a széfbe írtak',
  'gestion.retenidas.resultado.released': 'Újra a szerveren lévő adatokon: {products}',
  'gestion.retenidas.resultado.stale':
    'A lista betöltése óta megváltozott; semmi sem történt: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Ennél a fióknál nem oldható fel: {products}',
  'gestion.retenidas.resultado.merging':
    'A szervezet összevonása folyamatban van; semmi sem lett feloldva. Próbálja újra, amikor befejeződött: {products}',
  'gestion.retenidas.resultado.error': 'Nem sikerült feloldani; próbálja újra: {products}',
  'gestion.retenidas.nada': 'Ennek a személynek már nincs itt semmi visszatartva',
  'gestion.retenidas.esMiembro': 'Ismét tag: az alkalmazásait csak ő maga oldhatja fel',
  'gestion.retenidas.fallo':
    'A feloldás nem fejeződött be: nézze meg a listában, mi van még visszatartva.',
  'gestion.directorio.exportar': 'CSV exportálása',
  'gestion.dispositivos.buscar': 'Személy, eszköz vagy IP keresése',
  'gestion.dispositivos.confianza': 'Szűrés megbízhatóság szerint',
  'gestion.dispositivos.todos': 'Minden eszköz',
  'gestion.dispositivos.recuento': '{total}-ből {count} látható',
  'gestion.dispositivos.sinResultados': 'Nincs egyező eszköz.',
  'gestion.auditoria.rango': 'Gyors időszak',
  'gestion.auditoria.hoy': 'Ma',
  'gestion.auditoria.7d': '7 nap',
  'gestion.auditoria.30d': '30 nap',
  'gestion.roles.duplicar': 'Kettőzés',
  'gestion.roles.copia': '{name} (másolat)',
  'gestion.lotes.titulo': 'Legutóbbi tömeges műveletek',
  'gestion.lotes.ayuda': 'Mit alkalmaztak egyszerre több személyre, és kire nem lehetett.',
  'gestion.lotes.ver': 'Megjelenítés',
  'gestion.lotes.error': 'A tömeges műveletek nem tölthetők be.',
  'gestion.lotes.vacio': 'Még nincs tömeges művelet.',
  'gestion.lotes.progreso': '{total}-ből {done}',
  'gestion.lotes.accion.setRole': 'Szerepkör módosítása',
  'gestion.lotes.estado.ejecutando': 'Folyamatban',
  'gestion.lotes.estado.terminado': 'Befejezve',
  'gestion.lotes.estado.cancelado': 'Megszakítva',
  'gestion.lotes.estado.interrumpido': 'Megszakadt',
  'gestion.lotes.detalle': 'Részletek',
  'gestion.lotes.todosBien': 'Mindenkire alkalmazva.',
  'gestion.lote.fallos': 'Nem alkalmazva',
  'gestion.lote.cerrar': 'Bezárás',
  'gestion.lote.codigo.not_found': 'nem tagja ennek a szervezetnek',
  'gestion.lote.codigo.self': 'ez Ön',
  'gestion.lote.codigo.forbidden': 'tulajdonost csak tulajdonos módosíthat',
  'gestion.lote.codigo.deleted': 'a fiók le van zárva',
  'gestion.lote.codigo.last_owner': 'a szervezet utolsó tulajdonosa',
  'gestion.lote.codigo.last_admin': 'a szervezet utolsó rendszergazdája',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'a Rooms nem erősítette meg; semmi sem változott, próbálja újra, amikor a Rooms újra elérhető',
  'gestion.lote.codigo.platform_blocked':
    'A Sytue letiltotta ezt a fiókot; csak a Sytue oldhatja fel a tiltást',
  'gestion.lote.codigo.error': 'váratlan hiba; próbálja újra',
  'gestion.lote.seleccionarVisibles': 'Összes látható kijelölése ({count})',
  'gestion.lote.recortado':
    'Egy tömeges művelet legfeljebb {max} személyre vonatkozhat: az első {max} látható van kijelölve.',
};
