# SMBLens-cli — краткая справка / quick reference

Консольный компаньон SMBLens для скриптов и автоматизации. Лежит рядом с `SMBLens.exe`;
оба используют один журнал (`smblens_journal.db`) и настройки (`smblens_settings.json`).
Запускать **от имени администратора** (нужны права администратора на целевом SMB-сервере).

## Команды

| Команда | Назначение |
|---|---|
| `list` | список открытых файлов (по умолчанию, если команда не указана) |
| `close` | закрыть файлы по фильтру (обязателен `-yes`) |
| `journal export` | выгрузить журнал операций |
| `version` | показать версию |
| `help` | полная справка |

## Общие флаги

- `-server NAME` — DNS/IP сервера (пусто = локальный)
- `-user SUBSTR` — фильтр по пользователю (подстрока, без учёта регистра)
- `-locked` — только файлы с блокировками > 0
- `-json` / `-csv` — машинный вывод (`list`); `-json` — отчёт (`close`)
- `-out FILE` — писать вывод в файл вместо stdout (`list`, `journal export`)
- `-lang ru|en` — язык сообщений об ошибках (по умолчанию `ru`); JSON-статусы машинно-стабильны

## close — дополнительно

- `-path SUBSTR` — фильтр по пути (подстрока, без учёта регистра)
- `-reason "TEXT"` — причина, попадает в журнал операций
- `-yes` — обязательное подтверждение (защита скриптов)

## journal export

- `-format csv|json` — формат (по умолчанию `csv`)
- `-server NAME` — только записи этого сервера (пусто = все)
- `-out FILE` — файл вывода

## Коды выхода

- `0` — успех (`close`: все попытки закрытия успешны)
- `1` — ошибка использования/среды
- `2` — `close`: часть попыток закрытия неуспешна
- `3` — `close`: файлы обработаны, но запись в журнал не удалась

## Примеры

```powershell
SMBLens-cli.exe list -server FPR-HOST -locked -json
SMBLens-cli.exe close -server FPR-HOST -user ivanov -reason "nightly backup" -yes
SMBLens-cli.exe journal export -format json -server FPR-HOST -out journal.json
```

CSV — UTF-8 с BOM (корректно в Excel). Держите `SMBLens-cli.exe` рядом с `SMBLens.exe`,
чтобы GUI и CLI писали в один журнал.
Примечание: `list -json/-csv` выгружает ВСЕ строки, прошедшие фильтр (пагинации в CLI нет);
`journal export` выгружает все записи журнала (или только выбранного сервера) и применяет retention.
Если журнал пуст, `journal export -format json` печатает `[]`, а `csv` — только заголовок (предупреждение в stderr).
В `close -json` у пропущенных элементов есть `reason`: `gone`, `stale` или `canceled`.

# SMBLens-cli - quick reference EN

Console companion of SMBLens for scripts/automation; sits next to SMBLens.exe and shares
the same journal (smblens_journal.db) and settings (smblens_settings.json).
Run as Administrator (admin rights on the target SMB server required).

## Commands

| Command | Purpose |
|---|---|
| `list` | list open files (default) |
| `close` | close filtered files (requires -yes) |
| `journal export` | export journal |
| `version` | show version |
| `help` | full help text |

## Common flags

- `-server NAME` — DNS/IP server (empty = local)
- `-user SUBSTR` — user filter (substring, case-insensitive)
- `-locked` — only files with locks > 0
- `-json` / `-csv` — machine export (`list`); `-json` — report (`close`)
- `-out FILE` — write output to a file instead of stdout (`list`, `journal export`)
- `-lang ru|en` — error-message language (default `ru`); JSON statuses stay machine-stable

## close — extra

- `-path SUBSTR` — path filter (substring, case-insensitive)
- `-reason "TEXT"` — reason recorded in the operation journal
- `-yes` — mandatory confirmation (script protection)

## journal export

- `-format csv|json` — format (default: `csv`)
- `-server NAME` — only entries for this server (empty = all)
- `-out FILE` — output file

## Exit codes

- `0` — success (`close`: all closing attempts are successful)
- `1` — usage/environment error
- `2` — `close`: some closing attempts are unsuccessful
- `3` — `close`: files processed, but the journal record could not be written

## Examples

```powershell
SMBLens-cli.exe list -server FPR-HOST -locked -json
SMBLens-cli.exe close -server FPR-HOST -user ivanov -reason "nightly backup" -yes
SMBLens-cli.exe journal export -format json -server FPR-HOST -out journal.json
```

CSV is UTF-8 with BOM. Keep the CLI next to the GUI to share one journal.
Note: `list -json/-csv` exports ALL rows matching the filter (no pagination in CLI);
`journal export` exports all journal entries (or only the selected server's) and applies retention.
An empty journal produces `[]` with `-format json` and a header-only CSV with `-format csv` (warning on stderr).
In `close -json`, skipped items include a `reason` field: `gone`, `stale` or `canceled`.