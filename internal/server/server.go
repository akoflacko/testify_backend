package server

import (
	"fmt"
	"net/http"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"server/internal/config"
	"server/internal/controllers"
	"server/internal/database"
	"server/internal/repositories"
	"server/internal/services"
	"server/internal/utils"
)

type Server struct {
	cfg       *config.Config
	db        database.Service
	jwt       *utils.JWT
	startTime time.Time
}

func NewServer(
	cfg *config.Config,
) *http.Server {
	db := database.New(cfg)
	jwt := utils.NewJWT(
		&cfg.JWT,
	)

	NewServer := &Server{
		cfg:       cfg,
		db:        db,
		startTime: time.Now(),
		jwt:       jwt,
	}

	gormDB := db.GetDB()

	usersRepository := repositories.NewUserRepository(gormDB)
	otpRepository := repositories.NewOtpRepository(gormDB)
	resetPasswordTokenRepository := repositories.NewResetPasswordTokenRepository(gormDB)

	smsService := services.NewSmsService(cfg)
	authService := services.NewAuthService(usersRepository, otpRepository, resetPasswordTokenRepository, *smsService, jwt, cfg)

	authController := controllers.NewAuthController(authService)

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%v", cfg.Server.Host, cfg.Server.Port),
		Handler:      NewServer.RegisterRoutes(authController),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
