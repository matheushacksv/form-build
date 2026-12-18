package main

import (
	"bufio"
	"context"
	"fmt"
	"form/config"
	"form/internal/auth"
	"form/internal/booking"
	"form/internal/cleanup"
	"form/internal/database"
	"form/internal/handlers"
	"form/internal/integrations"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"form/internal/storage"
	"form/migrations"
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	gin.SetMode(cfg.GinMode)
	r := gin.Default()

	pool, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := database.Migrate(context.Background(), pool, migrations.FS); err != nil {
		log.Fatal(err)
	}

	if len(os.Args) > 1 {
		if len(os.Args) != 5 || os.Args[1] != "create-company" {
			log.Fatal("api create-company EMPRESA NOME EMAIL < senha")
		}
		email := os.Args[4]
		if binding.Validator.ValidateStruct(struct {
			Email string `binding:"required,email"`
		}{email}) != nil || strings.TrimSpace(os.Args[2]) == "" || strings.TrimSpace(os.Args[3]) == "" {
			log.Fatal("Empresa, nome ou e-mail inválido")
		}
		input := bufio.NewScanner(os.Stdin)
		if !input.Scan() || len(input.Bytes()) < 8 {
			log.Fatal("Informe uma senha de pelo menos 8 caracteres na entrada padrão")
		}
		hash, err := bcrypt.GenerateFromPassword(input.Bytes(), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal(err)
		}
		user := &models.User{Name: os.Args[3], Email: email, PasswordHash: string(hash)}
		if err := repository.NewUserRepository(pool).CreateWithCompany(context.Background(), user, os.Args[2]); err != nil {
			log.Fatal(err)
		}
		fmt.Println(user.CompanyID)
		return
	}
	store, err := storage.New(context.Background(), storage.Config{
		Endpoint:  cfg.MinioEndpoint,
		AccessKey: cfg.MinioUser,
		SecretKey: cfg.MinioPassword,
		Bucket:    cfg.MinioBucket,
		UseSSL:    cfg.MinioUseSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	integrationService := integrations.New(pool)
	go integrationService.Start(context.Background())
	if cfg.UploadCleanupInterval > 0 {
		cleaner := &cleanup.Uploads{Repo: repository.NewUploadRepository(pool), Store: store, TTL: cfg.UploadOrphanTTL}
		cleaner.Start(context.Background(), cfg.UploadCleanupInterval)
	}
	go registerRoutes(r, cfg, pool, store, integrationService).Start(context.Background())
	r.Run(":" + cfg.Port)
}

// registerRoutes returns the booking service, whose background retries main starts.
func registerRoutes(r *gin.Engine, cfg *config.Config, pool *pgxpool.Pool, store *storage.Storage, integrationService *integrations.Service) *booking.Service {
	userRepo := repository.NewUserRepository(pool)
	formRepo := repository.NewFormRepository(pool)
	experimentRepo := repository.NewExperimentRepository(pool)
	responseRepo := repository.NewResponseRepository(pool)
	uploadRepo := repository.NewUploadRepository(pool)
	analyticsRepo := repository.NewAnalyticsRepository(pool)
	r.GET("/health", handlers.Health(pool))

	google, err := booking.NewGoogle(cfg.GoogleServiceAccount, cfg.GoogleCompanies)
	if err != nil {
		log.Fatal(err)
	}
	bookingService := booking.New(pool, google, integrationService, booking.NewSigner(cfg.JWTSecret))

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	requireAuth := middleware.RequireAuth(tokens, userRepo.SessionCheck)

	handlers.RegisterTeam(r, requireAuth, userRepo, tokens)
	r.POST("/auth/login", handlers.Login(userRepo, tokens))
	r.GET("/auth/me", requireAuth, handlers.Me(userRepo))
	r.POST("/auth/refresh", requireAuth, handlers.Refresh(tokens))
	r.GET("/me/integrations/pipedrive", requireAuth, middleware.RequireAdmin, handlers.PipedriveConnection(integrationService))
	r.PUT("/me/integrations/pipedrive", requireAuth, middleware.RequireAdmin, handlers.SavePipedriveConnection(integrationService))
	r.DELETE("/me/integrations/pipedrive", requireAuth, middleware.RequireAdmin, handlers.DeletePipedriveConnection(integrationService))

	if cfg.AllowSignup {
		r.POST("/users", handlers.CreateUser(userRepo))
	} else {
		r.POST("/users", handlers.SignupDisabled)
	}

	users := r.Group("/users", requireAuth)
	users.GET("/:id", handlers.GetUser(userRepo))
	users.PATCH("/:id", handlers.UpdateUser(userRepo, tokens))
	users.DELETE("/:id", handlers.DeleteUser(userRepo))

	forms := r.Group("/forms", requireAuth)
	forms.POST("", handlers.CreateForm(formRepo))
	forms.GET("", handlers.ListForms(formRepo))
	forms.GET("/:id", handlers.GetForm(formRepo))
	forms.PUT("/:id", handlers.UpdateForm(formRepo))
	forms.DELETE("/:id", middleware.RequireAdmin, handlers.DeleteForm(formRepo))

	forms.POST("/:id/duplicate", handlers.DuplicateForm(formRepo))
	forms.POST("/:id/publish", handlers.PublishForm(formRepo))
	forms.POST("/:id/close", handlers.CloseForm(formRepo))
	forms.GET("/:id/versions", handlers.ListFormVersions(formRepo))
	forms.GET("/:id/experiment", handlers.GetExperiment(experimentRepo))
	forms.POST("/:id/experiment", handlers.CreateExperiment(experimentRepo))
	forms.POST("/:id/experiment/start", handlers.StartExperiment(experimentRepo))
	forms.POST("/:id/experiment/finish", handlers.FinishExperiment(experimentRepo))
	forms.DELETE("/:id/experiment", handlers.DiscardExperiment(experimentRepo))
	integrationHandlers := handlers.RegisterIntegrations(formRepo, integrationService)
	forms.GET("/:id/integrations", middleware.RequireAdmin, integrationHandlers.List)
	forms.POST("/:id/integrations", middleware.RequireAdmin, integrationHandlers.Save)
	forms.PUT("/:id/integrations/:iid", middleware.RequireAdmin, integrationHandlers.Save)
	forms.DELETE("/:id/integrations/:iid", middleware.RequireAdmin, integrationHandlers.Delete)
	forms.POST("/:id/integrations/:iid/test", middleware.RequireAdmin, integrationHandlers.Test)
	forms.GET("/:id/integrations/:iid/deliveries", middleware.RequireAdmin, integrationHandlers.Deliveries)
	forms.POST("/:id/integrations/:iid/deliveries/:did/retry", middleware.RequireAdmin, integrationHandlers.Retry)
	forms.POST("/:id/integrations/pipedrive/pipelines", middleware.RequireAdmin, integrationHandlers.Pipelines)
	forms.POST("/:id/integrations/pipedrive/fields", middleware.RequireAdmin, integrationHandlers.PipedriveFields)
	forms.POST("/:id/integrations/pipedrive/users", middleware.RequireAdmin, integrationHandlers.PipedriveUsers)

	forms.GET("/:id/responses", handlers.ListResponses(formRepo, responseRepo))
	forms.GET("/:id/responses/:responseId", handlers.GetResponse(formRepo, responseRepo))
	forms.DELETE("/:id/responses/:responseId", middleware.RequireAdmin, handlers.DeleteResponse(formRepo, responseRepo))

	bookingHandlers := handlers.RegisterBooking(formRepo, bookingService)
	forms.GET("/:id/booking", middleware.RequireAdmin, bookingHandlers.GetConfig)
	forms.PUT("/:id/booking", middleware.RequireAdmin, bookingHandlers.SaveConfig)
	bookingAdmin := r.Group("/booking", requireAuth, middleware.RequireAdmin)
	bookingAdmin.GET("/sellers", bookingHandlers.ListSellers)
	bookingAdmin.POST("/sellers", bookingHandlers.CreateSeller)
	bookingAdmin.PUT("/sellers/:id", bookingHandlers.UpdateSeller)
	bookingAdmin.DELETE("/sellers/:id", bookingHandlers.DeleteSeller)
	bookingAdmin.GET("/pipedrive-users", bookingHandlers.PipedriveUsers)
	bookingAdmin.GET("/deal-labels", bookingHandlers.DealLabels)

	forms.GET("/:id/analytics", handlers.GetAnalytics(formRepo, analyticsRepo))

	r.POST("/uploads", requireAuth, handlers.CreateUpload(store, uploadRepo))
	r.GET("/files/:id", handlers.ServeFile(store, uploadRepo))
	r.HEAD("/files/:id", handlers.ServeFile(store, uploadRepo))

	r.GET("/public/forms/:id", handlers.GetPublicForm(formRepo))
	r.POST("/public/forms/:id/responses", handlers.SubmitResponse(formRepo, responseRepo, bookingService, integrationService.EnqueueResponse))
	r.POST("/public/forms/:id/events", handlers.TrackEvent(formRepo, analyticsRepo))
	r.POST("/public/bookings/slots", bookingHandlers.Slots)
	r.POST("/public/bookings", bookingHandlers.Book)
	return bookingService
}
