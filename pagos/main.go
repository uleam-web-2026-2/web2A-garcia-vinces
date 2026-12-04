package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type solicitud struct {
	id             int64
	intento, cupon string
	monto          int
}
type resultado struct {
	estado string
	total  int
}

type almacen interface {
	guardarUnaVez(context.Context, int64, resultado) (resultado, error)
}

func procesar(ctx context.Context, a almacen, s solicitud) (resultado, error) {
	disponible := resultado{estado: "aprobado", total: s.monto}
	if s.intento == "rechazar" {
		disponible = resultado{estado: "rechazado"}
	} else if s.cupon == "LATENT10" {
		disponible.total -= disponible.total / 10
	}
	return a.guardarUnaVez(ctx, s.id, disponible)
}

type transaccion struct{ tx *sql.Tx }

func (t transaccion) guardarUnaVez(ctx context.Context, id int64, r resultado) (resultado, error) {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO pagos.cobros (solicitud_id, estado, total_centavos)
 VALUES ($1, $2, $3) ON CONFLICT (solicitud_id) DO NOTHING`, id, r.estado, r.total)
	if err != nil {
		return resultado{}, err
	}
	err = t.tx.QueryRowContext(ctx, `SELECT estado, total_centavos FROM pagos.cobros WHERE solicitud_id = $1`, id).Scan(&r.estado, &r.total)
	return r, err
}

func atender(ctx context.Context, db *sql.DB) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var s solicitud
	err = tx.QueryRowContext(ctx, `SELECT id, intento, cupon, monto_centavos
 FROM cola.cobros_solicitados ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&s.id, &s.intento, &s.cupon, &s.monto)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	r, err := procesar(ctx, transaccion{tx}, s)
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cola.cobros_resueltos (id, estado, total_centavos)
 VALUES ($1, $2, $3) ON CONFLICT (id) DO NOTHING`, s.id, r.estado, r.total)
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM cola.cobros_solicitados WHERE id = $1`, s.id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil || os.Getenv("DATABASE_URL") == "" {
		slog.Error("no se pudo configurar PostgreSQL")
		os.Exit(1)
	}
	defer db.Close()
	go func() {
		reloj := time.NewTicker(time.Second)
		defer reloj.Stop()
		for range reloj.C {
			for i := 0; i < 20; i++ {
				ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
				encontrado, err := atender(ctx, db)
				cancelar()
				if err != nil {
					slog.Error("no se pudo procesar el mensaje de cobro")
				}
				if !encontrado || err != nil {
					break
				}
			}
		}
	}()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancelar()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "base no disponible", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8091"
	}
	servidor := &http.Server{Addr: ":" + puerto, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	slog.Info("pagos iniciado", "puerto", puerto)
	if err := servidor.ListenAndServe(); err != nil {
		slog.Error("detenido el servidor de pagos")
		os.Exit(1)
	}
}
