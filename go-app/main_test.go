package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/valyala/fasthttp"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	dir := t.TempDir()
	db, err := NewDatabase(dir)
	if err != nil {
		t.Fatalf("NewDatabase failed: %v", err)
	}
	t.Cleanup(func() { db.db.Close() })
	cache := NewCacheManager(dir+"/cache", db, 1)
	cfg := &Config{
		Port:                  "0",
		DataDir:               ".",
		CacheDir:              dir + "/cache",
		Domain:                "webfiddle.net",
		StaticURL:             "/static",
		Concurrency:           16,
		OutboundConcurrency:   4,
		CacheWriteConcurrency: 2,
	}
	return NewHandler(cfg, db, cache)
}

func execReq(h *Handler, method, uri string, body []byte, contentType string) *fasthttp.RequestCtx {
	ctx := &fasthttp.RequestCtx{}
	ctx.Request.Header.SetMethod(method)
	ctx.Request.SetRequestURI(uri)
	if contentType != "" {
		ctx.Request.Header.SetContentType(contentType)
	}
	if len(body) > 0 {
		ctx.Request.SetBody(body)
	}
	h.ServeHTTP(ctx)
	return ctx
}

func TestIndexAndHead(t *testing.T) {
	h := newTestHandler(t)
	ctx := execReq(h, "GET", "/", nil, "")
	if ctx.Response.StatusCode() != 200 {
		t.Fatalf("GET / returned %d", ctx.Response.StatusCode())
	}
	body := string(ctx.Response.Body())
	for _, want := range []string{
		"WebFiddle",
		`"@type":"WebSite"`,
		`"@type":"WebApplication"`,
		`id="wf-mobile-tabs"`,
		`id="wf-fork"`,
		`id="wf-toast"`,
		"webfiddle-ux.css?v=6",
		"main.js?v=5",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET / missing %q", want)
		}
	}

	headCtx := execReq(h, "HEAD", "/", nil, "")
	if headCtx.Response.StatusCode() != 200 {
		t.Fatalf("HEAD / returned %d", headCtx.Response.StatusCode())
	}
}

func TestHealthAndWarmup(t *testing.T) {
	h := newTestHandler(t)
	for _, path := range []string{"/healthz", "/_ah/warmup"} {
		ctx := execReq(h, "GET", path, nil, "")
		if ctx.Response.StatusCode() != 200 || string(ctx.Response.Body()) != "ok" {
			t.Errorf("%s returned %d %q", path, ctx.Response.StatusCode(), string(ctx.Response.Body()))
		}
	}
}

func TestCreateFiddlePostFormAndJSONAndGet(t *testing.T) {
	h := newTestHandler(t)

	// POST form-urlencoded with large script
	largeScript := "console.log('" + strings.Repeat("a", 5000) + "');"
	form := url.Values{}
	form.Set("id", "postid1")
	form.Set("title", "Large Post Fiddle")
	form.Set("description", "desc")
	form.Set("start_url", "www.example.com")
	form.Set("script", largeScript)
	form.Set("style", "body { color: teal; }")
	ctx := execReq(h, "POST", "/createfiddle", []byte(form.Encode()), "application/x-www-form-urlencoded")
	if ctx.Response.StatusCode() != 200 || string(ctx.Response.Body()) != "success" {
		t.Fatalf("POST form /createfiddle failed: %d %q", ctx.Response.StatusCode(), string(ctx.Response.Body()))
	}
	got := h.db.GetFiddleByID("postid1")
	if got == nil || got.Script != largeScript || got.Title != "Large Post Fiddle" {
		t.Fatalf("POST form fiddle not saved properly: %+v", got)
	}

	// Load fiddle page
	pageCtx := execReq(h, "GET", "/large-post-fiddle-postid1", nil, "")
	if pageCtx.Response.StatusCode() != 200 || !strings.Contains(string(pageCtx.Response.Body()), "Large Post Fiddle") {
		t.Fatalf("fiddle page did not render saved title")
	}

	// POST JSON
	jsonBody := `{"id":"jsonid1","title":"JSON Fiddle","start_url":"www.example.com","script":"alert(1);","style":"p{color:red}"}`
	ctx = execReq(h, "POST", "/createfiddle", []byte(jsonBody), "application/json")
	if ctx.Response.StatusCode() != 200 || string(ctx.Response.Body()) != "success" {
		t.Fatalf("POST JSON /createfiddle failed: %d %q", ctx.Response.StatusCode(), string(ctx.Response.Body()))
	}
	if h.db.GetFiddleByID("jsonid1") == nil {
		t.Fatalf("JSON fiddle not saved")
	}

	// GET still works for backwards compatibility
	ctx = execReq(h, "GET", "/createfiddle?id=getid1&title=GetFiddle&start_url=www.example.com", nil, "")
	if ctx.Response.StatusCode() != 200 || string(ctx.Response.Body()) != "success" {
		t.Fatalf("GET /createfiddle failed: %d", ctx.Response.StatusCode())
	}

	// Default fiddle ID cannot be overwritten
	ctx = execReq(h, "POST", "/createfiddle", []byte("id=d8c4vu&title=Hijack"), "application/x-www-form-urlencoded")
	if ctx.Response.StatusCode() != 200 {
		t.Fatalf("POST default id returned %d", ctx.Response.StatusCode())
	}
	if h.db.GetFiddleByID("d8c4vu") != nil {
		t.Errorf("default fiddle ID d8c4vu should not be stored/overwritten")
	}
}

