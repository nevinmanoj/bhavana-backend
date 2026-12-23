package app

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi"
	chimiddle "github.com/go-chi/chi/middleware"
	"github.com/go-chi/cors"
	postgres "github.com/nevinmanoj/bhavana-backend/internal/db/postgres"
	"github.com/nevinmanoj/bhavana-backend/internal/mail"
	"github.com/nevinmanoj/bhavana-backend/internal/middleware"
	"github.com/nevinmanoj/bhavana-backend/internal/validation"

	appDashboard "github.com/nevinmanoj/bhavana-backend/internal/app/dashboard"
	appEntry "github.com/nevinmanoj/bhavana-backend/internal/app/entry"
	appEvent "github.com/nevinmanoj/bhavana-backend/internal/app/event"
	appPlacement "github.com/nevinmanoj/bhavana-backend/internal/app/placement"
	appResult "github.com/nevinmanoj/bhavana-backend/internal/app/result"
	appSchool "github.com/nevinmanoj/bhavana-backend/internal/app/school"
	appScore "github.com/nevinmanoj/bhavana-backend/internal/app/score"
	appStats "github.com/nevinmanoj/bhavana-backend/internal/app/stats"
	appUser "github.com/nevinmanoj/bhavana-backend/internal/app/user"

	"github.com/nevinmanoj/bhavana-backend/internal/rbac"

	repoAccess "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/access"
	repoDashboard "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/dashboard"
	repoEntry "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/entry"
	repoEvent "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/event"
	repoPlacement "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/placement"
	repoResult "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/result"
	repoSchool "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/school"
	repoScore "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/score"
	repoStats "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/stats"
	repoUser "github.com/nevinmanoj/bhavana-backend/internal/db/postgres/user"

	domainAccess "github.com/nevinmanoj/bhavana-backend/internal/domain/access"
	domainDashboard "github.com/nevinmanoj/bhavana-backend/internal/domain/dashboard"
	domainEntry "github.com/nevinmanoj/bhavana-backend/internal/domain/entry"
	domainEvent "github.com/nevinmanoj/bhavana-backend/internal/domain/event"
	domainPlacement "github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
	domainResult "github.com/nevinmanoj/bhavana-backend/internal/domain/result"
	domainSchool "github.com/nevinmanoj/bhavana-backend/internal/domain/school"
	domainScore "github.com/nevinmanoj/bhavana-backend/internal/domain/score"
	domainStats "github.com/nevinmanoj/bhavana-backend/internal/domain/stats"
	domainUser "github.com/nevinmanoj/bhavana-backend/internal/domain/user"
)

