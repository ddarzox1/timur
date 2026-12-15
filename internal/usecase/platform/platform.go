// Package platform implements the global Qauipsiz administration cabinet.
package platform

import (
	"context"
	"strings"

	"qauipsiz/internal/domain"
)

type Repo interface {
	PlatformOrgs(ctx context.Context, query string) ([]domain.PlatformOrg, error)
	Org(ctx context.Context, id int64) (domain.Org, error)
	CreateOrg(ctx context.Context, org domain.Org) (int64, error)
}

type Service struct{ repo Repo }

func New(repo Repo) *Service { return &Service{repo: repo} }

type Overview struct {
	Organizations     []domain.PlatformOrg
	ActiveUsers       int
	OpenHazards       int
	OverdueInductions int
}

func (s *Service) Overview(ctx context.Context, by domain.User, query string) (Overview, error) {
	if !by.PlatformAdmin {
		return Overview{}, domain.ErrForbidden
	}
	orgs, err := s.repo.PlatformOrgs(ctx, strings.TrimSpace(query))
	if err != nil {
		return Overview{}, err
	}
	o := Overview{Organizations: orgs}
	for _, org := range orgs {
		o.ActiveUsers += org.ActiveUsers
		o.OpenHazards += org.OpenHazards
		o.OverdueInductions += org.OverdueInductions
	}
	return o, nil
}

func (s *Service) Organization(ctx context.Context, by domain.User, id int64) (domain.Org, error) {
	if !by.PlatformAdmin {
		return domain.Org{}, domain.ErrForbidden
	}
	return s.repo.Org(ctx, id)
}

func (s *Service) CreateOrganization(ctx context.Context, by domain.User, org domain.Org) (int64, error) {
	if !by.PlatformAdmin {
		return 0, domain.ErrForbidden
	}
	org.Name = domain.Clip(org.Name, domain.MaxTitle)
	org.BIN = strings.TrimSpace(org.BIN)
	if org.Name == "" {
		return 0, domain.Invalid("Укажите название организации")
	}
	if org.BIN != "" && (len(org.BIN) != 12 || strings.Trim(org.BIN, "0123456789") != "") {
		return 0, domain.Invalid("БИН — 12 цифр")
	}
	if org.RepeatWarnDays < 1 || org.RepeatWarnDays > 90 {
		org.RepeatWarnDays = 14
	}
	return s.repo.CreateOrg(ctx, org)
}
