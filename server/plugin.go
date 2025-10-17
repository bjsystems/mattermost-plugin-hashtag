package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// ListManager represents the logic on the lists
type ListManager interface {
	// GetHashtagList get all Hashtags
	GetHashtagList(teamId string) (*ListHashtag, error)
	PostHashtagList(teamId string, hashtag *ListHashtag) (bool, error)
}

// Plugin implements the interface expected by the Mattermost server to communicate between the server and plugin processes.
type Plugin struct {
	plugin.MattermostPlugin

	// configurationLock synchronizes access to the configuration.
	configurationLock sync.RWMutex

	router *mux.Router

	// configuration is the active plugin configuration. Consult getConfiguration and
	// setConfiguration for usage.
	configuration *Configuration
	store         ListStore

	listManager ListManager
}

func (p *Plugin) OnActivate() error {
	p.API.LogInfo("OnActive hook triggered")
	config := p.getConfiguration()
	if err := config.IsValid(); err != nil {
		return err
	}

	p.store = NewStore(p.API)

	p.listManager = NewListManager(p.API)

	p.initializeAPI()

	return nil
}

// 신규 메시지 작성 완료후 호출
func (p *Plugin) MessageHasBeenPosted(c *plugin.Context, post *model.Post) {
	// You can add your hashtag logic here
	p.StoreHashtagsFromPost(false, post, nil)
}

// 기존 메시지 수정 완료후 호출
func (p *Plugin) MessageHasBeenUpdated(c *plugin.Context, post *model.Post, oldPost *model.Post) {
	// You can add your hashtag logic here
	p.StoreHashtagsFromPost(false, post, oldPost)
}

// 기존 메시지 삭제 완료후 호출
func (p *Plugin) MessageHasBeenDeleted(c *plugin.Context, post *model.Post) {
	// You can add your hashtag logic here
	p.StoreHashtagsFromPost(true, post, nil)
}

func (p *Plugin) StoreHashtagsFromPost(isDelete bool, post *model.Post, oldPost *model.Post) {
	// Convert hashtags from post.Hashtags(ex, #hello #world) to ListHashtag
	if post.Hashtags != "" {
		// teamId 조회
		channel, err1 := p.API.GetChannel(post.ChannelId)
		if err1 != nil {
			msg := "Unable to get teamId from channelId"
			p.API.LogError(msg, "err", err1.Error())
			return
		}
		p.API.LogDebug(fmt.Sprintf(" Channel ID : %s, %s, Team Id: %s", channel.Id, channel.DisplayName, channel.TeamId))

		if channel.TeamId == "" {
			return
		}
		// kvstore에 기 등록된 hashtag를 조회
		allListHashtag, err := p.listManager.GetHashtagList(channel.TeamId)
		if err != nil {
			msg := "Unable to get hashtag list"
			p.API.LogError(msg, "err", err.Error())
			return
		}
		if oldPost != nil {
			for _, v := range strings.Split(oldPost.Hashtags, " ") {
				// p.API.LogDebug(fmt.Sprintf("Hashtag: %v", v))
				if (*allListHashtag)[v] != nil {
					(*allListHashtag)[v].Count -= 1
					if (*allListHashtag)[v].Channels[post.ChannelId] != nil {
						(*allListHashtag)[v].Channels[post.ChannelId].Count -= 1
					}
				}
				if (*allListHashtag)[v].Count <= 0 {
					delete(*allListHashtag, v)
				}
			}
		}
		// 신규 메시지 또는 수정된 메시지의 해시태그를 모두 더함
		// 삭제된 메시지의 해시태그는 모두 뺌
		addValue := 1
		if isDelete {
			addValue = -1
		}
		for _, v := range strings.Split(post.Hashtags, " ") {
			// p.API.LogDebug(fmt.Sprintf("Hashtag: %v", v))
			if (*allListHashtag)[v] != nil {
				(*allListHashtag)[v].Count += addValue
				if (*allListHashtag)[v].Channels[post.ChannelId] != nil {
					(*allListHashtag)[v].Channels[post.ChannelId].Count += addValue
				} else {
					channel := &Channel{
						ID:    post.ChannelId,
						Name:  channel.DisplayName, // 채널 이름은 추후에 채널ID로 조회해서 넣어주기
						Count: 1,
					}
					(*allListHashtag)[v].Channels[post.ChannelId] = channel
				}
			} else {
				channel := &Channel{
					ID:    post.ChannelId,
					Name:  channel.DisplayName, // 채널 이름은 추후에 채널ID로 조회해서 넣어주기
					Count: 1,
				}
				h := &Hashtag{
					Tag:      v,
					Count:    1,
					Channels: make(map[string]*Channel),
				}
				h.Channels[post.ChannelId] = channel
				(*allListHashtag)[v] = h

			}
			if (*allListHashtag)[v].Count <= 0 {
				delete(*allListHashtag, v)
			}
		}

		_, err = p.listManager.PostHashtagList(channel.TeamId, allListHashtag)
		if err != nil {
			p.API.LogError("err", err.Error())
			return
		}
	}
}

func (p *Plugin) OnDeactivate() error {
	return nil
}

func (p *Plugin) initializeAPI() {
	p.router = mux.NewRouter()
	p.router.Use(p.withRecovery)

	s := p.router.PathPrefix(APIPrefix).Subrouter()

	s.HandleFunc("/{teamId:[A-Za-z0-9]+}/lists", p.checkAuth(p.handleLists)).Methods(http.MethodGet)
	s.HandleFunc("/{teamId:[A-Za-z0-9]+}/posts", p.checkAuth(p.handleExistedPosts)).Methods(http.MethodGet)

	// 404 handler
	s.Handle("{anything:.*}", http.NotFoundHandler())
}

