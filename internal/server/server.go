package server

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/jmoiron/sqlx"

	"github.com/xyzcorp/football-backend/internal/auth"
	"github.com/xyzcorp/football-backend/internal/config"
	"github.com/xyzcorp/football-backend/internal/match"
	"github.com/xyzcorp/football-backend/internal/middleware"
	"github.com/xyzcorp/football-backend/internal/player"
	"github.com/xyzcorp/football-backend/internal/storage"
	"github.com/xyzcorp/football-backend/internal/team"
	"github.com/xyzcorp/football-backend/web"
)

const docsCSP = "default-src 'self'; script-src 'self' 'unsafe-inline' https://unpkg.com; style-src 'self' 'unsafe-inline' https://unpkg.com; img-src 'self' data: https:; font-src 'self' data: https://unpkg.com; connect-src 'self'"

func New(cfg *config.Config, db *sqlx.DB) (*gin.Engine, error) {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	registerJSONTagNames()

	imageStore, err := storage.NewImageStore(cfg.UploadDir, cfg.MaxUploadBytes)
	if err != nil {
		return nil, err
	}

	r := gin.New()
	r.MaxMultipartMemory = cfg.MaxUploadBytes
	r.Use(
		gin.Recovery(),
		middleware.SecureHeaders(),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.RateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst),
	)

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, tokens, cfg.BcryptCost)
	authHandler := auth.NewHandler(authService)

	teamRepo := team.NewRepository(db)
	teamHandler := team.NewHandler(team.NewService(teamRepo), imageStore, cfg.PublicBaseURL)

	playerRepo := player.NewRepository(db)
	playerHandler := player.NewHandler(player.NewService(playerRepo, teamRepo))

	matchRepo := match.NewRepository(db)
	matchHandler := match.NewHandler(match.NewService(matchRepo, teamRepo, playerRepo))

	indexHTML, err := web.Files.ReadFile("index.html")
	if err != nil {
		return nil, err
	}
	openAPISpec, err := web.Files.ReadFile("openapi.yaml")
	if err != nil {
		return nil, err
	}

	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Security-Policy", docsCSP)
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})
	r.GET("/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml", openAPISpec)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.Static("/media", cfg.UploadDir)

	api := r.Group("/api/v1")
	authHandler.RegisterRoutes(api)

	protected := api.Group("")
	protected.Use(middleware.Authenticate(tokens))
	teamHandler.RegisterRoutes(protected)
	playerHandler.RegisterRoutes(protected)
	matchHandler.RegisterRoutes(protected)

	return r, nil
}

func registerJSONTagNames() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}
