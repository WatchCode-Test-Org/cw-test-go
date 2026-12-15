// Deliberately vulnerable. Each flaw is marked with "@sast CWE"; "@safe" marks code that must not be reported.
package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/exec"

	"golang.org/x/text/language"
	"gopkg.in/yaml.v2"
)

var db *sql.DB

func user(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(fmt.Sprintf("SELECT name FROM users WHERE id = '%s'", r.FormValue("id"))) // @sast CWE-89 SQL injection
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
}

func safeUser(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT name FROM users WHERE id = ?", r.FormValue("id")) // @safe CWE-89 Parameterized query
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
}

func ping(w http.ResponseWriter, r *http.Request) {
	out, _ := exec.Command("sh", "-c", "ping -c 1 "+r.FormValue("host")).Output() // @sast CWE-78 OS command injection
	_, _ = w.Write(out)
}

func file(w http.ResponseWriter, r *http.Request) {
	data, _ := os.ReadFile("/srv/files/" + r.FormValue("file")) // @sast CWE-22 Path traversal
	_, _ = w.Write(data)
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "<h1>Hello %s</h1>", r.FormValue("name")) // @sast CWE-79 Reflected XSS
}

func fetch(w http.ResponseWriter, r *http.Request) {
	res, err := http.Get(r.FormValue("url")) // @sast CWE-918 Server-side request forgery
	if err != nil {
		return
	}
	defer res.Body.Close()
	_, _ = io.Copy(w, res.Body)
}

func load(w http.ResponseWriter, r *http.Request) {
	var v map[string]interface{}
	body, _ := io.ReadAll(r.Body)
	_ = yaml.Unmarshal(body, &v)
	tag, _ := language.Parse(r.Header.Get("Accept-Language"))
	fmt.Fprintln(w, len(v), tag)
}

func reset(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "%x", rand.Int63()) // @sast CWE-338 Predictable random token
}

func main() {
	for path, h := range map[string]http.HandlerFunc{"/user": user, "/safe": safeUser, "/ping": ping, "/file": file,
		"/hello": hello, "/fetch": fetch, "/load": load, "/reset": reset} {
		http.HandleFunc(path, h)
	}
	log.Fatal(http.ListenAndServe(":8080", nil)) // @sast CWE-676 HTTP server without timeouts
}
