// Copyright 2026 jbellsolutions. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newDatasetsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "datasets",
		Short: "Web Scraper API — list marketplace datasets and run scrape jobs",
		Long: `Bright Data Web Scraper / Dataset marketplace APIs.

List 250+ prebuilt scrapers on your account, trigger async collections,
run synchronous scrapes, and poll snapshot status.

Docs: https://docs.brightdata.com/api-reference/marketplace-dataset-api/get-dataset-list.md`,
	}

	cmd.AddCommand(newDatasetsListCmd(flags))
	cmd.AddCommand(newDatasetsTriggerCmd(flags))
	cmd.AddCommand(newDatasetsScrapeCmd(flags))
	cmd.AddCommand(newDatasetsMetadataCmd(flags))

	return cmd
}

func newDatasetsListCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:         "list",
		Short:       "List all Web Scraper datasets on your account",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:path": "/datasets/list"},
		Example:     "  brightdata-pp-cli datasets list --agent",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/datasets/list", nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
}

func newDatasetsMetadataCmd(flags *rootFlags) *cobra.Command {
	var datasetID string
	cmd := &cobra.Command{
		Use:   "metadata",
		Short: "Get metadata for a marketplace dataset",
		Example: `  brightdata-pp-cli datasets metadata --dataset-id gd_l1vikfnt1wgvvqz95w`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if datasetID == "" {
				return usageErr(fmt.Errorf("--dataset-id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/datasets/metadata", map[string]string{"dataset_id": datasetID})
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&datasetID, "dataset-id", "", "Marketplace dataset ID (gd_...)")
	return cmd
}

func newDatasetsTriggerCmd(flags *rootFlags) *cobra.Command {
	var datasetID, endpoint, format string
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "Trigger async dataset scrape (returns snapshot_id)",
		Long: `POST /datasets/v3/trigger — queue URLs for async collection.

Input JSON is an array of objects, usually {"url":"..."} per row.`,
		Example: `  brightdata-pp-cli datasets trigger --dataset-id gd_xxx --input '[{"url":"https://example.com"}]'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if datasetID == "" {
				return usageErr(fmt.Errorf("--dataset-id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			payload, err := loadJSONBody(bodyFile, args)
			if err != nil {
				return usageErr(err)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{"dataset_id": datasetID}
			if endpoint != "" {
				params["endpoint"] = endpoint
			}
			if format != "" {
				params["format"] = format
			}
			data, _, err := c.PostWithQuery("/datasets/v3/trigger", params, payload)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&datasetID, "dataset-id", "", "Dataset ID (required)")
	cmd.Flags().StringVar(&endpoint, "webhook", "", "Webhook URL (endpoint query param)")
	cmd.Flags().StringVar(&format, "format", "", "Output format: json, ndjson, csv")
	cmd.Flags().StringVar(&bodyFile, "input-file", "", "JSON file with input array (alternative to positional JSON)")
	return cmd
}

func newDatasetsScrapeCmd(flags *rootFlags) *cobra.Command {
	var datasetID, format, fields string
	var includeErrors bool
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "scrape",
		Short: "Synchronous dataset scrape (results in response or snapshot_id on timeout)",
		Long: `POST /datasets/v3/scrape — real-time scrape with 1-minute timeout.

On HTTP 202, response contains snapshot_id for async follow-up via snapshot commands.`,
		Example: `  brightdata-pp-cli datasets scrape --dataset-id gd_xxx --input '[{"url":"https://example.com"}]'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if datasetID == "" {
				return usageErr(fmt.Errorf("--dataset-id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			payload, err := loadJSONBody(bodyFile, args)
			if err != nil {
				return usageErr(err)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{"dataset_id": datasetID}
			if format != "" {
				params["format"] = format
			}
			if fields != "" {
				params["custom_output_fields"] = fields
			}
			if includeErrors {
				params["include_errors"] = "true"
			}
			data, _, err := c.PostWithQuery("/datasets/v3/scrape", params, payload)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&datasetID, "dataset-id", "", "Dataset ID (required)")
	cmd.Flags().StringVar(&format, "format", "json", "Response format: json, ndjson, csv")
	cmd.Flags().StringVar(&fields, "fields", "", "Pipe-separated output columns")
	cmd.Flags().BoolVar(&includeErrors, "include-errors", false, "Include per-row error report")
	cmd.Flags().StringVar(&bodyFile, "input-file", "", "JSON input file")
	return cmd
}

func newSnapshotCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "snapshot",
		Short: "Monitor and download dataset scrape snapshots",
	}

	cmd.AddCommand(newSnapshotProgressCmd(flags))
	cmd.AddCommand(newSnapshotDownloadCmd(flags))
	cmd.AddCommand(newSnapshotListCmd(flags))

	return cmd
}

func newSnapshotProgressCmd(flags *rootFlags) *cobra.Command {
	var snapshotID string
	cmd := &cobra.Command{
		Use:   "progress",
		Short: "Check async scrape job progress",
		Example: `  brightdata-pp-cli snapshot progress --id s_xxxx`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if snapshotID == "" {
				return usageErr(fmt.Errorf("--id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/datasets/v3/progress/"+snapshotID, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&snapshotID, "id", "", "Snapshot ID (s_...)")
	return cmd
}

func newSnapshotDownloadCmd(flags *rootFlags) *cobra.Command {
	var snapshotID, format string
	cmd := &cobra.Command{
		Use:   "download",
		Short: "Download completed snapshot data",
		Example: `  brightdata-pp-cli snapshot download --id s_xxxx --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if snapshotID == "" {
				return usageErr(fmt.Errorf("--id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{}
			if format != "" {
				params["format"] = format
			}
			data, err := c.Get("/datasets/v3/snapshot/"+snapshotID, params)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&snapshotID, "id", "", "Snapshot ID")
	cmd.Flags().StringVar(&format, "format", "json", "json, ndjson, or csv")
	return cmd
}

func newSnapshotListCmd(flags *rootFlags) *cobra.Command {
	var datasetID, status string
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List snapshots for a dataset",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{}
			if datasetID != "" {
				params["dataset_id"] = datasetID
			}
			if status != "" {
				params["status"] = status
			}
			if limit > 0 {
				params["limit"] = fmt.Sprintf("%d", limit)
			}
			data, err := c.Get("/datasets/v3/snapshots", params)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&datasetID, "dataset-id", "", "Filter by dataset ID")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status")
	cmd.Flags().IntVar(&limit, "limit", 0, "Max results")
	return cmd
}

func newUnlockerCmd(flags *rootFlags) *cobra.Command {
	var zone, targetURL, format, country, dataFormat string
	var async bool
	cmd := &cobra.Command{
		Use:   "unlock",
		Short: "Web Unlocker — bypass anti-bot and fetch a URL",
		Long: `POST /request — unlock and scrape a single URL via your Web Unlocker zone.

Set BRIGHT_DATA_UNLOCKER_ZONE or pass --zone. API key via BRIGHT_DATA_API_TOKEN.`,
		Example: `  brightdata-pp-cli unlock --zone web_unlocker1 --url https://example.com --format raw`,
		RunE: func(cmd *cobra.Command, args []string) error {
			zone = firstNonEmpty(zone, os.Getenv("BRIGHT_DATA_UNLOCKER_ZONE"))
			if zone == "" || targetURL == "" {
				return usageErr(fmt.Errorf("--zone and --url are required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			body := map[string]any{
				"zone":   zone,
				"url":    targetURL,
				"format": defaultStr(format, "raw"),
			}
			if country != "" {
				body["country"] = country
			}
			if dataFormat != "" {
				body["data_format"] = dataFormat
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{}
			if async {
				params["async"] = "true"
			}
			data, _, err := c.PostWithQuery("/request", params, body)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&zone, "zone", "", "Web Unlocker zone name")
	cmd.Flags().StringVar(&targetURL, "url", "", "Target URL to unlock")
	cmd.Flags().StringVar(&format, "format", "raw", "raw or json")
	cmd.Flags().StringVar(&country, "country", "", "Two-letter country code")
	cmd.Flags().StringVar(&dataFormat, "data-format", "", "markdown or screenshot")
	cmd.Flags().BoolVar(&async, "async", false, "Async request")
	return cmd
}

func newSerpCmd(flags *rootFlags) *cobra.Command {
	var zone, query, searchEngine, country string
	var async bool
	cmd := &cobra.Command{
		Use:   "serp",
		Short: "SERP API — search engine results scraping",
		Long: `POST /request with a SERP zone — Google/Bing/etc. search results.

Docs: https://docs.brightdata.com/api-reference/rest-api/serp/serp-api.md`,
		Example: `  brightdata-pp-cli serp --zone serp_api1 --query "bright data pricing"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			zone = firstNonEmpty(zone, os.Getenv("BRIGHT_DATA_SERP_ZONE"))
			if zone == "" || query == "" {
				return usageErr(fmt.Errorf("--zone and --query are required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			body := map[string]any{
				"zone":  zone,
				"url":   buildSearchURL(searchEngine, query, country),
				"format": "raw",
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{}
			if async {
				params["async"] = "true"
			}
			data, _, err := c.PostWithQuery("/request", params, body)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&zone, "zone", "", "SERP API zone name")
	cmd.Flags().StringVar(&query, "query", "", "Search query")
	cmd.Flags().StringVar(&searchEngine, "engine", "google", "google or bing")
	cmd.Flags().StringVar(&country, "country", "us", "Country code for results")
	cmd.Flags().BoolVar(&async, "async", false, "Async request")
	return cmd
}

func newCollectorCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collector",
		Short: "Scraper Studio — run custom collectors (DCA API)",
		Long: `Bright Data Scraper Studio Collection API (/dca/*).

Trigger batch collections and poll results by snapshot/collection ID.`,
	}
	cmd.AddCommand(newCollectorTriggerCmd(flags))
	cmd.AddCommand(newCollectorDatasetCmd(flags))
	return cmd
}

func newCollectorTriggerCmd(flags *rootFlags) *cobra.Command {
	var collectorID string
	var queueNext bool
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "Trigger a Scraper Studio collector run",
		Example: `  brightdata-pp-cli collector trigger --collector c_xxx --input '[{"url":"https://example.com"}]'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if collectorID == "" {
				return usageErr(fmt.Errorf("--collector is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			payload, err := loadJSONBody(bodyFile, args)
			if err != nil {
				return usageErr(err)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			params := map[string]string{"collector": collectorID}
			if queueNext {
				params["queue_next"] = "1"
			}
			data, _, err := c.PostWithQuery("/dca/trigger", params, payload)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&collectorID, "collector", "", "Collector ID (c_...)")
	cmd.Flags().BoolVar(&queueNext, "queue", true, "Queue next job (queue_next=1)")
	cmd.Flags().StringVar(&bodyFile, "input-file", "", "JSON input array file")
	return cmd
}

func newCollectorDatasetCmd(flags *rootFlags) *cobra.Command {
	var collectionID string
	cmd := &cobra.Command{
		Use:   "dataset",
		Short: "Fetch Scraper Studio collection results (poll until ready)",
		Example: `  brightdata-pp-cli collector dataset --id snapshot_id_here`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if collectionID == "" {
				return usageErr(fmt.Errorf("--id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/dca/dataset", map[string]string{"id": collectionID})
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	cmd.Flags().StringVar(&collectionID, "id", "", "Collection/snapshot ID from trigger response")
	return cmd
}

func newCatalogCmd(flags *rootFlags) *cobra.Command {
	var category, query string
	cmd := &cobra.Command{
		Use:   "catalog",
		Short: "Browse bundled API & scraper catalog (offline)",
		Long: `Search the static Bright Data API/scraper catalog shipped with this CLI.

For live dataset IDs on your account, use 'datasets list'.`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := loadBundledCatalog()
			if err != nil {
				return err
			}
			if category != "" {
				filtered := entries[:0]
				for _, e := range entries {
					if strings.EqualFold(e.Category, category) {
						filtered = append(filtered, e)
					}
				}
				entries = filtered
			}
			if query != "" {
				q := strings.ToLower(query)
				filtered := entries[:0]
				for _, e := range entries {
					if strings.Contains(strings.ToLower(e.Name), q) ||
						strings.Contains(strings.ToLower(e.Category), q) ||
						strings.Contains(strings.ToLower(e.DocsURL), q) {
						filtered = append(filtered, e)
					}
				}
				entries = filtered
			}
			if flags.asJSON {
				return flags.printJSON(cmd, map[string]any{
					"count":   len(entries),
					"entries": entries,
				})
			}
			for _, e := range entries {
				fmt.Fprintf(cmd.OutOrStdout(), "%-28s %-40s %s\n", e.Category, e.Name, e.DocsURL)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "\n%d catalog entries\n", len(entries))
			return nil
		},
	}
	cmd.Flags().StringVar(&category, "category", "", "Filter: scraper-api, serp, unlocker, account, proxy, marketplace, scraper-studio, browser, mcp")
	cmd.Flags().StringVar(&query, "query", "", "Substring search on name or URL")
	return cmd
}

func newScrapeWorkflowCmd(flags *rootFlags) *cobra.Command {
	var datasetID, inputJSON string
	var pollInterval time.Duration
	var maxWait time.Duration
	cmd := &cobra.Command{
		Use:   "scrape-and-wait",
		Short: "Trigger async scrape and poll until complete, then download",
		Example: `  brightdata-pp-cli workflow scrape-and-wait --dataset-id gd_xxx --input '[{"url":"https://example.com"}]'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if datasetID == "" {
				return usageErr(fmt.Errorf("--dataset-id is required"))
			}
			if dryRunOK(flags) {
				return nil
			}
			var payload any
			if err := json.Unmarshal([]byte(inputJSON), &payload); err != nil {
				return usageErr(fmt.Errorf("invalid --input JSON: %w", err))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			triggerData, _, err := c.PostWithQuery("/datasets/v3/trigger", map[string]string{
				"dataset_id": datasetID,
				"format":     "json",
			}, payload)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			var triggerResp struct {
				SnapshotID string `json:"snapshot_id"`
			}
			_ = json.Unmarshal(triggerData, &triggerResp)
			if triggerResp.SnapshotID == "" {
				return printOutputWithFlags(cmd.OutOrStdout(), triggerData, flags)
			}
			deadline := time.Now().Add(maxWait)
			for time.Now().Before(deadline) {
				prog, err := c.Get("/datasets/v3/progress/"+triggerResp.SnapshotID, nil)
				if err != nil {
					return classifyAPIError(err, flags)
				}
				var status struct {
					Status string `json:"status"`
				}
				_ = json.Unmarshal(prog, &status)
				if status.Status == "ready" || status.Status == "done" {
					data, err := c.Get("/datasets/v3/snapshot/"+triggerResp.SnapshotID, map[string]string{"format": "json"})
					if err != nil {
						return classifyAPIError(err, flags)
					}
					if flags.asJSON {
						return flags.printJSON(cmd, map[string]any{
							"snapshot_id": triggerResp.SnapshotID,
							"status":      status.Status,
							"data":        json.RawMessage(data),
						})
					}
					return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
				}
				time.Sleep(pollInterval)
			}
			return fmt.Errorf("timeout waiting for snapshot %s", triggerResp.SnapshotID)
		},
	}
	cmd.Flags().StringVar(&datasetID, "dataset-id", "", "Dataset ID")
	cmd.Flags().StringVar(&inputJSON, "input", "", `JSON array input, e.g. [{"url":"..."}]`)
	cmd.Flags().DurationVar(&pollInterval, "poll-interval", 5*time.Second, "Poll interval")
	cmd.Flags().DurationVar(&maxWait, "max-wait", 10*time.Minute, "Max wait time")
	return cmd
}

// --- helpers ---

type catalogEntry struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	DocsURL  string `json:"docs_url"`
	Kind     string `json:"kind,omitempty"`
}

func loadBundledCatalog() ([]catalogEntry, error) {
	paths := []string{
		"catalog/brightdata-library.json",
		"../catalog/brightdata-library.json",
	}
	home, _ := os.UserHomeDir()
	paths = append(paths, home+"/.local/share/brightdata-pp-cli/catalog/brightdata-library.json")

	var lastErr error
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			lastErr = err
			continue
		}
		var wrapper struct {
			Entries []catalogEntry `json:"entries"`
		}
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Entries, nil
	}
	return nil, fmt.Errorf("catalog not found (run from repo with catalog/ or install catalog): %w", lastErr)
}

func loadJSONBody(file string, args []string) (any, error) {
	var raw []byte
	var err error
	if file != "" {
		raw, err = os.ReadFile(file)
	} else if len(args) > 0 {
		raw = []byte(strings.Join(args, " "))
	} else {
		raw, err = os.ReadFile("/dev/stdin")
		if err != nil {
			return nil, fmt.Errorf("provide --input-file, positional JSON, or pipe stdin")
		}
	}
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("invalid JSON body: %w", err)
	}
	return payload, nil
}

func defaultStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func buildSearchURL(engine, query, country string) string {
	q := strings.ReplaceAll(query, " ", "+")
	switch strings.ToLower(engine) {
	case "bing":
		return fmt.Sprintf("https://www.bing.com/search?q=%s&cc=%s", q, country)
	default:
		return fmt.Sprintf("https://www.google.com/search?q=%s&gl=%s", q, country)
	}
}
