package linksruntime

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

func newTestApp(t *testing.T) (*tests.TestApp, http.Handler) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	r := router.NewRouter(func(w http.ResponseWriter, req *http.Request) (*core.RequestEvent, router.EventCleanupFunc) {
		ev := &core.RequestEvent{App: app}
		ev.Response = w
		ev.Request = req
		return ev, nil
	})
	se := &core.ServeEvent{App: app, Router: r}
	fakeFS := fstest.MapFS{
		"public.html": &fstest.MapFile{Data: []byte(`<!doctype html><html><head><title>PocketContext Links</title><script type="module" src="/assets/public-test.js"></script></head><body><div id="public-root"></div></body></html>`)},
	}
	bindCustomDomainGuard(se)
	registerAuthenticatedRoutes(se)
	registerAssetRoutes(se, t.TempDir())
	registerPublicRoutes(se, fakeFS)

	// Simulate studio root on primary domain.
	r.GET("/{$}", func(re *core.RequestEvent) error {
		return re.String(http.StatusOK, "STUDIO_UI")
	})

	mux, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	return app, mux
}

func TestShortLinkLifecycleRedirectsTargetingPasswordAndCustomDomainGuard(t *testing.T) {
	t.Setenv("DROP_DOMAIN", "links-demo.bigconfig.online")
	t.Setenv("DROP_CUSTOM_DOMAIN", "go.customer.example")

	app, mux := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "https://links-demo.bigconfig.online/", nil)

	// Configure domain root redirect & 404 redirect.
	if _, err := handleWrite(app, req, "settings.domain.set", map[string]any{
		"root_redirect_url": "https://customer.example/home",
		"not_found_url":     "https://customer.example/404",
	}, "owner", "", ""); err != nil {
		t.Fatalf("settings.domain.set: %v", err)
	}

	// Custom domain "/" MUST redirect to root_redirect_url and NEVER serve Studio UI!
	rootReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/", nil)
	rootReq.Host = "go.customer.example"
	rootRec := httptest.NewRecorder()
	mux.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusFound || rootRec.Header().Get("Location") != "https://customer.example/home" {
		t.Fatalf("custom domain root: got %d loc=%q body=%q", rootRec.Code, rootRec.Header().Get("Location"), rootRec.Body.String())
	}

	// Custom domain MUST hide Studio / MCP / API endpoints with 404.
	for _, path := range []string{"/api/links/read", "/mcp", "/oauth/authorize"} {
		blkReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example"+path, nil)
		blkReq.Host = "go.customer.example"
		blkRec := httptest.NewRecorder()
		mux.ServeHTTP(blkRec, blkReq)
		if blkRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on custom domain %s, got %d", path, blkRec.Code)
		}
	}

	// Primary Drop domain "/" serves Studio UI.
	primaryReq := httptest.NewRequest(http.MethodGet, "https://links-demo.bigconfig.online/", nil)
	primaryReq.Host = "links-demo.bigconfig.online"
	primaryRec := httptest.NewRecorder()
	mux.ServeHTTP(primaryRec, primaryReq)
	if primaryRec.Code != http.StatusOK || primaryRec.Body.String() != "STUDIO_UI" {
		t.Fatalf("primary root: got %d %q", primaryRec.Code, primaryRec.Body.String())
	}

	// Create tag, campaign, and short link with UTMs + geo + iOS + OG proxy + placements.
	tagRes, err := handleWrite(app, req, "tag.create", map[string]any{"name": "Launch", "color": "purple"}, "owner", "", "")
	if err != nil {
		t.Fatalf("tag.create: %v", err)
	}
	tagID := tagRes.(map[string]any)["tag"].(LinkTag).ID

	campRes, err := handleWrite(app, req, "campaign.create", map[string]any{
		"name":        "monolith-vs-k8s",
		"description": "Blog post launch across dev communities",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("campaign.create: %v", err)
	}
	campaignID := campRes.(map[string]any)["campaign"].(Campaign).ID

	createRes, err := handleWrite(app, req, "link.create", map[string]any{
		"key":          "launch",
		"url":          "https://customer.example/product",
		"title":        "Product Launch",
		"description":  "Check out our new release",
		"proxy":        true,
		"utm_source":   "twitter",
		"utm_medium":   "social",
		"utm_campaign": "q4",
		"ios_url":      "https://apps.apple.com/app/example",
		"geo":          map[string]string{"IT": "https://customer.example/it"},
		"campaign_id":  campaignID,
		"tag_ids":      []string{tagID},
		"note":         "Main launch thread",
		"placements": []map[string]any{
			{
				"channel": "r/kubernetes",
				"url":     "https://www.reddit.com/r/kubernetes/comments/abc123/monolith/",
				"note":    "Launch post",
			},
		},
	}, "owner", "", "idem-1")
	if err != nil {
		t.Fatalf("link.create: %v", err)
	}
	link := createRes.(map[string]any)["link"].(ShortLink)
	if link.ShortURL != "https://go.customer.example/launch" {
		t.Fatalf("expected custom domain short_url, got %q", link.ShortURL)
	}
	if link.CampaignID != campaignID || link.Note != "Main launch thread" || len(link.Placements) != 1 || link.Placements[0].Channel != "r/kubernetes" {
		t.Fatalf("unexpected campaign/note/placements on created link: %#v", link)
	}

	// Redirect on custom domain with IT geo + QR scan + human UA.
	geoReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/launch?qr=1", nil)
	geoReq.Host = "go.customer.example"
	geoReq.Header.Set("CF-IPCountry", "IT")
	geoReq.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36")
	geoReq.Header.Set("Referer", "https://www.reddit.com/r/startups")
	geoRec := httptest.NewRecorder()
	mux.ServeHTTP(geoRec, geoReq)
	if geoRec.Code != http.StatusFound {
		t.Fatalf("redirect status: got %d", geoRec.Code)
	}
	loc := geoRec.Header().Get("Location")
	if !strings.HasPrefix(loc, "https://customer.example/it?") || !strings.Contains(loc, "utm_source=twitter") || !strings.Contains(loc, "utm_campaign=q4") {
		t.Fatalf("unexpected redirect location: %q", loc)
	}

	// iOS targeting override.
	iosReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/launch", nil)
	iosReq.Host = "go.customer.example"
	iosReq.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1")
	iosRec := httptest.NewRecorder()
	mux.ServeHTTP(iosRec, iosReq)
	if iosRec.Code != http.StatusFound || !strings.HasPrefix(iosRec.Header().Get("Location"), "https://apps.apple.com/app/example?") {
		t.Fatalf("iOS redirect: got %d %q", iosRec.Code, iosRec.Header().Get("Location"))
	}

	// Social crawler OG preview.
	botReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/launch", nil)
	botReq.Host = "go.customer.example"
	botReq.Header.Set("User-Agent", "Twitterbot/1.0")
	botRec := httptest.NewRecorder()
	mux.ServeHTTP(botRec, botReq)
	if botRec.Code != http.StatusOK || !strings.Contains(botRec.Body.String(), `og:title" content="Product Launch"`) {
		t.Fatalf("OG preview failed: %d %s", botRec.Code, botRec.Body.String())
	}

	// Analytics verify 2 human clicks (1 QR, 1 IT, 1 iOS, reddit.com referer).
	anRes, err := handleRead(app, req, "analytics.get", map[string]any{"link_id": link.ID, "period": "7d"})
	if err != nil {
		t.Fatalf("analytics.get: %v", err)
	}
	an := anRes.(map[string]any)
	if an["clicks"].(int64) != 2 || an["qr_scans"].(int64) != 1 {
		t.Fatalf("unexpected analytics: %#v", an)
	}

	// Password-protected link.
	pwRes, err := handleWrite(app, req, "link.create", map[string]any{
		"key":      "vip",
		"url":      "https://customer.example/secret-deck",
		"title":    "Investor Deck",
		"password": "open-sesame",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("pw link.create: %v", err)
	}
	pwLink := pwRes.(map[string]any)["link"].(ShortLink)
	if !pwLink.HasPassword {
		t.Fatalf("expected has_password=true")
	}

	gateReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/vip", nil)
	gateReq.Host = "go.customer.example"
	gateRec := httptest.NewRecorder()
	mux.ServeHTTP(gateRec, gateReq)
	if gateRec.Code != http.StatusOK || !strings.Contains(gateRec.Body.String(), `data-cfasync="false"`) || !strings.Contains(gateRec.Body.String(), `name="links-key" content="vip"`) {
		t.Fatalf("password gate HTML unexpected: %d %s", gateRec.Code, gateRec.Body.String())
	}

	// Wrong password -> 403.
	badBody, _ := json.Marshal(map[string]any{"key": "vip", "password": "wrong"})
	badReq := httptest.NewRequest(http.MethodPost, "https://go.customer.example/api/links/public/unlock", bytes.NewReader(badBody))
	badReq.Host = "go.customer.example"
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong password, got %d", badRec.Code)
	}

	// Correct password -> 200 with destination URL.
	okBody, _ := json.Marshal(map[string]any{"key": "vip", "password": "open-sesame"})
	okReq := httptest.NewRequest(http.MethodPost, "https://go.customer.example/api/links/public/unlock", bytes.NewReader(okBody))
	okReq.Host = "go.customer.example"
	okRec := httptest.NewRecorder()
	mux.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK || !strings.Contains(okRec.Body.String(), "https://customer.example/secret-deck") {
		t.Fatalf("expected unlock success, got %d %s", okRec.Code, okRec.Body.String())
	}

	// Expired link -> redirects to expired_url.
	_, err = handleWrite(app, req, "link.create", map[string]any{
		"key":         "old",
		"url":         "https://customer.example/promo",
		"expires_at":  time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
		"expired_url": "https://customer.example/expired",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("expired link.create: %v", err)
	}
	expReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/old", nil)
	expReq.Host = "go.customer.example"
	expRec := httptest.NewRecorder()
	mux.ServeHTTP(expRec, expReq)
	if expRec.Code != http.StatusFound || expRec.Header().Get("Location") != "https://customer.example/expired" {
		t.Fatalf("expired redirect: got %d %q", expRec.Code, expRec.Header().Get("Location"))
	}
}

func TestCustomDomainReadOnlyStatus(t *testing.T) {
	app, _ := newTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "https://links-abc.bigconfig.online/api/links/read", nil)

	t.Setenv("DROP_CUSTOM_DOMAIN", "go.example.com")
	t.Setenv("DROP_APP_MANAGE_URL", "https://drop.example.test/#/apps/app123")

	res, err := handleRead(app, req, "custom_domain.get", map[string]any{})
	if err != nil {
		t.Fatalf("custom_domain.get: %v", err)
	}
	m := res.(map[string]any)
	if m["hostname"] != "go.example.com" || m["manage_url"] != "https://drop.example.test/#/apps/app123" {
		t.Fatalf("unexpected custom_domain.get result: %#v", m)
	}
	if _, err := handleWrite(app, req, "custom_domain.set", map[string]any{"hostname": "go.example.com"}, "agent", "test", ""); err == nil {
		t.Fatalf("expected custom_domain.set to be rejected (custom domains are managed in Drop)")
	}
}

