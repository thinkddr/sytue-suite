/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const cs: AppCatalog<typeof en> = {
  'app.title': 'Můj účet',
  'app.description': 'Můj účet — profil, zabezpečení a přístupy k vašemu účtu Sytue.',
  'app.lead': 'Váš profil, jak se přihlašujete a chráníte účet a kde je otevřený.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Kontrola zabezpečení',
  'checkup.all_good': 'Vše v pořádku: váš účet je dobře chráněn.',
  'checkup.dos_pasos': 'Dvoufázové ověření je vypnuté: k účtu stačí samotné heslo.',
  'checkup.recuperacion':
    'Bez přístupového klíče nebo e-mailu pro obnovení mimo Sytue vás zapomenuté heslo může nechat venku: schránka v Sytue se bez přihlášení neotevře. Přidejte jedno nebo druhé; s přístupovým klíčem se přihlásíte bez hesla.',
  'checkup.sesiones': 'Relace otevřené na jiných zařízeních: {count}',
  'checkup.contrasenas_app': 'Hesla aplikací nepoužitá 90 dní: {count}',
  'checkup.dispositivos': 'Důvěryhodná zařízení neviděná 90 dní: {count}',
  'checkup.turn_on': 'Zapnout',
  'checkup.add': 'Přidat',
  'checkup.review': 'Zkontrolovat',

  'profile.title': 'Profil',
  'profile.name': 'Zobrazované jméno',
  'profile.name.hint': 'Takto se zobrazujete v celé sadě.',
  'profile.username': 'Uživatelské jméno',
  'profile.username.hint':
    'Lidé z jiných organizací v Sytue One vás podle něj najdou, napíšou vám nebo vám zavolají.',
  'profile.email': 'E-mailová adresa',
  'profile.email.hint': 'Ověřeno. Změna je samostatný proces.',
  'profile.save': 'Uložit změny',
  'profile.saving': 'Ukládání…',
  'profile.saved': 'Změny uloženy.',
  'profile.failed': 'Změny se nepodařilo uložit. Zkuste to znovu.',
  'profile.avatarChange': 'Změnit avatar',
  'profile.avatarAdd': 'Přidat avatar',
  'profile.avatarPresets': 'Přednastavené barvy',
  'profile.avatarUpload': 'Nahrát fotku…',
  'profile.avatarRemove': 'Odebrat avatar',
  'photo.errorFormat': 'Nepodporovaný formát. Použijte JPEG, PNG, WebP nebo GIF.',
  'photo.errorProcess': 'Obrázek se nepodařilo zpracovat.',
  'photo.errorTooLarge': 'Obrázek je i po optimalizaci příliš velký.',
  'photo.errorRead': 'Obrázek se nepodařilo přečíst.',
  'sessions.title': 'Otevřené relace',
  'sessions.current': 'Toto zařízení',
  'sessions.signed_in': 'Přihlášeno {time}',
  'sessions.close_one': 'Ukončit tuto relaci',
  'sessions.close_named': 'Ukončit relaci na zařízení {device}',
  'sessions.close_one_confirm':
    '{device} bude odhlášeno a pro použití vašeho účtu se bude muset znovu přihlásit.',
  'sessions.close_others': 'Ukončit všechny relace',
  'sessions.close_others_note': 'Včetně této: budete se muset znovu přihlásit.',
  'sessions.close_all_confirm':
    'Ukončí se všechny relace včetně této. Na každém zařízení se budete muset znovu přihlásit.',
  'sessions.empty': 'Žádné další relace nejsou otevřené.',
  'sessions.failed': 'Relace se nepodařilo načíst.',
  'common.loading': 'Načítání…',
  'common.retry': 'Zkusit znovu',
  'devices.title': 'Zařízení',
  'devices.current': 'Toto zařízení',
  'devices.trusted': 'Důvěryhodné',
  'devices.trust': 'Označit jako důvěryhodné',
  'devices.forget': 'Zapomenout toto zařízení',
  'devices.forget_named': 'Zapomenout {device}',
  'devices.forget_confirm':
    '{device} už nebude rozpoznáno a přestane být důvěryhodné. Další přihlášení z něj se bude počítat jako nové zařízení.',
  'devices.empty': 'Zatím nebyla rozpoznána žádná zařízení.',
  'devices.failed': 'Zařízení se nepodařilo načíst.',
  'signature.title': 'Uložený podpis',
  'signature.help':
    'Podpis, který jste si při ručním podepisování nechali v CertiPDF zapamatovat. Je uložen šifrovaně ve vašem účtu.',
  'signature.empty':
    'Nemáte uložený žádný podpis. Při ručním podepisování v CertiPDF zaškrtněte «Zapamatovat si můj podpis».',
  'signature.failed': 'Uložený podpis se nepodařilo načíst.',
  'signature.preview': 'Váš uložený podpis',
  'signature.saved_on': 'Uloženo {date}',
  'signature.delete': 'Smazat uložený podpis',
  'signature.delete_confirm':
    'Váš uložený podpis bude smazán. Již podepsané dokumenty ho zachovají; při příštím ručním podpisu ho budete muset nakreslit znovu.',
  'security.title': 'Zabezpečení',
  'security.failed': 'Něco se pokazilo. Zkuste to znovu.',
  'security.too_many': 'Příliš mnoho pokusů. Počkejte několik minut a zkuste to znovu.',
  'security.password.not_valid':
    'Nové heslo nesplňuje požadavky. Zkontrolujte seznam a zkuste to znovu.',
  'security.mfa.not_verified': 'Kód nebo heslo nejsou správné.',
  'security.mfa.already_on':
    'Ověřovací aplikace je už zapnutá. Než ji nastavíte znovu, vypněte ji.',
  'security.mfa.code_wrong':
    'Tento kód není správný. Zkontrolujte čas na zařízení a zkuste to znovu.',
  'security.mfa.no_setup': 'Neprobíhá žádné nastavení. Začněte znovu.',
  'security.mfa.not_on': 'Ověřovací aplikace není zapnutá.',
  'security.session_expired': 'Vaše relace skončila. Chcete-li pokračovat, přihlaste se znovu.',
  'security.passkeys.only_way_in':
    'Váš účet nemá heslo, takže tento přístupový klíč je vaším jediným způsobem přihlášení. Než ho odeberete, přidejte další přístupový klíč.',
  'security.mfa.required_by_org':
    'Vaše organizace vyžaduje dvoufázové ověření, takže vám vždy musí zůstat způsob, jak ho provést: ověřovací aplikace nebo přístupový klíč.',
  'security.passkeys.last_unlocks':
    'Pokud vaše šifrovaná data otevírá právě tento klíč, přestanou se otevírat na zařízeních, kde už otevřená nejsou.',
  'security.passkeys.remove_last_confirm':
    'Pomocí {name} se už nebudete moci přihlásit. Je to váš poslední přístupový klíč a nepoužíváte ověřovací aplikaci, takže se dvoufázové ověření vypne a k otevření účtu bude opět stačit samotné heslo.',
  'security.mfa.passkeys_off_hint':
    'Chcete-li ho vypnout, odeberte níže své přístupové klíče. Bez nich bude k otevření účtu opět stačit samotné heslo.',
  'security.mfa.disable_app_title': 'Odebrat ověřovací aplikaci?',
  'security.mfa.disable_warning_passkeys':
    'Kódy pro obnovení přestanou platit. Dvoufázové ověření zůstane zapnuté s vašimi přístupovými klíči. Pro akce, které vyžadují potvrdit, že jste to vy, například smazání účtu, budete potřebovat klíč, který žádá PIN, otisk prstu nebo obličej.',
  'security.password.title': 'Heslo',
  'security.password.warning': 'Změna vás odhlásí všude, včetně tohoto místa.',
  'security.password.current': 'Aktuální heslo',
  'security.password.new': 'Nové heslo',
  'security.password.requirements': 'Požadavky na nové heslo:',
  'security.password.req_length': {
    one: 'Alespoň {count} znak',
    few: 'Alespoň {count} znaky',
    many: 'Alespoň {count} znaku',
    other: 'Alespoň {count} znaků',
  },
  'security.password.req_complexity': 'Písmena a alespoň jedna číslice',
  'security.password.req_different': 'Jiné než aktuální heslo',
  'security.password.req_met': 'Splněno',
  'security.password.req_pending': 'Zatím ne',
  'security.password.submit': 'Změnit heslo',
  'security.password.done': 'Heslo změněno. Všechny relace byly ukončeny, včetně této.',
  'security.password.signin_again': 'Přihlásit se znovu',
  'security.mfa.title': 'Dvoufázové ověření',
  'security.mfa.off': 'Nenastaveno. Účet otevře samotné heslo.',
  'security.mfa.required':
    'Tato akce vyžaduje dvoufázové ověření. Nastavte ho níže a poté se znovu přihlaste.',
  'security.mfa.on': 'Zapnuto. Při přihlášení jste požádáni o kód.',
  'security.mfa.on_passkeys':
    'Zapnuto pomocí vašich přístupových klíčů. Můžete si nastavit i ověřovací aplikaci.',
  'security.mfa.enable': 'Nastavit',
  'security.mfa.scan': 'Naskenujte to ověřovací aplikací.',
  'security.mfa.qr_alt': 'QR kód pro nastavení dvoufázového ověření',
  'security.mfa.manual': 'Nebo zadejte tento klíč ručně:',
  'security.mfa.code': 'Kód z aplikace',
  'security.mfa.confirm': 'Zapnout',
  'security.mfa.disable': 'Vypnout',
  'security.mfa.disable_hint': 'Pro vypnutí zadejte aktuální kód nebo své heslo.',
  'security.mfa.code_or_password': 'Kód z aplikace',
  'security.mfa.new_codes': 'Nové kódy pro obnovení',
  'security.mfa.reautenticar':
    'Zapnout dvoufázové ověření nebo vytvořit nové záchranné kódy lze jen krátce po přihlášení. Přihlaste se znovu a zkuste to ještě jednou.',
  'security.codes.title': 'Kódy pro obnovení',
  'security.codes.once':
    'Zobrazí se jen jednou. Uložte je na bezpečné místo: každý funguje jen jedenkrát.',
  'security.codes.saved': 'Uložil jsem je',
  'security.codes.regenerate_confirm':
    'Vaše současné kódy pro obnovení okamžitě přestanou platit, i ty vytištěné nebo uložené.',
  'security.codes.replaced':
    'Nahrazují vaše dosavadní kódy pro obnovení: ty předchozí už neplatí, ani ty vytištěné nebo uložené.',
  'security.mfa.step.need': 'Než začnete',
  'security.mfa.step.need.heading': 'Co potřebujete',
  'security.mfa.step.need.desc':
    'Ověřovací aplikaci v telefonu. Každých 30 sekund ukazuje nový šestimístný kód.',
  'security.mfa.step.need.apps_title': 'Funguje jakákoli ověřovací aplikace',
  'security.mfa.step.need.apps':
    'Například: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Pokud žádnou nemáte, nainstalujte ji před pokračováním.',
  'security.mfa.step.need.next': 'Začít',
  'security.mfa.step.scan': 'Naskenovat',
  'security.mfa.step.scan.heading': 'Přidejte účet do aplikace',
  'security.mfa.key_label': 'Klíč pro nastavení',
  'security.mfa.step.code': 'Kód',
  'security.mfa.step.code.heading': 'Zadejte kód z aplikace',
  'security.mfa.step.code.desc': 'Tím se před zapnutím ověří, že aplikace a účet souhlasí.',
  'security.mfa.code.hint': 'Šest číslic. Pokud se během psaní změní, použijte nový.',
  'security.mfa.step.codes.heading': 'Uložte si kódy pro obnovení',
  'security.codes.copy': 'Kopírovat vše',
  'security.codes.copied': 'Kódy zkopírovány.',
  'security.codes.copy_failed': 'Kopírování se nezdařilo. Označte kódy a zkopírujte je ručně.',
  'security.codes.download': 'Stáhnout .txt',
  'security.codes.file_title': 'Kódy pro obnovení Sytue',
  'security.codes.file_account': 'Účet: {account}',
  'security.codes.file_date': 'Vytvořeno: {date}',
  'security.codes.file_note':
    'Každý kód platí jen jednou. Uložte tento soubor na bezpečné místo, mimo telefon.',
  'security.mfa.step.done': 'Hotovo',
  'security.mfa.step.done.heading': 'Dvoufázové ověření je zapnuté',
  'security.mfa.step.done.desc': 'Při příštím přihlášení budete požádáni o kód z aplikace.',
  'security.mfa.passkey_tip.title': 'Přidejte i přístupový klíč',
  'security.mfa.passkey_tip':
    'S přístupovým klíčem se přihlásíte otiskem prstu, obličejem nebo zámkem obrazovky, bez psaní kódů.',
  'security.mfa.passkey_tip.action': 'Přidat přístupový klíč',
  'security.mfa.close': 'Zavřít',
  'security.mfa.disable_title': 'Vypnout dvoufázové ověření?',
  'security.mfa.disable_warning': 'K otevření účtu bude opět stačit samotné heslo.',
  'common.cancel': 'Zrušit',
  'profile.given_name': 'Jméno',
  'profile.family_name': 'Příjmení',
  'profile.job_title': 'Pracovní pozice',
  'profile.department': 'Oddělení',
  'profile.location': 'Místo',
  'profile.locale': 'Jazyk',
  'profile.locale.hint': 'Používá se v celém Sytue a ve zprávách, které vám posíláme.',
  'security.passkeys.title': 'Přístupové klíče',
  'security.passkeys.remove': 'Odebrat',
  'security.passkeys.remove_named': 'Odebrat {name}',
  'security.passkeys.remove_confirm': 'Pomocí {name} se už nebudete moci přihlásit.',
  'security.passkeys.unnamed': 'Klíč bez názvu',
  'app_passwords.title': 'Hesla aplikací',
  'app_passwords.hint':
    'Pro poštovní aplikace, které vyžadují heslo. Každé funguje samostatně a lze ho zneplatnit bez zásahu do ostatních.',
  'app_passwords.label': 'K čemu slouží',
  'app_passwords.label.hint': 'Například: pošta v notebooku, telefon.',
  'app_passwords.create': 'Vytvořit heslo',
  'app_passwords.revoke': 'Zneplatnit',
  'app_passwords.revoke_named': 'Zneplatnit {label}',
  'app_passwords.revoke_confirm':
    'Aplikace, které používají {label}, se už nebudou moci přihlásit. Tuto akci nelze vrátit.',
  'app_passwords.empty': 'Zatím žádná hesla aplikací.',
  'app_passwords.failed': 'Hesla aplikací se nepodařilo načíst.',
  'app_passwords.unnamed': 'Bez názvu',
  'app_passwords.once':
    'Zobrazí se jen jednou. Zkopírujte ho hned do aplikace: už ho nebude možné zobrazit.',
  'app_passwords.saved': 'Zkopíroval jsem ho',
  'app_passwords.never_used': 'Nikdy nepoužito',
  'app_passwords.last_used': 'Naposledy použito {date}',
  'app_passwords.reautenticar':
    'Vytvořit heslo aplikace lze jen do pěti minut od přihlášení. Přihlaste se znovu a zkuste to ještě jednou.',
  'profile.apple': 'Nastavit Mail a Kalendář na zařízeních Apple',
  'profile.apple.hint': 'Stáhne konfigurační profil pro iPhone, iPad a Mac.',
  'security.passkeys.hint':
    'Přihlašujte se otiskem prstu, obličejem nebo bezpečnostním klíčem, bez psaní hesla.',
  'security.passkeys.add': 'Přidat přístupový klíč',
  'security.passkeys.adding': 'Čeká se na vaše zařízení…',
  'security.passkeys.name': 'Pojmenujte ho',
  'security.passkeys.name.hint': 'Například: tento notebook, USB klíč.',
  'security.passkeys.duplicada': 'Tento klíč je na tomto účtu už zaregistrován.',
  'security.passkeys.no_soportado': 'Tento prohlížeč přístupové klíče nepodporuje.',
  'security.passkeys.error': 'Přístupový klíč se nepodařilo přidat. Zkuste to znovu.',
  'security.passkeys.reautenticar':
    'Přidat nebo odebrat přístupový klíč lze jen do pěti minut od přihlášení. Přihlaste se znovu a zkuste to ještě jednou.',
  'security.passkeys.sin_prf':
    'Přístupový klíč byl přidán. Slouží k přihlášení, ale nemůže otevřít vaše šifrovaná data: tento ověřovač nebo tento prohlížeč to nepodporuje. Přidejte další; klíč tohoto zařízení obvykle stačí.',
  'security.passkeys.codes':
    'S prvním přístupovým klíčem dostáváte kódy pro obnovení. Pokud přijdete o své přístupové klíče, zadejte jeden z nich, až vás Sytue ID požádá o potvrzení totožnosti. Vaše šifrovaná data neodemykají.',
  'security.passkeys.codes.continue': 'Pokračovat',
  'plan.title': 'Tarif a úložiště',
  'plan.loading': 'Načítání vašeho tarifu…',
  'plan.free': 'Bezplatný tarif',
  'plan.pro': 'Tarif Pro · 200 GB',
  'plan.enterprise': 'Tarif Enterprise · 1 TB · Prémiová podpora',
  'plan.storage': 'Využité úložiště',
  'plan.externalNote': 'Připojené úložiště rozšiřuje vaši kapacitu v Sytue.',
  'plan.externalCapacity': 'Připojené úložiště přidává {capacity}.',
  'plan.externalUnknown': 'Poskytovatel neuvádí kapacitu úložiště.',
  'plan.baseUsage': 'Sytue: {used} z {total}',
  'plan.paidUntil': 'Zaplaceno do',
  'plan.upgrade': 'Získat více místa',
  'plan.upgrade.hint':
    '200 GB za 5 €/Uživatel/Měsíc (Pro) nebo 1 TB s prémiovou podporou za 25 €/Uživatel/Měsíc (Enterprise) pro poštu, soubory, fotky a dokumenty. Zrušte, kdykoli chcete.',
  'plan.upgrade.soon': 'Placené tarify přijdou brzy; zatím je nelze zakoupit.',
  'plan.unavailable': 'Platby v této instalaci zatím nejsou dostupné.',
  'plan.error': 'Váš tarif se nepodařilo načíst. Zkuste to za chvíli znovu.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Přihlášení a obnovení',
  'recovery.hint':
    'Přihlásit se můžete svým @uživatelským jménem, adresou v Sytue, číslem mobilu nebo e-mailem pro obnovení, vždy se stejným heslem. Na e-mail pro obnovení přijde i odkaz k obnovení hesla.',
  'recovery.phone': 'Číslo mobilu',
  'recovery.phone.hint': 'Ověřeno přes SMS při vytvoření účtu.',
  'recovery.email': 'E-mail pro obnovení',
  'recovery.new': 'Nový e-mail pro obnovení',
  'recovery.send': 'Poslat potvrzovací odkaz',
  'recovery.sent': 'Odkaz byl odeslán. Otevřete ho z dané adresy a potvrďte ji.',
  'recovery.remove': 'Odebrat',
  'recovery.removed': 'E-mail pro obnovení byl odebrán.',
  'recovery.invalid': 'Tuto adresu nelze použít: musí být platná a mimo Sytue.',
  'recovery.wrong_password': 'Heslo není správné.',
  'recovery.failed': 'Nepodařilo se uložit. Zkuste to za chvíli znovu.',
  'recovery.password.hint': 'Ke každé změně na této kartě je potřeba vaše současné heslo.',
  'recovery.username.new': 'Nové uživatelské jméno',
  'recovery.username.hint':
    'To, které opouštíte, zůstane 30 dní rezervované pro vás a měnit ho lze jednou za 30 dní.',
  'recovery.username.change': 'Změnit uživatelské jméno',
  'recovery.username.changed': 'Uživatelské jméno bylo změněno.',
  'recovery.username.invalid':
    'Toto uživatelské jméno není platné: použijte 3 až 64 písmen, číslic, teček nebo pomlček.',
  'recovery.username.taken': 'Toto uživatelské jméno není k dispozici.',
  'recovery.username.recent': 'Uživatelské jméno jste změnili před méně než 30 dny.',
  'recovery.username.is_address':
    'Uživatelské jméno je vaší adresou Sytue a její schránku se nepodařilo přesunout, takže se nic nezměnilo.',
  'recovery.username.address_hint':
    'Uživatelské jméno je vaší adresou Sytue: jeho změnou změníte adresu. Na původní adresu vám pošta dál chodí a nikdo jiný ji nemůže převzít. Změnit ho lze jednou za 30 dní.',
  'recovery.username.address_changed':
    'Vaše adresa je nyní {address}. Pošta odeslaná na původní adresu vám dál chodí.',
  'recovery.phone.none':
    'Zatím nemáte mobilní číslo: přidejte ho, abyste se mohli přihlašovat i jím.',
  'recovery.phone.new': 'Nové mobilní číslo',
  'recovery.phone.format': 'S předvolbou země, například +420 600 000 000.',
  'recovery.phone.send': 'Poslat kód',
  'recovery.phone.sent': 'Poslali jsme kód SMS zprávou na {phone}.',
  'recovery.phone.code': 'Kód',
  'recovery.phone.confirm': 'Potvrdit',
  'recovery.phone.changed': 'Mobilní číslo bylo uloženo.',
  'recovery.phone.invalid': 'Toto číslo není platné: napište ho s předvolbou země.',
  'recovery.phone.same': 'To už je vaše mobilní číslo.',
  'recovery.phone.wait': 'Než požádáte o další kód, počkejte minutu.',
  'recovery.phone.limit': 'Bylo vyžádáno příliš mnoho kódů. Zkuste to později.',
  'recovery.phone.code_wrong': 'Kód není správný.',
  'recovery.phone.code_expired': 'Platnost kódu vypršela. Požádejte o nový.',
  'recovery.phone.has_account': 'Toto mobilní číslo už patří jinému účtu.',
  'recovery.phone.unavailable': 'SMS teď nelze odeslat. Zkuste to později.',
  'delete.title': 'Smazat můj účet',
  'delete.hint':
    'Smažou se vaše přihlašovací údaje a vše, co patří jen vám; co patří vaší organizaci, v ní zůstane. Po dobu 30 dnů lze účet obnovit.',
  'delete.link': 'Zobrazit, co se smaže, a pokračovat',
  'common.copy': 'Kopírovat',
  'common.save': 'Uložit',
  'common.copied': 'Zkopírováno.',
  'common.copy_failed': 'Nepodařilo se zkopírovat. Označte text a zkopírujte ho ručně.',
  'security.passkeys.added_on': 'Přidán {date}',
  'security.passkeys.last_used': 'Naposledy použit {time}',
  'security.passkeys.never_used': 'Zatím nepoužit',
  'security.passkeys.rename': 'Přejmenovat',
  'security.passkeys.rename_named': 'Přejmenovat {name}',
  'security.passkeys.rename_label': 'Nový název',
  'security.passkeys.rename_failed': 'Název se nepodařilo změnit. Zkuste to znovu.',
  'security.codes.print': 'Vytisknout',
  'security.password.suggest': 'Navrhnout silné heslo',
  'security.password.suggested':
    'Než heslo změníte, uložte si ho do správce hesel: budete ho potřebovat k přihlášení.',
  'activity.title': 'Nedávná aktivita',
  'activity.hint':
    'Přihlášení a změny zabezpečení vašeho účtu za posledních {days} dní, nejnovější nahoře.',
  'activity.empty': 'Za posledních {days} dní nic.',
  'activity.failed': 'Nedávnou aktivitu se nepodařilo načíst.',
  'activity.more': 'Zobrazit vše',
  'activity.not_you': 'Něco nepoznáváte? Změňte heslo a ukončete otevřené relace.',
  'activity.change_password': 'Změnit heslo',
  'activity.see_sessions': 'Zobrazit otevřené relace',
  'activity.kind.signin': 'Přihlášení',
  'activity.kind.signin_locked': 'Přihlášení zablokováno po neúspěšných pokusech',
  'activity.kind.password_changed': 'Heslo změněno',
  'activity.kind.mfa_enabled': 'Dvoufázové ověření zapnuto',
  'activity.kind.mfa_disabled': 'Ověřovací aplikace odebrána',
  'activity.kind.recovery_codes': 'Nové kódy pro obnovení',
  'activity.kind.passkey_added': 'Přístupový klíč přidán',
  'activity.kind.passkey_removed': 'Přístupový klíč odebrán',
  'activity.kind.passkey_renamed': 'Přístupový klíč přejmenován',
  'activity.kind.app_password_created': 'Heslo aplikace vytvořeno',
  'activity.kind.app_password_revoked': 'Heslo aplikace zrušeno',
  'activity.kind.sessions_closed': 'Relace ukončeny',
  'activity.kind.device_trusted': 'Zařízení označeno jako důvěryhodné',
  'activity.kind.device_removed': 'Zařízení zapomenuto',
  'activity.kind.recovery_changed': 'Možnosti obnovení změněny',
  'activity.kind.username_changed': 'Uživatelské jméno změněno',
  'activity.kind.other': 'Změna účtu',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'V pořádku: {ok} z {total}',
  'checkup.unknown': 'Nepodařilo se zkontrolovat: {what}',
  'checkup.ok.recuperacion': 'Když zapomenete heslo, dostanete se zpět',
  'checkup.ok.sesiones': 'Žádné relace na jiných zařízeních',
  'checkup.ok.contrasenas_app': 'Žádná hesla aplikací nepoužitá 90 dní',
  'checkup.ok.dispositivos': 'Žádná důvěryhodná zařízení neviděná 90 dní',

  // --- Buscador del índice ---
  'search.label': 'Najít nastavení',
  'search.empty': 'Žádné nastavení neodpovídá.',
  'search.results': 'Nalezená nastavení: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Zobrazit: {field}',
  'password.caps': 'Je zapnutý Caps Lock.',
  'password.unset':
    'Tento účet nemá heslo: přihlašujete se přístupovým klíčem nebo přes svou organizaci.',
  'password.unknown':
    'Nevíme, zda se heslo změnilo. Než to zkusíte znovu, vyzkoušejte přihlášení s novým.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Neuložené změny',
  'profile.discard': 'Zahodit změny',
  'profile.email.hint_plain': 'Změna je samostatný proces.',
  'verify.pending': 'Tato adresa ještě není ověřená: otevřete odkaz v e-mailu, který vám posíláme.',
  'verify.send': 'Poslat odkaz znovu',
  'verify.sent': 'Odkaz byl odeslán. Otevřete ho v dané schránce a načtěte tuto stránku znovu.',
  'verify.failed': 'Odkaz se nepodařilo odeslat. Zkuste to později.',
  'verify.unknown': 'Nevíme, zda byl odkaz odeslán. Než požádáte o další, podívejte se do pošty.',

  // --- Tarjeta de contacto ---
  'card.title': 'Vaše vizitka',
  'card.hint': 'Soubor s vaším jménem, pracovní pozicí a e-mailem, který můžete dát, komu chcete.',
  'card.phone': 'Zahrnout moje mobilní číslo: {phone}',
  'card.download': 'Stáhnout .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Oříznout fotku',
  'crop.hint':
    'Přetáhněte fotku nebo použijte posuvníky, které se ovládají i šipkami na klávesnici.',
  'crop.zoom': 'Zvětšení',
  'crop.x': 'Vodorovná poloha',
  'crop.y': 'Svislá poloha',
  'crop.use': 'Použít fotku',

  // --- Organizaciones ---
  'orgs.title': 'Vaše organizace',
  'orgs.hint': 'Vstup do organizace i odchod z ní řeší její správa.',
  'orgs.in_use': 'Používá se',
  'orgs.not_active': 'Neaktivní',
  'orgs.personal': 'Osobní účet',
  'orgs.switch': 'Přepnout',
  'orgs.switch_named': 'Přepnout na {org}',
  'orgs.switch_failed': 'Organizaci se nepodařilo přepnout. Zkuste to znovu.',
  'orgs.failed': 'Vaše organizace se nepodařilo načíst.',
  'orgs.empty': 'Tento účet nepatří do žádné organizace.',
  'orgs.role.owner': 'Vlastník',
  'orgs.role.admin': 'Správce',
  'orgs.role.member': 'Člen',
  'orgs.role.billing': 'Fakturace',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Úložiště',
  'storage.org_hint': 'Tento prostor patří celé organizaci a spravuje ho její správa.',
  'storage.failed': 'Využité místo se nepodařilo načíst.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Podrobnosti',
  'sessions.close_rest': 'Ukončit ostatní relace',
  'sessions.close_rest_confirm':
    'Otevřené relace: {total}. Ukončí se všechny kromě té, kterou právě používáte.',
  'sessions.close_rest_done': 'Hotovo: ostatní relace jsou ukončené.',
  'sessions.close_rest_failed': 'Nebyly ukončeny. Další stále otevřené relace: {count}',
  'sessions.maybe_this': 'Vypadá to na tento prohlížeč',
  'sessions.how': 'Přihlášení pomocí',
  'sessions.amr.org': 'Vaše organizace',
  'sessions.expires': 'Platnost do',
  'sessions.browser': 'Prohlížeč',
  'devices.first_seen': 'Poprvé viděno',
  'devices.last_seen': 'Naposledy viděno',
  'devices.forget_old': 'Zapomenout ta, která 90 dní nebyla vidět',
  'devices.forget_old_confirm':
    'Zařízení, která budou zapomenuta: {count}. Přestanou být důvěryhodná a znovu si vyžádají dvoufázové ověření.',
  'devices.forget_old_kept': 'Zůstávají, protože se podobají tomuto prohlížeči: {device}',
  'cleanup.working': 'Probíhá: {done} z {total}',
  'cleanup.done': 'Odebráno: {done}',
  'cleanup.partial': 'Odebráno: {done}. Zbývá: {left}.',
  'cleanup.wait': 'Příliš mnoho požadavků za sebou: pokračovat můžete za {seconds} s.',
  'cleanup.unknown': 'Nepřišla odpověď a nevíme, zda se to provedlo.',
  'cleanup.check': 'Zkontrolovat znovu',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Zneplatnit nepoužitá 90 dní',
  'app_passwords.revoke_old_confirm':
    'Hesla, která budou zneplatněna: {count}. Aplikace, které je používají, se přestanou připojovat.',
  'connect.title': 'Údaje pro připojení',
  'connect.hint':
    'Co aplikace vyžaduje kromě tohoto hesla. Oba poštovní servery používají SSL/TLS.',
  'connect.failed': 'Údaje pro připojení se nepodařilo načíst.',
  'connect.user': 'Vaše adresa (uživatelské jméno)',
  'connect.imap_host': 'Server příchozí pošty (IMAP)',
  'connect.imap_port': 'Port příchozí pošty',
  'connect.smtp_host': 'Server odchozí pošty (SMTP)',
  'connect.smtp_port': 'Port odchozí pošty',
  'connect.caldav': 'Kalendář (CalDAV)',
  'connect.carddav': 'Kontakty (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Zbývající kódy pro obnovení: {count}',
  'security.codes.low': 'Vyžádejte si nové, než vám dojdou.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrovat podle typu',
  'activity.filter.all': 'Vše',
  'activity.new_ip': 'IP adresa, která se v tomto seznamu dříve neobjevila',
  'activity.export_hint': 'Řádky: {count}, s datem, událostí a IP adresou.',
  'activity.csv.date': 'Datum',
  'activity.csv.event': 'Událost',
  'activity.export': 'Stáhnout .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Tohle nejsem já',
  'notme.sessions':
    'Začněte tady: odhlásí se každý, kdo se dostal dovnitř, a otevřená zůstane jen vaše relace.',
  'notme.devices':
    'Označte ta, která nepoznáváte: důvěryhodné zařízení přeskakuje dvoufázové ověření.',
  'notme.apps':
    'Označte ta, která nepoznáváte: otevírají vaši poštu bez dvoufázového ověření a změna hesla je nezneplatní.',
  'notme.second':
    'Zkontrolujte, zda je dvoufázové ověření zapnuté a zda je vše, co tu vidíte, vaše.',
  'notme.elsewhere':
    'Odebrat nebo změnit něco můžete v příslušné části. Po návratu budete pokračovat tímto krokem.',
  'notme.password': 'Nechte to na konec: změna ukončí všechny relace, včetně této.',
  'notme.remove': 'Odebrat označené',
};
