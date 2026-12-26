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

export const sk: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Čo smie robiť a prečo',
  'gestion.acceso.ver': 'Zobraziť',
  'gestion.acceso.error': 'Efektívny prístup sa nepodarilo načítať.',
  'gestion.acceso.ayuda':
    'Počíta ho Sytue ID rovnakým pravidlom, akým autorizuje. Pri každom oprávnení je uvedené, odkiaľ pochádza; ak tento zdroj odstránite, skontrolujte ostatné uvedené tu.',
  'gestion.acceso.sinPermisos': 'Žiadne správcovské oprávnenia.',
  'gestion.acceso.fuente.integrado': 'Vstavaná rola: {role}',
  'gestion.acceso.fuente.rol': 'Rola: {name}',
  'gestion.acceso.fuente.elevacion': 'Povýšené na {name} do {when}',
  'gestion.acceso.pendientes': 'Povýšenia čakajúce na schválenie',
  'gestion.acceso.pendiente': '{role}, vyžiadané {when}',
  'gestion.acceso.grupos': 'Skupiny',
  'gestion.acceso.sinGrupos': 'Nie je v žiadnej skupine.',
  'gestion.acceso.calculado': 'Vypočítané {when}',
  'gestion.sesiones.titulo': 'Otvorené relácie',
  'gestion.sesiones.ver': 'Zobraziť',
  'gestion.sesiones.error': 'Relácie sa nepodarilo načítať.',
  'gestion.sesiones.vacia': 'Žiadne otvorené relácie.',
  'gestion.sesiones.inicio': 'prihlásenie {when}',
  'gestion.sesiones.caduca': 'vyprší {when}',
  'gestion.sesiones.mfa': 'Druhý faktor',
  'gestion.sesiones.sinMfa': 'Iba heslo',
  'gestion.sesiones.total': 'Otvorené relácie: {count}',
  'gestion.bajas.titulo': 'Uzavreté účty, ktoré ešte môžete obnoviť',
  'gestion.bajas.ayuda':
    'Uzavretý účet si údaje uchová {days} dní. Obnovením sa vráti pozastavený: prístup vrátite jeho opätovnou aktiváciou v adresári.',
  'gestion.bajas.cerrada': 'uzavretý {when}',
  'gestion.bajas.motivo': 'dôvod: {reason}',
  'gestion.bajas.quedan': 'Zostáva dní: {count}',
  'gestion.bajas.restaurar': 'Obnoviť',
  'gestion.bajas.confirmarTitulo': 'Obnoviť účet {name}?',
  'gestion.bajas.confirmar':
    'Účet sa vráti pozastavený aj s údajmi. Kým ho znova neaktivujete, nikto sa doň neprihlási.',
  'gestion.bajas.restaurada': 'Účet {name} obnovený',
  'gestion.bajas.reactivar': 'Je pozastavený: prístup vrátite jeho aktiváciou v adresári.',
  'gestion.bajas.fallo': 'Účet sa nepodarilo obnoviť',
  'gestion.retenidas.titulo': 'Zadržané aplikácie ľudí, ktorí odišli',
  'gestion.retenidas.ayuda':
    'Keď niekto presunul aplikáciu do svojho súkromného trezoru, serverová kópia jeho údajov v nej sa zmrazila. Ak tu už nie je, aby ju uvoľnil, môžete ju vrátiť k údajom na serveri. Mail sa odtiaľto nikdy neuvoľňuje.',
  'gestion.retenidas.personales':
    '{drive} a {hub} patria danej osobe: uvoľniť ich tu možno až vtedy, keď sa účet už nemôže vrátiť.',
  'gestion.retenidas.situacion.former_member': 'Už nie je členom',
  'gestion.retenidas.situacion.deleted': 'Účet odstránený',
  'gestion.retenidas.situacion.erasing': 'Účet sa odstraňuje',
  'gestion.retenidas.situacion.closed': 'Účet zatvorený',
  'gestion.retenidas.situacion.restorable': 'Zatvorený, ešte sa dá obnoviť',
  'gestion.retenidas.situacion.unknown': 'Neznámy účet',
  'gestion.retenidas.desde': 'zmrazené od {when}',
  'gestion.retenidas.noSoltable': 'odtiaľto sa nedá uvoľniť',
  'gestion.retenidas.salio': 'Odchod z organizácie: {when}.',
  'gestion.retenidas.salioAntes': 'Odchod z organizácie: pred {date}.',
  'gestion.retenidas.gracia':
    'Ak sa táto osoba vráti pred {date}, nájde svoje aplikácie bez zmeny. Uvoľnenie teraz na ten deň nečaká a nedá sa vrátiť späť.',
  'gestion.retenidas.soltar': 'Uvoľniť',
  'gestion.retenidas.confirmarTitulo': 'Vrátiť aplikácie používateľa {name} k údajom na serveri?',
  'gestion.retenidas.confirmar':
    'Vrátia sa k údajom na serveri v stave z času zmrazenia: {products}. Osoba dostane upozornenie, ak je jej účet stále otvorený a patrí do inej organizácie.',
  'gestion.retenidas.entiendo':
    'Rozumiem, že sa stratí to, čo sa po zmrazení zapísalo len do trezoru',
  'gestion.retenidas.resultado.released': 'Späť pri údajoch na serveri: {products}',
  'gestion.retenidas.resultado.stale':
    'Od načítania zoznamu sa to zmenilo; nič sa neurobilo: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Pre tento účet sa nedá uvoľniť: {products}',
  'gestion.retenidas.resultado.merging':
    'Organizácia sa zlučuje; nič sa neuvoľnilo. Skúste to znova, keď sa zlučovanie skončí: {products}',
  'gestion.retenidas.resultado.error': 'Nepodarilo sa uvoľniť; skúste to znova: {products}',
  'gestion.retenidas.nada': 'Táto osoba tu už nemá nič zadržané',
  'gestion.retenidas.esMiembro': 'Je opäť členom: svoje aplikácie môže uvoľniť len táto osoba',
  'gestion.retenidas.fallo':
    'Uvoľnenie sa nedokončilo: v zozname skontrolujte, čo je stále zadržané.',
  'gestion.directorio.exportar': 'Exportovať CSV',
  'gestion.dispositivos.buscar': 'Hľadať osobu, zariadenie alebo IP',
  'gestion.dispositivos.confianza': 'Filtrovať podľa dôvery',
  'gestion.dispositivos.todos': 'Všetky zariadenia',
  'gestion.dispositivos.recuento': 'Zobrazené {count} z {total}',
  'gestion.dispositivos.sinResultados': 'Žiadne zariadenie nezodpovedá.',
  'gestion.auditoria.rango': 'Rýchle obdobie',
  'gestion.auditoria.hoy': 'Dnes',
  'gestion.auditoria.7d': '7 dní',
  'gestion.auditoria.30d': '30 dní',
  'gestion.roles.duplicar': 'Duplikovať',
  'gestion.roles.copia': '{name} (kópia)',
  'gestion.lotes.titulo': 'Nedávne hromadné akcie',
  'gestion.lotes.ayuda': 'Čo sa použilo na viac osôb naraz a u koho to nešlo.',
  'gestion.lotes.ver': 'Zobraziť',
  'gestion.lotes.error': 'Hromadné akcie sa nepodarilo načítať.',
  'gestion.lotes.vacio': 'Zatiaľ žiadne hromadné akcie.',
  'gestion.lotes.progreso': '{done} z {total}',
  'gestion.lotes.accion.setRole': 'Zmeniť rolu',
  'gestion.lotes.estado.ejecutando': 'Prebieha',
  'gestion.lotes.estado.terminado': 'Dokončené',
  'gestion.lotes.estado.cancelado': 'Zrušené',
  'gestion.lotes.estado.interrumpido': 'Prerušené',
  'gestion.lotes.detalle': 'Podrobnosti',
  'gestion.lotes.todosBien': 'Použité na všetkých.',
  'gestion.lote.fallos': 'Nepoužité u',
  'gestion.lote.cerrar': 'Zavrieť',
  'gestion.lote.codigo.not_found': 'nie je v tejto organizácii',
  'gestion.lote.codigo.self': 'ste to vy',
  'gestion.lote.codigo.forbidden': 'vlastnícky účet sa dá meniť iba s vlastníckymi právami',
  'gestion.lote.codigo.deleted': 'účet je uzavretý',
  'gestion.lote.codigo.last_owner': 'posledný vlastník organizácie',
  'gestion.lote.codigo.last_admin': 'posledný správca organizácie',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms to nepotvrdil; nič sa nezmenilo, skúste to znova, keď bude Rooms späť',
  'gestion.lote.codigo.platform_blocked':
    'Účet je zablokovaný zo strany Sytue; odblokovať ho môže iba Sytue',
  'gestion.lote.codigo.error': 'neočakávaná chyba; skúste to znova',
  'gestion.lote.seleccionarVisibles': 'Vybrať všetky viditeľné ({count})',
  'gestion.lote.recortado':
    'Hromadná akcia zahŕňa najviac {max} osôb: vybratých je prvých {max} viditeľných.',
};