func (p *Plugin) checkAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("Mattermost-User-ID")
		if userID == "" {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		handler(w, r)
	}
}

func (p *Plugin) handleLists(w http.ResponseWriter, r *http.Request) {
	// userID := r.Header.Get("Mattermost-User-ID")

	teamId := mux.Vars(r)["teamId"]
	p.API.LogDebug("teamId : " + teamId)

	allListHashtag, err := p.listManager.GetHashtagList(teamId)
	if err != nil {
		msg := "Unable to get hashtag list"
		p.API.LogError(msg, "err", err.Error())
		p.handleErrorWithCode(w, http.StatusInternalServerError, msg, err)
		return
	}

	// map[string]*Hashtag -> []*Hashtag로 변환
	var hashtagList []*Datum
	for _, v := range *allListHashtag {
		hashtagList = append(hashtagList, &Datum{
			Text:  v.Tag,
			Value: v.Count,
		})
	}

	// Sort hashtagList by Text ascending
	sort.Slice(hashtagList, func(i, j int) bool {
		if hashtagList[i].Text == hashtagList[j].Text {
			return hashtagList[i].Text < hashtagList[j].Text
		}
		return hashtagList[i].Text < hashtagList[j].Text
	})

	allListHashtagJSON, err := json.Marshal(hashtagList)
	if err != nil {
		msg := "Unable marhsal all lists hashtags to json"
		p.API.LogError(msg, "err", err.Error())
		p.handleErrorWithCode(w, http.StatusInternalServerError, msg, err)
		return
	}

	_, err = w.Write(allListHashtagJSON)
	if err != nil {
		p.API.LogError("Unable to write json response while listing hashtags err=" + err.Error())
	}
}

// handleExistedPosts handles the HTTP request and delegates to the service layer.
func (p *Plugin) handleExistedPosts(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("Mattermost-User-ID")
	teamId := mux.Vars(r)["teamId"]

	postLists, err := p.getExistedPostsService(teamId, userID)
	if err != nil {
		p.API.LogError("Error searching posts in team", "err", err.Error())
		p.handleErrorWithCode(w, http.StatusInternalServerError, "Error searching posts", err)
		return
	}

	postListsJSON, marshalErr := json.Marshal(postLists)
	if marshalErr != nil {
		p.API.LogError("Unable to marshal post lists", "err", marshalErr.Error())
		p.handleErrorWithCode(w, http.StatusInternalServerError, "Unable to marshal post lists", marshalErr)
		return
	}
	_, writeErr := w.Write(postListsJSON)
	if writeErr != nil {
		p.API.LogError("Unable to write json response while listing posts err=" + writeErr.Error())
	}
}

// getExistedPostsService contains the business logic for fetching and processing posts.
func (p *Plugin) getExistedPostsService(teamId string, userID string) ([]*ResultStore, error) {
	p.API.LogDebug("getExistedPostsService called")

	var resultStores []*ResultStore

	if teamId == "" || userID == "" {
		return nil, fmt.Errorf("teamId is required")
	}

	channels, err := p.API.GetChannelsForTeamForUser(teamId, userID, false) // 팀의 모든 채널을 캐시에 로드
	if err != nil {
		p.API.LogError("Error getting channels for team", "err", err.Error())
		return nil, err
	}
	p.API.LogDebug(fmt.Sprintf("Found %d channels", len(channels)))
	for _, channel := range channels {
		resultStore := &ResultStore{
			ChannelId:   channel.Id,
			ChannelName: channel.DisplayName,
		}

		pos := 0
		plus := 100
		total := 0
		for {
			postLists, err := p.API.GetPostsForChannel(channel.Id, pos, pos+plus) // 각 채널의 최근 게시물을 캐시에 로드
			if err != nil {
				p.API.LogError("Error getting posts for channel", "channelId", channel.Id, "err", err.Error())
				return nil, err
			}
			if len(postLists.Posts) > 0 {
				for _, post := range postLists.Posts {
					p.StoreHashtagsFromPost(false, post, nil)
				}
				pos += plus + 1
			} else {
				break
			}
		}
		resultStore.Count = total
		resultStores = append(resultStores, resultStore)

		p.API.LogDebug(fmt.Sprintf("Found %d posts in channel %s/%s", total, channel.Id, channel.DisplayName))
	}

	return resultStores, nil
}

func GetNextDay(dateStr string) string {
	if dateStr == "" {
		dateStr = "2900-12-31"
	}
	date, _ := time.Parse("2006-01-02", dateStr)
	return date.AddDate(0, 0, 1).Format("2006-01-02")
}

// 이전 날 가져오기
func GetPreviousDay(dateStr string) string {
	if dateStr == "" {
		dateStr = "1900-01-01"
	}
	date, _ := time.Parse("2006-01-02", dateStr)
	return date.AddDate(0, 0, -1).Format("2006-01-02")
}

func (p *Plugin) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if x := recover(); x != nil {
				p.API.LogWarn("Recovered from a panic",
					"url", r.URL.String(),
					"error", x,
					"stack", string(debug.Stack()))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func (p *Plugin) handleErrorWithCode(w http.ResponseWriter, code int, errTitle string, err error) {
	w.WriteHeader(code)
	b, _ := json.Marshal(struct {
		Error   string `json:"error"`
		Details string `json:"details"`
	}{
		Error:   errTitle,
		Details: err.Error(),
	})
	_, _ = w.Write(b)
}

// ServeHTTP demonstrates a plugin that handles HTTP requests by greeting the world.
func (p *Plugin) ServeHTTP(c *plugin.Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	p.router.ServeHTTP(w, r)
}

// See https://developers.mattermost.com/extend/plugins/server/reference/
