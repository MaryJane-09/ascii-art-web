package main

import (
	"ascii-art-web/asciiart"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type Data struct {
	Result     string
	Input      string
	Banner     string
	Theme      string
	TestResult []TestResult
	Error      string
	Mode       string
}

type TestResult struct {
	Name string
	Art  string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

const maxInput = 500

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/ascii-art", http.StatusSeeOther)
}

func generate(input, banner string) (string, error) {
	switch banner {
	case "standard.txt", "shadow.txt", "thinkertoy.txt":
	default:
		return "", fmt.Errorf("Select a valid banner")
	}
	pattern, err := asciiart.BannerCheck("banners/" + banner)
	if err != nil {
		return "", fmt.Errorf("Unable to load banner")
	}
	return asciiart.GenerateArt(input, pattern), nil
}

func render(w http.ResponseWriter, data Data, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := tmpl.Execute(w, data); err != nil {
		log.Println("Template error:", err)
	}
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	data := Data{Theme: "light"}
	if c, err := r.Cookie("theme"); err == nil && c.Value == "dark" {
		data.Theme = "dark"
	}
	if r.Method == http.MethodGet {
		render(w, data, http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid or oversized form", http.StatusBadRequest)
		return
	}
	data.Input = strings.ReplaceAll(r.PostForm.Get("input"), "\r\n", "\n")
	data.Banner = r.PostForm.Get("banner")
	action := r.PostForm.Get("action")

	if action == "apply" {
		data.Theme = "light"
		if r.PostForm.Get("theme") == "dark" {
			data.Theme = "dark"
		}
		http.SetCookie(w, &http.Cookie{
			Name: "theme", Value: data.Theme, Path: "/",
			HttpOnly: true, SameSite: http.SameSiteLaxMode,
			Secure: r.TLS != nil || os.Getenv("RENDER") == "true",
		})
		action = r.PostForm.Get("mode")
		if action != "generate" && action != "testall" {
			render(w, data, http.StatusOK)
			return
		}
	}

	if data.Input == "" {
		data.Error = "Enter some text"
	} else if len(data.Input) > maxInput {
		data.Error = "Use at most 500 characters"
	} else if _, err := asciiart.ValidateInput(data.Input); err != nil {
		data.Error = err.Error()
	}
	if data.Error != "" {
		render(w, data, http.StatusBadRequest)
		return
	}

	switch action {
	case "generate", "export":
		result, err := generate(data.Input, data.Banner)
		if err != nil {
			data.Error = err.Error()
			render(w, data, http.StatusBadRequest)
			return
		}
		if action == "export" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="ascii-art.txt"`)
			w.Header().Set("Cache-Control", "no-store")
			fmt.Fprint(w, result)
			return
		}
		data.Result = result
		data.Mode = "generate"
	case "testall":
		for _, name := range []string{"Standard", "Shadow", "Thinkertoy"} {
			art, err := generate(data.Input, strings.ToLower(name)+".txt")
			if err != nil {
				data.Error = err.Error()
				render(w, data, http.StatusInternalServerError)
				return
			}
			data.TestResult = append(data.TestResult, TestResult{Name: name, Art: art})
		}
		data.Mode = "testall"
	default:
		http.Error(w, "Unknown action", http.StatusBadRequest)
		return
	}
	render(w, data, http.StatusOK)
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("css"))))
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ascii-art", asciiArtHandler)
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr: ":" + port, Handler: newMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
	log.Println("Server running on port", port)
	log.Fatal(server.ListenAndServe())
}
