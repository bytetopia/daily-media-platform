package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)

const (
	PlatformRedbook    = "redbook"
	PlatformWechat     = "wechat"
	PlatformInnovation = "innovation"
)

type PlatformMeta struct {
	Platform    string `json:"platform"`
	DisplayName string `json:"display_name"`
}

var knownPlatforms = []PlatformMeta{
	{Platform: PlatformRedbook, DisplayName: "小红书短图文"},
	{Platform: PlatformWechat, DisplayName: "一只技术宅公众号"},
	{Platform: PlatformInnovation, DisplayName: "产品创新灵感"},
}

func KnownPlatforms() []PlatformMeta {
	result := make([]PlatformMeta, len(knownPlatforms))
	copy(result, knownPlatforms)
	return result
}

func IsValidPlatform(platform string) bool {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case PlatformRedbook, PlatformWechat, PlatformInnovation:
		return true
	default:
		return false
	}
}

func NormalizePlatform(platform string) string {
	return strings.ToLower(strings.TrimSpace(platform))
}

func PlatformDisplayName(platform string) string {
	switch NormalizePlatform(platform) {
	case PlatformRedbook:
		return "小红书短图文"
	case PlatformWechat:
		return "一只技术宅公众号"
	case PlatformInnovation:
		return "产品创新灵感"
	default:
		return platform
	}
}

type PlatformSummary struct {
	Platform             string `json:"platform"`
	DisplayName          string `json:"display_name"`
	LatestDate           string `json:"latest_date"`
	TotalReports         int    `json:"total_reports"`
	TotalRecommendations int    `json:"total_recommendations"`
	FavoriteCount        int    `json:"favorite_count"`
	UnreviewedCount      int    `json:"unreviewed_count"`
}

type ReportDateSummary struct {
	ReportDate    string `json:"report_date"`
	ReviewDate    string `json:"review_date"`
	ReportID      string `json:"report_id"`
	RunID         string `json:"run_id"`
	ItemCount     int    `json:"item_count"`
	FavoriteCount int    `json:"favorite_count"`
	ScopeCount    int    `json:"scope_count"`
	IsReviewed    bool   `json:"is_reviewed"`
	ReviewedAt    string `json:"reviewed_at"`
}

type SourceRef struct {
	Source  string   `json:"source"`
	URL     string   `json:"url"`
	Aliases []string `json:"aliases,omitempty"`
}

func (sr *SourceRef) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var rawURL string
		if err := json.Unmarshal(trimmed, &rawURL); err != nil {
			return err
		}
		sr.URL = rawURL
		return nil
	}
	type alias SourceRef
	var decoded alias
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	*sr = SourceRef(decoded)
	return nil
}

type Report struct {
	ReportID          string           `json:"report_id"`
	Platform          string           `json:"platform"`
	DisplayName       string           `json:"display_name"`
	ReportDate        string           `json:"report_date"`
	ReviewDate        string           `json:"review_date"`
	RunID             string           `json:"run_id"`
	CollectionDate    string           `json:"collection_date"`
	CollectionBatchID string           `json:"collection_batch_id"`
	ItemCount         int              `json:"item_count"`
	ScopeCount        int              `json:"scope_count"`
	DeferredCount     int              `json:"deferred_count"`
	ReadCount         int              `json:"read_count"`
	AccessBlocked     []map[string]any `json:"access_blocked"`
	Sources           []map[string]any `json:"sources"`
	IsReviewed        bool             `json:"is_reviewed"`
	ReviewedAt        string           `json:"reviewed_at"`
	CreatedAt         string           `json:"created_at"`
}

type ReportReviewUpdate struct {
	IsReviewed *bool `json:"is_reviewed"`
}

type ReportReviewResult struct {
	Platform   string `json:"platform"`
	ReportDate string `json:"report_date"`
	IsReviewed bool   `json:"is_reviewed"`
	ReviewedAt string `json:"reviewed_at"`
}

