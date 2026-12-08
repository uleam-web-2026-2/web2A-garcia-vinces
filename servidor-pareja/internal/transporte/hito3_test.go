package transporte

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
)

type repoHito3 struct{ latent.RepositorioEventos }

func (repoHito3) ListarDe(_ context.Context, id uint) ([]latent.Evento, error) {
	return []latent.Evento{{ID: 1, UsuarioID: id, Nombre: "Evento de anfitrión", Estado: latent.EstadoActivo}}, nil
}

func TestReportesProtegidos(t *testing.T) {
	tokens := sesion.NuevosTokens("clave local reservada a esta prueba")
	reportes, err := Reportes(latent.NuevoServicioEventos(repoHito3{}))
	if err != nil {
		t.Fatal(err)
	}
	handler := tokens.Autenticar(sesion.SoloRol(sesion.RolAnfitrion)(reportes))
	pedir := func(rol, query string) *httptest.ResponseRecorder {
		t.Helper()
		cuerpo, _ := json.Marshal(map[string]string{"query": query})
		r := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(cuerpo))
		if rol != "" {
			token, err := tokens.Emitir(sesion.Usuario{ID: 1, Rol: rol})
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	consulta := "query { eventosPorEstado { estado cantidad } }"
	for _, caso := range []struct {
		rol    string
		codigo int
	}{{"", 401}, {sesion.RolInvitado, 403}, {sesion.RolNegocio, 403}, {sesion.RolAnfitrion, 200}} {
		got := pedir(caso.rol, consulta)
		if got.Code != caso.codigo {
			t.Fatalf("rol %q: %d %s", caso.rol, got.Code, got.Body)
		}
		if caso.codigo == 200 && !strings.Contains(got.Body.String(), `"cantidad":1`) {
			t.Fatalf("reporte inesperado: %s", got.Body)
		}
	}
	if got := pedir(sesion.RolAnfitrion, "{ "+strings.Repeat("a{", 9)+"estado"+strings.Repeat("}", 9)+" }"); got.Code != 400 {
		t.Fatalf("se aceptó una consulta demasiado profunda: %s", got.Body)
	}
}

func TestAvisoDeCreacionPrivadoEnHito3(t *testing.T) {
	avisos := NuevosAvisosPrivados(sesion.NuevosTokens("firma local"), origenPrueba)
	dueno, cancelarDueno := avisos.suscribir(persona{id: 1, rol: sesion.RolAnfitrion})
	defer cancelarDueno()
	otro, cancelarOtro := avisos.suscribir(persona{id: 2, rol: sesion.RolAnfitrion})
	defer cancelarOtro()
	evento := latent.Aviso{Tipo: "evento_nuevo", ID: 9}
	avisos.EventoCreado(1, evento)
	select {
	case aviso := <-dueno:
		if aviso != evento {
			t.Fatalf("aviso inesperado: %+v", aviso)
		}
	default:
		t.Fatal("el dueño no recibió el aviso")
	}
	select {
	case <-otro:
		t.Fatal("otro anfitrión recibió el aviso")
	default:
	}
}

func TestMCPListaHerramientasYConsultaPropia(t *testing.T) {
	tokens := sesion.NuevosTokens("clave local reservada a esta prueba")
	handler := Herramientas(latent.NuevoServicioEventos(repoHito3{}), tokens)
	pedir := func(rol, cuerpo string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "https://latent.example/mcp", strings.NewReader(cuerpo))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		if rol != "" {
			token, err := tokens.Emitir(sesion.Usuario{ID: 9, Rol: rol})
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	listar := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	if w := pedir("", listar); w.Code != 401 {
		t.Fatalf("sin sesión: %d", w.Code)
	}
	if w := pedir(sesion.RolAnfitrion, listar); w.Code != 200 || !strings.Contains(w.Body.String(), "cambiar_estado_evento") {
		t.Fatalf("lista MCP inesperada: %d %s", w.Code, w.Body)
	}
	consultar := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"listar_mis_eventos","arguments":{}}}`
	if w := pedir(sesion.RolAnfitrion, consultar); w.Code != 200 || !strings.Contains(w.Body.String(), "Evento de anfitrión") {
		t.Fatalf("consulta MCP inesperada: %d %s", w.Code, w.Body)
	}
	cambiar := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"cambiar_estado_evento","arguments":{"id":1,"estado":"activo"}}}`
	if w := pedir(sesion.RolInvitado, cambiar); w.Code != 200 || !strings.Contains(w.Body.String(), "requiere una cuenta de anfitrión") {
		t.Fatalf("mutación no rechazada: %d %s", w.Code, w.Body)
	}
}
