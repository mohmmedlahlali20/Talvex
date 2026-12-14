package acquisition

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

type SourceAdapter interface {
	Source() string
	Discover(body []byte, page int) ([]string, error)
	Parse(body []byte) ([]domain.RawJobPosting, error)
}

type htmlAdapter struct {
	code, card, id, title, city, region, sector, contract, workMode, experience, education, skills, languages, salary, published string
}

var sourceAdapters = map[string]htmlAdapter{
	"TST01":  {code: "TST01", card: "article[data-job-id]", id: "data-job-id", title: "h2", city: ".location", published: "time[datetime], time"},
	"SRC-01": {code: "SRC-01", card: "article[data-job-id], [data-offer-id]", id: "data-job-id", title: "h1, h2, h3", city: "[data-location], .location", published: "time[datetime], time"},
	"SRC-03": {code: "SRC-03", card: "article[data-id], [data-job-id]", id: "data-id", title: "h2, h3", city: ".city, [data-city]", published: "time[datetime], time"},
	"SRC-04": {code: "SRC-04", card: "article[data-reference], [data-job-id]", id: "data-reference", title: "h2, h3", region: ".region, [data-region]", published: "time[datetime], time"},
	"SRC-05": {code: "SRC-05", card: "article[data-notice-id], [data-job-id]", id: "data-notice-id", title: "h2, h3", region: ".region, [data-region]", published: "time[datetime], time"},
	"SRC-06": {code: "SRC-06", card: "article[data-job-id], [data-id]", id: "data-job-id", title: "h2, h3", city: ".location, [data-location]", published: "time[datetime], time"},
	"SRC-07": {code: "SRC-07", card: "article[data-job-id], [data-entity-urn]", id: "data-job-id", title: "h2, h3", city: ".location, [data-location]", published: "time[datetime], time"},
	"SRC-12": {code: "SRC-12", card: "article[data-job-id], [data-offer-id]", id: "data-job-id", title: "h2, h3", city: ".location, [data-location]", published: "time[datetime], time"},
	"SRC-02": {code: "SRC-02", card: "article[data-job-id], article[data-id], a[href*='/offre-emploi-']", id: "href", title: "h2, h3, a", city: "[data-location], .location", sector: "[data-sector], .sector", contract: "[data-contract], .contract", skills: "[data-skills], .skills", published: "time[datetime], time"},
	"SRC-09": {code: "SRC-09", card: "article[data-offer-id], [data-job-id]", id: "data-offer-id", title: "h1, h2, h3", city: "[data-city], .city", sector: "[data-sector], .sector", contract: "[data-contract], .contract", workMode: "[data-work-mode], .work-mode", published: "time[datetime], time"},
	"SRC-10": {code: "SRC-10", card: "article[data-offer-id], [data-job-id]", id: "data-offer-id", title: "h1, h2, h3", city: "[data-location], .location", region: "[data-region], .region", contract: "[data-contract], .contract", experience: "[data-experience], .experience", education: "[data-education], .education", published: "time[datetime], time"},
	"SRC-11": {code: "SRC-11", card: "article[data-offer-id], [data-job-id]", id: "data-offer-id", title: "h2, h3", city: "[data-city], .city", sector: "[data-sector], .sector", contract: "[data-contract], .contract", workMode: "[data-work-mode], .work-mode", languages: "[data-languages], .languages", published: "time[datetime], time"},
}

func AdapterFor(source string) (SourceAdapter, bool) {
	if source == "WADIFA" {
		return wadifaAdapter{}, true
	}
	if source == "SRC-08" {
		return dreamjobAdapter{}, true
	}
	a, ok := sourceAdapters[source]
	return a, ok
}

type wadifaAdapter struct{}

func (wadifaAdapter) Source() string { return "WADIFA" }
func (wadifaAdapter) Discover(body []byte, page int) ([]string, error) {
	if page != 1 {
		return nil, errors.New("invalid_page")
	}
	rows, err := (wadifaAdapter{}).Parse(body)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}
