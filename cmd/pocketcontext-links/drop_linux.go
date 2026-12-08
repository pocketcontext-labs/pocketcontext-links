//go:build linux && links_drop

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/pocketcontext-labs/pocketcontext-links/internal/buildinfo"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/client"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/dropsupervisor"
)

func runDrop(args []string) (bool, int) {
	if len(args) == 1 && args[0] == "--drop-manifest" {
		manifest := map[string]any{
			"schema":              "drop.manifest/v1",
			"app":                 "links",
			"display_name":        "PocketContext Links",
			"summary":             "Short links, custom domains, QR codes, UTMs, targeting and click analytics.",
			"version":             buildinfo.Version,
			"env_contract":        "drop/v2",
			"readiness_path":      "/up",
			"identity_login_path": "/api/drop/sign-in",
			"http_port":           8080,
			"hook_port":           8081,
			"health":              "tcp",
			"hooks":               []string{"suspend", "resume", "terminate"},
			"requires":            []string{"persistent_volume", "verified_owner_email", "sign_in_email"},
			"optional":            []string{"s3_replica", "platform_backup_v1", "identity_login_v1", "custom_domain_v1"},
			"minimum": map[string]any{
				"memory_mib":   256,
				"cpu_quarters": 1,
				"disk_mib":     1024,
			},
		}
		b, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return true, 1
		}
		fmt.Println(string(b))
		return true, 0
	}

	if len(args) == 0 || args[0] == "drop-serve" {
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer cancel()
		if err := dropsupervisor.Run(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "pocketcontext-links drop-serve: %v\n", err)
			return true, 1
		}
		return true, 0
	}

	if args[0] == "drop-backend" {
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: pocketcontext-links drop-backend local|new|recovered")
			return true, 2
		}
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer cancel()
		if err := client.ServeDropBackend(ctx, args[1]); err != nil {
			fmt.Fprintf(os.Stderr, "pocketcontext-links drop-backend: %v\n", err)
			return true, 1
		}
		return true, 0
	}

	return false, 0
}
