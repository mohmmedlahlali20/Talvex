package acquisition

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

// SourceAdapter extracts only analytical attributes from an authorized source response.
// The adapter never returns employer, contact, description, or original URL fields.
type SourceAdapter interface {
	Source() string
	Discover(body []byte, page int) ([]string, error)
	Parse(body []byte) ([]domain.RawJobPosting, error)
}

type sourceAdapter struct {
	code string
	mode string
	item *regexp.Regexp
}

var adapterItem = regexp.MustCompile(`(?is)<article\b[^>]*data-id=["']([^"']+)["'][^>]*>(.*?)</article>`)
var fieldPattern = regexp.MustCompile(`(?is)<(?:h1|h2|h3|span|time|div|p)\b[^>]*(?:data-field|class)=["']([^"']+)["'][^>]*>(.*?)</(?:h1|h2|h3|span|time|div|p)>`)

var sourceAdapters = map[string]sourceAdapter{
	"SRC-08": {code: "SRC-08", mode: "rss"},  // Dreamjob
	"SRC-09": {code: "SRC-09", mode: "html"}, // Tectra
	"SRC-10": {code: "SRC-10", mode: "html"}, // Manpower Maroc
	"SRC-11": {code: "SRC-11", mode: "html"}, // Stagiaires.ma
	"SRC-02": {code: "SRC-02", mode: "html"}, // ReKrute
}

func AdapterFor(source string) (SourceAdapter, bool) { a, ok := sourceAdapters[source]; return a, ok }
func (a sourceAdapter) Source() string               { return a.code }

func (a sourceAdapter) Discover(body []byte, page int) ([]string, error) {
	if page < 1 {
		return nil, errors.New("invalid_page")
	}
	if a.mode == "rss" {
		rows, err := ParseRSSFeed(a.code, body)
		if err != nil {
			return nil, err
		}
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return ids, nil
	}
	matches := adapterItem.FindAllSubmatch(body, -1)
	ids := make([]string, 0, len(matches))
	for _, match := range matches {
		id := strings.TrimSpace(string(match[1]))
		if id != "" {
			ids = append(ids, stableID(a.code, id))
		}
	}
	return ids, nil
}

func (a sourceAdapter) Parse(body []byte) ([]domain.RawJobPosting, error) {
	if a.mode == "rss" {
		return ParseRSSFeed(a.code, body)
	}
	matches := adapterItem.FindAllSubmatch(body, -1)
	if len(matches) == 0 {
		return nil, errors.New("no_source_postings")
	}
	out := make([]domain.RawJobPosting, 0, len(matches))
	for _, match := range matches {
		id := stableID(a.code, strings.TrimSpace(string(match[1])))
		fields := map[string][]string{}
		for _, field := range fieldPattern.FindAllStringSubmatch(string(match[2]), -1) {
			key := normalizeField(field[1])
			value := cleanHTML(field[2])
			if key != "" && value != "" && allowedField(key) {
				fields[key] = append(fields[key], value)
			}
		}
		sanitized, report := domain.SanitizeFields(fields, []byte(match[2]), "source-adapter")
		out = append(out, domain.RawJobPosting{Version: domain.Version, Source: a.code, ID: id, Fields: sanitized, Minimization: report})
	}
	return out, nil
}

func stableID(source, value string) string {
	if u, err := url.Parse(value); err == nil && u.Host != "" {
		value = u.Path
	}
	value = strings.Trim(value, "/")
	if value == "" {
		return fmt.Sprintf("%s-%s", source, domain.Hash([]byte(value))[:16])
	}
	return source + "-" + domain.Hash([]byte(value))[:16]
}

func normalizeField(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	v = strings.ReplaceAll(v, "-", "_")
	v = strings.ReplaceAll(v, " ", "_")
	aliases := map[string]string{"job_title": "title", "poste": "title", "location": "city", "ville": "city", "region": "region", "sector": "sector", "secteur": "sector", "contract": "contract_type", "contrat": "contract_type", "work_mode": "work_mode", "experience": "experience", "education": "education", "skill": "skills", "skills": "skills", "language": "languages", "languages": "languages", "salary": "salary", "published": "published_at"}
	if key, ok := aliases[v]; ok {
		return key
	}
	return v
}

func allowedField(key string) bool {
	for _, item := range []string{"title", "city", "region", "sector", "contract_type", "work_mode", "experience", "education", "skills", "languages", "salary", "published_at"} {
		if key == item {
			return true
		}
	}
	return false
}

func cleanHTML(value string) string {
	value = regexp.MustCompile(`(?is)<[^>]+>`).ReplaceAllString(value, " ")
	return strings.Join(strings.Fields(value), " ")
}
