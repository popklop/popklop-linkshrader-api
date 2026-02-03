package service_test

import (
	"testing"

	"main/ozon_fintech/internal/domain"
	"main/ozon_fintech/internal/service"
)

/* Fake repository */

type fakeRepo struct {
	data map[string]*domain.Link
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		data: make(map[string]*domain.Link),
	}
}

func (f *fakeRepo) Save(l *domain.Link) error {
	f.data[l.LinkShortBody] = l
	f.data[l.LinkOrigBody] = l
	return nil
}

func (f *fakeRepo) FindByShort(s string) (*domain.Link, error) {
	l, ok := f.data[s]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return l, nil
}

func (f *fakeRepo) FindByOriginal(o string) (*domain.Link, error) {
	l, ok := f.data[o]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return l, nil
}

/* Fake generator */

type fakeGenerator struct{}

func (f *fakeGenerator) GenShort(orig string, salt int) string {
	return "AAAAAAAAAA"
}

/* Test */

func TestCreateShort_OK(t *testing.T) {
	repo := newFakeRepo()
	gen := &fakeGenerator{}

	uc := service.NewSortLinkservice(repo, gen, 3)

	short, err := uc.AssignNewLink("https://google.com")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if short != "AAAAAAAAAA" {
		t.Fatalf("unexpected short: %s", short)
	}
}
