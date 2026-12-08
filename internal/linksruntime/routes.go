package linksruntime

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/pocketcontext-labs/pocketcontext-core/appserver"
	assets "github.com/pocketcontext-labs/pocketcontext-links"
)

const portableBackupProjectStore = "links.portable.project"

// Register wires all PocketContext Links routes (custom-domain guard, studio APIs,
// assets, portable backup, CSV exports, and short-link redirector) onto PocketBase.
func Register(app core.App, ctx appserver.RegisterContext) error {
	projectDir := filepath.Dir(ctx.Project.DB)
	app.Store().Set(portableBackupProjectStore, ctx.Project)

	uiFS, err := fs.Sub(assets.Assets, "ui/dist")
	if err != nil {
		uiFS = assets.Assets
	}

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		bindCustomDomainGuard(e)
		registerAuthenticatedRoutes(e)
		registerAssetRoutes(e, projectDir)
		registerPortableBackupRoute(e)
		registerPublicRoutes(e, uiFS)
		return e.Next()
	})
	return nil
}

func registerAuthenticatedRoutes(e *core.ServeEvent) {
	e.Router.POST("/api/links/read", func(re *core.RequestEvent) error {
		re.Response.Header().Set("Cache-Control", "no-store")
		var req struct {
			Op    string         `json:"op"`
			Input map[string]any `json:"input"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(re.Response, re.Request.Body, 1<<20)).Decode(&req); err != nil {
			return re.BadRequestError("Invalid JSON request.", err)
		}
		if req.Input == nil {
			req.Input = map[string]any{}
		}
		out, err := handleRead(re.App, re.Request, strings.TrimSpace(req.Op), req.Input)
		if err != nil {
			return writeAPIError(re, err)
		}
		return re.JSON(http.StatusOK, out)
	}).Bind(apis.RequireAuth("users"))

	writeHandler := func(actor string) func(*core.RequestEvent) error {
		return func(re *core.RequestEvent) error {
			re.Response.Header().Set("Cache-Control", "no-store")
			var req struct {
				Op             string         `json:"op"`
				Input          map[string]any `json:"input"`
				IdempotencyKey string         `json:"idempotency_key"`
				ReportedAgent  string         `json:"reported_agent"`
			}
			if err := json.NewDecoder(http.MaxBytesReader(re.Response, re.Request.Body, 2<<20)).Decode(&req); err != nil {
				return re.BadRequestError("Invalid JSON request.", err)
			}
			if req.Input == nil {
				req.Input = map[string]any{}
			}
			out, err := handleWrite(re.App, re.Request, strings.TrimSpace(req.Op), req.Input, actor, req.ReportedAgent, req.IdempotencyKey)
			if err != nil {
				return writeAPIError(re, err)
			}
			return re.JSON(http.StatusOK, out)
		}
	}

	e.Router.POST("/api/links/write", writeHandler("owner")).Bind(apis.RequireAuth("users"))
	e.Router.POST("/api/links/agent-write", writeHandler("agent")).Bind(apis.RequireAuth("users"))

	e.Router.GET("/api/links/export/{name}", func(re *core.RequestEvent) error {
		re.Response.Header().Set("Cache-Control", "no-store")
		re.Response.Header().Set("X-Content-Type-Options", "nosniff")
		target := strings.TrimSuffix(strings.TrimSpace(re.Request.PathValue("name")), ".csv")
		filename, data, err := exportCSV(re.App, re.Request, target)
		if err != nil {
			return writeAPIError(re, err)
		}
		re.Response.Header().Set("Content-Type", "text/csv; charset=utf-8")
		re.Response.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		re.Response.WriteHeader(http.StatusOK)
		_, err = re.Response.Write(data)
		return err
	}).Bind(apis.RequireAuth("users"))
}

func writeAPIError(re *core.RequestEvent, err error) error {
	var ae *apiError
	if errors.As(err, &ae) {
		return re.Error(ae.Status, ae.Message, nil)
	}
	return re.InternalServerError("Request failed.", err)
}