type Recommendation struct {
	ID            int64       `json:"id"`
	ReportID      string      `json:"report_id"`
	Platform      string      `json:"platform"`
	DisplayName   string      `json:"display_name"`
	ReportDate    string      `json:"report_date"`
	Number        int         `json:"number"`
	Title         string      `json:"title"`
	ProposedTitle string      `json:"proposed_title"`
	Category      string      `json:"category"`
	TopicKey      string      `json:"topic_key"`
	Summary       string      `json:"summary"`
	WhyNow        string      `json:"why_now"`
	Angle         string      `json:"angle"`
	Caveat        string      `json:"caveat"`
	URL           string      `json:"url"`
	Sources       []SourceRef `json:"sources"`
	CandidateIDs  []string    `json:"candidate_ids"`
	IsFavorited   bool        `json:"is_favorited"`
	FavoritedAt   string      `json:"favorited_at"`
	UserNote      string      `json:"user_note"`
	CreatedAt     string      `json:"created_at"`
}

type ReportDetail struct {
	Report          Report           `json:"report"`
	Recommendations []Recommendation `json:"recommendations"`
	AccessBlocked   []map[string]any `json:"access_blocked"`
	Sources         []map[string]any `json:"sources"`
}

type RecommendationDetail struct {
	Recommendation Recommendation `json:"recommendation"`
	RawItems       []RawItem      `json:"raw_items"`
}

type CollectionBatch struct {
	BatchID      string           `json:"batch_id"`
	Day          string           `json:"day"`
	ReviewDate   string           `json:"review_date"`
	CollectedAt  string           `json:"collected_at"`
	Status       string           `json:"status"`
	EntryCount   int              `json:"entry_count"`
	Sources      []map[string]any `json:"sources"`
	HealthAlerts []map[string]any `json:"health_alerts"`
	CreatedAt    string           `json:"created_at"`
}

type CollectionDateSummary struct {
	Day           string `json:"day"`
	ReviewDate    string `json:"review_date"`
	BatchID       string `json:"batch_id"`
	CollectedAt   string `json:"collected_at"`
	Status        string `json:"status"`
	EntryCount    int    `json:"entry_count"`
	OKSources     int    `json:"ok_sources"`
	FailedSources int    `json:"failed_sources"`
}

type SourceCount struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
}

type RawItem struct {
	ID                 string `json:"id"`
	BatchID            string `json:"batch_id"`
	Day                string `json:"day"`
	Source             string `json:"source"`
	Feed               string `json:"feed"`
	Title              string `json:"title"`
	URL                string `json:"url"`
	CanonicalURL       string `json:"canonical_url"`
	PublishedAt        string `json:"published_at"`
	Content            string `json:"content"`
	RawContent         string `json:"raw_content,omitempty"`
	Signal             string `json:"signal"`
	StatusAtCollection string `json:"status_at_collection"`
	InnovationEligible bool   `json:"innovation_eligible"`
	MinifluxEntryID    *int64 `json:"miniflux_entry_id,omitempty"`
	IsFavorited        bool   `json:"is_favorited"`
	FavoritedAt        string `json:"favorited_at"`
	UserNote           string `json:"user_note"`
}

type CollectionDetail struct {
	Batch        CollectionBatch  `json:"batch"`
	Sources      []map[string]any `json:"sources"`
	HealthAlerts []map[string]any `json:"health_alerts"`
	SourceCounts []SourceCount    `json:"source_counts"`
	Items        []RawItem        `json:"items"`
	Page         int              `json:"page"`
	Limit        int              `json:"limit"`
	Total        int              `json:"total"`
	TotalPages   int              `json:"total_pages"`
}

type CollectionItemsQuery struct {
	Source string
	Query  string
	Page   int
	Limit  int
}

type FavoritesQuery struct {
	Platform string
	Query    string
	Sort     string
	Limit    int
	Offset   int
}

type FavoritesResult struct {
	Items    []Recommendation `json:"items"`
	Total    int              `json:"total"`
	Limit    int              `json:"limit"`
	Offset   int              `json:"offset"`
	RawItems []RawItem        `json:"raw_items"`
	RawTotal int              `json:"raw_total"`
}

type FavoriteUpdate struct {
	IsFavorited *bool   `json:"is_favorited"`
	UserNote    *string `json:"user_note"`
}

type FlexibleString string

