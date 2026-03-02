package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/airpaste/airpaste/internal/clipboard"
	"github.com/airpaste/airpaste/internal/model"
	"github.com/airpaste/airpaste/internal/quota"
	"github.com/airpaste/airpaste/internal/upload"
	"github.com/airpaste/airpaste/internal/websocket"
	gorillaws "github.com/gorilla/websocket"
)

type Server struct {
	clipboardManager clipboard.ClipboardManager
	uploadManager    upload.UploadManager
	quotaManager     quota.QuotaManager
	cacheDir         string
	defaultTTL       time.Duration
	hub              *websocket.Hub
	upgrader         gorillaws.Upgrader
}

type CreateTextRequest struct {
	Content string `json:"content"`
	TTL     string `json:"ttl,omitempty"`
}

type CreateTextResponse struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Content   string    `json:"content,omitempty"`
	Size      int64     `json:"size"`
	MIMEType  string    `json:"mime_type"`
	Storage   string    `json:"storage"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type ItemResponse struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Title        string    `json:"title"`
	Size         int64     `json:"size"`
	MIMEType     string    `json:"mime_type"`
	Storage      string    `json:"storage"`
	CreatedAt    time.Time `json:"created_at"`
	LastAccessAt time.Time `json:"last_access_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type InitUploadRequest struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	MIMEType string `json:"mime_type"`
}

type InitUploadResponse struct {
	UploadID   string `json:"upload_id"`
	ChunkSize  int64  `json:"chunk_size"`
	ChunkCount int    `json:"chunk_count"`
}

