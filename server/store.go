package main

import (
	"github.com/mattermost/mattermost/server/public/plugin"
)

type listStore struct {
	api plugin.API
}

func NewStore(api plugin.API) ListStore {
	store := &listStore{
		api: api,
	}
	return store
}

func (l *listStore) GetList(teamId string) (*ListHashtag, error) {
	b, err := l.api.KVGet(listKeyPrefix + teamId)
	if err != nil {
		return nil, err
	}

	lists, err1 := DecodeListFromByte(b)
	if err1 != nil {
		return nil, err1
	}
	return lists, nil

}

func (l *listStore) StoreHashtag(teamId string, hashtag *ListHashtag) (bool, error) {
	b := EncodeListToByte(hashtag)
	if err := l.api.KVSet(listKeyPrefix+teamId, b); err != nil {
		return false, err
	}
	return true, nil
}
