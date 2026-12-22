package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/flosch/pongo2/v6"
	"github.com/valyala/fasthttp"
)

const starterHost = "webfiddle.net/starter"

type starterTemplate struct {
	Slug string
	Kind string
	Fiddle
}

func (t starterTemplate) editorPath() string { return "/" + t.Slug + "-" + t.ID }
func (t starterTemplate) resultPath() string { return t.editorPath() + "/" + starterHost }

var starterTemplates = []starterTemplate{
	{"landing-page-starter", "Landing page", Fiddle{ID: "wftland1", Title: "Landing page starter",
		Description: "A responsive product landing page with a hero, feature grid and call to action, written in plain JavaScript and CSS.",
		StartURL:    starterHost,
		Script: `// Landing page starter: edit the copy below, press Run (Ctrl+Enter), then Share.
var page = {
    name: 'Brightside',
    tagline: 'Plan your week in five minutes',
    pitch: 'A calm planner that turns your to-do list into a realistic week.',
    cta: 'Start planning',
    features: [
        ['Fast setup', 'Paste your tasks and get a draft week instantly.'],
        ['Honest estimates', 'Blocks grow or shrink as you finish work.'],
        ['Works offline', 'Everything is saved in your browser.']
    ]
};
var app = document.getElementById('app');
app.innerHTML =
    '<header class="hero"><p class="brand">' + page.name + '</p>' +
    '<h1>' + page.tagline + '</h1><p class="pitch">' + page.pitch + '</p>' +
    '<a class="cta" href="#features">' + page.cta + '</a></header>' +
    '<section id="features" class="features" aria-label="Features">' +
    page.features.map(function (f) {
        return '<article class="card"><h2>' + f[0] + '</h2><p>' + f[1] + '</p></article>';
    }).join('') + '</section>' +
    '<footer class="foot">Made with WebFiddle</footer>';
`,
		Style: `body { margin: 0; font: 17px/1.6 system-ui, -apple-system, Segoe UI, Roboto, sans-serif; color: #1f2937; background: #f8fafc; }
.hero { padding: 72px 24px 56px; text-align: center; background: linear-gradient(135deg, #1e3a8a, #7c3aed); color: #fff; }
.brand { font-weight: 700; letter-spacing: .08em; text-transform: uppercase; opacity: .85; margin: 0 0 12px; }
.hero h1 { font-size: clamp(2rem, 6vw, 3.4rem); line-height: 1.1; margin: 0 auto 16px; max-width: 14em; }
.pitch { font-size: 1.15rem; max-width: 32em; margin: 0 auto 28px; opacity: .92; }
.cta { display: inline-block; background: #facc15; color: #111827; padding: 14px 28px; border-radius: 999px; font-weight: 700; text-decoration: none; }
.cta:focus-visible { outline: 3px solid #fff; outline-offset: 3px; }
.features { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 18px; max-width: 960px; margin: -28px auto 0; padding: 0 20px 40px; }
.card { background: #fff; border-radius: 14px; padding: 22px; box-shadow: 0 10px 30px rgba(15, 23, 42, .08); }
.card h2 { font-size: 1.15rem; margin: 0 0 6px; color: #1e3a8a; }
.card p { margin: 0; }
.foot { text-align: center; padding: 24px; color: #64748b; font-size: .9rem; }
`}},
	{"canvas-game-starter", "Canvas game", Fiddle{ID: "wftgame1", Title: "Canvas game starter",
		Description: "A tiny catch-the-stars canvas game with keyboard, mouse and touch controls, a score and a restart, in about 60 lines of JavaScript.",
		StartURL:    starterHost,
		Script: `// Canvas game starter: move with arrow keys, mouse or touch. Catch stars, avoid rocks.
var app = document.getElementById('app');
app.innerHTML = '<h1>Star Catcher</h1><canvas id="game" width="480" height="360" aria-label="Star Catcher game: move the basket to catch stars"></canvas>' +
    '<p id="hud" aria-live="polite">Score 0</p><button id="restart" type="button">Restart</button>';
var canvas = document.getElementById('game'), ctx = canvas.getContext('2d');
var hud = document.getElementById('hud');
var state, keys = {};
function reset() {
    state = { x: 240, score: 0, lives: 3, items: [], t: 0, over: false };
}
function spawn() {
    state.items.push({ x: 20 + Math.random() * 440, y: -10, v: 1.5 + Math.random() * 2 + state.score / 40, rock: Math.random() < 0.25 });
}
function step() {
    if (!state.over) {
        if (keys.ArrowLeft) state.x -= 6;
        if (keys.ArrowRight) state.x += 6;
        state.x = Math.max(30, Math.min(450, state.x));
        if (++state.t % 40 === 0) spawn();
        state.items.forEach(function (it) { it.y += it.v; });
        state.items = state.items.filter(function (it) {
            var caught = it.y > 318 && it.y < 342 && Math.abs(it.x - state.x) < 36;
            if (caught) { it.rock ? state.lives-- : state.score++; return false; }
            if (it.y > 370) { if (!it.rock) state.lives--; return false; }
            return true;
        });
        if (state.lives <= 0) state.over = true;
        hud.textContent = state.over ? 'Game over: ' + state.score + ' stars. Press Restart.' : 'Score ' + state.score + '  Lives ' + state.lives;
    }
    draw();
    requestAnimationFrame(step);
}
function draw() {
    ctx.fillStyle = '#0b1026'; ctx.fillRect(0, 0, 480, 360);
    state.items.forEach(function (it) {
        ctx.fillStyle = it.rock ? '#9ca3af' : '#fde047';
        ctx.beginPath(); ctx.arc(it.x, it.y, it.rock ? 11 : 8, 0, Math.PI * 2); ctx.fill();
    });
    ctx.fillStyle = '#38bdf8'; ctx.fillRect(state.x - 32, 330, 64, 12);
}
canvas.addEventListener('pointermove', function (e) {
    var r = canvas.getBoundingClientRect();
    state.x = (e.clientX - r.left) * (480 / r.width);
});
addEventListener('keydown', function (e) { keys[e.key] = true; });
addEventListener('keyup', function (e) { keys[e.key] = false; });
document.getElementById('restart').onclick = reset;
reset();
step();
`,
		Style: `body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #111827; color: #e5e7eb; font: 16px/1.5 system-ui, sans-serif; }
#app { text-align: center; padding: 16px; }
h1 { margin: 0 0 10px; font-size: 1.6rem; color: #fde047; }
canvas { width: min(480px, 94vw); height: auto; border-radius: 12px; box-shadow: 0 0 0 3px #1f2937, 0 20px 40px rgba(0, 0, 0, .5); touch-action: none; }
button { margin-top: 6px; font: 600 16px system-ui, sans-serif; padding: 10px 20px; border: 0; border-radius: 8px; background: #38bdf8; color: #0b1026; cursor: pointer; }
button:focus-visible { outline: 3px solid #fde047; outline-offset: 2px; }
`}},
	{"css-animation-starter", "CSS animation", Fiddle{ID: "wftanim1", Title: "CSS animation starter",
		Description: "Pure CSS keyframe animations: an orbiting planet system, a bouncing loader and a shimmering button, with reduced-motion support.",
		StartURL:    starterHost,
		Script: `// CSS animation starter: the JavaScript only builds the markup. Edit the CSS panel to change the motion.
document.getElementById('app').innerHTML =
    '<h1>CSS animations</h1>' +
    '<div class="row">' +
    '<figure><div class="orbit" aria-hidden="true"><div class="sun"></div><div class="ring r1"><span></span></div><div class="ring r2"><span></span></div></div><figcaption>Orbit with rotate()</figcaption></figure>' +
    '<figure><div class="dots" aria-hidden="true"><i></i><i></i><i></i></div><figcaption>Staggered bounce</figcaption></figure>' +
    '<figure><button class="shine" type="button">Shimmer button</button><figcaption>Gradient sweep</figcaption></figure>' +
    '</div>';
`,
		Style: `body { margin: 0; min-height: 100vh; background: radial-gradient(circle at 30% 20%, #312e81, #0f172a 70%); color: #e0e7ff; font: 16px/1.5 system-ui, sans-serif; }
h1 { text-align: center; padding-top: 32px; margin: 0; }
.row { display: flex; flex-wrap: wrap; justify-content: center; gap: 40px; padding: 40px 16px; }
figure { margin: 0; display: grid; place-items: center; gap: 14px; width: 220px; height: 240px; }
.orbit { position: relative; width: 180px; height: 180px; }
.sun { position: absolute; inset: 70px; border-radius: 50%; background: #fbbf24; box-shadow: 0 0 30px #f59e0b; }
.ring { position: absolute; border: 1px dashed rgba(224, 231, 255, .35); border-radius: 50%; animation: spin linear infinite; }
.ring span { position: absolute; top: -7px; left: 50%; width: 14px; height: 14px; margin-left: -7px; border-radius: 50%; background: #60a5fa; }
.r1 { inset: 40px; animation-duration: 3s; }
.r2 { inset: 4px; animation-duration: 7s; }
.r2 span { background: #f472b6; }
.dots { display: flex; gap: 10px; }
.dots i { width: 18px; height: 18px; border-radius: 50%; background: #a5b4fc; animation: bounce 1s ease-in-out infinite; }
.dots i:nth-child(2) { animation-delay: .15s; }
.dots i:nth-child(3) { animation-delay: .3s; }
.shine { font: 700 17px system-ui, sans-serif; color: #1e1b4b; border: 0; border-radius: 10px; padding: 14px 26px; cursor: pointer;
    background: linear-gradient(110deg, #a5b4fc 40%, #fff 50%, #a5b4fc 60%) 0 0 / 250% 100%; animation: sweep 2.4s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
@keyframes bounce { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-22px); } }
@keyframes sweep { to { background-position: -250% 0; } }
@media (prefers-reduced-motion: reduce) { *, *::before, *::after { animation-duration: 0s !important; animation-iteration-count: 1 !important; } }
`}},
	{"chart-starter", "Chart", Fiddle{ID: "wftchrt1", Title: "Chart starter",
		Description: "A dependency-free bar chart drawn with SVG from a JavaScript array, with labels, hover titles and an accessible data table.",
		StartURL:    starterHost,
		Script: `// Chart starter: change the data array and press Run. No libraries needed.
var data = [
    ['Mon', 12], ['Tue', 19], ['Wed', 7], ['Thu', 15], ['Fri', 22], ['Sat', 9], ['Sun', 4]
];
var title = 'Cups of coffee per day';
var W = 560, H = 300, pad = 36, max = Math.max.apply(null, data.map(function (d) { return d[1]; }));
var bw = (W - pad * 2) / data.length;
var bars = data.map(function (d, i) {
    var h = (H - pad * 2) * d[1] / max, x = pad + i * bw + 6, y = H - pad - h;
    return '<g><title>' + d[0] + ': ' + d[1] + '</title>' +
        '<rect x="' + x + '" y="' + y + '" width="' + (bw - 12) + '" height="' + h + '" rx="6"></rect>' +
        '<text class="v" x="' + (x + (bw - 12) / 2) + '" y="' + (y - 6) + '">' + d[1] + '</text>' +
        '<text class="l" x="' + (x + (bw - 12) / 2) + '" y="' + (H - pad + 18) + '">' + d[0] + '</text></g>';
}).join('');
document.getElementById('app').innerHTML =
    '<h1>' + title + '</h1>' +
    '<svg viewBox="0 0 ' + W + ' ' + H + '" role="img" aria-label="Bar chart: ' + title + '">' +
    '<line x1="' + pad + '" y1="' + (H - pad) + '" x2="' + (W - pad) + '" y2="' + (H - pad) + '"></line>' + bars + '</svg>' +
    '<table><caption>' + title + ' (data)</caption><tr><th scope="col">Day</th><th scope="col">Cups</th></tr>' +
    data.map(function (d) { return '<tr><td>' + d[0] + '</td><td>' + d[1] + '</td></tr>'; }).join('') + '</table>';
`,
		Style: `body { margin: 0; padding: 24px 16px; background: #fff; color: #1f2937; font: 16px/1.5 system-ui, sans-serif; }
#app { max-width: 600px; margin: 0 auto; }
h1 { font-size: 1.4rem; margin: 0 0 12px; }
svg { width: 100%; height: auto; }
rect { fill: #2563eb; transition: fill .2s; }
g:hover rect { fill: #f97316; }
line { stroke: #9ca3af; }
text { font: 12px system-ui, sans-serif; text-anchor: middle; fill: #374151; }
text.v { font-weight: 700; }
table { margin-top: 16px; border-collapse: collapse; width: 100%; font-size: .9rem; }
caption { text-align: left; font-weight: 600; padding-bottom: 6px; }
th, td { border-bottom: 1px solid #e5e7eb; padding: 4px 8px; text-align: left; }
`}},
}