func NewServer(clipboardManager clipboard.ClipboardManager, uploadManager upload.UploadManager, quotaManager quota.QuotaManager, cacheDir string, defaultTTL time.Duration) *Server {
	hub := websocket.NewHub()
	go hub.Run()

	return &Server{
		clipboardManager: clipboardManager,
		uploadManager:    uploadManager,
		quotaManager:     quotaManager,
		cacheDir:         cacheDir,
		defaultTTL:       defaultTTL,
		hub:              hub,
		upgrader: gorillaws.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/items", s.handleCreateItem)
	mux.HandleFunc("GET /api/items", s.handleListItems)
	mux.HandleFunc("DELETE /api/items/", s.handleDeleteItem)

	mux.HandleFunc("POST /api/upload/init", s.handleInitUpload)
	mux.HandleFunc("POST /api/upload/chunk", s.handleUploadChunk)
	mux.HandleFunc("POST /api/upload/complete", s.handleCompleteUpload)
	mux.HandleFunc("POST /api/upload/abort", s.handleAbortUpload)

	mux.HandleFunc("GET /api/files/{id}/download", s.handleDownloadFile)

	mux.HandleFunc("GET /api/ws", s.handleWebSocket)
}

func (s *Server) GetHub() *websocket.Hub {
	return s.hub
}

func (s *Server) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req CreateTextRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" {
		s.writeError(w, http.StatusBadRequest, "content is required")
		return
	}

	ttl := s.defaultTTL
	if req.TTL != "" {
		parsedTTL, err := time.ParseDuration(req.TTL)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, "invalid TTL format")
			return
		}
		ttl = parsedTTL
	}

	item, err := s.clipboardManager.CreateText(req.Content, ttl)
	if err != nil {
		if err == clipboard.ErrInvalidTTL {
			s.writeError(w, http.StatusBadRequest, "invalid TTL: must be positive")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := CreateTextResponse{
		ID:        item.ID,
		Type:      string(item.Type),
		Title:     item.Title,
		Content:   item.Content,
		Size:      item.Size,
		MIMEType:  item.MIMEType,
		Storage:   string(item.Storage),
		CreatedAt: item.CreatedAt,
		ExpiresAt: item.ExpiresAt,
	}

	s.writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	items, err := s.clipboardManager.List()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := make([]ItemResponse, 0, len(items))
	for _, item := range items {
		resp = append(resp, ItemResponse{
			ID:           item.ID,
			Type:         string(item.Type),
			Title:        item.Title,
			Size:         item.Size,
			MIMEType:     item.MIMEType,
			Storage:      string(item.Storage),
			CreatedAt:    item.CreatedAt,
			LastAccessAt: item.LastAccessAt,
			ExpiresAt:    item.ExpiresAt,
		})
	}

	s.writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/items/")
	if id == "" {
		s.writeError(w, http.StatusBadRequest, "item id is required")
		return
	}

	item, err := s.clipboardManager.Get(id)
	if err != nil {
		if err == clipboard.ErrItemNotFound {
			s.writeError(w, http.StatusNotFound, "item not found")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := s.clipboardManager.Delete(id); err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if item.Type == model.TypeFile && item.FilePath != "" {
		if deleteErr := s.clipboardManager.DeleteFile(item.FilePath); deleteErr != nil {
			log.Printf("Failed to delete file %s: %v", item.FilePath, deleteErr)
		}
		s.quotaManager.ReleaseDisk(item.Size)
	}

	w.WriteHeader(http.StatusNoContent)
}

func sanitizeFilename(filename string) string {
	re := regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	sanitized := re.ReplaceAllString(filename, "_")
	sanitized = strings.TrimSpace(sanitized)
	if sanitized == "" {
		sanitized = "download"
	}
	return sanitized
}

func (s *Server) handleDownloadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		s.writeError(w, http.StatusBadRequest, "file id is required")
		return
	}

	item, err := s.clipboardManager.Get(id)
	if err != nil {
		if err == clipboard.ErrItemNotFound {
			s.writeError(w, http.StatusNotFound, "file not found")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if item.Type != model.TypeFile {
		s.writeError(w, http.StatusBadRequest, "item is not a file")
		return
	}

	if item.FilePath == "" {
		s.writeError(w, http.StatusInternalServerError, "file path is empty")
		return
	}

	file, err := os.Open(item.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			s.writeError(w, http.StatusNotFound, "file not found on disk")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", item.MIMEType)
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	safeName := sanitizeFilename(item.Title)
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeName+`"`)

	if _, err := io.Copy(w, file); err != nil {
		log.Printf("Failed to stream file %s: %v", item.ID, err)
		return
	}

	if err := s.clipboardManager.UpdateAccessTime(id); err != nil {
		log.Printf("Failed to update access time for item %s: %v", id, err)
	}
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	s.writeJSON(w, status, ErrorResponse{Error: message})
}

func parsePageParams(r *http.Request) (page, pageSize int) {
	page = 1
	pageSize = 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	return page, pageSize
}

func (s *Server) handleInitUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req InitUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Filename == "" {
		s.writeError(w, http.StatusBadRequest, "filename is required")
		return
	}

	if req.Size <= 0 {
		s.writeError(w, http.StatusBadRequest, "size must be positive")
		return
	}

	session, err := s.uploadManager.InitUpload(req.Filename, req.Size, req.MIMEType)
	if err != nil {
		if err == upload.ErrUploadQuotaExceeded {
			s.writeError(w, http.StatusTooManyRequests, "upload quota exceeded")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := InitUploadResponse{
		UploadID:   session.UploadID,
		ChunkSize:  session.ChunkSize,
		ChunkCount: session.ChunkCount,
	}

	s.writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleUploadChunk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	uploadID := r.URL.Query().Get("upload_id")
	if uploadID == "" {
		s.writeError(w, http.StatusBadRequest, "upload_id is required")
		return
	}

	indexStr := r.URL.Query().Get("index")
	if indexStr == "" {
		s.writeError(w, http.StatusBadRequest, "index is required")
		return
	}

	index, err := strconv.Atoi(indexStr)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid index")
		return
	}

	if err := s.uploadManager.UploadChunk(uploadID, index, r.Body); err != nil {
		if err == upload.ErrSessionNotFound {
			s.writeError(w, http.StatusNotFound, "upload session not found")
			return
		}
		if err == upload.ErrInvalidChunk {
			s.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err == upload.ErrChunkAlreadyUploaded {
			s.writeError(w, http.StatusConflict, "chunk already uploaded")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCompleteUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		UploadID string `json:"upload_id"`
		TTL      string `json:"ttl,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.UploadID == "" {
		s.writeError(w, http.StatusBadRequest, "upload_id is required")
		return
	}

	if err := s.uploadManager.CompleteUpload(req.UploadID); err != nil {
		if err == upload.ErrSessionNotFound {
			s.writeError(w, http.StatusNotFound, "upload session not found")
			s.uploadManager.CleanupSession(req.UploadID)
			return
		}
		if err == upload.ErrInvalidChunk {
			s.writeError(w, http.StatusBadRequest, err.Error())
			s.uploadManager.CleanupSession(req.UploadID)
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		s.uploadManager.CleanupSession(req.UploadID)
		return
	}

	session, err := s.uploadManager.GetSession(req.UploadID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		s.uploadManager.CleanupSession(req.UploadID)
		return
	}

	ttl := s.defaultTTL
	if req.TTL != "" {
		parsedTTL, err := time.ParseDuration(req.TTL)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, "invalid TTL format")
			s.uploadManager.CleanupSession(req.UploadID)
			return
		}
		ttl = parsedTTL
	}

	item, err := s.clipboardManager.CreateFromUpload(req.UploadID, session.Filename, session.TotalSize, session.MIMEType, ttl)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		if cleanupErr := s.uploadManager.CleanupSession(req.UploadID); cleanupErr != nil {
			log.Printf("Failed to cleanup upload session after CreateFromUpload error: %v", cleanupErr)
		}
		return
	}

	if err := s.uploadManager.FinalizeUpload(req.UploadID); err != nil {
		log.Printf("Failed to finalize upload session: %v", err)
	}

	resp := CreateTextResponse{
		ID:        item.ID,
		Type:      string(item.Type),
		Title:     item.Title,
		Size:      item.Size,
		MIMEType:  item.MIMEType,
		Storage:   string(item.Storage),
		CreatedAt: item.CreatedAt,
		ExpiresAt: item.ExpiresAt,
	}

	s.writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleAbortUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		UploadID string `json:"upload_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.UploadID == "" {
		s.writeError(w, http.StatusBadRequest, "upload_id is required")
		return
	}

	if err := s.uploadManager.AbortUpload(req.UploadID); err != nil {
		if err == upload.ErrSessionNotFound {
			s.writeError(w, http.StatusNotFound, "upload session not found")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := websocket.NewClient(s.hub, conn)
	s.hub.RegisterClient(client)

	go client.WritePump()
	client.ReadPump()
}
