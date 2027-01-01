package linksruntime

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func recordToShortLink(r *core.Record, canonicalBase, platformBase string) ShortLink {
	key := r.GetString("key")
	shortURL := ""
	platformURL := ""
	if key != "" && canonicalBase != "" {
		shortURL = strings.TrimRight(canonicalBase, "/") + "/" + key
	}
	if key != "" && platformBase != "" {
		platformURL = strings.TrimRight(platformBase, "/") + "/" + key
	}
	var geo map[string]string
	if raw := r.GetString("geo_json"); raw != "" && raw != "{}" {
		_ = json.Unmarshal([]byte(raw), &geo)
	}
	tagIDs := []string{}
	if raw := r.GetString("tags_json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &tagIDs)
	}
	return ShortLink{
		ID:            r.Id,
		Key:           key,
		URL:           r.GetString("url"),
		ShortURL:      shortURL,
		PlatformURL:   platformURL,
		Title:         r.GetString("title"),
		Description:   r.GetString("description"),
		ImageAssetID:  r.GetString("image_asset_id"),
		ImageURL:      r.GetString("image_url"),
		Proxy:         r.GetBool("proxy"),
		UTMSource:     r.GetString("utm_source"),
		UTMMedium:     r.GetString("utm_medium"),
		UTMCampaign:   r.GetString("utm_campaign"),
		UTMTerm:       r.GetString("utm_term"),
		UTMContent:    r.GetString("utm_content"),
		HasPassword:   r.GetBool("has_password"),
		ExpiresAt:     r.GetString("expires_at"),
		ExpiredURL:    r.GetString("expired_url"),
		IOSURL:        r.GetString("ios_url"),
		AndroidURL:    r.GetString("android_url"),
		Geo:           geo,
		CampaignID:    r.GetString("campaign_id"),
		TagIDs:        tagIDs,
		Placements:    []LinkPlacement{},
		Note:          r.GetString("note"),
		DoIndex:       r.GetBool("do_index"),
		PublicStats:   r.GetBool("public_stats"),
		ClicksCount:   int64(r.GetInt("clicks_count")),
		LastClickedAt: r.GetString("last_clicked_at"),
		DisabledAt:    r.GetString("disabled_at"),
		ArchivedAt:    r.GetString("archived_at"),
		Created:       r.GetString("created"),
		Updated:       r.GetString("updated"),
	}
}

func recordToPlacement(r *core.Record) LinkPlacement {
	return LinkPlacement{
		ID:       r.Id,
		LinkID:   r.GetString("link_id"),
		Channel:  r.GetString("channel"),
		URL:      r.GetString("url"),
		Note:     r.GetString("note"),
		PlacedAt: r.GetString("placed_at"),
		Created:  r.GetString("created"),
		Updated:  r.GetString("updated"),
	}
}

func loadPlacementsByLinkIDs(app core.App, linkIDs []string) map[string][]LinkPlacement {
	out := make(map[string][]LinkPlacement, len(linkIDs))
	if len(linkIDs) == 0 {
		return out
	}
	placeholders := make([]string, len(linkIDs))
	params := dbx.Params{}
	for i, id := range linkIDs {
		k := fmt.Sprintf("id%d", i)
		placeholders[i] = "{:" + k + "}"
		params[k] = id
	}
	var rows []struct {
		ID       string `db:"id"`
		LinkID   string `db:"link_id"`
		Channel  string `db:"channel"`
		URL      string `db:"url"`
		Note     string `db:"note"`
		PlacedAt string `db:"placed_at"`
		Created  string `db:"created"`
		Updated  string `db:"updated"`
	}
	q := `SELECT id, link_id, channel, url, note, placed_at, created, updated
		FROM link_placements
		WHERE link_id IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY created ASC, id ASC`
	if err := app.DB().NewQuery(q).Bind(params).All(&rows); err != nil {
		return out
	}
	for _, row := range rows {
		out[row.LinkID] = append(out[row.LinkID], LinkPlacement{
			ID:       row.ID,
			LinkID:   row.LinkID,
			Channel:  row.Channel,
			URL:      row.URL,
			Note:     row.Note,
			PlacedAt: row.PlacedAt,
			Created:  row.Created,
			Updated:  row.Updated,
		})
	}
	return out
}

func attachPlacements(app core.App, links []ShortLink) {
	if len(links) == 0 {
		return
	}
	ids := make([]string, len(links))
	for i := range links {
		ids[i] = links[i].ID
	}
	byLink := loadPlacementsByLinkIDs(app, ids)
	for i := range links {
		if ps := byLink[links[i].ID]; len(ps) > 0 {
			links[i].Placements = ps
		} else {
			links[i].Placements = []LinkPlacement{}
		}
	}
}

func findLinkByRef(app core.App, idOrKey string) (*core.Record, error) {
	ref := strings.TrimSpace(idOrKey)
	if ref == "" {
		return nil, badRequest("link_id or key is required.")
	}
	if rec, err := app.FindRecordById("short_links", ref); err == nil {
		return rec, nil
	}
	if rec, err := app.FindFirstRecordByFilter("short_links", "key = {:k} && archived_at = ''", dbx.Params{"k": ref}); err == nil {
		return rec, nil
	}
	return nil, notFound("Short link not found.")
}

func writeAudit(app core.App, linkID, eventType, actor, reportedAgent string, detail map[string]any) {
	col, err := app.FindCachedCollectionByNameOrId("link_audit_events")
	if err != nil {
		return
	}
	rec := core.NewRecord(col)
	rec.Set("link_id", linkID)
	rec.Set("event_type", eventType)
	rec.Set("actor", actor)
	rec.Set("reported_agent", strings.TrimSpace(reportedAgent))
	raw, _ := json.Marshal(detail)
	rec.Set("detail_json", string(raw))
	_ = app.Save(rec)
}

