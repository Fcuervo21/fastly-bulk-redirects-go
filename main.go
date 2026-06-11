package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/fastly/compute-sdk-go/configstore"
	"github.com/fastly/compute-sdk-go/fsthttp"
)

func main() {
	fsthttp.ServeFunc(handleRequest)
}

func handleRequest(ctx context.Context, w fsthttp.ResponseWriter, r *fsthttp.Request) {
	path := r.URL.Path

	if path == "/_redirects/healthcheck" {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(fsthttp.StatusOK)
		fmt.Fprint(w, "ok")
		return
	}

	if path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		w.WriteHeader(fsthttp.StatusOK)
		fmt.Fprint(w, landingPageHTML())
		return
	}

	if path == "/success" {
		from := r.URL.Query().Get("from")
		if from == "" {
			from = "(unknown)"
		}
		from = escapeHTML(from)
		to := r.URL.Query().Get("to")
		toDisplay := escapeHTML(to)
		toHref := escapeAttr(to)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(fsthttp.StatusOK)
		fmt.Fprint(w, successPageHTML(from, toDisplay, toHref))
		return
	}

	store, err := configstore.Open("redirects")
	if err != nil {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(fsthttp.StatusInternalServerError)
		fmt.Fprintf(w, "Failed to open config store: %s\n", err)
		return
	}

	entry, err := store.Get(path)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(fsthttp.StatusNotFound)
		fmt.Fprintf(w, "No redirect configured for %s\n", path)
		return
	}

	sep := strings.Index(entry, ":")
	if sep < 0 {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(fsthttp.StatusInternalServerError)
		fmt.Fprintf(w, "Malformed redirect entry for %s\n", path)
		return
	}

	status, err := strconv.Atoi(entry[:sep])
	if err != nil {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(fsthttp.StatusInternalServerError)
		fmt.Fprintf(w, "Invalid status code in redirect entry for %s\n", path)
		return
	}
	destination := entry[sep+1:]

	cacheControl := "no-cache"
	if status == 301 {
		cacheControl = "public, max-age=86400"
	}

	w.Header().Set("Location", destination)
	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("X-Redirect-Source", "fastly-bulk-redirects-go")
	w.WriteHeader(status)
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func escapeAttr(s string) string {
	lower := strings.ToLower(s)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return ""
	}
	return escapeHTML(s)
}

