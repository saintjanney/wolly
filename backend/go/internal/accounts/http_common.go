package accounts

import (
	"encoding/json"
	"errors"
	"github.com/saintjanney/wolly/backend/go/internal/platform/httpapi"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

func writeAccountError(w http.ResponseWriter, err error) {
	var fault *Fault
	if errors.As(err, &fault) {
		httpapi.Error(w, fault.Status, fault.Code, fault.Message)
	} else {
		httpapi.Error(w, 503, "service_unavailable", "Account services are unavailable. Please retry later.")
	}
}
func wrapAccountHTTP(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := contextTimeout(r)
		defer cancel()
		r = r.WithContext(ctx)
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == "POST" {
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != r.Host || (u.Scheme != "https" && u.Scheme != "http") {
					httpapi.Error(w, 403, "invalid_origin", "This origin is not permitted.")
					return
				}
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				httpapi.Error(w, 415, "unsupported_media_type", "Use application/json.")
				return
			}
		}
		if err := handler(w, r); err != nil {
			writeAccountError(w, err)
		}
	}
}
func decodeAccountHTTP(w http.ResponseWriter, r *http.Request, value any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return fail(413, "invalid_request", "Request too large.")
		}
		return fail(400, "invalid_request", "The request body is invalid.")
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fail(400, "invalid_request", "Send one JSON object.")
	}
	return nil
}
func directPeerIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
