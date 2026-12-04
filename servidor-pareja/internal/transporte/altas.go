package transporte

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Jeanvncs/myfirstgo/internal/altas"
	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
	"github.com/go-chi/chi/v5"
)

func RutasAltas(r chi.Router, altasSvc *altas.Servicio) {
	r.Post("/embudo/llegada", func(w http.ResponseWriter, r *http.Request) {
		var datos struct {
			Visita string
			Origen string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&datos) != nil {
			respuesta.Error(w, 400, "entrada_invalida", "revisa los datos de la visita")
			return
		}
		responderAlta(w, altasSvc.Llegada(r.Context(), datos.Visita, datos.Origen))
	})
	r.Post("/registro", func(w http.ResponseWriter, r *http.Request) {
		var datos struct {
			Usuario string
			Clave   string
			Visita  string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&datos) != nil {
			respuesta.Error(w, 400, "entrada_invalida", "revisa los datos de la cuenta")
			return
		}
		responderAlta(w, altasSvc.Registrar(r.Context(), datos.Usuario, datos.Clave, datos.Visita))
	})
}

func responderAlta(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		respuesta.Exito(w, 201, map[string]bool{"guardado": true})
	case errors.Is(err, altas.ErrDatos):
		respuesta.Error(w, 422, "datos_invalidos", err.Error())
	case errors.Is(err, altas.ErrNombre):
		respuesta.Error(w, 409, "nombre_en_uso", err.Error())
	default:
		respuesta.Error(w, 503, "registro_no_disponible", "no pudimos guardar estos datos")
	}
}
