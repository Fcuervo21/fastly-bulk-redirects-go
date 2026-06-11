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
	return "<!-- landing page placeholder -->"
}

func successPageHTML(from, toDisplay, toHref string) string {
	return "<!-- success page placeholder -->"
}
