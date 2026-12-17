package main

import (
	"context"
	"form/config"
	"form/internal/auth"
	"form/internal/cleanup"
	"form/internal/database"
	"form/internal/handlers"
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
	uploadRepo := repository.NewUploadRepository(pool)

	if cfg.UploadCleanupInterval > 0 {
		cleaner := &cleanup.Uploads{Repo: uploadRepo, Store: store, TTL: cfg.UploadOrphanTTL}
		cleaner.Start(context.Background(), cfg.UploadCleanupInterval)
	}

	r.GET("/health", handlers.Health(pool))

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	requireAuth := middleware.RequireAuth(tokens)

	r.POST("/auth/login", handlers.Login(userRepo, tokens))
	r.GET("/auth/me", requireAuth, handlers.Me(userRepo))

	if cfg.AllowSignup {
		r.POST("/users", handlers.CreateUser(userRepo))
	} else {
		r.POST("/users", handlers.SignupDisabled)
	}

	users := r.Group("/users", requireAuth)
	users.GET("", handlers.ListUsers(userRepo))
	users.GET("/:id", handlers.GetUser(userRepo))
	users.PATCH("/:id", handlers.UpdateUser(userRepo))
	users.DELETE("/:id", handlers.DeleteUser(userRepo))

	forms := r.Group("/forms", requireAuth)
	forms.POST("", handlers.CreateForm(formRepo))
	forms.GET("", handlers.ListForms(formRepo))
	forms.GET("/:id", handlers.GetForm(formRepo))
	forms.PUT("/:id", handlers.UpdateForm(formRepo))
	forms.DELETE("/:id", handlers.DeleteForm(formRepo))

	forms.POST("/:id/publish", handlers.PublishForm(formRepo))
	forms.POST("/:id/close", handlers.CloseForm(formRepo))
	forms.GET("/:id/versions", handlers.ListFormVersions(formRepo))

	forms.GET("/:id/responses", handlers.ListResponses(formRepo, responseRepo))
	forms.GET("/:id/responses/:responseId", handlers.GetResponse(formRepo, responseRepo))
	forms.DELETE("/:id/responses/:responseId", handlers.DeleteResponse(formRepo, responseRepo))

	r.POST("/uploads", requireAuth, handlers.CreateUpload(store, uploadRepo))
	r.GET("/files/:id", handlers.ServeFile(store, uploadRepo))
	r.HEAD("/files/:id", handlers.ServeFile(store, uploadRepo))

	r.GET("/public/forms/:id", handlers.GetPublicForm(formRepo))
	r.POST("/public/forms/:id/responses", handlers.SubmitResponse(formRepo, responseRepo))

	r.Run(":" + cfg.Port)
}
