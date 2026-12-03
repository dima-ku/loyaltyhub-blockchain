package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"loyaltyhub/internal/auth"
	"loyaltyhub/internal/blockchain"
	"loyaltyhub/internal/store"
)

type API struct {
	store  *store.Store
	chain  blockchain.Client
	tokens *auth.Manager
	log    *slog.Logger
}

func New(repository *store.Store, chain blockchain.Client, tokens *auth.Manager, log *slog.Logger) http.Handler {
	a := &API{store: repository, chain: chain, tokens: tokens, log: log}
	r := chi.NewRouter()
	r.Use(a.requestID, a.recoverer, a.logging)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", a.ready)
	r.Get("/openapi.yaml", serveOpenAPI)
	r.Get("/docs", docsRedirect)
	r.Get("/docs/", docs)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register/client", a.registerClient)
		r.Post("/auth/register/partner", a.registerPartner)
		r.Post("/auth/login", a.login)
		r.Get("/partners", a.publicPartners)
		r.Group(func(r chi.Router) {
			r.Use(a.require())
			r.Get("/me", a.me)
		})
		r.Group(func(r chi.Router) {
			r.Use(a.require("client"))
			r.Get("/client/wallet", a.wallet)
			r.Get("/client/operations", a.clientHistory)
			r.Get("/client/redemptions", a.clientRedemptions)
			r.Post("/client/redemptions", a.createRedemption)
		})
		r.Group(func(r chi.Router) {
			r.Use(a.require("partner"))
			r.Get("/partner/profile", a.partnerProfile)
			r.Get("/partner/purchases", a.purchases)
			r.Post("/partner/purchases", a.createPurchase)
			r.Get("/partner/redemptions", a.partnerRedemptions)
			r.Post("/partner/redemptions/{id}/confirm", a.confirmRedemption)
			r.Post("/partner/redemptions/{id}/reject", a.rejectRedemption)
			r.Get("/partner/settlements", a.settlements)
		})
		r.Group(func(r chi.Router) {
			r.Use(a.require("admin"))
			r.Get("/admin/partners", a.adminPartners)
			r.Patch("/admin/partners/{id}", a.updatePartner)
			r.Get("/admin/operations/failed", a.failedOperations)
			r.Post("/admin/operations/{id}/retry", a.retryOperation)
		})
	})
	return r
}

func (a *API) registerClient(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &input) {
		return
	}
	if strings.TrimSpace(input.Name) == "" || !validEmail(input.Email) || len(input.Password) < 8 {
		fail(w, r, http.StatusBadRequest, "validation_error", "name, valid email and password of at least 8 characters are required")
		return
	}
	user, err := a.store.RegisterClient(r.Context(), input.Name, input.Email, input.Password)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func (a *API) registerPartner(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RepresentativeName string `json:"representative_name"`
		CompanyName        string `json:"company_name"`
		Email              string `json:"email"`
		Password           string `json:"password"`
	}
	if !decode(w, r, &input) {
		return
	}
	if strings.TrimSpace(input.RepresentativeName) == "" || strings.TrimSpace(input.CompanyName) == "" || !validEmail(input.Email) || len(input.Password) < 8 {
		fail(w, r, http.StatusBadRequest, "validation_error", "representative_name, company_name, valid email and password of at least 8 characters are required")
		return
	}
	user, partner, err := a.store.RegisterPartner(r.Context(), input.RepresentativeName, input.CompanyName, input.Email, input.Password)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user, "partner": partner})
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &input) {
		return
	}
	user, err := a.store.UserByEmail(r.Context(), input.Email)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		fail(w, r, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		return
	}
	token, err := a.tokens.Issue(auth.Identity{UserID: user.ID, Role: user.Role, PartnerID: user.PartnerID})
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": 86400, "user": user})
}

func (a *API) publicPartners(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	items, err := a.store.ListPartners(r.Context(), "active", limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "limit": limit, "offset": offset})
}
func (a *API) adminPartners(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	status := r.URL.Query().Get("status")
	if status != "" && status != "pending" && status != "active" && status != "inactive" {
		fail(w, r, 400, "validation_error", "invalid status")
		return
	}
	items, err := a.store.ListPartners(r.Context(), status, limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}
func (a *API) me(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	user, err := a.store.UserByID(r.Context(), id.UserID)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, 200, user)
}

