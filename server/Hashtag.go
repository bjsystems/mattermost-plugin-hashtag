package main

import (
	"encoding/json"
)

type Hashtag struct {
	Tag      string              `json:"tag"`
	Count    int                 `json:"count"`
	Channels map[string]*Channel `json:"channels"`
}

type Channel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Datum struct {
	Text  string `json:"text"`
	Value int    `json:"value"`
}

type ResultStore struct {
	ChannelId   string    `json:"channel_id"`
	ChannelName string    `json:"channel_name"`
	Count       int       `json:"count"`
	Hashtags    []Hashtag `json:"hashtags"`
}

type ListHashtag map[string]*Hashtag

func DecodeListFromByte(b []byte) (*ListHashtag, error) {
	lists := ListHashtag{}
	if b == nil {
		return &lists, nil
	}
	if err := json.Unmarshal(b, &lists); err != nil {
		return nil, err
	}
	return &lists, nil
}

func EncodeListToByte(m *ListHashtag) []byte {
	if m == nil {
		return []byte{}
	}

	b, _ := json.Marshal(m)
	return b
}
