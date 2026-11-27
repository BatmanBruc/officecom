package repository

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestPageNormalize(t *testing.T) {
	tests := []struct {
		name       string
		page       Page
		wantLimit  int
		wantOffset int
	}{
		{"defaults", Page{}, 20, 0},
		{"negative offset", Page{Limit: 10, Offset: -5}, 10, 0},
		{"max limit", Page{Limit: 500}, 100, 0},
		{"custom", Page{Limit: 42, Offset: 84}, 42, 84},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit, offset := tt.page.normalize()
			if limit != tt.wantLimit || offset != tt.wantOffset {
				t.Fatalf("normalize() = (%d, %d), want (%d, %d)", limit, offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestWrapError(t *testing.T) {
	if err := wrapError("test", nil); err != nil {
		t.Fatalf("nil error must stay nil, got %v", err)
	}
	if !errors.Is(wrapError("test", gorm.ErrRecordNotFound), ErrNotFound) {
		t.Fatal("record not found must map to ErrNotFound")
	}
	if !errors.Is(wrapError("test", gorm.ErrDuplicatedKey), ErrConflict) {
		t.Fatal("duplicated key must map to ErrConflict")
	}

	custom := errors.New("boom")
	wrapped := wrapError("do work", custom)
	if !errors.Is(wrapped, custom) {
		t.Fatal("custom error must be wrapped")
	}
	if wrapped.Error() != "do work: boom" {
		t.Fatalf("wrapped error = %q", wrapped)
	}
}

func TestUniqueUUIDs(t *testing.T) {
	first := uuid.New()
	second := uuid.New()

	result := uniqueUUIDs([]uuid.UUID{first, second, first, second})
	if len(result) != 2 {
		t.Fatalf("len = %d, want 2", len(result))
	}
	if result[0] != first || result[1] != second {
		t.Fatalf("unexpected order: %v", result)
	}

	if got := uniqueUUIDs(nil); got != nil {
		t.Fatalf("nil input must return nil, got %v", got)
	}
}
