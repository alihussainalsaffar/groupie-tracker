package groupie

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

func TmplHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(404)
		HandleErrorPage(w, 404)
		return
	}

	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		HandleErrorPage(w, 405)
		return
	}

	searchRaw := r.FormValue("search")
	searchSp := strings.Fields(searchRaw)
	searchRaw = strings.Join(searchSp, " ")
	search := strings.ToLower(strings.TrimSpace(searchRaw))

	artists := ApiArtists()
	locs := ApiLocations()

	locsByID := make(map[int][]string)
	for _, l := range locs {
		locsByID[l.ID] = l.Locations
	}

	containsFold := func(hay, needle string) bool {
		return strings.Contains(strings.ToLower(hay), strings.ToLower(needle))
	}

	var ArrOfArtists []Artists
	seen := make(map[int]bool)
	isSearch := true

	for _, artist := range artists {
		if search == "" {
			ArrOfArtists = append(ArrOfArtists, artist)
			isSearch = false
			continue
		}

		if containsFold(artist.Name, search) {
			if !seen[artist.ID] {
				ArrOfArtists = append(ArrOfArtists, artist)
				seen[artist.ID] = true
			}
			continue
		}

		for _, m := range artist.Members {
			if containsFold(m, search) {
				if !seen[artist.ID] {
					ArrOfArtists = append(ArrOfArtists, artist)
					seen[artist.ID] = true
				}
				break
			}
		}

		for _, loc := range locsByID[artist.ID] {
			if containsFold(loc, search) {
				if !seen[artist.ID] {
					ArrOfArtists = append(ArrOfArtists, artist)
					seen[artist.ID] = true
				}
				break
			}
		}

		if containsFold(artist.FirstAlbum, search) {
			if !seen[artist.ID] {
				ArrOfArtists = append(ArrOfArtists, artist)
				seen[artist.ID] = true
			}
			continue
		}

		if containsFold(strconv.Itoa(artist.CreationDate), search) {
			if !seen[artist.ID] {
				ArrOfArtists = append(ArrOfArtists, artist)
				seen[artist.ID] = true
			}
			continue
		}
	}

	suggestions := ApiSuggestions(artists, locs)

	data := PageData{
		Artists:     ArrOfArtists,
		Suggestions: suggestions,
		IsSearch:    isSearch,
	}

	tmpl, err := template.ParseFiles("../../frontend/index.html")
	if err != nil {
		w.WriteHeader(500)
		HandleErrorPage(w, 500)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		w.WriteHeader(500)
		HandleErrorPage(w, 500)
		return
	}
}
