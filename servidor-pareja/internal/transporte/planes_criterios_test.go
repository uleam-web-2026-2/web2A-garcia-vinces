package transporte

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Jeanvncs/myfirstgo/internal/cobros"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/go-chi/chi/v5"
)

func TestCriterio2SoloNegocioPuedeConfirmarConComprobante(t *testing.T) {
	tokens := sesion.NuevosTokens("clave local reservada a esta prueba")
	r := chi.NewRouter()
	RutasPlanes(r, tokens, cobros.Nuevo(nil))
	for _, ruta := range []struct{ metodo, path string }{
		{http.MethodGet, "/pagos/pendientes"},
		{http.MethodPost, "/eventos/12/pago/confirmar"},
	} {
		for _, caso := range []struct {
			rol    string
			codigo int
		}{{"", http.StatusUnauthorized}, {sesion.RolAnfitrion, http.StatusForbidden}, {sesion.RolInvitado, http.StatusForbidden}} {
			t.Run(ruta.metodo+" "+ruta.path+" rol="+caso.rol, func(t *testing.T) {
				request := httptest.NewRequest(ruta.metodo, ruta.path, strings.NewReader(`{"comprobante":"REF-1234"}`))
				if caso.rol != "" {
					token, err := tokens.Emitir(sesion.Usuario{ID: 1, Rol: caso.rol})
					if err != nil {
						t.Fatal(err)
					}
					request.Header.Set("Authorization", "Bearer "+token)
				}
				response := httptest.NewRecorder()
				r.ServeHTTP(response, request)
				if response.Code != caso.codigo {
					t.Fatalf("respuesta inesperada: %d %s", response.Code, response.Body)
				}
			})
		}
	}
}
