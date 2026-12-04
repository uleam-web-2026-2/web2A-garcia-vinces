package altas

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var ErrDatos = errors.New("usa un usuario de 3 a 40 caracteres y una contraseña de 12 a 72 bytes")
var ErrNombre = errors.New("ese nombre de usuario ya existe")

type Servicio struct{ db *sql.DB }

func Nuevo(db *sql.DB) *Servicio { return &Servicio{db} }

func (s *Servicio) Llegada(ctx context.Context, visita, origen string) error {
	if len(visita) != 36 || len(origen) == 0 || len(origen) > 40 ||
		strings.ContainsFunc(origen, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' }) {
		return ErrDatos
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO public.embudo (visita, origen) VALUES ($1, $2) ON CONFLICT DO NOTHING`, visita, origen)
	return err
}

func (s *Servicio) Registrar(ctx context.Context, usuario, clave, visita string) error {
	usuario = strings.TrimSpace(usuario)
	if len(usuario) < 3 || len(usuario) > 40 || len(clave) < 12 || len(clave) > 72 {
		return ErrDatos
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id uint
	err = tx.QueryRowContext(ctx, `INSERT INTO public.cuentas (nombre, rol, clave_hash) VALUES ($1, 'anfitrion', $2)
 RETURNING id`, usuario, string(hash)).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrNombre
	}
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO public.usuarios (id, nombre, rol) VALUES ($1, $2, 'anfitrion')`, id, usuario); err != nil {
		return err
	}
	if len(visita) == 36 {
		if _, err = tx.ExecContext(ctx, `UPDATE public.embudo SET usuario_id = $1, registro_en = now()
   WHERE visita = $2 AND usuario_id IS NULL`, id, visita); err != nil {
			return err
		}
	}
	return tx.Commit()
}
