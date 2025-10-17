import {Store, Action} from 'redux';

import {GlobalState} from '@mattermost/types/lib/store';

import manifest from '@/manifest';

import {PluginRegistry} from '@/types/mattermost-webapp';

import SidebarRight from '@/components/sidebar_right';
import ChannelHeaderButton from '@/components/buttons/channel_header_button';

export default class Plugin {
    // eslint-disable-next-line @typescript-eslint/no-unused-vars, @typescript-eslint/no-empty-function
    public async initialize(
      registry: PluginRegistry,
      store: Store<GlobalState,
      Action<Record<string, unknown>>>
    ) {
        // @see https://developers.mattermost.com/extend/plugins/webapp/reference/
      const {showRHSPlugin} = registry.registerRightHandSidebarComponent(SidebarRight, 'Hash Tag');

      // 우측 사이드 바에 Dayoff 버튼을 추가한다.
      registry.registerChannelHeaderButtonAction(
        <ChannelHeaderButton/>,
        () => {
          // telemetry('channel_header_click');
          store.dispatch(showRHSPlugin);
        },
        'HashTag',
        'Open HashTag',
      );
    }
}

declare global {
    interface Window {
        registerPlugin(pluginId: string, plugin: Plugin): void
    }
}

window.registerPlugin(manifest.id, new Plugin());
