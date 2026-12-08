package cobros

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
)

type criterioDB struct {
	eventoEstado  string
	planEstado    string
	medio         string
	referencia    string
	comprobante   string
	vence         time.Time
	confirmadoPor int64
}

type criterioDriver struct{ db *criterioDB }
type criterioConn struct{ db *criterioDB }
type criterioTx struct{}
type criterioRows struct {
	columns []string
	values  []driver.Value
	done    bool
}

var criterioDBID atomic.Uint64

type avisoPagoCriterio struct {
	usuario uint
	aviso   latent.Aviso
	cuenta  int
}

func (a *avisoPagoCriterio) Enviar(usuario uint, aviso latent.Aviso) {
	a.usuario, a.aviso, a.cuenta = usuario, aviso, a.cuenta+1
}
func (*avisoPagoCriterio) EventoCreado(uint, latent.Aviso) {}

func (d criterioDriver) Open(string) (driver.Conn, error) { return criterioConn{d.db}, nil }
func (c criterioConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare inesperado")
}
func (c criterioConn) Close() error              { return nil }
func (c criterioConn) Begin() (driver.Tx, error) { return criterioTx{}, nil }
func (c criterioConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return criterioTx{}, nil
}
func (criterioTx) Commit() error   { return nil }
func (criterioTx) Rollback() error { return nil }

func (c criterioConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "UPDATE public.eventos SET estado = 'cancelado'"):
		if c.db.eventoEstado != "activo" || int64(args[0].Value.(int64)) != 12 {
			return &criterioRows{columns: []string{"id"}}, nil
		}
		c.db.eventoEstado = "cancelado"
		return &criterioRows{columns: []string{"id", "nombre", "codigo_acceso", "disparo_por_invitado", "max_invitado", "estado", "fecha_revelado", "usuario_id"}, values: []driver.Value{int64(12), "Fiesta", "EVT-AAAAAA", int64(3), int64(10), "cancelado", nil, int64(4)}}, nil
	case strings.Contains(query, "SELECT estado FROM public.eventos"):
		return &criterioRows{columns: []string{"estado"}, values: []driver.Value{c.db.eventoEstado}}, nil
	case strings.Contains(query, "SELECT count(*) FROM public.planes_evento"):
		var vigentes int64
		if c.db.planEstado == "aprobado" {
			vigentes = 1
		}
		return &criterioRows{columns: []string{"count"}, values: []driver.Value{vigentes}}, nil
	case strings.Contains(query, "SELECT estado, usuario_id FROM public.eventos"):
		return &criterioRows{columns: []string{"estado", "usuario_id"}, values: []driver.Value{c.db.eventoEstado, int64(4)}}, nil
	case strings.Contains(query, "SELECT p.id, p.evento_id, p.estado, p.total_centavos"):
		return &criterioRows{columns: []string{"id", "evento_id", "estado", "total_centavos", "medio_pago", "referencia", "vence_en"}, values: []driver.Value{int64(3), int64(12), c.db.planEstado, int64(1500), c.db.medio, c.db.referencia, c.db.vence}}, nil
	default:
		return nil, fmt.Errorf("consulta de prueba no contemplada: %s", query)
	}
}

