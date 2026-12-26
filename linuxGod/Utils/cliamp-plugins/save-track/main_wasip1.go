package main

import (
	"encoding/json"
	"fmt"
	"strings"

	cliamp "example.org/guest/sdk"
)

const outDir = "/home/devansh/Music"

func main() {}

func init() { cliamp.Handle = handle }

type track struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Path   string `json:"path"`
	Stream bool   `json:"stream"`
}

func (t track) label() string {
	artist, title := t.Artist, t.Title
	if artist == "" {
		artist = "Unknown"
	}
	if title == "" {
		title = "Unknown"
	}
	return artist + " - " + title
}

// running downloads: exec id -> label
var jobs = map[int]string{}

func handle(method string, params json.RawMessage) (any, error) {
	switch method {
	case "key":
		return nil, save()
	case "exec.exit":
		var ev struct {
			ID   int `json:"id"`
			Code int `json:"code"`
		}
		if err := json.Unmarshal(params, &ev); err != nil {
			return nil, err
		}
		label, ok := jobs[ev.ID]
		if !ok {
			return nil, nil // not ours, or the instance restarted
		}
		delete(jobs, ev.ID)
		if ev.Code == 0 {
			msg("Saved: "+label, 8)
		} else {
			msg(fmt.Sprintf("Download failed (exit %d): %s", ev.Code, label), 8)
		}
	}
	return nil, nil
}

func save() error {
	var t track
	if err := cliamp.Call("track.get", map[string]any{}, &t); err != nil || t.Path == "" {
		msg("Save failed: no active track", 5)
		return nil
	}
	if !strings.HasPrefix(t.Path, "http://") && !strings.HasPrefix(t.Path, "https://") {
		msg("Save failed: not a streamed track", 5)
		return nil
	}

	label := t.label()
	msg("Downloading: "+label, 5)

	args := []string{
		"-x",
		"--audio-format", "opus",
		"--audio-quality", "0",
		"--embed-thumbnail",
		"--embed-metadata",
		"--convert-thumbnails", "jpg",
		"--no-playlist",
		"-o", outDir + "/%(artist,uploader)s - %(title)s.%(ext)s",
		"--", t.Path,
	}

	// exec.run: {"binary", "args", "timeout"} -> {"id"} (internal/pluginservice/api.md)
	var res struct {
		ID int `json:"id"`
	}
	err := cliamp.Call("exec.run", map[string]any{
		"binary":  "yt-dlp",
		"args":    args,
		"timeout": 600,
	}, &res)
	if err != nil {
		msg("Could not start yt-dlp: "+err.Error(), 8)
		return nil
	}
	jobs[res.ID] = label
	return nil
}

func msg(text string, seconds int) {
	_ = cliamp.Call("ui.message", map[string]any{"text": text, "seconds": seconds}, nil)
}
