package server

import (
	"archive/zip"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/airpaste/airpaste/internal/clipboard"
	"github.com/airpaste/airpaste/internal/model"
	"github.com/airpaste/airpaste/internal/quota"
	"github.com/airpaste/airpaste/internal/service"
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
	systemStatus     *service.SystemStatusService
}

type CreateTextRequest struct {
	Content string `json:"content"`
	TTL     string `json:"ttl,omitempty"`
}

type CreateTextResponse struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Content   string `json:"content,omitempty"`
	Size      int64  `json:"size"`
	MIMEType  string `json:"mime_type"`
	Storage   string `json:"storage"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
}

type ItemResponse struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Title        string `json:"title"`
	Size         int64  `json:"size"`
	MIMEType     string `json:"mime_type"`
	Storage      string `json:"storage"`
	CreatedAt    int64  `json:"created_at"`
	LastAccessAt int64  `json:"last_access_at"`
	ExpiresAt    int64  `json:"expires_at"`
	// v1.2 new fields
	Extension        string `json:"extension"`
	IsPinned         bool   `json:"is_pinned"`
	PreviewSupported bool   `json:"preview_supported"`
	BatchID          string `json:"batch_id"`
	RelativePath     string `json:"relative_path"`
	BatchDisplayName string `json:"batch_display_name"`
	// text content (only for text items)
	Content string `json:"content,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type InitUploadRequest struct {
	Filename         string `json:"filename"`
	Size             int64  `json:"size"`
	MIMEType         string `json:"mime_type"`
	// v1.2 optional batch fields for directory upload (method A)
	BatchID          string `json:"batch_id,omitempty"`
	BatchDisplayName string `json:"batch_display_name,omitempty"`
	RelativePath     string `json:"relative_path,omitempty"`
}

type InitUploadResponse struct {
	UploadID   string `json:"upload_id"`
	ChunkSize  int64  `json:"chunk_size"`
	ChunkCount int    `json:"chunk_count"`
}

