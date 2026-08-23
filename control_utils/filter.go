// Build the checkbox list once, alongside my other indexes

package control_utils

import (
	"groupie-tracker/data"
	"groupie-tracker/model"
	"slices"
	"strconv"
	"strings"
)

func BuildLocationOptions() {
	countrySet := make(map[string]bool)
	for _, artist := range data.ArtistByID {
		for _, loc := range artist.Location.Locations {
			parts := strings.Split(loc, "-")
			Country := Totitle(parts[len(parts)-1])
			countrySet[Country] = true
		}
	}
	data.LocationOptions = nil
	for country := range countrySet {
		data.LocationOptions = append(data.LocationOptions, country)
	}
}

type FilterCriteria struct {
	CreationMin, CreationMax int
	AlbumMin, AlbumMax       int // parsed year from FirstAlbum
	MembersMin, MembersMax   int
	Locations                []string // selected checkboxes, lowercased
}

func extractYear(falbum string) int {
	parts := strings.Split(falbum, "-")
	year, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return 0
	}
	return year
}
func FilterArtists(c FilterCriteria) []model.Artist {
	var results []model.Artist
	for _, artist := range data.CombinedData.Artists {
		// We can still use the map to get the fully fleshed-out artist data
		fullArtist := data.ArtistByID[artist.ID]
		if c.CreationMin != 0 && fullArtist.CreationDate < c.CreationMin {
			continue
		}
		if c.CreationMax != 0 && fullArtist.CreationDate > c.CreationMax {
			continue
		}
		albumYear := extractYear(fullArtist.FirstAlbum) // helper: parse "12-08-1968" -> 1968
		if c.AlbumMin != 0 && albumYear < c.AlbumMin {
			continue
		}
		if c.AlbumMax != 0 && albumYear > c.AlbumMax {
			continue
		}
		if c.MembersMin != 0 && len(fullArtist.Members) < c.MembersMin {
			continue
		}
		if c.MembersMax != 0 && len(fullArtist.Members) > c.MembersMax {
			continue
		}
		if len(c.Locations) > 0 && !artistMatchesAnyLocation(fullArtist, c.Locations) {
			continue
		}
		results = append(results, artist)
	}
	return results
}

func artistMatchesAnyLocation(artist model.Artist, selected []string) bool {
	for _, loc := range artist.Location.Locations {
		parts := strings.Split(strings.ToLower(loc), "-")
		for _, sel := range selected {
			if slices.Contains(parts, strings.ToLower(sel)) {
				return true
			}
		}
	}
	return false
}
