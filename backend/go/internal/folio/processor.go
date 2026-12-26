package folio

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
)

// The processor gets only provider configuration and the current job's input.
// An ingestion job asks which URLs already exist before fetching article pages.
func (w Worker) process(ctx context.Context, input map[string]any) (result, error) {
	cmd := exec.CommandContext(ctx, "node", w.Processor)
	cmd.Env = []string{}
	keys := []string{"PATH", "FOLIO_USER_AGENT"}
	if input["source"] == nil {
		keys = append(keys, "GROQ_API_KEY", "GROQ_MODEL", "CLOUDFLARE_AI_TOKEN", "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_MODEL")
	}
	for _, key := range keys {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return result{}, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return result{}, err
	}
	if err = cmd.Start(); err != nil {
		return result{}, err
	}
	defer func() {
		in.Close()
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	write := json.NewEncoder(in)
	read := json.NewDecoder(out)
	if err = write.Encode(input); err != nil {
		return result{}, err
	}
	var response result
	if err = read.Decode(&response); err != nil {
		return result{}, errors.New("Folio processor did not return a response")
	}
	if response.Status == "error" {
		return result{}, errors.New("Folio processor failed")
	}
	if input["source"] != nil {
		if response.Lookup == nil {
			return result{}, errors.New("missing article lookup")
		}
		hashes, err := json.Marshal(response.Lookup)
		if err != nil {
			return result{}, err
		}
		var known json.RawMessage
		if err = w.DB.QueryRowContext(ctx, `select coalesce(json_agg(url_hash),'[]') from folio.articles where url_hash in (select jsonb_array_elements_text($1))`, hashes).Scan(&known); err != nil {
			return result{}, err
		}
		if err = write.Encode(known); err != nil {
			return result{}, err
		}
		response = result{}
		if err = read.Decode(&response); err != nil {
			return result{}, errors.New("source processing failed")
		}
	}
	in.Close()
	if response.Status == "error" {
		return result{}, errors.New("source enrichment failed")
	}
	if err = cmd.Wait(); err != nil {
		return result{}, err
	}
	return response, nil
}
