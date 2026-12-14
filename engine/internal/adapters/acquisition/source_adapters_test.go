package acquisition

import "testing"

func TestAllRegisteredSourcesHaveAdapters(t *testing.T) {
	for _, code := range []string{"SRC-01", "SRC-02", "SRC-03", "SRC-04", "SRC-05", "SRC-06", "SRC-07", "SRC-08", "SRC-09", "SRC-10", "SRC-11", "SRC-12", "WADIFA"} {
		if _, ok := AdapterFor(code); !ok {
			t.Fatalf("adapter missing for %s", code)
		}
	}
}

func TestSourceAdaptersExtractAnalyticalFieldsOnly(t *testing.T) {
	fixtures := map[string][]byte{
		"SRC-02": []byte(`<article data-job-id="rk-177"><h2>Data Analyst</h2><span class="location">Casablanca</span><span class="sector">Technologie</span><span class="contract">CDI</span><span class="skills">SQL, Python</span><div class="company">Acme</div></article>`),
		"SRC-09": []byte(`<article data-offer-id="te-21"><h3>Technicien solaire</h3><span class="city">Rabat</span><span class="sector">Energie</span><span class="contract">CDD</span><span class="work-mode">Terrain</span></article>`),
		"SRC-10": []byte(`<article data-offer-id="mp-478"><h1>Chargé recrutement</h1><span class="location">Casablanca</span><span class="region">Casablanca-Settat</span><span class="contract">CDI</span><span class="experience">2 ans</span></article>`),
		"SRC-11": []byte(`<article data-offer-id="st-110"><h2>Pricing intern</h2><span class="city">Marrakech</span><span class="sector">Tourisme</span><span class="contract">Stage</span><span class="work-mode">Hybride</span></article>`),
	}
	for code, html := range fixtures {
		adapter, ok := AdapterFor(code)
		if !ok {
			t.Fatalf("adapter missing for %s", code)
		}
		ids, err := adapter.Discover(html, 1)
		if err != nil || len(ids) != 1 {
			t.Fatalf("discover %s: ids=%v err=%v", code, ids, err)
		}
		rows, err := adapter.Parse(html)
		if err != nil || len(rows) != 1 {
			t.Fatalf("parse %s: rows=%d err=%v", code, len(rows), err)
		}
		if _, found := rows[0].Fields["company"]; found {
			t.Fatalf("company persisted for %s", code)
		}
		if _, found := rows[0].Fields["description"]; found {
			t.Fatalf("description persisted for %s", code)
		}
		if rows[0].Fields["title"][0] == "" || rows[0].Fields["city"][0] == "" {
			t.Fatalf("fields not extracted for %s: %#v", code, rows[0].Fields)
		}
	}
}

func TestDreamjobAdapterUsesRSSStableIDs(t *testing.T) {
	adapter, _ := AdapterFor("SRC-08")
	feed := []byte(`<rss><channel><item><guid>https://dreamjob.ma/emploi/42</guid><title>Technicien solaire</title><category>Energie</category><pubDate>Mon, 02 Jan 2023 10:00:00 +0000</pubDate><description>Employeur secret</description></item></channel></rss>`)
	rows, err := adapter.Parse(feed)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rss parse: rows=%d err=%v", len(rows), err)
	}
	if rows[0].ID == "https://dreamjob.ma/emploi/42" || rows[0].Fields["title"][0] != "Technicien solaire" {
		t.Fatalf("rss privacy/id failure: %#v", rows[0])
	}
}

func TestHTMLAdapterExtractsJobPostingJSONLD(t *testing.T) {
	adapter, _ := AdapterFor("SRC-02")
	html := []byte(`<script type="application/ld+json">{"@type":"JobPosting","identifier":"jp-1","title":"Analyste financier","datePosted":"2026-12-01","employmentType":"FULL_TIME","skills":"Excel, SQL","jobLocation":{"address":{"addressLocality":"Rabat","addressRegion":"Rabat-Salé-Kénitra"}},"description":"private text","hiringOrganization":{"name":"Hidden employer"}}</script>`)
	rows, err := adapter.Parse(html)
	if err != nil || len(rows) != 1 {
		t.Fatalf("jsonld parse: rows=%d err=%v", len(rows), err)
	}
	if rows[0].Fields["title"][0] != "Analyste financier" || rows[0].Fields["city"][0] != "Rabat" {
		t.Fatalf("missing analytical fields: %#v", rows[0].Fields)
	}
	if _, ok := rows[0].Fields["description"]; ok {
		t.Fatal("description persisted")
	}
	if _, ok := rows[0].Fields["company"]; ok {
		t.Fatal("company persisted")
	}
}
