package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"osonline/internal/domain"
)

const userCols = `u.id, u.org_id, o.name, u.name, u.email, u.role, o.is_demo, u.created_at`

func scanUser(row interface{ Scan(...any) error }, extra ...any) (domain.User, error) {
	var u domain.User
	dest := append([]any{&u.ID, &u.OrgID, &u.OrgName, &u.Name, &u.Email, &u.Role, &u.IsDemo, &u.CreatedAt}, extra...)
	err := row.Scan(dest...)
	return u, err
}

// CreateOrganization cria a empresa e o usuário dono numa única transação.
func (s *Store) CreateOrganization(ctx context.Context, orgName, name, email, passwordHash string, isDemo bool) (domain.User, error) {
	var u domain.User
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var orgID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO organizations (name, is_demo) VALUES ($1, $2) RETURNING id`, orgName, isDemo).Scan(&orgID); err != nil {
			return err
		}
		var userID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO users (org_id, name, email, password_hash) VALUES ($1, $2, $3, $4) RETURNING id`,
			orgID, name, strings.ToLower(email), passwordHash).Scan(&userID); err != nil {
			if isUniqueViolation(err) {
				return domain.ErrConflict
			}
			return err
		}
		var err error
		u, err = scanUser(tx.QueryRowContext(ctx,
			`SELECT `+userCols+` FROM users u JOIN organizations o ON o.id = u.org_id WHERE u.id = $1`, userID))
		return err
	})
	return u, err
}

// UserByEmail devolve o usuário e o hash da senha (usado só no login).
func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var hash string
	u, err := scanUser(s.db.QueryRowContext(ctx,
		`SELECT `+userCols+`, u.password_hash FROM users u JOIN organizations o ON o.id = u.org_id
		 WHERE lower(u.email) = lower($1)`, email), &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return u, "", domain.ErrNotFound
	}
	return u, hash, err
}

func (s *Store) UserByID(ctx context.Context, orgID, userID string) (domain.User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx,
		`SELECT `+userCols+` FROM users u JOIN organizations o ON o.id = u.org_id
		 WHERE u.id = $1 AND u.org_id = $2`, userID, orgID))
	if errors.Is(err, sql.ErrNoRows) || isInvalidUUID(err) {
		return u, domain.ErrNotFound
	}
	return u, err
}

// PasswordHash devolve o hash da senha do usuário (usado para confirmar ações sensíveis).
func (s *Store) PasswordHash(ctx context.Context, orgID, userID string) (string, error) {
	var hash string
	err := s.db.QueryRowContext(ctx,
		`SELECT password_hash FROM users WHERE id = $1 AND org_id = $2`, userID, orgID).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) || isInvalidUUID(err) {
		return "", domain.ErrNotFound
	}
	return hash, err
}

// DeleteOrganization apaga a empresa e, em cascata, usuários, clientes, ordens e histórico
// (LGPD, RNF08). Não há "lixeira": a exclusão é definitiva.
func (s *Store) DeleteOrganization(ctx context.Context, orgID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM organizations WHERE id = $1`, orgID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