func (fs *FlexibleString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*fs = ""
		return nil
	}
	if trimmed[0] == '"' {
		var strVal string
		if err := json.Unmarshal(trimmed, &strVal); err != nil {
			return err
		}
		*fs = FlexibleString(strVal)
		return nil
	}
	var num json.Number
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	if err := decoder.Decode(&num); err == nil {
		*fs = FlexibleString(num.String())
		return nil
	}
	*fs = FlexibleString(string(trimmed))
	return nil
}

type CollectionEntryInput struct {
	ID                 FlexibleString `json:"id"`
	MinifluxEntryID    *int64         `json:"miniflux_entry_id"`
	Source             string         `json:"source"`
	Feed               string         `json:"feed"`
	Title              string         `json:"title"`
	URL                string         `json:"url"`
	CanonicalURL       string         `json:"canonical_url"`
	PublishedAt        string         `json:"published_at"`
	Content            string         `json:"content"`
	RawContent         string         `json:"raw_content"`
	Signal             string         `json:"signal"`
	StatusAtCollection string         `json:"status_at_collection"`
	InnovationEligible bool           `json:"innovation_eligible"`
}

type CollectionIngestPayload struct {
	BatchID      string                 `json:"batch_id"`
	Day          string                 `json:"day"`
	ReviewDate   string                 `json:"review_date"`
	CollectedAt  string                 `json:"collected_at"`
	Status       string                 `json:"status"`
	Entries      []CollectionEntryInput `json:"entries"`
	Items        []CollectionEntryInput `json:"items"`
	RawItems     []CollectionEntryInput `json:"raw_items"`
	Sources      json.RawMessage        `json:"sources"`
	HealthAlerts json.RawMessage        `json:"health_alerts"`
}

func (payload *CollectionIngestPayload) ResolvedEntries() []CollectionEntryInput {
	if len(payload.Entries) > 0 {
		return payload.Entries
	}
	if len(payload.Items) > 0 {
		return payload.Items
	}
	return payload.RawItems
}

type RecommendationInput struct {
	Number        int              `json:"number"`
	Title         string           `json:"title"`
	ProposedTitle string           `json:"proposed_title"`
	Category      string           `json:"category"`
	TopicKey      string           `json:"topic_key"`
	Summary       string           `json:"summary"`
	WhyNow        string           `json:"why_now"`
	Angle         string           `json:"angle"`
	Caveat        string           `json:"caveat"`
	URL           string           `json:"url"`
	Sources       []SourceRef      `json:"sources"`
	CandidateIDs  []FlexibleString `json:"candidate_ids"`
	EntryIDs      []FlexibleString `json:"entry_ids"`
}

type ReviewDecisionInput struct {
	ID       FlexibleString `json:"id"`
	Decision string         `json:"decision"`
}

type ReviewPayload struct {
	ScopeIDs      []FlexibleString      `json:"scope_ids"`
	Decisions     []ReviewDecisionInput `json:"decisions"`
	AccessBlocked json.RawMessage       `json:"access_blocked"`
	Mapping       json.RawMessage       `json:"mapping"`
}

type SnapshotPayload struct {
	Sources  json.RawMessage  `json:"sources"`
	ScopeIDs []FlexibleString `json:"scope_ids"`
}

type ReportEnvelope struct {
	ReportID          string           `json:"report_id"`
	Platform          string           `json:"platform"`
	Lane              string           `json:"lane"`
	ReportDate        string           `json:"report_date"`
	ReviewDate        string           `json:"review_date"`
	RunID             string           `json:"run_id"`
	CollectionDate    string           `json:"collection_date"`
	CollectionBatchID string           `json:"collection_batch_id"`
	Mapping           json.RawMessage  `json:"mapping"`
	Items             json.RawMessage  `json:"items"`
	Recommendations   json.RawMessage  `json:"recommendations"`
	ScopeIDs          []FlexibleString `json:"scope_ids"`
	ScopeCount        int              `json:"scope_count"`
	DeferredCount     int              `json:"deferred_count"`
	ReadCount         int              `json:"read_count"`
	AccessBlocked     json.RawMessage  `json:"access_blocked"`
	Sources           json.RawMessage  `json:"sources"`
	ReviewPath        string           `json:"review_path"`
	SnapshotPath      string           `json:"snapshot_path"`
}

