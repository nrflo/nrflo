package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"be/internal/api"
	"be/internal/clock"
	"be/internal/config"
	"be/internal/db"
	"be/internal/logger"
	"be/internal/repo"
	"be/internal/service"
	"be/internal/socket"
	"be/internal/spawner"

	"github.com/spf13/cobra"
)

var (
	serveHost       string
	servePort       int
	noTray          bool
	insecureCookies bool
)

// serverComponents holds initialized server components for startup/shutdown.
type serverComponents struct {
	cfg          *config.Config
	pool         *db.Pool
	httpServer   *api.Server
	socketServer *socket.Server
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the nrflo server",
	Long: `Start the nrflo server for the ticket management system.

The server provides:
  - HTTP API on port 6587 (for web UI and REST clients)
  - Unix socket for agent communication (findings, completion)
  - macOS menu bar tray icon (disable with --no-tray)

Database migrations are applied automatically on startup.

Example usage:
  nrflo_server serve                       # Start with tray icon (localhost only)
  nrflo_server serve --no-tray             # Start headless
  nrflo_server serve --port=8080           # Custom port
  nrflo_server serve --host 0.0.0.0        # Listen on all interfaces (LAN access)
  nrflo_server serve --host 192.168.1.50   # Bind to specific IP`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load a gitignored .env from the launch directory before anything reads
		// the environment. Existing vars win; logged after the logger is up.
		dotenvKeys, dotenvErr := loadDotenv(".env")

		sc, err := setupServer()
		if err != nil {
			return err
		}
		defer sc.pool.Close()
		service.TrustClaudeAnchors(sc.pool)

		if dotenvErr != nil {
			logger.Warn(context.Background(), "failed to read .env", "err", dotenvErr)
		} else if len(dotenvKeys) > 0 {
			logger.Info(context.Background(), "loaded .env", "count", len(dotenvKeys), "keys", dotenvKeys)
		}

		if noTray || !trayAvailable {
			return runServer(sc)
		}

		// Tray mode: systray.Run() blocks the main thread (macOS requirement).
		// Signal handling is done by the tray, not runServer.
		agentCount := func() (int, error) {
			return repo.NewAgentSessionRepo(sc.pool, clock.Real()).CountRunning()
		}
		var serverErr error
		runWithTray(sc.cfg.Server.Host, sc.cfg.Server.Port, agentCount, func() (int, error) {
			return repo.NewNotificationInboxRepo(sc.pool, clock.Real()).CountUnread()
		}, func() {
			serverError := make(chan error, 1)
			go func() {
				serverError <- sc.httpServer.Start(sc.cfg.Server.Host, sc.cfg.Server.Port)
			}()
			ctx := context.Background()
			logger.Info(ctx, "nrflo server started", "host", sc.cfg.Server.Host, "port", sc.cfg.Server.Port, "db", sc.pool.Path)
			if err := <-serverError; err != nil {
				serverErr = err
			}
		}, func() {
			shutdownServer(sc)
		})
		return serverErr
	},
}

func setupServer() (*serverComponents, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	resolvedDataPath := db.GetDBPath(DataPath)
	dataDir := filepath.Dir(resolvedDataPath)
	logsDir := filepath.Join(dataDir, "logs")
	if err := logger.Init(filepath.Join(logsDir, "be.log")); err != nil {
		return nil, fmt.Errorf("failed to init logger: %w", err)
	}
	logStartupBanner(resolvedDataPath)

	if serveHost != "" {
		cfg.Server.Host = serveHost
	}
	if servePort != 0 {
		cfg.Server.Port = servePort
	}

	migrateDB, err := db.Open(DataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database for migration: %w", err)
	}
	if err := db.RunMigrations(migrateDB.DB); err != nil {
		migrateDB.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}
	migrateDB.Close()

	pool, err := db.NewPool(resolvedDataPath, db.DefaultPoolConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}
	logger.Info(context.Background(), "db ready", "path", resolvedDataPath)

	sockListener, sockPath, err := socket.BindListener()
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to bind agent socket: %w", err)
	}
	logger.Info(context.Background(), "socket ready", "path", sockPath)

	httpServer := api.NewServer(cfg, resolvedDataPath, logsDir, pool, insecureCookies)

	clk := clock.Real()
	// Seed the hidden, runnable global project + bundled dynamic workflow
	// (best-effort, idempotent). The global project hosts project-agnostic tool
	// runs, rooted at a scratch dir under the data directory.
	globalRoot := filepath.Join(dataDir, "global")
	if err := os.MkdirAll(globalRoot, 0o755); err != nil {
		logger.Warn(context.Background(), "failed to create global project dir", "path", globalRoot, "error", err)
	}
	if err := service.EnsureGlobalDynamicWorkflow(pool, clk, globalRoot); err != nil {
		logger.Warn(context.Background(), "dynamic workflow seed failed", "error", err)
	}
	socketServer := socket.NewServerWithListener(pool, httpServer.GetWSHub(), clk, httpServer.GetOrchestrator(), sockListener, sockPath, resolvedDataPath)
	socketServer.SetWorkflowRunner(newWorkflowRunnerAdapter(httpServer.GetOrchestrator(), pool, clk))
	socketServer.SetToolDispatcher(httpServer.GetOrchestrator())
	socketServer.SetConsoleHooks(httpServer.ConsoleHub())
	socketServer.SetConsoleChatCreator(httpServer.ConsoleChat())
	socketServer.SetContextInjector(spawner.NewWorkingSetInjector(pool))
	if err := socketServer.Start(); err != nil {
		sockListener.Close()
		pool.Close()
		return nil, fmt.Errorf("failed to start socket server: %w", err)
	}

	return &serverComponents{
		cfg:          cfg,
		pool:         pool,
		httpServer:   httpServer,
		socketServer: socketServer,
	}, nil
}

func runServer(sc *serverComponents) error {
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	serverError := make(chan error, 1)
	go func() {
		serverError <- sc.httpServer.Start(sc.cfg.Server.Host, sc.cfg.Server.Port)
	}()

	ctx := context.Background()
	logger.Info(ctx, "nrflo server started", "host", sc.cfg.Server.Host, "port", sc.cfg.Server.Port, "db", sc.pool.Path)

	select {
	case err := <-serverError:
		if err != nil {
			return fmt.Errorf("HTTP server error: %w", err)
		}
	case sig := <-shutdown:
		logger.Info(ctx, "received signal, shutting down", "signal", sig)
	}

	shutdownServer(sc)
	return nil
}

func shutdownServer(sc *serverComponents) {
	ctx := context.Background()
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := sc.socketServer.Stop(shutdownCtx); err != nil {
		logger.Error(ctx, "socket server shutdown error", "error", err)
	}
	if err := sc.httpServer.Stop(shutdownCtx); err != nil {
		logger.Error(ctx, "HTTP server shutdown error", "error", err)
	}
	logger.Info(ctx, "server stopped gracefully")
}

func init() {
	serveCmd.Flags().StringVar(&serveHost, "host", "", "Host/IP to bind to (default: 127.0.0.1 or from config)")
	serveCmd.Flags().IntVar(&servePort, "port", 0, "HTTP port to listen on (default: 6587 or from config)")
	serveCmd.Flags().BoolVar(&noTray, "no-tray", false, "Disable macOS menu bar tray icon")
	serveCmd.Flags().BoolVar(&insecureCookies, "insecure-cookies", false, "Disable Secure flag on session cookies (for local HTTP dev without TLS)")
}
