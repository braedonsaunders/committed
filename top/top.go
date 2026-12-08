package top

import (
	"errors"
	"fmt"

	"most-active-github-users-counter/github"
	"most-active-github-users-counter/net"
)

func GithubTop(options Options) (github.GithubSearchResults, error) {
	var token = options.Token
	if token == "" {
		return github.GithubSearchResults{}, errors.New("Missing GITHUB token")
	}

	query := "type:user"
	for _, location := range options.Locations {
		query = fmt.Sprintf("%s location:%s", query, location)
	}

	for _, location := range options.ExcludeLocations {
		query = fmt.Sprintf("%s -location:%s", query, location)
	}

	var client = github.NewGithubClient(net.TokenAuth(token))
	users, err := client.SearchUsers(github.UserSearchQuery{Q: query, Sort: "followers", Order: "desc", MaxUsers: options.ConsiderNum})
	if err != nil {
		return github.GithubSearchResults{}, err
	}
	return users, nil
}

// Query is the user search for the locations.
func Query(options Options) string {
	query := "type:user"
	for _, location := range options.Locations {
		query = fmt.Sprintf("%s location:%s", query, location)
	}
	for _, location := range options.ExcludeLocations {
		query = fmt.Sprintf("%s -location:%s", query, location)
	}
	return query
}

// CollectProfiles loads every metric of the ConsiderNum most-followed users
// of the locations, with no caps.
func CollectProfiles(options Options, workers int) (github.Collection, error) {
	if options.Token == "" {
		return github.Collection{}, errors.New("Missing GITHUB token")
	}
	client := github.NewGithubClient(net.TokenAuth(options.Token))
	return client.CollectProfiles(Query(options), options.ConsiderNum, workers)
}

type Options struct {
	Token            string
	Locations        []string
	ExcludeLocations []string
	Amount           int
	ConsiderNum      int
	PresetTitle      string
	PresetChecksum   string
}
