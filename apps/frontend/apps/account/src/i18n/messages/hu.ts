/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hu: AppCatalog<typeof en> = {
  'app.title': 'Saját fiók',
  'app.description': 'Saját fiók — a Sytue-fiókja profilja, biztonsága és hozzáférései.',
  'app.lead': 'A profilja, hogyan lép be és védi a fiókot, és hol van megnyitva.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Biztonsági ellenőrzés',
  'checkup.all_good': 'Minden rendben: a fiókja jól védett.',
  'checkup.dos_pasos':
    'A kétlépéses azonosítás ki van kapcsolva: a jelszó egymagában megnyitja a fiókot.',
  'checkup.recuperacion':
    'Hozzáférési kulcs vagy Sytue-n kívüli helyreállítási e-mail-cím nélkül egy elfelejtett jelszó kizárhatja a fiókjából: a Sytue-postafiók nem nyílik meg bejelentkezés nélkül. Adja hozzá valamelyiket; hozzáférési kulccsal jelszó nélkül léphet be.',
  'checkup.sesiones': 'Más eszközökön nyitott munkamenetek: {count}',
  'checkup.contrasenas_app': '90 napja nem használt alkalmazásjelszavak: {count}',
  'checkup.dispositivos': '90 napja nem látott megbízható eszközök: {count}',
  'checkup.turn_on': 'Bekapcsolás',
  'checkup.add': 'Hozzáadás',
  'checkup.review': 'Áttekintés',

  'profile.title': 'Profil',
  'profile.name': 'Megjelenített név',
  'profile.name.hint': 'Így jelenik meg az egész csomagban.',
  'profile.username': 'Felhasználónév',
  'profile.username.hint':
    'Ezen keresztül találják meg Önt más szervezetek tagjai a Sytue One-ban, hogy írjanak Önnek vagy felhívják.',
  'profile.email': 'E-mail-cím',
  'profile.email.hint': 'Ellenőrizve. A módosítása külön folyamat.',
  'profile.save': 'Módosítások mentése',
  'profile.saving': 'Mentés…',
  'profile.saved': 'Módosítások mentve.',
  'profile.failed': 'A módosításokat nem sikerült menteni. Próbálja újra.',
  'profile.avatarChange': 'Avatar módosítása',
  'profile.avatarAdd': 'Avatar hozzáadása',
  'profile.avatarPresets': 'Előre beállított színek',
  'profile.avatarUpload': 'Fénykép feltöltése…',
  'profile.avatarRemove': 'Avatar eltávolítása',
  'photo.errorFormat': 'Nem támogatott formátum. Használjon JPEG-et, PNG-t, WebP-t vagy GIF-et.',
  'photo.errorProcess': 'A képet nem sikerült feldolgozni.',
  'photo.errorTooLarge': 'A kép optimalizálás után is túl nagy.',
  'photo.errorRead': 'A képet nem sikerült beolvasni.',
  'sessions.title': 'Nyitott munkamenetek',
  'sessions.current': 'Ez az eszköz',
  'sessions.signed_in': 'Bejelentkezve: {time}',
  'sessions.close_one': 'Munkamenet bezárása',
  'sessions.close_named': 'Munkamenet bezárása ezen: {device}',
  'sessions.close_one_confirm':
    '{device} kijelentkezik, és a fiókja használatához újra be kell jelentkeznie.',
  'sessions.close_others': 'Minden munkamenet lezárása',
  'sessions.close_others_note': 'Ezt is beleértve: újra be kell jelentkeznie.',
  'sessions.close_all_confirm':
    'Minden munkamenet bezárul, ez is. Minden eszközön újra be kell jelentkeznie.',
  'sessions.empty': 'Nincs más nyitott munkamenet.',
  'sessions.failed': 'A munkameneteket nem sikerült betölteni.',
  'common.loading': 'Betöltés…',
  'common.retry': 'Próbálja újra',
  'devices.title': 'Eszközök',
  'devices.current': 'Ez az eszköz',
  'devices.trusted': 'Megbízható',
  'devices.trust': 'Megjelölés megbízhatóként',
  'devices.forget': 'Eszköz elfelejtése',
  'devices.forget_named': '{device} elfelejtése',
  'devices.forget_confirm':
    '{device} többé nem lesz felismerve, és elveszíti a megbízható állapotát. Az onnan történő új bejelentkezés új eszköznek számít.',
  'devices.empty': 'Még nincs felismert eszköz.',
  'devices.failed': 'Az eszközöket nem sikerült betölteni.',
  'signature.title': 'Mentett aláírás',
  'signature.help':
    'Az aláírás, amelyet a kézi aláíráskor a CertiPDF-fel megjegyeztetett. Titkosítva tároljuk a fiókjában.',
  'signature.empty':
    'Nincs mentett aláírása. Amikor kézzel ír alá a CertiPDF-ben, jelölje be az «Aláírásom megjegyzése» lehetőséget.',
  'signature.failed': 'A mentett aláírást nem sikerült betölteni.',
  'signature.preview': 'Az Ön mentett aláírása',
  'signature.saved_on': 'Mentve: {date}',
  'signature.delete': 'Mentett aláírás törlése',
  'signature.delete_confirm':
    'A mentett aláírása törlődik. A már aláírt dokumentumok megőrzik; amikor legközelebb kézzel ír alá, újra meg kell rajzolnia.',
  'security.title': 'Biztonság',
  'security.failed': 'Valami hiba történt. Próbálja újra.',
  'security.too_many': 'Túl sok próbálkozás. Várjon néhány percet, és próbálja újra.',
  'security.password.not_valid':
    'Az új jelszó nem felel meg a követelményeknek. Nézze át a listát, és próbálja újra.',
  'security.mfa.not_verified': 'A kód vagy a jelszó nem helyes.',
  'security.mfa.already_on':
    'A hitelesítő alkalmazás már be van kapcsolva. Kapcsolja ki, mielőtt újra beállítja.',
  'security.mfa.code_wrong': 'Ez a kód nem helyes. Ellenőrizze az eszköz óráját, és próbálja újra.',
  'security.mfa.no_setup': 'Nincs folyamatban beállítás. Kezdje elölről.',
  'security.mfa.not_on': 'A hitelesítő alkalmazás nincs bekapcsolva.',
  'security.session_expired': 'A munkamenete lejárt. A folytatáshoz jelentkezzen be újra.',
  'security.passkeys.only_way_in':
    'A fiókjához nincs jelszó, ezért ez a hozzáférési kulcs az egyetlen módja a bejelentkezésnek. Mielőtt eltávolítja, adjon hozzá egy másik hozzáférési kulcsot.',
  'security.mfa.required_by_org':
    'A szervezete megköveteli a kétlépcsős ellenőrzést, ezért mindig maradnia kell egy módnak a teljesítésére: a hitelesítő alkalmazásnak vagy egy hozzáférési kulcsnak.',
  'security.passkeys.last_unlocks':
    'Ha éppen ez a kulcs nyitja meg a titkosított adatait, azok nem nyílnak meg többé azokon az eszközökön, ahol még nincsenek megnyitva.',
  'security.passkeys.remove_last_confirm':
    'Többé nem tud bejelentkezni ezzel: {name}. Ez az utolsó hozzáférési kulcsa, és nem használ hitelesítő alkalmazást, ezért a kétlépcsős ellenőrzés kikapcsol, és ismét a jelszó egyedül is megnyitja a fiókot.',
  'security.mfa.passkeys_off_hint':
    'A kikapcsolásához távolítsa el lent a hozzáférési kulcsait. Ha egy sem marad, ismét a jelszó egyedül is megnyitja a fiókot.',
  'security.mfa.disable_app_title': 'Eltávolítja a hitelesítő alkalmazást?',
  'security.mfa.disable_warning_passkeys':
    'A helyreállítási kódok érvényüket vesztik. A kétlépcsős ellenőrzés a hozzáférési kulcsaival bekapcsolva marad. Azokhoz a műveletekhez, amelyekhez meg kell erősítenie, hogy Ön az, például a fiók törléséhez, olyan kulcsra lesz szüksége, amely PIN-kódot, ujjlenyomatot vagy arcot kér.',
  'security.password.title': 'Jelszó',
  'security.password.warning': 'A módosítás mindenhol kijelentkezteti, itt is.',
  'security.password.current': 'Jelenlegi jelszó',
  'security.password.new': 'Új jelszó',
  'security.password.requirements': 'Az új jelszó követelményei:',
  'security.password.req_length': {
    one: 'Legalább {count} karakter',
    other: 'Legalább {count} karakter',
  },
  'security.password.req_complexity': 'Betűk és legalább egy számjegy',
  'security.password.req_different': 'Eltér a jelenlegi jelszótól',
  'security.password.req_met': 'Teljesül',
  'security.password.req_pending': 'Még nem',
  'security.password.submit': 'Jelszó módosítása',
  'security.password.done': 'Jelszó módosítva. Minden munkamenet bezárult, ez is.',
  'security.password.signin_again': 'Bejelentkezés újra',
  'security.mfa.title': 'Kétlépcsős ellenőrzés',
  'security.mfa.off': 'Nincs beállítva. A jelszó önmagában nyitja a fiókot.',
  'security.mfa.required':
    'Ehhez a művelethez kétlépcsős ellenőrzés szükséges. Állítsa be alább, majd jelentkezzen be újra.',
  'security.mfa.on': 'Bekapcsolva. Bejelentkezéskor kódot kérünk.',
  'security.mfa.on_passkeys':
    'Bekapcsolva a hozzáférési kulcsaival. Hitelesítő alkalmazást is beállíthat.',
  'security.mfa.enable': 'Beállítás',
  'security.mfa.scan': 'Olvassa be ezt a hitelesítő alkalmazással.',
  'security.mfa.qr_alt': 'QR-kód a kétlépcsős ellenőrzés beállításához',
  'security.mfa.manual': 'Vagy írja be kézzel ezt a kulcsot:',
  'security.mfa.code': 'Kód az alkalmazásból',
  'security.mfa.confirm': 'Bekapcsolás',
  'security.mfa.disable': 'Kikapcsolás',
  'security.mfa.disable_hint': 'A kikapcsoláshoz adjon meg egy aktuális kódot vagy a jelszavát.',
  'security.mfa.code_or_password': 'Kód az alkalmazásból',
  'security.mfa.new_codes': 'Új helyreállítási kódok',
  'security.mfa.reautenticar':
    'A kétlépéses ellenőrzés bekapcsolása vagy új helyreállítási kódok készítése csak röviddel a bejelentkezés után lehetséges. Jelentkezzen be újra, és próbálja meg még egyszer.',
  'security.codes.title': 'Helyreállítási kódok',
  'security.codes.once':
    'Egyszer jelennek meg. Mentse el őket biztonságos helyre: mindegyik egyszer működik.',
  'security.codes.saved': 'Elmentettem őket',
  'security.codes.regenerate_confirm':
    'A jelenlegi helyreállítási kódjai azonnal érvényüket vesztik, a kinyomtatottak és mentettek is.',
  'security.codes.replaced':
    'Ezek felváltják a korábbi helyreállítási kódjait: a régiek már nem érvényesek, a kinyomtatottak és mentettek sem.',
  'security.mfa.step.need': 'Mielőtt elkezdené',
  'security.mfa.step.need.heading': 'Amire szüksége lesz',
  'security.mfa.step.need.desc':
    'Egy hitelesítő alkalmazás a telefonján. 30 másodpercenként új, hatjegyű kódot mutat.',
  'security.mfa.step.need.apps_title': 'Bármely hitelesítő alkalmazás megfelel',
  'security.mfa.step.need.apps':
    'Például: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Ha nincs ilyen, telepítsen egyet, mielőtt továbblép.',
  'security.mfa.step.need.next': 'Kezdés',
  'security.mfa.step.scan': 'Beolvasás',
  'security.mfa.step.scan.heading': 'Adja hozzá fiókját az alkalmazáshoz',
  'security.mfa.key_label': 'Beállítókulcs',
  'security.mfa.step.code': 'Kód',
  'security.mfa.step.code.heading': 'Írja be az alkalmazás kódját',
  'security.mfa.step.code.desc':
    'Így bekapcsolás előtt ellenőrizzük, hogy az alkalmazás és a fiók egyezik.',
  'security.mfa.code.hint': 'Hat számjegy. Ha gépelés közben megváltozik, az újat használja.',
  'security.mfa.step.codes.heading': 'Mentse el a helyreállítási kódokat',
  'security.codes.copy': 'Összes másolása',
  'security.codes.copied': 'Kódok kimásolva.',
  'security.codes.copy_failed': 'Nem sikerült másolni. Jelölje ki a kódokat, és másolja kézzel.',
  'security.codes.download': '.txt letöltése',
  'security.codes.file_title': 'Sytue helyreállítási kódok',
  'security.codes.file_account': 'Fiók: {account}',
  'security.codes.file_date': 'Létrehozva: {date}',
  'security.codes.file_note':
    'Minden kód egyszer használható. Tartsa ezt a fájlt biztonságos helyen, a telefonjától távol.',
  'security.mfa.step.done': 'Kész',
  'security.mfa.step.done.heading': 'A kétlépcsős ellenőrzés bekapcsolva',
  'security.mfa.step.done.desc': 'A következő bejelentkezéskor kódot kérünk az alkalmazásból.',
  'security.mfa.passkey_tip.title': 'Adjon hozzá hozzáférési kulcsot is',
  'security.mfa.passkey_tip':
    'Hozzáférési kulccsal ujjlenyomattal, arccal vagy képernyőzárral lép be, kódok beírása nélkül.',
  'security.mfa.passkey_tip.action': 'Hozzáférési kulcs hozzáadása',
  'security.mfa.close': 'Bezárás',
  'security.mfa.disable_title': 'Kikapcsolja a kétlépcsős ellenőrzést?',
  'security.mfa.disable_warning': 'Ezután ismét a jelszó egyedül is megnyitja a fiókot.',
  'common.cancel': 'Mégse',
  'profile.given_name': 'Keresztnév',
  'profile.family_name': 'Vezetéknév',
  'profile.job_title': 'Beosztás',
  'profile.department': 'Részleg',
  'profile.location': 'Helyszín',
  'profile.locale': 'Nyelv',
  'profile.locale.hint': 'A teljes Sytue-ban és az Önnek küldött üzenetekben használjuk.',
  'security.passkeys.title': 'Hozzáférési kulcsok',
  'security.passkeys.remove': 'Eltávolítás',
  'security.passkeys.remove_named': '{name} eltávolítása',
  'security.passkeys.remove_confirm': 'Többé nem tud bejelentkezni ezzel: {name}.',
  'security.passkeys.unnamed': 'Névtelen kulcs',
  'app_passwords.title': 'Alkalmazásjelszavak',
  'app_passwords.hint':
    'Jelszót kérő levelezőprogramokhoz. Mindegyik önállóan működik, és a többi érintése nélkül visszavonható.',
  'app_passwords.label': 'Mire való',
  'app_passwords.label.hint': 'Például: laptop levelezés, telefon.',
  'app_passwords.create': 'Jelszó létrehozása',
  'app_passwords.revoke': 'Visszavonás',
  'app_passwords.revoke_named': '{label} visszavonása',
  'app_passwords.revoke_confirm':
    'A(z) {label} jelszót használó alkalmazások többé nem tudnak bejelentkezni. Ez nem vonható vissza.',
  'app_passwords.empty': 'Még nincs alkalmazásjelszó.',
  'app_passwords.failed': 'Az alkalmazásjelszavakat nem sikerült betölteni.',
  'app_passwords.unnamed': 'Névtelen',
  'app_passwords.once':
    'Egyszer jelenik meg. Másolja most az alkalmazásba: többé nem lesz látható.',
  'app_passwords.saved': 'Kimásoltam',
  'app_passwords.never_used': 'Soha nem használt',
  'app_passwords.last_used': 'Utoljára használva: {date}',
  'app_passwords.reautenticar':
    'Alkalmazásjelszót csak a bejelentkezést követő öt percen belül lehet létrehozni. Jelentkezzen be újra, és próbálja meg még egyszer.',
  'profile.apple': 'Mail és Naptár beállítása Apple-eszközökön',
  'profile.apple.hint': 'Letölt egy konfigurációs profilt iPhone-ra, iPadre és Macre.',
  'security.passkeys.hint':
    'Jelentkezzen be ujjlenyomattal, arccal vagy biztonsági kulccsal, jelszó beírása nélkül.',
  'security.passkeys.add': 'Hozzáférési kulcs hozzáadása',
  'security.passkeys.adding': 'Várakozás az eszközére…',
  'security.passkeys.name': 'Adjon neki nevet',
  'security.passkeys.name.hint': 'Például: ez a laptop, USB-kulcs.',
  'security.passkeys.duplicada': 'Ez a kulcs már regisztrálva van ehhez a fiókhoz.',
  'security.passkeys.no_soportado': 'Ez a böngésző nem támogatja a hozzáférési kulcsokat.',
  'security.passkeys.error': 'A hozzáférési kulcsot nem sikerült hozzáadni. Próbálja újra.',
  'security.passkeys.reautenticar':
    'Hozzáférési kulcsot csak a bejelentkezést követő öt percen belül lehet hozzáadni vagy eltávolítani. Jelentkezzen be újra, és próbálja meg még egyszer.',
  'security.passkeys.sin_prf':
    'A hozzáférési kulcs hozzáadva. Be lehet vele jelentkezni, de a titkosított adatait nem tudja megnyitni: ez a hitelesítő vagy ez a böngésző nem támogatja. Adjon hozzá egy másikat; ennek az eszköznek a kulcsa általában megfelel.',
  'security.passkeys.codes':
    'Az első hozzáférési kulcsához helyreállítási kódok tartoznak. Ha elveszíti a hozzáférési kulcsait, írja be valamelyiküket, amikor a Sytue ID arra kéri, hogy igazolja a személyazonosságát. A titkosított adatait nem oldják fel.',
  'security.passkeys.codes.continue': 'Tovább',
  'plan.title': 'Csomag és tárhely',
  'plan.loading': 'A csomag betöltése…',
  'plan.free': 'Ingyenes csomag',
  'plan.pro': 'Pro csomag · 200 GB',
  'plan.enterprise': 'Enterprise csomag · 1 TB · Prémium támogatás',
  'plan.storage': 'Felhasznált tárhely',
  'plan.externalNote': 'A csatlakoztatott tárhely növeli a Sytue-tárhelye kapacitását.',
  'plan.externalCapacity': 'A csatlakoztatott tárhely {capacity} többletkapacitást biztosít.',
  'plan.externalUnknown': 'A szolgáltató nem adja meg a tárhely kapacitását.',
  'plan.baseUsage': 'Sytue: {used} / {total}',
  'plan.paidUntil': 'Kifizetve eddig',
  'plan.upgrade': 'Több tárhely',
  'plan.upgrade.hint':
    '200 GB 5 €/Felhasználó/Hó áron (Pro) vagy 1 TB Prémium támogatással 25 €/Felhasználó/Hó áron (Enterprise) levelezéshez, fájlokhoz, fotókhoz és dokumentumokhoz. Bármikor lemondható.',
  'plan.upgrade.soon': 'A fizetős csomagok hamarosan érkeznek; még nem vásárolhatók meg.',
  'plan.unavailable': 'A fizetés ezen a telepítésen még nem érhető el.',
  'plan.error': 'Nem sikerült betölteni a csomagját. Próbálja újra kicsit később.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Bejelentkezés és helyreállítás',
  'recovery.hint':
    'Bejelentkezhet a @felhasználónevével, a Sytue-címével, a mobilszámával vagy a helyreállítási e-mail-címével, mindig ugyanazzal a jelszóval. A helyreállítási e-mail-címre érkezik a jelszó visszaállítására szolgáló hivatkozás is.',
  'recovery.phone': 'Mobilszám',
  'recovery.phone.hint': 'SMS-ben ellenőrizve a fiók létrehozásakor.',
  'recovery.email': 'Helyreállítási e-mail-cím',
  'recovery.new': 'Új helyreállítási e-mail-cím',
  'recovery.send': 'Megerősítő hivatkozás küldése',
  'recovery.sent':
    'A hivatkozást elküldtük. Nyissa meg abból a postafiókból a cím megerősítéséhez.',
  'recovery.remove': 'Eltávolítás',
  'recovery.removed': 'A helyreállítási e-mail-cím eltávolítva.',
  'recovery.invalid': 'Ez a cím nem használható: érvényes, Sytue-n kívüli címnek kell lennie.',
  'recovery.wrong_password': 'A jelszó nem helyes.',
  'recovery.failed': 'Nem sikerült menteni. Próbálja újra egy kicsit később.',
  'recovery.password.hint': 'A kártya bármely módosításához szükség van a jelenlegi jelszavára.',
  'recovery.username.new': 'Új felhasználónév',
  'recovery.username.hint':
    'Az elhagyott név 30 napig fenn van tartva az Ön számára, és 30 naponta egyszer változtathatja meg.',
  'recovery.username.change': 'Felhasználónév módosítása',
  'recovery.username.changed': 'A felhasználónév módosult.',
  'recovery.username.invalid':
    'Ez a felhasználónév érvénytelen: használjon 3–64 betűt, számot, pontot vagy kötőjelet.',
  'recovery.username.taken': 'Ez a felhasználónév nem elérhető.',
  'recovery.username.recent': 'Kevesebb mint 30 napja módosította a felhasználónevét.',
  'recovery.username.is_address':
    'A felhasználóneve a Sytue-címe, és a postafiókját nem sikerült áthelyezni, így semmi sem változott.',
  'recovery.username.address_hint':
    'A felhasználóneve a Sytue-címe: ha megváltoztatja, a címe is megváltozik. A régi címre küldött levelek továbbra is megérkeznek Önhöz, és senki más nem veheti át. 30 naponta egyszer módosítható.',
  'recovery.username.address_changed':
    'A címe mostantól {address}. A régi címre küldött levelek továbbra is megérkeznek Önhöz.',
  'recovery.phone.none':
    'Még nincs mobilszáma: adjon meg egyet, hogy azzal is be tudjon jelentkezni.',
  'recovery.phone.new': 'Új mobilszám',
  'recovery.phone.format': 'Országhívószámmal, például +36 30 000 0000.',
  'recovery.phone.send': 'Kód küldése',
  'recovery.phone.sent': 'SMS-ben kódot küldtünk ide: {phone}.',
  'recovery.phone.code': 'Kód',
  'recovery.phone.confirm': 'Megerősítés',
  'recovery.phone.changed': 'A mobilszám mentve.',
  'recovery.phone.invalid': 'Ez a szám érvénytelen: írja be országhívószámmal.',
  'recovery.phone.same': 'Ez már az Ön mobilszáma.',
  'recovery.phone.wait': 'Várjon egy percet, mielőtt új kódot kér.',
  'recovery.phone.limit': 'Túl sok kódot kért. Próbálja újra később.',
  'recovery.phone.code_wrong': 'A kód nem megfelelő.',
  'recovery.phone.code_expired': 'A kód lejárt. Kérjen újat.',
  'recovery.phone.has_account': 'Ez a mobilszám már egy másik fiókhoz tartozik.',
  'recovery.phone.unavailable': 'Most nem lehet SMS-t küldeni. Próbálja újra később.',
  'delete.title': 'Fiókom törlése',
  'delete.hint':
    'Törlődnek a bejelentkezési adatai és minden, ami csak az Öné; ami a szervezetéé, az ott marad. A fiók 30 napig visszaállítható.',
  'delete.link': 'Nézze meg, mi törlődik, és folytassa',
  'common.copy': 'Másolás',
  'common.save': 'Mentés',
  'common.copied': 'Kimásolva.',
  'common.copy_failed': 'Nem sikerült kimásolni. Jelölje ki, és másolja kézzel.',
  'security.passkeys.added_on': 'Hozzáadva: {date}',
  'security.passkeys.last_used': 'Utoljára használva: {time}',
  'security.passkeys.never_used': 'Még nem használták',
  'security.passkeys.rename': 'Átnevezés',
  'security.passkeys.rename_named': '{name} átnevezése',
  'security.passkeys.rename_label': 'Új név',
  'security.passkeys.rename_failed': 'Nem sikerült módosítani a nevet. Próbálja újra.',
  'security.codes.print': 'Nyomtatás',
  'security.password.suggest': 'Erős jelszó javaslata',
  'security.password.suggested':
    'Mentse el a jelszókezelőbe, mielőtt módosítja: szüksége lesz rá a bejelentkezéshez.',
  'activity.title': 'Legutóbbi tevékenység',
  'activity.hint':
    'A fiókja bejelentkezései és biztonsági módosításai az elmúlt {days} napban, a legújabb elöl.',
  'activity.empty': 'Semmi az elmúlt {days} napban.',
  'activity.failed': 'Nem sikerült betölteni a legutóbbi tevékenységet.',
  'activity.more': 'Az összes megjelenítése',
  'activity.not_you':
    'Valamit nem ismer fel? Módosítsa a jelszavát, és zárja be a nyitott munkameneteket.',
  'activity.change_password': 'Jelszó módosítása',
  'activity.see_sessions': 'Nyitott munkamenetek',
  'activity.kind.signin': 'Bejelentkezés',
  'activity.kind.signin_locked': 'Bejelentkezés letiltva sikertelen kísérletek után',
  'activity.kind.password_changed': 'Jelszó módosítva',
  'activity.kind.mfa_enabled': 'Kétlépcsős ellenőrzés bekapcsolva',
  'activity.kind.mfa_disabled': 'Kétlépcsős ellenőrzés kikapcsolva',
  'activity.kind.recovery_codes': 'Új helyreállítási kódok',
  'activity.kind.passkey_added': 'Azonosítókulcs hozzáadva',
  'activity.kind.passkey_removed': 'Azonosítókulcs eltávolítva',
  'activity.kind.passkey_renamed': 'Azonosítókulcs átnevezve',
  'activity.kind.app_password_created': 'Alkalmazásjelszó létrehozva',
  'activity.kind.app_password_revoked': 'Alkalmazásjelszó visszavonva',
  'activity.kind.sessions_closed': 'Munkamenetek bezárva',
  'activity.kind.device_trusted': 'Eszköz megbízhatóként megjelölve',
  'activity.kind.device_removed': 'Eszköz elfelejtve',
  'activity.kind.recovery_changed': 'Helyreállítási beállítások módosítva',
  'activity.kind.username_changed': 'Felhasználónév módosítva',
  'activity.kind.other': 'Fiókmódosítás',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Rendben: {ok} / {total}',
  'checkup.unknown': 'Nem sikerült ellenőrizni: {what}',
  'checkup.ok.recuperacion': 'Ha elfelejti a jelszavát, vissza tud lépni',
  'checkup.ok.sesiones': 'Nincs munkamenet más eszközökön',
  'checkup.ok.contrasenas_app': 'Nincs 90 napja nem használt alkalmazásjelszó',
  'checkup.ok.dispositivos': 'Nincs 90 napja nem látott megbízható eszköz',

  // --- Buscador del índice ---
  'search.label': 'Beállítás keresése',
  'search.empty': 'Nincs találat a beállítások között.',
  'search.results': 'Talált beállítások: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Megjelenítés: {field}',
  'password.caps': 'A Caps Lock be van kapcsolva.',
  'password.unset':
    'Ennek a fióknak nincs jelszava: hozzáférési kulccsal vagy a szervezetén keresztül jelentkezik be.',
  'password.unknown':
    'Nem tudjuk, hogy a jelszó megváltozott-e. Mielőtt újra megpróbálja, próbáljon bejelentkezni az újjal.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Nem mentett módosítások',
  'profile.discard': 'Módosítások elvetése',
  'profile.email.hint_plain': 'A módosítása külön folyamat.',
  'verify.pending':
    'Ez a cím még nincs ellenőrizve: nyissa meg az Önnek küldött e-mailben lévő hivatkozást.',
  'verify.send': 'Hivatkozás újraküldése',
  'verify.sent':
    'A hivatkozást elküldtük. Nyissa meg abból a postafiókból, majd töltse újra ezt az oldalt.',
  'verify.failed': 'A hivatkozást nem sikerült elküldeni. Próbálja meg később.',
  'verify.unknown':
    'Nem tudjuk, hogy a hivatkozás elment-e. Nézze meg a postafiókját, mielőtt újat kér.',

  // --- Tarjeta de contacto ---
  'card.title': 'Az Ön névjegye',
  'card.hint': 'Fájl a nevével, a beosztásával és az e-mail-címével, amelyet bárkinek átadhat.',
  'card.phone': 'A mobilszámom is szerepeljen: {phone}',
  'card.download': '.vcf letöltése',

  // --- Encuadrar la foto ---
  'crop.title': 'Fotó kivágása',
  'crop.hint':
    'Húzza a fotót, vagy használja a csúszkákat, amelyek a nyílbillentyűkkel is mozgathatók.',
  'crop.zoom': 'Nagyítás',
  'crop.x': 'Vízszintes helyzet',
  'crop.y': 'Függőleges helyzet',
  'crop.use': 'Fotó használata',

  // --- Organizaciones ---
  'orgs.title': 'Az Ön szervezetei',
  'orgs.hint': 'A csatlakozást és a kilépést a szervezet adminisztrációja intézi.',
  'orgs.in_use': 'Használatban',
  'orgs.not_active': 'Nem aktív',
  'orgs.personal': 'Személyes fiók',
  'orgs.switch': 'Váltás',
  'orgs.switch_named': 'Váltás erre: {org}',
  'orgs.switch_failed': 'Nem sikerült szervezetet váltani. Próbálja újra.',
  'orgs.failed': 'A szervezeteit nem sikerült betölteni.',
  'orgs.empty': 'Ez a fiók nem tartozik egyetlen szervezethez sem.',
  'orgs.role.owner': 'Tulajdonos',
  'orgs.role.admin': 'Adminisztrátor',
  'orgs.role.member': 'Tag',
  'orgs.role.billing': 'Számlázás',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Tárhely',
  'storage.org_hint': 'Ez a tárhely az egész szervezeté, és a szervezet adminisztrációja kezeli.',
  'storage.failed': 'A felhasznált tárhelyet nem sikerült betölteni.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Részletek',
  'sessions.close_rest': 'A többi munkamenet lezárása',
  'sessions.close_rest_confirm':
    'Nyitott munkamenetek: {total}. Mind lezárul, kivéve azt, amelyet most használ.',
  'sessions.close_rest_done': 'Kész: a többi munkamenet lezárult.',
  'sessions.close_rest_failed': 'Nem zárultak le. Más, még nyitott munkamenetek: {count}',
  'sessions.maybe_this': 'Ez a böngésző lehet',
  'sessions.how': 'Bejelentkezés módja',
  'sessions.amr.org': 'Az Ön szervezete',
  'sessions.expires': 'Lejár',
  'sessions.browser': 'Böngésző',
  'devices.first_seen': 'Először látva',
  'devices.last_seen': 'Utoljára látva',
  'devices.forget_old': 'A 90 napja nem látottak elfelejtése',
  'devices.forget_old_confirm':
    'Elfelejtendő eszközök: {count}. Többé nem lesznek megbízhatók, és újra kétlépcsős ellenőrzést kérnek.',
  'devices.forget_old_kept': 'Megmaradnak, mert erre a böngészőre hasonlítanak: {device}',
  'cleanup.working': 'Folyamatban: {done} / {total}',
  'cleanup.done': 'Eltávolítva: {done}',
  'cleanup.partial': 'Eltávolítva: {done}. Hátravan: {left}.',
  'cleanup.wait': 'Túl sok kérés egymás után: {seconds} mp múlva folytathatja.',
  'cleanup.unknown': 'Nem érkezett válasz, ezért nem tudjuk, hogy megtörtént-e.',
  'cleanup.check': 'Ellenőrzés újra',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'A 90 napja nem használtak visszavonása',
  'app_passwords.revoke_old_confirm':
    'Visszavonandó jelszavak: {count}. Az ezeket használó alkalmazások nem tudnak többé csatlakozni.',
  'connect.title': 'Kapcsolódási adatok',
  'connect.hint':
    'Amit az alkalmazás e jelszó mellett kér. Mindkét levelezőszerver SSL/TLS-t használ.',
  'connect.failed': 'A kapcsolódási adatokat nem sikerült betölteni.',
  'connect.user': 'Az Ön címe (felhasználónév)',
  'connect.imap_host': 'Bejövő szerver (IMAP)',
  'connect.imap_port': 'Bejövő port',
  'connect.smtp_host': 'Kimenő szerver (SMTP)',
  'connect.smtp_port': 'Kimenő port',
  'connect.caldav': 'Naptár (CalDAV)',
  'connect.carddav': 'Névjegyek (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Megmaradt helyreállítási kódok: {count}',
  'security.codes.low': 'Kérjen újakat, mielőtt elfogynak.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Szűrés típus szerint',
  'activity.filter.all': 'Minden',
  'activity.new_ip': 'Ebben a listában korábban nem látott IP-cím',
  'activity.export_hint': 'Sorok: {count}, a dátummal, az eseménnyel és az IP-címmel.',
  'activity.csv.date': 'Dátum',
  'activity.csv.event': 'Esemény',
  'activity.export': '.csv letöltése',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Nem én voltam',
  'notme.sessions':
    'Kezdje itt: kijelentkezteti azt, aki bejutott, és csak az Ön munkamenete marad nyitva.',
  'notme.devices':
    'Jelölje be azokat, amelyeket nem ismer fel: a megbízható eszköz kihagyja a kétlépcsős ellenőrzést.',
  'notme.apps':
    'Jelölje be azokat, amelyeket nem ismer fel: kétlépcsős ellenőrzés nélkül megnyitják a leveleit, és a jelszó módosítása nem vonja vissza őket.',
  'notme.second':
    'Ellenőrizze, hogy a kétlépcsős ellenőrzés be van-e kapcsolva, és hogy minden itt látható elem az Öné-e.',
  'notme.elsewhere':
    'Az eltávolítás és a módosítás a megfelelő szakaszban történik. Amikor visszatér, ennél a lépésnél folytatja.',
  'notme.password': 'Hagyja a végére: a módosítása minden munkamenetet lezár, ezt is.',
  'notme.remove': 'Bejelöltek eltávolítása',
};
