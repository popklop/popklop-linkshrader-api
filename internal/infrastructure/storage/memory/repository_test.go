package memory_test

import (
	"testing"

	"main/ozon_fintech/internal/domain"
	"main/ozon_fintech/internal/infrastructure/storage/memory"
)

func TestRepository_SaveAndFind(t *testing.T) {
	repo := memory.NewRepos()

	link, _ := domain.NewLink(
		"https://google.com",
		"Abc123_XyZ",
	)

	err := repo.Save(link)
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	byShort, err := repo.FindByShort("Abc123_XyZ")
	if err != nil {
		t.Fatalf("find by short error: %v", err)
	}

	if byShort.LinkOrigBody != link.LinkOrigBody {
		t.Error("wrong original url")
	}
}

func TestRepository_NotFound(t *testing.T) {
	repo := memory.NewRepos()

	_, err := repo.FindByShort("unknown")

	if err != domain.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
