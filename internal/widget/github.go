package widgets

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type githubResponse struct {
	Data struct {
		Viewer struct {
			PullRequests struct {
				TotalCount int `json:"totalCount"`
			} `json:"pullRequests"`
		} `json:"viewer"`
	} `json:"data"`
}

func GetPendingPullRequestAmount(GithubToken string) int {

	jsonData := []byte(`{
		"query": "query { viewer { pullRequests(states: OPEN) { totalCount } } }"
	}`)

	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+GithubToken)

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return 0
	}

	defer resp.Body.Close()

	var result githubResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return 0
	}

	return result.Data.Viewer.PullRequests.TotalCount
}
