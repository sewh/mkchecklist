package memos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func ensureApiPath(inUrl string) (string, error) {
	u, err := url.Parse(inUrl)
	if err != nil {
		return "", err
	}

	u.Path = "api/v1/memos"

	return u.String(), nil
}

func CreatePost(url, authToken, content string) error {
	// create a normalised API url
	apiUrl, err := ensureApiPath(url)
	if err != nil {
		return fmt.Errorf("error parsing url: %w", err)
	}

	// create the json payload
	payload := map[string]any{
		"visibility": "PROTECTED",
		"state":      "NORMAL",
		"content":    content,
	}

	jsonPayload, err := json.MarshalIndent(&payload, "", "  ")
	if err != nil {
		panic(err) // we should never get this
	}
	// create a request
	request, err := http.NewRequest("POST", apiUrl, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authToken))
	request.Header.Set("Content-Type", "application/json")

	// send the request!
	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("error when making http request: %w", err)
	}

	if resp.StatusCode != 200 {
		return fmt.Errorf("did not get 200 OK from the server. got: %d", resp.StatusCode)
	}

	return nil
}
