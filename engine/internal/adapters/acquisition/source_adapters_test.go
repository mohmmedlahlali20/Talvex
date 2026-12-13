package acquisition

import "testing"

func TestSourceAdaptersExtractAnalyticalFieldsOnly(t *testing.T) {
	html := []byte(`<article data-id="/offre/478"><h2 data-field="job-title">Data Analyst</h2><span data-field="city">Casablanca</span><span data-field="sector">Technologie</span><span data-field="contract">CDI</span><span data-field="skills">SQL, Python</span><div data-field="company">Acme</div><p data-field="description">Call +212 600 000 000</p></article>`)
	for _, code := range []string{"SRC-02", "SRC-09", "SRC-10", "SRC-11"} {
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
		if rows[0].Fields["title"][0] != "Data Analyst" || rows[0].Fields["city"][0] != "Casablanca" {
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
