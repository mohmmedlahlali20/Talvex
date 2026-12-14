package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/acquisition"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/duckdb"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/objectstorage"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/postgres"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/sources"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

const stream = "fixture-v1"

type ingestionOptions struct {
	source                     string
	workers, retries, maxPages int
	timeout                    time.Duration
}

type minimizationMetrics struct {
	Provider            string         `json:"provider"`
	StrippedFieldsTotal int            `json:"stripped_fields_total"`
	PIIRedactionsTotal  int            `json:"pii_redactions_total"`
	PrivacyValidated    int            `json:"privacy_validated"`
	PrivacyRejected     int            `json:"privacy_rejected"`
	StrippedByField     map[string]int `json:"stripped_by_field,omitempty"`
}

type dedupMetrics struct {
	Unique                   int `json:"unique"`
	ExactDuplicates          int `json:"exact_duplicates"`
	UncertainSemanticMatches int `json:"uncertain_semantic_matches"`
}

type metrics struct {
	States           map[string]map[domain.State]int `json:"field_states,omitempty"`
	ArtifactBytes    int                             `json:"artifact_bytes,omitempty"`
	Total            int                             `json:"total"`
	Valid            int                             `json:"valid"`
	Invalid          int                             `json:"invalid"`
	Duplicates       int                             `json:"duplicates"`
	ProcessingErrors int                             `json:"processing_errors"`
	Complete         map[string]int                  `json:"field_completeness"`
	Minimization     *minimizationMetrics            `json:"minimization,omitempty"`
	Dedup            *dedupMetrics                   `json:"dedup,omitempty"`
}

type result struct {
	jobs                 []domain.NormalizedJobPosting
	metrics              metrics
	artifact, quarantine string
	issues               []postgres.Issue
	providerUsage        []ports.UsageSnapshot
}

func runFixtures(ctx context.Context, name string, cfg config, options ingestionOptions, logger *slog.Logger) int {
	objects, err := objectstorage.Open(ctx, cfg.storage)
	if err != nil {
		logger.Error("storage_configuration_failed")
		return 1
	}
	phase := "collect"
	if name == "processor" {
		phase = "process"
	}

	jobs := make(chan string, 12)
	codes := []string{}
	if options.source == "all" {
		codes, err = postgres.RegisteredSources(ctx, cfg.databaseURL)
		if err != nil {
			logger.Error("source_registry_lookup_failed", "error", err)
			return 1
		}
	}
	if options.source == "TST01" {
		codes = append(codes, "TST01")
	}
	if options.source == "WADIFA" {
		codes = []string{"WADIFA"}
	}
	for i := 1; i <= 12 && options.source != "all"; i++ {
		codes = append(codes, fmt.Sprintf("SRC-%02d", i))
	}
	for _, code := range codes {
		if options.source == "all" || options.source == code {
			if options.source == "all" && cfg.mode == "live" && cfg.sources[code] == "" {
				logger.Warn("source_collection_skipped", "source", code, "status", "missing_endpoint_configuration")
				continue
			}
			jobs <- code
		}
	}
	close(jobs)
	if len(jobs) == 0 {
		logger.Error("invalid_fixture_source")
		return 2
	}
	outcomes := make(chan error, 12)
	var workers sync.WaitGroup
	for range min(options.workers, len(jobs)) {
		workers.Go(func() {
			for code := range jobs {
				if ctx.Err() != nil {
					return
				}
				jobLogger := logger.With("source", code, "phase", phase)
				err := runSource(ctx, cfg, options, objects, phase, code, jobLogger)
				if err != nil {
					jobLogger.Error("fixture_run_failed", "reason", err.Error())
				}
				outcomes <- err
			}
		})
	}
	workers.Wait()
	close(outcomes)
	exitCode := 0
	for err := range outcomes {
		if err != nil {
			exitCode = 1
		}
	}
	if ctx.Err() != nil {
		return 1
	}
	return exitCode
}

var errPaused = errors.New("checkpoint_saved")