func handleRead(app core.App, r *http.Request, op string, input map[string]any) (any, error) {
	canonicalBase, platformBase, customDomain, primaryDomain := CanonicalBaseURL(r)

	switch op {
	case "workspace.info":
		var linksCount int
		var totalClicks int64
		_ = app.DB().NewQuery("SELECT COUNT(*) FROM short_links WHERE archived_at = ''").Row(&linksCount)
		_ = app.DB().NewQuery("SELECT COALESCE(SUM(clicks_count), 0) FROM short_links WHERE archived_at = ''").Row(&totalClicks)
		return WorkspaceInfo{
			PrimaryDomain:    primaryDomain,
			CustomDomain:     customDomain,
			CanonicalBaseURL: canonicalBase,
			PlatformBaseURL:  platformBase,
			LinksCount:       linksCount,
			TotalClicks:      totalClicks,
			DomainSettings:   getDomainSettings(app),
		}, nil

	case "settings.get":
		return map[string]any{
			"mcp_redirect_exceptions": getMCPRedirectExceptions(app),
			"domain_settings":         getDomainSettings(app),
			"primary_domain":          primaryDomain,
			"custom_domain":           customDomain,
			"canonical_base_url":      canonicalBase,
			"platform_base_url":       platformBase,
		}, nil

	case "custom_domain.get":
		return map[string]any{
			"hostname":    customDomain,
			"manage_url":  strings.TrimSpace(os.Getenv("DROP_APP_MANAGE_URL")),
			"support_url": strings.TrimSpace(os.Getenv("DROP_APP_SUPPORT_URL")),
		}, nil

	case "link.list":
		archived, _ := input["archived"].(bool)
		search := strings.ToLower(strings.TrimSpace(strField(input, "search")))
		campaignID := strings.TrimSpace(strField(input, "campaign_id"))
		tagID := strings.TrimSpace(strField(input, "tag_id"))
		channel := strings.ToLower(strings.TrimSpace(strField(input, "channel")))
		sortBy := strings.TrimSpace(strField(input, "sort"))
		limit := intField(input, "limit", 100)
		offset := intField(input, "offset", 0)
		if limit < 1 || limit > 500 {
			limit = 100
		}
		if offset < 0 {
			offset = 0
		}
		orderExpr := "l.created DESC"
		switch sortBy {
		case "clicks":
			orderExpr = "l.clicks_count DESC, l.created DESC"
		case "last_clicked":
			orderExpr = "l.last_clicked_at DESC, l.created DESC"
		}

		clauses := []string{}
		params := dbx.Params{"lim": limit, "off": offset}
		if archived {
			clauses = append(clauses, "l.archived_at != ''")
		} else {
			clauses = append(clauses, "l.archived_at = ''")
		}
		if campaignID != "" {
			clauses = append(clauses, "l.campaign_id = {:campaign}")
			params["campaign"] = campaignID
		}
		if tagID != "" {
			clauses = append(clauses, "instr(l.tags_json, {:tag}) > 0")
			params["tag"] = `"` + tagID + `"`
		}
		if channel != "" {
			clauses = append(clauses, "EXISTS (SELECT 1 FROM link_placements p WHERE p.link_id = l.id AND LOWER(p.channel) LIKE {:ch})")
			params["ch"] = "%" + channel + "%"
		}
		if search != "" {
			clauses = append(clauses, `(
				LOWER(l.key) LIKE {:q}
				OR LOWER(l.url) LIKE {:q}
				OR LOWER(l.title) LIKE {:q}
				OR LOWER(l.note) LIKE {:q}
				OR EXISTS (
					SELECT 1 FROM link_placements p
					WHERE p.link_id = l.id
					AND (LOWER(p.channel) LIKE {:q} OR LOWER(p.url) LIKE {:q} OR LOWER(p.note) LIKE {:q})
				)
			)`)
			params["q"] = "%" + search + "%"
		}
		var idRows []struct {
			ID string `db:"id"`
		}
		q := `SELECT l.id FROM short_links l WHERE ` + strings.Join(clauses, " AND ") + ` ORDER BY ` + orderExpr + ` LIMIT {:lim} OFFSET {:off}`
		if err := app.DB().NewQuery(q).Bind(params).All(&idRows); err != nil {
			return nil, err
		}
		links := make([]ShortLink, 0, len(idRows))
		if len(idRows) > 0 {
			ids := make([]string, len(idRows))
			for i, row := range idRows {
				ids[i] = row.ID
			}
			recs, err := app.FindRecordsByIds("short_links", ids)
			if err != nil {
				return nil, err
			}
			byID := make(map[string]*core.Record, len(recs))
			for _, rec := range recs {
				byID[rec.Id] = rec
			}
			for _, id := range ids {
				if rec, ok := byID[id]; ok {
					links = append(links, recordToShortLink(rec, canonicalBase, platformBase))
				}
			}
			attachPlacements(app, links)
		}
		return map[string]any{
			"links":              links,
			"primary_domain":     primaryDomain,
			"custom_domain":      customDomain,
			"canonical_base_url": canonicalBase,
		}, nil

	case "link.get":
		ref := strField(input, "link_id")
		if ref == "" {
			ref = strField(input, "key")
		}
		rec, err := findLinkByRef(app, ref)
		if err != nil {
			return nil, err
		}
		link := recordToShortLink(rec, canonicalBase, platformBase)
		byLink := loadPlacementsByLinkIDs(app, []string{link.ID})
		if ps := byLink[link.ID]; len(ps) > 0 {
			link.Placements = ps
		}
		return map[string]any{
			"link":               link,
			"custom_domain":      customDomain,
			"canonical_base_url": canonicalBase,
		}, nil

	case "analytics.get":
		linkID := strings.TrimSpace(strField(input, "link_id"))
		if linkID == "" {
			if k := strings.TrimSpace(strField(input, "key")); k != "" {
				if rec, err := findLinkByRef(app, k); err == nil {
					linkID = rec.Id
				}
			}
		}
		campaignID := strings.TrimSpace(strField(input, "campaign_id"))
		tagID := strings.TrimSpace(strField(input, "tag_id"))
		period := strings.TrimSpace(strField(input, "period"))
		if period == "" {
			period = "30d"
		}
		includeBots, _ := input["include_bots"].(bool)
		return computeAnalytics(app, linkID, campaignID, tagID, period, includeBots, canonicalBase)

	case "clicks.list":
		linkID := strings.TrimSpace(strField(input, "link_id"))
		campaignID := strings.TrimSpace(strField(input, "campaign_id"))
		tagID := strings.TrimSpace(strField(input, "tag_id"))
		limit := intField(input, "limit", 50)
		if limit < 1 || limit > 200 {
			limit = 50
		}
		tagPat := ""
		if tagID != "" {
			tagPat = `"` + tagID + `"`
		}
		var rows []struct {
			ID          string `db:"id" json:"id"`
			LinkID      string `db:"link_id" json:"link_id"`
			Key         string `db:"key" json:"key"`
			Country     string `db:"country" json:"country"`
			Device      string `db:"device" json:"device"`
			OS          string `db:"os" json:"os"`
			Browser     string `db:"browser" json:"browser"`
			Referer     string `db:"referer" json:"referer"`
			UTMSource   string `db:"utm_source" json:"utm_source,omitempty"`
			UTMMedium   string `db:"utm_medium" json:"utm_medium,omitempty"`
			UTMCampaign string `db:"utm_campaign" json:"utm_campaign,omitempty"`
			QR          bool   `db:"qr" json:"qr"`
			Bot         bool   `db:"bot" json:"bot"`
			Created     string `db:"created" json:"created"`
		}
		err := app.DB().NewQuery(`SELECT c.id, c.link_id, c.key, c.country, c.device, c.os, c.browser, c.referer, c.utm_source, c.utm_medium, c.utm_campaign, c.qr, c.bot, c.created
			FROM link_clicks c
			LEFT JOIN short_links l ON l.id = c.link_id
			WHERE ({:l} = '' OR c.link_id = {:l})
				AND ({:camp} = '' OR COALESCE(l.campaign_id, '') = {:camp})
				AND ({:tag} = '' OR instr(COALESCE(l.tags_json, ''), {:tag}) > 0)
			ORDER BY c.created DESC LIMIT {:lim}`).
			Bind(dbx.Params{"l": linkID, "camp": campaignID, "tag": tagPat, "lim": limit}).All(&rows)
		if err != nil {
			return nil, err
		}
		if rows == nil {
			rows = rows[:0]
		}
		return map[string]any{"clicks": rows}, nil

	case "tag.list":
		recs, err := app.FindRecordsByFilter("link_tags", "", "name", 200, 0)
		if err != nil {
			return nil, err
		}
		tags := make([]LinkTag, 0, len(recs))
		for _, rec := range recs {
			var cnt int
			_ = app.DB().NewQuery("SELECT COUNT(*) FROM short_links WHERE archived_at = '' AND instr(tags_json, {:q}) > 0").
				Bind(dbx.Params{"q": `"` + rec.Id + `"`}).Row(&cnt)
			tags = append(tags, LinkTag{
				ID:         rec.Id,
				Name:       rec.GetString("name"),
				Color:      rec.GetString("color"),
				LinksCount: cnt,
				Created:    rec.GetString("created"),
				Updated:    rec.GetString("updated"),
			})
		}
		return map[string]any{"tags": tags}, nil

	case "campaign.list":
		recs, err := app.FindRecordsByFilter("campaigns", "", "name", 200, 0)
		if err != nil {
			return nil, err
		}
		campaigns := make([]Campaign, 0, len(recs))
		for _, rec := range recs {
			var cnt int
			var clicks int64
			_ = app.DB().NewQuery("SELECT COUNT(*), COALESCE(SUM(clicks_count), 0) FROM short_links WHERE archived_at = '' AND campaign_id = {:c}").
				Bind(dbx.Params{"c": rec.Id}).Row(&cnt, &clicks)
			campaigns = append(campaigns, Campaign{
				ID:          rec.Id,
				Name:        rec.GetString("name"),
				Description: rec.GetString("description"),
				LinksCount:  cnt,
				TotalClicks: clicks,
				Created:     rec.GetString("created"),
				Updated:     rec.GetString("updated"),
			})
		}
		return map[string]any{"campaigns": campaigns}, nil

	case "placement.list":
		linkID := strings.TrimSpace(strField(input, "link_id"))
		if linkID == "" {
			if k := strings.TrimSpace(strField(input, "key")); k != "" {
				if rec, err := findLinkByRef(app, k); err == nil {
					linkID = rec.Id
				}
			}
		}
		campaignID := strings.TrimSpace(strField(input, "campaign_id"))
		channel := strings.ToLower(strings.TrimSpace(strField(input, "channel")))
		limit := intField(input, "limit", 200)
		if limit < 1 || limit > 500 {
			limit = 200
		}
		channelPat := ""
		if channel != "" {
			channelPat = "%" + channel + "%"
		}
		var rows []struct {
			ID       string `db:"id" json:"id"`
			LinkID   string `db:"link_id" json:"link_id"`
			LinkKey  string `db:"link_key" json:"link_key,omitempty"`
			Channel  string `db:"channel" json:"channel"`
			URL      string `db:"url" json:"url,omitempty"`
			Note     string `db:"note" json:"note,omitempty"`
			PlacedAt string `db:"placed_at" json:"placed_at,omitempty"`
			Created  string `db:"created" json:"created,omitempty"`
			Updated  string `db:"updated" json:"updated,omitempty"`
		}
		err := app.DB().NewQuery(`SELECT p.id, p.link_id, COALESCE(l.key, '') AS link_key, p.channel, p.url, p.note, p.placed_at, p.created, p.updated
			FROM link_placements p
			LEFT JOIN short_links l ON l.id = p.link_id
			WHERE ({:l} = '' OR p.link_id = {:l})
				AND ({:camp} = '' OR COALESCE(l.campaign_id, '') = {:camp})
				AND ({:ch} = '' OR LOWER(p.channel) LIKE {:ch})
			ORDER BY p.created DESC LIMIT {:lim}`).
			Bind(dbx.Params{"l": linkID, "camp": campaignID, "ch": channelPat, "lim": limit}).All(&rows)
		if err != nil {
			return nil, err
		}
		if rows == nil {
			rows = rows[:0]
		}
		return map[string]any{"placements": rows}, nil

	case "utm.list":
		recs, err := app.FindRecordsByFilter("utm_templates", "", "name", 200, 0)
		if err != nil {
			return nil, err
		}
		out := make([]UTMTemplate, 0, len(recs))
		for _, rec := range recs {
			out = append(out, UTMTemplate{
				ID:          rec.Id,
				Name:        rec.GetString("name"),
				UTMSource:   rec.GetString("utm_source"),
				UTMMedium:   rec.GetString("utm_medium"),
				UTMCampaign: rec.GetString("utm_campaign"),
				UTMTerm:     rec.GetString("utm_term"),
				UTMContent:  rec.GetString("utm_content"),
				Created:     rec.GetString("created"),
				Updated:     rec.GetString("updated"),
			})
		}
		return map[string]any{"templates": out}, nil

	case "events.list":
		linkID := strings.TrimSpace(strField(input, "link_id"))
		limit := intField(input, "limit", 50)
		if limit < 1 || limit > 200 {
			limit = 50
		}
		filter := ""
		params := dbx.Params{}
		if linkID != "" {
			filter = "link_id = {:l}"
			params["l"] = linkID
		}
		recs, err := app.FindRecordsByFilter("link_audit_events", filter, "-created", limit, 0, params)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(recs))
		for _, rec := range recs {
			var detail any
			_ = json.Unmarshal([]byte(rec.GetString("detail_json")), &detail)
			out = append(out, map[string]any{
				"id":             rec.Id,
				"link_id":        rec.GetString("link_id"),
				"event_type":     rec.GetString("event_type"),
				"actor":          rec.GetString("actor"),
				"reported_agent": rec.GetString("reported_agent"),
				"detail":         detail,
				"created":        rec.GetString("created"),
			})
		}
		return map[string]any{"events": out}, nil

	default:
		return nil, badRequest("Unknown read operation: " + op)
	}
}

