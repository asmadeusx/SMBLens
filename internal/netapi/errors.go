package netapi

import (
	"fmt"
	"regexp"
	"strconv"
)

// Error carries the raw Win32 return code; localization happens in the UI layer.
type Error struct {
	Op   string
	Code uint32
}

func (e *Error) Error() string { return fmt.Sprintf("%s failed: win32 code %d", e.Op, e.Code) }

// winMessages maps common Win32 codes to human-readable messages per language.
var winMessages = map[uint32]map[string]string{
	2:    {"en": "File not found", "ru": "Файл не найден"},
	5:    {"en": "Access is denied", "ru": "Отказано в доступе"},
	53:   {"en": "Network path not found", "ru": "Сетевой путь не найден"},
	67:   {"en": "Network name not found", "ru": "Сетевое имя не найдено"},
	87:   {"en": "Invalid parameter", "ru": "Неверный параметр"},
	1219: {"en": "Credential conflict: existing connection uses different credentials", "ru": "Конфликт подключений: к серверу уже есть подключение с другими учётными данными"},
	2312: {"en": "Session does not exist (file already closed)", "ru": "Сессия не существует (файл уже закрыт)"},
}

var codeRe = regexp.MustCompile(`win32 code (\d+)$`)

// LocalizeMessage rewrites a raw Error() string into a localized message when the code is known.
func LocalizeMessage(raw, lang string) string {
	m := codeRe.FindStringSubmatch(raw)
	if m == nil {
		return raw
	}
	code, _ := strconv.Atoi(m[1])
	if msgs, ok := winMessages[uint32(code)]; ok {
		if s, ok := msgs[lang]; ok {
			return fmt.Sprintf("%s (%d)", s, code)
		}
	}
	return raw
}

// Message returns a localized human-readable error; unknown codes fall back to Error().
func (e *Error) Message(lang string) string { return LocalizeMessage(e.Error(), lang) }
