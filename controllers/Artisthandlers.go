package controllers

import (
	"errors"
	"fmt"
	"groupie-tracker/control_utils"
	"groupie-tracker/data"
	"groupie-tracker/model"
	"log"
	"net/http"
	"strconv"
)

// HandleMain handler handle request for incoming root requst
// validat path and request method
// render parsed file for browser to display
func HandleMain(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "Page Not Found")
		return
	}
	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	q := r.URL.Query()
	critarial := control_utils.FilterCriteria{
		CreationMin: atoiOrZero(q.Get("creationMin")),
		CreationMax: atoiOrZero(q.Get("creationMax")),
		AlbumMin:    atoiOrZero(q.Get("albumMin")),
		AlbumMax:    atoiOrZero(q.Get("albumMax")),
		MembersMin:  atoiOrZero(q.Get("membersMin")),
		MembersMax:  atoiOrZero(q.Get("membersMax")),
		Locations:   q["locations"],
	}

	filtered := control_utils.FilterArtists(critarial)
	selectedLocs := make(map[string]bool)
    for _, loc := range critarial.Locations {
        selectedLocs[loc] = true
    }

    // 2. Add Criteria and SelectedLocs to the struct being sent to the template
    pageData := struct {
        Artists         []model.Artist // Fixed the 'Atists' typo!
        LocationOptions []string
        Criteria        control_utils.FilterCriteria
        SelectedLocs    map[string]bool
    }{
        Artists:         filtered,
        LocationOptions: data.LocationOptions,
        Criteria:        critarial, // Send the user's inputs back!
        SelectedLocs:    selectedLocs,
    }
	err := RendersTemplates(w, http.StatusOK, "index.html", pageData)
	if err != nil {
		RenderError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}

// trivial helper: strconv.Atoi to atoi or return er
func atoiOrZero(str string) int {
	num, err := strconv.Atoi(str)
	if err != nil {
		return 0
	}
	return num
}

// HandleArtist is handler used to as response for an specific artist request.
// it check the url path and the request method  and get the artist id form the query param.
// Fetches all artist details if err error occur it call RenderError and returns
// if successful, it display artist details using the parsed template
func HandleArtist(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/artist" {
		RenderError(w, http.StatusNotFound, "Page Not Found")
		log.Println("404 page not found =>", r.URL.Path, "❌")
		return
	}

	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed, "405 | Method Not Allowed: Use GET")
		return
	}
	QueryParam := r.URL.Query()
	idStr := QueryParam.Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		RenderError(w, http.StatusBadRequest, "404 | Bad reuquest try something else")
		return
	}
	artist, err := control_utils.FetchArtist(id)
	if err != nil {
		if errors.Is(err, control_utils.Err404) {
			RenderError(w, http.StatusNotFound, "Bad Request Artist Not Found")
			return
		} else {
			RenderError(w, http.StatusInternalServerError, "Internal Server Error")
			fmt.Println("Error parsing template")
		}
		return
	}

	err = RendersTemplates(w, http.StatusOK, "artist.html", artist)
	if err != nil {
		RenderError(w, http.StatusInternalServerError, "Internal Server Error")
		fmt.Println("Error parsing template")
	}
}
