package latent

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
