---
title: API встроенного обновления
order: 13
category: Справочник API
description: Проверка, онлайн- и офлайн-установка обновлений и перезапуск
---

# API обновления на месте

Онлайн-пакеты должны загружаться с официального узла обновлений RenoP или из релизов GitHub по каноническим HTTPS-URL
с доверенными перенаправлениями. Каждый исполняемый файл RenoP содержит встроенный блок подписи в формате, аналогичном
Android APK Signature Scheme v2, в конце бинарного файла. И запуск, и обновление проверяют эту подпись напрямую по
исполняемому файлу; отдельные файлы `.br.sig` и ручной обход проверки больше не используются.

Изменяющие операции требуют сеанс менеджера или API-токен с `admin:updates`. Ошибки возвращают JSON и заголовок
`X-Renop-Error-Code`. Успешные ответы используют бинарный protobuf `UpdateState` (`application/x-protobuf`) согласно
`proto/api/v1/api.proto`.

## Чтение состояния

`GET /api/updater/status` возвращает `UpdateState` со статусом `idle`, `checking`, `available`, `downloading`,
`ready_to_restart`, `restarting`, `disabled` или `error`. В контейнерах изменяющие запросы возвращают `409` с
`container_managed`.

## Проверка канала

`POST /api/updater/check?channel=release|nightly` возвращает бинарный `UpdateState`. Необязательный параметр временно
переопределяет канал.

## Запуск онлайн-установки

`POST /api/updater/install` выполняет загрузку, проверку SHA-256, распаковку `.br`/`.zip`, проверку ОС и архитектуры,
извлечение встроенной подписи, сверку с подписью текущего процесса и проверку формата, срока действия, подписи и хэша.

## Установка офлайн-пакета

`POST /api/updater/upload` принимает поле multipart `file` или `package` с пакетом `.br` или `.zip`. Крупные пакеты
используют чанковую загрузку с `purpose=updater` и `POST /api/upload/chunked/{upload_id}/complete`.
Офлайн-пакеты проходят те же проверки. Отсутствующая, недействительная, просроченная или несовпадающая подпись
отклоняется с `400` и `signature_verification_failed`, а временный файл удаляется.

## Перезапуск

`POST /api/updater/restart` повторно сверяет подготовленный исполняемый файл с подписью работающей программы,
устанавливает его при успехе и перезапускает RenoP. При ошибке файл удаляется и запуск отклоняется.

## Стабильные коды ошибок

В `X-Renop-Error-Code` могут возвращаться `forbidden`, `insufficient_space`, `missing_file`, `install_busy`,
`invalid_package`, `incompatible_binary`, `signature_verification_failed`, `package_too_large`,
`package_processing_failed`, `check_failed`, `notification_failed`, `restart_failed` и `container_managed`.
