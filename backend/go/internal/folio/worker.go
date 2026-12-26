package folio

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"
)

type Worker struct {
	DB        *sql.DB
	Processor string
}

type task struct {
	job, source string
	slot        time.Time
}

func due(now time.Time) []task {
	now = now.UTC().Truncate(time.Minute)
	var tasks []task
	for _, source := range []struct {
		id             string
		offset, period int
	}{
		{"myjoyonline", 3, 30},
		{"citinewsroom", 9, 30},
		{"peacefm", 15, 30},
		{"graphic", 21, 60},
		{"bft", 27, 60},
		{"fourthestate", 111, 360},
	} {
		if (now.Hour()*60+now.Minute())%source.period == source.offset {
			tasks = append(tasks, task{"ingest:" + source.id, source.id, now})
		}
	}
	for audience, minute := range map[string]int{"kids": 340, "teens": 350, "adults": 360} {
		if now.Hour()*60+now.Minute() == minute {
			tasks = append(tasks, task{"generate:" + audience, "", now})
		}
	}
	if now.Hour() == 3 && now.Minute() == 0 {
		tasks = append(tasks, task{"retention", "", now})
	}
	return tasks
}

// RunOnce runs one stage for the current UTC day without starting the scheduler.
func (w Worker) RunOnce(ctx context.Context, stage string) error {
	slot := time.Now().UTC().Truncate(time.Minute)
	var jobs []task
	switch stage {
	case "ingest":
		rows, err := w.DB.QueryContext(ctx, "select id from folio.sources where enabled order by id")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err = rows.Scan(&id); err != nil {
				return err
			}
			jobs = append(jobs, task{"ingest:" + id, id, slot})
		}
		if err = rows.Err(); err != nil {
			return err
		}
	case "generate":
		for _, audience := range []string{"kids", "teens", "adults"} {
			jobs = append(jobs, task{"generate:" + audience, "", slot})
		}
	default:
		return errors.New("choose ingest or generate for -folio-once")
	}
	var failed []error
	for _, job := range jobs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.Info("running Folio job", "job", job.job)
		if err := w.run(ctx, job); err != nil {
			slog.Error("Folio job failed", "job", job.job, "error", err)
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

func (w Worker) Run(ctx context.Context) error {
	if _, err := w.DB.ExecContext(ctx, "select 1 from folio.job_runs limit 0"); err != nil {
		return err
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	// An earlier fetch can finish after the next edition becomes due.
	next := time.Now().UTC().Truncate(time.Minute)
	for {
		for !next.After(time.Now()) && ctx.Err() == nil {
			for _, t := range due(next) {
				if err := w.run(ctx, t); err != nil {
					slog.Error("Folio job failed", "job", t.job, "error", err)
				}
			}
			next = next.Add(time.Minute)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

type result struct {
	Status   string
	Found    int
	Articles json.RawMessage
	Story    json.RawMessage
	Cache    json.RawMessage
	Lookup   []string
}

// The unique slot is claimed before any outbound request, including paid generation.
func (w Worker) run(ctx context.Context, t task) error {
	var id int64
	err := w.DB.QueryRowContext(ctx, `insert into folio.job_runs(job,scheduled_at,source_id,status)
 values($1,$2,nullif($3,''),'running') on conflict do nothing returning id`, t.job, t.slot, t.source).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		slog.Info("Folio slot already claimed", "job", t.job, "slot", t.slot)
		return nil
	}
	if err != nil {
		return err
	}
	jobCtx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	var output result
	var inserted int64
	switch {
	case t.job == "retention":
		_, err = w.DB.ExecContext(jobCtx, `update folio.articles set body=null where body is not null and published_at<now()-interval '30 days';
 delete from folio.job_runs where started_at<now()-interval '14 days'`)
	case t.source != "":
		output, inserted, err = w.ingest(jobCtx, t.source)
	case strings.HasPrefix(t.job, "generate:"):
		output, inserted, err = w.generate(jobCtx, strings.TrimPrefix(t.job, "generate:"), t.slot.Format(time.DateOnly))
	default:
		err = errors.New("unknown Folio job")
	}
	status := output.Status
	if status == "" {
		status = "ok"
	}
	var failure any
	if err != nil {
		status = "error"
		failure = "job failed, check worker logs"
		if output.Status == "rejected" {
			status = "rejected"
			failure = "validation failed after retry"
		}
	}
	finish, stop := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer stop()
	_, saveErr := w.DB.ExecContext(finish, `update folio.job_runs set status=$2,finished_at=now(),items_found=$3,items_inserted=$4,error=$5 where id=$1`, id, status, output.Found, inserted, failure)
	if saveErr == nil && err == nil {
		slog.Info("Folio job finished", "job", t.job, "status", status, "found", output.Found, "inserted", inserted)
	}
	return errors.Join(err, saveErr)
}

func (w Worker) ingest(ctx context.Context, source string) (result, int64, error) {
	var config json.RawMessage
	err := w.DB.QueryRowContext(ctx, `select to_json(s) from folio.sources s where id=$1 and enabled`, source).Scan(&config)
	if errors.Is(err, sql.ErrNoRows) {
		return result{Status: "skipped"}, 0, nil
	}
	if err != nil {
		return result{}, 0, err
	}
	output, err := w.process(ctx, map[string]any{"source": config})
	if err != nil {
		_, updateErr := w.DB.ExecContext(ctx, `update folio.sources set last_fetched_at=now(),last_status='error',
 consecutive_failures=consecutive_failures+1,enabled=consecutive_failures+1<10 where id=$1`, source)
		return output, 0, errors.Join(err, updateErr)
	}
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return output, 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `insert into folio.articles(source_id,url,url_hash,title,summary,body,author,section,syndicated_from,published_at)
 select $1,url,url_hash,title,summary,body,author,section,syndicated_from,published_at
 from jsonb_populate_recordset(null::folio.articles,$2) on conflict(url_hash) do nothing`, source, output.Articles)
	if err != nil {
		return output, 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return output, 0, err
	}
	_, err = tx.ExecContext(ctx, `update folio.sources set http_cache=http_cache || $2::jsonb,last_fetched_at=now(),last_status='ok',consecutive_failures=0 where id=$1`, source, output.Cache)
	if err != nil {
		return output, 0, err
	}
	return output, n, tx.Commit()
}

func (w Worker) generate(ctx context.Context, audience, date string) (result, int64, error) {
	var articles json.RawMessage
	err := w.DB.QueryRowContext(ctx, `select coalesce(json_agg(input order by published_at desc,id),'[]') from (
 select a.id,a.title,a.summary,a.section,a.source_id,s.name as source_name,a.published_at
 from folio.articles a join folio.sources s on s.id=a.source_id
 where a.published_at between least(now(),($1::date+1)::timestamp at time zone 'UTC')-interval '24 hours'
 and least(now(),($1::date+1)::timestamp at time zone 'UTC')
 order by a.published_at desc,a.id limit 500) input
 having not exists(select 1 from folio.daily_stories where story_date=$1 and audience=$2)`, date, audience).Scan(&articles)
	if errors.Is(err, sql.ErrNoRows) {
		return result{Status: "skipped"}, 0, nil
	}
	if err != nil {
		return result{}, 0, err
	}
	output, err := w.process(ctx, map[string]any{"articles": articles, "date": date, "audience": audience})
	if err != nil || output.Status == "skipped" {
		return output, 0, err
	}
	if output.Status == "rejected" {
		return output, 0, errors.New("edition rejected after retry")
	}
	if output.Status != "ok" || len(output.Story) == 0 {
		return output, 0, errors.New("missing edition")
	}
	res, err := w.DB.ExecContext(ctx, `insert into folio.daily_stories(story_date,audience,title,body,themes,source_article_ids,source_names,word_count,reading_minutes,model,prompt_version,token_usage)
 select $1,$2,title,body,themes,source_article_ids,source_names,word_count,reading_minutes,model,prompt_version,token_usage
 from jsonb_populate_record(null::folio.daily_stories,$3) on conflict do nothing`, date, audience, output.Story)
	if err != nil {
		return output, 0, err
	}
	n, err := res.RowsAffected()
	return output, n, err
}