func typesJSON(m map[string]int) string {
	raw, _ := json.Marshal(m)
	return string(raw)
}

func findStarterTemplate(fiddleKey string) *starterTemplate {
	pos := strings.LastIndex(fiddleKey, "-")
	if pos == -1 {
		return nil
	}
	id := fiddleKey[pos+1:]
	for i := range starterTemplates {
		if starterTemplates[i].ID == id {
			return &starterTemplates[i]
		}
	}
	return nil
}

func (h *Handler) lookupFiddle(fiddleKey string) *Fiddle {
	if t := findStarterTemplate(fiddleKey); t != nil {
		f := t.Fiddle
		return &f
	}
	return h.db.GetFiddleByURLKey(fiddleKey)
}

const starterPageHead = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="robots" content="noindex"><title>%s</title></head><body><main id="app"></main>`

// starterPage renders the blank starter document that template fiddles run on,
// injecting the fiddle code locally instead of proxying webfiddle.net to itself.
func starterPage(f *Fiddle) string {
	title := "WebFiddle starter"
	if f != nil && f.Title != "" {
		title = f.Title + " - WebFiddle"
	}
	var b strings.Builder
	fmt.Fprintf(&b, starterPageHead, html.EscapeString(title))
	if f != nil {
		b.WriteString(`<style id="webfiddle-css">`)
		b.WriteString(f.Style)
		b.WriteString(`</style><script id="webfiddle-js">`)
		b.WriteString(f.Script)
		b.WriteString(`</script>`)
	}
	b.WriteString(`</body></html>`)
	return b.String()
}

func embedSnippet(resultURL, title string) string {
	return `<iframe src="` + resultURL + `" title="` + html.EscapeString(title) + `" width="100%" height="420" loading="lazy" style="border:1px solid #d5e1ee;border-radius:8px" sandbox="allow-scripts allow-same-origin allow-forms"></iframe>`
}

func (h *Handler) renderTemplateEditor(ctx *fasthttp.RequestCtx, t *starterTemplate) {
	f := t.Fiddle
	raw, _ := json.Marshal(f)
	h.render(ctx, "index.html", pongo2.Context{
		"fiddle":               f,
		"current_saved_fiddle": string(raw),
		"title":                f.Title,
		"description":          f.Description,
		"static_url":           h.config.StaticURL,
		"url":                  "https://webfiddle.net" + t.editorPath(),
		"script_types":         typesJSON(SCRIPT_TYPES),
		"style_types":          typesJSON(STYLE_TYPES),
		"user":                 h.getSessionUser(ctx),
	})
}

// sanitizeStartURL accepts a host or host/path (optionally with a scheme) and
// returns it without the scheme, or "" when the host is not proxyable.
func sanitizeStartURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 512 {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if !isProxyableHost(host) || BLACKLISTED_DOMAINS[host] || host == "localhost" || strings.Count(host, ".") == 3 && strings.Trim(host, "0123456789.") == "" {
		return ""
	}
	out := host + u.EscapedPath()
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	return out
}

// renderRemix opens the editor on an arbitrary start URL without saving
// anything; the first Save or Run creates the fiddle.
func (h *Handler) renderRemix(ctx *fasthttp.RequestCtx, startURL string) {
	f := Fiddle{
		ID:          randomString(6),
		Title:       "Remix of " + strings.SplitN(startURL, "/", 2)[0],
		Description: "A live JavaScript and CSS remix of " + startURL + ".",
		StartURL:    startURL,
		Script:      "// Your JavaScript runs inside " + startURL + " on the right.\n// Edit it, press Run (Ctrl+Enter), then Share your remix.\n",
		Style:       "/* Your CSS is added to the page on the right. */\n",
	}
	raw, _ := json.Marshal(f)
	ctx.Response.Header.Set("Cache-Control", "no-store")
	h.render(ctx, "index.html", pongo2.Context{
		"fiddle":               f,
		"current_saved_fiddle": string(raw),
		"title":                f.Title,
		"description":          f.Description,
		"static_url":           h.config.StaticURL,
		"url":                  "https://webfiddle.net/",
		"script_types":         typesJSON(SCRIPT_TYPES),
		"style_types":          typesJSON(STYLE_TYPES),
		"user":                 h.getSessionUser(ctx),
	})
}

const galleryCSS = `main{max-width:1080px}.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(300px,100%),1fr));gap:18px;margin-top:18px}.tpl{background:#fff;border:1px solid #d5e1ee;border-radius:10px;overflow:hidden;display:flex;flex-direction:column}.tpl iframe{width:100%;height:220px;border:0;border-bottom:1px solid #d5e1ee;background:#fff;pointer-events:none}.tpl .in{padding:14px 16px;display:flex;flex-direction:column;gap:8px;flex:1}.tpl h2{margin:0;font-size:1.2rem}.tpl p{margin:0;font-size:.97rem;color:#33475b}.tpl .acts{display:flex;flex-wrap:wrap;gap:8px;margin-top:auto;padding-top:6px}.btn2{display:inline-block;padding:9px 14px;border-radius:6px;border:1px solid #0b5cad;color:#0b5cad;text-decoration:none;font-weight:600;font-size:.95rem}.cta{font-size:.95rem;padding:9px 14px}details{font-size:.9rem}details textarea{width:100%;height:90px;font:12px/1.4 ui-monospace,monospace;margin-top:6px}.kind{font-size:.8rem;text-transform:uppercase;letter-spacing:.06em;color:#4a5b6c;font-weight:700}.note{background:#eef5fc;border:1px solid #d5e1ee;border-radius:8px;padding:14px 16px;margin-top:26px}`

func (h *Handler) serveTemplatesPage(ctx *fasthttp.RequestCtx) {
	var b strings.Builder
	b.WriteString(`<style>` + galleryCSS + `</style><h1>WebFiddle starter templates</h1><p class="lead">Pick a starter, open it in the editor and press <b>Save</b> to fork your own copy. Every starter is plain JavaScript and CSS with no libraries, so you can read and change all of it.</p><div class="grid">`)
	items := make([]string, 0, len(starterTemplates))
	for i, t := range starterTemplates {
		result := "https://webfiddle.net" + t.resultPath()
		fmt.Fprintf(&b, `<article class="tpl"><iframe src="%s" title="Preview of the %s" loading="lazy" tabindex="-1" aria-hidden="true" sandbox="allow-scripts"></iframe><div class="in"><span class="kind">%s</span><h2><a href="%s">%s</a></h2><p>%s</p><div class="acts"><a class="cta" href="%s">Open and fork</a><a class="btn2" href="%s">Full screen</a></div><details><summary>Embed this starter</summary><label for="emb%d">Copy this HTML into any page</label><textarea id="emb%d" readonly>%s</textarea></details></div></article>`,
			t.resultPath(), html.EscapeString(t.Title), html.EscapeString(t.Kind), t.editorPath(), html.EscapeString(t.Title), html.EscapeString(t.Description), t.editorPath(), t.resultPath(), i, i, html.EscapeString(embedSnippet(result, t.Title)))
		items = append(items, fmt.Sprintf(`{"@type":"ListItem","position":%d,"url":"https://webfiddle.net%s","name":%s}`, i+1, t.editorPath(), jsonStr(t.Title)))
	}
	b.WriteString(`</div><div class="note"><h2 style="margin-top:0">Remix a live page instead</h2><p>WebFiddle can also run your JavaScript and CSS on top of any public web page. Open the <a href="/">editor</a>, set a start URL and press Run. Want an AI to write the first draft? Describe a site on <a href="https://sitesim.net/">SiteSim</a>, then use its <b>Open in WebFiddle</b> link to keep editing here.</p></div>`)
	ld := `{"@context":"https://schema.org","@type":"CollectionPage","name":"WebFiddle starter templates","url":"https://webfiddle.net/templates","mainEntity":{"@type":"ItemList","itemListElement":[` + strings.Join(items, ",") + `]}}`
	ctx.SetContentType("text/html; charset=utf-8")
	ctx.Response.Header.Set("Cache-Control", "public, max-age=300")
	ctx.SetBodyString(blogPage("Starter Templates: Landing Page, Canvas Game, CSS, Charts | WebFiddle", "Free HTML, CSS and JavaScript starter templates: a landing page, a canvas game, CSS animations and an SVG chart. Open one, fork it and share a link.", "https://webfiddle.net/templates", "website", ld, b.String()))
}

// serveGallery handles the starter template gallery, template editor and
// result pages, the starter base page and editor remix links (/?start_url=).
func (h *Handler) serveGallery(ctx *fasthttp.RequestCtx, path string) bool {
	if path == "/createfiddle" && ctx.IsPost() {
		// Large fiddles overflow URL/header limits (431) as GET query strings,
		// so the editor saves with a form POST that reuses the GET handler.
		args := ctx.QueryArgs()
		args.Reset()
		ctx.PostArgs().CopyTo(args)
		if findStarterTemplate("-"+string(args.Peek("id"))) != nil {
			args.Del("id")
		}
		h.handleCreateFiddle(ctx)
		return true
	}
	if !ctx.IsGet() && !ctx.IsHead() {
		return false
	}
	if path == "/templates" {
		h.serveTemplatesPage(ctx)
		return true
	}
	if path == "/" {
		if raw := string(ctx.QueryArgs().Peek("start_url")); raw != "" {
			if su := sanitizeStartURL(raw); su != "" {
				h.renderRemix(ctx, su)
				return true
			}
		}
		return false
	}
	trimmed := strings.TrimPrefix(path, "/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) == 1 {
		if t := findStarterTemplate(parts[0]); t != nil {
			h.renderTemplateEditor(ctx, t)
			return true
		}
		return false
	}
	if parts[1] != starterHost || !strings.Contains(parts[0], "-") {
		return false
	}
	f := h.lookupFiddle(parts[0])
	ctx.SetContentType("text/html; charset=utf-8")
	ctx.Response.Header.Set("Cache-Control", "public, max-age=60")
	ctx.Response.Header.Set("X-Robots-Tag", "noindex")
	ctx.SetBodyString(starterPage(f))
	return true
}

func gallerySitemapEntries() string {
	var b strings.Builder
	b.WriteString("  <url><loc>https://webfiddle.net/templates</loc><lastmod>2026-12-22</lastmod><priority>0.8</priority></url>\n")
	for _, t := range starterTemplates {
		fmt.Fprintf(&b, "  <url><loc>https://webfiddle.net%s</loc><lastmod>2026-12-22</lastmod><priority>0.6</priority></url>\n", t.editorPath())
	}
	return b.String()
}
