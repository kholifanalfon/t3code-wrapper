package common

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ModelEntry represents a discovered model from an upstream endpoint.
type ModelEntry struct {
	Slug string
	Name string
}

var EffortSuffixes = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}

var DefaultEffortFallbackOrder = []string{"medium", "low", "high", "xhigh", "max", "minimal", "none", "ultra"}

var EffortLabels = map[string]string{
	"none":    "None",
	"minimal": "Minimal",
	"low":     "Low",
	"medium":  "Medium",
	"high":    "High",
	"xhigh":   "Extra High",
	"max":     "Max",
	"ultra":   "Ultra",
}

var ReasoningDescriptions = map[string]string{
	"none":    "Disable reasoning",
	"minimal": "Minimal reasoning depth",
	"low":     "Fast responses with lighter reasoning",
	"medium":  "Balances speed and reasoning depth for everyday tasks",
	"high":    "Greater reasoning depth for complex problems",
	"xhigh":   "Extra high reasoning depth for complex problems",
	"max":     "Maximum reasoning depth",
	"ultra":   "Ultra reasoning depth",
}

// SplitModelEffortSuffix splits trailing reasoning effort suffixes (e.g. "-high") case-insensitively.
func SplitModelEffortSuffix(modelID string) (string, string, bool) {
	lower := strings.ToLower(modelID)
	for _, suffix := range EffortSuffixes {
		tag := "-" + suffix
		if strings.HasSuffix(lower, tag) && len(modelID) > len(tag) {
			return modelID[:len(modelID)-len(tag)], suffix, true
		}
	}
	return modelID, "", false
}

// FilterMainModels collapses variant models (like model-high) when their base slug exists in entries.
func FilterMainModels(entries []ModelEntry, stripVariants bool) ([]ModelEntry, map[string]map[string]bool) {
	if !stripVariants {
		return entries, map[string]map[string]bool{}
	}
	idSet := make(map[string]bool, len(entries))
	for _, e := range entries {
		idSet[e.Slug] = true
	}
	variantsByBase := make(map[string]map[string]bool)
	mainEntries := make([]ModelEntry, 0, len(entries))
	seen := make(map[string]bool)

	for _, entry := range entries {
		modelID := entry.Slug
		matchedVariant := false
		lower := strings.ToLower(modelID)
		for _, suffix := range EffortSuffixes {
			tag := "-" + suffix
			if strings.HasSuffix(lower, tag) && len(modelID) > len(tag) {
				base := modelID[:len(modelID)-len(tag)]
				if idSet[base] {
					if variantsByBase[base] == nil {
						variantsByBase[base] = make(map[string]bool)
					}
					variantsByBase[base][suffix] = true
					matchedVariant = true
					break
				}
			}
		}
		if !matchedVariant && !seen[modelID] {
			seen[modelID] = true
			mainEntries = append(mainEntries, entry)
		}
	}
	return mainEntries, variantsByBase
}

// ChooseDefaultEffort selects preferredEffort if available, else follows DefaultEffortFallbackOrder.
func ChooseDefaultEffort(available []string, preferred string) string {
	availSet := make(map[string]bool, len(available))
	for _, a := range available {
		availSet[a] = true
	}
	if availSet[preferred] {
		return preferred
	}
	for _, cand := range DefaultEffortFallbackOrder {
		if availSet[cand] {
			return cand
		}
	}
	if len(available) > 0 {
		return available[0]
	}
	return ""
}

// HTTPGetJSON performs an HTTP GET request with headers and decodes JSON into any.
func HTTPGetJSON(targetURL string, headers map[string]string, timeout time.Duration) (any, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, targetURL)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// FetchModelsFromURL fetches models supporting both Fireworks paginated `models` and OpenAI `data` schemas.
func FetchModelsFromURL(baseTargetURL string, apiKey string, userAgent string, timeout time.Duration) ([]ModelEntry, error) {
	var entries []ModelEntry
	seen := make(map[string]bool)
	nextURL := baseTargetURL

	for page := 0; page < 5; page++ {
		headers := map[string]string{
			"Accept":     "application/json",
			"User-Agent": userAgent,
		}
		if apiKey != "" {
			headers["Authorization"] = "Bearer " + apiKey
		}
		payload, err := HTTPGetJSON(nextURL, headers, timeout)
		if err != nil {
			return nil, err
		}
		if pMap, ok := payload.(map[string]any); ok {
			if modelsList, ok := pMap["models"].([]any); ok {
				for _, rawItem := range modelsList {
					item, ok := rawItem.(map[string]any)
					if !ok || item == nil {
						continue
					}
					slug := strings.TrimSpace(AsString(item["name"]))
					if slug == "" {
						slug = strings.TrimSpace(AsString(item["id"]))
					}
					if slug == "" || seen[slug] {
						continue
					}
					display := strings.TrimSpace(AsString(item["displayName"]))
					if display == "" {
						display = strings.TrimSpace(AsString(item["display_name"]))
					}
					if display == "" {
						if strings.HasPrefix(slug, "accounts/") && strings.Contains(slug, "/models/") {
							parts := strings.Split(slug, "/")
							display = parts[len(parts)-1]
						} else {
							display = slug
						}
					}
					seen[slug] = true
					entries = append(entries, ModelEntry{Slug: slug, Name: display})
				}
				token := strings.TrimSpace(AsString(pMap["nextPageToken"]))
				if token != "" {
					sep := "?"
					if strings.Contains(baseTargetURL, "?") {
						sep = "&"
					}
					nextURL = baseTargetURL + sep + "pageToken=" + url.QueryEscape(token)
					continue
				}
				break
			}
		}

		var rawList []any
		switch tv := payload.(type) {
		case map[string]any:
			if d, ok := tv["data"].([]any); ok {
				rawList = d
			}
		case []any:
			rawList = tv
		}
		for _, rawItem := range rawList {
			var slug, display string
			switch ti := rawItem.(type) {
			case string:
				slug = strings.TrimSpace(ti)
				display = slug
			case map[string]any:
				slug = strings.TrimSpace(AsString(ti["id"]))
				if slug == "" {
					slug = strings.TrimSpace(AsString(ti["name"]))
				}
				display = strings.TrimSpace(AsString(ti["displayName"]))
				if display == "" {
					display = strings.TrimSpace(AsString(ti["display_name"]))
				}
				if display == "" {
					if strings.HasPrefix(slug, "accounts/") && strings.Contains(slug, "/models/") {
						parts := strings.Split(slug, "/")
						display = parts[len(parts)-1]
					} else {
						display = slug
					}
				}
			default:
				continue
			}
			if slug != "" && !seen[slug] {
				seen[slug] = true
				entries = append(entries, ModelEntry{Slug: slug, Name: display})
			}
		}
		break
	}
	return entries, nil
}
