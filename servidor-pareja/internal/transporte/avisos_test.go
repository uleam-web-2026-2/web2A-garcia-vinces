package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const origenPrueba = "http://localhost:5173"

func servidorAvisos(t *testing.T) (*Avisos, string) {
	t.Helper()
	a := NuevosAvisos(sesion.NuevosTokens("firma solo para pruebas de websocket"), origenPrueba)
	servidor := httptest.NewServer(http.HandlerFunc(a.Conectar))
	t.Cleanup(servidor.Close)
	return a, "ws" + strings.TrimPrefix(servidor.URL, "http")
}

func tokenPrueba(t *testing.T, a *Avisos, id uint, rol string) string {
	t.Helper()
	token, err := a.tokens.Emitir(sesion.Usuario{ID: id, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func marcar(t *testing.T, url, token, origen string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	return websocket.Dial(ctx, url+"?token="+token, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origen}}})
}

func conectarPrueba(t *testing.T, a *Avisos, url string, id uint, rol string) *websocket.Conn {
	t.Helper()
	c, _, err := marcar(t, url, tokenPrueba(t, a, id, rol), origenPrueba)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.CloseNow() })
	return c
}

func esperarAviso(t *testing.T, c *websocket.Conn, esperado latent.Aviso) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	var recibido latent.Aviso
	if err := wsjson.Read(ctx, c, &recibido); err != nil {
		t.Fatal(err)
	}
	if recibido != esperado {
		t.Fatalf("aviso recibido %+v, esperado %+v", recibido, esperado)
	}
}

func esperarSilencio(t *testing.T, c *websocket.Conn) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelar()
	var aviso latent.Aviso
	if err := wsjson.Read(ctx, c, &aviso); ctx.Err() != context.DeadlineExceeded {
		t.Fatalf("se esperaba silencio, llegó %+v (error: %v)", aviso, err)
	}
}

func TestWebSocketSinToken(t *testing.T) {
	_, url := servidorAvisos(t)
	c, respuesta, err := marcar(t, url, "", origenPrueba)
	if c != nil {
		_ = c.CloseNow()
	}
	if err == nil || respuesta == nil || respuesta.StatusCode != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401, respuesta=%v error=%v", respuesta, err)
	}
}

func TestWebSocketOtroOrigen(t *testing.T) {
	a, url := servidorAvisos(t)
	c, respuesta, err := marcar(t, url, tokenPrueba(t, a, 1, sesion.RolAnfitrion), "http://malo.example")
	if c != nil {
		_ = c.CloseNow()
	}
	if err == nil || respuesta == nil || respuesta.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403, respuesta=%v error=%v", respuesta, err)
	}
}

func TestAvisoLlegaSoloAlPropietario(t *testing.T) {
	a, url := servidorAvisos(t)
	propietario := conectarPrueba(t, a, url, 1, sesion.RolAnfitrion)
	otro := conectarPrueba(t, a, url, 2, sesion.RolAnfitrion)
	aviso := latent.Aviso{Tipo: "estado_cambiado", ID: 9, Estado: latent.EstadoActivo}
	a.Enviar(1, aviso)
	esperarAviso(t, propietario, aviso)
	esperarSilencio(t, otro)
}
