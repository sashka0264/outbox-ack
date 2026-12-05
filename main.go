// archive-delivery запоминает, какие уведомления уже доставлены в каждый чат.
// Требования — в README.md. Тесты запускают собранный бинарник, поэтому сначала сборка:
//
//	go build -o archive-delivery . && go test -count=1 -v ./acceptance
package main

import (
	"errors"
	"io"
	"os"
)

// Ошибки, которые программа отдаёт наружу. Функции возвращают их (при желании
// обёрнутыми через fmt.Errorf и %w), а errorCode в одном месте превращает
// ошибку в код для stderr.
var (
	ErrInvalidInput  = errors.New("invalid_input")
	ErrEventNotFound = errors.New("event_not_found")
	ErrLeaseLost     = errors.New("lease_lost")
	ErrDatabase      = errors.New("database_error")
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run выполняет одну команду и возвращает код выхода: 0 при успехе, иначе не 0.
// Успех: JSON-ответ в stdout. Ошибка: stdout пуст, в stderr {"code":"..."}.
// Потоки приходят параметрами, а не берутся из os, чтобы run можно было вызвать из теста.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	panic("TODO: run")
}

// parseArgs разбирает аргументы вида <pending|ack> --db <путь> [--runtime].
// Удобно через flag.NewFlagSet: первой идёт команда, флаги — после неё.
func parseArgs(args []string) (cmd, dbPath string, runtime bool, err error) {
	panic("TODO: parseArgs")
}

// errorCode возвращает код для stderr: invalid_input, event_not_found, lease_lost или database_error.
func errorCode(err error) string {
	panic("TODO: errorCode")
}

// writeError пишет в w JSON вида {"code":"event_not_found"}.
func writeError(w io.Writer, code string) {
	panic("TODO: writeError")
}
