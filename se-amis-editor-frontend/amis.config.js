'use strict';
const path = require('path');
const MonacoWebpackPlugin = require('monaco-editor-webpack-plugin');
const buildAssetsRoot =
  process.env.AMIS_EDITOR_ASSETS_ROOT || resolve('./dist');
const buildAssetsPublicPath =
  process.env.AMIS_EDITOR_PUBLIC_PATH || './';
const devPort = Number(process.env.AMIS_EDITOR_DEV_PORT || 18083);
const devHost = process.env.AMIS_EDITOR_DEV_HOST || 'localhost';
const devAPITarget =
  process.env.AMIS_EDITOR_DEV_API_TARGET || 'http://127.0.0.1:8080';
// 统一路径解析
function resolve(dir) {
  return path.resolve(__dirname, dir);
}

// 包括生产和开发的环境配置信息
module.exports = {
  webpack: {
    // webpack的resolve配置
    resolve: {
      // 用于配置webpack在尝试过程中用到的后缀列表
      extensions: ['.js', '.jsx', '.ts', '.tsx','.esm.js', '.umd.js', '.min.js', '.json', '.mjs'],
      alias: {
        '@': resolve('src'),
        'react/jsx-runtime': 'react/jsx-runtime.js',
        'react-frame-component$': resolve(
          './node_modules/react-frame-component/dist/react-frame-component.esm.js'
        ),
        // $function: resolve('src/function'),
        // $utils: resolve('src/utils'),
      },
      // conditionNames: ['require']
    },
    createDeclaration: false, // 打包时是否创建ts声明文件
    ignoreNodeModules: false, // 打包时是否忽略 node_modules
    allowList: [], // ignoreNodeModules为true时生效
    projectDir: ['src'],
    template: resolve('./src/index.html'), // 使用自己的html模板
    // cssLoaderUrl: true,
    // cssLoaderUrlDir: 'editor/fontawesome-free',
    moduleRules: [], // 用于配置自定义loaders
    plugins: [], // 用于配置自定义plugins
  },
  dev: {
    entry: { // 本地调试模式的入口
      index: './src/index.tsx',
    },
    // 用于开启本地调试模式的相关配置信息
    NODE_ENV: 'development',
    ignoreNodeModules: false, // 打包时是否忽略 node_modules
    port: devPort,
    autoOpenBrowser: false,
    assetsPublicPath: '/', // 设置静态资源的引用路径（根域名+路径）
    assetsSubDirectory: '',
    hostname: devHost,
    cssSourceMap: false,
    closeHotReload: false, // 是否关闭热更新
    closeEditorClient: true, // 是否关闭自动注入editor
    proxyTable: {
      /**
       * 将含有'/apiTest'路径的api代理到'http://api-test.com.cn'上，
       * 详细使用见 https://www.webpackjs.com/configuration/dev-server/#devserver-proxy
       */
      '/api': {
        target: devAPITarget,
        ws: true,
        changeOrigin: true,
      },
    }
  },
  build: {
    entry: { // webpack构建入口
      index: './src/index.tsx',
      // editor:  './src/mobile.tsx'
    },
    // 用于构建生产环境代码的相关配置信息
    NODE_ENV: 'production',
    assetsRoot: buildAssetsRoot, // 打包后的文件绝对路径（物理路径）
    assetsPublicPath: buildAssetsPublicPath, // 设置静态资源的引用路径（根域名+路径）
    assetsSubDirectory: '', // 资源引用二级路径
    productionSourceMap: false,
    productionGzip: false,
    productionGzipExtensions: ['js', 'css', 'json'],
    plugins: [new MonacoWebpackPlugin()],
    bundleAnalyzerReport: false,
  }
};