func runSource(parent context.Context, cfg config, options ingestionOptions, objects *objectstorage.Objects, phase, source string, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(parent, options.timeout)
	defer cancel()
	runStream := stream
	if cfg.mode == "live" {
		runStream = strings.ToLower(source) + "-v1"
	}
	run, err := postgres.BeginRun(ctx, cfg.databaseURL, source, runStream, phase)
	if err != nil {
		return errors.New("run_start_failed_or_source_busy")
	}
	out := result{}
	status := "completed"
	if phase == "collect" {
		var adapter ports.SourceAdapter
		var openErr error
		if cfg.mode == "live" && cfg.sources[source] != "" {
			persistedEligible, eligibilityErr := postgres.SourceEligible(ctx, cfg.databaseURL, source)
			if eligibilityErr != nil {
				openErr = errors.New("source_eligibility_lookup_failed")
			} else if !persistedEligible {
				openErr = errors.New("source_not_eligible")
			}
			if openErr == nil {
				parser, ok := acquisition.AdapterFor(source)
				if !ok {
					openErr = errors.New("source_adapter_unavailable")
				} else {
					acq := acquisition.LoadConfigFromEnv()
					policy := ports.SourcePolicy{SourceCode: source, Enabled: persistedEligible, AssessmentStatus: os.Getenv("TALVEX_SOURCE_" + source + "_STATUS")}
					provider := ports.AcquisitionProvider(acquisition.NewDirectHTTPProvider(acq.HTTP, nil))
					if strings.EqualFold(os.Getenv("TALVEX_SOURCE_"+source+"_METHOD"), "cloudflare") {
						provider = acquisition.NewCloudflareBrowserProvider(acq.Cloudflare, nil)
					} else if source == "SRC-08" {
						provider = acquisition.NewRSSProvider(acq.RSS, nil)
					}
					adapter, openErr = acquisition.NewNetworkAdapter(provider, parser, policy, cfg.sources[source])
				}
			}
		} else if cfg.mode == "fixture" || cfg.mode == "" {
			adapter, openErr = sources.NewFixture(source)
		} else {
			openErr = errors.New("live_source_endpoint_missing")
		}
		if openErr != nil {
			err = openErr
		} else {
			err = collect(ctx, run, objects, adapter, source, options, &out, cfg.mode == "live")
		}
	} else {
		err = process(ctx, run, objects, source, options, &out)
	}
	if err != nil {
		status = "failed"
		if errors.Is(err, errPaused) || ctx.Err() != nil {
			status = "interrupted"
		}
		if !errors.Is(err, errPaused) {
			out.metrics.ProcessingErrors++
		}
		out.issues = append(out.issues, postgres.Issue{Reason: err.Error()})
	}
	finishCtx, stop := context.WithTimeout(context.WithoutCancel(parent), 5*time.Second)
	defer stop()
	defer run.Close(finishCtx)
	if finishErr := run.Finish(finishCtx, status, out.metrics, out.artifact, out.quarantine, out.issues, out.jobs, out.providerUsage); finishErr != nil {
		return errors.New("run_finalize_failed")
	}
	logger.Info("fixture run recorded", "status", status, "metrics", out.metrics, "artifact", out.artifact, "quarantine", out.quarantine)
	if errors.Is(err, errPaused) {
		return nil
	}
	return err
}

