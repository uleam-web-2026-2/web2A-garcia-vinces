package transporte

import (
	"context"
	"testing"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
)

type repositorioReto struct {
	latent.RepositorioEventos
}

func (repositorioReto) Crear(_ context.Context, evento *latent.Evento) error {
	evento.ID = 17
	return nil
}

func TestRetoAvisaALosOtrosAnfitriones(t *testing.T) {
	a, url := servidorAvisos(t)
	primero := conectarPrueba(t, a, url, 1, sesion.RolAnfitrion)
	segundo := conectarPrueba(t, a, url, 2, sesion.RolAnfitrion)
	invitado := conectarPrueba(t, a, url, 1, sesion.RolInvitado)
	creador := conectarPrueba(t, a, url, 3, sesion.RolAnfitrion)
	servicio := latent.NuevoServicioEventos(repositorioReto{})
	servicio.AvisarCon(a)

	evento, err := servicio.Crear(context.Background(), 3, latent.EventoNuevo{
		Nombre: "Fiesta de Latent", MaxInvitado: 5, DisparoPorInvitado: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	esperado := latent.Aviso{Tipo: "evento_nuevo", ID: evento.ID, Estado: latent.EstadoCreado}
	esperarAviso(t, primero, esperado)
	esperarAviso(t, segundo, esperado)
	esperarSilencio(t, invitado)
	esperarSilencio(t, creador)
}
