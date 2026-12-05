package acceptance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	chatA  = `{"chatId":"chat-a"}`
	chatB  = `{"chatId":"chat-b"}`
	ackA   = `{"chatId":"chat-a","archiveEventId":"evt-001"}`
	okJSON = `{"ok":true}`
	both   = `{"eventIds":["evt-001","evt-002"]}`
)

func TestDelivery(t *testing.T) {
	db := newDB(t)
	call(t, db, "pending", chatA, both)
	call(t, db, "pending", `{"chatId":"chat-a","limit":1}`, `{"eventIds":["evt-001"]}`)
	call(t, db, "ack", ackA, okJSON)

	sql(t, db, `UPDATE vacancy_application_archive_event_notifications SET sent_at='2001-01-01T00:00:00Z';
		UPDATE vacancy_application_archive_notifications SET sent_at='2001-01-01T00:00:00Z';
		UPDATE vacancy_ai_notifications SET sent_at='2001-01-01T00:00:00Z';`)
	call(t, db, "ack", ackA, okJSON)
	got := sql(t, db, `SELECT archive_event_id,chat_id,sent_at FROM vacancy_application_archive_event_notifications;
		SELECT vacancy_id,chat_id,sent_at FROM vacancy_application_archive_notifications;
		SELECT vacancy_id,chat_id,sent_at FROM vacancy_ai_notifications;`)
	if got != "evt-001|chat-a|2001-01-01T00:00:00Z\n10|chat-a|2001-01-01T00:00:00Z\n10|chat-a|2001-01-01T00:00:00Z" {
		t.Fatalf("отметки после повторного ack:\n%s", got)
	}

	call(t, db, "pending", chatA, `{"eventIds":["evt-002"]}`)
	call(t, db, "pending", chatB, both)
	call(t, db, "ack", `{"chatId":"chat-a","archiveEventId":"evt-002"}`, okJSON)
	call(t, db, "pending", chatA, `{"eventIds":[]}`)

	call(t, db, "ack", `{"chatId":"chat-b","archiveEventId":"evt-001"}`, okJSON)
	call(t, db, "pending", chatB, `{"eventIds":["evt-002"]}`)
	if got := marks(t, db); got != "3|2|2" {
		t.Fatalf("отметки по событиям, вакансиям и AI: %s, нужно 3|2|2", got)
	}
}

func TestPendingDefaultLimitAndOrder(t *testing.T) {
	db := newDB(t)
	sql(t, db, `PRAGMA foreign_keys=OFF;
		INSERT INTO vacancy_application_archive_events(id,vacancy_id,reason_code,reason,created_at)
		VALUES ('orphan',999,'archive','test','2000-01-01T00:00:00Z');
		INSERT INTO vacancy_ai_results(vacancy_id) VALUES (999);
		WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<21)
		INSERT INTO vacancy_application_archive_events(id,vacancy_id,reason_code,reason,created_at)
		SELECT printf('new-%02d',i),10,'archive','test',date('2020-01-01',printf('-%d days',i)) || 'T00:00:00Z' FROM n;`)
	var ids []string
	for i := 21; i >= 2; i-- {
		ids = append(ids, fmt.Sprintf("new-%02d", i))
	}
	want, err := json.Marshal(map[string][]string{"eventIds": ids})
	if err != nil {
		t.Fatal(err)
	}
	call(t, db, "pending", chatA, string(want))
}

func TestErrors(t *testing.T) {
	db := newDB(t)
	for _, tc := range []struct{ name, cmd, input, code string }{
		{"broken_json", "pending", "{", "invalid_input"},
		{"empty_chat", "pending", `{"chatId":""}`, "invalid_input"},
		{"empty_event", "ack", `{"chatId":"chat-a","archiveEventId":""}`, "invalid_input"},
		{"zero_limit", "pending", `{"chatId":"chat-a","limit":0}`, "invalid_input"},
		{"fractional_limit", "pending", `{"chatId":"chat-a","limit":1.5}`, "invalid_input"},
		{"unknown_event", "ack", `{"chatId":"chat-a","archiveEventId":"unknown"}`, "event_not_found"},
	} {
		t.Run(tc.name, func(t *testing.T) { reject(t, db, tc.cmd, tc.input, tc.code) })
	}
	if got := marks(t, db); got != "0|0|0" {
		t.Fatalf("после отклонённых вызовов остались отметки: %s", got)
	}
	t.Run("missing_file", func(t *testing.T) {
		reject(t, filepath.Join(t.TempDir(), "missing.sqlite"), "pending", chatA, "database_error")
	})
	t.Run("wrong_schema", func(t *testing.T) {
		bad := filepath.Join(t.TempDir(), "other.sqlite")
		sql(t, bad, "CREATE TABLE other(id INTEGER)")
		reject(t, bad, "pending", chatA, "database_error")
	})
}

