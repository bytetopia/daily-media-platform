package backfill

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bytetopia/daily-media-platform/internal/store"
)

type Summary struct {
	CollectionsImported     int
	RawItemsImported        int
	ReportsImported         int
	RecommendationsImported int
	ReportsByPlatform       map[string]int
	Warnings                []string
}

func (sum Summary) Print(w io.Writer) {
	_, _ = fmt.Fprintf(w, "Backfill complete:\n")
	_, _ = fmt.Fprintf(w, "  Collections imported:     %d\n", sum.CollectionsImported)
	_, _ = fmt.Fprintf(w, "  Raw items processed:      %d\n", sum.RawItemsImported)
	_, _ = fmt.Fprintf(w, "  Reports imported:         %d\n", sum.ReportsImported)
	_, _ = fmt.Fprintf(w, "  Recommendations imported: %d\n", sum.RecommendationsImported)
	for _, meta := range store.KnownPlatforms() {
		_, _ = fmt.Fprintf(w, "    - %-10s (%s): %d reports\n",
			meta.Platform, meta.DisplayName, sum.ReportsByPlatform[meta.Platform])
	}
	if len(sum.Warnings) > 0 {
		_, _ = fmt.Fprintf(w, "  Warnings: %d\n", len(sum.Warnings))
		for _, warning := range sum.Warnings {
			_, _ = fmt.Fprintf(w, "    ! %s\n", warning)
		}
	}
}

type currentPointer struct {
	ManifestPath string `json:"manifest_path"`
	SnapshotPath string `json:"snapshot_path"`
	BatchID      string `json:"batch_id"`
}

type manifestFile struct {
	BatchID      string `json:"batch_id"`
	Day          string `json:"day"`
	SnapshotPath string `json:"snapshot_path"`
}

func Run(ctx context.Context, st *store.Store, hermesDataDir string) (*Summary, error) {
	if st == nil {
		return nil, fmt.Errorf("store is required")
	}
	rootDir, err := resolveDailyRecommendationsRoot(hermesDataDir)
	if err != nil {
		return nil, err
	}

	summary := &Summary{
		ReportsByPlatform: make(map[string]int),
	}

	collectionsDir := filepath.Join(rootDir, "collections")
	if isDir(collectionsDir) {
		if err := importCollections(ctx, st, collectionsDir, summary); err != nil {
			return summary, err
		}
	}

	reportsDir := filepath.Join(rootDir, "reports")
	if isDir(reportsDir) {
		if err := importReports(ctx, st, reportsDir, summary); err != nil {
			return summary, err
		}
	}

	return summary, nil
}

func resolveDailyRecommendationsRoot(hermesDataDir string) (string, error) {
	cleaned := strings.TrimSpace(hermesDataDir)
	if cleaned == "" {
		return "", fmt.Errorf("hermes data dir is required")
	}
	if strings.HasPrefix(cleaned, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			cleaned = filepath.Join(home, strings.TrimPrefix(cleaned, "~/"))
		}
	}
	nested := filepath.Join(cleaned, "daily-recommendations")
	if isDir(nested) {
		return nested, nil
	}
	if isDir(filepath.Join(cleaned, "collections")) || isDir(filepath.Join(cleaned, "reports")) {
		return cleaned, nil
	}
	return "", fmt.Errorf("daily-recommendations directory not found under %q", hermesDataDir)
}

