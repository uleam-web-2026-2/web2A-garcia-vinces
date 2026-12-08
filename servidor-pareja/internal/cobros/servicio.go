package cobros

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/jackc/pgx/v5/pgconn"
)

type Plan struct {
	ID           int64      `json:"id"`
	EventoID     uint       `json:"evento_id"`
	EventoNombre string     `json:"evento_nombre,omitempty"`
	Estado       string     `json:"estado"`
	Total        *int       `json:"total_centavos"`
	MedioPago    string     `json:"medio_pago"`
	Referencia   string     `json:"referencia,omitempty"`
	VenceEn      *time.Time `json:"vence_en,omitempty"`
	AnfitrionID  uint       `json:"-"`
}

type Servicio struct {
	db     *sql.DB
	ahora  func() time.Time
	avisos latent.Avisador
}

var (
	ErrNoEncontrado = errors.New("evento o pago no encontrado")
	ErrVigente      = errors.New("el evento ya tiene un pago pendiente o aprobado")
	ErrResultado    = errors.New("elige un resultado de simulación válido")
	ErrConflicto    = errors.New("el pago ya no se puede confirmar")
	ErrComprobante  = errors.New("el comprobante es obligatorio para confirmar DeUna")
	ErrMedio        = errors.New("elige un medio de pago válido")
)

func vencimientoPendiente(medio string, ahora time.Time) (time.Time, error) {
	var plazo time.Duration
	switch medio {
	case "efectivo":
		plazo = 2 * time.Hour
	case "deuna":
		plazo = 24 * time.Hour
	default:
		return time.Time{}, ErrMedio
	}
	return ahora.UTC().Add(plazo), nil
}

func Nuevo(db *sql.DB) *Servicio { return &Servicio{db: db, ahora: time.Now} }