func computeAnalytics(app core.App, linkID, campaignID, tagID, period string, includeBots bool, canonicalBase string) (map[string]any, error) {
	var since string
	now := time.Now().UTC()
	bucketExpr := "substr(c.created, 1, 10)"
	switch period {
	case "24h":
		since = now.Add(-24 * time.Hour).Format("2006-01-02 15:04:05")
		bucketExpr = "substr(c.created, 1, 13) || ':00'"
	case "7d":
		since = now.AddDate(0, 0, -7).Format("2006-01-02 15:04:05")
	case "30d":
		since = now.AddDate(0, 0, -30).Format("2006-01-02 15:04:05")
	case "90d":
		since = now.AddDate(0, 0, -90).Format("2006-01-02 15:04:05")
	case "all":
		since = ""
	default:
		return nil, badRequest("period must be 24h, 7d, 30d, 90d, or all.")
	}
	tagPat := ""
	if tagID != "" {
		tagPat = `"` + tagID + `"`
	}
	params := dbx.Params{"l": linkID, "camp": campaignID, "tag": tagPat, "since": since}
	botClause := " AND c.bot = 0"
	if includeBots {
		botClause = ""
	}
	baseWhere := "({:l} = '' OR c.link_id = {:l}) AND ({:camp} = '' OR COALESCE(l.campaign_id, '') = {:camp}) AND ({:tag} = '' OR instr(COALESCE(l.tags_json, ''), {:tag}) > 0) AND ({:since} = '' OR c.created >= {:since})"
	where := baseWhere + botClause
	fromJoin := "FROM link_clicks c LEFT JOIN short_links l ON l.id = c.link_id"

	var totalClicks, qrScans, botClicks int64
	_ = app.DB().NewQuery("SELECT COUNT(*) " + fromJoin + " WHERE " + where).Bind(params).Row(&totalClicks)
	_ = app.DB().NewQuery("SELECT COUNT(*) " + fromJoin + " WHERE c.qr = 1 AND " + where).Bind(params).Row(&qrScans)
	_ = app.DB().NewQuery("SELECT COUNT(*) " + fromJoin + " WHERE c.bot = 1 AND " + baseWhere).Bind(params).Row(&botClicks)

	type seriesRow struct {
		Bucket string `db:"bucket" json:"bucket"`
		Clicks int64  `db:"clicks" json:"clicks"`
		QR     int64  `db:"qr" json:"qr"`
	}
	timeseries := []seriesRow{}
	_ = app.DB().NewQuery(`SELECT ` + bucketExpr + ` AS bucket, COUNT(*) AS clicks, SUM(CASE WHEN c.qr=1 THEN 1 ELSE 0 END) AS qr
		` + fromJoin + ` WHERE ` + where + ` GROUP BY bucket ORDER BY bucket ASC`).Bind(params).All(&timeseries)

	type countBucket struct {
		Label string `db:"label" json:"label"`
		Count int64  `db:"cnt" json:"count"`
	}
	queryBuckets := func(expr string, limit int) []countBucket {
		out := []countBucket{}
		_ = app.DB().NewQuery(fmt.Sprintf(`SELECT %s AS label, COUNT(*) AS cnt %s WHERE %s GROUP BY label ORDER BY cnt DESC LIMIT %d`, expr, fromJoin, where, limit)).
			Bind(params).All(&out)
		return out
	}

	countries := queryBuckets("CASE WHEN c.country='' THEN 'Unknown' ELSE c.country END", 15)
	devices := queryBuckets("CASE WHEN c.device='' THEN 'desktop' ELSE c.device END", 8)
	oses := queryBuckets("CASE WHEN c.os='' THEN 'Other' ELSE c.os END", 10)
	browsers := queryBuckets("CASE WHEN c.browser='' THEN 'Other' ELSE c.browser END", 10)
	referers := queryBuckets("CASE WHEN c.referer='' THEN 'Direct' ELSE c.referer END", 15)
	utmSources := queryBuckets("c.utm_source", 12)
	utmMediums := queryBuckets("c.utm_medium", 12)
	utmCampaigns := queryBuckets("c.utm_campaign", 12)
	filterNonEmpty := func(in []countBucket) []countBucket {
		out := make([]countBucket, 0, len(in))
		for _, b := range in {
			if strings.TrimSpace(b.Label) != "" {
				out = append(out, b)
			}
		}
		return out
	}

	campaignBuckets := []countBucket{}
	_ = app.DB().NewQuery(`SELECT cp.name AS label, COUNT(*) AS cnt
		FROM link_clicks c
		JOIN short_links l ON l.id = c.link_id
		JOIN campaigns cp ON cp.id = l.campaign_id
		WHERE ` + where + `
		GROUP BY cp.id ORDER BY cnt DESC LIMIT 12`).Bind(params).All(&campaignBuckets)

	type topLink struct {
		LinkID   string `db:"link_id" json:"link_id"`
		Key      string `db:"key" json:"key"`
		ShortURL string `json:"short_url"`
		URL      string `db:"url" json:"url"`
		Clicks   int64  `db:"cnt" json:"clicks"`
	}
	topLinks := []topLink{}
	_ = app.DB().NewQuery(`SELECT c.link_id, COALESCE(l.key, c.key) AS key, COALESCE(l.url, '') AS url, COUNT(*) AS cnt
		` + fromJoin + `
		WHERE ` + where + `
		GROUP BY c.link_id ORDER BY cnt DESC LIMIT 15`).Bind(params).All(&topLinks)
	for i := range topLinks {
		if topLinks[i].Key != "" && canonicalBase != "" {
			topLinks[i].ShortURL = strings.TrimRight(canonicalBase, "/") + "/" + topLinks[i].Key
		}
	}

	return map[string]any{
		"period":        period,
		"clicks":        totalClicks,
		"qr_scans":      qrScans,
		"bot_clicks":    botClicks,
		"timeseries":    timeseries,
		"top_links":     topLinks,
		"campaigns":     campaignBuckets,
		"countries":     countries,
		"devices":       devices,
		"os":            oses,
		"browsers":      browsers,
		"referers":      referers,
		"utm_sources":   filterNonEmpty(utmSources),
		"utm_mediums":   filterNonEmpty(utmMediums),
		"utm_campaigns": filterNonEmpty(utmCampaigns),
	}, nil
}

