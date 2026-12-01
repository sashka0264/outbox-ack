-- Учебная база для archive-delivery. Используй новый пустой файл SQLite.
-- Все события вымышлены. Эта схема содержит только нужные для упражнения таблицы.
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
BEGIN;

CREATE TABLE vacancies (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  channel_id TEXT NOT NULL,
  channel_username TEXT NOT NULL,
  message_id INTEGER NOT NULL,
  original_text TEXT NOT NULL,
  post_url TEXT NOT NULL,
  published_at TEXT NOT NULL,
  edited_at TEXT,
  text_hash TEXT NOT NULL,
  revision_id TEXT NOT NULL,
  processing_state TEXT NOT NULL DEFAULT 'pending'
    CHECK (processing_state IN (
      'pending', 'duplicate', 'processing', 'scouted', 'routed',
      'judged', 'archive', 'failed'
    )),
  duplicate_of_id INTEGER REFERENCES vacancies(id),
  discovered_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(channel_id, message_id)
);

CREATE TABLE vacancy_ai_results (
  vacancy_id INTEGER PRIMARY KEY REFERENCES vacancies(id) ON DELETE CASCADE,
  scout_json TEXT,
  policy_json TEXT,
  policy_name TEXT,
  judge_json TEXT,
  scout_model TEXT,
  judge_model TEXT,
  scout_usage_json TEXT,
  judge_usage_json TEXT,
  decision_stage TEXT CHECK (
    decision_stage IS NULL OR decision_stage IN ('policy', 'judge')
  ),
  archived_decision_reason TEXT,
  judge_reached INTEGER NOT NULL DEFAULT 0 CHECK (judge_reached IN (0, 1)),
  error_stage TEXT CHECK (
    error_stage IS NULL OR error_stage IN ('scout', 'judge')
  ),
  error_origin TEXT NOT NULL DEFAULT 'current' CHECK (error_origin IN ('current', 'archived')),
  error_message TEXT,
  failure_count INTEGER NOT NULL DEFAULT 0,
  next_retry_at TEXT,
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE vacancy_application_archive_events (
  id TEXT PRIMARY KEY,
  vacancy_id INTEGER NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
  reason_code TEXT NOT NULL,
  reason TEXT NOT NULL,
  application_url TEXT,
  application_url_sha256 TEXT,
  fields_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE vacancy_application_archive_event_notifications (
  archive_event_id TEXT NOT NULL
    REFERENCES vacancy_application_archive_events(id) ON DELETE CASCADE,
  chat_id TEXT NOT NULL,
  sent_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY(archive_event_id, chat_id)
);

CREATE TABLE vacancy_application_archive_notifications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  vacancy_id INTEGER NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
  chat_id TEXT NOT NULL,
  sent_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(vacancy_id, chat_id)
);

CREATE TABLE vacancy_ai_notifications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  vacancy_id INTEGER NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
  chat_id TEXT NOT NULL,
  sent_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(vacancy_id, chat_id)
);

CREATE TABLE application_runtime_lease (
  lease_name TEXT PRIMARY KEY CHECK (lease_name = 'application-runtime'),
  owner_id TEXT NOT NULL,
  lease_epoch INTEGER NOT NULL CHECK (lease_epoch > 0),
  acquired_at TEXT NOT NULL,
  heartbeat_at TEXT NOT NULL,
  expires_at TEXT NOT NULL
);

ALTER TABLE vacancy_application_archive_events ADD COLUMN fallback_contact_metadata_json TEXT;

INSERT INTO vacancies
  (id, channel_id, channel_username, message_id, original_text, post_url, published_at, text_hash, revision_id)
VALUES
  (10, 'demo', 'demo', 1, 'Учебная вакансия A', 'https://example.test/a', '2026-01-01T10:00:00Z', 'demo-a', 'rev-a'),
  (11, 'demo', 'demo', 2, 'Учебная вакансия B', 'https://example.test/b', '2026-01-01T10:00:00Z', 'demo-b', 'rev-b');

INSERT INTO vacancy_ai_results (vacancy_id) VALUES (10);

-- Обратный порядок вставки помогает проверить сортировку при равном времени.
-- У вакансии 11 отсутствует строка результата AI. Её событие очереди не видно.
INSERT INTO vacancy_application_archive_events (id, vacancy_id, reason_code, reason, created_at)
VALUES
  ('evt-002', 10, 'technical_archive', 'Учебное событие 2', '2026-01-02T10:00:00Z'),
  ('evt-001', 10, 'technical_archive', 'Учебное событие 1', '2026-01-02T10:00:00Z'),
  ('evt-000', 11, 'technical_archive', 'Учебное событие без AI', '2026-01-01T10:00:00Z');

COMMIT;
