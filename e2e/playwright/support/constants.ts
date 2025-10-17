// Copyright (c) 2020-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {UserState} from './types';

// eslint-disable-next-line no-process-env
export const baseURL = process.env.MM_SITE_URL || 'http://localhost:8065';
export const defaultTeam = 'rnd';
export const adminState: UserState = {
    username: 'shbae@tnitech.com',
    password: 'tnitech1',
    storageStatePath: 'adminStorageState.json',
};
export const userPrefix = 'hashtag-user';
export const userPassword = 'U$er-sample1';
export const channelPrefix = 'hashtag';
export const pluginID = 'com.tnitech.plugins.hashtag';
