# PocketContext Links

Single-owner short links, campaigns, link placements, custom domain routing, QR codes, and privacy-first click analytics workspace.

## Tools

- `links_read`: `workspace.info`, `custom_domain.get`, `link.list`, `link.get`, `analytics.get` (supports `link_id`, `campaign_id`, `tag_id`), `clicks.list`, `campaign.list`, `placement.list`, `tag.list`, `utm.list`, `events.list`, `settings.get`
- `links_write`: `link.create`, `link.update`, `link.duplicate`, `link.toggle_disabled`, `link.archive`, `link.restore`, `link.delete`, `campaign.create`, `campaign.update`, `campaign.delete`, `placement.create`, `placement.update`, `placement.delete`, `tag.create`, `tag.update`, `tag.delete`, `utm.create`, `utm.update`, `utm.delete`, `settings.domain.set`
- `links_query`: read-only SQL SELECT over `short_links`, `link_clicks`, `campaigns`, `link_placements`, `link_tags`, `utm_templates`, `link_assets`, `link_audit_events`
- `links_search`: full-text search over `links`, `tags`, `campaigns`, or `placements`
- `links_schema`: inspect readable tables and search indexes
