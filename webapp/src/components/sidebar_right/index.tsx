import {connect} from 'react-redux';
import {bindActionCreators, Dispatch} from 'redux';


import SidebarRight from './sidebar_right';

const mapStateToProps = (state: ReduxState) => {
  return {
  };
};

const mapDispatchToProps = (dispatch: Dispatch) => bindActionCreators({
}, dispatch);

export default connect(mapStateToProps, mapDispatchToProps)(SidebarRight);