func NewServer(clipboardManager clipboard.ClipboardManager, uploadManager upload.UploadManager, quotaManager quota.QuotaManager, cacheDir string, defaultTTL time.Duration, svc *service.SystemStatusService) *Server {
	hub := websocket.NewHub()
	go hub.Run()

	return &Server{
		clipboardManager: clipboardManager,
		uploadManager:    uploadManager,
		quotaManager:     quotaManager,
		cacheDir:         cacheDir,
		defaultTTL:       defaultTTL,
		hub:              hub,
		systemStatus:     svc,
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

	// v1.2 new routes
	mux.HandleFunc("GET /api/system/status", s.handleSystemStatus)
	mux.HandleFunc("POST /api/items/{id}/pin", s.handlePinItem)
	mux.HandleFunc("POST /api/items/{id}/unpin", s.handleUnpinItem)
	mux.HandleFunc("POST /api/items/{id}/ttl", s.handleUpdateTTL)
	mux.HandleFunc("GET /api/items/{id}/preview", s.handlePreview)
	mux.HandleFunc("GET /api/batches/{batch_id}", s.handleGetBatch)
	mux.HandleFunc("GET /api/batches/{batch_id}/download", s.handleDownloadBatch)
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
		CreatedAt: item.CreatedAt.Unix(),
		ExpiresAt: item.ExpiresAt.Unix(),
	}

	s.writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	sortBy := r.URL.Query().Get("sort_by")
	sortOrder := r.URL.Query().Get("sort_order")

	validSortBy := map[string]bool{"ttl_remaining": true, "size": true, "created_at": true, "": true}
	if !validSortBy[sortBy] {
		s.writeError(w, http.StatusBadRequest, "invalid sort_by: must be ttl_remaining, size, or created_at")
		return
	}
	validSortOrder := map[string]bool{"asc": true, "desc": true, "": true}
	if !validSortOrder[sortOrder] {
		s.writeError(w, http.StatusBadRequest, "invalid sort_order: must be asc or desc")
		return
	}

	items, err := s.clipboardManager.List()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Sort with pinned-first invariant (§5.3.2 / §21.11)
	now := time.Now()
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		// pinned always before non-pinned
		if a.IsPinned != b.IsPinned {
			return a.IsPinned
		}
		// secondary sort by user choice
		switch sortBy {
		case "size":
			if sortOrder == "asc" {
				return a.Size < b.Size
			}
			// default: desc
			if a.Size != b.Size {
				return a.Size > b.Size
			}
		case "created_at":
			if sortOrder == "asc" {
				return a.CreatedAt.Before(b.CreatedAt)
			}
			// default: desc
			if !a.CreatedAt.Equal(b.CreatedAt) {
				return a.CreatedAt.After(b.CreatedAt)
			}
		default: // ttl_remaining (default)
			// pinned items: treat TTL as infinite (sort after non-pinned within pinned group)
			aRemain := a.ExpiresAt.Sub(now)
			bRemain := b.ExpiresAt.Sub(now)
			if sortOrder == "desc" {
				if aRemain != bRemain {
					return aRemain > bRemain
				}
			} else {
				// default: asc
				if aRemain != bRemain {
					return aRemain < bRemain
				}
			}
		}
		// tertiary: size desc
		if a.Size != b.Size {
			return a.Size > b.Size
		}
		// quaternary: created_at desc
		return a.CreatedAt.After(b.CreatedAt)
	})

	resp := make([]ItemResponse, 0, len(items))
	for _, item := range items {
		ir := ItemResponse{
			ID:               item.ID,
			Type:             string(item.Type),
			Title:            item.Title,
			Size:             item.Size,
			MIMEType:         item.MIMEType,
			Storage:          string(item.Storage),
			CreatedAt:        item.CreatedAt.Unix(),
			LastAccessAt:     item.LastAccessAt.Unix(),
			ExpiresAt:        item.ExpiresAt.Unix(),
			Extension:        item.Extension,
			IsPinned:         item.IsPinned,
			PreviewSupported: previewSupported(item),
			BatchID:          item.BatchID,
			RelativePath:     item.RelativePath,
			BatchDisplayName: item.BatchDisplayName,
		}
		if item.Type == model.TypeText {
			ir.Content = item.Content
		}
		resp = append(resp, ir)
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ok":true}`))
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

	session, err := s.uploadManager.InitUpload(req.Filename, req.Size, req.MIMEType, req.BatchID, req.BatchDisplayName, req.RelativePath)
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

	item, err := s.clipboardManager.CreateFromUpload(req.UploadID, session.Filename, session.TotalSize, session.MIMEType, ttl, session.BatchID, session.BatchDisplayName, session.RelativePath)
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

	s.writeJSON(w, http.StatusCreated, itemToResponse(item))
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

// ───────────────────────────── v1.2 handlers ─────────────────────────────────

// handleSystemStatus handles GET /api/system/status
func (s *Server) handleSystemStatus(w http.ResponseWriter, r *http.Request) {
	status, err := s.systemStatus.GetStatus()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeJSON(w, http.StatusOK, status)
}

// itemToResponse converts a ClipboardItem to an ItemResponse with all v1.2 fields.
func itemToResponse(item *model.ClipboardItem) ItemResponse {
	return ItemResponse{
		ID:               item.ID,
		Type:             string(item.Type),
		Title:            item.Title,
		Size:             item.Size,
		MIMEType:         item.MIMEType,
		Storage:          string(item.Storage),
		CreatedAt:        item.CreatedAt.Unix(),
		LastAccessAt:     item.LastAccessAt.Unix(),
		ExpiresAt:        item.ExpiresAt.Unix(),
		Content:          item.Content,
		Extension:        item.Extension,
		IsPinned:         item.IsPinned,
		PreviewSupported: previewSupported(item),
		BatchID:          item.BatchID,
		RelativePath:     item.RelativePath,
		BatchDisplayName: item.BatchDisplayName,
	}
}

// previewSupported determines if lightweight preview is available for the item.
// Must use same logic as preview_service to avoid inconsistency (§21.13).
func previewSupported(item *model.ClipboardItem) bool {
	if item.Type == model.TypeText {
		return true
	}
	ext := strings.ToLower(item.Extension)
	textExts := map[string]bool{
		"txt": true, "md": true, "json": true, "yaml": true, "yml": true,
		"toml": true, "ini": true, "log": true, "csv": true, "tsv": true,
	}
	imageExts := map[string]bool{
		"png": true, "jpg": true, "jpeg": true, "gif": true, "webp": true,
	}
	archiveExts := map[string]bool{
		"zip": true,
	}
	return textExts[ext] || imageExts[ext] || archiveExts[ext]
}

// handlePinItem handles POST /api/items/{id}/pin
func (s *Server) handlePinItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		s.writeError(w, http.StatusBadRequest, "item id is required")
		return
	}

	item, err := s.clipboardManager.Pin(id)
	if err != nil {
		if err == clipboard.ErrItemNotFound {
			s.writeError(w, http.StatusNotFound, "item not found")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, http.StatusOK, itemToResponse(item))
}

// handleUnpinItem handles POST /api/items/{id}/unpin
func (s *Server) handleUnpinItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		s.writeError(w, http.StatusBadRequest, "item id is required")
		return
	}

	item, err := s.clipboardManager.Unpin(id, s.defaultTTL)
	if err != nil {
		if err == clipboard.ErrItemNotFound {
			s.writeError(w, http.StatusNotFound, "item not found")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, http.StatusOK, itemToResponse(item))
}

