import React, {useState, useCallback} from 'react';
import {useDispatch} from 'react-redux';
import {Store, Action} from 'redux';
import {ThunkDispatch} from 'redux-thunk';

import './siderbar_right.scss';

import {
  searchHashtag,
  getHashtagListsInTeam,
} from '@/actions';
import WordCloud from '@/components/cloud/word_cloud';
import WordTable from '@/components/cloud/word_table';

type Props = {
}

export function renderView(props) {
  return (
    <div
      {...props}
      className='scrollbar--view'
    />);
}
export function renderThumbHorizontal(props) {
  return (
    <div
      {...props}
      className='scrollbar--horizontal'
    />);
}

export function renderThumbVertical(props) {
  return (
    <div
      {...props}
      className='scrollbar--vertical'
    />);
}

interface Datum {
  text: string;
  value: number;
}

const SiderbarRight = (props: Props) => {
  const store: Store = (window as any).store;
  const state = store.getState();
  const currentMMUserId = state.entities.users.currentUserId;
  const currentUser = state.entities.users.profiles[currentMMUserId];
  const userId = currentUser?.username;
  const teamId = state.entities.teams.currentTeamId;
  console.log('sideerbarRight user : ', currentMMUserId, userId, teamId, currentUser);

  const [selectedMenu, setSelectedMenu] = useState('');
  // Hooks
  const dispatch: ThunkDispatch<any, any, Action> = useDispatch();

  const listHeader = 'My';

  const [hashtags, setHashtags] = useState<Datum[]>([]);

  React.useEffect(() => {
    const fetchHashtags = async () => {
      const result = await getHashtagListsInTeam(teamId);
      setHashtags(result || []);
    };
    fetchHashtags();
  }, [teamId]);

  const fontSize = useCallback((word: any) => 10 + Math.sqrt(word.value) * 10, []);
  const rotate = useCallback((word: any) => Math.random() * 360, []);
  // const fill = useCallback((d, i) => scaleOrdinal(schemeCategory10)(i), []);

  const onWordClick = (event: React.MouseEvent<HTMLElement>, word: any) => {
    console.log('onWordClick', word);
    const hashtag = `#${word.text}`;
    // 1. API로 검색 실행
    dispatch(searchHashtag(hashtag));
    // 2. 우측 사이드바에 검색 결과 표시
    dispatch({
          type: 'UPDATE_RHS_STATE',
          state: 'search_results',
          props: {
              searchTerm: hashtag,
              isVisible: true
          }
      });
    // 3. 검색창에 검색어 표시
    dispatch({type: 'UPDATE_RHS_SEARCH_TERMS', terms: hashtag});
  }

  // const onWordMouseOver = useCallback((event: React.MouseEvent<HTMLElement>, word: any) => {
  //   console.log(`onWordMouseOver: `, word);
  // }, []);
  // const onWordMouseOut = useCallback((event: React.MouseEvent<HTMLElement>, word: any) => {
  //   console.log(`onWordMouseOut: `, word);
  // }, []);

  console.log('SiderbarRight', props);

  return (
    <div className='hashtag-plugin'>
      <div>
        <WordTable
          data={hashtags}
          onWordClick={onWordClick}
        />
      </div>
      <div>
        <WordCloud
          data={hashtags}
          fontSize={fontSize}
          rotate={rotate}
          onWordClick={onWordClick}
        />
      </div>
    </div>

  );
};

export default SiderbarRight;