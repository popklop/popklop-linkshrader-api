package service

import (
	"main/ozon_fintech/internal/domain"
	"main/ozon_fintech/internal/interfaces"
)

type CreateShortLinkservice struct {
	repos     interfaces.LinkRepository
	generator interfaces.Generator
	maxRetry  int
}

func NewSortLinkservice(Repos interfaces.LinkRepository, Generator interfaces.Generator, MaxRetry int) *CreateShortLinkservice {
	return &CreateShortLinkservice{
		repos:     Repos,
		generator: Generator,
		maxRetry:  MaxRetry,
	}
}

func (c *CreateShortLinkservice) AssignNewLink(orig string) (string, error) {
	l, err := c.repos.FindByOriginal(orig)

	if err == nil {
		return l.LinkShortBody, nil
	}
	if err == domain.ErrNotFound {
		for collisions := 0; collisions < c.maxRetry; collisions++ {
			shorturlval := c.generator.GenShort(orig, collisions)
			_, err := c.repos.FindByShort(shorturlval)
			if err == domain.ErrNotFound {
				l, err := domain.NewLink(orig, shorturlval)
				if err != nil {
					return "", err
				}
				if err := c.repos.Save(l); err != nil {
					return "", err
				}
				return shorturlval, nil
			}
		}
	}

	return "", ErrCantAssign
}
