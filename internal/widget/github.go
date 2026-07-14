package widgets

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type PullRequest struct {
	Title       string `json:"title"`
	Url         string `json:"url"`
	CreatedAt   string `json:"createdAt"`
	BaseRefName string `json:"baseRefName"` // Branche cible (Target)
	HeadRefName string `json:"headRefName"` // Branche source (Merging)
}

type githubPrCountResponse struct {
	Data struct {
		Viewer struct {
			PullRequests struct {
				TotalCount int `json:"totalCount"`
			} `json:"pullRequests"`
		} `json:"viewer"`
	} `json:"data"`
}

type githubPRResponse struct {
	Data struct {
		Viewer struct {
			PullRequests struct {
				// C'est ici qu'on récupère notre liste !
				Nodes []PullRequest `json:"nodes"`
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

	var result githubPrCountResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return 0
	}

	return result.Data.Viewer.PullRequests.TotalCount
}

func GetPendingPullRequestDetails(GithubToken string) []PullRequest {

	jsonData := []byte(`{
		"query": "query { viewer { pullRequests(states: OPEN, first: 5) { nodes { title url createdAt baseRefName headRefName } } } }"
	}`)

	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+GithubToken)

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var result githubPRResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil
	}

	return result.Data.Viewer.PullRequests.Nodes
}
