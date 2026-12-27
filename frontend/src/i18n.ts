export type Lang = 'en' | 'ru'

const DICT: Record<Lang, Record<string, string>> = {
  en: {
    btn_lang: 'Switch language',
    col_path: 'Open file path', col_user: 'User', col_client: 'Client',
    col_mode: 'Open mode', col_locks: 'Locks',
    server_placeholder: 'Server DNS or IP...',
    search_placeholder: 'Keywords (space-separated)...',
    btn_refresh: 'Refresh', btn_auto: 'Auto', btn_scope: 'Scope',
    btn_locked_only: 'Locked only', btn_cancel: 'Cancel', btn_ok: 'OK',
    btn_close_selected: 'Close selected',
    close_btn: 'Close selected ({n})',
    loading: 'Loading...', closing: 'Closing...',
    status_files: '{n} {files}',
    status_files_filtered: '{shown} / {total} {files}',
    status_updated: 'Updated: {time}', status_never: 'Updated: never',
    status_refresh_failed: 'Auto-refresh failed: {error}',
    files: 'file|files', users: 'user|users', locks: 'lock|locks',
    search_scope_title: 'Search in columns',
    scope_path: 'Path', scope_user: 'User', scope_client: 'Client',
    scope_mode: 'Open mode', scope_locks: 'Locks',
    theme_dark: 'Theme: Dark', theme_light: 'Theme: Light',
    close_title: 'Close {n} {files}?',
    stat_files: 'files', stat_users: 'users', stat_locks: 'locks',
    warn_locks: 'Closing files with locks may cause data loss for users.',
    and_more: '... and {n} more',
    reason_label: 'Reason (for journal):',
    reason_placeholder: 'e.g. unlock after crash',
    btn_confirm_close: 'Close {n} {files}',
    result_title: 'Close operation complete',
    stat_closed: 'closed', stat_failed: 'failed', stat_skipped: 'skipped',
    skip_gone: 'already closed', skip_stale: 'ID reused by another file', skip_canceled: 'operation canceled',
    btn_export: 'Export CSV',
    export_ok: 'Exported {n} rows to:\n{path}',
    export_none: 'Nothing to export',
    hotkeys_title: 'Keyboard shortcuts',
    hotkey_refresh: 'Refresh file list',
    hotkey_search: 'Focus search',
    hotkey_close_selected: 'Close selected files',
    hotkey_select_all: 'Select all filtered',
    hotkey_close_modal_clear_search: 'Close modal / clear search',
    hotkey_show_help: 'Show this help',
    btn_hotkeys: 'Keyboard shortcuts',
    btn_journal: 'Journal',
    journal_title: 'Operation journal',
    journal_filter_server: 'Server',
    journal_all_servers: 'All servers',
    journal_export_csv: 'Export CSV',
    journal_export_json: 'Export JSON',
    journal_loading: 'Loading...',
    journal_no_entries: 'No entries',
    journal_error: 'Journal error',
    journal_no_reason: 'no reason',
    journal_stat_ops: 'operations',
    journal_stat_closed: 'closed',
    journal_stat_failed: 'failed',
    journal_stat_skipped: 'skipped',
    journal_export_ok: 'Exported to:\n{path}',
    journal_write_error: 'Journal was not written',
    winerr_2: 'File not found',
    winerr_5: 'Access is denied',
    winerr_53: 'Network path not found',
    winerr_67: 'Network name not found',
    winerr_87: 'Invalid parameter',
    winerr_1219: 'Credential conflict: existing connection uses different credentials',
    winerr_2312: 'Session does not exist (file already closed)',
    journal_search_placeholder: 'Search: path, user, reason, server...',
    journal_no_match: 'No matches',
    btn_export_json: 'Export JSON',
    hotkey_journal: 'Open operation journal',
    journal_retention: 'Retention',
    journal_retention_never: 'Do not clean',
    journal_clear_all: 'Clear entire journal',
    journal_clear_confirm: 'All journal entries will be deleted (total: {n}). This cannot be undone. Export CSV/JSON first if you need the history.',
    journal_cleared: 'Journal cleared (deleted: {n})',
    journal_purged: 'Removed by retention: {n}',
    update_available: 'Update available',
    update_uptodate: 'Last version',
    update_got_to_release: 'Go to release',
    err_server_required: 'Enter server name or IP',
    label_server: 'Server address',
    label_search: 'Search open files',
    btn_clear_search: 'Clear search',
    sort_title_none: 'Sort ascending',
    sort_title_asc: 'Sort descending',
    sort_title_desc: 'Clear sorting',
    page_all: 'All',
    page_size_title: 'Rows per page',
    pager_all: 'Show all',
    pager_more: 'Show more (+{n})',
    status_window: '{shown} of {total} shown',
    hint_ctrl_click: 'Ctrl+click a row — toggle its checkbox',
    hint_shift_click: 'Shift+click — select the range from the last clicked row',
  },
  ru: {
    btn_lang: 'Сменить язык',
    col_path: 'Путь открытого файла', col_user: 'Пользователь', col_client: 'Клиент',
    col_mode: 'Режим открытия', col_locks: 'Блокировки',
    server_placeholder: 'DNS или IP сервера...',
    search_placeholder: 'Ключевые слова (через пробел)...',
    btn_refresh: 'Обновить', btn_auto: 'Авто', btn_scope: 'Область',
    btn_locked_only: 'Только с блокировками', btn_cancel: 'Отмена', btn_ok: 'ОК',
    btn_close_selected: 'Закрыть выбранное',
    close_btn: 'Закрыть выбранное ({n})',
    loading: 'Загрузка...', closing: 'Закрытие...',
    status_files: '{n} {files}',
    status_files_filtered: '{shown} / {total} {files}',
    status_updated: 'Обновлено: {time}', status_never: 'Обновлено: никогда',
    status_refresh_failed: 'Автообновление не удалось: {error}',
    files: 'файл|файла|файлов', users: 'пользователь|пользователя|пользователей',
    locks: 'блокировка|блокировки|блокировок',
    search_scope_title: 'Искать в столбцах',
    scope_path: 'Путь', scope_user: 'Пользователь', scope_client: 'Клиент',
    scope_mode: 'Режим', scope_locks: 'Блокировки',
    theme_dark: 'Тема: Тёмная', theme_light: 'Тема: Светлая',
    close_title: 'Закрыть {n} {files}?',
    stat_files: 'файлов', stat_users: 'пользователей', stat_locks: 'блокировок',
    warn_locks: 'Закрытие файлов с блокировками может привести к потере данных пользователями.',
    and_more: '... и ещё {n}',
    reason_label: 'Причина (для журнала):',
    reason_placeholder: 'напр. разблокировка после сбоя',
    btn_confirm_close: 'Закрыть {n} {files}',
    result_title: 'Операция закрытия завершена',
    stat_closed: 'закрыто', stat_failed: 'ошибок', stat_skipped: 'пропущено',
    skip_gone: 'уже закрыт', skip_stale: 'ID занят другим файлом', skip_canceled: 'операция отменена',
    btn_export: 'Экспорт CSV',
    export_ok: 'Экспортировано {n} строк в:\n{path}',
    export_none: 'Нечего экспортировать',
    hotkeys_title: 'Горячие клавиши',
    hotkey_refresh: 'Обновить список файлов',
    hotkey_search: 'Фокус на поиск',
    hotkey_close_selected: 'Закрыть выбранные файлы',
    hotkey_select_all: 'Выбрать все отфильтрованные',
    hotkey_close_modal_clear_search: 'Закрыть модалку / сбросить поиск',
    hotkey_show_help: 'Показать эту справку',
    btn_hotkeys: 'Горячие клавиши',
    btn_journal: 'Журнал',
    journal_title: 'Журнал операций',
    journal_filter_server: 'Сервер',
    journal_all_servers: 'Все серверы',
    journal_export_csv: 'Экспорт CSV',
    journal_export_json: 'Экспорт JSON',
    journal_loading: 'Загрузка...',
    journal_no_entries: 'Записей нет',
    journal_error: 'Ошибка журнала',
    journal_no_reason: 'без причины',
    journal_stat_ops: 'операций',
    journal_stat_closed: 'закрыто',
    journal_stat_failed: 'ошибок',
    journal_stat_skipped: 'пропущено',
    journal_export_ok: 'Экспортировано в:\n{path}',
    journal_write_error: 'Журнал не записан',
    winerr_2: 'Файл не найден',
    winerr_5: 'Отказано в доступе',
    winerr_53: 'Сетевой путь не найден',
    winerr_67: 'Сетевое имя не найдено',
    winerr_87: 'Неверный параметр',
    winerr_1219: 'Конфликт подключений: к серверу уже есть подключение с другими учётными данными',
    winerr_2312: 'Сессия не существует (файл уже закрыт)',
    journal_search_placeholder: 'Поиск: путь, пользователь, причина, сервер...',
    journal_no_match: 'Совпадений нет',
    btn_export_json: 'Экспорт JSON',
    hotkey_journal: 'Открыть журнал операций',
    journal_retention: 'Хранение',
    journal_retention_never: 'Не очищать',
    journal_clear_all: 'Очистить весь журнал',
    journal_clear_confirm: 'Будут удалены все записи журнала (всего: {n}). Действие необратимо. Нужна история — сначала сделайте экспорт CSV/JSON.',
    journal_cleared: 'Журнал очищен (удалено: {n})',
    journal_purged: 'По сроку хранения удалено: {n}',
    update_available: 'Доступно обновление',
    update_uptodate: 'Последняя версия',
    update_got_to_release: 'Перейти к релизу',
    err_server_required: 'Введите имя сервера или IP',
    label_server: 'Адрес сервера',
    label_search: 'Поиск открытых файлов',
    btn_clear_search: 'Очистить поиск',
    sort_title_none: 'Сортировать по возрастанию',
    sort_title_asc: 'Сортировать по убыванию',
    sort_title_desc: 'Сбросить сортировку',
    page_all: 'Все',
    page_size_title: 'Строк на странице',
    pager_all: 'Показать всё',
    pager_more: 'Показать ещё (+{n})',
    status_window: 'показано {shown} из {total}',
    hint_ctrl_click: 'Ctrl+клик по строке — отметить/снять галочку',
    hint_shift_click: 'Shift+клик — выделить диапазон от последней кликнутой строки',
  }
}

