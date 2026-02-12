package healthcheck

import (
	"fmt"
	"net/http"
)

func (h *healthCheck) BotBnHealthCheck() error {
	url := "https://8sgyn54v3b.execute-api.ap-southeast-1.amazonaws.com/prd-bnbot-gw-stage"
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
		return fmt.Errorf("bot bn health check failed with status code: %d", resp.StatusCode)
	}

	return nil
}
