import type {SidebarsConfig} from '@docusaurus/plugin-content-docs';

const sidebars: SidebarsConfig = {
  docsSidebar: [
    {
      type: 'category',
      label: 'Getting Started',
      items: [
        'getting-started/quickstart',
        'getting-started/installation',
      ],
    },
    {
      type: 'category',
      label: 'Architecture',
      items: [
        'architecture/overview',
        'architecture/block-system',
        'architecture/data-flow',
      ],
    },
    {
      type: 'category',
      label: 'Guides',
      items: [
        'guides/configuration',
        'guides/deployment',
        'guides/ai-gateway',
      ],
    },
    {
      type: 'category',
      label: 'Plugin System',
      items: [
        'plugin-system/plugin-guide',
        'plugin-system/plugin-tutorial',
      ],
    },
    {
      type: 'category',
      label: 'API Reference',
      items: [
        'api-reference/control-plane-api',
        'api-reference/openapi',
      ],
    },
    {
      type: 'category',
      label: 'Reference',
      items: [
        'reference/configuration-reference',
        'reference/environment-variables',
      ],
    },
  ],
};

export default sidebars;
