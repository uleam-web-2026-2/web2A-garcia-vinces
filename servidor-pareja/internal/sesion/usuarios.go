package sesion

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
)

// Los dos roles de Latent. El nombre de la constante empieza con Rol;
// el texto va en minúsculas, sin espacios y sin tildes.
const (
	RolInvitado  = "invitado"  // el que toma las fotos
	RolAnfitrion = "anfitrion" // el que organiza el evento
)

// Usuario es una persona que puede iniciar sesión.
// De la contraseña se guarda un resumen (bcrypt), nunca la contraseña.
type Usuario struct {
	ID        uint   `json:"id"`
	Nombre    string `json:"nombre" gorm:"uniqueIndex"`
	Rol       string `json:"rol"`
	ClaveHash string `json:"-"`
}

// El modelo de Latent ya tiene una tabla «usuarios»: la de inicio de
// sesión se llama «cuentas» para que no se mezclen.
func (Usuario) TableName() string {
	return "cuentas"
}

// Sembrar deja cuentas de ejemplo para los dos roles. Corre en cada
// arranque: si cambian un rol o una contraseña aquí, al reiniciar el
// servidor el usuario queda actualizado. Son usuarios y contraseñas
// INVENTADOS, solo para probar: nunca una contraseña real.
func Sembrar(db *gorm.DB) error {
	ejemplos := []struct{ nombre, rol, clave string }{
		{"ana", RolInvitado, "ana-2026"},
		{"luis", RolAnfitrion, "luis-2026"},
		{"eva", RolAnfitrion, "eva-2026"},
	}
	for _, e := range ejemplos {
		if err := guardarCuenta(db, e.nombre, e.rol, e.clave); err != nil {
			return err
		}
	}
	return nil
}

// SembrarAnfitrion crea o renueva una cuenta configurada para el despliegue.
// La contraseña se recibe del entorno y solo se persiste su resumen bcrypt.
func SembrarAnfitrion(db *gorm.DB, nombre, clave string) error {
	if strings.TrimSpace(nombre) == "" || len(clave) < 12 {
		return errors.New("el usuario anfitrión es obligatorio y la clave debe tener al menos 12 caracteres")
	}
	return guardarCuenta(db, strings.TrimSpace(nombre), RolAnfitrion, clave)
}

func guardarCuenta(db *gorm.DB, nombre, rol, clave string) error {
	resumen, err := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	var u Usuario
	if err := db.Where("nombre = ?", nombre).Limit(1).Find(&u).Error; err != nil {
		return err
	}
	u.Nombre, u.Rol, u.ClaveHash = nombre, rol, string(resumen)
	return db.Save(&u).Error
}

// Manejador tiene la única ruta de este paquete: iniciar sesión.
type Manejador struct {
	DB     *gorm.DB
	Tokens *Tokens
}

// Login: POST /login con {"usuario": "...", "clave": "..."}.
// 400 si el JSON está roto · 401 si no coincide · 200 con el token.
func (m *Manejador) Login(w http.ResponseWriter, r *http.Request) {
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
	var u Usuario
	err := m.DB.Where("nombre = ?", pedido.Usuario).Limit(1).Find(&u).Error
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
