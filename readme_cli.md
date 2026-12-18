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
- `-out FILE` — писать в файл вместо stdout (`list -json/-csv`, `journal export`)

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

## Примеры

```powershell
SMBLens-cli.exe list -server FPR-HOST -locked -json
SMBLens-cli.exe close -server FPR-HOST -user ivanov -reason "nightly backup" -yes
SMBLens-cli.exe journal export -format json -server FPR-HOST -out journal.json
```

CSV — UTF-8 с BOM (корректно в Excel). Держите `SMBLens-cli.exe` рядом с `SMBLens.exe`,
чтобы GUI и CLI писали в один журнал.
Примечание: `list -json/-csv` выгружает ВСЕ строки, прошедшие фильтр (пагинации в CLI нет);
`journal export` выгружает все записи журнала (или только выбранного сервера).

# SMBLens-cli - quick reference EN

Console companion of SMBLens for scripts/automation; sits next to SMBLens.exe and shares
the same journal (smblens_journal.db) and settings (smblens_settings.json).
Run as Administrator (admin rights on the target SMB server required).

## Commands

| Command | Назначение |
|---|---|
| `list` | list opened files and folders (default) |
| `close` | close filtered files (requires -yes) |
| `journal export` | export journal |
| `version` | show version |
| `help` | full help text |

## Common flags: 

- `-server NAME` — DNS/IP server (empty = local)
- `-user SUBSTR` — user filter (substring)
- `-locked` — only files with blocking > 0
- `-json` / `-csv` — machine export (`list`); `-json` — report (`close`)
- `-out FILE` — write into filse except stdout (`list -json/-csv`, `journal export`)

## close — extra

- `-path SUBSTR` — path filter (substring)
- `-reason "TEXT"` — The reason is recorded in the transaction log.
- `-yes` — mandatory confirmation (script protection)


## journal export: 

- `-format csv|json` — format (default: `csv`)
- `-server NAME` — Only the records of this server (empty = all)
- `-out FILE` — output file

## Exit codes:

- `0` — success (`close`: all closing attempts are successful)
- `1` — usage/environment error
- `2` — `close`: some closing attempts are unsuccessful

## Examples

```powershell
SMBLens-cli.exe list -server FPR-HOST -locked -json
SMBLens-cli.exe close -server FPR-HOST -user ivanov -reason "nightly backup" -yes
SMBLens-cli.exe journal export -format json -server FPR-HOST -out journal.json
```

CSV is UTF-8 with BOM. Keep the CLI next to the GUI to share one journal.
Note: `list -json/-csv` exports ALL rows matching the filter (no pagination in CLI);
`journal export` exports all journal entries (or only the selected server's).