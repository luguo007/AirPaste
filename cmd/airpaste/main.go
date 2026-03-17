package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/airpaste/airpaste/internal/clipboard"
	"github.com/airpaste/airpaste/internal/config"
	"github.com/airpaste/airpaste/internal/model"
	"github.com/airpaste/airpaste/internal/quota"
	"github.com/airpaste/airpaste/internal/server"
	"github.com/airpaste/airpaste/internal/service"
	"github.com/airpaste/airpaste/internal/upload"
	"github.com/airpaste/airpaste/internal/websocket"
)

func main() {
	cfg := config.Global()

	log.Printf("Config loaded:")
	log.Printf("  Max Memory: %d bytes", cfg.MaxMemoryBytes())
	log.Printf("  Max Disk: %d bytes", cfg.MaxDiskBytes())
	log.Printf("  Large File Threshold: %d bytes", cfg.LargeFileThreshold())
	log.Printf("  Default TTL: %v", cfg.DefaultTTL())
	log.Printf("  Cleanup Interval: %v", cfg.CleanupInterval())
	log.Printf("  Chunk Size: %d bytes", cfg.ChunkSize())
	log.Printf("  Upload Session TTL: %v", cfg.UploadSessionTTL())
	log.Printf("  Max Uploads: %d", cfg.MaxUploads())

	cacheDir := getCacheDir()
	if err := initializeCacheDir(cacheDir); err != nil {
		log.Fatalf("Failed to initialize cache directory: %v", err)
	}

	quotaManager, err := quota.NewQuota(cfg.MaxMemoryBytes(), cfg.MaxDiskBytes(), cfg.MaxUploads())
	if err != nil {
		log.Fatalf("Failed to create quota manager: %v", err)
	}

	uploadManager, err := upload.NewUploadManager(cacheDir, cfg.ChunkSize(), cfg.UploadSessionTTL(), quotaManager)
	if err != nil {
		log.Fatalf("Failed to create upload manager: %v", err)
	}
	uploadCleanupScheduler, err := upload.NewUploadCleanupScheduler(uploadManager, cfg.CleanupInterval())
	if err != nil {
		log.Fatalf("Failed to create upload cleanup scheduler: %v", err)
	}

	store := clipboard.NewClipboardStore()
	clipboardManager := clipboard.NewClipboardManager(store, cacheDir)
	ttlCleaner, err := clipboard.NewTTLCleaner(store, cfg.CleanupInterval())
	if err != nil {
		log.Fatalf("Failed to create TTL cleaner: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := http.NewServeMux()

	statusSvc := service.NewSystemStatusService(clipboardManager, quotaManager, cfg)
	srv := server.NewServer(clipboardManager, uploadManager, quotaManager, cacheDir, cfg.DefaultTTL(), statusSvc)
	srv.RegisterRoutes(mux)

	hub := srv.GetHub()
	if hub != nil {
		emitter := websocket.NewWebSocketEventEmitter(hub)
		clipboardManager.SetEventEmitter(emitter)
		log.Println("WebSocket event emitter configured")
	}

	go func() {
		log.Println("Upload cleanup scheduler started")
		uploadCleanupScheduler.Start(ctx)
	}()

	fileCleanupTicker := time.NewTicker(cfg.CleanupInterval())
	go func() {
		log.Println("File cleanup worker started")
		for {
			select {
			case <-ctx.Done():
				log.Println("File cleanup worker stopped")
				fileCleanupTicker.Stop()
				return
			case <-fileCleanupTicker.C:
				deleted := ttlCleaner.RunOnceWithCallback(func(item *model.ClipboardItem) error {
					if item.Type == model.TypeFile && item.FilePath != "" {
						if err := clipboardManager.DeleteFile(item.FilePath); err != nil {
							log.Printf("Failed to delete file %s: %v", item.FilePath, err)
							return err
						}
						quotaManager.ReleaseDisk(item.Size)
					}
					return clipboardManager.DeleteExpired(item.ID)
				})
				if deleted > 0 {
					log.Printf("File cleanup: deleted %d expired items", deleted)
				}
			}
		}
	}()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("AirPaste Server"))
	})

	port := ":8080"
	log.Printf("Server starting on %s", port)

	server := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")
	cancel()

	if err := server.Close(); err != nil {
		log.Printf("Error closing server: %v", err)
	}

	log.Println("Server stopped")
}

func getCacheDir() string {
	if dir := os.Getenv("AIRPASTE_CACHE_DIR"); dir != "" {
		return dir
	}
	return "/data/cache"
}

func initializeCacheDir(cacheDir string) error {
	log.Printf("Initializing cache directory: %s", cacheDir)

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entryPath := filepath.Join(cacheDir, entry.Name())
		if err := os.RemoveAll(entryPath); err != nil {
			return err
		}
	}

	absPath, err := filepath.Abs(cacheDir)
	if err != nil {
		return err
	}

	log.Printf("Cache directory initialized: %s (cleaned)", absPath)
	return nil
}
