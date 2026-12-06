package transporte

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/go-chi/chi/v5"
)

type EventosHTTP struct {
	album   latent.RepositorioAlbum
	Tokens  *sesion.Tokens
	Eventos *latent.ServicioEventos
	Fotos   *latent.ServicioFotos
}

var rePin = regexp.MustCompile(`^\d{4}$`)

func leerID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || n <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id debe ser un numero positivo")
		return 0, false
	}
	return uint(n), true
}

// POST /eventos
func (m *EventosHTTP) crearEvento(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r) // el guardia ya comprobó el token y el rol
	var in EventoEntrada
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es un JSON válido")
		return
	}
	ev, err := m.Eventos.Crear(r.Context(), ses.UsuarioID, in.comoNuevo())
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, nuevaEventoSalida(ev))
}

func (m *EventosHTTP) responderErrorEvento(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, latent.ErrEventoInvalido):
		respuesta.Error(w, http.StatusBadRequest, "evento_invalido", err.Error())
	case errors.Is(err, latent.ErrEventoNoEncontrado):
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", err.Error())
	case errors.Is(err, latent.ErrEventoAjeno):
		respuesta.Error(w, http.StatusForbidden, "no_es_tuyo", err.Error())
	case errors.Is(err, latent.ErrTransicion):
		respuesta.Error(w, http.StatusUnprocessableEntity, "transicion_prohibida", err.Error())
	case errors.Is(err, latent.ErrEventoBloqueado), errors.Is(err, latent.ErrEventoConDatos):
		respuesta.Error(w, http.StatusConflict, "evento_bloqueado", err.Error())
	default:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo completar la operación")
	}
}

// POST /eventos/unirse
func (m *EventosHTTP) unirse(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CodigoAcceso string `json:"codigo_acceso"`
		Nombre       string `json:"nombre"`
		Pin          string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es un JSON válido")
		return
	}
	in.Nombre = strings.TrimSpace(in.Nombre)
	if in.Nombre == "" || !rePin.MatchString(in.Pin) {
		respuesta.Error(w, http.StatusBadRequest, "datos_invalidos", "Nombre obligatorio y pin de 4 dígitos")
		return
	}

	inv, err := m.album.Unir(r.Context(), in.CodigoAcceso, in.Nombre, in.Pin)
	if err != nil {
		switch {
		case errors.Is(err, latent.ErrCodigoAcceso):
			respuesta.Error(w, http.StatusNotFound, "codigo_inexistente", err.Error())
		case errors.Is(err, latent.ErrEventoCerrado):
			respuesta.Error(w, http.StatusConflict, "evento_cerrado", err.Error())
		case errors.Is(err, latent.ErrPinIncorrecto):
			respuesta.Error(w, http.StatusUnauthorized, "pin_incorrecto", err.Error())
		case errors.Is(err, latent.ErrEventoLleno):
			respuesta.Error(w, http.StatusConflict, "evento_lleno", err.Error())
		default:
			respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo registrar al invitado")
		}
		return
	}

	token := ""
	if m.Tokens != nil {
		var err error
		token, err = m.Tokens.EmitirInvitado(inv.ID, inv.EventoID, inv.Nombre)
		if err != nil {
			respuesta.Error(w, http.StatusInternalServerError, "error_token", "No se pudo crear la sesión del invitado")
			return
		}
	}
	respuesta.Exito(w, http.StatusOK, map[string]any{"invitado": inv, "token": token})
}

