package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// GLOBAL VARIABLES (Outside main so they don't reset)
var urldb = make(map[string]string)
var counter = 1

func main() {

	// ROOM 1: The Homepage (Show the HTML file)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	// ROOM 2: The Logic (Handle the Form Submission)
	http.HandleFunc("/smallurl", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			// 1. Grab data from HTML
			longurl := r.FormValue("longurl")

			// 2. Create the Short ID
			shortID := strconv.Itoa(counter)
			
			// 3. Save to Map
			urldb[shortID] = longurl
			counter++

			// 4. Show the result to the user
			// Replace 'YOUR_IP' with your actual Cloud IP later
			fmt.Fprintf(w, "Short URL: http://YOUR_IP:8080/r/%s", shortID)
		}
	})

	// ROOM 3: The Redirector (The magic teleporter)
	http.HandleFunc("/r/", func(w http.ResponseWriter, r *http.Request) {
		// Cut "/r/" from the URL to get the ID
		id := strings.TrimPrefix(r.URL.Path, "/r/")

		// Look up the ID in our locker (Map)
		target, ok := urldb[id]

		if ok {
			// Teleport them!
			http.Redirect(w, r, target, http.StatusFound)
		} else {
			fmt.Fprint(w, "Error: URL not found!")
		}
	})

	// START THE SERVER
	fmt.Println("Server starting on port 8080...")
	http.ListenAndServe(":8080", nil)
}