func landingPageHTML() string {
	type route struct {
		path, dest, label string
		status            int
	}

	routes := []route{
		{"/promo", "fastly.com", "Promo (temporary)", 302},
		{"/old-blog", "fastly.com/blog", "Old Blog (permanent)", 301},
		{"/legacy/about-us", "fastly.com/about", "Legacy About Us", 301},
		{"/docs/v1", "docs.fastly.com", "Docs v1 → v2", 301},
		{"/careers", "fastly.com/about/careers", "Careers", 301},
		{"/sale", "fastly.com/products/compute", "Compute Platform", 302},
	}

	var cards strings.Builder
	for _, r := range routes {
		badgeClass := "permanent"
		if r.status == 302 {
			badgeClass = "temporary"
		}
		fmt.Fprintf(&cards, `
    <a href="%s" class="card">
      <div class="card-header">
        <code class="path">%s</code>
        <span class="badge %s">%d</span>
      </div>
      <p class="dest">→ %s</p>
      <p class="label">%s</p>
    </a>`, r.path, r.path, badgeClass, r.status, r.dest, r.label)
	}

	return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Fastly Bulk Redirects — Edge Demo</title>
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
    background: #0f0f13;
    color: #e2e2e8;
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  header {
    width: 100%;
    padding: 2.5rem 1rem 2rem;
    text-align: center;
    background: linear-gradient(170deg, #1a1a24 0%, #0f0f13 100%);
    border-bottom: 1px solid #2a2a36;
  }
  header h1 {
    font-size: 1.8rem;
    font-weight: 700;
    background: linear-gradient(135deg, #ff282d 0%, #ff6b6b 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    margin-bottom: .4rem;
  }
  header p { color: #9090a0; font-size: .95rem; max-width: 520px; margin: 0 auto; line-height: 1.5; }
  main { width: 100%; max-width: 780px; padding: 2rem 1rem 3rem; }
  .how-it-works {
    background: #16161e;
    border: 1px solid #2a2a36;
    border-radius: 12px;
    padding: 1.5rem;
    margin-bottom: 2rem;
  }
  .how-it-works h2 { font-size: 1rem; color: #c0c0d0; margin-bottom: .75rem; }
  .how-it-works p { font-size: .85rem; color: #8888a0; line-height: 1.65; }
  .how-it-works code { background: #22222e; padding: .15rem .4rem; border-radius: 4px; font-size: .8rem; color: #ff6b6b; }
  h3 { font-size: 1rem; color: #a0a0b4; margin-bottom: 1rem; text-transform: uppercase; letter-spacing: .08em; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: .75rem; }
  .card {
    display: block;
    text-decoration: none;
    color: inherit;
    background: #16161e;
    border: 1px solid #2a2a36;
    border-radius: 10px;
    padding: 1.1rem;
    transition: border-color .15s, transform .15s;
  }
  .card:hover { border-color: #ff282d; transform: translateY(-2px); }
  .card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: .5rem; }
  .path { font-size: .9rem; color: #fff; }
  .badge {
    font-size: .65rem;
    font-weight: 700;
    padding: .2rem .5rem;
    border-radius: 20px;
    letter-spacing: .04em;
  }
  .badge.permanent { background: #1b3a2d; color: #4ade80; }
  .badge.temporary { background: #3a2e1b; color: #fbbf24; }
  .dest { font-size: .75rem; color: #7070a0; margin-bottom: .3rem; word-break: break-all; }
  .label { font-size: .8rem; color: #9090a8; }
  footer { padding: 1.5rem; text-align: center; font-size: .75rem; color: #555; }
  footer a { color: #ff6b6b; text-decoration: none; }
  .go-badge {
    position: fixed;
    bottom: 1rem;
    left: 1rem;
    background: #1a1a24;
    border: 1px solid #2a2a36;
    border-radius: 8px;
    padding: .4rem .8rem;
    font-size: .75rem;
    color: #00ADD8;
    opacity: .85;
    z-index: 1000;
    font-family: monospace;
  }
</style>
</head>
<body>
<header>
  <h1>Fastly Bulk Redirects</h1>
  <p>An edge-powered redirect engine built on Fastly Compute and Config Store. Zero origin, sub-millisecond redirects at the edge.</p>
</header>
<main>
  <div class="how-it-works">
    <h2>How it works</h2>
    <p>
      Incoming request paths are looked up in a <code>Config Store</code> — Fastly's
      globally distributed key-value store. Each entry maps a source path to a
      <code>status:destination</code> pair (e.g. <code>301:https://fastly.com/blog</code>).
      The Compute service reads the entry, extracts the HTTP status code and target URL,
      and returns an instant redirect — all at the edge, with no origin round-trip.
    </p>
  </div>
  <h3>Try the redirects</h3>
  <div class="grid">` + cards.String() + `</div>
</main>
<footer>Powered by <a href="https://www.fastly.com/products/compute" target="_blank" rel="noopener">Fastly Compute</a></footer>
<div class="go-badge">Built with Go</div>
</body>
</html>`
}

func successPageHTML(from, toDisplay, toHref string) string {
	continueLink := ""
	if toHref != "" {
		continueLink = fmt.Sprintf(`<a href="%s" class="btn primary" target="_blank" rel="noopener">Continue to %s</a>`, toHref, toDisplay)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Redirect Successful — Fastly Edge Demo</title>
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
    background: #0f0f13;
    color: #e2e2e8;
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
  }
  .container {
    max-width: 600px;
    padding: 2.5rem;
    text-align: center;
  }
  .checkmark {
    width: 80px;
    height: 80px;
    border-radius: 50%%;
    background: linear-gradient(135deg, #1b3a2d 0%%, #0f2920 100%%);
    border: 2px solid #4ade80;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto 1.5rem;
    font-size: 2.2rem;
  }
  h1 {
    font-size: 1.6rem;
    font-weight: 700;
    background: linear-gradient(135deg, #4ade80 0%%, #22c55e 100%%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    margin-bottom: 1.2rem;
  }
  .detail {
    background: #16161e;
    border: 1px solid #2a2a36;
    border-radius: 12px;
    padding: 1.5rem;
    margin-bottom: 1.5rem;
    text-align: left;
    font-size: .9rem;
    line-height: 1.7;
    color: #b0b0c0;
  }
  .detail code {
    background: #22222e;
    padding: .15rem .45rem;
    border-radius: 4px;
    font-size: .85rem;
    color: #ff6b6b;
  }
  .flow {
    display: flex;
    align-items: center;
    gap: .6rem;
    justify-content: center;
    margin-bottom: 1.5rem;
    flex-wrap: wrap;
  }
  .flow-step {
    background: #16161e;
    border: 1px solid #2a2a36;
    border-radius: 8px;
    padding: .5rem .9rem;
    font-size: .8rem;
    color: #c0c0d0;
  }
  .flow-arrow { color: #4ade80; font-size: 1.2rem; }
  .actions { display: flex; gap: .75rem; justify-content: center; flex-wrap: wrap; }
  .btn {
    display: inline-block;
    text-decoration: none;
    font-size: .85rem;
    font-weight: 600;
    padding: .65rem 1.4rem;
    border-radius: 8px;
    transition: transform .15s, opacity .15s;
  }
  .btn:hover { transform: translateY(-1px); opacity: .9; }
  .btn.primary { background: #ff282d; color: #fff; }
  .btn.secondary { background: #22222e; color: #c0c0d0; border: 1px solid #3a3a48; }
  footer { position: fixed; bottom: 0; width: 100%%; padding: 1rem; text-align: center; font-size: .75rem; color: #555; }
  footer a { color: #ff6b6b; text-decoration: none; }
  .go-badge {
    position: fixed;
    bottom: 1rem;
    left: 1rem;
    background: #1a1a24;
    border: 1px solid #2a2a36;
    border-radius: 8px;
    padding: .4rem .8rem;
    font-size: .75rem;
    color: #00ADD8;
    opacity: .85;
    z-index: 1000;
    font-family: monospace;
  }
</style>
</head>
<body>
<div class="container">
  <div class="checkmark">&#10003;</div>
  <h1>Redirect Successful!</h1>

  <div class="flow">
    <span class="flow-step"><code>%s</code></span>
    <span class="flow-arrow">&#8594;</span>
    <span class="flow-step">Edge Lookup</span>
    <span class="flow-arrow">&#8594;</span>
    <span class="flow-step">/success</span>
  </div>

  <div class="detail">
    <p>You visited <code>%s</code> and Fastly instantly redirected you here &mdash; entirely at the edge, with zero origin round-trip.</p>
    <br>
    <p>In a real scenario, you would now be at:<br><code>%s</code></p>
    <br>
    <p>This redirect was resolved by looking up the path in a <code>Config Store</code> &mdash; Fastly&rsquo;s globally distributed key-value store &mdash; and returning an HTTP redirect in sub-millisecond time.</p>
  </div>

  <div class="actions">
    <a href="/" class="btn secondary">&#8592; Back to Demo</a>
    %s
  </div>
</div>
<footer>Powered by <a href="https://www.fastly.com/products/compute" target="_blank" rel="noopener">Fastly Compute</a></footer>
<div class="go-badge">Built with Go</div>
</body>
</html>`, from, from, toDisplay, continueLink)
}
