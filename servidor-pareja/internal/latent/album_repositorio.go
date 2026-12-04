package latent

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrCodigoAcceso  = errors.New("El código de acceso no existe")
	ErrEventoCerrado = errors.New("El evento ya no admite invitados")
	ErrPinIncorrecto = errors.New("PIN incorrecto")
	ErrEventoLleno   = errors.New("El evento alcanzó el máximo de invitados")
)

type RepositorioAlbum interface {
	Unir(context.Context, string, string, string) (Invitado, error)
	BuscarFoto(context.Context, string) (Foto, error)
	ListarFotos(context.Context, uint) ([]Foto, error)
}

type repositorioAlbum struct{ db *gorm.DB }

func NuevoRepositorioAlbum(db *gorm.DB) RepositorioAlbum { return repositorioAlbum{db: db} }

func (a repositorioAlbum) Unir(ctx context.Context, codigo, nombre, pin string) (Invitado, error) {
	var inv Invitado
	err := a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var evento Evento
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("codigo_acceso = ?", codigo).First(&evento).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCodigoAcceso
		}
		if err != nil {
			return err
		}
		if evento.Estado == EstadoFinalizado || evento.Estado == EstadoCancelado {
			return ErrEventoCerrado
		}
		err = tx.Where("evento_id = ? AND nombre = ?", evento.ID, nombre).First(&inv).Error
		if err == nil {
			if inv.Pin != pin {
				return ErrPinIncorrecto
			}
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var total int64
		if err := tx.Model(&Invitado{}).Where("evento_id = ?", evento.ID).Count(&total).Error; err != nil {
			return err
		}
		if total >= int64(evento.MaxInvitado) {
			return ErrEventoLleno
		}
		inv = Invitado{Nombre: nombre, Pin: pin, EventoID: evento.ID}
		return tx.Create(&inv).Error
	})
	return inv, err
}

func (a repositorioAlbum) BuscarFoto(ctx context.Context, uuid string) (Foto, error) {
	var foto Foto
	err := a.db.WithContext(ctx).Where("uuid = ?", uuid).First(&foto).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Foto{}, ErrNoEncontrado
	}
	return foto, err
}

func (a repositorioAlbum) ListarFotos(ctx context.Context, evento uint) ([]Foto, error) {
	fotos := []Foto{}
	err := a.db.WithContext(ctx).Where("evento_id = ?", evento).Order("id").Find(&fotos).Error
	return fotos, err
}
