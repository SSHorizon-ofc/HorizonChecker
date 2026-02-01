package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/domain"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/ports"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type SQLiteEndpointRepository struct {
	db *sql.DB
}

func NewSQLiteEndpointRepository() (ports.EndpointRepository, error) {
	dbPath := "./horizon.db"
	if os.Geteuid() == 0 {
		dbPath = "/root/horizon.db"
	}

	absPath, err := filepath.Abs(dbPath)
	if err == nil {
		dbPath = absPath
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS endpoints (
		id TEXT PRIMARY KEY,
		owner TEXT
	)`)
	if err != nil {
		return nil, err
	}

	return &SQLiteEndpointRepository{db: db}, nil
}

func (r *SQLiteEndpointRepository) Save(ctx context.Context, endpoint *domain.Endpoint) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO endpoints (id, owner) VALUES (?, ?)", endpoint.ID, endpoint.Owner)
	return err
}

func (r *SQLiteEndpointRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM endpoints WHERE id = ?", id)
	return err
}

func (r *SQLiteEndpointRepository) DeleteByOwner(ctx context.Context, owner string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM endpoints WHERE owner = ?", owner)
	return err
}

func (r *SQLiteEndpointRepository) ListByOwner(ctx context.Context, owner string) ([]*domain.Endpoint, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, owner FROM endpoints WHERE owner = ?", owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endpoints []*domain.Endpoint
	for rows.Next() {
		ep := &domain.Endpoint{}
		if err := rows.Scan(&ep.ID, &ep.Owner); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, ep)
	}
	return endpoints, nil
}

func (r *SQLiteEndpointRepository) ListAll(ctx context.Context) ([]*domain.Endpoint, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, owner FROM endpoints")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endpoints []*domain.Endpoint
	for rows.Next() {
		ep := &domain.Endpoint{}
		if err := rows.Scan(&ep.ID, &ep.Owner); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, ep)
	}
	return endpoints, nil
}

func (r *SQLiteEndpointRepository) CountByOwner(ctx context.Context, owner string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM endpoints WHERE owner = ?", owner).Scan(&count)
	return count, err
}
