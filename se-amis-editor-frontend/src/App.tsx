import React from 'react';
import {toast, alert, confirm} from 'amis';
import copy from 'copy-to-clipboard';

import RootRoute from './route/index';

export default function App(): JSX.Element {
  return (
    <RootRoute
      amisEnv={{
        fetcher: async ({url, method, data, responseType, headers}: any) => {
          const response = await fetch(url, {
            method: (method || 'get').toUpperCase(),
            headers: {
              ...(data instanceof FormData
                ? {}
                : {'Content-Type': 'application/json'}),
              ...(headers || {})
            },
            body:
              method && ['post', 'put', 'patch', 'delete'].includes(method)
                ? data instanceof FormData
                  ? data
                  : data
                  ? JSON.stringify(data)
                  : undefined
                : undefined,
            credentials: 'include'
          });

          if (!response.ok) {
            throw new Error(`请求失败：${response.status}`);
          }

          if (responseType === 'blob') {
            return response.blob();
          }

          return response.json();
        },
        isCancel: () => false,
        notify: (type: 'success' | 'error' | 'info', msg: string) => {
          toast[type]
            ? toast[type](msg, type === 'error' ? '系统错误' : '系统消息')
            : console.warn('[notify]', type, msg);
        },
        alert,
        confirm,
        copy: (contents: string, options: any = {}) => {
          const ret = copy(contents, options);
          ret &&
            (!options || options.shutup !== true) &&
            toast.info('内容已拷贝到剪切板');
          return ret;
        }
      }}
    />
  );
}
