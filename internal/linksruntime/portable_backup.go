package linksruntime

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/pocketcontext-labs/pocketcontext-core/appserver"
	"github.com/pocketcontext-labs/pocketcontext-core/portablebackup"
	"github.com/pocketcontext-labs/pocketcontext-core/sqliteuri"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/buildinfo"
)

const portableBackupExtraKey = "links.portable.extra.assets"

type PortableExtraAssetsFn func(ctx context.Context, app core.App, liveDB, projectDir string) ([]portablebackup.ExtraFile, func(), error)

func SetPortableBackupExtraAssets(app core.App, fn PortableExtraAssetsFn) {
	app.Store().Set(portableBackupExtraKey, fn)
}

func registerPortableBackupRoute(e *core.ServeEvent) {
	e.Router.GET("/api/links/portable-backup", func(re *core.RequestEvent) error {
		re.Response.Header().Set("Cache-Control", "no-store")
		p, _ := re.App.Store().Get(portableBackupProjectStore).(*appserver.Project)
		if p == nil {
			return re.InternalServerError("Project unavailable.", nil)
		}
		tmpDir, err := os.MkdirTemp(p.Cache, ".portable-backup-")
		if err != nil {
			return re.InternalServerError("Could not allocate backup scratch.", err)
		}
		defer os.RemoveAll(tmpDir)
		var extra []portablebackup.ExtraFile
		if fn, ok := re.App.Store().Get(portableBackupExtraKey).(PortableExtraAssetsFn); ok && fn != nil {
			var cleanup func()
			extra, cleanup, err = fn(re.Request.Context(), re.App, filepath.Join(p.LiveDir(), "data.db"), filepath.Dir(p.DB))
			if err != nil {
				return re.InternalServerError("Could not gather assets.", err)
			}
			if cleanup != nil {
				defer cleanup()
			}
		}
		outPath := filepath.Join(tmpDir, "backup.zip")
		if err := CreatePortableBackup(re.Request.Context(), outPath, filepath.Join(p.LiveDir(), "data.db"), filepath.Dir(p.DB), tmpDir, extra, portablebackup.DefaultMaxBytes); err != nil {
			return re.InternalServerError("Could not create portable backup.", err)
		}
		f, err := os.Open(outPath)
		if err != nil {
			return re.InternalServerError("Could not read backup.", err)
		}
		defer f.Close()
		re.Response.Header().Set("Content-Type", "application/zip")
		re.Response.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="pocketcontext-links-%s.zip"`, time.Now().UTC().Format("20060102-150405")))
		re.Response.WriteHeader(http.StatusOK)
		_, err = io.Copy(re.Response, f)
		return err
	}).Bind(apis.RequireAuth("users"))
}

func CreatePortableBackup(ctx context.Context, outPath, liveDB, projectDir, tempDir string, extra []portablebackup.ExtraFile, maxBytes int64) error {
	return portablebackup.Create(ctx, outPath, portablebackup.CreateOptions{
		App:                "links",
		Version:            buildinfo.Version,
		LiveDB:             liveDB,
		LocalDir:           projectDir,
		StoreLocalPrefixes: []string{"storage"},
		ExtraLocal:         extra,
		MaxBytes:           maxBytes,
		TempDir:            tempDir,
		SanitizeDB:         portablebackup.ScrubPocketBaseAuthSnapshot,
	})
}

func ReconcileRestoredOwner(ctx context.Context, dbPath, ownerEmail string, localMode, unpublishAll bool) error {
	u := sqliteuri.File(dbPath)
	u.RawQuery = "_busy_timeout=5000"
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	if ownerEmail != "" {
		if _, err := db.ExecContext(ctx, "UPDATE users SET email = ? WHERE id = (SELECT id FROM users ORDER BY created LIMIT 1)", ownerEmail); err != nil {
			return err
		}
	}
	if unpublishAll {
		_, _ = db.ExecContext(ctx, "UPDATE link_pages SET status = 'draft' WHERE status = 'published'")
	}
	_ = localMode
	return nil
}
