import manifest from '@/manifest';
import {RootState} from '@/reducers';

const {id: pluginId} = manifest;

const getPluginState = (state: ReduxState) => state[`plugins-${pluginId}`] || {};
