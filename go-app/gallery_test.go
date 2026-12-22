package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/valyala/fasthttp"
)

func newGalleryTestHandler(t *testing.T) *Handler {
	t.Helper()
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &Config{DataDir: dataDir, OutboundConcurrency: 4, CacheWriteConcurrency: 1, ProxyConcurrency: 1, Concurrency: 4}
	db, err := NewDatabase(cfg.DataDir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	h := NewHandler(cfg, db, NewCacheManager(t.TempDir(), db, 0.01))
	t.Cleanup(func() { h.Close() })
	return h
}

func galleryGet(h *Handler, uri string) *fasthttp.RequestCtx {
	var ctx fasthttp.RequestCtx
	var req fasthttp.Request
	req.Header.SetMethod("GET")
	req.SetRequestURI(uri)
	ctx.Init(&req, nil, nil)
	h.ServeHTTP(&ctx)
	return &ctx
}

func TestTemplatesGalleryPage(t *testing.T) {
	h := newGalleryTestHandler(t)
	ctx := galleryGet(h, "/templates")
	body := string(ctx.Response.Body())
	if ctx.Response.StatusCode() != 200 {
		t.Fatalf("status %d", ctx.Response.StatusCode())
	}
	for _, want := range []string{`<link rel="canonical" href="https://webfiddle.net/templates">`, `"@type":"CollectionPage"`, "https://sitesim.net/", "Embed this starter"} {
		if !strings.Contains(body, want) {
			t.Fatalf("templates page missing %q", want)
		}
	}
	if len(starterTemplates) != 4 {
		t.Fatalf("want 4 starters, got %d", len(starterTemplates))
	}
	for _, tpl := range starterTemplates {
		if !strings.Contains(body, `href="`+tpl.editorPath()+`"`) || !strings.Contains(body, tpl.resultPath()) {
			t.Fatalf("templates page missing links for %s", tpl.ID)
		}
		if strings.Contains(tpl.ID, "-") || tpl.StartURL != starterHost {
			t.Fatalf("bad template %s", tpl.ID)
		}
	}
}

func TestTemplateEditorAndStarterPage(t *testing.T) {
	h := newGalleryTestHandler(t)
	tpl := starterTemplates[1]
	ctx := galleryGet(h, tpl.editorPath())
	body := string(ctx.Response.Body())
	if ctx.Response.StatusCode() != 200 || !strings.Contains(body, "<title>"+tpl.Title+" - WebFiddle</title>") {
		t.Fatalf("editor page status %d title missing", ctx.Response.StatusCode())
	}
	if !strings.Contains(body, `<link rel="canonical" href="https://webfiddle.net`+tpl.editorPath()+`">`) {
		t.Fatal("editor page canonical wrong")
	}
	if !strings.Contains(body, `"id":"`+tpl.ID+`"`) {
		t.Fatal("editor page missing saved fiddle JSON")
	}

	ctx = galleryGet(h, "/Canvas%20game%20starter-"+tpl.ID+"/"+starterHost)
	body = string(ctx.Response.Body())
	if ctx.Response.StatusCode() != 200 || !strings.Contains(body, `<main id="app"></main>`) || !strings.Contains(body, "Star Catcher") {
		t.Fatalf("starter page wrong: %d %.200s", ctx.Response.StatusCode(), body)
	}
	if string(ctx.Response.Header.Peek("X-Robots-Tag")) != "noindex" {
		t.Fatal("starter page should be noindex")
	}

	saved := &Fiddle{ID: "fork01", Title: "my fork", StartURL: starterHost, Script: "document.title='forked'", Style: "body{color:red}"}
	if err := h.db.SaveFiddle(saved); err != nil {
		t.Fatal(err)
	}
	body = string(galleryGet(h, "/my fork-fork01/"+starterHost).Response.Body())
	if !strings.Contains(body, "document.title='forked'") || !strings.Contains(body, "body{color:red}") {
		t.Fatal("forked fiddle code not injected into starter page")
	}
}

func TestRemixStartURL(t *testing.T) {
	cases := map[string]string{
		"https://sitesim.net/Snake-abc/snake.com": "sitesim.net/Snake-abc/snake.com",
		"example.com":                             "example.com",
		"javascript:alert(1)":                     "",
		"http://127.0.0.1/x":                      "",
		"http://localhost/":                       "",
	}
	for in, want := range cases {
		if got := sanitizeStartURL(in); got != want {
			t.Fatalf("sanitizeStartURL(%q) = %q, want %q", in, got, want)
		}
	}
	h := newGalleryTestHandler(t)
	ctx := galleryGet(h, "/?start_url=https%3A%2F%2Fsitesim.net%2FSnake-abc%2Fsnake.com")
	body := string(ctx.Response.Body())
	if ctx.Response.StatusCode() != 200 || !strings.Contains(body, `"start_url":"sitesim.net/Snake-abc/snake.com"`) {
		t.Fatalf("remix page wrong: %d", ctx.Response.StatusCode())
	}
	if !strings.Contains(body, `<link rel="canonical" href="https://webfiddle.net/">`) {
		t.Fatal("remix page canonical should be the home page")
	}
}

func TestSitemapListsTemplates(t *testing.T) {
	h := newGalleryTestHandler(t)
	body := string(galleryGet(h, "/sitemap.xml").Response.Body())
	if !strings.Contains(body, "https://webfiddle.net/templates") {
		t.Fatal("sitemap missing /templates")
	}
	for _, tpl := range starterTemplates {
		if !strings.Contains(body, "https://webfiddle.net"+tpl.editorPath()) {
			t.Fatalf("sitemap missing %s", tpl.editorPath())
		}
	}
}

func TestCreateFiddlePost(t *testing.T) {
	h := newGalleryTestHandler(t)
	big := strings.Repeat("x", 20000)
	var ctx fasthttp.RequestCtx
	var req fasthttp.Request
	req.Header.SetMethod("POST")
	req.Header.SetContentType("application/x-www-form-urlencoded")
	req.SetRequestURI("/createfiddle")
	args := fasthttp.AcquireArgs()
	args.Set("id", "post01")
	args.Set("title", "big")
	args.Set("start_url", starterHost)
	args.Set("script", "//"+big)
	req.SetBody(args.QueryString())
	ctx.Init(&req, nil, nil)
	h.ServeHTTP(&ctx)
	if string(ctx.Response.Body()) != "success" {
		t.Fatalf("POST save failed: %d %s", ctx.Response.StatusCode(), ctx.Response.Body())
	}
	if f := h.db.GetFiddleByID("post01"); f == nil || len(f.Script) != 20002 {
		t.Fatal("POSTed fiddle not stored")
	}
}
