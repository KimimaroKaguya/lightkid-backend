package version

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Build-time variables (injected via ldflags)
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

type VersionResponse struct {
	Version     string `json:"version"`
	Commit      string `json:"commit,omitempty"`
	Environment string `json:"environment"`
	BuildTime   string `json:"build_time,omitempty"`
}

// Handler returns version information based on environment
func Handler(c *fiber.Ctx) error {
	env := strings.ToLower(os.Getenv("APP_ENV"))
	if env == "" {
		env = "dev"
	}

	response := VersionResponse{
		Environment: env,
		BuildTime:   BuildTime,
	}

	switch env {
	case "dev":
		// In dev, show commit hash
		response.Version = "dev"
		response.Commit = Commit
	case "uat", "prod", "production":
		// In uat/prod, show tag version
		response.Version = Version
		response.Commit = "" // Hide commit in production
	default:
		response.Version = Version
		response.Commit = Commit
	}

	return c.JSON(response)
}
