import React from 'react';
import {ToastComponent, AlertComponent, Spinner} from 'amis';
import {HashRouter as Router, Redirect, Route, Switch} from 'react-router-dom';

const Editor = React.lazy(() => import('./Editor'));
const Preview = React.lazy(() => import('./Preview'));
const SSO = React.lazy(() => import('./SSO'));

export default function RootRoute({amisEnv}: {amisEnv: any}) {
  return (
    <Router>
      <div className="routes-wrapper">
        <ToastComponent key="toast" position={'top-right'} />
        <AlertComponent key="alert" />
        <React.Suspense
          fallback={<Spinner overlay className="m-t-lg" size="lg" />}
        >
          <Switch>
            <Route
              path="/sso"
              render={props => <SSO {...props} amisEnv={amisEnv} />}
            />
            <Route
              path="/editor"
              render={props => <Editor {...props} amisEnv={amisEnv} />}
            />
            <Route
              path="/preview"
              render={props => <Preview {...props} amisEnv={amisEnv} />}
            />
            <Redirect to="/preview" />
          </Switch>
        </React.Suspense>
      </div>
    </Router>
  );
}
