package sesion

import (
	"testing"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestCuentaNegocioRequiereClavePropiaYSeGuardaConRolLimitado(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Usuario{}); err != nil {
		t.Fatal(err)
	}
	if err := SembrarNegocio(db, "operador", "corta"); err == nil {
		t.Fatal("se aceptó una clave de negocio demasiado corta")
	}
	const clave = "ClavePropiaNegocio-2026"
	if err := SembrarNegocio(db, " operador ", clave); err != nil {
		t.Fatal(err)
	}
	var cuenta Usuario
	if err := db.Where("nombre = ?", "operador").First(&cuenta).Error; err != nil {
		t.Fatal(err)
	}
	if cuenta.Rol != RolNegocio || bcrypt.CompareHashAndPassword([]byte(cuenta.ClaveHash), []byte(clave)) != nil {
		t.Fatalf("cuenta de negocio incorrecta: %+v", cuenta)
	}
}
