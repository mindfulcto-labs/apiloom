import clsx from 'clsx';
import Link from '@docusaurus/Link';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import Layout from '@theme/Layout';
import Heading from '@theme/Heading';

import styles from './index.module.css';

function HomepageHeader() {
  const {siteConfig} = useDocusaurusContext();
  return (
    <header className={clsx('hero hero--primary', styles.heroBanner)}>
      <div className="container">
        <Heading as="h1" className="hero__title">
          {siteConfig.title}
        </Heading>
        <p className="hero__subtitle">{siteConfig.tagline}</p>
        <div className={styles.buttons}>
          <Link
            className="button button--secondary button--lg"
            to="/docs/getting-started/quickstart">
            Get Started
          </Link>
          <Link
            className="button button--secondary button--lg"
            href="https://github.com/cto-venkat/flex-gateway"
            style={{marginLeft: '1rem'}}>
            GitHub
          </Link>
        </div>
      </div>
    </header>
  );
}

type FeatureItem = {
  title: string;
  description: string;
};

const FeatureList: FeatureItem[] = [
  {
    title: 'AI-Native',
    description:
      'LLM proxy with multi-provider routing, token budgets, cost tracking, and SSE streaming built in from day one.',
  },
  {
    title: 'Single Dependency',
    description:
      'PostgreSQL handles config, rate limiting, and analytics. No etcd, no Redis, no Cassandra.',
  },
  {
    title: 'Plugin Architecture',
    description:
      'Every feature beyond routing implements the Block interface. Go SDK for in-process plugins, gRPC for external ones.',
  },
  {
    title: '10K RPS',
    description:
      'Sub-50ms p99 latency at 10,000 requests per second. Config reloads in under 1 second with zero dropped requests.',
  },
  {
    title: 'Apache 2.0',
    description:
      'Auth, rate limiting, and mTLS are permanently free. No license changes, no enterprise-only gates on core features.',
  },
  {
    title: 'Kubernetes-Native',
    description:
      'Helm charts, Gateway API CRDs, and an operator. Also works with Docker Compose for local development.',
  },
];

function Feature({title, description}: FeatureItem) {
  return (
    <div className={clsx('col col--4')}>
      <div className="text--center padding-horiz--md padding-vert--lg">
        <Heading as="h3">{title}</Heading>
        <p>{description}</p>
      </div>
    </div>
  );
}

function HomepageFeatures(): JSX.Element {
  return (
    <section className={styles.features}>
      <div className="container">
        <div className="row">
          {FeatureList.map((props, idx) => (
            <Feature key={idx} {...props} />
          ))}
        </div>
      </div>
    </section>
  );
}

export default function Home(): JSX.Element {
  const {siteConfig} = useDocusaurusContext();
  return (
    <Layout
      title={siteConfig.title}
      description={siteConfig.tagline}>
      <HomepageHeader />
      <main>
        <HomepageFeatures />
      </main>
    </Layout>
  );
}
