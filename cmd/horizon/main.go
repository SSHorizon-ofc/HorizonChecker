package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/handler/http"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/platform/cache"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/platform/database"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/platform/sys"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/service"
	"github.com/labstack/echo/v4"
)

func main() {
	port := flag.Int("port", 5000, "Port to listen on")
	flag.Parse()

	memCache := cache.NewInMemoryCache(5 * time.Minute)

	executor := sys.NewShellExecutor()

	subRepo := sys.NewLinuxSubscriberRepository(executor)
	
	epRepo, err := database.NewSQLiteEndpointRepository()
	if err != nil {
		log.Printf("Warning: Failed to initialize SQLite repository: %v. Device features may not work.", err)
	}

	monitor := sys.NewSystemTunnelMonitor(executor)

	svc := service.NewHorizonService(subRepo, epRepo, monitor, memCache)

	e := echo.New()
	e.HideBanner = true
	
	h := http.NewHandler(svc)
	h.RegisterRoutes(e)

	fmt.Printf("Horizon Checker started on port %d\n", *port)
	if err := e.Start(fmt.Sprintf(":%d", *port)); err != nil {
		log.Fatal(err)
	}
}