type ReportIngestPayload struct {
	ReportEnvelope
	Report   *ReportEnvelope  `json:"report"`
	Review   *ReviewPayload   `json:"review"`
	Snapshot *SnapshotPayload `json:"snapshot"`
}

type NormalizedReportIngest struct {
	ReportID          string
	Platform          string
	ReportDate        string
	ReviewDate        string
	RunID             string
	CollectionDate    string
	CollectionBatchID string
	ScopeCount        int
	DeferredCount     int
	ReadCount         int
	AccessBlockedJSON string
	SourcesJSON       string
	Recommendations   []RecommendationInput
}

func ParseRecommendationCollection(raw json.RawMessage) ([]RecommendationInput, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}

	if trimmed[0] == '[' {
		var list []RecommendationInput
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("decode recommendations list: %w", err)
		}
		for idx := range list {
			if list[idx].Number <= 0 {
				list[idx].Number = idx + 1
			}
		}
		sort.SliceStable(list, func(left, right int) bool {
			return list[left].Number < list[right].Number
		})
		return list, nil
	}

	if trimmed[0] == '{' {
		var mapped map[string]RecommendationInput
		if err := json.Unmarshal(trimmed, &mapped); err != nil {
			return nil, fmt.Errorf("decode recommendations mapping: %w", err)
		}
		keys := make([]string, 0, len(mapped))
		for key := range mapped {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(left, right int) bool {
			numLeft, errLeft := strconv.Atoi(strings.TrimSpace(keys[left]))
			numRight, errRight := strconv.Atoi(strings.TrimSpace(keys[right]))
			if errLeft == nil && errRight == nil {
				return numLeft < numRight
			}
			return keys[left] < keys[right]
		})
		result := make([]RecommendationInput, 0, len(keys))
		for idx, key := range keys {
			item := mapped[key]
			if item.Number <= 0 {
				if parsedNum, err := strconv.Atoi(strings.TrimSpace(key)); err == nil && parsedNum > 0 {
					item.Number = parsedNum
				} else {
					item.Number = idx + 1
				}
			}
			result = append(result, item)
		}
		sort.SliceStable(result, func(left, right int) bool {
			return result[left].Number < result[right].Number
		})
		return result, nil
	}

	return nil, fmt.Errorf("unsupported recommendations JSON format")
}

