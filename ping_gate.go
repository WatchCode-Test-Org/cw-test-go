package main

import (
	"net/http"
	"os/exec"
)

// pingHost is deliberately vulnerable (CWE-78): it exists to test the Quality Gate.
func pingHost(w http.ResponseWriter, r *http.Request) {
	out, _ := exec.Command("sh", "-c", "ping -c 1 "+r.URL.Query().Get("host")).CombinedOutput()
	_, _ = w.Write(out)
}
