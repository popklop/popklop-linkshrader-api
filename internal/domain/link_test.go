package domain_test

import (
	"testing"

	"main/ozon_fintech/internal/domain"
)

func TestNewLink_OK(t *testing.T) {
	orig := "https://google.com"
	short := "Abc123_XyZ"

	link, err := domain.NewLink(orig, short)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if link.LinkOrigBody != orig {
		t.Errorf("expected %s, got %s", orig, link.LinkOrigBody)
	}

	if link.LinkShortBody != short {
		t.Errorf("expected %s, got %s", short, link.LinkShortBody)
	}
}

func TestNewLink_EmptyOrig(t *testing.T) {
	_, err := domain.NewLink("", "Abc123_XyZ")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestNewLink_InvalidShort(t *testing.T) {
	_, err := domain.NewLink("https://a.ru", "123")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
