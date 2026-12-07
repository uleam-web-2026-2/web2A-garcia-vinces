package cobros

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type Plan struct {
	ID       int64  `json:"id"`
	EventoID uint   `json:"evento_id"`
	Estado   string `json:"estado"`
	Total    *int   `json:"total_centavos"`
}

type Servicio struct{ db *sql.DB }

var (
	ErrNoEncontrado = errors.New("evento o pago no encontrado")
	ErrVigente      = errors.New("el evento ya tiene un pago pendiente o aprobado")
	ErrResultado    = errors.New("elige un resultado de simulación válido")
)

func Nuevo(db *sql.DB) *Servicio { return &Servicio{db: db} }

func (s *Servicio) Solicitar(ctx context.Context, evento, usuario uint, resultado, cupon string) (Plan, error) {
	var intento string
	switch resultado {
	case "aprobada":
		intento = "aprobar"
	case "rechazada", "fondos_insuficientes":
		intento = "rechazar"
	default:
		return Plan{}, ErrResultado
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Plan{}, err
	}
	defer tx.Rollback()
	p := Plan{EventoID: evento}
	err = tx.QueryRowContext(ctx, `INSERT INTO public.planes_evento (evento_id, anfitrion_id)
 SELECT id, usuario_id FROM public.eventos WHERE id = $1 AND usuario_id = $2
 RETURNING id, estado`, evento, usuario).Scan(&p.ID, &p.Estado)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	}
	var sqlErr *pgconn.PgError
	if errors.As(err, &sqlErr) && sqlErr.ConstraintName == "plan_evento_vigente" {
		return Plan{}, ErrVigente
	}
	if err != nil {
		return Plan{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cola.cobros_solicitados (id, intento, cupon, monto_centavos)
 VALUES ($1, $2, $3, $4)`, p.ID, intento, cupon, 1500)
	if err != nil {
		return Plan{}, err
	}
	return p, tx.Commit()
}

func (s *Servicio) Consultar(ctx context.Context, evento, usuario uint) (Plan, error) {
	p := Plan{EventoID: evento}
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(p.id, 0), coalesce(p.estado, 'sin_pago'), p.total_centavos
 FROM public.eventos e
 LEFT JOIN LATERAL (
  SELECT id, estado, total_centavos FROM public.planes_evento
  WHERE evento_id = e.id AND anfitrion_id = e.usuario_id ORDER BY id DESC LIMIT 1
 ) p ON true
 WHERE e.id = $1 AND e.usuario_id = $2`,
		evento, usuario).Scan(&p.ID, &p.Estado, &p.Total)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	}
	return p, err
}

func (s *Servicio) AplicarResultado(ctx context.Context) (Plan, uint, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Plan{}, 0, err
	}
	defer tx.Rollback()
	var p Plan
	err = tx.QueryRowContext(ctx, `SELECT id, estado, total_centavos
 FROM cola.cobros_resueltos ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&p.ID, &p.Estado, &p.Total)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, 0, nil
	}
	if err != nil {
		return Plan{}, 0, err
	}
	var usuario uint
	err = tx.QueryRowContext(ctx, `UPDATE public.planes_evento SET estado = $2, total_centavos = $3
 WHERE id = $1 RETURNING evento_id, anfitrion_id`, p.ID, p.Estado, p.Total).Scan(&p.EventoID, &usuario)
	if err != nil {
		return Plan{}, 0, fmt.Errorf("aplicar cobro: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM cola.cobros_resueltos WHERE id = $1`, p.ID); err != nil {
		return Plan{}, 0, err
	}
	if p.Estado == "aprobado" && p.Total != nil && *p.Total < 1500 {
		if _, err = tx.ExecContext(ctx, `UPDATE public.embudo SET operacion_en = now()
 WHERE usuario_id = $1 AND operacion_en IS NULL`, usuario); err != nil {
			return Plan{}, 0, err
		}
	}
	return p, usuario, tx.Commit()
}
