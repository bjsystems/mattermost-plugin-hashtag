import React from 'react';

import './channel_header_button.scss';

type Props = {
  shouldHighlight: boolean,
};

export default function ChannelHeaderButton(props: Props) {
  let btnClass = 'icon fa fa-hashtag';
  if (props.shouldHighlight) {
    btnClass += ' todo-plugin-icon--active';
  }

  return (
    <i className={btnClass}/>
  );
}