func (wadifaAdapter) Parse(body []byte) ([]domain.RawJobPosting, error) {
	var feed struct {
		Items []struct {
			ID        int    `json:"id"`
			Grade     string `json:"grade"`
			Published string `json:"published"`
			Deadline  string `json:"deadline"`
			Posts     int    `json:"posts"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &feed); err != nil {
		return nil, errors.New("invalid_wadifa_json")
	}
	if len(feed.Items) == 0 {
		return nil, errors.New("no_source_postings")
	}
	out := make([]domain.RawJobPosting, 0, len(feed.Items))
	for _, item := range feed.Items {
		id := stableSourceID("WADIFA", fmt.Sprint(item.ID))
		fields := map[string][]string{"title": {item.Grade}, "published_at": {item.Published}}
		if item.Deadline != "" {
			fields["deadline"] = []string{item.Deadline}
		}
		if item.Posts > 0 {
			fields["vacancy_count"] = []string{fmt.Sprint(item.Posts)}
		}
		sanitized, report := domain.SanitizeFields(fields, nil, "wadifa-info")
		out = append(out, domain.RawJobPosting{Version: domain.Version, Source: "WADIFA", ID: id, Fields: sanitized, Minimization: report})
	}
	return out, nil
}
func (a htmlAdapter) Source() string { return a.code }
func (a htmlAdapter) Discover(body []byte, page int) ([]string, error) {
	if page < 1 {
		return nil, errors.New("invalid_page")
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, errors.New("invalid_html")
	}
	ids := []string{}
	doc.Find(a.card).Each(func(_ int, s *goquery.Selection) {
		if id := stableSourceID(a.code, attrAny(s, a.id, "data-id", "data-job-id")); id != "" {
			ids = append(ids, id)
		}
	})
	if len(ids) == 0 {
		return nil, errors.New("no_source_postings")
	}
	return ids, nil
}
func (a htmlAdapter) Parse(body []byte) ([]domain.RawJobPosting, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, errors.New("invalid_html")
	}
	out := []domain.RawJobPosting{}
	doc.Find(a.card).Each(func(_ int, s *goquery.Selection) {
		id := stableSourceID(a.code, attrAny(s, a.id, "data-id", "data-job-id"))
		if id == "" {
			return
		}
		fields := map[string][]string{}
		put := func(key, selector string) {
			if selector != "" {
				if v := textAt(s, selector); v != "" {
					fields[key] = []string{v}
				}
			}
		}
		put("title", a.title)
		if _, ok := fields["title"]; !ok {
			if v, ok := s.Attr("title"); ok && strings.TrimSpace(v) != "" {
				fields["title"] = []string{strings.TrimSpace(v)}
			}
		}
		put("city", a.city)
		put("region", a.region)
		put("sector", a.sector)
		put("contract_type", a.contract)
		put("work_mode", a.workMode)
		put("experience", a.experience)
		put("education", a.education)
		put("skills", a.skills)
		put("languages", a.languages)
		put("salary", a.salary)
		if v := attrAt(s, a.published, "datetime"); v != "" {
			fields["published_at"] = []string{v}
		}
		sanitized, report := domain.SanitizeFields(fields, []byte(s.Text()), "source-adapter")
		out = append(out, domain.RawJobPosting{Version: domain.Version, Source: a.code, ID: id, Fields: sanitized, Minimization: report})
	})
	if len(out) == 0 {
		// Some public listing/detail pages expose schema.org JobPosting JSON-LD
		// without stable card markup. Extract only analytical fields and discard
		// employer, description, URLs, and contact data.
		doc.Find(`script[type="application/ld+json"]`).Each(func(_ int, s *goquery.Selection) {
			var item struct {
				Type       string `json:"@type"`
				Identifier string `json:"identifier"`
				URL        string `json:"url"`
				Title      string `json:"title"`
				Posted     string `json:"datePosted"`
				Employment string `json:"employmentType"`
				Skills     string `json:"skills"`
				Location   struct {
					Address struct {
						AddressLocality string `json:"addressLocality"`
						AddressRegion   string `json:"addressRegion"`
					} `json:"address"`
				} `json:"jobLocation"`
			}
			if json.Unmarshal([]byte(strings.TrimSpace(s.Text())), &item) != nil || item.Type != "JobPosting" || item.Title == "" {
				return
			}
			key := item.Identifier
			if key == "" {
				key = item.URL
			}
			if key == "" {
				key = item.Title + item.Posted
			}
			id := stableSourceID(a.code, key)
			fields := map[string][]string{"title": {item.Title}}
			if item.Posted != "" {
				fields["published_at"] = []string{item.Posted}
			}
			if item.Employment != "" {
				fields["contract_type"] = []string{item.Employment}
			}
			if item.Skills != "" {
				fields["skills"] = []string{item.Skills}
			}
			if item.Location.Address.AddressLocality != "" {
				fields["city"] = []string{item.Location.Address.AddressLocality}
			}
			if item.Location.Address.AddressRegion != "" {
				fields["region"] = []string{item.Location.Address.AddressRegion}
			}
			sanitized, report := domain.SanitizeFields(fields, nil, "jobposting-jsonld")
			out = append(out, domain.RawJobPosting{Version: domain.Version, Source: a.code, ID: id, Fields: sanitized, Minimization: report})
		})
	}
	if len(out) == 0 {
		return nil, errors.New("no_source_postings")
	}
	return out, nil
}

type dreamjobAdapter struct{}

func (dreamjobAdapter) Source() string { return "SRC-08" }
func (dreamjobAdapter) Discover(body []byte, page int) ([]string, error) {
	if page < 1 {
		return nil, errors.New("invalid_page")
	}
	rows, err := ParseRSSFeed("SRC-08", body)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}
func (dreamjobAdapter) Parse(body []byte) ([]domain.RawJobPosting, error) {
	return ParseRSSFeed("SRC-08", body)
}

func textAt(s *goquery.Selection, selector string) string {
	return strings.Join(strings.Fields(s.Find(selector).First().Text()), " ")
}
func attrAt(s *goquery.Selection, selector, attr string) string {
	if selector == "" {
		return ""
	}
	value, _ := s.Find(selector).First().Attr(attr)
	return strings.TrimSpace(value)
}
func attrAny(s *goquery.Selection, attrs ...string) string {
	for _, attr := range attrs {
		if value, ok := s.Attr(attr); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
func stableSourceID(source, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return fmt.Sprintf("%s-%s", source, domain.Hash([]byte(value))[:16])
}
