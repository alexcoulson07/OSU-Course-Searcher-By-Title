package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/alexcoulson07/OSU-Course-Searcher-By-Title/functions"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func getByTitle(w http.ResponseWriter, r *http.Request) {
	// get arguments from query
	q := r.URL.Query()
	search := q.Get("search")
	page := q.Get("page")
	resultsPerPage := q.Get("resultsPerPage")
	pageNum := 1
	resultsPerPageNum := 100
	// validate required arguments
	errorMsg := ""
	// If search is missing
	if search == "" {
		errorMsg += "Missing parameters: Search\n"
	}
	// If there is a page, but not a set results per page
	if page != "" && resultsPerPage == "" {
		errorMsg += "Missing parameters: resultsPerPage\n"
	}
	// validate page
	if page != "" {
		var err error
		pageNum, err = strconv.Atoi(page)
		if err != nil {
			errorMsg += "Bad paramater: page is not a integer"
		} else if pageNum < 1 {
			errorMsg += "Bad paramater: page is less than 1"
		}
	}
	// Validate resultsPerPage
	if resultsPerPage != "" {
		var err error
		resultsPerPageNum, err = strconv.Atoi(resultsPerPage)
		if err != nil {
			errorMsg += "Bad paramater: resultsPerPage is not a integer"
		} else if resultsPerPageNum < 1 {
			errorMsg += "Bad paramater: resultsPerPageNum is less than 1"
		} else if resultsPerPageNum > 100 {
			errorMsg += "Bad paramater: resultsPerPageNum is greater than 100 (too many requested)"
		}
	}
	if errorMsg != "" {
		http.Error(w, errorMsg, http.StatusBadRequest)
		return
	}
	offset := (pageNum - 1) * resultsPerPageNum // query offset
	// try to query
	data, err := functions.GetOSUCoursesByTitle(search, resultsPerPageNum, offset)
	// if error, handle gracefully
	if err != nil {
		log.Printf("course search failed: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// else respond with data
	response := struct {
		Courses functions.CourseResults `json:"course_results"`
	}{
		Courses: data,
	}
	json.NewEncoder(w).Encode(response)
}

func handleRequest() {
	router := mux.NewRouter()
	router.HandleFunc("/api/search", getByTitle)
	log.Fatal(http.ListenAndServe(":4002", handlers.CORS(
		handlers.AllowedOrigins([]string{"http://localhost:4321"}),
		handlers.AllowedMethods([]string{"GET"}),
	)(router)))
}

func main() {
	if err := functions.InitDb(); err != nil {
		log.Fatal(err)
	}
	handleRequest()
}