func collect(ctx context.Context, run *postgres.Run, objects *objectstorage.Objects, adapter ports.SourceAdapter, source string, opts ingestionOptions, out *result, live bool) error {
	cp, err := run.Checkpoint(ctx)
	if err != nil {
		return errors.New("checkpoint_read_failed")
	}
	usage := ports.UsageSnapshot{Provider: "fixture"}
	minStats := &minimizationMetrics{Provider: "fixture", StrippedByField: make(map[string]int)}
	for pageCount := 0; !cp.Done; pageCount++ {
		if opts.maxPages > 0 && pageCount == opts.maxPages {
			out.providerUsage = []ports.UsageSnapshot{usage}
			return errPaused
		}
		var page ports.Page
		if err := retry(ctx, opts.retries, func() error {
			var err error
			page, err = adapter.Discover(ctx, cp.Cursor)
			return err
		}); err != nil {
			usage.Failed++
			out.providerUsage = []ports.UsageSnapshot{usage}
			if live {
				return errors.New("live_discovery_failed")
			}
			return errors.New("fixture_discovery_failed")
		}
		if !page.Done && page.NextCheckpoint == cp.Cursor {
			out.providerUsage = []ports.UsageSnapshot{usage}
			return errors.New("checkpoint_did_not_advance")
		}
		var postings []postgres.Posting
		seen := make(map[string]bool)
		current := out.metrics
		current.Minimization = minStats
		for _, ref := range page.References {
			usage.Requests++
			var payload []byte
			if err := retry(ctx, opts.retries, func() error {
				var err error
				payload, err = adapter.Retrieve(ctx, ref)
				return err
			}); err != nil {
				usage.Failed++
				out.providerUsage = []ports.UsageSnapshot{usage}
				if live {
					return errors.New("live_retrieval_failed")
				}
				return errors.New("fixture_retrieval_failed")
			}
			usage.Succeeded++
			raw := adapter.Parse(ref, payload)
			// Discard raw payload immediately after transient minimization.
			payload = nil
			minStats.StrippedFieldsTotal += len(raw.Minimization.StrippedFields)
			minStats.PIIRedactionsTotal += raw.Minimization.PIIRedactions
			for _, field := range raw.Minimization.StrippedFields {
				minStats.StrippedByField[field]++
			}
			data, err := json.Marshal(raw)
			if err != nil {
				return errors.New("bronze_encode_failed")
			}
			hash := domain.Hash(data)
			exists, err := run.Exists(ctx, raw.ID, hash)
			if err != nil {
				out.providerUsage = []ports.UsageSnapshot{usage}
				return errors.New("posting_lookup_failed")
			}
			current.Total++
			if exists || seen[raw.ID] {
				current.Duplicates++
				cp.Duplicates++
				continue
			}
			seen[raw.ID] = true
			key := "v1/" + run.Stream() + "/" + source + "/" + hash + ".json"
			if err := retry(ctx, opts.retries, func() error {
				return objects.Put(ctx, "market-bronze", key, "application/json", data)
			}); err != nil {
				return errors.New("bronze_write_failed")
			}
			postings = append(postings, postgres.Posting{ID: raw.ID, Key: key, Hash: hash})
		}
		cp.Cursor, cp.Done = page.NextCheckpoint, page.Done
		if err := run.CommitPage(ctx, cp, postings, current); err != nil {
			out.providerUsage = []ports.UsageSnapshot{usage}
			return errors.New("page_commit_failed")
		}
		out.metrics = current
	}
	out.providerUsage = []ports.UsageSnapshot{usage}
	return nil
}

