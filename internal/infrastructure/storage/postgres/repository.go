package postgres

import (
	"database/sql"

	"main/ozon_fintech/internal/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Save(l *domain.Link) error {
	_, err := r.db.Exec(`
		INSERT INTO links(original, short)
		VALUES ($1, $2)
		ON CONFLICT (original) DO NOTHING
	`,
		l.LinkOrigBody,
		l.LinkShortBody,
	)

	return err
}

func (r *Repository) FindByShort(short string) (*domain.Link, error) {
	row := r.db.QueryRow(`
		SELECT original, short
		FROM links
		WHERE short = $1
	`, short)

	var o, s string

	err := row.Scan(&o, &s)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return domain.NewLink(o, s)
}

func (r *Repository) FindByOriginal(orig string) (*domain.Link, error) {
	row := r.db.QueryRow(`
		SELECT original, short
		FROM links
		WHERE original = $1
	`, orig)

	var o, s string

	err := row.Scan(&o, &s)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return domain.NewLink(o, s)
}
