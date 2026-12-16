package nginxauth

import (
	"context"
	"net/http"
	"time"
)

func (h *handler) claims(ctx context.Context, token string) (map[string]any, bool) {
	c, err := h.verifier.VerifySignature(ctx, token)
	if err != nil || c["iss"] != h.cfg.Issuer {
		return nil, false
	}
	sub, _ := c["sub"].(string)
	iat, _ := c["iat"].(float64)
	now := float64(time.Now().Unix())
	if sub == "" || iat <= 0 || iat > now+30 {
		return nil, false
	}
	if v, exists := c["nbf"]; exists {
		n, ok := v.(float64)
		if !ok || n > now {
			return nil, false
		}
	}
	if v, exists := c["exp"]; exists {
		exp, ok := v.(float64)
		if !ok || exp <= now {
			return nil, false
		}
	}
	if azp, exists := c["azp"]; exists && azp != h.cfg.ClientID {
		return nil, false
	}
	switch aud := c["aud"].(type) {
	case string:
		return c, aud == h.cfg.ClientID
	case []any:
		if len(aud) > 1 && c["azp"] != h.cfg.ClientID {
			return nil, false
		}
		for _, id := range aud {
			if id == h.cfg.ClientID {
				return c, true
			}
		}
	}
	return nil, false
}

func (h *handler) backchannel(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil || len(r.PostForm["logout_token"]) != 1 {
		w.WriteHeader(400)
		return
	}
	claims, ok := h.claims(r.Context(), r.PostForm.Get("logout_token"))
	events, _ := claims["events"].(map[string]any)
	event, eventOK := events["http://schemas.openid.net/event/backchannel-logout"].(map[string]any)
	_, hasNonce := claims["nonce"]
	jti, _ := claims["jti"].(string)
	issued, _ := claims["iat"].(float64)
	deadline := time.Unix(int64(issued), 0).Add(5 * time.Minute)
	if !ok || !eventOK || len(event) != 0 || hasNonce || jti == "" || !time.Now().Before(deadline) {
		w.WriteHeader(400)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	// Idempotent retries must never terminate sessions created after first delivery.
	if _, seen := h.replay[jti]; !seen {
		h.replay[jti] = deadline
		for key, s := range h.sessions {
			if s.user.Subject == claims["sub"] {
				delete(h.sessions, key)
			}
		}
	}
	w.WriteHeader(200)
}
