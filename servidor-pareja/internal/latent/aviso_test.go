package latent

import (
	"context"
	"errors"
	"testing"
)

type repoAviso struct {
	RepositorioEventos
	evento Evento
	err    error
}

func (r *repoAviso) Buscar(context.Context, uint) (Evento, error) {
	return r.evento, nil
}

func (r *repoAviso) Guardar(_ context.Context, e *Evento) error {
	if r.err != nil {
		return r.err
	}
	r.evento = *e
	return nil
}

type avisadorFunc func(uint, Aviso)

func (f avisadorFunc) Enviar(id uint, aviso Aviso) { f(id, aviso) }

func (avisadorFunc) EventoCreado(uint, Aviso) {}

func TestCambiarEstadoAvisaAlPropietario(t *testing.T) {
	repo := &repoAviso{evento: Evento{ID: 7, UsuarioID: 42, Estado: EstadoCreado}}
	servicio := NuevoServicioEventos(repo)
	recibidos := 0
	servicio.AvisarCon(avisadorFunc(func(id uint, aviso Aviso) {
		recibidos++
		esperado := Aviso{Tipo: "estado_cambiado", ID: 7, Estado: EstadoActivo}
		if id != 42 || aviso != esperado || repo.evento.Estado != EstadoActivo {
			t.Fatalf("destino=%d aviso=%+v estado guardado=%s", id, aviso, repo.evento.Estado)
		}
	}))
	if _, err := servicio.CambiarEstado(context.Background(), 42, 7, EstadoActivo); err != nil {
		t.Fatal(err)
	}
	if recibidos != 1 {
		t.Fatalf("se esperaba un aviso, llegaron %d", recibidos)
	}
}

func TestCambioFallidoNoAvisa(t *testing.T) {
	fallo := errors.New("falló la escritura")
	repo := &repoAviso{evento: Evento{ID: 7, UsuarioID: 42, Estado: EstadoCreado}, err: fallo}
	servicio := NuevoServicioEventos(repo)
	servicio.AvisarCon(avisadorFunc(func(uint, Aviso) { t.Fatal("un cambio fallido emitió un aviso") }))
	if _, err := servicio.CambiarEstado(context.Background(), 42, 7, EstadoFinalizado); !errors.Is(err, ErrTransicion) {
		t.Fatalf("se esperaba una transición prohibida, llegó %v", err)
	}
	if _, err := servicio.CambiarEstado(context.Background(), 42, 7, EstadoActivo); !errors.Is(err, fallo) {
		t.Fatalf("se esperaba el error de escritura, llegó %v", err)
	}
}