func TestCampaignsPlacementsAndAnalyticsFilters(t *testing.T) {
	app, mux := newTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "https://links-abc.bigconfig.online/api/links/write", nil)

	// Legacy folder.* ops must be completely gone.
	if _, err := handleRead(app, req, "folder.list", map[string]any{}); err == nil {
		t.Fatalf("expected folder.list to fail")
	}
	if _, err := handleWrite(app, req, "folder.create", map[string]any{"name": "legacy"}, "owner", "", ""); err == nil {
		t.Fatalf("expected folder.create to fail")
	}

	c1Res, err := handleWrite(app, req, "campaign.create", map[string]any{
		"name":        "monolith-vs-k8s",
		"description": "Article launch",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("campaign.create: %v", err)
	}
	c1 := c1Res.(map[string]any)["campaign"].(Campaign)

	tagRes, err := handleWrite(app, req, "tag.create", map[string]any{"name": "organic", "color": "green"}, "owner", "", "")
	if err != nil {
		t.Fatalf("tag.create: %v", err)
	}
	tagID := tagRes.(map[string]any)["tag"].(LinkTag).ID

	l1Res, err := handleWrite(app, req, "link.create", map[string]any{
		"key":         "monolith-k8s",
		"url":         "https://example.com/blog/monolith",
		"campaign_id": c1.ID,
		"tag_ids":     []string{tagID},
		"note":        "Reddit post",
		"placements": []map[string]any{
			{"channel": "r/kubernetes", "url": "https://reddit.com/r/kubernetes/comments/1/post", "note": "Main thread"},
		},
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("link.create l1: %v", err)
	}
	l1 := l1Res.(map[string]any)["link"].(ShortLink)

	// Duplicate copies campaign_id and note, but NOT placements.
	dupRes, err := handleWrite(app, req, "link.duplicate", map[string]any{
		"link_id": l1.ID,
		"key":     "monolith-x",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("link.duplicate: %v", err)
	}
	l2 := dupRes.(map[string]any)["link"].(ShortLink)
	if l2.CampaignID != c1.ID || l2.Note != "Reddit post" || len(l2.Placements) != 0 {
		t.Fatalf("unexpected duplicate link: %#v", l2)
	}

	// Add placement via dedicated op.
	pRes, err := handleWrite(app, req, "placement.create", map[string]any{
		"link_id": l2.ID,
		"channel": "X",
		"url":     "https://x.com/pocketcontext/status/12345",
		"note":    "Launch thread",
	}, "agent", "codex", "")
	if err != nil {
		t.Fatalf("placement.create: %v", err)
	}
	p := pRes.(map[string]any)["placement"].(LinkPlacement)
	if p.Channel != "X" || p.LinkID != l2.ID {
		t.Fatalf("unexpected placement: %#v", p)
	}

	// Search by placement channel and URL.
	listRes, err := handleRead(app, req, "link.list", map[string]any{"search": "kubernetes"})
	if err != nil {
		t.Fatalf("link.list search: %v", err)
	}
	gotLinks := listRes.(map[string]any)["links"].([]ShortLink)
	if len(gotLinks) != 1 || gotLinks[0].Key != "monolith-k8s" || len(gotLinks[0].Placements) != 1 {
		t.Fatalf("expected search by placement channel to return monolith-k8s, got %#v", gotLinks)
	}

	// Record 2 clicks on monolith-x and 1 click on monolith-k8s.
	for _, key := range []string{"monolith-x", "monolith-x", "monolith-k8s"} {
		hit := httptest.NewRequest(http.MethodGet, "https://links-abc.bigconfig.online/"+key, nil)
		hit.Header.Set("User-Agent", "Mozilla/5.0 Chrome/120.0.0.0")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, hit)
		if rec.Code != http.StatusFound {
			t.Fatalf("click %s: got %d", key, rec.Code)
		}
	}

	// campaign.list aggregates links_count and total_clicks.
	campsRes, err := handleRead(app, req, "campaign.list", map[string]any{})
	if err != nil {
		t.Fatalf("campaign.list: %v", err)
	}
	camps := campsRes.(map[string]any)["campaigns"].([]Campaign)
	if len(camps) != 1 || camps[0].LinksCount != 2 || camps[0].TotalClicks != 3 {
		t.Fatalf("unexpected campaign aggregates: %#v", camps)
	}

	// analytics.get filtered by campaign_id aggregates all 3 clicks across both links.
	anRes, err := handleRead(app, req, "analytics.get", map[string]any{"campaign_id": c1.ID, "period": "30d"})
	if err != nil {
		t.Fatalf("analytics.get by campaign: %v", err)
	}
	an := anRes.(map[string]any)
	if an["clicks"].(int64) != 3 {
		t.Fatalf("expected 3 campaign clicks, got %#v", an["clicks"])
	}

	// placement.list filtered by campaign_id returns both placements.
	plRes, err := handleRead(app, req, "placement.list", map[string]any{"campaign_id": c1.ID})
	if err != nil {
		t.Fatalf("placement.list: %v", err)
	}
	rawPl, _ := json.Marshal(plRes)
	if !strings.Contains(string(rawPl), "r/kubernetes") || !strings.Contains(string(rawPl), "x.com/pocketcontext") {
		t.Fatalf("unexpected placement.list output: %s", string(rawPl))
	}

	// Deleting campaign clears campaign_id on links without deleting links.
	if _, err := handleWrite(app, req, "campaign.delete", map[string]any{"campaign_id": c1.ID}, "owner", "", ""); err != nil {
		t.Fatalf("campaign.delete: %v", err)
	}
	afterGet, err := handleRead(app, req, "link.get", map[string]any{"link_id": l1.ID})
	if err != nil {
		t.Fatalf("link.get after campaign.delete: %v", err)
	}
	if afterGet.(map[string]any)["link"].(ShortLink).CampaignID != "" {
		t.Fatalf("expected campaign_id cleared after campaign.delete")
	}
}

func TestLegacyFolderAndCommentsMigration(t *testing.T) {
	app, _ := newTestApp(t)

	// Simulate a pre-migration DB by recreating link_folders and adding folder_id/comments back,
	// then running migrateCampaignsAndPlacements and verifying lossless data migration + cleanup.
	oldFolders := core.NewBaseCollection("link_folders")
	oldFolders.Fields.Add(&core.TextField{Name: "name", Required: true})
	oldFolders.Fields.Add(&core.TextField{Name: "description"})
	oldFolders.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	oldFolders.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})
	if err := app.Save(oldFolders); err != nil {
		t.Fatalf("create legacy link_folders: %v", err)
	}
	fRec := core.NewRecord(oldFolders)
	fRec.Set("name", "Legacy Launch")
	fRec.Set("description", "Migrated from folders")
	if err := app.Save(fRec); err != nil {
		t.Fatalf("save legacy folder: %v", err)
	}

	slCol, err := app.FindCollectionByNameOrId("short_links")
	if err != nil {
		t.Fatal(err)
	}
	slCol.Fields.Add(&core.TextField{Name: "folder_id"})
	slCol.Fields.Add(&core.TextField{Name: "comments"})
	if err := app.Save(slCol); err != nil {
		t.Fatalf("add legacy columns: %v", err)
	}
	lRec := core.NewRecord(slCol)
	lRec.Set("key", "migrated-link")
	lRec.Set("url", "https://example.com/migrated")
	lRec.Set("folder_id", fRec.Id)
	lRec.Set("comments", "Legacy note text")
	lRec.Set("tags_json", "[]")
	lRec.Set("geo_json", "{}")
	if err := app.Save(lRec); err != nil {
		t.Fatalf("save legacy link: %v", err)
	}

	if err := migrateCampaignsAndPlacements(app); err != nil {
		t.Fatalf("migrateCampaignsAndPlacements: %v", err)
	}

	if _, err := app.FindCollectionByNameOrId("link_folders"); err == nil {
		t.Fatalf("expected link_folders collection to be dropped")
	}
	camp, err := app.FindRecordById("campaigns", fRec.Id)
	if err != nil || camp.GetString("name") != "Legacy Launch" || camp.GetString("description") != "Migrated from folders" {
		t.Fatalf("expected migrated campaign record, got %v %v", camp, err)
	}
	slColAfter, err := app.FindCollectionByNameOrId("short_links")
	if err != nil {
		t.Fatal(err)
	}
	if slColAfter.Fields.GetByName("folder_id") != nil || slColAfter.Fields.GetByName("comments") != nil {
		t.Fatalf("expected folder_id and comments columns to be dropped")
	}
	lAfter, err := app.FindRecordById("short_links", lRec.Id)
	if err != nil {
		t.Fatal(err)
	}
	if lAfter.GetString("campaign_id") != fRec.Id || lAfter.GetString("note") != "Legacy note text" {
		t.Fatalf("expected campaign_id and note migrated, got campaign_id=%q note=%q", lAfter.GetString("campaign_id"), lAfter.GetString("note"))
	}
}