func (c criterioConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	switch {
	case strings.Contains(query, "SET estado = 'cancelado'") && strings.Contains(query, "public.planes_evento"):
		if c.db.planEstado == "pendiente" || c.db.planEstado == "por_confirmar" {
			c.db.planEstado = "cancelado"
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.Contains(query, "SET estado = 'vencido'"):
		if c.db.planEstado == "por_confirmar" && (len(args) == 1 || len(args) > 1 && !c.db.vence.After(args[1].Value.(time.Time))) {
			c.db.planEstado = "vencido"
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.Contains(query, "SET estado = 'aprobado'"):
		now := args[3].Value.(time.Time)
		if c.db.planEstado != "por_confirmar" || !c.db.vence.After(now) || c.db.eventoEstado == "cancelado" {
			return driver.RowsAffected(0), nil
		}
		c.db.planEstado = "aprobado"
		c.db.comprobante = args[1].Value.(string)
		c.db.confirmadoPor = args[2].Value.(int64)
		return driver.RowsAffected(1), nil
	default:
		return nil, fmt.Errorf("ejecución de prueba no contemplada: %s", query)
	}
}

func (r *criterioRows) Columns() []string { return r.columns }
func (r *criterioRows) Close() error      { return nil }
func (r *criterioRows) Next(dest []driver.Value) error {
	if r.done || len(r.values) == 0 {
		return io.EOF
	}
	copy(dest, r.values)
	r.done = true
	return nil
}

func nuevoServicioCriterio(t *testing.T, state *criterioDB, ahora time.Time) *Servicio {
	t.Helper()
	nombre := fmt.Sprintf("cobros_criterio_%d", criterioDBID.Add(1))
	sql.Register(nombre, criterioDriver{db: state})
	db, err := sql.Open(nombre, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Servicio{db: db, ahora: func() time.Time { return ahora }}
}

func TestCriterio8ConfirmaDeUnaConComprobanteSoloUnaVez(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	db := &criterioDB{eventoEstado: "activo", planEstado: "por_confirmar", medio: "deuna", referencia: "DU-TEST", vence: ahora.Add(24 * time.Hour)}
	servicio := nuevoServicioCriterio(t, db, ahora)
	avisos := &avisoPagoCriterio{}
	servicio.AvisarCon(avisos)

	if _, err := servicio.ConfirmarManual(context.Background(), 12, 91, ""); !errors.Is(err, ErrComprobante) {
		t.Fatalf("DeUna debía exigir comprobante; error=%v", err)
	}
	plan, err := servicio.ConfirmarManual(context.Background(), 12, 91, "REF-1234")
	if err != nil || plan.Estado != "aprobado" || db.comprobante != "REF-1234" || db.confirmadoPor != 91 {
		t.Fatalf("confirmación DeUna incorrecta: plan=%+v error=%v", plan, err)
	}
	if avisos.cuenta != 1 || avisos.usuario != 4 || avisos.aviso != (latent.Aviso{Tipo: "pago_resuelto", ID: 12, Estado: "aprobado"}) {
		t.Fatalf("la confirmación no notificó al anfitrión: %+v", avisos)
	}
	if _, err = servicio.ConfirmarManual(context.Background(), 12, 91, "REF-1234"); !errors.Is(err, ErrConflicto) {
		t.Fatalf("una segunda confirmación debía responder conflicto; error=%v", err)
	}
}

func TestCriterio8EfectivoSeConfirmaSinComprobante(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	db := &criterioDB{eventoEstado: "activo", planEstado: "por_confirmar", medio: "efectivo", vence: ahora.Add(2 * time.Hour)}
	servicio := nuevoServicioCriterio(t, db, ahora)
	plan, err := servicio.ConfirmarManual(context.Background(), 12, 91, "")
	if err != nil || plan.Estado != "aprobado" {
		t.Fatalf("el efectivo no se confirmó sin comprobante: plan=%+v error=%v", plan, err)
	}
}

func TestCriterio8PlazosDeVencimientoSinEsperar(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 18, 0, 0, 0, time.FixedZone("UTC-5", -5*60*60))
	for _, caso := range []struct {
		medio string
		plazo time.Duration
	}{{"efectivo", 2 * time.Hour}, {"deuna", 24 * time.Hour}} {
		t.Run(caso.medio, func(t *testing.T) {
			vence, err := vencimientoPendiente(caso.medio, ahora)
			if err != nil || !vence.Equal(ahora.UTC().Add(caso.plazo)) {
				t.Fatalf("plazo incorrecto para %s: vencimiento=%s error=%v", caso.medio, vence, err)
			}
		})
	}
	if _, err := vencimientoPendiente("crypto", ahora); !errors.Is(err, ErrMedio) {
		t.Fatalf("se aceptó medio de pago inesperado: %v", err)
	}
}

func TestCriterio8PagoManualVencidoNoSeConfirma(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	db := &criterioDB{eventoEstado: "activo", planEstado: "por_confirmar", medio: "efectivo", vence: ahora}
	servicio := nuevoServicioCriterio(t, db, ahora)

	if _, err := servicio.ConfirmarManual(context.Background(), 12, 91, ""); !errors.Is(err, ErrConflicto) {
		t.Fatalf("un pago vencido debía responder conflicto; error=%v", err)
	}
	if db.planEstado != "vencido" {
		t.Fatalf("el pago vencido quedó en estado %q", db.planEstado)
	}
}

func TestCriterio9CancelacionAnulaPagoPendienteYBloqueaConfirmacionTardia(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	db := &criterioDB{eventoEstado: "activo", planEstado: "por_confirmar", medio: "deuna", vence: ahora.Add(24 * time.Hour)}
	servicio := nuevoServicioCriterio(t, db, ahora)

	evento, err := servicio.CancelarEvento(context.Background(), 4, 12)
	if err != nil || evento.Estado != "cancelado" || db.planEstado != "cancelado" {
		t.Fatalf("cancelación no fue atómica: evento=%+v pago=%q error=%v", evento, db.planEstado, err)
	}
	if _, err = servicio.ConfirmarManual(context.Background(), 12, 91, "REF-1234"); !errors.Is(err, ErrConflicto) {
		t.Fatalf("la confirmación tardía debía responder conflicto; error=%v", err)
	}
}

func TestCriterio4RechazaOtroPagoSiYaFueAprobado(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	for _, anterior := range []string{"tarjeta", "deuna", "efectivo"} {
		t.Run(anterior, func(t *testing.T) {
			db := &criterioDB{eventoEstado: "activo", planEstado: "aprobado", medio: anterior}
			servicio := nuevoServicioCriterio(t, db, ahora)
			for _, medio := range []string{"deuna", "efectivo"} {
				if _, err := servicio.SolicitarPendiente(context.Background(), 12, 4, medio); !errors.Is(err, ErrVigente) {
					t.Fatalf("nuevo pago %s: se esperaba ErrVigente, resultado=%v", medio, err)
				}
			}
		})
	}
}

func TestCriterio5DeUnaVenceTras24Horas(t *testing.T) {
	inicio := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	vence, err := vencimientoPendiente("deuna", inicio)
	if err != nil || vence.Sub(inicio) != 24*time.Hour {
		t.Fatalf("vencimiento inesperado: %v, error=%v", vence, err)
	}
	db := &criterioDB{eventoEstado: "activo", planEstado: "por_confirmar", medio: "deuna", vence: vence}
	servicio := nuevoServicioCriterio(t, db, inicio.Add(24*time.Hour))
	if _, err := servicio.ConfirmarManual(context.Background(), 12, 91, "REF-1234"); !errors.Is(err, ErrConflicto) {
		t.Fatalf("se esperaba un conflicto al vencer: %v", err)
	}
	if db.planEstado != "vencido" {
		t.Fatalf("estado después del vencimiento: %q", db.planEstado)
	}
}
