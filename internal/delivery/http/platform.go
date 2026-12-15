package httpdelivery

import (
	"net/http"
	"strconv"

	"qauipsiz/internal/domain"
)

func (h *Handler) platformOrganizations(w http.ResponseWriter, r *http.Request, u domain.User) error {
	q := r.URL.Query().Get("q")
	o, err := h.platform.Overview(r.Context(), u, q)
	if err != nil {
		return err
	}
	return render(w, r, "platform_orgs", map[string]any{
		"Overview": o,
		"Q":        q,
		"Created":  r.URL.Query().Get("created"),
	})
}

func (h *Handler) platformOrganizationNew(w http.ResponseWriter, r *http.Request, _ domain.User) error {
	return render(w, r, "platform_org_new", map[string]any{"O": domain.Org{RepeatWarnDays: 14}})
}

func (h *Handler) platformOrganizationCreate(w http.ResponseWriter, r *http.Request, u domain.User) error {
	org := domain.Org{
		Name:           r.FormValue("name"),
		BIN:            r.FormValue("bin"),
		LastInjuryAt:   formDate(r, "last_injury_at"),
		RepeatWarnDays: formInt(r, "repeat_warn_days", 14),
	}
	id, err := h.platform.CreateOrganization(r.Context(), u, org)
	if err != nil {
		return err
	}
	return redirect(w, r, "/platform?created="+strconv.FormatInt(id, 10))
}

func (h *Handler) platformOrganizationEnter(w http.ResponseWriter, r *http.Request, u domain.User) error {
	id := pathID(r)
	if _, err := h.platform.Organization(r.Context(), u, id); err != nil {
		return err
	}
	return h.switchOrganization(w, r, &id, "/admin")
}

func (h *Handler) platformOrganizationLeave(w http.ResponseWriter, r *http.Request, _ domain.User) error {
	return h.switchOrganization(w, r, nil, "/platform")
}