func importCollections(ctx context.Context, st *store.Store, collectionsDir string, summary *Summary) error {
	entries, err := os.ReadDir(collectionsDir)
	if err != nil {
		return fmt.Errorf("read collections dir %q: %w", collectionsDir, err)
	}

	dateNames := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		dateNames = append(dateNames, entry.Name())
	}
	sort.Strings(dateNames)

	for _, dateName := range dateNames {
		if err := ctx.Err(); err != nil {
			return err
		}
		dateDir := filepath.Join(collectionsDir, dateName)
		snapshotPath, err := findCollectionSnapshot(dateDir)
		if err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("collection %s: %v", dateName, err))
			continue
		}
		if snapshotPath == "" {
			continue
		}

		var payload store.CollectionIngestPayload
		if err := readJSONFile(snapshotPath, &payload); err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("collection %s (%s): %v", dateName, snapshotPath, err))
			continue
		}
		if strings.TrimSpace(payload.Day) == "" {
			payload.Day = dateName
		}
		if strings.TrimSpace(payload.BatchID) == "" {
			payload.BatchID = filepath.Base(filepath.Dir(snapshotPath))
		}

		batch, err := st.UpsertCollection(ctx, &payload)
		if err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("upsert collection %s: %v", dateName, err))
			continue
		}
		summary.CollectionsImported++
		summary.RawItemsImported += batch.EntryCount
	}
	return nil
}

func findCollectionSnapshot(dateDir string) (string, error) {
	currentPath := filepath.Join(dateDir, "current.json")
	if isFile(currentPath) {
		var ptr currentPointer
		if err := readJSONFile(currentPath, &ptr); err == nil {
			if ptr.SnapshotPath != "" && isFile(ptr.SnapshotPath) {
				return ptr.SnapshotPath, nil
			}
			if ptr.ManifestPath != "" {
				if isFile(ptr.ManifestPath) {
					var mf manifestFile
					if err := readJSONFile(ptr.ManifestPath, &mf); err == nil {
						if mf.SnapshotPath != "" && isFile(mf.SnapshotPath) {
							return mf.SnapshotPath, nil
						}
					}
					sibling := filepath.Join(filepath.Dir(ptr.ManifestPath), "snapshot.json")
					if isFile(sibling) {
						return sibling, nil
					}
				}
				batchDir := filepath.Base(filepath.Dir(ptr.ManifestPath))
				if batchDir != "" && batchDir != "." && batchDir != "/" {
					localSnap := filepath.Join(dateDir, batchDir, "snapshot.json")
					if isFile(localSnap) {
						return localSnap, nil
					}
				}
			}
			if ptr.BatchID != "" {
				localSnap := filepath.Join(dateDir, ptr.BatchID, "snapshot.json")
				if isFile(localSnap) {
					return localSnap, nil
				}
			}
		}
	}

	type candidate struct {
		path    string
		modTime int64
	}
	subEntries, err := os.ReadDir(dateDir)
	if err != nil {
		return "", err
	}
	candidates := make([]candidate, 0)
	for _, sub := range subEntries {
		if !sub.IsDir() || strings.HasPrefix(sub.Name(), ".") {
			continue
		}
		snapPath := filepath.Join(dateDir, sub.Name(), "snapshot.json")
		info, statErr := os.Stat(snapPath)
		if statErr != nil || info.IsDir() {
			continue
		}
		candidates = append(candidates, candidate{
			path:    snapPath,
			modTime: info.ModTime().UnixNano(),
		})
	}
	if len(candidates) == 0 {
		return "", nil
	}
	sort.Slice(candidates, func(left, right int) bool {
		if candidates[left].modTime == candidates[right].modTime {
			return candidates[left].path < candidates[right].path
		}
		return candidates[left].modTime < candidates[right].modTime
	})
	return candidates[len(candidates)-1].path, nil
}

