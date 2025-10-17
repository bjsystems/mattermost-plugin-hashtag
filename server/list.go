package main

import (
	"github.com/mattermost/mattermost/server/public/plugin"
)

type ListStore interface {
	GetList(teamId string) (*ListHashtag, error)
	StoreHashtag(teamId string, hashtag *ListHashtag) (bool, error)
}

type listManager struct {
	store ListStore
	api   plugin.API
}

func NewListManager(api plugin.API) ListManager {
	return &listManager{
		store: NewStore(api),
		api:   api,
	}
}

func (l *listManager) GetHashtagList(teamId string) (*ListHashtag, error) {
	hashtags, err := l.store.GetList(teamId)
	if err != nil {
		return nil, err
	}

	return hashtags, nil
}

func (l *listManager) PostHashtagList(teamId string, hashtag *ListHashtag) (bool, error) {
	ok, err := l.store.StoreHashtag(teamId, hashtag)
	if err != nil {
		return false, err
	}

	return ok, nil
}