// POST /fotos
func (m *EventosHTTP) crearFoto(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r)
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	var in struct {
		UUID       string `json:"uuid"`
		URLArchivo string `json:"url_archivo"`
		InvitadoID uint   `json:"invitado_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		var limite *http.MaxBytesError
		if errors.As(err, &limite) {
			respuesta.Error(w, http.StatusRequestEntityTooLarge, "foto_muy_grande", "La petición supera el límite de 5 MiB")
			return
		}
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es un JSON válido")
		return
	}
	if in.UUID == "" || len(in.UUID) > 80 || !archivoImagenPermitido(in.URLArchivo) || in.InvitadoID == 0 {
		respuesta.Error(w, http.StatusBadRequest, "datos_invalidos", "uuid, url_archivo e invitado_id son obligatorios")
		return
	}
	if ses.InvitadoID == 0 || ses.InvitadoID != in.InvitadoID {
		respuesta.Error(w, http.StatusForbidden, "invitado_no_coincide", "La sesión no pertenece a este invitado")
		return
	}

	// Reintento del celular con el mismo uuid: no se cuenta dos veces.
	existente, err := m.album.BuscarFoto(r.Context(), in.UUID)
	if err == nil {
		if existente.InvitadoID != ses.InvitadoID {
			respuesta.Error(w, http.StatusForbidden, "foto_no_pertenece", "Esta foto pertenece a otra sesión")
			return
		}
		respuesta.Exito(w, http.StatusOK, existente)
		return
	}

	if !errors.Is(err, latent.ErrNoEncontrado) {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo consultar la foto")
		return
	}
	foto := latent.Foto{UUID: in.UUID, URLArchivo: in.URLArchivo, Sincronizado: true, InvitadoID: in.InvitadoID}
	err = m.Fotos.Guardar(r.Context(), &foto)
	if err != nil {
		switch {
		case errors.Is(err, latent.ErrNoEncontrado):
			respuesta.Error(w, http.StatusNotFound, "invitado_no_encontrado", "El invitado no existe")
		case errors.Is(err, latent.ErrEventoNoActivo):
			respuesta.Error(w, http.StatusForbidden, "evento_no_activo", "El evento no está activo")
		case errors.Is(err, latent.ErrLimiteFotos):
			respuesta.Error(w, http.StatusForbidden, "limite_alcanzado", "Se alcanzó el límite de fotos por invitado")
		default:
			respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar")
		}
		return
	}
	if err := m.Eventos.NotificarFotoSubida(r.Context(), foto.EventoID); err != nil {
		// La foto ya quedó guardada; un fallo del aviso no debe convertir una
		// carga exitosa en error ni provocar que el invitado la reenvíe.
		slog.Warn("no se pudo avisar al anfitrión sobre una foto", "evento_id", foto.EventoID, "error", err)
	}
	respuesta.Exito(w, http.StatusCreated, foto)
}

func archivoImagenPermitido(valor string) bool {
	if valor == "" || len(valor) > 4<<20 {
		return false
	}
	for _, prefijo := range []string{"data:image/jpeg;base64,", "data:image/png;base64,", "data:image/webp;base64,", "https://", "/archivos/"} {
		if strings.HasPrefix(valor, prefijo) {
			return true
		}
	}
	return false
}

// GET /eventos/{id}/fotos
func (m *EventosHTTP) listarFotos(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	ev, err := m.Eventos.Resumen(r.Context(), id)
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	ses, _ := sesion.De(r)
	if ses.Rol == sesion.RolAnfitrion {
		if _, err := m.Eventos.Obtener(r.Context(), ses.UsuarioID, id); err != nil {
			m.responderErrorEvento(w, err)
			return
		}
	} else if ses.Rol != sesion.RolInvitado || ses.InvitadoID == 0 || ses.EventoID != id {
		respuesta.Error(w, http.StatusForbidden, "evento_no_autorizado", "La sesión no pertenece a este evento")
		return
	}
	if ses.Rol == sesion.RolInvitado && ev.Estado != latent.EstadoFinalizado {
		respuesta.Exito(w, http.StatusOK, []latent.Foto{})
		return
	}
	fotos, err := m.album.ListarFotos(r.Context(), ev.ID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo listar")
		return
	}
	respuesta.Exito(w, http.StatusOK, fotos)
}

// PATCH /eventos/{id}/estado
func (m *EventosHTTP) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r) // el guardia ya comprobó el token y el rol
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var in struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es un JSON válido")
		return
	}
	ev, err := m.Eventos.CambiarEstado(r.Context(), ses.UsuarioID, id, in.Estado)
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaEventoSalida(ev))
}

// GET /eventos/{id}
func (m *EventosHTTP) verEvento(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r) // el guardia ya comprobó el token y el rol
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	ev, err := m.Eventos.Obtener(r.Context(), ses.UsuarioID, id)
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaEventoSalida(ev))
}

// actualizarEvento edita la configuración del evento antes de iniciarlo.
func (m *EventosHTTP) actualizarEvento(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r)
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var in EventoEntrada
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es un JSON válido")
		return
	}
	ev, err := m.Eventos.Actualizar(r.Context(), ses.UsuarioID, id, in.comoEdicion())
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaEventoSalida(ev))
}

func (m *EventosHTTP) eliminarEvento(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r)
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	if err := m.Eventos.Eliminar(r.Context(), ses.UsuarioID, id); err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /eventos — lista los eventos del anfitrión autenticado.
func (m *EventosHTTP) listarEventos(w http.ResponseWriter, r *http.Request) {
	ses, _ := sesion.De(r)
	eventos, err := m.Eventos.Listar(r.Context(), ses.UsuarioID)
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, listaEventosSalida(eventos))
}

// GET /eventos/{id}/resumen — datos mínimos que necesita cualquier asistente.
func (m *EventosHTTP) resumenEvento(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	ev, err := m.Eventos.Resumen(r.Context(), id)
	if err != nil {
		m.responderErrorEvento(w, err)
		return
	}
	ses, _ := sesion.De(r)
	if ses.Rol == sesion.RolAnfitrion {
		if _, err := m.Eventos.Obtener(r.Context(), ses.UsuarioID, id); err != nil {
			m.responderErrorEvento(w, err)
			return
		}
	} else if ses.Rol != sesion.RolInvitado || ses.InvitadoID == 0 || ses.EventoID != id {
		respuesta.Error(w, http.StatusForbidden, "evento_no_autorizado", "La sesión no pertenece a este evento")
		return
	}
	respuesta.Exito(w, http.StatusOK, map[string]any{
		"id": ev.ID, "nombre": ev.Nombre, "estado": ev.Estado,
		"disparo_por_invitado": ev.DisparoPorInvitado,
	})
}

func NuevoEventosHTTP(eventos *latent.ServicioEventos, fotos *latent.ServicioFotos, album latent.RepositorioAlbum) *EventosHTTP {
	return &EventosHTTP{Eventos: eventos, Fotos: fotos, album: album}
}
