/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const bg: AppCatalog<typeof en> = {
  'app.title': 'Моят профил',
  'app.description': 'Моят профил — профил, сигурност и достъп до вашия акаунт в Sytue.',
  'app.lead': 'Вашият профил, как влизате и пазите акаунта си и къде е отворен.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Проверка на сигурността',
  'checkup.all_good': 'Всичко е наред: профилът ви е добре защитен.',
  'checkup.dos_pasos': 'Потвърждаването в две стъпки е изключено: само паролата отваря профила.',
  'checkup.recuperacion':
    'Без ключ за достъп или имейл за възстановяване извън Sytue забравената парола може да ви остави отвън: пощенска кутия в Sytue не се отваря, без да сте влезли. Добавете едното от двете; с ключ за достъп влизате без парола.',
  'checkup.sesiones': 'Сесии, отворени на други устройства: {count}',
  'checkup.contrasenas_app': 'Пароли за приложения, неизползвани от 90 дни: {count}',
  'checkup.dispositivos': 'Доверени устройства, невиждани от 90 дни: {count}',
  'checkup.turn_on': 'Включване',
  'checkup.add': 'Добавяне',
  'checkup.review': 'Преглед',

  'profile.title': 'Профил',
  'profile.name': 'Показвано име',
  'profile.name.hint': 'Как се показвате в целия пакет.',
  'profile.username': 'Потребителско име',
  'profile.username.hint':
    'Хора от други организации в Sytue One го използват, за да ви намерят, да ви пишат или да ви се обадят.',
  'profile.email': 'Имейл адрес',
  'profile.email.hint': 'Потвърден. Промяната му е отделен процес.',
  'profile.save': 'Запазване на промените',
  'profile.saving': 'Запазване…',
  'profile.saved': 'Промените са запазени.',
  'profile.failed': 'Промените не можаха да бъдат запазени. Опитайте отново.',
  'profile.avatarChange': 'Промяна на аватара',
  'profile.avatarAdd': 'Добавяне на аватар',
  'profile.avatarPresets': 'Предварително зададени цветове',
  'profile.avatarUpload': 'Качване на снимка…',
  'profile.avatarRemove': 'Премахване на аватара',
  'photo.errorFormat': 'Неподдържан формат. Използвайте JPEG, PNG, WebP или GIF.',
  'photo.errorProcess': 'Изображението не можа да бъде обработено.',
  'photo.errorTooLarge': 'Изображението е твърде голямо дори след оптимизация.',
  'photo.errorRead': 'Изображението не можа да бъде прочетено.',
  'sessions.title': 'Отворени сесии',
  'sessions.current': 'Това устройство',
  'sessions.signed_in': 'Вход {time}',
  'sessions.close_one': 'Затваряне на тази сесия',
  'sessions.close_named': 'Затваряне на сесията на {device}',
  'sessions.close_one_confirm':
    '{device} ще бъде отписано и ще трябва да влезе отново, за да използва профила ви.',
  'sessions.close_others': 'Затваряне на всички сесии',
  'sessions.close_others_note': 'Включително тази: ще трябва да влезете отново.',
  'sessions.close_all_confirm':
    'Всички сесии ще бъдат затворени, включително тази. Ще трябва да влезете отново на всяко устройство.',
  'sessions.empty': 'Няма други отворени сесии.',
  'sessions.failed': 'Сесиите не можаха да бъдат заредени.',
  'common.loading': 'Зареждане…',
  'common.retry': 'Опитайте отново',
  'devices.title': 'Устройства',
  'devices.current': 'Това устройство',
  'devices.trusted': 'Доверено',
  'devices.trust': 'Отбелязване като доверено',
  'devices.forget': 'Забравяне на това устройство',
  'devices.forget_named': 'Забравяне на {device}',
  'devices.forget_confirm':
    '{device} вече няма да се разпознава и ще загуби статуса си на доверено. Нов вход от него ще се счита за ново устройство.',
  'devices.empty': 'Все още няма разпознати устройства.',
  'devices.failed': 'Устройствата не можаха да бъдат заредени.',
  'signature.title': 'Запазен подпис',
  'signature.help':
    'Подписът, който поискахте CertiPDF да запомни при ръчно подписване. Съхранява се криптиран във вашия профил.',
  'signature.empty':
    'Нямате запазен подпис. При ръчно подписване в CertiPDF отметнете «Запомни подписа ми».',
  'signature.failed': 'Запазеният ви подпис не можа да се зареди.',
  'signature.preview': 'Вашият запазен подпис',
  'signature.saved_on': 'Запазен на {date}',
  'signature.delete': 'Изтриване на запазения подпис',
  'signature.delete_confirm':
    'Запазеният ви подпис ще бъде изтрит. Вече подписаните документи го запазват; следващия път, когато подписвате ръчно, ще трябва да го нарисувате отново.',
  'security.title': 'Сигурност',
  'security.failed': 'Нещо се обърка. Опитайте отново.',
  'security.too_many': 'Твърде много опити. Изчакайте няколко минути и опитайте отново.',
  'security.password.not_valid':
    'Новата парола не отговаря на изискванията. Прегледайте списъка и опитайте отново.',
  'security.mfa.not_verified': 'Кодът или паролата не са верни.',
  'security.mfa.already_on':
    'Приложението за удостоверяване вече е включено. Изключете го, преди да го настроите отново.',
  'security.mfa.code_wrong':
    'Този код не е верен. Проверете часовника на устройството си и опитайте отново.',
  'security.mfa.no_setup': 'Няма започнато настройване. Започнете отначало.',
  'security.mfa.not_on': 'Приложението за удостоверяване не е включено.',
  'security.session_expired': 'Сесията ви приключи. Влезте отново, за да продължите.',
  'security.passkeys.only_way_in':
    'Профилът ви няма парола и този ключ за достъп е единственият ви начин да влезете. Добавете друг ключ за достъп, преди да премахнете този.',
  'security.mfa.required_by_org':
    'Организацията ви изисква двустъпкова проверка, затова винаги трябва да ви остава начин да я извършите: приложението за удостоверяване или ключ за достъп.',
  'security.passkeys.last_unlocks':
    'Ако този ключ отваря шифрованите ви данни, те вече няма да се отварят на устройствата, където не са отворени.',
  'security.passkeys.remove_last_confirm':
    'Вече няма да можете да влизате с {name}. Това е последният ви ключ за достъп и не използвате приложение за удостоверяване, затова двустъпковата проверка ще бъде изключена и само паролата отново ще отваря профила.',
  'security.mfa.passkeys_off_hint':
    'За да я изключите, премахнете ключовете си за достъп по-долу. Без нито един само паролата отново ще отваря профила.',
  'security.mfa.disable_app_title': 'Да се премахне ли приложението за удостоверяване?',
  'security.mfa.disable_warning_passkeys':
    'Кодовете за възстановяване ще спрат да важат. Двустъпковата проверка остава включена с ключовете ви за достъп. За действия, при които трябва да потвърдите, че сте вие, като изтриване на профила, ще ви трябва ключ, който иска ПИН, пръстов отпечатък или лице.',
  'security.password.title': 'Парола',
  'security.password.warning': 'Промяната ѝ ви изхвърля отвсякъде, включително оттук.',
  'security.password.current': 'Текуща парола',
  'security.password.new': 'Нова парола',
  'security.password.requirements': 'Изисквания към новата парола:',
  'security.password.req_length': { one: 'Поне {count} знак', other: 'Поне {count} знака' },
  'security.password.req_complexity': 'Букви и поне една цифра',
  'security.password.req_different': 'Различна от текущата парола',
  'security.password.req_met': 'Изпълнено',
  'security.password.req_pending': 'Още не',
  'security.password.submit': 'Смяна на паролата',
  'security.password.done': 'Паролата е сменена. Всички сесии бяха затворени, включително тази.',
  'security.password.signin_again': 'Влезте отново',
  'security.mfa.title': 'Двустъпкова проверка',
  'security.mfa.off': 'Не е настроена. Само паролата отваря профила.',
  'security.mfa.required':
    'Това действие изисква потвърждаване в две стъпки. Настройте го по-долу, след което влезте отново.',
  'security.mfa.on': 'Включена. При вход се иска код.',
  'security.mfa.on_passkeys':
    'Включена с ключовете ви за достъп. Можете да настроите и приложение за удостоверяване.',
  'security.mfa.enable': 'Настройване',
  'security.mfa.scan': 'Сканирайте това с приложението си за удостоверяване.',
  'security.mfa.qr_alt': 'QR код за настройка на двустъпковата проверка',
  'security.mfa.manual': 'Или въведете този ключ ръчно:',
  'security.mfa.code': 'Код от приложението',
  'security.mfa.confirm': 'Включване',
  'security.mfa.disable': 'Изключване',
  'security.mfa.disable_hint': 'За да я изключите, дайте текущ код или паролата си.',
  'security.mfa.code_or_password': 'Код от приложението',
  'security.mfa.new_codes': 'Нови кодове за възстановяване',
  'security.mfa.reautenticar':
    'Включването на проверката в две стъпки или създаването на нови кодове за възстановяване е възможно само скоро след влизане. Влезте отново и опитайте пак.',
  'security.codes.title': 'Кодове за възстановяване',
  'security.codes.once':
    'Показват се веднъж. Запазете ги на сигурно място: всеки работи само по веднъж.',
  'security.codes.saved': 'Запазих ги',
  'security.codes.regenerate_confirm':
    'Текущите ви кодове за възстановяване ще спрат да работят веднага, включително отпечатаните или запазените.',
  'security.codes.replaced':
    'Заменят кодовете за възстановяване, които вече имахте: предишните вече не работят, включително отпечатаните или запазените.',
  'security.mfa.step.need': 'Преди да започнете',
  'security.mfa.step.need.heading': 'Какво ви трябва',
  'security.mfa.step.need.desc':
    'Приложение за удостоверяване на телефона. То показва нов шестцифрен код на всеки 30 секунди.',
  'security.mfa.step.need.apps_title': 'Подходящо е всяко приложение за удостоверяване',
  'security.mfa.step.need.apps':
    'Например: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Ако нямате такова, инсталирайте го, преди да продължите.',
  'security.mfa.step.need.next': 'Начало',
  'security.mfa.step.scan': 'Сканиране',
  'security.mfa.step.scan.heading': 'Добавете профила си в приложението',
  'security.mfa.key_label': 'Ключ за настройка',
  'security.mfa.step.code': 'Код',
  'security.mfa.step.code.heading': 'Въведете кода от приложението',
  'security.mfa.step.code.desc':
    'Така се проверява, че приложението и профилът съвпадат, преди да се включи.',
  'security.mfa.code.hint': 'Шест цифри. Ако се смени, докато пишете, използвайте новия.',
  'security.mfa.step.codes.heading': 'Запазете кодовете за възстановяване',
  'security.codes.copy': 'Копиране на всички',
  'security.codes.copied': 'Кодовете са копирани.',
  'security.codes.copy_failed': 'Копирането не успя. Маркирайте кодовете и ги копирайте ръчно.',
  'security.codes.download': 'Изтегляне на .txt',
  'security.codes.file_title': 'Кодове за възстановяване на Sytue',
  'security.codes.file_account': 'Профил: {account}',
  'security.codes.file_date': 'Създадени: {date}',
  'security.codes.file_note':
    'Всеки код важи само веднъж. Пазете този файл на сигурно място, далеч от телефона.',
  'security.mfa.step.done': 'Готово',
  'security.mfa.step.done.heading': 'Двустъпковата проверка е включена',
  'security.mfa.step.done.desc':
    'При следващото влизане ще бъдете помолени за код от приложението.',
  'security.mfa.passkey_tip.title': 'Добавете и ключ за достъп',
  'security.mfa.passkey_tip':
    'С ключ за достъп влизате с пръстов отпечатък, лице или заключване на екрана, без да пишете кодове.',
  'security.mfa.passkey_tip.action': 'Добавяне на ключ за достъп',
  'security.mfa.close': 'Затваряне',
  'security.mfa.disable_title': 'Да се изключи ли двустъпковата проверка?',
  'security.mfa.disable_warning': 'Само паролата отново ще отваря профила.',
  'common.cancel': 'Отказ',
  'profile.given_name': 'Собствено име',
  'profile.family_name': 'Фамилия',
  'profile.job_title': 'Длъжност',
  'profile.department': 'Отдел',
  'profile.location': 'Местоположение',
  'profile.locale': 'Език',
  'profile.locale.hint': 'Използва се в целия Sytue и в съобщенията, които ви изпращаме.',
  'security.passkeys.title': 'Ключове за достъп',
  'security.passkeys.remove': 'Премахване',
  'security.passkeys.remove_named': 'Премахване на {name}',
  'security.passkeys.remove_confirm': 'Вече няма да можете да влизате с {name}.',
  'security.passkeys.unnamed': 'Ключ без име',
  'app_passwords.title': 'Пароли за приложения',
  'app_passwords.hint':
    'За пощенски приложения, които искат парола. Всяка работи самостоятелно и може да бъде отменена, без да се пипат другите.',
  'app_passwords.label': 'За какво е',
  'app_passwords.label.hint': 'Например: поща на лаптопа, телефон.',
  'app_passwords.create': 'Създаване на парола',
  'app_passwords.revoke': 'Отмяна',
  'app_passwords.revoke_named': 'Отмяна на {label}',
  'app_passwords.revoke_confirm':
    'Приложенията, които използват {label}, вече няма да могат да влизат. Това не може да бъде отменено.',
  'app_passwords.empty': 'Все още няма пароли за приложения.',
  'app_passwords.failed': 'Паролите за приложения не можаха да бъдат заредени.',
  'app_passwords.unnamed': 'Без име',
  'app_passwords.once':
    'Показва се веднъж. Копирайте я в приложението сега: не може да бъде видяна отново.',
  'app_passwords.saved': 'Копирах я',
  'app_passwords.never_used': 'Никога неизползвана',
  'app_passwords.last_used': 'Последно използвана {date}',
  'app_passwords.reautenticar':
    'Създаването на парола за приложение е възможно само в рамките на пет минути след влизане. Влезте отново и опитайте пак.',
  'profile.apple': 'Настройка на Mail и Календар на устройства Apple',
  'profile.apple.hint': 'Изтегля конфигурационен профил за iPhone, iPad и Mac.',
  'security.passkeys.hint':
    'Влизайте с пръстов отпечатък, лице или ключ за сигурност, без да въвеждате парола.',
  'security.passkeys.add': 'Добавяне на ключ за достъп',
  'security.passkeys.adding': 'Изчакване на устройството ви…',
  'security.passkeys.name': 'Дайте му име',
  'security.passkeys.name.hint': 'Например: този лаптоп, USB ключ.',
  'security.passkeys.duplicada': 'Този ключ вече е регистриран в този профил.',
  'security.passkeys.no_soportado': 'Този браузър не поддържа ключове за достъп.',
  'security.passkeys.error': 'Ключът за достъп не можа да бъде добавен. Опитайте отново.',
  'security.passkeys.reautenticar':
    'Добавянето или премахването на ключ за достъп е възможно само в рамките на пет минути след влизане. Влезте отново и опитайте пак.',
  'security.passkeys.sin_prf':
    'Ключът за достъп е добавен. Става за вход, но не може да отвори шифрованите ви данни: този удостоверител или този браузър не го поддържат. Добавете друг; ключът на това устройство обикновено върши работа.',
  'security.passkeys.codes':
    'С първия ви ключ за достъп получавате кодове за възстановяване. Ако загубите ключовете си за достъп, въведете един от тях, когато Sytue ID ви помоли да потвърдите самоличността си. Те не отключват шифрованите ви данни.',
  'security.passkeys.codes.continue': 'Напред',
  'plan.title': 'План и пространство',
  'plan.loading': 'Зареждане на плана ви…',
  'plan.free': 'Безплатен план',
  'plan.pro': 'План Pro · 200 GB',
  'plan.enterprise': 'План Enterprise · 1 TB · Премиум поддръжка',
  'plan.storage': 'Използвано пространство',
  'plan.externalNote': 'Свързаното хранилище увеличава капацитета ви в Sytue.',
  'plan.externalCapacity': 'Свързаното хранилище добавя {capacity}.',
  'plan.externalUnknown': 'Доставчикът не съобщава капацитета на хранилището.',
  'plan.baseUsage': 'Sytue: {used} от {total}',
  'plan.paidUntil': 'Платено до',
  'plan.upgrade': 'Още пространство',
  'plan.upgrade.hint':
    '200 GB за 5 €/Потребител/Месец (Pro) или 1 TB с Премиум поддръжка за 25 €/Потребител/Месец (Enterprise) за поща, файлове, снимки и документи. Отказвате, когато пожелаете.',
  'plan.upgrade.soon': 'Платените планове идват скоро; все още не могат да бъдат закупени.',
  'plan.unavailable': 'Плащанията все още не са налични в тази инсталация.',
  'plan.error': 'Планът ви не можа да бъде зареден. Опитайте отново след малко.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Вход и възстановяване',
  'recovery.hint':
    'Можете да влизате с @потребителското си име, адреса си в Sytue, мобилния си номер или имейла за възстановяване, винаги с една и съща парола. На имейла за възстановяване идва и връзката за нулирането ѝ.',
  'recovery.phone': 'Мобилен номер',
  'recovery.phone.hint': 'Потвърден с SMS при създаването на профила.',
  'recovery.email': 'Имейл за възстановяване',
  'recovery.new': 'Нов имейл за възстановяване',
  'recovery.send': 'Изпращане на връзка за потвърждение',
  'recovery.sent': 'Връзката е изпратена. Отворете я от този адрес, за да го потвърдите.',
  'recovery.remove': 'Премахване',
  'recovery.removed': 'Имейлът за възстановяване е премахнат.',
  'recovery.invalid': 'Този адрес не може да се използва: трябва да е валиден и извън Sytue.',
  'recovery.wrong_password': 'Паролата не е правилна.',
  'recovery.failed': 'Не можа да се запази. Опитайте отново след малко.',
  'recovery.password.hint': 'За всяка промяна в тази карта е нужна текущата ви парола.',
  'recovery.username.new': 'Ново потребителско име',
  'recovery.username.hint':
    'Старото остава запазено за вас 30 дни и можете да го сменяте веднъж на 30 дни.',
  'recovery.username.change': 'Смяна на потребителското име',
  'recovery.username.changed': 'Потребителското име е сменено.',
  'recovery.username.invalid':
    'Това потребителско име е невалидно: използвайте от 3 до 64 букви, цифри, точки или тирета.',
  'recovery.username.taken': 'Това потребителско име не е налично.',
  'recovery.username.recent': 'Сменихте потребителското си име преди по-малко от 30 дни.',
  'recovery.username.is_address':
    'Потребителското име е вашият адрес в Sytue и пощенската му кутия не можа да бъде преместена, така че нищо не е променено.',
  'recovery.username.address_hint':
    'Потребителското име е вашият адрес в Sytue: ако го смените, сменяте адреса си. Старият продължава да получава пощата ви и никой друг не може да го вземе. Може да се сменя веднъж на 30 дни.',
  'recovery.username.address_changed':
    'Адресът ви вече е {address}. Пощата до стария продължава да стига до вас.',
  'recovery.phone.none': 'Все още нямате мобилен номер: добавете такъв, за да влизате и с него.',
  'recovery.phone.new': 'Нов мобилен номер',
  'recovery.phone.format': 'С кода на държавата, например +359 88 000 0000.',
  'recovery.phone.send': 'Изпращане на код',
  'recovery.phone.sent': 'Изпратихме код с SMS на {phone}.',
  'recovery.phone.code': 'Код',
  'recovery.phone.confirm': 'Потвърждаване',
  'recovery.phone.changed': 'Мобилният номер е запазен.',
  'recovery.phone.invalid': 'Този номер е невалиден: напишете го с кода на държавата.',
  'recovery.phone.same': 'Това вече е вашият мобилен номер.',
  'recovery.phone.wait': 'Изчакайте минута, преди да поискате нов код.',
  'recovery.phone.limit': 'Поискани са твърде много кодове. Опитайте по-късно.',
  'recovery.phone.code_wrong': 'Кодът не е правилен.',
  'recovery.phone.code_expired': 'Кодът е изтекъл. Поискайте нов.',
  'recovery.phone.has_account': 'Този мобилен номер вече принадлежи на друг акаунт.',
  'recovery.phone.unavailable': 'В момента не могат да се изпращат SMS. Опитайте по-късно.',
  'delete.title': 'Изтриване на профила ми',
  'delete.hint':
    'Изтриват се данните ви за вход и всичко, което е само ваше; това, което принадлежи на организацията ви, остава в нея. 30 дни профилът може да бъде възстановен.',
  'delete.link': 'Вижте какво се изтрива и продължете',
  'common.copy': 'Копиране',
  'common.save': 'Запазване',
  'common.copied': 'Копирано.',
  'common.copy_failed': 'Не можа да се копира. Маркирайте го и го копирайте ръчно.',
  'security.passkeys.added_on': 'Добавен на {date}',
  'security.passkeys.last_used': 'Последно използван {time}',
  'security.passkeys.never_used': 'Още не е използван',
  'security.passkeys.rename': 'Преименуване',
  'security.passkeys.rename_named': 'Преименуване на {name}',
  'security.passkeys.rename_label': 'Ново име',
  'security.passkeys.rename_failed': 'Името не можа да се промени. Опитайте отново.',
  'security.codes.print': 'Печат',
  'security.password.suggest': 'Предложи силна парола',
  'security.password.suggested':
    'Запазете я в мениджъра на пароли, преди да я смените: ще ви трябва, за да влезете.',
  'activity.title': 'Скорошна активност',
  'activity.hint':
    'Влизанията и промените в сигурността на акаунта ви през последните {days} дни, първо най-новите.',
  'activity.empty': 'Нищо през последните {days} дни.',
  'activity.failed': 'Скорошната активност не можа да се зареди.',
  'activity.more': 'Покажи всичко',
  'activity.not_you': 'Не разпознавате нещо? Сменете паролата и затворете отворените сесии.',
  'activity.change_password': 'Смяна на паролата',
  'activity.see_sessions': 'Вижте отворените сесии',
  'activity.kind.signin': 'Влизане',
  'activity.kind.signin_locked': 'Влизането е блокирано след неуспешни опити',
  'activity.kind.password_changed': 'Паролата е сменена',
  'activity.kind.mfa_enabled': 'Двустъпковата проверка е включена',
  'activity.kind.mfa_disabled': 'Приложението за удостоверяване е премахнато',
  'activity.kind.recovery_codes': 'Нови кодове за възстановяване',
  'activity.kind.passkey_added': 'Добавен ключ за достъп',
  'activity.kind.passkey_removed': 'Премахнат ключ за достъп',
  'activity.kind.passkey_renamed': 'Преименуван ключ за достъп',
  'activity.kind.app_password_created': 'Създадена парола за приложение',
  'activity.kind.app_password_revoked': 'Отменена парола за приложение',
  'activity.kind.sessions_closed': 'Затворени сесии',
  'activity.kind.device_trusted': 'Устройството е отбелязано като доверено',
  'activity.kind.device_removed': 'Устройството е забравено',
  'activity.kind.recovery_changed': 'Променени опции за възстановяване',
  'activity.kind.username_changed': 'Потребителското име е сменено',
  'activity.kind.other': 'Промяна в акаунта',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Наред: {ok} от {total}',
  'checkup.unknown': 'Не можа да се провери: {what}',
  'checkup.ok.recuperacion': 'Можете да влезете отново, ако забравите паролата си',
  'checkup.ok.sesiones': 'Няма сесии на други устройства',
  'checkup.ok.contrasenas_app': 'Няма пароли за приложения, неизползвани от 90 дни',
  'checkup.ok.dispositivos': 'Няма доверени устройства, невиждани от 90 дни',

  // --- Buscador del índice ---
  'search.label': 'Търсене на настройка',
  'search.empty': 'Няма съвпадаща настройка.',
  'search.results': 'Намерени настройки: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Показване: {field}',
  'password.caps': 'Caps Lock е включен.',
  'password.unset': 'Този профил няма парола: влизате с ключ за достъп или чрез организацията си.',
  'password.unknown':
    'Не знаем дали паролата е сменена. Опитайте да влезете с новата, преди да повторите.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Незапазени промени',
  'profile.discard': 'Отхвърляне на промените',
  'profile.email.hint_plain': 'Промяната му е отделен процес.',
  'verify.pending':
    'Този адрес още не е потвърден: отворете връзката в имейла, който ви изпращаме.',
  'verify.send': 'Изпращане на връзката отново',
  'verify.sent': 'Връзката е изпратена. Отворете я от тази поща и презаредете страницата.',
  'verify.failed': 'Връзката не можа да бъде изпратена. Опитайте по-късно.',
  'verify.unknown':
    'Не знаем дали връзката е изпратена. Проверете пощата си, преди да поискате нова.',

  // --- Tarjeta de contacto ---
  'card.title': 'Вашата визитка',
  'card.hint': 'Файл с името, длъжността и имейла ви, който да дадете на когото пожелаете.',
  'card.phone': 'Включване на мобилния ми номер: {phone}',
  'card.download': 'Изтегляне на .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Кадриране на снимката',
  'crop.hint':
    'Плъзнете снимката или използвайте плъзгачите, които се движат и със стрелките на клавиатурата.',
  'crop.zoom': 'Увеличение',
  'crop.x': 'Хоризонтално положение',
  'crop.y': 'Вертикално положение',
  'crop.use': 'Използване на снимката',

  // --- Organizaciones ---
  'orgs.title': 'Вашите организации',
  'orgs.hint': 'Влизането в организация и напускането ѝ се уреждат от нейната администрация.',
  'orgs.in_use': 'Използва се',
  'orgs.not_active': 'Неактивна',
  'orgs.personal': 'Личен профил',
  'orgs.switch': 'Превключване',
  'orgs.switch_named': 'Превключване към {org}',
  'orgs.switch_failed': 'Организацията не можа да бъде сменена. Опитайте отново.',
  'orgs.failed': 'Организациите ви не можаха да бъдат заредени.',
  'orgs.empty': 'Този профил не принадлежи към никоя организация.',
  'orgs.role.owner': 'Собственик',
  'orgs.role.admin': 'Администратор',
  'orgs.role.member': 'Член',
  'orgs.role.billing': 'Фактуриране',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Хранилище',
  'storage.org_hint':
    'Това пространство е на цялата организация и се управлява от нейната администрация.',
  'storage.failed': 'Използваното пространство не можа да бъде заредено.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Подробности',
  'sessions.close_rest': 'Затваряне на другите сесии',
  'sessions.close_rest_confirm':
    'Отворени сесии: {total}. Затварят се всички освен тази, която използвате сега.',
  'sessions.close_rest_done': 'Готово: другите сесии са затворени.',
  'sessions.close_rest_failed': 'Не са затворени. Други сесии, които още са отворени: {count}',
  'sessions.maybe_this': 'Прилича на този браузър',
  'sessions.how': 'Вход с',
  'sessions.amr.org': 'Вашата организация',
  'sessions.expires': 'Изтича',
  'sessions.browser': 'Браузър',
  'devices.first_seen': 'Видяно за първи път',
  'devices.last_seen': 'Видяно за последно',
  'devices.forget_old': 'Забравяне на невижданите от 90 дни',
  'devices.forget_old_confirm':
    'Устройства, които ще бъдат забравени: {count}. Вече няма да са доверени и отново ще искат двустъпкова проверка.',
  'devices.forget_old_kept': 'Запазват се, защото приличат на този браузър: {device}',
  'cleanup.working': 'Изпълнява се: {done} от {total}',
  'cleanup.done': 'Премахнати: {done}',
  'cleanup.partial': 'Премахнати: {done}. Остават: {left}.',
  'cleanup.wait': 'Твърде много заявки една след друга: можете да продължите след {seconds} сек.',
  'cleanup.unknown': 'Не пристигна отговор и не знаем дали е изпълнено.',
  'cleanup.check': 'Нова проверка',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Отмяна на неизползваните от 90 дни',
  'app_passwords.revoke_old_confirm':
    'Пароли, които ще бъдат отменени: {count}. Приложенията, които ги използват, ще спрат да се свързват.',
  'connect.title': 'Данни за свързване',
  'connect.hint':
    'Това, което приложението иска освен тази парола. И двата пощенски сървъра използват SSL/TLS.',
  'connect.failed': 'Данните за свързване не можаха да бъдат заредени.',
  'connect.user': 'Вашият адрес (потребителско име)',
  'connect.imap_host': 'Входящ сървър (IMAP)',
  'connect.imap_port': 'Входящ порт',
  'connect.smtp_host': 'Изходящ сървър (SMTP)',
  'connect.smtp_port': 'Изходящ порт',
  'connect.caldav': 'Календар (CalDAV)',
  'connect.carddav': 'Контакти (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Оставащи кодове за възстановяване: {count}',
  'security.codes.low': 'Поискайте нови, преди да свършат.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Филтриране по вид',
  'activity.filter.all': 'Всичко',
  'activity.new_ip': 'IP адрес, невиждан досега в този списък',
  'activity.export_hint': 'Редове: {count}, с датата, събитието и IP адреса.',
  'activity.csv.date': 'Дата',
  'activity.csv.event': 'Събитие',
  'activity.export': 'Изтегляне на .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Това не бях аз',
  'notme.sessions':
    'Започнете оттук: всеки, който е влязъл, излиза и остава отворена само вашата сесия.',
  'notme.devices':
    'Отметнете тези, които не разпознавате: довереното устройство прескача двустъпковата проверка.',
  'notme.apps':
    'Отметнете тези, които не разпознавате: те отварят пощата ви без двустъпкова проверка и смяната на паролата не ги отменя.',
  'notme.second': 'Проверете дали двустъпковата проверка е включена и дали всичко тук е ваше.',
  'notme.elsewhere':
    'Премахването и промяната стават в съответния раздел. Когато се върнете, продължавате от тази стъпка.',
  'notme.password': 'Оставете я за накрая: смяната ѝ затваря всички сесии, включително тази.',
  'notme.remove': 'Премахване на отметнатите',
};