func (s *Servicio) AvisarCon(avisos latent.Avisador) { s.avisos = avisos }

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
	p := Plan{EventoID: evento, AnfitrionID: usuario, MedioPago: "tarjeta"}
	var estadoEvento string
	if err := tx.QueryRowContext(ctx, `SELECT estado FROM public.eventos
	 WHERE id = $1 AND usuario_id = $2 FOR UPDATE`, evento, usuario).Scan(&estadoEvento); errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	} else if err != nil {
		return Plan{}, err
	} else if estadoEvento != latent.EstadoActivo {
		return Plan{}, ErrConflicto
	}
	if _, err = tx.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'vencido'
 WHERE evento_id = $1 AND estado = 'por_confirmar' AND vence_en <= $2`, evento, s.ahora().UTC()); err != nil {
		return Plan{}, err
	}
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

// SolicitarPendiente registra DeUna o efectivo sin contactar al servicio pagos/.
// DeUna vence a las 24 horas; el efectivo local, a las dos horas.
func (s *Servicio) SolicitarPendiente(ctx context.Context, evento, usuario uint, medio string) (Plan, error) {
	vence, err := vencimientoPendiente(medio, s.ahora())
	if err != nil {
		return Plan{}, err
	}
	var referencia string
	if medio == "deuna" {
		var bytes [12]byte
		if _, err := rand.Read(bytes[:]); err != nil {
			return Plan{}, fmt.Errorf("generar referencia de pago: %w", err)
		}
		referencia = "DU-" + hex.EncodeToString(bytes[:])
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Plan{}, err
	}
	defer tx.Rollback()
	var estadoEvento string
	if err := tx.QueryRowContext(ctx, `SELECT estado FROM public.eventos
	 WHERE id = $1 AND usuario_id = $2 FOR UPDATE`, evento, usuario).Scan(&estadoEvento); errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	} else if err != nil {
		return Plan{}, err
	} else if estadoEvento != latent.EstadoActivo {
		return Plan{}, ErrConflicto
	}
	if _, err = tx.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'vencido'
 WHERE evento_id = $1 AND estado = 'por_confirmar' AND vence_en <= $2`, evento, s.ahora().UTC()); err != nil {
		return Plan{}, err
	}
	var vigentes int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM public.planes_evento
 WHERE evento_id = $1 AND estado IN ('pendiente','por_confirmar','aprobado')`, evento).Scan(&vigentes); err != nil {
		return Plan{}, err
	}
	if vigentes > 0 {
		return Plan{}, ErrVigente
	}
	p := Plan{EventoID: evento, AnfitrionID: usuario, Estado: "por_confirmar", MedioPago: medio, Referencia: referencia, VenceEn: &vence}
	err = tx.QueryRowContext(ctx, `INSERT INTO public.planes_evento
 (evento_id, anfitrion_id, estado, medio_pago, referencia, vence_en, total_centavos)
 SELECT id, usuario_id, $3, $4, nullif($5, ''), $6, 1500
 FROM public.eventos WHERE id = $1 AND usuario_id = $2
 RETURNING id`, evento, usuario, p.Estado, medio, referencia, vence).Scan(&p.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	}
	if err != nil {
		var sqlErr *pgconn.PgError
		if errors.As(err, &sqlErr) && sqlErr.ConstraintName == "plan_evento_vigente" {
			return Plan{}, ErrVigente
		}
		return Plan{}, err
	}
	return p, tx.Commit()
}

// ConfirmarManual aplica la confirmación del rol de negocio. Solo DeUna
// requiere número de comprobante; la confirmación en efectivo no lo pide.
func (s *Servicio) ConfirmarManual(ctx context.Context, evento uint, negocio uint, comprobante string) (Plan, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Plan{}, err
	}
	defer tx.Rollback()
	now := s.ahora().UTC()
	// Bloquear el evento primero mantiene el mismo orden que CancelarEvento y
	// evita aprobar un pago si la cancelación ya está en curso.
	var estadoEvento string
	var anfitrionID uint
	if err := tx.QueryRowContext(ctx, `SELECT estado, usuario_id FROM public.eventos
	 WHERE id = $1 FOR UPDATE`, evento).Scan(&estadoEvento, &anfitrionID); errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	} else if err != nil {
		return Plan{}, err
	}
	if estadoEvento == latent.EstadoCancelado {
		return Plan{}, ErrConflicto
	}
	var p Plan
	err = tx.QueryRowContext(ctx, `SELECT p.id, p.evento_id, p.estado, p.total_centavos,
	 p.medio_pago, coalesce(p.referencia,''), p.vence_en
 FROM public.planes_evento p WHERE p.evento_id = $1 ORDER BY p.id DESC LIMIT 1`, evento).
		Scan(&p.ID, &p.EventoID, &p.Estado, &p.Total, &p.MedioPago, &p.Referencia, &p.VenceEn)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoEncontrado
	}
	if err != nil {
		return Plan{}, err
	}
	p.AnfitrionID = anfitrionID
	if estadoEvento == latent.EstadoCancelado || p.Estado == "cancelado" || p.Estado == "aprobado" {
		return Plan{}, ErrConflicto
	}
	if p.Estado == "vencido" || (p.Estado == "por_confirmar" && p.VenceEn != nil && !p.VenceEn.After(now)) {
		if _, err = tx.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'vencido'
 WHERE id = $1 AND estado = 'por_confirmar'`, p.ID); err != nil {
			return Plan{}, err
		}
		if err = tx.Commit(); err != nil {
			return Plan{}, err
		}
		return Plan{}, ErrConflicto
	}
	if p.Estado != "por_confirmar" || (p.MedioPago != "efectivo" && p.MedioPago != "deuna") {
		return Plan{}, ErrConflicto
	}
	if p.MedioPago == "deuna" && (len(comprobante) < 4 || len(comprobante) > 80) {
		return Plan{}, ErrComprobante
	}
	if p.MedioPago == "efectivo" && comprobante != "" {
		return Plan{}, ErrComprobante
	}
	res, err := tx.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'aprobado',
 comprobante = nullif($2, ''), confirmado_por = $3, confirmado_en = $4
 WHERE id = $1 AND estado = 'por_confirmar' AND vence_en > $4
 AND EXISTS (SELECT 1 FROM public.eventos WHERE id = $5 AND estado <> 'cancelado')`,
		p.ID, comprobante, negocio, now, evento)
	if err != nil {
		return Plan{}, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return Plan{}, ErrConflicto
	}
	p.Estado = "aprobado"
	if err = tx.Commit(); err != nil {
		return Plan{}, err
	}
	if s.avisos != nil {
		s.avisos.Enviar(p.AnfitrionID, latent.Aviso{Tipo: "pago_resuelto", ID: p.EventoID, Estado: p.Estado})
	}
	return p, nil
}

func (s *Servicio) ListarPendientes(ctx context.Context) ([]Plan, error) {
	if err := s.ExpirarPendientes(ctx); err != nil {
		return nil, err
	}
	filas, err := s.db.QueryContext(ctx, `SELECT p.id, p.evento_id, e.nombre, p.estado, p.total_centavos,
 p.medio_pago, coalesce(p.referencia,''), p.vence_en, e.usuario_id
 FROM public.planes_evento p JOIN public.eventos e ON e.id = p.evento_id
 WHERE p.estado = 'por_confirmar' AND p.vence_en > $1 ORDER BY p.vence_en, p.id`, s.ahora().UTC())
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	planes := make([]Plan, 0)
	for filas.Next() {
		var p Plan
		if err := filas.Scan(&p.ID, &p.EventoID, &p.EventoNombre, &p.Estado, &p.Total, &p.MedioPago, &p.Referencia, &p.VenceEn, &p.AnfitrionID); err != nil {
			return nil, err
		}
		planes = append(planes, p)
	}
	return planes, filas.Err()
}

// ExpirarPendientes vence automáticamente las solicitudes manuales caducadas.
func (s *Servicio) ExpirarPendientes(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'vencido'
 WHERE estado = 'por_confirmar' AND vence_en <= $1`, s.ahora().UTC())
	return err
}

