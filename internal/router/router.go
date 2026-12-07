package router

import (
	"fmt"
	"net/http"
	"time"

	authget "API-portofolio-website/internal/features/auth/get"
	authset "API-portofolio-website/internal/features/auth/set"
	expget "API-portofolio-website/internal/features/experience/get"
	expset "API-portofolio-website/internal/features/experience/set"
	inqget "API-portofolio-website/internal/features/inquiry/get"
	inqset "API-portofolio-website/internal/features/inquiry/set"
	marqueeget "API-portofolio-website/internal/features/marquee/get"
	marqueeset "API-portofolio-website/internal/features/marquee/set"
	photoget "API-portofolio-website/internal/features/profilephoto/get"
	photoset "API-portofolio-website/internal/features/profilephoto/set"
	techget "API-portofolio-website/internal/features/technology/get"
	techset "API-portofolio-website/internal/features/technology/set"
	userget "API-portofolio-website/internal/features/user/get"
	userset "API-portofolio-website/internal/features/user/set"
	"API-portofolio-website/internal/helper"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/julienschmidt/httprouter"
)

// Dependencies holds shared dependencies injected into feature route registrars.
type Dependencies struct {
	DB               *pgxpool.Pool
	RateLimiter      *helper.RateLimiter
	WorkerPool       *helper.WorkerPool
	JWTAccessSecret  string
	JWTRefreshSecret string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
}

// New creates and configures the httprouter instance with global middlewares,
// custom 404/405 JSON handlers, and health check endpoint.
func New(deps Dependencies) http.Handler {
	r := httprouter.New()

	r.NotFound = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		endpoint := fmt.Sprintf("%s %s", req.Method, req.URL.Path)
		helper.NotFound(w, "Endpoint tidak ditemukan", endpoint)
	})

	r.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		endpoint := fmt.Sprintf("%s %s", req.Method, req.URL.Path)
		helper.RespondError(
			w,
			helper.StatusMethodNotAllowed,
			string(helper.ErrCategoryBadRequest),
			"Method HTTP tidak diizinkan untuk endpoint ini",
			endpoint,
			nil,
		)
	})

	r.GET("/health", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		dbStatus := "disconnected"
		if deps.DB != nil {
			if err := deps.DB.Ping(req.Context()); err == nil {
				dbStatus = "connected"
			}
		}

		helper.RespondSuccess(w, "Service is healthy", map[string]any{
			"status":   "ok",
			"database": dbStatus,
			"timezone": helper.WIBZoneName,
			"now":      helper.NowWIBTime(),
		})
	})

	// Feature-based route registration
	authGetRepo := authget.NewRepository(deps.DB)
	authGetSvc := authget.NewService(authGetRepo)
	authget.RegisterRoutes(r, authget.NewHandler(authGetSvc), deps.JWTAccessSecret)

	authSetRepo := authset.NewRepository(deps.DB)
	authSetSvc := authset.NewService(authSetRepo, deps.JWTAccessSecret, deps.JWTRefreshSecret, deps.JWTAccessTTL, deps.JWTRefreshTTL)
	authset.RegisterRoutes(r, authset.NewHandler(authSetSvc))

	if deps.DB != nil {
		helper.SetSessionValidator(authSetRepo.IsSessionActive)
	} else {
		helper.SetSessionValidator(nil)
	}

	userGetRepo := userget.NewRepository(deps.DB)
	userGetSvc := userget.NewService(userGetRepo)
	userget.RegisterRoutes(r, userget.NewHandler(userGetSvc), deps.JWTAccessSecret)

	userSetRepo := userset.NewRepository(deps.DB)
	userSetSvc := userset.NewService(userSetRepo)
	userset.RegisterRoutes(r, userset.NewHandler(userSetSvc), deps.JWTAccessSecret)

	expGetRepo := expget.NewRepository(deps.DB)
	expGetSvc := expget.NewService(expGetRepo)
	expget.RegisterRoutes(r, expget.NewHandler(expGetSvc))

	expSetRepo := expset.NewRepository(deps.DB)
	expSetSvc := expset.NewService(expSetRepo)
	expset.RegisterRoutes(r, expset.NewHandler(expSetSvc), deps.JWTAccessSecret)

	inqGetRepo := inqget.NewRepository(deps.DB)
	inqGetSvc := inqget.NewService(inqGetRepo)
	inqget.RegisterRoutes(r, inqget.NewHandler(inqGetSvc), deps.JWTAccessSecret)

	inqSetRepo := inqset.NewRepository(deps.DB)
	inqSetSvc := inqset.NewService(inqSetRepo)
	inqset.RegisterRoutes(r, inqset.NewHandler(inqSetSvc), deps.RateLimiter, deps.JWTAccessSecret)

	photoGetRepo := photoget.NewRepository(deps.DB)
	photoGetSvc := photoget.NewService(photoGetRepo)
	photoget.RegisterRoutes(r, photoget.NewHandler(photoGetSvc))

	photoSetRepo := photoset.NewRepository(deps.DB)
	photoSetSvc := photoset.NewService(photoSetRepo)
	photoset.RegisterRoutes(r, photoset.NewHandler(photoSetSvc), deps.JWTAccessSecret)

	marqueeGetRepo := marqueeget.NewRepository(deps.DB)
	marqueeGetSvc := marqueeget.NewService(marqueeGetRepo)
	marqueeget.RegisterRoutes(r, marqueeget.NewHandler(marqueeGetSvc))

	marqueeSetRepo := marqueeset.NewRepository(deps.DB)
	marqueeSetSvc := marqueeset.NewService(marqueeSetRepo)
	marqueeset.RegisterRoutes(r, marqueeset.NewHandler(marqueeSetSvc), deps.JWTAccessSecret)

	techGetRepo := techget.NewRepository(deps.DB)
	techGetSvc := techget.NewService(techGetRepo)
	techget.RegisterRoutes(r, techget.NewHandler(techGetSvc))

	techSetRepo := techset.NewRepository(deps.DB)
	techSetSvc := techset.NewService(techSetRepo)
	techset.RegisterRoutes(r, techset.NewHandler(techSetSvc), deps.JWTAccessSecret)

	// Serve locally uploaded files (e.g. /uploads/experiences/<filename>)
	r.ServeFiles("/uploads/*filepath", http.Dir("uploads"))

	var handler http.Handler = r
	handler = helper.ThrottleHandler(deps.RateLimiter, handler)
	handler = helper.RequestLoggerHandler(handler)
	handler = helper.RecoverHandler(handler)
	handler = helper.CORSHandler(handler)

	return handler
}
