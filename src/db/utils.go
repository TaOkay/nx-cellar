package db

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"
)

type ProgressUpdater interface {
	UpdateProgress(curr int, total int, message string)
}

func LoadAndUpdateFile(url string, filePath string, etag string) (*os.File, string, error) {

	//create file if not exist
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		_, err = os.Create(filePath)
		if err != nil {
			zap.S().Errorf("Failed to create file %v - %v\n", filePath, err)
			return nil, "", err
		}
	}

	var file *os.File = nil

	//try to check if there is a new version
	//if so, save the file
	data, newEtag, err := downloadBytesFromUrl(url, etag)
	if err == nil {
		// Validate content structure (supports JSON and pipe-delimited formats)
		isValid := false
		if len(data) > 0 {
			trimmed := bytes.TrimLeft(data, " \t\n\r")
			if len(trimmed) > 0 && trimmed[0] == '{' {
				// JSON format - validate structure
				var test map[string]interface{}
				err = decodeToJsonObject(bytes.NewReader(data), &test)
				isValid = (err == nil)
			} else if len(trimmed) > 0 && trimmed[0] == '[' {
				// JSON array format - validate structure
				var test []interface{}
				err = decodeToJsonObject(bytes.NewReader(data), &test)
				isValid = (err == nil)
			} else {
				// Pipe-delimited format - validate has header
				isValid = bytes.HasPrefix(trimmed, []byte("id|")) || bytes.HasPrefix(trimmed, []byte("Id|")) || bytes.HasPrefix(trimmed, []byte("ID|"))
			}
		}
		if isValid {
			file, err = saveFile(data, filePath)
			etag = newEtag
		} else {
			zap.S().Infof("ignoring new update [%v], reason - [unrecognized file format]", url)
		}
	} else {
		zap.S().Infof("file [%v] was not downloaded, reason - [%v]", url, err)
	}

	if file == nil {
		//load file
		file, err = os.Open(filePath)
		if err != nil {
			zap.S().Infof("ignoring new update [%v], reason - [malformed json file]", url)
			return nil, "", err
		}

		fileInfo, err := os.Stat(filePath)
		if err != nil || fileInfo.Size() == 0 {
			zap.S().Infof("Local file is empty, or corrupted")
			return nil, "", errors.New("unable to download switch titles db")
		}
	}

	return file, etag, err
}

func decodeToJsonObject(reader io.Reader, target interface{}) error {
	err := json.NewDecoder(reader).Decode(target)
	return err
}

func downloadBytesFromUrl(url string, etag string) ([]byte, string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("If-None-Match", etag)
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 3 * time.Second,
		}).DialContext,
	}
	client := http.Client{
		Transport: transport,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode >= 400 {
		return nil, "", errors.New("got a non 200 response - " + resp.Status)
	}
	defer resp.Body.Close()
	//getting the new etag
	etag = resp.Header.Get("Etag")

	if resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, "", err
		}
		return body, etag, nil
	}

	return nil, "", errors.New("no new updates")
}

func saveFile(data []byte, fileName string) (*os.File, error) {

	err := os.WriteFile(fileName, data, 0644)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	return file, nil
}