func TestAckRollsBackOnWriteFailure(t *testing.T) {
	for _, table := range []string{
		"vacancy_application_archive_event_notifications",
		"vacancy_application_archive_notifications",
		"vacancy_ai_notifications",
	} {
		t.Run(table, func(t *testing.T) {
			db := newDB(t)
			sql(t, db, "CREATE TRIGGER fail_write BEFORE INSERT ON "+table+
				" BEGIN SELECT RAISE(ABORT, 'test write failure'); END;")
			reject(t, db, "ack", ackA, "database_error")
			if got := marks(t, db); got != "0|0|0" {
				t.Fatalf("частичная запись после сбоя: %s", got)
			}
		})
	}
}

func TestConcurrentAck(t *testing.T) {
	db := newDB(t)
	t.Run("writers", func(t *testing.T) {
		for i := 0; i < 4; i++ {
			t.Run("ack", func(t *testing.T) {
				t.Parallel()
				call(t, db, "ack", ackA, okJSON)
			})
		}
	})
	if got := marks(t, db); got != "1|1|1" {
		t.Fatalf("после параллельных ack число отметок %s, нужно 1|1|1", got)
	}
}

func TestRuntimeLease(t *testing.T) {
	const input = `{"chatId":"chat-a","archiveEventId":"evt-001","lease":{"ownerId":"worker-a","epoch":7}}`
	for _, tc := range []struct{ name, change string }{
		{"active", ""},
		{"other_owner", "UPDATE application_runtime_lease SET owner_id='worker-b'"},
		{"new_epoch", "UPDATE application_runtime_lease SET lease_epoch=8"},
		{"expired", "UPDATE application_runtime_lease SET expires_at=heartbeat_at"},
		{"missing", "DELETE FROM application_runtime_lease"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := newDB(t)
			sql(t, db, `INSERT INTO application_runtime_lease
				(lease_name, owner_id, lease_epoch, acquired_at, heartbeat_at, expires_at)
				VALUES ('application-runtime', 'worker-a', 7,
					strftime('%Y-%m-%dT%H:%M:%fZ','now','-2 hours'),
					strftime('%Y-%m-%dT%H:%M:%fZ','now','-1 hour'),
					strftime('%Y-%m-%dT%H:%M:%fZ','now','+1 hour'))`)
			want := "1|1|1"
			if tc.change == "" {
				call(t, db, "ack", input, okJSON, "--runtime")
			} else {
				sql(t, db, tc.change)
				reject(t, db, "ack", input, "lease_lost", "--runtime")
				want = "0|0|0"
			}
			if got := marks(t, db); got != want {
				t.Fatalf("число отметок %s, нужно %s", got, want)
			}
		})
	}
}

func newDB(t *testing.T) string {
	t.Helper()
	fixture, err := os.ReadFile("../demo.sql")
	if err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "demo.sqlite")
	sql(t, db, string(fixture))
	return db
}

func sql(t *testing.T, db, query string) string {
	t.Helper()
	cmd := exec.Command("sqlite3", "-batch", "-bail", db)
	cmd.Stdin = strings.NewReader(query)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sqlite3: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func marks(t *testing.T, db string) string {
	t.Helper()
	return sql(t, db, `SELECT
		(SELECT count(*) FROM vacancy_application_archive_event_notifications),
		(SELECT count(*) FROM vacancy_application_archive_notifications),
		(SELECT count(*) FROM vacancy_ai_notifications)`)
}

func call(t *testing.T, db, command, input, want string, flags ...string) {
	t.Helper()
	checkCLI(t, db, command, input, want, false, flags...)
}

func reject(t *testing.T, db, command, input, code string, flags ...string) {
	t.Helper()
	checkCLI(t, db, command, input, `{"code":"`+code+`"}`, true, flags...)
}

func checkCLI(t *testing.T, db, command, input, want string, wantError bool, flags ...string) {
	t.Helper()
	bin := os.Getenv("ARCHIVE_DELIVERY_BIN")
	if bin == "" {
		bin = "../archive-delivery"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append([]string{command, "--db", db}, flags...)...)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatal(ctx.Err())
	}
	got := stdout.Bytes()
	if wantError {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() < 1 || stdout.Len() != 0 {
			t.Fatalf("%s %s: нужен ненулевой код и пустой stdout; получили %v, stdout=%q, stderr=%q", command, input, err, stdout.String(), stderr.String())
		}
		got = stderr.Bytes()
	} else if err != nil {
		t.Fatalf("%s %s: %v; stderr=%q", command, input, err, stderr.String())
	}
	var actual, expected any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(got, &actual); err != nil || !reflect.DeepEqual(actual, expected) {
		t.Fatalf("%s %s: получили %q, ожидается %s", command, input, got, want)
	}
}
