// Package app is the composition root. Only this package wires domain modules together.
package app

import (
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"github.com/saintjanney/wolly/backend/go/internal/folio"
	"github.com/saintjanney/wolly/backend/go/internal/platform/httpapi"
	"net/http"
)

type Capability struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}
type Capabilities struct {
	ContractVersion string       `json:"contractVersion"`
	Modules         []Capability `json:"modules"`
}

func Handler() http.Handler { return HandlerWithAccounts(nil, true) }
func HandlerWithAccounts(service *accounts.Service, secureCookies bool) http.Handler {
	return HandlerWithPublishing(service, secureCookies, nil)
}
func HandlerWithPublishing(service *accounts.Service, secureCookies bool, publishing *PublishingServices) http.Handler {
	return HandlerWithFolio(service, secureCookies, publishing, nil)
}
func HandlerWithFolio(service *accounts.Service, secureCookies bool, publishing *PublishingServices, stories *folio.Service) http.Handler {
	mux := http.NewServeMux()
	folio.Mount(mux, stories)
	MountPublishing(mux, publishing)
	if service != nil {
		accounts.Mount(mux, service, secureCookies)
		if service.StaffConfigured() {
			accounts.MountStaff(mux, service, secureCookies)
		}
	}
	mux.HandleFunc("GET /api/v1/health/live", func(w http.ResponseWriter, r *http.Request) {
		httpapi.JSON(w, http.StatusOK, map[string]any{"data": map[string]string{"status": "live"}})
	})
	mux.HandleFunc("GET /api/v1/health/ready", func(w http.ResponseWriter, r *http.Request) {
		httpapi.Error(w, http.StatusServiceUnavailable, "not_ready", "Full product readiness is unavailable. Consult capabilities for the configured account and free-ebook slices; remaining release gates are incomplete.")
	})
	mux.HandleFunc("GET /api/v1/capabilities", func(w http.ResponseWriter, r *http.Request) {
		modules := []Capability{{ID: "account_registration", Enabled: service != nil}, {ID: "staff_accounts", Enabled: service != nil && service.StaffConfigured()}, {ID: "free_ebook_publishing", Enabled: publishing != nil}}
		modules = append(modules, Capability{ID: "folio", Enabled: stories != nil})
		for _, id := range []string{"accounts", "profiles", "catalog", "rights", "publishing", "media", "reading", "commerce", "subscriptions", "channels", "engagement", "notifications", "finance", "operations"} {
			modules = append(modules, Capability{ID: id, Enabled: false})
		}
		httpapi.JSON(w, http.StatusOK, struct {
			Data Capabilities `json:"data"`
		}{Capabilities{ContractVersion: "v1", Modules: modules}})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		httpapi.Error(w, http.StatusNotFound, "not_found", "This endpoint is not implemented.")
	})
	return mux
}
