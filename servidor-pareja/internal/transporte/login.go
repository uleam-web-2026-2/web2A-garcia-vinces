package transporte

import (
	"encoding/json"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"net/http"

	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
	"golang.org/x/crypto/bcrypt"
)

func NuevoLoginHTTP(cuentas sesion.RepositorioCuentas, tokens *sesion.Tokens) *LoginHTTP {
	return &LoginHTTP{cuentas: cuentas, Tokens: tokens}
}

// LoginHTTP atiende el inicio de sesión.
type LoginHTTP struct {
	cuentas sesion.RepositorioCuentas
	Tokens  *sesion.Tokens
}

// Login: POST /login con {"usuario": "...", "clave": "..."}.
// 400 si el JSON está roto · 401 si no coincide · 200 con el token.
func (m *LoginHTTP) Login(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Usuario string `json:"usuario"`
		Clave   string `json:"clave"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido",
			"el cuerpo no es JSON válido")
		return
	}
	// El mismo mensaje para «no existe» y para «contraseña incorrecta»:
	// quien prueba nombres al azar no averigua cuáles existen.
	const noCoincide = "usuario o contraseña incorrectos"
	u, err := m.cuentas.Buscar(r.Context(), pedido.Usuario)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base",
			"no se pudo leer")
		return
	}
	// bcrypt compara la contraseña que llegó con el resumen guardado.
	// Si el usuario no existe, u.ID es 0 y no hay nada que comparar.
	if u.ID == 0 || bcrypt.CompareHashAndPassword(
		[]byte(u.ClaveHash), []byte(pedido.Clave)) != nil {
		respuesta.Error(w, http.StatusUnauthorized, "credenciales_invalidas", noCoincide)
		return
	}
	token, err := m.Tokens.Emitir(u)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_token",
			"no se pudo emitir el token")
		return
	}
	respuesta.Exito(w, http.StatusOK, map[string]string{"token": token})
}