function loadSavedLang(): Lang {
  try {
    const saved = localStorage.getItem('smblens.lang')
    if (saved === 'en' || saved === 'ru') return saved
  } catch {
    /* storage unavailable */
  }
  return 'ru'
}

let lang: Lang = loadSavedLang()

export function getLang(): Lang { return lang }
export function setLang(l: Lang) {
  lang = l
  try {
    localStorage.setItem('smblens.lang', l)
  } catch {
    /* storage unavailable */
  }
}

function pluralize(l: Lang, forms: string[], n: number): string {
  if (l === 'en') return n === 1 ? forms[0] : forms[1]
  const m10 = n % 10, m100 = n % 100
  if (m10 === 1 && m100 !== 11) return forms[0]
  if (m10 >= 2 && m10 <= 4 && !(m100 >= 12 && m100 <= 14)) return forms[1]
  return forms[2]
}

export function t(key: string, vars?: Record<string, number | string>): string {
  const table = DICT[lang] ?? DICT.en
  let s = table[key] ?? DICT.en[key] ?? key
  if (s.includes('|')) {
    const forms = s.split('|')
    const n = (vars?.n as number) ?? 0
    s = pluralize(lang, forms, n)
  }
  if (vars) {
    for (const k in vars) {
      s = s.replace(new RegExp(`\\{${k}\\}`, 'g'), () => String(vars[k]))
    }
  }
  return s
}