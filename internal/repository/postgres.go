package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/example/ssh-script-manager/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewPostgres(ctx context.Context, dsn string) (*Repository, error) {
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Repository{db: db}, nil
}

func (r *Repository) Close() { r.db.Close() }

func (r *Repository) Migrate(ctx context.Context) error {
	const q = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS machines (
    id UUID PRIMARY KEY,
    host TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE IF NOT EXISTS scripts (
    id UUID PRIMARY KEY,
    machine_id UUID NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    path TEXT NOT NULL UNIQUE,
    template TEXT NOT NULL,
    username TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    script_id UUID NOT NULL REFERENCES scripts(id) ON DELETE CASCADE,
    username TEXT NOT NULL,
    action TEXT NOT NULL CHECK (action IN ('open', 'execute')),
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_events_script_id ON events(script_id);
CREATE INDEX IF NOT EXISTS idx_events_occurred_at ON events(occurred_at);
`
	_, err := r.db.Exec(ctx, q)
	return err
}

func (r *Repository) GetOrCreateMachine(ctx context.Context, host, username string) (domain.Machine, error) {
	var m domain.Machine
	err := r.db.QueryRow(ctx, `
		INSERT INTO machines (id, host, username, created_at, updated_at)
		VALUES ($1, $2, $3, now(), now())
		ON CONFLICT (host) DO UPDATE SET username = EXCLUDED.username, updated_at = now()
		RETURNING id, host, username, created_at, updated_at
	`, uuid.New(), host, username).Scan(&m.ID, &m.Host, &m.User, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *Repository) CreateScript(ctx context.Context, s domain.Script) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO scripts (id, machine_id, name, path, template, username, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, s.ID, s.MachineID, s.Name, s.Path, s.Template, s.User, s.CreatedAt)
	return err
}

func (r *Repository) FindScriptByPath(ctx context.Context, path string) (domain.Script, error) {
	var s domain.Script
	err := r.db.QueryRow(ctx, `
		SELECT id, machine_id, name, path, template, username, created_at
		FROM scripts WHERE path = $1
	`, path).Scan(&s.ID, &s.MachineID, &s.Name, &s.Path, &s.Template, &s.User, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Script{}, fmt.Errorf("script %q not found", path)
	}
	return s, err
}

func (r *Repository) CreateEvent(ctx context.Context, e domain.Event) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO events (id, script_id, username, action, occurred_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, e.ID, e.ScriptID, e.User, e.Action, e.OccurredAt, e.CreatedAt)
	return err
}

