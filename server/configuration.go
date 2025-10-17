package main

import (
	"fmt"
	"reflect"

	"github.com/pkg/errors"
)

// configuration captures the plugin's external configuration as exposed in the Mattermost server
// configuration, as well as values computed from the configuration. Any public fields will be
// deserialized from the Mattermost server configuration in OnConfigurationChange.
//
// As plugins are inherently concurrent (hooks being called asynchronously), and the plugin
// configuration can change at any time, access to the configuration must be synchronized. The
// strategy used in this plugin is to guard a pointer to the configuration, and clone the entire
// struct whenever it changes. You may replace this with whatever strategy you choose.
//
// If you add non-reference types to your configuration struct, be sure to rewrite Clone as a deep
// copy appropriate for your types.
type Configuration struct {
	UserID   string `json:"userID"`
	UserName string `json:"userName"`
	TeamID   string `json:"teamID"`
	TeamName string `json:"teamName"`
	ClearKV  bool   `json:"clearKV"`
}

// Clone shallow copies the configuration. Your implementation may require a deep copy if
// your configuration has reference types.
func (c *Configuration) Clone() *Configuration {
	var clone = *c
	return &clone
}

func (c *Configuration) IsValid() error {
	return nil
}

// getConfiguration retrieves the active configuration under lock, making it safe to use
// concurrently. The active configuration may change underneath the client of this method, but
// the struct returned by this API call is considered immutable.
func (p *Plugin) getConfiguration() *Configuration {
	p.configurationLock.RLock()
	defer p.configurationLock.RUnlock()

	if p.configuration == nil {
		return &Configuration{}
	}

	return p.configuration
}

// setConfiguration replaces the active configuration under lock.
//
// Do not call setConfiguration while holding the configurationLock, as sync.Mutex is not
// reentrant. In particular, avoid using the plugin API entirely, as this may in turn trigger a
// hook back into the plugin. If that hook attempts to acquire this lock, a deadlock may occur.
//
// This method panics if setConfiguration is called with the existing configuration. This almost
// certainly means that the configuration was modified without being cloned and may result in
// an unsafe access.
func (p *Plugin) setConfiguration(configuration *Configuration) {
	p.configurationLock.Lock()
	defer p.configurationLock.Unlock()

	if configuration != nil && p.configuration == configuration {
		// Ignore assignment if the configuration struct is empty. Go will optimize the
		// allocation for same to point at the same memory address, breaking the check
		// above.
		if reflect.ValueOf(*configuration).NumField() == 0 {
			return
		}

		panic("setConfiguration called with the existing configuration")
	}

	p.configuration = configuration
}

// OnConfigurationChange is invoked when configuration changes may have been made.
func (p *Plugin) OnConfigurationChange() error {
	var configuration = new(Configuration)

	// Load the public configuration fields from the Mattermost server configuration.
	if err := p.API.LoadPluginConfiguration(configuration); err != nil {
		return errors.Wrap(err, "failed to load plugin configuration")
	}

	// 플러그인 배포(설치) 시에는 동작하지 않도록 처리
	if p.store == nil {
		return fmt.Errorf("store is not set. skipping configuration logic")
	}

	p.API.LogDebug(fmt.Sprintf("OnConfigurationChange, UserName : %s, TeamID : %s, ClearKV : %v",
		configuration.UserName, configuration.TeamID, configuration.ClearKV))

	// KV Store 초기화
	if configuration.UserName == "" {
		return fmt.Errorf("must be set Username ")
	} else if configuration.TeamID == "" {
		return fmt.Errorf("must be set Team ID")
	}

	user, err := p.API.GetUserByUsername(configuration.UserName) // UserID 존재하는지 확인
	if err != nil {
		return fmt.Errorf("cannot find user by given username")
	}
	configuration.UserID = user.Id
	if configuration.ClearKV {
		p.API.KVDeleteAll() // KV Store 초기화
	} else if configuration.TeamID != "" {
		p.API.KVDelete(listKeyPrefix + configuration.TeamID)                 // KV Store 초기화 by TeamID
		p.getExistedPostsService(configuration.TeamID, configuration.UserID) // TeamID, UserID로 기존 포스트에서 해시태그 수집
	}

	p.setConfiguration(configuration)

	return nil
}