func (payload *ReportIngestPayload) Normalize() (*NormalizedReportIngest, error) {
	env := payload.ReportEnvelope
	if payload.Report != nil {
		merged := *payload.Report
		if merged.ReportID == "" {
			merged.ReportID = env.ReportID
		}
		if merged.Platform == "" {
			merged.Platform = env.Platform
		}
		if merged.Lane == "" {
			merged.Lane = env.Lane
		}
		if merged.ReportDate == "" {
			merged.ReportDate = env.ReportDate
		}
		if merged.ReviewDate == "" {
			merged.ReviewDate = env.ReviewDate
		}
		if merged.RunID == "" {
			merged.RunID = env.RunID
		}
		if merged.CollectionDate == "" {
			merged.CollectionDate = env.CollectionDate
		}
		if merged.CollectionBatchID == "" {
			merged.CollectionBatchID = env.CollectionBatchID
		}
		if len(bytes.TrimSpace(merged.Mapping)) == 0 {
			merged.Mapping = env.Mapping
		}
		if len(bytes.TrimSpace(merged.Items)) == 0 {
			merged.Items = env.Items
		}
		if len(bytes.TrimSpace(merged.Recommendations)) == 0 {
			merged.Recommendations = env.Recommendations
		}
		if len(merged.ScopeIDs) == 0 {
			merged.ScopeIDs = env.ScopeIDs
		}
		if merged.ScopeCount == 0 {
			merged.ScopeCount = env.ScopeCount
		}
		if merged.DeferredCount == 0 {
			merged.DeferredCount = env.DeferredCount
		}
		if merged.ReadCount == 0 {
			merged.ReadCount = env.ReadCount
		}
		if len(bytes.TrimSpace(merged.AccessBlocked)) == 0 {
			merged.AccessBlocked = env.AccessBlocked
		}
		if len(bytes.TrimSpace(merged.Sources)) == 0 {
			merged.Sources = env.Sources
		}
		env = merged
	}

	platform := NormalizePlatform(env.Platform)
	if platform == "" {
		platform = NormalizePlatform(env.Lane)
	}
	if !IsValidPlatform(platform) {
		return nil, fmt.Errorf("%w: invalid platform %q", ErrInvalidInput, platform)
	}

	reportDate := strings.TrimSpace(env.ReportDate)
	if reportDate == "" {
		reportDate = strings.TrimSpace(env.ReviewDate)
	}
	if reportDate == "" {
		return nil, fmt.Errorf("%w: report_date is required", ErrInvalidInput)
	}

	reviewDate := strings.TrimSpace(env.ReviewDate)
	if reviewDate == "" {
		reviewDate = reportDate
	}

	runID := strings.TrimSpace(env.RunID)
	reportID := strings.TrimSpace(env.ReportID)
	if reportID == "" {
		if runID != "" {
			reportID = fmt.Sprintf("%s:%s:%s", platform, reportDate, runID)
		} else {
			reportID = fmt.Sprintf("%s:%s", platform, reportDate)
		}
	}

	var recs []RecommendationInput
	var err error
	candidates := []json.RawMessage{env.Mapping, env.Recommendations, env.Items}
	if payload.Review != nil {
		candidates = append(candidates, payload.Review.Mapping)
	}
	for _, raw := range candidates {
		if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			continue
		}
		recs, err = ParseRecommendationCollection(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		break
	}

	scopeCount := env.ScopeCount
	if scopeCount == 0 && len(env.ScopeIDs) > 0 {
		scopeCount = len(env.ScopeIDs)
	}
	if scopeCount == 0 && payload.Review != nil && len(payload.Review.ScopeIDs) > 0 {
		scopeCount = len(payload.Review.ScopeIDs)
	}
	if scopeCount == 0 && payload.Snapshot != nil && len(payload.Snapshot.ScopeIDs) > 0 {
		scopeCount = len(payload.Snapshot.ScopeIDs)
	}

	deferredCount := env.DeferredCount
	readCount := env.ReadCount
	if payload.Review != nil && len(payload.Review.Decisions) > 0 {
		if scopeCount == 0 {
			scopeCount = len(payload.Review.Decisions)
		}
		if deferredCount == 0 && readCount == 0 {
			for _, dec := range payload.Review.Decisions {
				switch strings.ToLower(strings.TrimSpace(dec.Decision)) {
				case "defer", "deferred":
					deferredCount++
				case "read":
					readCount++
				}
			}
		}
	}

	accessBlockedRaw := env.AccessBlocked
	if isEmptyJSONArrayOrNull(accessBlockedRaw) && payload.Review != nil && !isEmptyJSONArrayOrNull(payload.Review.AccessBlocked) {
		accessBlockedRaw = payload.Review.AccessBlocked
	}
	accessBlockedJSON := normalizeJSONArray(accessBlockedRaw)

	sourcesRaw := env.Sources
	if isEmptyJSONArrayOrNull(sourcesRaw) && payload.Snapshot != nil && !isEmptyJSONArrayOrNull(payload.Snapshot.Sources) {
		sourcesRaw = payload.Snapshot.Sources
	}
	sourcesJSON := normalizeJSONArray(sourcesRaw)

	return &NormalizedReportIngest{
		ReportID:          reportID,
		Platform:          platform,
		ReportDate:        reportDate,
		ReviewDate:        reviewDate,
		RunID:             runID,
		CollectionDate:    strings.TrimSpace(env.CollectionDate),
		CollectionBatchID: strings.TrimSpace(env.CollectionBatchID),
		ScopeCount:        scopeCount,
		DeferredCount:     deferredCount,
		ReadCount:         readCount,
		AccessBlockedJSON: accessBlockedJSON,
		SourcesJSON:       sourcesJSON,
		Recommendations:   recs,
	}, nil
}

func isEmptyJSONArrayOrNull(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]"))
}

func normalizeJSONArray(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "[]"
	}
	var parsed []any
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return "[]"
	}
	encoded, err := json.Marshal(parsed)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}
