package sesion

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Los roles de Latent. El nombre de la constante empieza con Rol;
// el texto va en minúsculas, sin espacios y sin tildes.
const (
	RolInvitado  = "invitado"  // el que toma las fotos
	RolAnfitrion = "anfitrion" // el que organiza el evento
	RolNegocio   = "negocio"   // el que verifica pagos recibidos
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
		{"negocio", RolNegocio, "negocio-2026"},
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

// SembrarNegocio configura una cuenta operativa con credenciales externas al
// repositorio. En modo demo se usa la cuenta ficticia creada por Sembrar.
func SembrarNegocio(db *gorm.DB, nombre, clave string) error {
	if strings.TrimSpace(nombre) == "" || len(clave) < 12 {
		return errors.New("el usuario de negocio es obligatorio y la clave debe tener al menos 12 caracteres")
	}
	return guardarCuenta(db, strings.TrimSpace(nombre), RolNegocio, clave)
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

type repositorioCuentas struct{ db *gorm.DB }

func NuevoRepositorioCuentas(db *gorm.DB) RepositorioCuentas { return repositorioCuentas{db: db} }

func (r repositorioCuentas) Buscar(ctx context.Context, nombre string) (Usuario, error) {
	var u Usuario
	err := r.db.WithContext(ctx).Where("nombre = ?", nombre).Limit(1).Find(&u).Error
	return u, err
}

type RepositorioCuentas interface {
	Buscar(context.Context, string) (Usuario, error)
}