func importReports(ctx context.Context, st *store.Store, reportsDir string, summary *Summary) error {
	platforms := []string{store.PlatformInnovation, store.PlatformWechat, store.PlatformRedbook}
	for _, platform := range platforms {
		platformDir := filepath.Join(reportsDir, platform)
		if !isDir(platformDir) {
			continue
		}
		dateEntries, err := os.ReadDir(platformDir)
		if err != nil {
			return fmt.Errorf("read platform reports dir %q: %w", platformDir, err)
		}
		dateNames := make([]string, 0, len(dateEntries))
		for _, entry := range dateEntries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			dateNames = append(dateNames, entry.Name())
		}
		sort.Strings(dateNames)

		for _, dateName := range dateNames {
			if err := ctx.Err(); err != nil {
				return err
			}
			dateDir := filepath.Join(platformDir, dateName)
			runDirs, err := findReportRunDirs(dateDir)
			if err != nil {
				summary.Warnings = append(summary.Warnings, fmt.Sprintf("report %s/%s: %v", platform, dateName, err))
				continue
			}
			for _, runDir := range runDirs {
				reportPath := filepath.Join(runDir, "report.json")
				var envelope store.ReportEnvelope
				if err := readJSONFile(reportPath, &envelope); err != nil {
					summary.Warnings = append(summary.Warnings, fmt.Sprintf("report %s: %v", reportPath, err))
					continue
				}
				if strings.TrimSpace(envelope.Platform) == "" && strings.TrimSpace(envelope.Lane) == "" {
					envelope.Platform = platform
				}
				if strings.TrimSpace(envelope.ReportDate) == "" {
					envelope.ReportDate = dateName
				}
				if strings.TrimSpace(envelope.RunID) == "" {
					envelope.RunID = filepath.Base(runDir)
				}

				payload := store.ReportIngestPayload{
					ReportEnvelope: envelope,
				}

				if reviewPayload := loadOptionalReview(envelope.ReviewPath, runDir); reviewPayload != nil {
					payload.Review = reviewPayload
				}
				if snapshotPayload := loadOptionalSnapshot(envelope.SnapshotPath, runDir); snapshotPayload != nil {
					payload.Snapshot = snapshotPayload
				}

				report, err := st.UpsertReport(ctx, &payload)
				if err != nil {
					summary.Warnings = append(summary.Warnings, fmt.Sprintf("upsert report %s: %v", reportPath, err))
					continue
				}
				summary.ReportsImported++
				summary.RecommendationsImported += report.ItemCount
				summary.ReportsByPlatform[report.Platform]++
			}
		}
	}
	return nil
}

func findReportRunDirs(dateDir string) ([]string, error) {
	entries, err := os.ReadDir(dateDir)
	if err != nil {
		return nil, err
	}
	type runCandidate struct {
		dir     string
		modTime int64
	}
	candidates := make([]runCandidate, 0)
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		runDir := filepath.Join(dateDir, entry.Name())
		reportPath := filepath.Join(runDir, "report.json")
		info, statErr := os.Stat(reportPath)
		if statErr != nil || info.IsDir() {
			continue
		}
		candidates = append(candidates, runCandidate{
			dir:     runDir,
			modTime: info.ModTime().UnixNano(),
		})
	}
	sort.Slice(candidates, func(left, right int) bool {
		if candidates[left].modTime == candidates[right].modTime {
			return candidates[left].dir < candidates[right].dir
		}
		return candidates[left].modTime < candidates[right].modTime
	})
	result := make([]string, 0, len(candidates))
	for _, cand := range candidates {
		result = append(result, cand.dir)
	}
	return result, nil
}

func loadOptionalReview(referencedPath, runDir string) *store.ReviewPayload {
	paths := []string{}
	if strings.TrimSpace(referencedPath) != "" {
		paths = append(paths, strings.TrimSpace(referencedPath))
	}
	paths = append(paths, filepath.Join(runDir, "review.json"))
	for _, candidate := range paths {
		if !isFile(candidate) {
			continue
		}
		var review store.ReviewPayload
		if err := readJSONFile(candidate, &review); err == nil {
			return &review
		}
	}
	return nil
}

func loadOptionalSnapshot(referencedPath, runDir string) *store.SnapshotPayload {
	paths := []string{}
	if strings.TrimSpace(referencedPath) != "" {
		paths = append(paths, strings.TrimSpace(referencedPath))
	}
	paths = append(paths, filepath.Join(runDir, "snapshot.json"))
	for _, candidate := range paths {
		if !isFile(candidate) {
			continue
		}
		var snapshot store.SnapshotPayload
		if err := readJSONFile(candidate, &snapshot); err == nil {
			return &snapshot
		}
	}
	return nil
}

func readJSONFile(filePath string, dst any) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return err
	}
	return nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
