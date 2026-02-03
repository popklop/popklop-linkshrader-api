package service

import "main/ozon_fintech/internal/interfaces"

type ResolveShortUrlservice struct {
	repos interfaces.LinkRepository
}

func NewResolveShortUrlservice(Repos interfaces.LinkRepository) *ResolveShortUrlservice {
	return &ResolveShortUrlservice{
		repos: Repos,
	}
}

func (r *ResolveShortUrlservice) ResolveShortToOrig(short string) (string, error) {
	l, err := r.repos.FindByShort(short)
	if err != nil {
		return "", err
	}
	return l.LinkOrigBody, nil

}
