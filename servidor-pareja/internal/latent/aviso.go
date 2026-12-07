package latent

import "context"

// Aviso contiene los datos que el cliente necesita para actualizar su vista.
type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado"`
}

type Avisador interface {
	Enviar(usuarioID uint, aviso Aviso)
	EventoCreado(creadorID uint, aviso Aviso)
}

// AvisarCon configura el destino antes de registrar las rutas.
func (s *ServicioEventos) AvisarCon(avisos Avisador) {
	s.avisos = avisos
}

// ConCanceladorPago permite coordinar en una transacción el evento y sus
// pagos pendientes cuando se solicita cancelar.
func (s *ServicioEventos) ConCanceladorPago(cancelar func(context.Context, uint, uint) (Evento, error)) {
	s.cancelarConPagos = cancelar
}

// NotificarFotoSubida avisa al anfitrión del evento después de persistir una
// foto. El aviso no incluye datos ni la URL privada de la imagen.
func (s *ServicioEventos) NotificarFotoSubida(ctx context.Context, eventoID uint) error {
	evento, err := s.repo.Buscar(ctx, eventoID)
	if err != nil {
		return err
	}
	if s.avisos != nil {
		s.avisos.Enviar(evento.UsuarioID, Aviso{Tipo: "foto_subida", ID: evento.ID, Estado: evento.Estado})
	}
	return nil
}