func process(ctx context.Context, run *postgres.Run, objects *objectstorage.Objects, source string, opts ingestionOptions, out *result) error {
	cp, err := run.Checkpoint(ctx)
	if err != nil {
		return errors.New("checkpoint_read_failed")
	}
	if !cp.Done {
		return errors.New("collection_incomplete")
	}
	postings, err := run.Postings(ctx)
	if err != nil {
		return errors.New("postings_read_failed")
	}
	exactKnown, semanticKnown, err := run.KnownFingerprints(ctx)
	if err != nil {
		return errors.New("fingerprints_read_failed")
	}
	seenTransient := make(map[string]bool)
	seenExact := make(map[string]bool)
	seenSemantic := make(map[string]bool)

	minStats := &minimizationMetrics{Provider: "fixture", StrippedByField: make(map[string]int)}
	dedupStats := &dedupMetrics{}
	out.metrics = metrics{
		Total:        len(postings) + cp.Duplicates,
		Duplicates:   cp.Duplicates,
		Complete:     make(map[string]int),
		States:       make(map[string]map[domain.State]int),
		Minimization: minStats,
		Dedup:        dedupStats,
	}
	jobs := make([]domain.NormalizedJobPosting, 0, len(postings))
	for _, posting := range postings {
		var data []byte
		if err := retry(ctx, opts.retries, func() error {
			var readErr error
			data, readErr = objects.Get(ctx, "market-bronze", posting.Key, posting.Hash)
			return readErr
		}); err != nil {
			return errors.New("bronze_read_or_integrity_failed")
		}
		raw, err := domain.DecodeRaw(data)
		if err != nil || raw.ID != posting.ID || raw.Source != source {
			out.reject(posting.ID, "invalid_bronze_contract")
			continue
		}
		minStats.StrippedFieldsTotal += len(raw.Minimization.StrippedFields)
		minStats.PIIRedactionsTotal += raw.Minimization.PIIRedactions
		for _, field := range raw.Minimization.StrippedFields {
			minStats.StrippedByField[field]++
		}
		if raw.Minimization.Provider != "" {
			minStats.Provider = raw.Minimization.Provider
		}
		job, err := domain.Normalize(raw, posting.CollectedAt)
		if err != nil {
			if strings.HasPrefix(err.Error(), "privacy_violation_") {
				minStats.PrivacyRejected++
			}
			out.reject(posting.ID, err.Error())
			continue
		}
		minStats.PrivacyValidated++
		// Identical analytical attributes alone never prove two distinct vacancies are duplicates;
		// only a matching transient content hash within the same source/batch establishes an exact duplicate.
		transientHash := raw.Minimization.TransientContentHash
		if transientHash != "" && seenTransient[transientHash] {
			job.DedupStatus = domain.DedupExactDuplicate
			dedupStats.ExactDuplicates++
		} else if exactKnown[job.ContentFingerprint] || seenExact[job.ContentFingerprint] ||
			semanticKnown[job.SemanticSignature] || seenSemantic[job.SemanticSignature] {
			job.DedupStatus = domain.DedupUncertainSemantic
			dedupStats.UncertainSemanticMatches++
		} else {
			job.DedupStatus = domain.DedupUnique
			dedupStats.Unique++
		}
		if transientHash != "" {
			seenTransient[transientHash] = true
		}
		seenExact[job.ContentFingerprint] = true
		seenSemantic[job.SemanticSignature] = true

		jobs = append(jobs, job)
		out.metrics.Valid++
		for field, provenance := range job.Provenance {
			out.metrics.Complete[field] += 0
			if out.metrics.States[field] == nil {
				out.metrics.States[field] = make(map[domain.State]int)
			}
			out.metrics.States[field][provenance.State]++
			if provenance.State == domain.Observed || provenance.State == domain.Inferred {
				out.metrics.Complete[field]++
			}
		}
	}
	parquet, err := duckdb.WriteSilver(ctx, jobs)
	if err != nil {
		return errors.New("silver_parquet_failed")
	}
	silverKey := "v1/" + run.Stream() + "/" + source + "/" + domain.Hash(parquet) + ".parquet"
	if err := retry(ctx, opts.retries, func() error {
		return objects.Put(ctx, "market-silver", silverKey, "application/vnd.apache.parquet", parquet)
	}); err != nil {
		return errors.New("silver_write_failed")
	}
	if len(out.issues) > 0 {
		quarantine, err := json.Marshal(out.issues)
		if err != nil {
			return errors.New("quarantine_encode_failed")
		}
		key := "v1/quarantine/" + run.Stream() + "/" + source + "/" + domain.Hash(quarantine) + ".json"
		if err := retry(ctx, opts.retries, func() error {
			return objects.Put(ctx, "market-silver", key, "application/json", quarantine)
		}); err != nil {
			return errors.New("quarantine_write_failed")
		}
		out.quarantine = key
	}
	out.artifact = silverKey
	out.metrics.ArtifactBytes = len(parquet)
	out.jobs = jobs
	return nil
}

func (out *result) reject(id, reason string) {
	out.metrics.Invalid++
	safeID, _ := domain.ScrubPII(id)
	out.issues = append(out.issues, postgres.Issue{ID: safeID, Reason: reason})
}

func retry(ctx context.Context, retries int, operation func() error) error {
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := operation()
		if err == nil || attempt == retries {
			return err
		}
		timer := time.NewTimer(time.Duration(1<<attempt) * 100 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
