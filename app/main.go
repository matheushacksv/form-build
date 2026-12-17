package main

import (
	"context"
	"form/config"
	"form/internal/auth"
	"form/internal/cleanup"
	"form/internal/database"
	"form/internal/handlers"
	"form/internal/integrations"
	"form/internal/middleware"
	"form/internal/repository"
	"form/internal/storage"
	"form/migrations"
	"log"

	"github.com/gin-gonic/gin"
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

	userRepo := repository.NewUserRepository(pool)
	formRepo := repository.NewFormRepository(pool)
	responseRepo := repository.NewResponseRepository(pool)
	integrationService := integrations.New(pool)
	go integrationService.Start(context.Background())
	uploadRepo := repository.NewUploadRepository(pool)
	analyticsRepo := repository.NewAnalyticsRepository(pool)

	if cfg.UploadCleanupInterval > 0 {
		cleaner := &cleanup.Uploads{Repo: uploadRepo, Store: store, TTL: cfg.UploadOrphanTTL}
		cleaner.Start(context.Background(), cfg.UploadCleanupInterval)
	}

	r.GET("/health", handlers.Health(pool))

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	requireAuth := middleware.RequireAuth(tokens, userRepo.SessionCheck)

	r.POST("/auth/login", handlers.Login(userRepo, tokens))
	r.GET("/auth/me", requireAuth, handlers.Me(userRepo))
	r.POST("/auth/refresh", requireAuth, handlers.Refresh(tokens))
	r.GET("/me/integrations/pipedrive", requireAuth, handlers.PipedriveConnection(integrationService))
	r.PUT("/me/integrations/pipedrive", requireAuth, handlers.SavePipedriveConnection(integrationService))
	r.DELETE("/me/integrations/pipedrive", requireAuth, handlers.DeletePipedriveConnection(integrationService))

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
	forms.DELETE("/:id", handlers.DeleteForm(formRepo))

	forms.POST("/:id/duplicate", handlers.DuplicateForm(formRepo))
	forms.POST("/:id/publish", handlers.PublishForm(formRepo))
	forms.POST("/:id/close", handlers.CloseForm(formRepo))
	forms.GET("/:id/versions", handlers.ListFormVersions(formRepo))
	integrationHandlers := handlers.RegisterIntegrations(formRepo, integrationService)
	forms.GET("/:id/integrations", integrationHandlers.List)
	forms.POST("/:id/integrations", integrationHandlers.Save)
	forms.PUT("/:id/integrations/:iid", integrationHandlers.Save)
	forms.DELETE("/:id/integrations/:iid", integrationHandlers.Delete)
	forms.POST("/:id/integrations/:iid/test", integrationHandlers.Test)
	forms.GET("/:id/integrations/:iid/deliveries", integrationHandlers.Deliveries)
	forms.POST("/:id/integrations/:iid/deliveries/:did/retry", integrationHandlers.Retry)
	forms.POST("/:id/integrations/pipedrive/pipelines", integrationHandlers.Pipelines)
	forms.POST("/:id/integrations/pipedrive/fields", integrationHandlers.PipedriveFields)
	forms.POST("/:id/integrations/pipedrive/users", integrationHandlers.PipedriveUsers)

	forms.GET("/:id/responses", handlers.ListResponses(formRepo, responseRepo))
	forms.GET("/:id/responses/:responseId", handlers.GetResponse(formRepo, responseRepo))
	forms.DELETE("/:id/responses/:responseId", handlers.DeleteResponse(formRepo, responseRepo))

	forms.GET("/:id/analytics", handlers.GetAnalytics(formRepo, analyticsRepo))

	r.POST("/uploads", requireAuth, handlers.CreateUpload(store, uploadRepo))
	r.GET("/files/:id", handlers.ServeFile(store, uploadRepo))
	r.HEAD("/files/:id", handlers.ServeFile(store, uploadRepo))

	r.GET("/public/forms/:id", handlers.GetPublicForm(formRepo))
	r.POST("/public/forms/:id/responses", handlers.SubmitResponse(formRepo, responseRepo, integrationService.EnqueueResponse))
	r.POST("/public/forms/:id/events", handlers.TrackEvent(formRepo, analyticsRepo))

	r.Run(":" + cfg.Port)
}
