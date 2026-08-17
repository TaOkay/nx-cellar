package db

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type TitleAttributes struct {
	Id                string      `json:"id"`
	Name              string      `json:"name,omitempty"`
	Version           json.Number `json:"version,omitempty"`
	Region            string      `json:"region,omitempty"`
	ReleaseDate       int         `json:"releaseDate,omitempty"`
	ParsedReleaseDate string
	Publisher         string   `json:"publisher,omitempty"`
	IconUrl           string   `json:"iconUrl,omitempty"`
	Screenshots       []string `json:"screenshots,omitempty"`
	BannerUrl         string   `json:"bannerUrl,omitempty"`
	Description       string   `json:"description,omitempty"`
	Size              int      `json:"size,omitempty"`
	IsDemo            bool     `json:"isDemo,omitempty"`
}

type SwitchTitle struct {
	Attributes TitleAttributes
	Updates    map[int]string
	Dlc        map[string]TitleAttributes
}

type SwitchTitlesDB struct {
	TitlesMap map[string]*SwitchTitle
}

func CreateSwitchTitleDB(titlesFile io.Reader, versionsData map[string]map[int]string) (*SwitchTitlesDB, error) {
	//parse the titles objects
	var titles = map[string]TitleAttributes{}
	err := decodeToJsonObject(titlesFile, &titles)
	if err != nil {
		return nil, err
	}

	// Extract derived versions from titles.json update and DLC entries
	derivedUpdates, dlcVersions := ExtractDerivedVersions(titles)

	// Merge external versions data with derived versions
	var mergedVersions map[string]map[int]string
	if versionsData != nil && len(versionsData) > 0 {
		mergedVersions = MergeVersions(versionsData, derivedUpdates)
	} else {
		mergedVersions = MergeVersions(nil, derivedUpdates)
	}

	result := SwitchTitlesDB{TitlesMap: map[string]*SwitchTitle{}}
	for id, attr := range titles {
		id = strings.ToLower(id)

		//TitleAttributes id rules:
		//main TitleAttributes ends with 000
		//Updates ends with 800
		//Dlc adds 1 to 4th char starting from the right (always odd) and
		//have a running counter (starting with 001) in the 3 last chars
		switchTitle := &SwitchTitle{Dlc: map[string]TitleAttributes{}}
		idPrefix := id[0 : len(id)-3]
		if !(strings.HasSuffix(id, "000") || strings.HasSuffix(id, "800")) {
			intVar, _ := strconv.ParseUint(id[len(id)-4:len(id)-3], 16, 64)
			h := fmt.Sprintf("%x", intVar-1)
			idPrefix = id[0:len(id)-4] + h
		}

		if t, ok := result.TitlesMap[idPrefix]; ok {
			switchTitle = t
		}
		result.TitlesMap[idPrefix] = switchTitle

		// parse the release date to a date string
		prd := strconv.Itoa(attr.ReleaseDate)
		if len(prd) == 8 {
			attr.ParsedReleaseDate = prd[0:4] + "-" + prd[4:6] + "-" + prd[6:8]
		} else {
			attr.ParsedReleaseDate = prd
		}

		//process Updates
		if strings.HasSuffix(id, "800") {
			prefix := id[0 : len(id)-3]
			switchTitle.Updates = mergedVersions[prefix+"000"]
			continue
		}

		//process main TitleAttributes
		if strings.HasSuffix(id, "000") {
			switchTitle.Attributes = attr
			continue
		}

		//not an update, and not main TitleAttributes, so treat it as a DLC
		// Apply DLC version from derived versions if available
		if dlcVer, ok := dlcVersions[id]; ok {
			if currentVer, _ := attr.Version.Int64(); int(currentVer) < dlcVer {
				attr.Version = json.Number(strconv.Itoa(dlcVer))
			}
		}
		switchTitle.Dlc[id] = attr

	}

	return &result, nil
}
