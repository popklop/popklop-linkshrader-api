package memory

import (
	"main/ozon_fintech/internal/domain"
	"sync"
)

type Repos struct {
	shorts map[string]*domain.Link
	origs  map[string]*domain.Link
	mu     sync.RWMutex
}

func NewRepos() *Repos {
	return &Repos{
		shorts: make(map[string]*domain.Link),
		origs:  make(map[string]*domain.Link),
	}
}

func (r *Repos) Save(link *domain.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shorts[link.LinkShortBody] = link
	r.origs[link.LinkOrigBody] = link
	return nil
}

func (r *Repos) FindByShort(short string) (*domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	link, ok := r.shorts[short]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return link, nil
}

func (r *Repos) FindByOriginal(orig string) (*domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	link, ok := r.origs[orig]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return link, nil
}
