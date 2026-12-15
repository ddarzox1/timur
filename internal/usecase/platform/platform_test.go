package platform

import (
	"context"
	"errors"
	"testing"

	"qauipsiz/internal/domain"
)

type memRepo struct{ orgs []domain.PlatformOrg }

func (m *memRepo) PlatformOrgs(context.Context, string) ([]domain.PlatformOrg, error) {
	return m.orgs, nil
}
func (m *memRepo) Org(_ context.Context, id int64) (domain.Org, error) {
	for _, o := range m.orgs {
		if o.ID == id {
			return domain.Org{ID: o.ID, Name: o.Name}, nil
		}
	}
	return domain.Org{}, domain.ErrNotFound
}
func (m *memRepo) CreateOrg(_ context.Context, o domain.Org) (int64, error) {
	o.ID = int64(len(m.orgs) + 1)
	m.orgs = append(m.orgs, domain.PlatformOrg{ID: o.ID, Name: o.Name, BIN: o.BIN})
	return o.ID, nil
}

func TestOverviewAndAccess(t *testing.T) {
	r := &memRepo{orgs: []domain.PlatformOrg{{ID: 1, ActiveUsers: 3, OpenHazards: 2}, {ID: 2, ActiveUsers: 5, OverdueInductions: 4}}}
	s := New(r)
	if _, err := s.Overview(context.Background(), domain.User{}, ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("ordinary user: %v", err)
	}
	o, err := s.Overview(context.Background(), domain.User{PlatformAdmin: true}, "")
	if err != nil || o.ActiveUsers != 8 || o.OpenHazards != 2 || o.OverdueInductions != 4 {
		t.Fatalf("overview: %+v %v", o, err)
	}
}

func TestCreateOrganizationValidation(t *testing.T) {
	s := New(&memRepo{})
	admin := domain.User{PlatformAdmin: true}
	if _, err := s.CreateOrganization(context.Background(), admin, domain.Org{}); err == nil {
		t.Fatal("empty name accepted")
	}
	id, err := s.CreateOrganization(context.Background(), admin, domain.Org{Name: "  ТОО Тест  ", BIN: "123456789012"})
	if err != nil || id != 1 {
		t.Fatalf("create: %d %v", id, err)
	}
}
