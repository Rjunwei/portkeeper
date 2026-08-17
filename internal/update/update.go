package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"portkeeper/internal/model"
)

const Version = "0.1.0"

func Check(repo string) (model.UpdateInfo, error) {
	info := model.UpdateInfo{Current: Version}
	if repo == "" {
		return info, nil
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", strings.TrimPrefix(repo, "https://github.com/"))
	c := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("User-Agent", "PortKeeper/"+Version)
	resp, err := c.Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return info, fmt.Errorf("github %s", resp.Status)
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		URL    string `json:"html_url"`
		Notes  string `json:"body"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return info, err
	}
	info.Latest = strings.TrimPrefix(rel.Tag, "v")
	info.URL = rel.URL
	info.Notes = rel.Notes
	info.Available = info.Latest != "" && info.Latest != info.Current
	return info, nil
}
