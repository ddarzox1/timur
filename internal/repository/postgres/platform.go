package postgres

import (
	"context"

	"qauipsiz/internal/domain"
)

func (s *Store) PlatformOrgs(ctx context.Context, query string) ([]domain.PlatformOrg, error) {
	return list[domain.PlatformOrg](ctx, s.db, `SELECT o.id, o.name, o.bin, o.last_injury_at, o.repeat_warn_days, o.created_at,
		(SELECT count(*) FROM users u WHERE u.org_id=o.id AND u.active AND u.role <> 'visitor') AS active_users,
		(SELECT count(*) FROM users u WHERE u.org_id=o.id AND u.active AND u.role='admin') AS admins,
		(SELECT count(*) FROM locations l WHERE l.org_id=o.id) AS locations,
		(SELECT count(*) FROM hazards h WHERE h.org_id=o.id AND h.status IN ('open','in_progress')) AS open_hazards,
		(SELECT count(*) FROM induction_assignments a WHERE a.org_id=o.id AND a.signed_at IS NULL AND a.due_at < current_date) AS overdue_inductions
		FROM orgs o WHERE $1='' OR o.name ILIKE '%' || $1 || '%' OR o.bin LIKE '%' || $1 || '%'
		ORDER BY o.name`, query)
}

func (s *Store) CreateOrg(ctx context.Context, org domain.Org) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `INSERT INTO orgs (name, bin, last_injury_at, repeat_warn_days)
		VALUES ($1,$2,$3,$4) RETURNING id`, org.Name, org.BIN, org.LastInjuryAt, org.RepeatWarnDays).Scan(&id)
	return id, err
}