// handleUpdateTTL handles POST /api/items/{id}/ttl
func (s *Server) handleUpdateTTL(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		s.writeError(w, http.StatusBadRequest, "item id is required")
		return
	}

	var req struct {
		TTLSeconds float64 `json:"ttl_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.TTLSeconds <= 0 {
		s.writeError(w, http.StatusBadRequest, "ttl_seconds must be greater than 0")
		return
	}
	// Upper bound: 365 days
	const maxSeconds = float64(24 * 365 * 3600)
	if req.TTLSeconds > maxSeconds {
		s.writeError(w, http.StatusBadRequest, "ttl_seconds exceeds maximum allowed value (1 year)")
		return
	}

	// Convert seconds to hours for UpdateTTL internal API
	ttlHours := req.TTLSeconds / 3600.0
	item, err := s.clipboardManager.UpdateTTL(id, ttlHours, s.defaultTTL)
	if err != nil {
		if err == clipboard.ErrItemNotFound {
			s.writeError(w, http.StatusNotFound, "item not found")
			return
		}
		if err == clipboard.ErrInvalidTTL {
			s.writeError(w, http.StatusBadRequest, "invalid ttl_seconds")
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, http.StatusOK, itemToResponse(item))
}

// PreviewResponse is the unified preview response envelope per API spec §6.
// JSON field "type" maps to the preview type (text/image/archive_listing/unsupported).
type PreviewResponse struct {
	PreviewType string   `json:"type"` // text | image | archive_listing | unsupported
	Supported   bool     `json:"supported"`
	Truncated   bool     `json:"truncated"`
	Content     string   `json:"content,omitempty"`
	ImageURL    string   `json:"image_url,omitempty"`
	Entries     []string `json:"entries,omitempty"`
	Reason      string   `json:"reason,omitempty"`
}

const previewMaxBytes = 20 * 1024 // 20KB text preview limit

// handlePreview handles GET /api/items/{id}/preview
func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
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

	resp := s.buildPreview(item)
	s.writeJSON(w, http.StatusOK, resp)
}

func (s *Server) buildPreview(item *model.ClipboardItem) PreviewResponse {
	// Text items
	if item.Type == model.TypeText {
		content := item.Content
		truncated := false
		if len(content) > previewMaxBytes {
			content = content[:previewMaxBytes]
			truncated = true
		}
		return PreviewResponse{
			PreviewType: "text",
			Supported:   true,
			Truncated:   truncated,
			Content:     content,
		}
	}

	ext := strings.ToLower(item.Extension)

	// Text-based file preview
	textExts := map[string]bool{
		"txt": true, "md": true, "json": true, "yaml": true, "yml": true,
		"toml": true, "ini": true, "log": true, "csv": true, "tsv": true,
	}
	if textExts[ext] && item.FilePath != "" {
		content, truncated, err := readFilePreview(item.FilePath, previewMaxBytes)
		if err != nil {
			return PreviewResponse{PreviewType: "unsupported", Supported: false, Reason: err.Error()}
		}
		return PreviewResponse{
			PreviewType: "text",
			Supported:   true,
			Truncated:   truncated,
			Content:     content,
		}
	}

	// Image preview — return download URL
	imageExts := map[string]bool{
		"png": true, "jpg": true, "jpeg": true, "gif": true, "webp": true,
	}
	if imageExts[ext] {
		return PreviewResponse{
			PreviewType: "image",
			Supported:   true,
			ImageURL:    "/api/files/" + item.ID + "/download",
		}
	}

	// ZIP archive listing
	if ext == "zip" && item.FilePath != "" {
		entries, truncated, err := readZipEntries(item.FilePath, 100)
		if err != nil {
			return PreviewResponse{PreviewType: "unsupported", Supported: false, Reason: err.Error()}
		}
		return PreviewResponse{
			PreviewType: "archive_listing",
			Supported:   true,
			Truncated:   truncated,
			Entries:     entries,
		}
	}

	return PreviewResponse{
		PreviewType: "unsupported",
		Supported:   false,
		Reason:      "preview not supported for this file type",
	}
}

// readFilePreview reads up to maxBytes from a file. Returns (content, truncated, err).
func readFilePreview(path string, maxBytes int) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	buf := make([]byte, maxBytes+1)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", false, err
	}
	truncated := n > maxBytes
	if truncated {
		n = maxBytes
	}
	return string(buf[:n]), truncated, nil
}

// readZipEntries lists up to maxEntries paths in a zip archive.
func readZipEntries(path string, maxEntries int) ([]string, bool, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, false, err
	}
	defer r.Close()

	entries := make([]string, 0, len(r.File))
	for i, f := range r.File {
		if i >= maxEntries {
			return entries, true, nil
		}
		entries = append(entries, f.Name)
	}
	return entries, false, nil
}

// BatchEntryResponse represents a single file within a batch (API spec §4).
type BatchEntryResponse struct {
	ItemID       string `json:"item_id"`
	Name         string `json:"name"`
	RelativePath string `json:"relative_path"`
	Size         int64  `json:"size"`
	Extension    string `json:"extension"`
}

// BatchResponse is the response for GET /api/batches/{batch_id} (API spec §4).
type BatchResponse struct {
	BatchID     string               `json:"batch_id"`
	DisplayName string               `json:"display_name"`
	FileCount   int                  `json:"file_count"`
	TotalSize   int64                `json:"total_size_bytes"`
	CreatedAt   int64                `json:"created_at"`
	ExpiresAt   int64                `json:"expires_at"`
	IsPinned    bool                 `json:"is_pinned"`
	Truncated   bool                 `json:"truncated"`
	Entries     []BatchEntryResponse `json:"entries"`
}

// handleGetBatch handles GET /api/batches/{batch_id}
func (s *Server) handleGetBatch(w http.ResponseWriter, r *http.Request) {
	batchID := r.PathValue("batch_id")
	if batchID == "" {
		s.writeError(w, http.StatusBadRequest, "batch_id is required")
		return
	}

	items, err := s.clipboardManager.ListByBatchID(batchID)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(items) == 0 {
		s.writeError(w, http.StatusNotFound, "batch not found")
		return
	}

	const maxEntries = 200
	var totalSize int64
	var displayName string
	var createdAt time.Time
	// expires_at = earliest expiry among non-pinned items; fallback to first item
	var expiresAt time.Time
	allPinned := true
	entries := make([]BatchEntryResponse, 0, len(items))

	// Sort items by relative_path before building entries
	sort.Slice(items, func(i, j int) bool {
		return items[i].RelativePath < items[j].RelativePath
	})

	for i, item := range items {
		totalSize += item.Size
		if displayName == "" {
			displayName = item.BatchDisplayName
		}
		if i == 0 || item.CreatedAt.Before(createdAt) {
			createdAt = item.CreatedAt
		}
		// earliest non-pinned expiry
		if !item.IsPinned && (expiresAt.IsZero() || item.ExpiresAt.Before(expiresAt)) {
			expiresAt = item.ExpiresAt
		}
		if !item.IsPinned {
			allPinned = false
		}
		if len(entries) < maxEntries {
			entries = append(entries, BatchEntryResponse{
				ItemID:       item.ID,
				Name:         item.Title,
				RelativePath: item.RelativePath,
				Size:         item.Size,
				Extension:    item.Extension,
			})
		}
	}
	if expiresAt.IsZero() {
		expiresAt = items[0].ExpiresAt
	}
	truncated := len(items) > maxEntries

	resp := BatchResponse{
		BatchID:     batchID,
		DisplayName: displayName,
		FileCount:   len(items),
		TotalSize:   totalSize,
		CreatedAt:   createdAt.Unix(),
		ExpiresAt:   expiresAt.Unix(),
		IsPinned:    allPinned,
		Truncated:   truncated,
		Entries:     entries,
	}

	s.writeJSON(w, http.StatusOK, resp)
}

// handleDownloadBatch handles GET /api/batches/{batch_id}/download
func (s *Server) handleDownloadBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	batchID := r.PathValue("batch_id")
	if batchID == "" {
		s.writeError(w, http.StatusBadRequest, "batch_id is required")
		return
	}

	items, err := s.clipboardManager.ListByBatchID(batchID)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(items) == 0 {
		s.writeError(w, http.StatusNotFound, "batch not found")
		return
	}

	displayName := items[0].BatchDisplayName
	if displayName == "" {
		displayName = "batch_" + batchID
	}
	safeName := sanitizeFilename(displayName) + ".zip"

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeName+`"`)

	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, item := range items {
		if item.Type != model.TypeFile || item.FilePath == "" {
			continue
		}
		
		f, err := os.Open(item.FilePath)
		if err != nil {
			log.Printf("Failed to open file %s for batch zip: %v", item.FilePath, err)
			continue
		}
		
		path := item.RelativePath
		if path == "" {
			path = item.Title
		}
		
		fw, err := zw.Create(path)
		if err != nil {
			f.Close()
			log.Printf("Failed to create zip entry for %s: %v", path, err)
			continue
		}
		
		if _, err := io.Copy(fw, f); err != nil {
			log.Printf("Failed to copy file %s into zip: %v", item.FilePath, err)
		}
		f.Close()
	}
}
