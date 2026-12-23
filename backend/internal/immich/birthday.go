package immich

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const peoplePageSize = 1000

type person struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	BirthDate *string `json:"birthDate"`
	IsHidden  bool    `json:"isHidden"`
}

func IsBirthday(birthDate string, today time.Time) bool {
	birthDate = strings.TrimSpace(birthDate)
	if len(birthDate) < 10 {
		return false
	}
	parsed, err := time.Parse("2006-01-02", birthDate[:10])
	if err != nil {
		return false
	}
	return parsed.Month() == today.Month() && parsed.Day() == today.Day()
}

func (c *Client) SlideshowURLs(ctx context.Context, size int, today time.Time) ([]string, error) {
	people, err := c.birthdayPeople(ctx, today)
	if err != nil {
		log.Printf("birthday scan failed, using random photos: %s", err)
		return c.RandomImageURLs(ctx, size)
	}
	if len(people) == 0 {
		return c.RandomImageURLs(ctx, size)
	}

	ids := make([]string, 0, len(people))
	names := make([]string, 0, len(people))
	for _, person := range people {
		ids = append(ids, person.ID)
		if person.Name != "" {
			names = append(names, person.Name)
		} else {
			names = append(names, person.ID)
		}
	}
	log.Printf("playing birthday photos for %s", strings.Join(names, ", "))

	urls, err := c.randomAssetURLs(ctx, size, ids)
	if err != nil {
		return nil, err
	}
	if len(urls) == 0 {
		log.Printf("no photos for birthday people, using random photos")
		return c.RandomImageURLs(ctx, size)
	}
	return urls, nil
}

func (c *Client) birthdayPeople(ctx context.Context, today time.Time) ([]person, error) {
	var matches []person
	for page := 1; page <= 20; page++ {
		query := url.Values{}
		query.Set("page", fmt.Sprintf("%d", page))
		query.Set("size", fmt.Sprintf("%d", peoplePageSize))
		body, status, err := c.get(ctx, "/people?"+query.Encode())
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("immich people: status %d: %s", status, truncate(body))
		}

		var response struct {
			People      []person `json:"people"`
			HasNextPage bool     `json:"hasNextPage"`
		}
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("immich people: %w", err)
		}
		for _, person := range response.People {
			if person.IsHidden || person.BirthDate == nil || !assetIDPattern.MatchString(person.ID) {
				continue
			}
			if IsBirthday(*person.BirthDate, today) {
				matches = append(matches, person)
			}
		}
		if response.HasNextPage {
			continue
		}
		if len(response.People) < peoplePageSize {
			break
		}
	}
	return matches, nil
}

func (c *Client) get(ctx context.Context, path string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-api-key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("immich %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if len(body) > maxBody {
		return nil, resp.StatusCode, fmt.Errorf("immich %s: response too large", path)
	}
	return body, resp.StatusCode, nil
}
