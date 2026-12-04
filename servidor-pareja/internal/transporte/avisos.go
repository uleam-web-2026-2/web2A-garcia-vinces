package transporte

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type persona struct {
	id  uint
	rol string
}

type Avisos struct {
	tokens          *sesion.Tokens
	origen          string
	soloPropietario bool
	mu              sync.Mutex
	canales         map[persona]map[chan latent.Aviso]struct{}
}

func NuevosAvisosPrivados(tokens *sesion.Tokens, origen string) *Avisos {
	a := NuevosAvisos(tokens, origen)
	a.soloPropietario = true
	return a
}

func NuevosAvisos(tokens *sesion.Tokens, origen string) *Avisos {
	return &Avisos{tokens: tokens, origen: origen, canales: make(map[persona]map[chan latent.Aviso]struct{})}
}

func (a *Avisos) suscribir(p persona) (<-chan latent.Aviso, func()) {
	c := make(chan latent.Aviso, 8)
	a.mu.Lock()
	if a.canales[p] == nil {
		a.canales[p] = make(map[chan latent.Aviso]struct{})
	}
	a.canales[p][c] = struct{}{}
	a.mu.Unlock()
	return c, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.canales[p], c)
		if len(a.canales[p]) == 0 {
			delete(a.canales, p)
		}
	}
}

func (a *Avisos) Enviar(usuarioID uint, aviso latent.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	enviar(a.canales[persona{id: usuarioID, rol: sesion.RolAnfitrion}], aviso)
}

func (a *Avisos) EventoCreado(creadorID uint, aviso latent.Aviso) {
	if a.soloPropietario {
		a.Enviar(creadorID, aviso)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for p, canales := range a.canales {
		if p.rol == sesion.RolAnfitrion && p.id != creadorID {
			enviar(canales, aviso)
		}
	}
}

func enviar(canales map[chan latent.Aviso]struct{}, aviso latent.Aviso) {
	for c := range canales {
		select {
		case c <- aviso:
		default: // Una conexión lenta no detiene la operación que guardó el evento.
		}
	}
}

func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "falta un token válido")
		return
	}
	sesion.IdentificarEnRegistro(r, s.UsuarioID)
	// Los navegadores envían Origin. Un cliente de línea de comandos puede
	// omitirlo y sigue necesitando un token válido.
	if origen := r.Header.Get("Origin"); origen != "" && origen != a.origen {
		respuesta.Error(w, http.StatusForbidden, "origen_no_permitido", "el origen no está autorizado")
		return
	}

	avisos, cancelar := a.suscribir(persona{id: s.UsuarioID, rol: s.Rol})
	defer cancelar()
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{a.origen}})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return
		case aviso := <-avisos:
			escritura, terminar := context.WithTimeout(ctx, 5*time.Second)
			err := wsjson.Write(escritura, conn, aviso)
			terminar()
			if err != nil {
				return
			}
		}
	}
}
