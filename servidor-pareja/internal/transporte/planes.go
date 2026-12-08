package transporte

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Jeanvncs/myfirstgo/internal/cobros"
	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/go-chi/chi/v5"
)

func RutasPlanes(r chi.Router, tokens *sesion.Tokens, planes *cobros.Servicio) {
	ruta := r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolAnfitrion))
	ruta.Get("/eventos/{id}/pago", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idPlan(w, r)
		if !ok {
			return
		}
		s, _ := sesion.De(r)
		plan, err := planes.Consultar(r.Context(), id, s.UsuarioID)
		responderPlan(w, http.StatusOK, plan, err)
	})
	ruta.Post("/eventos/{id}/pago", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idPlan(w, r)
		if !ok {
			return
		}
		var entrada struct {
			ResultadoSimulacion string `json:"resultado_simulacion"`
			Cupon               string `json:"cupon"`
			MedioPago           string `json:"medio_pago"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&entrada); err != nil || len(entrada.Cupon) > 40 {
			respuesta.Error(w, 400, "entrada_invalida", "revisa los datos del pago")
			return
		}
		s, _ := sesion.De(r)
		var plan cobros.Plan
		var err error
		medio := strings.ToLower(strings.TrimSpace(entrada.MedioPago))
		switch medio {
		case "", "tarjeta":
			plan, err = planes.Solicitar(r.Context(), id, s.UsuarioID, entrada.ResultadoSimulacion, entrada.Cupon)
		case "efectivo", "deuna":
			plan, err = planes.SolicitarPendiente(r.Context(), id, s.UsuarioID, medio)
		default:
			err = cobros.ErrMedio
		}
		responderPlan(w, http.StatusAccepted, plan, err)
	})

	negocio := r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolNegocio))
	negocio.Get("/pagos/pendientes", func(w http.ResponseWriter, r *http.Request) {
		planes, err := planes.ListarPendientes(r.Context())
		if err != nil {
			respuesta.Error(w, 503, "pago_no_disponible", "no se pudieron consultar los pagos pendientes")
			return
		}
		respuesta.Exito(w, http.StatusOK, planes)
	})
	negocio.Post("/eventos/{id}/pago/confirmar", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idPlan(w, r)
		if !ok {
			return
		}
		var entrada struct {
			Comprobante string `json:"comprobante"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&entrada); err != nil || len(entrada.Comprobante) > 80 {
			respuesta.Error(w, http.StatusBadRequest, "entrada_invalida", "revisa los datos de confirmación")
			return
		}
		s, _ := sesion.De(r)
		plan, err := planes.ConfirmarManual(r.Context(), id, s.UsuarioID, strings.TrimSpace(entrada.Comprobante))
		responderPlan(w, http.StatusOK, plan, err)
	})
}

func idPlan(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 63)
	if err != nil || id == 0 {
		respuesta.Error(w, 400, "id_invalido", "indica un evento válido")
		return 0, false
	}
	return uint(id), true
}

func responderPlan(w http.ResponseWriter, exito int, plan cobros.Plan, err error) {
	switch {
	case err == nil:
		respuesta.Exito(w, exito, plan)
	case errors.Is(err, cobros.ErrNoEncontrado):
		respuesta.Error(w, 404, "no_encontrado", err.Error())
	case errors.Is(err, cobros.ErrVigente):
		respuesta.Error(w, 409, "pago_vigente", err.Error())
	case errors.Is(err, cobros.ErrConflicto):
		respuesta.Error(w, http.StatusConflict, "pago_no_confirmable", err.Error())
	case errors.Is(err, cobros.ErrComprobante):
		respuesta.Error(w, http.StatusUnprocessableEntity, "comprobante_invalido", err.Error())
	case errors.Is(err, cobros.ErrMedio):
		respuesta.Error(w, http.StatusUnprocessableEntity, "medio_pago_invalido", err.Error())
	case errors.Is(err, cobros.ErrResultado):
		respuesta.Error(w, 422, "resultado_invalido", err.Error())
	default:
		respuesta.Error(w, 503, "pago_no_disponible", "no se pudo procesar tu solicitud")
	}
}
