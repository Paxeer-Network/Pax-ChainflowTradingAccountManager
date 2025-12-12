package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/chainflow/accountmanager/internal/api/handlers"
	"github.com/chainflow/accountmanager/internal/api/middleware"
	"github.com/chainflow/accountmanager/internal/config"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/chainflow/accountmanager/internal/websocket"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
)

// Server represents the HTTP server
type Server struct {
	config           *config.Config
	logger           *zerolog.Logger
	httpServer       *http.Server
	wsServer         *websocket.Server
	userService      *services.UserService
	walletService    *services.WalletService
	kycService       *services.KYCService
	programService   *services.ProgramService
	promotionService *services.PromotionService
}

// NewServer creates a new HTTP server
func NewServer(
	cfg *config.Config,
	logger *zerolog.Logger,
	userService *services.UserService,
	walletService *services.WalletService,
	kycService *services.KYCService,
	programService *services.ProgramService,
	promotionService *services.PromotionService,
) *Server {
	// Create WebSocket server with local pub/sub (use Redis in production)
	pubsub := websocket.NewLocalPubSub()
	wsServer := websocket.NewServer(&cfg.WebSocket, &cfg.JWT, logger, pubsub)

	return &Server{
		config:           cfg,
		logger:           logger,
		wsServer:         wsServer,
		userService:      userService,
		walletService:    walletService,
		kycService:       kycService,
		programService:   programService,
		promotionService: promotionService,
	}
}

// Start starts the HTTP server
func (s *Server) Start(ctx context.Context) error {
	router := s.setupRouter()

	s.httpServer = &http.Server{
		Addr:         s.config.Server.Address,
		Handler:      router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
		IdleTimeout:  s.config.Server.IdleTimeout,
	}

	// Start WebSocket server
	if s.config.WebSocket.Enabled {
		s.wsServer.Start(ctx)
	}

	s.logger.Info().
		Str("address", s.config.Server.Address).
		Msg("Starting HTTP server")

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// Stop gracefully shuts down the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info().Msg("Shutting down HTTP server")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	return nil
}

// setupRouter configures the Chi router with middleware and routes
func (s *Server) setupRouter() http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logger(s.logger))
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Compress(5))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.config.CORS.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID", "Idempotency-Key"},
		ExposedHeaders:   []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check (no auth required)
	r.Get("/health", s.healthCheck)

	// WebSocket endpoint
	if s.config.WebSocket.Enabled {
		r.Get("/ws", s.wsServer.HandleConnection)
	}

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		s.setupAPIRoutes(r)
	})

	return r
}

// setupAPIRoutes configures the API routes
func (s *Server) setupAPIRoutes(r chi.Router) {
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(s.userService, s.walletService, s.logger, &s.config.JWT, &s.config.SIWE)
	userHandler := handlers.NewUserHandler(s.userService, s.logger)
	walletHandler := handlers.NewWalletHandler(s.walletService, s.logger, &s.config.SIWE)
	kycHandler := handlers.NewKYCHandler(s.kycService, s.logger, &s.config.KYC)
	programHandler := handlers.NewProgramHandler(s.programService, s.logger)
	promotionHandler := handlers.NewPromotionHandler(s.promotionService, s.logger)

	// Authentication middleware
	authMiddleware := middleware.NewAuthMiddleware(s.logger, &s.config.JWT)

	// Authentication routes (no auth required)
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/wallet/challenge", authHandler.RequestWalletChallenge)
		r.Post("/wallet/verify", authHandler.VerifyWalletSignature)
		
		// Authenticated auth routes
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)
			r.Post("/refresh", authHandler.RefreshToken)
			r.Post("/logout", authHandler.Logout)
		})
	})

	// User routes (authenticated)
	r.Route("/users", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		
		r.Get("/me", userHandler.GetCurrentUser)
		r.Patch("/me", userHandler.UpdateCurrentUser)
		r.Get("/me/preferences", userHandler.GetUserPreferences)
		r.Put("/me/preferences", userHandler.UpdateUserPreferences)
	})

	// Wallet routes (authenticated)
	r.Route("/wallets", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		
		r.Get("/", walletHandler.ListWallets)
		r.Post("/", walletHandler.LinkWallet)
		r.Delete("/{wallet_id}", walletHandler.UnlinkWallet)
		r.Post("/{wallet_id}/set-primary", walletHandler.SetPrimaryWallet)
	})

	// KYC routes (authenticated)
	r.Route("/kyc", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		
		r.Get("/status", kycHandler.GetKYCStatus)
		r.Post("/initiate", kycHandler.InitiateKYC)
	})

	// Program routes
	r.Route("/programs", func(r chi.Router) {
		// Public routes
		r.Get("/", programHandler.ListPrograms)
		r.Get("/{program_id}", programHandler.GetProgram)
		
		// Authenticated routes
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)
			
			r.Get("/enrollments", programHandler.ListEnrollments)
			r.Post("/{program_id}/enroll", programHandler.EnrollInProgram)
		})
	})

	// Promotion routes (authenticated)
	r.Route("/promotion", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		
		r.Get("/requests", promotionHandler.ListPromotionRequests)
		r.Post("/requests", promotionHandler.RequestPromotion)
		r.Get("/requests/{request_id}", promotionHandler.GetPromotionRequest)
	})
}

// healthCheck handles health check requests
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","service":"accountmanager","version":"2.0.0"}`))
}
