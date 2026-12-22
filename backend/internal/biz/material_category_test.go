package biz

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type categoryStub struct {
	MaterialRepo
	actor   string
	deleted string
}

func (r *categoryStub) SaveCategory(_ context.Context, c MaterialCategory, _ bool, actor string) (*MaterialCategory, error) {
	r.actor = actor
	return &c, nil
}

func (r *categoryStub) DeleteCategory(_ context.Context, id, actor string) error {
	if id == "system" {
		return ErrMaterialCategoryProtected
	}
	r.actor, r.deleted = actor, id
	return nil
}

func TestSaveMaterialCategory(t *testing.T) {
	owner := &Staff{ID: "owner", Role: RoleOwner}
	assistant := &Staff{Role: RoleAssistant}
	for _, tc := range []struct {
		label  string
		actor  *Staff
		item   MaterialCategory
		create bool
		want   error
	}{
		{"assistant create", assistant, MaterialCategory{Name: "A"}, true, ErrForbidden},
		{"assistant edit", assistant, MaterialCategory{ID: "a", Name: "A"}, false, ErrForbidden},
		{"empty", owner, MaterialCategory{Name: " "}, true, ErrInvalidMaterial},
		{"length", owner, MaterialCategory{Name: strings.Repeat("考", 65)}, true, ErrInvalidMaterial},
		{"bad group", owner, MaterialCategory{Name: "A", Visibility: map[string]bool{"unknown": true}}, true, ErrInvalidMaterial},
		{"bad code", owner, MaterialCategory{Name: "A", Code: "bad"}, true, ErrInvalidMaterial},
		{"missing id", owner, MaterialCategory{Name: "A"}, false, ErrInvalidMaterial},
		{"new", owner, MaterialCategory{Name: " A "}, true, nil},
		{"renamed", owner, MaterialCategory{ID: "a", Name: " A "}, false, nil},
		{"edit groups", owner, MaterialCategory{ID: "a", Name: "A", Visibility: map[string]bool{GroupIntent: true}}, false, nil},
		{"legacy", owner, MaterialCategory{Code: CategoryTrial, Name: "A"}, true, nil},
	} {
		t.Run(tc.label, func(t *testing.T) {
			repo := &categoryStub{}
			c, err := NewMaterialUsecase(repo).SaveCategory(context.Background(), tc.actor, tc.item, tc.create)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v want %v", err, tc.want)
			}
			if err != nil {
				if repo.actor != "" {
					t.Fatal("unexpected write")
				}
				return
			}
			if c.Name != "A" || repo.actor != owner.ID {
				t.Fatal("name or actor")
			}
			if tc.create && tc.item.Code == "" && (len(c.Code) != 32 || len(c.Visibility) != 4 || len(c.VisibleGroups()) != 0) {
				t.Fatal("new category should be private")
			}
			if !tc.create && tc.item.Visibility == nil && c.Visibility != nil {
				t.Fatal("rename changed visibility")
			}
			if tc.item.Code == CategoryTrial && len(c.VisibleGroups()) != 4 {
				t.Fatal("legacy visibility")
			}
			if tc.item.Visibility != nil && (!c.Visibility[GroupIntent] || len(c.VisibleGroups()) != 1) {
				t.Fatal("invalid group selection")
			}
		})
	}
}

func TestDeleteMaterialCategory(t *testing.T) {
	owner := &Staff{ID: "owner", Role: RoleOwner}
	for _, tc := range []struct {
		actor *Staff
		id    string
		want  error
	}{
		{nil, "empty", ErrForbidden}, {&Staff{Role: RoleAssistant}, "empty", ErrForbidden},
		{owner, " ", ErrInvalidMaterial}, {owner, "used", nil}, {owner, "system", ErrMaterialCategoryProtected}, {owner, "empty", nil},
	} {
		repo := &categoryStub{}
		err := NewMaterialUsecase(repo).DeleteCategory(context.Background(), tc.actor, tc.id)
		if !errors.Is(err, tc.want) || (err == nil && (repo.deleted != tc.id || repo.actor != owner.ID)) || (err != nil && repo.deleted != "") {
			t.Fatalf("delete %q: %v", tc.id, err)
		}
	}
}
