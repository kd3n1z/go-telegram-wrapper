package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func postAndDecode[T any](httpClient *http.Client, url string, data any) (T, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return zero[T](), err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return zero[T](), err
	}

	return doRequestAndDecode[T](httpClient, req)
}

func getAndDecode[T any](httpClient *http.Client, url string) (T, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return zero[T](), err
	}

	return doRequestAndDecode[T](httpClient, req)
}

func doRequestAndDecode[T any](httpClient *http.Client, req *http.Request) (T, error) {
	var response struct {
		Ok          bool   `json:"ok"`
		Result      T      `json:"result"`
		ErrorCode   int    `json:"error_code"`
		Description string `json:"description"`
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)

	if err != nil {
		return response.Result, err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return response.Result, err
	}

	if !response.Ok {
		return response.Result, fmt.Errorf("api error: %d, %s", response.ErrorCode, response.Description)
	}

	return response.Result, nil
}
