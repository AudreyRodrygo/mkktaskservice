package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/config"
	"github.com/Audrey_Rodrygo/mkktaskservice/internal/handler"
	appmw "github.com/Audrey_Rodrygo/mkktaskservice/internal/middleware"
	mysqlrepo "github.com/Audrey_Rodrygo/mkktaskservice/internal/repository/mysql"
	redisrepo "github.com/Audrey_Rodrygo/mkktaskservice/internal/repository/redis"
	"github.com/Audrey_Rodrygo/mkktaskservice/internal/service"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/email"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/jwt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("mysql open: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(cfg.DB.MaxOpenConns)
	db.SetMaxIdleConns(cfg.DB.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.DB.ConnMaxLifetime)

	if err := db.PingContext(pingCtx); err != nil {
		log.Fatalf("mysql ping: %v", err)
	}
	log.Println("connected to MySQL")

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()

	if err := rdb.Ping(pingCtx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}
	log.Println("connected to Redis")

	// сборка слоев: repo -> service -> handler
	tokens := jwt.NewManager(cfg.JWT.Secret, cfg.JWT.TTL)
	validate := validator.New()

	userRepo := mysqlrepo.NewUserRepo(db)
	teamRepo := mysqlrepo.NewTeamRepo(db)
	taskRepo := mysqlrepo.NewTaskRepo(db)
	commentRepo := mysqlrepo.NewCommentRepo(db)

	emailSender := email.NewBreakerSender(email.MockSender{})

	authService := service.NewAuthService(userRepo, tokens)
	teamService := service.NewTeamService(teamRepo, userRepo, emailSender)
	taskCache := redisrepo.NewTaskCache(rdb, cfg.Cache.TaskListTTL)
	taskService := service.NewTaskService(taskRepo, teamRepo, commentRepo, taskCache)
	statsService := service.NewStatsService(mysqlrepo.NewStatsRepo(db))

	authHandler := handler.NewAuthHandler(authService, validate)
	teamHandler := handler.NewTeamHandler(teamService, validate)
	taskHandler := handler.NewTaskHandler(taskService, validate)
	statsHandler := handler.NewStatsHandler(statsService)

	rateLimiter := appmw.NewRateLimiter(cfg.RateLimit.RequestsPerMinute)
	authLimiter := appmw.NewRateLimiter(20) // жестче: защита логина от перебора

	router := chi.NewRouter()
	router.Use(chimw.RequestID)
	router.Use(chimw.RealIP)
	router.Use(chimw.Logger)
	router.Use(chimw.Recoverer)
	router.Use(appmw.Metrics)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	router.Handle("/metrics", promhttp.Handler())

	router.Route("/api/v1", func(api chi.Router) {
		api.Group(func(public chi.Router) {
			public.Use(authLimiter.Middleware) // по IP, токена еще нет
			public.Post("/register", authHandler.Register)
			public.Post("/login", authHandler.Login)
		})

		// все что ниже — только с токеном; лимит после auth, чтобы считать по user id
		api.Group(func(private chi.Router) {
			private.Use(appmw.Auth(tokens))
			private.Use(rateLimiter.Middleware)

			private.Post("/teams", teamHandler.Create)
			private.Get("/teams", teamHandler.List)
			private.Post("/teams/{id}/invite", teamHandler.Invite)

			private.Post("/tasks", taskHandler.Create)
			private.Get("/tasks", taskHandler.List)
			private.Put("/tasks/{id}", taskHandler.Update)
			private.Get("/tasks/{id}/history", taskHandler.History)
			private.Post("/tasks/{id}/comments", taskHandler.AddComment)
			private.Get("/tasks/{id}/comments", taskHandler.ListComments)

			private.Get("/stats/team-summary", statsHandler.TeamSummary)
			private.Get("/stats/top-creators", statsHandler.TopCreators)
			private.Get("/stats/invalid-assignees", statsHandler.InvalidAssignees)
		})
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		log.Printf("server started on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Println("shutting down..")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("error shutting down: %v", err)
	}

	log.Println("shutdown complete")
}
