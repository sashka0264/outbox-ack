package main

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite" // драйвер SQLite без cgo; в sql.Open его имя — "sqlite"
)

// openDB открывает существующий файл базы. Отсутствующий файл → ошибка базы (database_error).
func openDB(path string) (*sql.DB, error) {
	panic("TODO: openDB")
}

// pendingEventIDs возвращает ID событий, которые ещё нужно отправить в чат (правило 1 в README):
// у события есть вакансия и строка в vacancy_ai_results, и в этот чат оно ещё не доставлено.
// Сортировка по created_at, затем по id, оба по возрастанию; не больше limit штук.
func pendingEventIDs(ctx context.Context, db *sql.DB, chatID string, limit int) ([]string, error) {
	panic("TODO: pendingEventIDs")
}

// ackDelivery записывает три отметки о доставке в одной транзакции (правило 2).
// При любой ошибке не остаётся ни одной отметки. Повторный ack ничего не меняет, включая sent_at.
// Неизвестное событие → ErrEventNotFound.
// Если l не nil (ack --runtime), в той же транзакции проверяет право на запись (правило 4).
func ackDelivery(ctx context.Context, db *sql.DB, chatID, eventID string, l *lease) error {
	panic("TODO: ackDelivery")
}

// findVacancyID возвращает ID вакансии события. Нет такого события → ErrEventNotFound.
func findVacancyID(ctx context.Context, tx *sql.Tx, eventID string) (int64, error) {
	panic("TODO: findVacancyID")
}

// checkLease сверяет владельца, эпоху и срок действия с записью 'application-runtime'
// в application_runtime_lease. Записи нет, что-то не совпало или срок истёк → ErrLeaseLost.
func checkLease(ctx context.Context, tx *sql.Tx, l lease) error {
	panic("TODO: checkLease")
}