func Start() error {
	//Router and db connection
	var r *chi.Mux = chi.NewRouter()

	//get connection strings and jwt secret
	dsn := os.Getenv("DATABASE_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	jwtSecretbyte := []byte(jwtSecret)

	//mail: no default mode, so a missing setting stops startup instead of
	//silently logging generated passwords and reset links
	mailer, err := mail.New(os.Getenv("MAIL_MODE"), os.Getenv("ACS_CONNECTION_STRING"), os.Getenv("MAIL_SENDER"))
	if err != nil {
		return err
	}
	//frontend address, for the links in emails and the CORS allowed origin
	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		return errors.New("APP_URL is required")
	}

	//postgres: pool size per replica, see NewPostgres
	maxOpenConns := 15
	if v := os.Getenv("DB_MAX_OPEN_CONNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return fmt.Errorf("DB_MAX_OPEN_CONNS must be a positive integer, got %q", v)
		}
		maxOpenConns = n
	}
	dbConn := postgres.NewPostgres(dsn, maxOpenConns)

	//validator
	validator := validation.NewValidator()

	// Global middleware
	r.Use(chimiddle.StripSlashes)

	//auth middleware
	authMiddleware := middleware.Authorization(jwtSecretbyte)

	//Repos
	repoAccess := repoAccess.NewAccessRepository()
	userReadRepo := repoUser.NewUserReadRepository()
	userWriteRepo := repoUser.NewUserWriteRepository()
	eventWriteRepo := repoEvent.NewEventWriteRepository()
	eventReadRepo := repoEvent.NewEventReadRepository()
	schoolWriteRepo := repoSchool.NewSchoolWriteRepository()
	schoolReadRepo := repoSchool.NewSchoolReadRepository()
	entryWriteRepo := repoEntry.NewEntryWriteRepository()
	scoreWriteRepo := repoScore.NewScoreWriteRepository()
	placementRepo := repoPlacement.NewPlacementRepository()
	resultWriteRepo := repoResult.NewResultWriteRepository()
	dashboardReadRepo := repoDashboard.NewDashboardReadRepository()
	statsReadRepo := repoStats.NewStatsReadRepository()

	//Services
	accessService := domainAccess.NewAccessService(dbConn, repoAccess)
	userService := domainUser.NewUserService(dbConn, jwtSecretbyte, userWriteRepo, mailer, appURL)
	resultService := domainResult.NewResultService(dbConn, resultWriteRepo)
	eventService := domainEvent.NewEventService(dbConn, eventWriteRepo, userReadRepo, resultService)
	schoolService := domainSchool.NewSchoolService(dbConn, accessService, schoolWriteRepo, userWriteRepo, mailer, appURL)
	entryService := domainEntry.NewEntryService(dbConn, accessService, entryWriteRepo, eventReadRepo, schoolReadRepo)
	scoreService := domainScore.NewScoreService(dbConn, accessService, scoreWriteRepo)
	placementService := domainPlacement.NewPlacementService(dbConn, accessService, placementRepo)
	dashboardService := domainDashboard.NewDashboardService(dbConn, dashboardReadRepo)
	statsService := domainStats.NewStatsService(dbConn, statsReadRepo, schoolReadRepo)

	//Handlers
	userHandler := appUser.NewUserHandler(userService, validator)
	eventHandler := appEvent.NewEventHandler(eventService, validator)
	schoolHandler := appSchool.NewSchoolHandler(schoolService, validator)
	entryHandler := appEntry.NewEntryHandler(entryService, validator)
	scoreHandler := appScore.NewSchoolHandler(scoreService, validator)
	placementHandler := appPlacement.NewPlacementHandler(placementService, validator)
	resultHandler := appResult.NewResultHandler(resultService, validator)
	dashboardHandler := appDashboard.NewDashboardHandler(dashboardService)
	statsHandler := appStats.NewStatsHandler(statsService)

	//CORS: the frontend at APP_URL is the only allowed origin. Browsers send the
	//origin without a trailing slash, so trim any from APP_URL.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{strings.TrimRight(appURL, "/")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // 5 minutes
	}))

	//health and root endpoints
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("HI there! Welcome to Bhavana Backend"))
	})

	//User routes
	r.Route("/users", func(router chi.Router) {
		// public
		router.Post("/login", userHandler.LoginUser)
		router.Post("/register", userHandler.CreateUser)
		router.Post("/forgot-password", userHandler.ForgotPassword)
		router.Post("/reset-password", userHandler.ResetPassword)

		// protected
		router.Group(func(groupRouter chi.Router) {
			groupRouter.Use(authMiddleware, middleware.InjectScope)
			groupRouter.Get("/me", userHandler.GetMe)
			// every signed-in user may change their own password
			groupRouter.Put("/me/password", userHandler.ChangePassword)
			groupRouter.With(middleware.RequirePermission(rbac.PermViewUser)).Get("/", userHandler.GetUsers)
			groupRouter.With(middleware.RequirePermission(rbac.PermViewUser)).Get("/{userId}", userHandler.GetUser)
			// static /me/password above wins over this param route in chi
			groupRouter.With(middleware.RequirePermission(rbac.PermResetUserPassword)).Put("/{userId}/password", userHandler.SetUserPassword)
			groupRouter.With(middleware.RequirePermission(rbac.PermDeleteUser)).Get("/{userId}/links", userHandler.GetUserLinks)
			groupRouter.With(middleware.RequirePermission(rbac.PermDeleteUser)).Delete("/{userId}", userHandler.DeleteUser)
		})
	})

	//Event routes
	r.Route("/events", func(router chi.Router) {
		router.Use(authMiddleware, middleware.InjectScope)
		router.With(middleware.RequirePermission(rbac.PermViewEvent)).Get("/", eventHandler.GetEvents)
		router.With(middleware.RequirePermission(rbac.PermViewEvent)).Get("/{eventId}", eventHandler.GetEvent)
		router.With(middleware.RequirePermission(rbac.PermCreateEvent)).Post("/", eventHandler.CreateEvent)
		router.With(middleware.RequirePermission(rbac.PermUpdateEvent)).Put("/{eventId}", eventHandler.UpdateEvent)
		router.With(middleware.RequirePermission(rbac.PermUpdateEventStatus)).Put("/{eventId}/status", eventHandler.UpdateEventStatus)
		router.With(middleware.RequirePermission(rbac.PermDeleteEvent)).Delete("/{eventId}", eventHandler.DeleteEvent)
		router.With(middleware.RequirePermission(rbac.PermViewScore)).Get("/{eventId}/scores", scoreHandler.GetScoresByEventID)
		// positions sheet of an event scored by positions: a form of scoring,
		// so it uses the score permissions (the service narrows writes to the
		// event's own judges and admins)
		router.With(middleware.RequirePermission(rbac.PermViewScore)).Get("/{eventId}/placements", placementHandler.GetPlacements)
		router.With(middleware.RequirePermission(rbac.PermUpdateScore)).Put("/{eventId}/placements/{entryId}", placementHandler.SetPlacement)
		router.With(middleware.RequirePermission(rbac.PermUpdateScore)).Delete("/{eventId}/placements/{entryId}", placementHandler.ClearPlacement)
		router.With(middleware.RequirePermission(rbac.PermViewResult)).Get("/{eventId}/results", resultHandler.GetEventResults)
		router.With(middleware.RequirePermission(rbac.PermViewResult)).Get("/{eventId}/results/readiness", resultHandler.GetReadiness)
	})

	//Settings routes
	r.Route("/settings", func(router chi.Router) {
		// public: /register reads this before anyone has signed in
		router.Get("/", schoolHandler.GetSettings)
		router.With(authMiddleware, middleware.InjectScope, middleware.RequirePermission(rbac.PermUpdateSettings)).Put("/", schoolHandler.UpdateSettings)
	})

	//School and student routes
	r.Route("/schools", func(router chi.Router) {
		// public
		router.Post("/register", schoolHandler.RegisterSchool)

		// protected
		router.Group(func(groupRouter chi.Router) {
			groupRouter.Use(authMiddleware, middleware.InjectScope)
			groupRouter.With(middleware.RequirePermission(rbac.PermUpdateSchoolStatus)).Put("/{schoolId}/status", schoolHandler.UpdateSchoolStatus)
			groupRouter.With(middleware.RequirePermission(rbac.PermUpdateSchool)).Post("/{schoolId}/login-details", schoolHandler.SendLoginDetails)
			groupRouter.With(middleware.RequirePermission(rbac.PermViewSchool)).Get("/", schoolHandler.GetSchools)
			groupRouter.With(middleware.RequirePermission(rbac.PermViewSchool)).Get("/{schoolId}", schoolHandler.GetSchool)
			groupRouter.With(middleware.RequirePermission(rbac.PermCreateSchool)).Post("/", schoolHandler.CreateSchool)
			groupRouter.With(middleware.RequirePermission(rbac.PermUpdateSchool)).Put("/{schoolId}", schoolHandler.UpdateSchool)
			groupRouter.With(middleware.RequirePermission(rbac.PermUpdateOwnSchool)).Put("/{schoolId}/details", schoolHandler.UpdateOwnSchool)
			groupRouter.With(middleware.RequirePermission(rbac.PermDeleteSchool)).Delete("/{schoolId}", schoolHandler.DeleteSchool)

			groupRouter.Route("/{schoolId}/students", func(studentRouter chi.Router) {
				studentRouter.With(middleware.RequirePermission(rbac.PermViewStudent)).Get("/", schoolHandler.GetStudentsBySchoolID)
				studentRouter.With(middleware.RequirePermission(rbac.PermCreateStudent)).Post("/", schoolHandler.CreateStudent)
				studentRouter.With(middleware.RequirePermission(rbac.PermUpdateStudent)).Put("/{studentId}", schoolHandler.UpdateStudent)
				studentRouter.With(middleware.RequirePermission(rbac.PermDeleteStudent)).Delete("/{studentId}", schoolHandler.DeleteStudent)

			})
		})
	})

	r.Route("/students", func(router chi.Router) {
		router.Use(authMiddleware, middleware.InjectScope)
		router.With(middleware.RequirePermission(rbac.PermViewStudent)).Get("/", schoolHandler.GetStudents)
	})

	// Entries routes
	r.Route("/entries", func(router chi.Router) {
		router.Use(authMiddleware, middleware.InjectScope)
		router.With(middleware.RequirePermission(rbac.PermViewEntry)).Get("/", entryHandler.GetEntries)
		router.With(middleware.RequirePermission(rbac.PermViewEntry)).Get("/{entryId}", entryHandler.GetEntry)
		router.With(middleware.RequirePermission(rbac.PermCreateEntry)).Post("/", entryHandler.CreateEntry)
		router.With(middleware.RequirePermission(rbac.PermCreateEntry)).Post("/bulk", entryHandler.CreateEntriesBulk)
		router.With(middleware.RequirePermission(rbac.PermUpdateEntry)).Put("/{entryId}", entryHandler.UpdateEntry)
		router.With(middleware.RequirePermission(rbac.PermDeleteEntry)).Delete("/{entryId}", entryHandler.DeleteEntry)

	})
	r.Route("/scores", func(router chi.Router) {
		router.Use(authMiddleware, middleware.InjectScope)
		// router.With(middleware.RequirePermission(rbac.PermViewEntry)).Get("/", entryHandler.GetEntries)
		router.With(middleware.RequirePermission(rbac.PermViewScore)).Get("/{scoreId}", scoreHandler.GetScore)
		router.With(middleware.RequirePermission(rbac.PermCreateScore)).Post("/", scoreHandler.CreateScores)
		router.With(middleware.RequirePermission(rbac.PermUpdateScore)).Put("/", scoreHandler.UpdateScores)
		router.With(middleware.RequirePermission(rbac.PermDeleteScore)).Delete("/{scoreId}", scoreHandler.DeleteScore)

	})

	// Leaderboard route
	r.Route("/leaderboard", func(router chi.Router) {
		router.Use(authMiddleware, middleware.InjectScope)
		router.With(middleware.RequirePermission(rbac.PermViewResult)).Get("/", resultHandler.GetLeaderboard)
	})

	// Dashboard route
	r.Route("/dashboard", func(router chi.Router) {
		router.Use(authMiddleware, middleware.InjectScope)
		router.With(middleware.RequirePermission(rbac.PermViewDashboard)).Get("/", dashboardHandler.GetDashboard)
	})

	// Statistics routes
	r.Route("/stats", func(router chi.Router) {
		// public, but only while the "Public statistics page" switch is on
		router.Get("/", statsHandler.GetPublicStats)
		// admins see it whatever the switch says
		router.With(authMiddleware, middleware.InjectScope, middleware.RequirePermission(rbac.PermViewStats)).Get("/admin", statsHandler.GetStats)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // fallback for local run
	}

	fmt.Println("Serving on port " + port)
	return http.ListenAndServe(":"+port, r)
}
