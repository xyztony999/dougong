import { defineConfig } from 'vitepress';

// DR-05 官网模板骨架配置（斗拱官网站当前为 Vue 3 + Vite 站点，沿用既有构建链路；
// 本配置与 site.config.json / scripts/sync-docs.mjs / scripts/check-site.mjs 一起保持模板对齐）
export default defineConfig({
  lang: 'zh-CN',
  title: '斗拱面板（Dougong）',
  titleTemplate: ':title · 斗拱面板',
  description: '斗拱面板官网与文档站',
  srcDir: 'content',
  cleanUrls: true,
  head: [
    ['meta', { name: 'theme-color', content: '#D9482B' }],
  ],
  sitemap: { hostname: 'https://dougong.tonyxyz.com' },
  themeConfig: {
    siteTitle: '斗拱面板',
    nav: [],
    sidebar: {},
    socialLinks: [],
    footer: {
      message: '官网与文档站',
      copyright: '© 斗拱面板',
    },
  },
});
