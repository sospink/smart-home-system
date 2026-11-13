import React from 'react';
import {toast, alert, confirm} from 'amis';
import copy from 'copy-to-clipboard';

import {notifyAmisSessionExpired, readAmisAccessToken} from './api';
import RootRoute from './route/index';

export default function App(): JSX.Element {
  return (
    <RootRoute
      amisEnv={{
        fetcher: async ({url, method, data, responseType, headers}: any) => {
          const token = readAmisAccessToken();
          const normalizedMethod = String(method || 'get').trim().toUpperCase();
          let response: Response;
          try {
            response = await fetch(url, {
              method: normalizedMethod,
              headers: {
                Accept: 'application/json',
                ...(data instanceof FormData
                  ? {}
                  : {'Content-Type': 'application/json'}),
                ...(token ? {'amis-token': token} : {}),
                ...(headers || {})
              },
              body:
                ['POST', 'PUT', 'PATCH', 'DELETE'].includes(normalizedMethod)
                  ? data instanceof FormData
                    ? data
                    : data
                    ? JSON.stringify(data)
                    : undefined
                  : undefined,
              credentials: 'include'
            });
          } catch {
            throw new Error('网络请求失败，请检查平台后端和本地网络连接');
          }

          const contentType = response.headers.get('content-type') || '';
          if (!response.ok) {
            if (response.status === 401) {
              notifyAmisSessionExpired();
              throw new Error('当前会话已过期，请从主平台重新打开低代码工作台');
            }

            let errorMessage = '';
            try {
              if (contentType.includes('application/json')) {
                const errorPayload = await response.json();
                errorMessage = errorPayload?.message || errorPayload?.msg || '';
              } else {
                errorMessage = (await response.text()).trim();
              }
            } catch {
              errorMessage = '';
            }

            throw new Error(
              errorMessage
                ? `请求失败：${errorMessage}`
                : `请求失败：HTTP ${response.status}`
            );
          }

          if (responseType === 'blob') {
            return response.blob();
          }

          if (!contentType.includes('application/json')) {
            throw new Error('平台接口返回了非 JSON 数据，请检查 Amis 代理配置');
          }

          const payload = await response.json();
          return {
            status: response.status,
            statusText: response.statusText,
            headers: {'content-type': contentType},
            data:
              typeof payload?.code === 'number'
                ? {
                    status: payload.code === 200 ? 0 : payload.code,
                    msg: payload.message || '',
                    data: payload.data
                  }
                : payload
          };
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
