package healthcheck

import (
	"fmt"
	"net/http"
)

func (h *healthCheck) AdaptorHealthCheck() error {
	url := "https://hqkzntajki.execute-api.ap-southeast-1.amazonaws.com/prd-adaptor-binance-stg"
	fullUrl := fmt.Sprintf("%s%s", url, h.path)
	req, err := http.NewRequest(h.method, fullUrl, nil)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("adaptor health check failed with status code: %d", resp.StatusCode)
	}

	return nil
}
