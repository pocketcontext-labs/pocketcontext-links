package linksruntime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const assetBackendStoreKey = "links.asset.remote.backend"

// AssetRemoteBackend mirrors uploaded content-addressed assets to S3 on Drop.
type AssetRemoteBackend interface {
	Put(ctx context.Context, sha256Hex string, data []byte) error
	Get(ctx context.Context, sha256Hex string) ([]byte, error)
}

func SetAssetRemoteBackend(app core.App, b AssetRemoteBackend) {
	app.Store().Set(assetBackendStoreKey, b)
}

func getAssetRemoteBackend(app core.App) AssetRemoteBackend {
	b, _ := app.Store().Get(assetBackendStoreKey).(AssetRemoteBackend)
	return b
}

var allowedAssetMIMEs = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/webp": true,
	"image/gif":  true,
}

func registerAssetRoutes(e *core.ServeEvent, projectDir string) {
	e.Router.POST("/api/links/asset", func(re *core.RequestEvent) error {
		re.Response.Header().Set("Cache-Control", "no-store")
		re.Request.Body = http.MaxBytesReader(re.Response, re.Request.Body, MaxAssetBytes+1<<20)
		if err := re.Request.ParseMultipartForm(12 << 20); err != nil {
			return re.BadRequestError("Expected multipart form upload.", err)
		}
		file, _, err := re.Request.FormFile("file")
		if err != nil {
			return re.BadRequestError("Missing file field.", err)
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, MaxAssetBytes+1))
		if err != nil {
			return re.BadRequestError("Could not read upload.", err)
		}
		if len(data) == 0 || int64(len(data)) > MaxAssetBytes {
			return re.BadRequestError("Image must be between 1 byte and 10 MiB.", nil)
		}
		mime := http.DetectContentType(data)
		if !allowedAssetMIMEs[mime] {
			return re.BadRequestError("Only PNG, JPEG, WebP, and GIF images are supported.", nil)
		}
		kind := strings.TrimSpace(re.Request.FormValue("kind"))
		if kind == "" {
			kind = "og_image"
		}
		linkID := strings.TrimSpace(re.Request.FormValue("link_id"))
		sum := sha256.Sum256(data)
		shaHex := hex.EncodeToString(sum[:])
		storageKey := "links-assets/" + shaHex
		localPath := filepath.Join(projectDir, "storage", filepath.FromSlash(storageKey))
		if err := os.MkdirAll(filepath.Dir(localPath), 0700); err != nil {
			return re.InternalServerError("Could not prepare asset storage.", err)
		}
		if err := os.WriteFile(localPath, data, 0600); err != nil {
			return re.InternalServerError("Could not store asset.", err)
		}
		if remote := getAssetRemoteBackend(re.App); remote != nil {
			if err := remote.Put(re.Request.Context(), shaHex, data); err != nil {
				return re.InternalServerError("Could not replicate asset.", err)
			}
		}
		col, err := re.App.FindCachedCollectionByNameOrId("link_assets")
		if err != nil {
			return re.InternalServerError("Asset collection missing.", err)
		}
		rec := core.NewRecord(col)
		rec.Set("link_id", linkID)
		rec.Set("kind", kind)
		rec.Set("storage_key", storageKey)
		rec.Set("sha256", shaHex)
		rec.Set("mime_type", mime)
		rec.Set("size_bytes", len(data))
		if err := re.App.Save(rec); err != nil {
			return re.InternalServerError("Could not save asset metadata.", err)
		}
		return re.JSON(http.StatusOK, map[string]any{
			"id":         rec.Id,
			"kind":       kind,
			"mime_type":  mime,
			"size_bytes": len(data),
			"sha256":     shaHex,
			"url":        "/api/links/asset/" + rec.Id,
			"public_url": "/api/links/public/asset/" + rec.Id,
		})
	}).Bind(apis.RequireAuth("users"))

	e.Router.GET("/api/links/asset/{id}", func(re *core.RequestEvent) error {
		return serveAssetRecord(re, projectDir, strings.TrimSpace(re.Request.PathValue("id")))
	}).Bind(apis.RequireAuth("users"))

	e.Router.GET("/api/links/public/asset/{id}", func(re *core.RequestEvent) error {
		return serveAssetRecord(re, projectDir, strings.TrimSpace(re.Request.PathValue("id")))
	})
}

func serveAssetRecord(re *core.RequestEvent, projectDir, assetID string) error {
	if assetID == "" {
		return re.NotFoundError("Asset not found.", nil)
	}
	rec, err := re.App.FindRecordById("link_assets", assetID)
	if err != nil || rec.GetString("archived_at") != "" {
		return re.NotFoundError("Asset not found.", nil)
	}
	storageKey := rec.GetString("storage_key")
	shaHex := rec.GetString("sha256")
	localPath := filepath.Join(projectDir, "storage", filepath.FromSlash(storageKey))
	data, err := os.ReadFile(localPath)
	if err != nil {
		if remote := getAssetRemoteBackend(re.App); remote != nil && shaHex != "" {
			if rdata, rerr := remote.Get(re.Request.Context(), shaHex); rerr == nil && len(rdata) > 0 {
				_ = os.MkdirAll(filepath.Dir(localPath), 0700)
				_ = os.WriteFile(localPath, rdata, 0600)
				data = rdata
				err = nil
			}
		}
	}
	if err != nil {
		return re.NotFoundError("Asset content missing.", nil)
	}
	re.Response.Header().Set("Content-Type", rec.GetString("mime_type"))
	re.Response.Header().Set("X-Content-Type-Options", "nosniff")
	re.Response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	re.Response.WriteHeader(http.StatusOK)
	_, err = re.Response.Write(data)
	return err
}