func (a *API) wallet(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	onChainBalance, err := a.chain.BalanceOf(r.Context(), id.UserID)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	if err = a.store.SyncWalletBalance(r.Context(), id.UserID, onChainBalance); err != nil {
		a.storeError(w, r, err)
		return
	}
	balance, reserved, err := a.store.Wallet(r.Context(), id.UserID)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	supply, err := a.chain.TotalSupply(r.Context())
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"balance": balance, "reserved": reserved, "available": balance - reserved, "total_supply": supply})
}
func (a *API) clientHistory(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	limit, offset := pagination(r)
	items, err := a.store.ClientHistory(r.Context(), id.UserID, limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}
func (a *API) clientRedemptions(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	limit, offset := pagination(r)
	items, err := a.store.ListRedemptions(r.Context(), "client_id", id.UserID, limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (a *API) createRedemption(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	var input struct {
		PartnerID uuid.UUID `json:"partner_id"`
		AmountLT  int64     `json:"amount_lt"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.PartnerID == uuid.Nil || input.AmountLT <= 0 {
		fail(w, r, 400, "validation_error", "partner_id and positive amount_lt are required")
		return
	}
	onChainBalance, err := a.chain.BalanceOf(r.Context(), id.UserID)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	if err = a.store.SyncWalletBalance(r.Context(), id.UserID, onChainBalance); err != nil {
		a.storeError(w, r, err)
		return
	}
	value, err := a.store.CreateRedemption(r.Context(), id.UserID, input.PartnerID, input.AmountLT)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, 201, value)
}

func (a *API) partnerProfile(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	value, err := a.store.PartnerByID(r.Context(), *id.PartnerID)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, 200, value)
}
func (a *API) purchases(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	limit, offset := pagination(r)
	items, err := a.store.ListPurchases(r.Context(), *id.PartnerID, limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}
func (a *API) createPurchase(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	var input struct {
		ExternalID  string `json:"external_id"`
		ClientEmail string `json:"client_email"`
		AmountRUB   int64  `json:"amount_rub"`
	}
	if !decode(w, r, &input) {
		return
	}
	if strings.TrimSpace(input.ExternalID) == "" || !validEmail(input.ClientEmail) || input.AmountRUB <= 0 || input.AmountRUB > 1_000_000_000 {
		fail(w, r, 400, "validation_error", "external_id, client_email and amount_rub between 1 and 1000000000 are required")
		return
	}
	value, err := a.store.CreatePurchase(r.Context(), *id.PartnerID, input.ExternalID, input.ClientEmail, input.AmountRUB)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, 201, value)
}
func (a *API) partnerRedemptions(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	limit, offset := pagination(r)
	items, err := a.store.ListRedemptions(r.Context(), "partner_id", *id.PartnerID, limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}
func (a *API) confirmRedemption(w http.ResponseWriter, r *http.Request) {
	a.decideRedemption(w, r, true)
}
func (a *API) rejectRedemption(w http.ResponseWriter, r *http.Request) {
	a.decideRedemption(w, r, false)
}
func (a *API) decideRedemption(w http.ResponseWriter, r *http.Request, approve bool) {
	id, _ := auth.FromContext(r.Context())
	redemptionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, r, 400, "validation_error", "invalid redemption id")
		return
	}
	value, err := a.store.DecideRedemption(r.Context(), *id.PartnerID, redemptionID, approve)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, 200, value)
}
func (a *API) settlements(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.FromContext(r.Context())
	value, err := a.chain.Obligations(r.Context(), *id.PartnerID)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, value)
}

func (a *API) updatePartner(w http.ResponseWriter, r *http.Request) {
	partnerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, r, 400, "validation_error", "invalid partner id")
		return
	}
	var input struct {
		Status       string `json:"status"`
		BonusPercent int    `json:"bonus_percent"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Status != "active" && input.Status != "inactive" {
		fail(w, r, 400, "validation_error", "status must be active or inactive")
		return
	}
	if input.Status == "active" && (input.BonusPercent < 1 || input.BonusPercent > 100) {
		fail(w, r, 400, "validation_error", "bonus_percent must be between 1 and 100")
		return
	}
	if _, err = a.store.PartnerByID(r.Context(), partnerID); err != nil {
		a.storeError(w, r, err)
		return
	}
	if input.Status == "active" {
		err = a.chain.ActivatePartner(r.Context(), partnerID)
	} else {
		err = a.chain.DeactivatePartner(r.Context(), partnerID)
	}
	if err != nil {
		a.internal(w, r, err)
		return
	}
	if err = a.store.SetPartner(r.Context(), partnerID, input.Status, input.BonusPercent); err != nil {
		a.storeError(w, r, err)
		return
	}
	value, _ := a.store.PartnerByID(r.Context(), partnerID)
	writeJSON(w, 200, value)
}
func (a *API) failedOperations(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	items, err := a.store.ListFailedOperations(r.Context(), limit, offset)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}
func (a *API) retryOperation(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, r, 400, "validation_error", "invalid operation id")
		return
	}
	if err = a.store.RetryOperation(r.Context(), id); err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, 202, map[string]string{"status": "queued"})
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := a.store.Pool.Ping(ctx); err != nil {
		fail(w, r, 503, "not_ready", "Database is unavailable")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}

func (a *API) require(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				fail(w, r, 401, "unauthorized", "Bearer token is required")
				return
			}
			identity, err := a.tokens.Parse(strings.TrimPrefix(header, "Bearer "))
			if err != nil {
				fail(w, r, 401, "unauthorized", "Bearer token is invalid or expired")
				return
			}
			if len(roles) > 0 && !contains(roles, identity.Role) {
				fail(w, r, 403, "forbidden", "This endpoint is not available for your role")
				return
			}
			next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), identity)))
		})
	}
}

