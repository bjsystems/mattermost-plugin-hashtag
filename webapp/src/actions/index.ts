import React, {useEffect, useMemo, useState} from 'react';
import {useDispatch} from 'react-redux';
import * as TeamsSelector from 'mattermost-redux/selectors/entities/teams';
import * as SearchSelector from 'mattermost-redux/selectors/entities/search';
import * as UsersActions from 'mattermost-redux/actions/users';
import * as SearchActions from 'mattermost-redux/actions/search';
import {Client4} from 'mattermost-redux/client';

import {
  SET_CONFIG,
  GET_HASHTAG_LIST,
} from './types'
import { Posts } from 'mattermost-redux/constants';

import { getBaseUrls } from '@/lib/utils';

const searchPosts2 = () => {
  return async (doDispatch, getState) => {
    const search = SearchSelector.getCurrentSearchForCurrentTeam(getState());
  };
};

const searchPosts = (terms: string) => {
  return async (doDispatch, getState) => {
    const team = TeamsSelector.getCurrentTeam(getState());
    if (team && team.id) {
      try {
        const result = await Client4.searchPosts(team.id, terms, false);
        console.log('searchPosts', team.id, terms, result);
        return result;
      } catch (error) {
        console.error('searchPosts error', error);
        throw error;
      }
    }
  };
};

// search posts by hashtag using Backend API
const searchHashtag = (hashtag: string) => {
  return async (doDispatch, getState) => {
    const team = TeamsSelector.getCurrentTeam(getState());
    const {data} = await doDispatch(SearchActions.searchPosts(
      team.id, // teamId or empty string for all teams
      hashtag.startsWith('#') ? hashtag : `#${hashtag}`,
      false, // isOrSearch
      false, // isCaseSensitive
    ));
    console.log('searchHashtag', team, hashtag, data);
    return data;
  };
};

const getHashtagListsInTeam = async(teamId: string) => {
  let data;
  try {
    const pluginApiBaseUrl = getBaseUrls().pluginApiBaseUrl;
    const resp = await fetch(`${pluginApiBaseUrl}/${teamId}/lists`, Client4.getOptions({
        method: 'get',
    }));
    data = await resp.json();
    console.log('getHashtagListsInTeam', teamId, data);
  } catch (error) {
    return {error};
  }

  return data;
};

export {
  searchPosts,
  searchPosts2,
  searchHashtag,
  getHashtagListsInTeam,
};
