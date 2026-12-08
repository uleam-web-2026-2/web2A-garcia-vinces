package transporte

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Jeanvncs/myfirstgo/internal/cobros"
	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
)

type pagoConsultaHito3 struct{}

func (pagoConsultaHito3) Consultar(_ context.Context, evento, usuario uint) (cobros.Plan, error) {
	return cobros.Plan{ID: 4, EventoID: evento, AnfitrionID: usuario, Estado: "por_confirmar",
		MedioPago: "deuna", Referencia: "DU-TEST"}, nil
}

func TestGraphQLInformaMedioDePagoDelEventoPropio(t *testing.T) {
	tokens := sesion.NuevosTokens("clave local reservada a esta prueba")
	reportes, err := ReportesConPagos(latent.NuevoServicioEventos(repoHito3{}), pagoConsultaHito3{})
	if err != nil {
		t.Fatal(err)
	}
	handler := tokens.Autenticar(sesion.SoloRol(sesion.RolAnfitrion)(reportes))
	credencial, err := tokens.Emitir(sesion.Usuario{ID: 9, Rol: sesion.RolAnfitrion})
	if err != nil {
		t.Fatal(err)
	}
	entrada, _ := json.Marshal(map[string]string{"query": `{ pagoEvento(id: 12) { estado medioPago referencia } }`})
	r := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(string(entrada)))
	r.Header.Set("Authorization", "Bearer "+credencial)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"medioPago":"deuna"`) || !strings.Contains(w.Body.String(), `"referencia":"DU-TEST"`) {
		t.Fatalf("no se incluyó el medio de pago: %d %s", w.Code, w.Body)
	}
}

func TestGraphQLRechazaRolNegocio(t *testing.T) {
	tokens := sesion.NuevosTokens("clave local reservada a esta prueba")
	reportes, err := ReportesConPagos(latent.NuevoServicioEventos(repoHito3{}), pagoConsultaHito3{})
	if err != nil {
		t.Fatal(err)
	}
	credencial, err := tokens.Emitir(sesion.Usuario{ID: 9, Rol: sesion.RolNegocio})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(`{"query":"{ pagoEvento(id: 12) { estado } }"}`))
	r.Header.Set("Authorization", "Bearer "+credencial)
	w := httptest.NewRecorder()
	tokens.Autenticar(sesion.SoloRol(sesion.RolAnfitrion)(reportes)).ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para negocio: %d %s", w.Code, w.Body)
	}
}
