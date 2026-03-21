import {themes as prismThemes} from 'prism-react-renderer';
import type {Config} from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';

const config: Config = {
  title: 'FlexGateway',
  tagline: 'The operating system for APIs and AI agents',
  favicon: 'img/favicon.ico',

  url: 'https://flexgateway.dev',
  baseUrl: '/',

  organizationName: 'cto-venkat',
  projectName: 'flex-gateway',

  onBrokenLinks: 'warn',
  onBrokenMarkdownLinks: 'warn',

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  presets: [
    [
      'classic',
      {
        docs: {
          sidebarPath: './sidebars.ts',
          editUrl: 'https://github.com/cto-venkat/flex-gateway/tree/main/docs/',
        },
        blog: {
          showReadingTime: true,
          editUrl: 'https://github.com/cto-venkat/flex-gateway/tree/main/docs/',
        },
        theme: {
          customCss: './src/css/custom.css',
        },
      } satisfies Preset.Options,
    ],
  ],

  themes: [
    [
      '@easyops-cn/docusaurus-search-local',
      {
        hashed: true,
        language: ['en'],
      },
    ],
  ],

  themeConfig: {
    navbar: {
      title: 'FlexGateway',
      logo: {
        alt: 'FlexGateway Logo',
        src: 'img/logo.svg',
      },
      items: [
        {
          type: 'docSidebar',
          sidebarId: 'docsSidebar',
          position: 'left',
          label: 'Docs',
        },
        {
          to: '/docs/api-reference/control-plane-api',
          label: 'API Reference',
          position: 'left',
        },
        {to: '/blog', label: 'Blog', position: 'left'},
        {
          href: 'https://github.com/cto-venkat/flex-gateway',
          label: 'GitHub',
          position: 'right',
        },
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Docs',
          items: [
            {label: 'Quickstart', to: '/docs/getting-started/quickstart'},
            {label: 'Architecture', to: '/docs/architecture/overview'},
            {label: 'Plugin Guide', to: '/docs/plugin-system/plugin-guide'},
          ],
        },
        {
          title: 'Community',
          items: [
            {
              label: 'GitHub',
              href: 'https://github.com/cto-venkat/flex-gateway',
            },
            {
              label: 'Discussions',
              href: 'https://github.com/cto-venkat/flex-gateway/discussions',
            },
          ],
        },
        {
          title: 'More',
          items: [
            {label: 'Blog', to: '/blog'},
            {
              label: 'License',
              href: 'https://github.com/cto-venkat/flex-gateway/blob/main/LICENSE',
            },
          ],
        },
      ],
      copyright: `Copyright ${new Date().getFullYear()} FlexGateway Contributors. Apache License 2.0.`,
    },
    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
      additionalLanguages: ['bash', 'go', 'json', 'yaml', 'protobuf'],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;
