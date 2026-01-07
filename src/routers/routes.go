package routers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/internal/activity/handler"
	activityService "github.com/kimimarokaguya/lightkid-api/src/internal/activity/service"
	authHandler "github.com/kimimarokaguya/lightkid-api/src/internal/auth/handler"
	authService "github.com/kimimarokaguya/lightkid-api/src/internal/auth/service"
	childHandler "github.com/kimimarokaguya/lightkid-api/src/internal/children/handler"
	childService "github.com/kimimarokaguya/lightkid-api/src/internal/children/service"
	dashboardHandler "github.com/kimimarokaguya/lightkid-api/src/internal/dashboard/handler"
	dashboardService "github.com/kimimarokaguya/lightkid-api/src/internal/dashboard/service"
	growthHandler "github.com/kimimarokaguya/lightkid-api/src/internal/growth/handler"
	growthService "github.com/kimimarokaguya/lightkid-api/src/internal/growth/service"
	milestoneHandler "github.com/kimimarokaguya/lightkid-api/src/internal/milestone/handler"
	milestoneService "github.com/kimimarokaguya/lightkid-api/src/internal/milestone/service"
	reportHandler "github.com/kimimarokaguya/lightkid-api/src/internal/report/handler"
	reportService "github.com/kimimarokaguya/lightkid-api/src/internal/report/service"
	sleepHandler "github.com/kimimarokaguya/lightkid-api/src/internal/sleep/handler"
	sleepService "github.com/kimimarokaguya/lightkid-api/src/internal/sleep/service"
	"github.com/kimimarokaguya/lightkid-api/src/internal/version"
	"github.com/kimimarokaguya/lightkid-api/src/pkg/middleware"

	_ "github.com/kimimarokaguya/lightkid-api/docs" // Import swagger docs
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

func SetupRoutes(app *fiber.App) {
	// Init Services
	authSvc := authService.NewAuthService()
	childSvc := childService.NewChildService()
	activitySvc := activityService.NewActivityService()
	dashboardSvc := dashboardService.NewDashboardService()
	growthSvc := growthService.NewGrowthService()
	milestoneSvc := milestoneService.NewMilestoneService()
	reportSvc := reportService.NewReportService()
	sleepSvc := sleepService.NewSleepService()

	// Init Handlers
	authH := authHandler.NewAuthHandler(authSvc)
	childH := childHandler.NewChildHandler(childSvc)
	activityH := handler.NewActivityHandler(activitySvc)
	dashboardH := dashboardHandler.NewDashboardHandler(dashboardSvc)
	growthH := growthHandler.NewGrowthHandler(growthSvc)
	milestoneH := milestoneHandler.NewMilestoneHandler(milestoneSvc)
	reportH := reportHandler.NewReportHandler(reportSvc)
	sleepH := sleepHandler.NewSleepHandler(sleepSvc)

	api := app.Group("/api")

	// Version endpoint (no auth required)
	api.Get("/version", version.Handler)

	// Swagger Documentation
	api.Get("/swagger/*", fiberSwagger.Handler) // default

	// Auth
	auth := api.Group("/auth")
	auth.Post("/register", authH.Register)
	auth.Post("/login", authH.Login)

	// Children
	children := api.Group("/children")
	children.Use(middleware.Protected())
	children.Get("/", childH.GetChildren)
	children.Post("/", childH.CreateChild)
	children.Put("/:id", childH.UpdateChild)
	children.Delete("/:id", childH.DeleteChild)

	// Trackers
	trackers := api.Group("/trackers")
	trackers.Use(middleware.Protected())
	trackers.Get("/", activityH.GetTrackers)
	trackers.Post("/", activityH.CreateTracker)
	trackers.Delete("/:id", activityH.DeleteTracker)

	// Logs
	logs := api.Group("/logs")
	logs.Use(middleware.Protected())
	logs.Get("/", activityH.GetLogs)
	logs.Post("/", activityH.CreateLog)

	// Dashboard
	dashboard := api.Group("/dashboard")
	dashboard.Use(middleware.Protected())
	dashboard.Get("/", dashboardH.GetDashboard)

	// Milestones
	milestones := api.Group("/milestones")
	milestones.Use(middleware.Protected())
	milestones.Get("/", milestoneH.GetMilestones)
	milestones.Get("/achieved", milestoneH.GetUserMilestones)
	milestones.Post("/achieve", milestoneH.UpdateUserMilestone)

	// Growth
	growth := api.Group("/growth")
	growth.Use(middleware.Protected())
	growth.Get("/", growthH.GetGrowthStandards)

	// Reports
	reports := api.Group("/reports")
	reports.Use(middleware.Protected())
	reports.Get("/", reportH.GetReport)

	// Sleep Analysis
	sleep := api.Group("/sleep")
	sleep.Use(middleware.Protected())
	sleep.Get("/analysis", sleepH.GetSleepAnalysis)
}