func TestEscapeCloseTagAndBigAddCode(t *testing.T) {
	if got := escapeCloseTag("var s = '</SCRIPT><script>';", "script"); strings.Contains(strings.ToLower(got), "</script") {
		t.Errorf("escapeCloseTag failed to escape </script>: %s", got)
	}
	if got := escapeCloseTag("</style>body{}", "style"); strings.Contains(strings.ToLower(got), "</style") {
		t.Errorf("escapeCloseTag failed to escape </style>: %s", got)
	}
	if strings.Contains(bigAddCode, `codex-infinity.com>`) {
		t.Errorf("bigAddCode still has unclosed href quote")
	}
}

func TestIsProxyableHost(t *testing.T) {
	allow := []string{"www.example.com", "example.com", "127.0.0.1", "localhost"}
	deny := []string{"", "foo.css", "bar.png", "bad host", "singlelabel", "-bad.com", "bad/path"}
	for _, host := range allow {
		if !isProxyableHost(host) {
			t.Errorf("expected %q to be allowed", host)
		}
	}
	for _, host := range deny {
		if isProxyableHost(host) {
			t.Errorf("expected %q to be denied", host)
		}
	}
}

func TestTransformContent(t *testing.T) {
	in := `<a href="https://example.com/about">About</a><img src="//cdn.example.com/a.png">`
	out := transformContent("test-abc123/example.com", "http://example.com/", in)
	if !strings.Contains(out, `href="/test-abc123/example.com/about"`) {
		t.Errorf("href not rewritten: %s", out)
	}
	if !strings.Contains(out, `src="/test-abc123/cdn.example.com/a.png"`) {
		t.Errorf("protocol-relative src not rewritten: %s", out)
	}
}

func TestBlogAndSitemap(t *testing.T) {
	h := newTestHandler(t)

	idx := execReq(h, "GET", "/blog", nil, "")
	if idx.Response.StatusCode() != 200 || !strings.Contains(string(idx.Response.Body()), "WebFiddle Blog") {
		t.Fatalf("GET /blog failed: %d", idx.Response.StatusCode())
	}

	post := execReq(h, "GET", "/blog/in-browser-code-editors", nil, "")
	if post.Response.StatusCode() != 200 || !strings.Contains(string(post.Response.Body()), "In Browser Code Editors") {
		t.Fatalf("GET blog post failed: %d", post.Response.StatusCode())
	}

	nf := execReq(h, "GET", "/blog/does-not-exist", nil, "")
	if nf.Response.StatusCode() != 404 {
		t.Fatalf("expected 404 for unknown blog post, got %d", nf.Response.StatusCode())
	}

	sm := execReq(h, "GET", "/sitemap.xml", nil, "")
	body := string(sm.Response.Body())
	if sm.Response.StatusCode() != 200 || !strings.Contains(body, "https://webfiddle.net/blog") || !strings.Contains(body, "<lastmod>") {
		t.Fatalf("sitemap missing expected entries: %s", body)
	}
}

func TestLoginRegisterStandalone(t *testing.T) {
	h := newTestHandler(t)

	login := execReq(h, "GET", "/login", nil, "")
	if login.Response.StatusCode() != 200 {
		t.Fatalf("GET /login returned %d", login.Response.StatusCode())
	}
	body := string(login.Response.Body())
	if strings.Contains(body, "ext-all.js") || strings.Contains(body, "codemirror.js") {
		t.Errorf("/login should not load ExtJS/CodeMirror")
	}

	bad := execReq(h, "POST", "/login", []byte("username=nope&password=wrong"), "application/x-www-form-urlencoded")
	if bad.Response.StatusCode() != 400 || !strings.Contains(string(bad.Response.Body()), `role="alert"`) {
		t.Errorf("invalid login should render styled alert, got %d", bad.Response.StatusCode())
	}

	reg := execReq(h, "POST", "/register", []byte("username=alice&password=secretpassword"), "application/x-www-form-urlencoded")
	if reg.Response.StatusCode() != 302 {
		t.Errorf("register returned %d, expected 302", reg.Response.StatusCode())
	}
	ok := execReq(h, "POST", "/login", []byte("username=alice&password=secretpassword"), "application/x-www-form-urlencoded")
	if ok.Response.StatusCode() != 302 {
		t.Errorf("valid login returned %d, expected 302", ok.Response.StatusCode())
	}
}