func (a *API) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(withRequestID(r.Context(), id)))
	})
}
func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				a.log.Error("panic", "value", value, "request_id", requestID(r))
				fail(w, r, 500, "internal_error", "Internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func (a *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		a.log.Info("request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start), "request_id", requestID(r))
	})
}

func (a *API) storeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		fail(w, r, 404, "not_found", "Resource not found")
	case errors.Is(err, store.ErrConflict):
		fail(w, r, 409, "conflict", "Resource already exists")
	case errors.Is(err, store.ErrForbidden):
		fail(w, r, 403, "forbidden", "Operation is not allowed")
	case errors.Is(err, store.ErrInsufficientBalance):
		fail(w, r, 409, "insufficient_balance", "Not enough available LT")
	case errors.Is(err, store.ErrInvalidState):
		fail(w, r, 409, "invalid_state", "Operation is not allowed in the current state")
	default:
		a.internal(w, r, err)
	}
}
func (a *API) internal(w http.ResponseWriter, r *http.Request, err error) {
	a.log.Error("request failed", "error", err, "request_id", requestID(r))
	fail(w, r, 500, "internal_error", "Internal server error")
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		fail(w, r, 400, "invalid_json", "Request body must be valid JSON: "+err.Error())
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		fail(w, r, 400, "invalid_json", "Request body must contain one JSON object")
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}, "request_id": requestID(r)})
}
func pagination(r *http.Request) (int, int) {
	limit := parseInt(r.URL.Query().Get("limit"), 50)
	offset := parseInt(r.URL.Query().Get("offset"), 0)
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
func parseInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
func validEmail(value string) bool {
	parts := strings.Split(strings.TrimSpace(value), "@")
	return len(parts) == 2 && parts[0] != "" && strings.Contains(parts[1], ".")
}
func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
func docsRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/docs/", http.StatusMovedPermanently)
}
func docs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, swaggerHTML)
}

const swaggerHTML = `<!doctype html><html><head><meta charset="utf-8"><title>LoyaltyHub API</title><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:'/openapi.yaml',dom_id:'#swagger-ui',persistAuthorization:true})</script></body></html>`
