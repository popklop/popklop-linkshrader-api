package interfaces

import "main/ozon_fintech/internal/domain"

type LinkRepository interface {
	Save(*domain.Link) error
	FindByShort(string) (*domain.Link, error)
	FindByOriginal(string) (*domain.Link, error)
}
