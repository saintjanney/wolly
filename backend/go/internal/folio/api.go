package folio

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
)

//go:embed schema.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	return product.Schema(ctx, db, "folio.v1", schema)
}

type Summary struct {
	StoryDate      string   `json:"storyDate"`
	Audience       string   `json:"audience"`
	Title          string   `json:"title"`
	Themes         []string `json:"themes"`
	ReadingMinutes int      `json:"readingMinutes"`
	LikeCount      int      `json:"likeCount"`
}

type Story struct {
	Summary
	Body        string   `json:"body"`
	SourceNames []string `json:"sourceNames"`
	WordCount   int      `json:"wordCount"`
}

func (s *Service) unavailable() error {
	if s == nil {
		return product.Fail(503, "service_unavailable", "Folio is disabled.")
	}
	return nil
}

type Service struct{ DB *sql.DB }

func Mount(mux *http.ServeMux, s *Service) {
	mux.HandleFunc("GET /api/v1/folio/stories", product.Wrap(s.stories))
	mux.HandleFunc("GET /api/v1/folio/archive", product.Wrap(s.archive))
	mux.HandleFunc("POST /api/v1/folio/likes", product.Wrap(s.like))
}

func (s *Service) stories(w http.ResponseWriter, r *http.Request) error {
	date := r.URL.Query().Get("date")
	if date != "" && !validDate(date) {
		return product.Fail(400, "invalid_date", "Use YYYY-MM-DD.")
	}
	return s.list(w, r, false, `select story_date::text,audience,title,to_json(themes),reading_minutes,like_count,body,to_json(source_names),word_count
 from folio.daily_stories where story_date=coalesce(nullif($1,'')::date,(select max(story_date) from folio.daily_stories where story_date <= (now() at time zone 'UTC')::date))
 and story_date <= (now() at time zone 'UTC')::date order by audience`, date)
}

func (s *Service) archive(w http.ResponseWriter, r *http.Request) error {
	return s.list(w, r, true, `select story_date::text,audience,title,to_json(themes),reading_minutes,like_count
 from folio.daily_stories where story_date <= (now() at time zone 'UTC')::date order by story_date desc,audience limit 400`)
}

func (s *Service) list(w http.ResponseWriter, r *http.Request, archive bool, query string, args ...any) error {
	if err := s.unavailable(); err != nil {
		return err
	}
	rows, err := s.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	stories := []Story{}
	summaries := []Summary{}
	for rows.Next() {
		var story Story
		var themes, names []byte
		fields := []any{&story.StoryDate, &story.Audience, &story.Title, &themes, &story.ReadingMinutes, &story.LikeCount}
		if !archive {
			fields = append(fields, &story.Body, &names, &story.WordCount)
		}
		if err = rows.Scan(fields...); err != nil {
			return err
		}
		if err = json.Unmarshal(themes, &story.Themes); err != nil {
			return err
		}
		if archive {
			summaries = append(summaries, story.Summary)
			continue
		}
		if err = json.Unmarshal(names, &story.SourceNames); err != nil {
			return err
		}
		stories = append(stories, story)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if archive {
		product.JSON(w, summaries)
	} else {
		product.JSON(w, stories)
	}
	return nil
}

var visitorPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{8,64}$`)

func validDate(date string) bool {
	_, err := time.Parse(time.DateOnly, date)
	return err == nil
}

func (s *Service) like(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		StoryDate string `json:"storyDate"`
		Audience  string `json:"audience"`
		Visitor   string `json:"visitor"`
	}
	if err := product.Decode(w, r, &req); err != nil {
		return err
	}
	if !validDate(req.StoryDate) || (req.Audience != "kids" && req.Audience != "teens" && req.Audience != "adults") || !visitorPattern.MatchString(req.Visitor) {
		return product.Fail(400, "invalid_request", "Invalid story or visitor.")
	}
	if err := s.unavailable(); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	err = tx.QueryRowContext(r.Context(), `select like_count from folio.daily_stories where story_date=$1 and audience=$2
 and story_date > (now() at time zone 'UTC')::date-90 and story_date <= (now() at time zone 'UTC')::date for update`, req.StoryDate, req.Audience).Scan(&count)
	if errors.Is(err, sql.ErrNoRows) {
		return product.Fail(404, "not_found", "This edition is unavailable for likes.")
	}
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(r.Context(), `insert into folio.story_likes(story_date,audience,visitor) values($1,$2,$3) on conflict do nothing`, req.StoryDate, req.Audience, req.Visitor)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		err = tx.QueryRowContext(r.Context(), `update folio.daily_stories set like_count=like_count+1 where story_date=$1 and audience=$2 returning like_count`, req.StoryDate, req.Audience).Scan(&count)
		if err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	product.JSON(w, map[string]int{"likeCount": count})
	return nil
}