func (s *Servicio) Consultar(ctx context.Context, evento, usuario uint) (Plan, error) {
	if _, err := s.db.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'vencido'
 WHERE evento_id = $1 AND estado = 'por_confirmar' AND vence_en <= $2`, evento, s.ahora().UTC()); err != nil {
		return Plan{}, err
	}
	p := Plan{EventoID: evento, AnfitrionID: usuario}
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(p.id, 0), coalesce(p.estado, 'sin_pago'), p.total_centavos,
 coalesce(p.medio_pago,'tarjeta'), coalesce(p.referencia,''), p.vence_en
 FROM public.eventos e
 LEFT JOIN LATERAL (
  SELECT id, estado, total_centavos, medio_pago, referencia, vence_en FROM public.planes_evento
  WHERE evento_id = e.id AND anfitrion_id = e.usuario_id ORDER BY id DESC LIMIT 1
 ) p ON true
 WHERE e.id = $1 AND e.usuario_id = $2`,
		evento, usuario).Scan(&p.ID, &p.Estado, &p.Total, &p.MedioPago, &p.Referencia, &p.VenceEn)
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
	// Serializar frente a la cancelación del evento (que toma este lock antes
	// de actualizar los pagos) evita que un resultado tardío lo reactive.
	var estadoEvento string
	var eventoID uint
	err = tx.QueryRowContext(ctx, `SELECT evento_id FROM public.planes_evento WHERE id = $1`, p.ID).Scan(&eventoID)
	if err == nil {
		err = tx.QueryRowContext(ctx, `SELECT estado FROM public.eventos WHERE id = $1 FOR UPDATE`, eventoID).Scan(&estadoEvento)
	}
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = tx.ExecContext(ctx, `DELETE FROM cola.cobros_resueltos WHERE id = $1`, p.ID); err != nil {
			return Plan{}, 0, err
		}
		return Plan{}, 0, tx.Commit()
	}
	if err != nil {
		return Plan{}, 0, err
	}
	if estadoEvento == latent.EstadoCancelado {
		if _, err = tx.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'cancelado'
	 WHERE id = $1 AND estado = 'pendiente'`, p.ID); err != nil {
			return Plan{}, 0, err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM cola.cobros_resueltos WHERE id = $1`, p.ID); err != nil {
			return Plan{}, 0, err
		}
		return Plan{}, 0, tx.Commit()
	}
	var usuario uint
	err = tx.QueryRowContext(ctx, `UPDATE public.planes_evento SET estado = $2, total_centavos = $3
	WHERE id = $1 AND estado = 'pendiente' AND medio_pago = 'tarjeta'
	RETURNING evento_id, anfitrion_id`, p.ID, p.Estado, p.Total).Scan(&p.EventoID, &usuario)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = tx.ExecContext(ctx, `DELETE FROM cola.cobros_resueltos WHERE id = $1`, p.ID); err != nil {
			return Plan{}, 0, err
		}
		return Plan{}, 0, tx.Commit()
	}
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

// CancelarEvento cambia el evento activo a cancelado y anula sus pagos aún
// pendientes en una sola transacción, para que no exista una ventana de carrera.
func (s *Servicio) CancelarEvento(ctx context.Context, usuario, evento uint) (latent.Evento, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return latent.Evento{}, err
	}
	defer tx.Rollback()
	var e latent.Evento
	err = tx.QueryRowContext(ctx, `UPDATE public.eventos SET estado = 'cancelado'
 WHERE id = $1 AND usuario_id = $2 AND estado = 'activo'
 RETURNING id, nombre, codigo_acceso, disparo_por_invitado, max_invitado, estado, fecha_revelado, usuario_id`,
		evento, usuario).Scan(&e.ID, &e.Nombre, &e.CodigoAcceso, &e.DisparoPorInvitado, &e.MaxInvitado, &e.Estado, &e.FechaRevelado, &e.UsuarioID)
	if errors.Is(err, sql.ErrNoRows) {
		var existe bool
		if e2 := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM public.eventos WHERE id = $1 AND usuario_id = $2)`, evento, usuario).Scan(&existe); e2 != nil {
			return latent.Evento{}, e2
		}
		if !existe {
			return latent.Evento{}, latent.ErrEventoNoEncontrado
		}
		return latent.Evento{}, latent.ErrTransicion
	}
	if err != nil {
		return latent.Evento{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE public.planes_evento SET estado = 'cancelado'
 WHERE evento_id = $1 AND estado IN ('pendiente','por_confirmar')`, evento); err != nil {
		return latent.Evento{}, err
	}
	return e, tx.Commit()
}