func handleWrite(app core.App, r *http.Request, op string, input map[string]any, actor, reportedAgent, idemKey string) (any, error) {
	if idemKey = strings.TrimSpace(idemKey); idemKey != "" {
		if len(idemKey) > 128 {
			return nil, badRequest("idempotency_key is too long.")
		}
		var prevOp, prevJSON string
		err := app.DB().NewQuery("SELECT op, response_json FROM _links_idempotency WHERE key={:k}").
			Bind(dbx.Params{"k": idemKey}).Row(&prevOp, &prevJSON)
		if err == nil {
			if prevOp != op {
				return nil, conflict("idempotency_key already used for a different operation.")
			}
			var cached any
			if json.Unmarshal([]byte(prevJSON), &cached) == nil {
				return cached, nil
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	var result any
	err := app.RunInTransaction(func(tx core.App) error {
		var werr error
		result, werr = executeWrite(tx, r, op, input, actor, reportedAgent)
		if werr != nil {
			return werr
		}
		if idemKey != "" {
			raw, _ := json.Marshal(result)
			_, _ = tx.DB().NewQuery(`INSERT OR REPLACE INTO _links_idempotency(key, op, response_json) VALUES({:k}, {:o}, {:r})`).
				Bind(dbx.Params{"k": idemKey, "o": op, "r": string(raw)}).Execute()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func executeWrite(tx core.App, r *http.Request, op string, input map[string]any, actor, reportedAgent string) (any, error) {
	canonicalBase, platformBase, _, _ := CanonicalBaseURL(r)
	nowStr := time.Now().UTC().Format(time.RFC3339)

	switch op {
	case "settings.mcp_redirects.set":
		if actor != "owner" {
			return nil, &apiError{Status: http.StatusForbidden, Message: "Only the workspace owner may update MCP OAuth redirect exceptions."}
		}
		var list []string
		if raw, ok := input["exceptions"]; ok {
			b, _ := json.Marshal(raw)
			_ = json.Unmarshal(b, &list)
		}
		if err := setMCPRedirectExceptions(tx, list); err != nil {
			return nil, err
		}
		writeAudit(tx, "", op, actor, reportedAgent, map[string]any{"count": len(list)})
		return map[string]any{"mcp_redirect_exceptions": getMCPRedirectExceptions(tx)}, nil

	case "settings.domain.set":
		ds := getDomainSettings(tx)
		if v, ok := input["root_redirect_url"].(string); ok {
			ds.RootRedirectURL = v
		}
		if v, ok := input["not_found_url"].(string); ok {
			ds.NotFoundURL = v
		}
		if v, ok := input["expired_url"].(string); ok {
			ds.ExpiredURL = v
		}
		if err := setDomainSettings(tx, ds); err != nil {
			return nil, err
		}
		writeAudit(tx, "", op, actor, reportedAgent, map[string]any{"root_redirect_url": ds.RootRedirectURL})
		return map[string]any{"domain_settings": getDomainSettings(tx)}, nil

	case "link.create":
		targetURL := strings.TrimSpace(strField(input, "url"))
		if !validRequiredURL(targetURL) {
			return nil, badRequest("A valid http(s) destination url is required.")
		}
		key := strings.TrimSpace(strField(input, "key"))
		if key == "" {
			for i := 0; i < 16; i++ {
				cand := randomShortKey(7)
				if !keyExists(tx, cand, "") {
					key = cand
					break
				}
			}
			if key == "" {
				return nil, badRequest("Could not generate a unique short key.")
			}
		} else {
			if !validKey(key) {
				return nil, badRequest("key must start with a letter or digit, use letters/digits/-/_ (max 128 chars), and not be a reserved path.")
			}
			if keyExists(tx, key, "") {
				return nil, conflict("This short key is already in use.")
			}
		}
		col, err := tx.FindCachedCollectionByNameOrId("short_links")
		if err != nil {
			return nil, err
		}
		rec := core.NewRecord(col)
		rec.Set("key", key)
		rec.Set("url", targetURL)
		rec.Set("tags_json", "[]")
		rec.Set("geo_json", "{}")
		if err := applyLinkFields(rec, input, true); err != nil {
			return nil, err
		}
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		if rawPlacements, ok := input["placements"]; ok {
			if err := syncLinkPlacements(tx, rec.Id, rawPlacements); err != nil {
				return nil, err
			}
		}
		writeAudit(tx, rec.Id, op, actor, reportedAgent, map[string]any{"key": key, "url": targetURL})
		link := recordToShortLink(rec, canonicalBase, platformBase)
		if ps := loadPlacementsByLinkIDs(tx, []string{rec.Id})[rec.Id]; len(ps) > 0 {
			link.Placements = ps
		}
		return map[string]any{"link": link}, nil

	case "link.update":
		ref := strField(input, "link_id")
		if ref == "" {
			ref = strField(input, "key")
		}
		rec, err := findLinkByRef(tx, ref)
		if err != nil {
			return nil, err
		}
		if newKey, ok := input["new_key"].(string); ok {
			newKey = strings.TrimSpace(newKey)
			if newKey != "" && newKey != rec.GetString("key") {
				if !validKey(newKey) {
					return nil, badRequest("Invalid short key.")
				}
				if keyExists(tx, newKey, rec.Id) {
					return nil, conflict("This short key is already in use.")
				}
				rec.Set("key", newKey)
			}
		} else if k, ok := input["key"].(string); ok && strField(input, "link_id") != "" {
			k = strings.TrimSpace(k)
			if k != "" && k != rec.GetString("key") {
				if !validKey(k) {
					return nil, badRequest("Invalid short key.")
				}
				if keyExists(tx, k, rec.Id) {
					return nil, conflict("This short key is already in use.")
				}
				rec.Set("key", k)
			}
		}
		if err := applyLinkFields(rec, input, false); err != nil {
			return nil, err
		}
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		if rawPlacements, ok := input["placements"]; ok {
			if err := syncLinkPlacements(tx, rec.Id, rawPlacements); err != nil {
				return nil, err
			}
		}
		writeAudit(tx, rec.Id, op, actor, reportedAgent, map[string]any{"key": rec.GetString("key")})
		link := recordToShortLink(rec, canonicalBase, platformBase)
		if ps := loadPlacementsByLinkIDs(tx, []string{rec.Id})[rec.Id]; len(ps) > 0 {
			link.Placements = ps
		}
		return map[string]any{"link": link}, nil

	case "link.duplicate":
		src, err := findLinkByRef(tx, strField(input, "link_id"))
		if err != nil {
			return nil, err
		}
		newKey := strings.TrimSpace(strField(input, "key"))
		if newKey == "" {
			for i := 0; i < 16; i++ {
				cand := randomShortKey(7)
				if !keyExists(tx, cand, "") {
					newKey = cand
					break
				}
			}
		} else if !validKey(newKey) {
			return nil, badRequest("Invalid short key.")
		} else if keyExists(tx, newKey, "") {
			return nil, conflict("This short key is already in use.")
		}
		col, err := tx.FindCachedCollectionByNameOrId("short_links")
		if err != nil {
			return nil, err
		}
		dup := core.NewRecord(col)
		for _, f := range []string{
			"url", "title", "description", "image_asset_id", "image_url", "proxy",
			"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content",
			"expires_at", "expired_url", "ios_url", "android_url", "geo_json",
			"campaign_id", "tags_json", "note", "do_index", "public_stats",
		} {
			dup.Set(f, src.Get(f))
		}
		dup.Set("key", newKey)
		if err := tx.Save(dup); err != nil {
			return nil, err
		}
		writeAudit(tx, dup.Id, op, actor, reportedAgent, map[string]any{"source_id": src.Id, "key": newKey})
		return map[string]any{"link": recordToShortLink(dup, canonicalBase, platformBase)}, nil

	case "link.toggle_disabled":
		rec, err := findLinkByRef(tx, strField(input, "link_id"))
		if err != nil {
			return nil, err
		}
		if rec.GetString("disabled_at") == "" {
			rec.Set("disabled_at", nowStr)
		} else {
			rec.Set("disabled_at", "")
		}
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, rec.Id, op, actor, reportedAgent, map[string]any{"disabled": rec.GetString("disabled_at") != ""})
		return map[string]any{"link": recordToShortLink(rec, canonicalBase, platformBase)}, nil

	case "link.archive":
		rec, err := findLinkByRef(tx, strField(input, "link_id"))
		if err != nil {
			return nil, err
		}
		rec.Set("archived_at", nowStr)
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, rec.Id, op, actor, reportedAgent, map[string]any{"key": rec.GetString("key")})
		return map[string]any{"link": recordToShortLink(rec, canonicalBase, platformBase)}, nil

	case "link.restore":
		rec, err := tx.FindRecordById("short_links", strField(input, "link_id"))
		if err != nil {
			return nil, notFound("Short link not found.")
		}
		if keyExists(tx, rec.GetString("key"), rec.Id) {
			return nil, conflict("Another active link already uses this key.")
		}
		rec.Set("archived_at", "")
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, rec.Id, op, actor, reportedAgent, map[string]any{"key": rec.GetString("key")})
		return map[string]any{"link": recordToShortLink(rec, canonicalBase, platformBase)}, nil

	case "link.delete":
		rec, err := tx.FindRecordById("short_links", strField(input, "link_id"))
		if err != nil {
			return nil, notFound("Short link not found.")
		}
		id := rec.Id
		key := rec.GetString("key")
		_, _ = tx.DB().NewQuery("DELETE FROM link_clicks WHERE link_id={:l}").Bind(dbx.Params{"l": id}).Execute()
		_, _ = tx.DB().NewQuery("DELETE FROM link_placements WHERE link_id={:l}").Bind(dbx.Params{"l": id}).Execute()
		if err := tx.Delete(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, id, op, actor, reportedAgent, map[string]any{"key": key})
		return map[string]any{"deleted": true, "id": id}, nil

	case "tag.create":
		name := strings.TrimSpace(strField(input, "name"))
		if name == "" || len(name) > 48 {
			return nil, badRequest("Tag name must be 1–48 characters.")
		}
		color := strings.ToLower(strings.TrimSpace(strField(input, "color")))
		if !AllowedTagColors[color] {
			color = "blue"
		}
		if _, err := tx.FindFirstRecordByData("link_tags", "name", name); err == nil {
			return nil, conflict("A tag with that name already exists.")
		}
		col, err := tx.FindCachedCollectionByNameOrId("link_tags")
		if err != nil {
			return nil, err
		}
		rec := core.NewRecord(col)
		rec.Set("name", name)
		rec.Set("color", color)
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		return map[string]any{"tag": LinkTag{ID: rec.Id, Name: name, Color: color, Created: rec.GetString("created")}}, nil

	case "tag.update":
		rec, err := tx.FindRecordById("link_tags", strField(input, "tag_id"))
		if err != nil {
			return nil, notFound("Tag not found.")
		}
		if name := strings.TrimSpace(strField(input, "name")); name != "" {
			if len(name) > 48 {
				return nil, badRequest("Tag name must be at most 48 characters.")
			}
			rec.Set("name", name)
		}
		if color := strings.ToLower(strings.TrimSpace(strField(input, "color"))); color != "" {
			if !AllowedTagColors[color] {
				return nil, badRequest("Unsupported tag color.")
			}
			rec.Set("color", color)
		}
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		return map[string]any{"tag": LinkTag{ID: rec.Id, Name: rec.GetString("name"), Color: rec.GetString("color")}}, nil

	case "tag.delete":
		rec, err := tx.FindRecordById("link_tags", strField(input, "tag_id"))
		if err != nil {
			return nil, notFound("Tag not found.")
		}
		if err := tx.Delete(rec); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": true}, nil

	case "campaign.create":
		name := strings.TrimSpace(strField(input, "name"))
		if name == "" || len(name) > 64 {
			return nil, badRequest("Campaign name must be 1–64 characters.")
		}
		if _, err := tx.FindFirstRecordByData("campaigns", "name", name); err == nil {
			return nil, conflict("A campaign with that name already exists.")
		}
		col, err := tx.FindCachedCollectionByNameOrId("campaigns")
		if err != nil {
			return nil, err
		}
		rec := core.NewRecord(col)
		rec.Set("name", name)
		rec.Set("description", strings.TrimSpace(strField(input, "description")))
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		return map[string]any{"campaign": Campaign{
			ID: rec.Id, Name: name, Description: rec.GetString("description"),
			Created: rec.GetString("created"), Updated: rec.GetString("updated"),
		}}, nil

	case "campaign.update":
		rec, err := tx.FindRecordById("campaigns", strField(input, "campaign_id"))
		if err != nil {
			return nil, notFound("Campaign not found.")
		}
		if name := strings.TrimSpace(strField(input, "name")); name != "" {
			if len(name) > 64 {
				return nil, badRequest("Campaign name must be at most 64 characters.")
			}
			if other, err := tx.FindFirstRecordByData("campaigns", "name", name); err == nil && other.Id != rec.Id {
				return nil, conflict("A campaign with that name already exists.")
			}
			rec.Set("name", name)
		}
		if desc, ok := input["description"].(string); ok {
			rec.Set("description", strings.TrimSpace(desc))
		}
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		return map[string]any{"campaign": Campaign{
			ID: rec.Id, Name: rec.GetString("name"), Description: rec.GetString("description"),
			Created: rec.GetString("created"), Updated: rec.GetString("updated"),
		}}, nil

	case "campaign.delete":
		rec, err := tx.FindRecordById("campaigns", strField(input, "campaign_id"))
		if err != nil {
			return nil, notFound("Campaign not found.")
		}
		_, _ = tx.DB().NewQuery("UPDATE short_links SET campaign_id = '' WHERE campaign_id = {:c}").Bind(dbx.Params{"c": rec.Id}).Execute()
		if err := tx.Delete(rec); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": true}, nil

	case "placement.create":
		ref := strField(input, "link_id")
		if ref == "" {
			ref = strField(input, "key")
		}
		linkRec, err := findLinkByRef(tx, ref)
		if err != nil {
			return nil, err
		}
		var existingCnt int
		_ = tx.DB().NewQuery("SELECT COUNT(*) FROM link_placements WHERE link_id = {:l}").Bind(dbx.Params{"l": linkRec.Id}).Row(&existingCnt)
		if existingCnt >= MaxPlacementsPerLink {
			return nil, badRequest("Too many placements on one link.")
		}
		ch, pURL, pNote, placedAt, err := validatePlacementFields(
			strField(input, "channel"),
			strField(input, "url"),
			strField(input, "note"),
			strField(input, "placed_at"),
		)
		if err != nil {
			return nil, err
		}
		col, err := tx.FindCachedCollectionByNameOrId("link_placements")
		if err != nil {
			return nil, err
		}
		rec := core.NewRecord(col)
		rec.Set("link_id", linkRec.Id)
		rec.Set("channel", ch)
		rec.Set("url", pURL)
		rec.Set("note", pNote)
		rec.Set("placed_at", placedAt)
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, linkRec.Id, op, actor, reportedAgent, map[string]any{"placement_id": rec.Id, "channel": ch, "url": pURL})
		return map[string]any{"placement": recordToPlacement(rec)}, nil

	case "placement.update":
		rec, err := tx.FindRecordById("link_placements", strField(input, "placement_id"))
		if err != nil {
			return nil, notFound("Placement not found.")
		}
		ch := rec.GetString("channel")
		pURL := rec.GetString("url")
		pNote := rec.GetString("note")
		placedAt := rec.GetString("placed_at")
		if v, ok := input["channel"].(string); ok {
			ch = v
		}
		if v, ok := input["url"].(string); ok {
			pURL = v
		}
		if v, ok := input["note"].(string); ok {
			pNote = v
		}
		if v, ok := input["placed_at"].(string); ok {
			placedAt = v
		}
		ch, pURL, pNote, placedAt, err = validatePlacementFields(ch, pURL, pNote, placedAt)
		if err != nil {
			return nil, err
		}
		rec.Set("channel", ch)
		rec.Set("url", pURL)
		rec.Set("note", pNote)
		rec.Set("placed_at", placedAt)
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, rec.GetString("link_id"), op, actor, reportedAgent, map[string]any{"placement_id": rec.Id, "channel": ch})
		return map[string]any{"placement": recordToPlacement(rec)}, nil

	case "placement.delete":
		rec, err := tx.FindRecordById("link_placements", strField(input, "placement_id"))
		if err != nil {
			return nil, notFound("Placement not found.")
		}
		linkID := rec.GetString("link_id")
		pid := rec.Id
		if err := tx.Delete(rec); err != nil {
			return nil, err
		}
		writeAudit(tx, linkID, op, actor, reportedAgent, map[string]any{"placement_id": pid})
		return map[string]any{"deleted": true, "id": pid}, nil

	case "utm.create":
		name := strings.TrimSpace(strField(input, "name"))
		if name == "" || len(name) > 64 {
			return nil, badRequest("Template name must be 1–64 characters.")
		}
		col, err := tx.FindCachedCollectionByNameOrId("utm_templates")
		if err != nil {
			return nil, err
		}
		rec := core.NewRecord(col)
		rec.Set("name", name)
		rec.Set("utm_source", strings.TrimSpace(strField(input, "utm_source")))
		rec.Set("utm_medium", strings.TrimSpace(strField(input, "utm_medium")))
		rec.Set("utm_campaign", strings.TrimSpace(strField(input, "utm_campaign")))
		rec.Set("utm_term", strings.TrimSpace(strField(input, "utm_term")))
		rec.Set("utm_content", strings.TrimSpace(strField(input, "utm_content")))
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		return map[string]any{"template": UTMTemplate{
			ID: rec.Id, Name: name, UTMSource: rec.GetString("utm_source"), UTMMedium: rec.GetString("utm_medium"),
			UTMCampaign: rec.GetString("utm_campaign"), UTMTerm: rec.GetString("utm_term"), UTMContent: rec.GetString("utm_content"),
		}}, nil

	case "utm.update":
		rec, err := tx.FindRecordById("utm_templates", strField(input, "template_id"))
		if err != nil {
			return nil, notFound("UTM template not found.")
		}
		for _, k := range []string{"name", "utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content"} {
			if v, ok := input[k].(string); ok {
				rec.Set(k, strings.TrimSpace(v))
			}
		}
		if err := tx.Save(rec); err != nil {
			return nil, err
		}
		return map[string]any{"template": UTMTemplate{
			ID: rec.Id, Name: rec.GetString("name"), UTMSource: rec.GetString("utm_source"), UTMMedium: rec.GetString("utm_medium"),
			UTMCampaign: rec.GetString("utm_campaign"), UTMTerm: rec.GetString("utm_term"), UTMContent: rec.GetString("utm_content"),
		}}, nil

	case "utm.delete":
		rec, err := tx.FindRecordById("utm_templates", strField(input, "template_id"))
		if err != nil {
			return nil, notFound("UTM template not found.")
		}
		if err := tx.Delete(rec); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": true}, nil

	default:
		return nil, badRequest("Unknown write operation: " + op)
	}
}

func keyExists(app core.App, key, excludeID string) bool {
	var count int
	_ = app.DB().NewQuery("SELECT COUNT(*) FROM short_links WHERE key={:k} AND archived_at='' AND id != {:ex}").
		Bind(dbx.Params{"k": key, "ex": excludeID}).Row(&count)
	return count > 0
}

func applyLinkFields(rec *core.Record, input map[string]any, isCreate bool) error {
	if u, ok := input["url"].(string); ok {
		u = strings.TrimSpace(u)
		if !validRequiredURL(u) {
			return badRequest("url must be a valid http(s) URL.")
		}
		rec.Set("url", u)
	}
	for _, pair := range []struct {
		key string
		max int
	}{
		{"title", 180},
		{"description", 280},
		{"image_asset_id", 64},
		{"utm_source", 255},
		{"utm_medium", 255},
		{"utm_campaign", 255},
		{"utm_term", 255},
		{"utm_content", 255},
		{"campaign_id", 64},
		{"note", 2000},
	} {
		if v, ok := input[pair.key].(string); ok {
			v = strings.TrimSpace(v)
			if len(v) > pair.max {
				return badRequest(fmt.Sprintf("%s exceeds maximum length (%d).", pair.key, pair.max))
			}
			rec.Set(pair.key, v)
		}
	}
	for _, urlKey := range []string{"image_url", "expired_url", "ios_url", "android_url"} {
		if v, ok := input[urlKey].(string); ok {
			v = strings.TrimSpace(v)
			if !validHTTPURL(v) {
				return badRequest(urlKey + " must be a valid http(s) URL.")
			}
			rec.Set(urlKey, v)
		}
	}
	for _, boolKey := range []string{"proxy", "do_index", "public_stats"} {
		if v, ok := input[boolKey].(bool); ok {
			rec.Set(boolKey, v)
		}
	}
	if exp, ok := input["expires_at"].(string); ok {
		exp = strings.TrimSpace(exp)
		if exp != "" {
			if _, err := time.Parse(time.RFC3339, exp); err != nil {
				return badRequest("expires_at must be an RFC3339 timestamp.")
			}
		}
		rec.Set("expires_at", exp)
	}
	if pw, ok := input["password"].(string); ok {
		pw = strings.TrimSpace(pw)
		if pw == "" {
			if !isCreate {
				rec.Set("password_hash", "")
				rec.Set("has_password", false)
			}
		} else {
			if len(pw) > 128 {
				return badRequest("password must be at most 128 characters.")
			}
			rec.Set("password_hash", hashLinkPassword(pw))
			rec.Set("has_password", true)
		}
	}
	if clearPw, _ := input["clear_password"].(bool); clearPw {
		rec.Set("password_hash", "")
		rec.Set("has_password", false)
	}
	if rawGeo, ok := input["geo"]; ok {
		geoMap := map[string]string{}
		if rawGeo != nil {
			b, _ := json.Marshal(rawGeo)
			if err := json.Unmarshal(b, &geoMap); err != nil {
				return badRequest("geo must be an object mapping 2-letter country codes to URLs.")
			}
			cleaned := map[string]string{}
			for code, target := range geoMap {
				code = strings.ToUpper(strings.TrimSpace(code))
				target = strings.TrimSpace(target)
				if code == "" || target == "" {
					continue
				}
				if !countryPattern.MatchString(code) || !validRequiredURL(target) {
					return badRequest("Invalid geo target entry: " + code)
				}
				cleaned[code] = target
			}
			geoMap = cleaned
		}
		raw, _ := json.Marshal(geoMap)
		rec.Set("geo_json", string(raw))
	}
	if rawTags, ok := input["tag_ids"]; ok {
		tags := []string{}
		if rawTags != nil {
			b, _ := json.Marshal(rawTags)
			if err := json.Unmarshal(b, &tags); err != nil {
				return badRequest("tag_ids must be an array of strings.")
			}
			if len(tags) > MaxTagsPerLink {
				return badRequest("Too many tags on one link.")
			}
		}
		raw, _ := json.Marshal(tags)
		rec.Set("tags_json", string(raw))
	}
	return nil
}

func validatePlacementFields(channel, rawURL, note, placedAt string) (string, string, string, string, error) {
	ch := strings.TrimSpace(channel)
	u := strings.TrimSpace(rawURL)
	n := strings.TrimSpace(note)
	pa := strings.TrimSpace(placedAt)
	if ch == "" && u == "" {
		return "", "", "", "", badRequest("Placement requires a channel or url.")
	}
	if len(ch) > 120 {
		return "", "", "", "", badRequest("placement channel exceeds maximum length (120).")
	}
	if len(u) > 2048 || !validHTTPURL(u) {
		return "", "", "", "", badRequest("placement url must be a valid http(s) URL.")
	}
	if len(n) > 500 {
		return "", "", "", "", badRequest("placement note exceeds maximum length (500).")
	}
	if pa != "" {
		if _, err := time.Parse(time.RFC3339, pa); err != nil {
			return "", "", "", "", badRequest("placement placed_at must be an RFC3339 timestamp.")
		}
	}
	return ch, u, n, pa, nil
}

func syncLinkPlacements(tx core.App, linkID string, raw any) error {
	type inPlacement struct {
		ID       string `json:"id"`
		Channel  string `json:"channel"`
		URL      string `json:"url"`
		Note     string `json:"note"`
		PlacedAt string `json:"placed_at"`
	}
	var items []inPlacement
	if raw != nil {
		b, err := json.Marshal(raw)
		if err != nil {
			return badRequest("placements must be an array.")
		}
		if err := json.Unmarshal(b, &items); err != nil {
			return badRequest("placements must be an array of {channel, url, note, placed_at}.")
		}
	}
	if len(items) > MaxPlacementsPerLink {
		return badRequest("Too many placements on one link.")
	}
	col, err := tx.FindCachedCollectionByNameOrId("link_placements")
	if err != nil {
		return err
	}
	existing, err := tx.FindRecordsByFilter("link_placements", "link_id = {:l}", "created", MaxPlacementsPerLink*2, 0, dbx.Params{"l": linkID})
	if err != nil {
		return err
	}
	existingByID := make(map[string]*core.Record, len(existing))
	for _, r := range existing {
		existingByID[r.Id] = r
	}
	keepIDs := make(map[string]bool, len(items))
	for _, item := range items {
		ch := strings.TrimSpace(item.Channel)
		u := strings.TrimSpace(item.URL)
		n := strings.TrimSpace(item.Note)
		pa := strings.TrimSpace(item.PlacedAt)
		if ch == "" && u == "" && n == "" {
			continue
		}
		ch, u, n, pa, err := validatePlacementFields(ch, u, n, pa)
		if err != nil {
			return err
		}
		var rec *core.Record
		if item.ID != "" {
			if found, ok := existingByID[item.ID]; ok {
				rec = found
				keepIDs[rec.Id] = true
			}
		}
		if rec == nil {
			rec = core.NewRecord(col)
			rec.Set("link_id", linkID)
		}
		rec.Set("channel", ch)
		rec.Set("url", u)
		rec.Set("note", n)
		rec.Set("placed_at", pa)
		if err := tx.Save(rec); err != nil {
			return err
		}
		keepIDs[rec.Id] = true
	}
	for id, rec := range existingByID {
		if !keepIDs[id] {
			if err := tx.Delete(rec); err != nil {
				return err
			}
		}
	}
	return nil
}

func exportCSV(app core.App, r *http.Request, target string) (string, []byte, error) {
	canonicalBase, _, _, _ := CanonicalBaseURL(r)
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if target == "clicks" {
		linkID := strings.TrimSpace(r.URL.Query().Get("link_id"))
		campaignID := strings.TrimSpace(r.URL.Query().Get("campaign_id"))
		tagID := strings.TrimSpace(r.URL.Query().Get("tag_id"))
		tagPat := ""
		if tagID != "" {
			tagPat = `"` + tagID + `"`
		}
		_ = w.Write([]string{"created", "key", "country", "device", "os", "browser", "referer", "utm_source", "utm_medium", "utm_campaign", "qr", "bot"})
		var rows []struct {
			Created     string `db:"created"`
			Key         string `db:"key"`
			Country     string `db:"country"`
			Device      string `db:"device"`
			OS          string `db:"os"`
			Browser     string `db:"browser"`
			Referer     string `db:"referer"`
			UTMSource   string `db:"utm_source"`
			UTMMedium   string `db:"utm_medium"`
			UTMCampaign string `db:"utm_campaign"`
			QR          bool   `db:"qr"`
			Bot         bool   `db:"bot"`
		}
		_ = app.DB().NewQuery(`SELECT c.created, c.key, c.country, c.device, c.os, c.browser, c.referer, c.utm_source, c.utm_medium, c.utm_campaign, c.qr, c.bot
			FROM link_clicks c
			LEFT JOIN short_links l ON l.id = c.link_id
			WHERE ({:l} = '' OR c.link_id = {:l})
				AND ({:camp} = '' OR COALESCE(l.campaign_id, '') = {:camp})
				AND ({:tag} = '' OR instr(COALESCE(l.tags_json, ''), {:tag}) > 0)
			ORDER BY c.created DESC LIMIT 10000`).
			Bind(dbx.Params{"l": linkID, "camp": campaignID, "tag": tagPat}).All(&rows)
		for _, row := range rows {
			_ = w.Write([]string{row.Created, row.Key, row.Country, row.Device, row.OS, row.Browser, row.Referer, row.UTMSource, row.UTMMedium, row.UTMCampaign, fmt.Sprint(row.QR), fmt.Sprint(row.Bot)})
		}
		w.Flush()
		return "pocketcontext-links-clicks.csv", buf.Bytes(), nil
	}

	campaignNames := map[string]string{}
	if campRecs, err := app.FindRecordsByFilter("campaigns", "", "name", 500, 0); err == nil {
		for _, cr := range campRecs {
			campaignNames[cr.Id] = cr.GetString("name")
		}
	}

	_ = w.Write([]string{"key", "short_url", "url", "title", "campaign", "placements", "note", "clicks_count", "last_clicked_at", "utm_source", "utm_medium", "utm_campaign", "expires_at", "created"})
	recs, err := app.FindRecordsByFilter("short_links", "archived_at = ''", "-created", 5000, 0)
	if err != nil {
		return "", nil, err
	}
	links := make([]ShortLink, 0, len(recs))
	for _, rec := range recs {
		links = append(links, recordToShortLink(rec, canonicalBase, ""))
	}
	attachPlacements(app, links)
	for _, l := range links {
		pParts := make([]string, 0, len(l.Placements))
		for _, p := range l.Placements {
			switch {
			case p.Channel != "" && p.URL != "":
				pParts = append(pParts, p.Channel+" ("+p.URL+")")
			case p.Channel != "":
				pParts = append(pParts, p.Channel)
			case p.URL != "":
				pParts = append(pParts, p.URL)
			}
		}
		_ = w.Write([]string{
			l.Key, l.ShortURL, l.URL, l.Title,
			campaignNames[l.CampaignID],
			strings.Join(pParts, "; "),
			l.Note,
			fmt.Sprint(l.ClicksCount), l.LastClickedAt,
			l.UTMSource, l.UTMMedium, l.UTMCampaign,
			l.ExpiresAt, l.Created,
		})
	}
	w.Flush()
	return "pocketcontext-links.csv", buf.Bytes(), nil
}

func strField(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

func intField(m map[string]any, key string, fallback int) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return fallback
	}
}
