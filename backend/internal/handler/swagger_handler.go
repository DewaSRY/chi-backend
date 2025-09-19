package handler

import (
	"fmt"
	"net/http"

	"github.com/DewaSRY/chi-backend/internal/config"
	"github.com/pakornv/scalar-go"
)

func SwaggerHandler(w http.ResponseWriter, req *http.Request) {
	// Detect scheme (http/https, or X-Forwarded-Proto if behind proxy)
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}

	if proto := req.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}

	// Build Swagger URL dynamically
	swaggerURL := fmt.Sprintf("%s://%s/swagger/doc.json", scheme, req.Host)

	apiRef, err := scalar.New(swaggerURL, config.ScalarConfig)
	if err != nil {
		http.Error(w, "failed_to_init_scalar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	html, err := apiRef.RenderHTML()
	if err != nil {
		http.Error(w, "failed_to_render_scalar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
