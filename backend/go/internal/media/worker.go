package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"time"
)

type boundedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > b.limit {
		return 0, errors.New("converter output limit exceeded")
	}
	return b.Buffer.Write(p)
}

// Run claims jobs using SKIP LOCKED. A lease token fences stale workers after recovery.
func (s Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return nil
		}
		worked, e := s.WorkOne(ctx)
		if e != nil {
			slog.Error("media worker", "error", e)
		}
		if worked {
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
func (s Service) WorkOne(ctx context.Context) (bool, error) {
	if e := s.recoverExhausted(ctx); e != nil {
		return false, e
	}
	token := product.ID()
	var id, owner, source string
	var input []byte
	e := s.DB.QueryRowContext(ctx, `UPDATE media.jobs SET status='processing',attempts=attempts+1,lease_token=$1,lease_until=now()+interval '4 minutes' WHERE id=(SELECT id FROM media.jobs WHERE (status='queued' AND available_at<=now()) OR (status='processing' AND lease_until<now() AND attempts<3) ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING id,owner_id,source_id,input`, token).Scan(&id, &owner, &source, &input)
	if e == sql.ErrNoRows {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	a, e := s.Asset(ctx, source, owner)
	if e != nil {
		return true, e
	}
	var in Input
	if e = json.Unmarshal(input, &in); e != nil {
		return true, e
	}
	request := struct {
		Input
		Filename string `json:"filename"`
		Data     []byte `json:"data"`
	}{in, a.Filename, a.Data}
	b, _ := json.Marshal(request)
	jobctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	cmd := exec.CommandContext(jobctx, "node", "--max-old-space-size=768", s.Converter)
	cmd.Env = converterEnvironment()
	cmd.Stdin = bytes.NewReader(b)
	out := &boundedBuffer{limit: 150 << 20}
	stderr := &boundedBuffer{limit: 8192}
	cmd.Stdout = out
	cmd.Stderr = stderr
	e = cmd.Run()
	var result struct {
		Audio     []byte `json:"audio"`
		AudioMIME string `json:"audioMime"`
		PDF       []byte `json:"pdf"`
		EPUB      []byte `json:"epub"`
		Report    Report `json:"report"`
		Error     string `json:"error"`
	}
	if e == nil {
		e = json.Unmarshal(out.Bytes(), &result)
	}
	valid := len(result.PDF) > 0 && result.Report.PageCount > 0 && len(result.Audio) == 0
	if in.ContentType == "audiobook" {
		valid = len(result.Audio) > 0 && len(result.Audio) <= 50<<20 && result.Report.DurationSeconds > 0 && result.Report.DurationSeconds <= 86400 && (result.AudioMIME == "audio/mpeg" || result.AudioMIME == "audio/mp4") && len(result.PDF) == 0 && len(result.EPUB) == 0
	}
	if e == nil && !valid {
		e = errors.New("invalid conversion output")
	}
	if e != nil {
		message := "Processing could not finish. Retry the upload or contact support."
		if result.Error != "" && len(result.Error) < 1000 {
			message = result.Error
		}
		_, dbErr := s.DB.ExecContext(ctx, `UPDATE media.jobs SET status=CASE WHEN attempts<3 AND $4='' THEN 'queued' ELSE 'failed' END,error=$3,available_at=now()+interval '10 seconds',lease_until=NULL WHERE id=$1 AND lease_token=$2`, id, token, message, result.Error)
		return true, dbErr
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return true, e
	}
	defer tx.Rollback()
	var active bool
	e = tx.QueryRowContext(ctx, `SELECT lease_token=$2 AND status='processing' FROM media.jobs WHERE id=$1 FOR UPDATE`, id, token).Scan(&active)
	if e != nil || !active {
		return true, e
	}
	save := func(data []byte, mime, name string) (string, error) {
		if len(data) == 0 {
			return "", nil
		}
		aid := product.ID()
		_, err := tx.ExecContext(ctx, `INSERT INTO media.assets(id,owner_id,kind,filename,mime,sha256,data) VALUES($1,$2,'release',$3,$4,$5,$6)`, aid, owner, name, mime, fmt.Sprintf("%x", sha256.Sum256(data)), data)
		return aid, err
	}
	pdf, e := save(result.PDF, "application/pdf", "book.pdf")
	if e != nil {
		return true, e
	}
	epub, e := save(result.EPUB, "application/epub+zip", "book.epub")
	if e != nil {
		return true, e
	}
	audio, e := save(result.Audio, result.AudioMIME, "book.audio")
	if e != nil {
		return true, e
	}
	report, _ := json.Marshal(result.Report)
	_, e = tx.ExecContext(ctx, `UPDATE media.jobs SET status='ready',pdf_id=NULLIF($3,''),epub_id=NULLIF($4,''),report=$5,audio_id=NULLIF($6,''),error='',lease_until=NULL WHERE id=$1 AND lease_token=$2`, id, token, pdf, epub, report, audio)
	if e != nil {
		return true, e
	}
	return true, tx.Commit()
}

// Keep process I/O bounded; the worker never accepts executable paths from requests.
var _ io.Writer = (*boundedBuffer)(nil)

func (s Service) recoverExhausted(ctx context.Context) error {
	_, e := s.DB.ExecContext(ctx, `UPDATE media.jobs SET status='failed',error='Processing was interrupted repeatedly. Please upload the manuscript again.',lease_until=NULL WHERE status='processing' AND lease_until<now() AND attempts>=3`)
	return e
}

// Parser subprocesses receive no database, authentication or mail credentials.
func converterEnvironment() []string {
	env := []string{}
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "LANG", "LC_ALL", "TZ", "SystemRoot", "PUPPETEER_EXECUTABLE_PATH", "PUPPETEER_CACHE_DIR"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}
