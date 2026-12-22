package main

import (
	"strings"
	"testing"

	"github.com/valyala/fasthttp"
)

func TestRobotsTxtAtSiteRoot(t *testing.T) {
	h := NewHandler(&Config{DataDir: "."}, nil, nil)
	request := func(method, path, ifModifiedSince string) *fasthttp.Response {
		t.Helper()
		var ctx fasthttp.RequestCtx
		ctx.Request.Header.SetMethod(method)
		ctx.Request.SetRequestURI(path)
		if ifModifiedSince != "" {
			ctx.Request.Header.Set("If-Modified-Since", ifModifiedSince)
		}
		h.ServeHTTP(&ctx)
		t.Cleanup(func() { ctx.Response.CloseBodyStream() })
		return &ctx.Response
	}
	get := request("GET", "/robots.txt", "")
	if got := get.StatusCode(); got != fasthttp.StatusOK {
		t.Fatalf("GET /robots.txt status = %d", got)
	}
	if got := string(get.Header.Peek("Location")); got != "" {
		t.Fatalf("robots.txt redirects to %q", got)
	}
	if contentType := string(get.Header.ContentType()); !strings.HasPrefix(contentType, "text/plain") {
		t.Fatalf("robots.txt content type = %q", contentType)
	}
	body := string(get.Body())
	for _, directive := range []string{"Disallow: /*-*/", "Sitemap: https://webfiddle.net/sitemap.xml"} {
		if !strings.Contains(body, directive) {
			t.Errorf("robots.txt missing %q", directive)
		}
	}
	static := request("GET", "/static/robots.txt", "")
	if static.StatusCode() != fasthttp.StatusOK || string(static.Body()) != body {
		t.Fatalf("/static/robots.txt should serve the same policy, got status %d", static.StatusCode())
	}

	head := request("HEAD", "/robots.txt", "")
	if head.StatusCode() != fasthttp.StatusOK || !head.SkipBody {
		t.Fatalf("HEAD /robots.txt status = %d, skip body = %t", head.StatusCode(), head.SkipBody)
	}

	lastModified := string(get.Header.Peek("Last-Modified"))
	if lastModified == "" {
		t.Fatal("robots.txt did not advertise a Last-Modified validator")
	}
	conditional := request("GET", "/robots.txt", lastModified)
	if got := conditional.StatusCode(); got != fasthttp.StatusNotModified {
		t.Fatalf("conditional GET /robots.txt status = %d", got)
	}
}
