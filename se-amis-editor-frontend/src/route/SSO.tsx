import React from 'react';
import {RouteComponentProps} from 'react-router-dom';

import {consumeSSOTicket} from '../api';

interface SSOProps extends RouteComponentProps {
  amisEnv: any;
}

interface SSOState {
  loading: boolean;
  error: string;
}

export default class SSO extends React.Component<SSOProps, SSOState> {
  state: SSOState = {
    loading: true,
    error: ''
  };

  async componentDidMount() {
    const searchParams = new URLSearchParams(this.props.location.search);
    const ticket = searchParams.get('ticket') || '';
    const redirect = searchParams.get('redirect') || '/editor';

    if (!ticket) {
      this.setState({
        loading: false,
        error: '缺少单点登录票据，无法进入 Amis 子系统。'
      });
      return;
    }

    try {
      const session = await consumeSSOTicket(ticket);
      const redirectUrl = new URL(redirect, window.location.origin);
      redirectUrl.searchParams.set('amisToken', session.token.tokenValue);
      this.props.history.replace(`${redirectUrl.pathname}${redirectUrl.search}`);
    } catch (error) {
      this.setState({
        loading: false,
        error: error instanceof Error ? error.message : 'Amis 单点登录失败'
      });
    }
  }

  render() {
    if (this.state.loading) {
      return (
        <div className="smart-home-shell smart-home-shell--center">
          <div className="smart-home-empty-card">正在建立 Amis 会话...</div>
        </div>
      );
    }

    return (
      <div className="smart-home-shell smart-home-shell--center">
        <div className="smart-home-empty-card">{this.state.error}</div>
      </div>
    );
  }
}
