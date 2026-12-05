package main

import "io"

// defaultLimit — сколько событий возвращает pending, если limit не передан.
const defaultLimit = 20

// pendingInput — вход pending, например {"chatId":"chat-a","limit":1}.
type pendingInput struct {
	ChatID string `json:"chatId"`
	Limit  *int   `json:"limit"` // указатель: nil — limit не передали, а 0 — ошибка
}

// ackInput — вход ack, например {"chatId":"chat-a","archiveEventId":"evt-001"}.
type ackInput struct {
	ChatID         string `json:"chatId"`
	ArchiveEventID string `json:"archiveEventId"`
	Lease          *lease `json:"lease"` // приходит только с ack --runtime
}

// lease — право на запись в рабочем режиме, например {"ownerId":"worker-a","epoch":7}.
type lease struct {
	OwnerID string `json:"ownerId"`
	Epoch   int64  `json:"epoch"`
}

// pendingOutput — ответ pending, например {"eventIds":["evt-001","evt-002"]}.
type pendingOutput struct {
	EventIDs []string `json:"eventIds"`
}

// ackOutput — ответ ack: {"ok":true}.
type ackOutput struct {
	OK bool `json:"ok"`
}

// parsePendingInput читает и проверяет вход pending.
// Возвращает ID чата и лимит (defaultLimit, если limit не передали).
// Неверный JSON, пустой chatId или неверный limit (нужно целое больше нуля) → ErrInvalidInput.
func parsePendingInput(r io.Reader) (chatID string, limit int, err error) {
	panic("TODO: parsePendingInput")
}

// parseAckInput читает и проверяет вход ack.
// Неверный JSON, пустой chatId или archiveEventId → ErrInvalidInput.
// При runtime == true во входе должен быть lease.
func parseAckInput(r io.Reader, runtime bool) (ackInput, error) {
	panic("TODO: parseAckInput")
}
