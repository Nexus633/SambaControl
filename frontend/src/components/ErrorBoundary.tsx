import { Component, type ErrorInfo, type ReactNode } from 'react';

type TFunction = (key: string, vars?: Record<string, string | number>) => string;

type Props = {
  children: ReactNode;
  t: TFunction;
};

type State = {
  error: Error | null;
};

export default class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Samba Control render error:', error, info);
  }

  render() {
    if (!this.state.error) {
      return this.props.children;
    }
    const { t } = this.props;
    return (
      <div
        style={{
          minHeight: '100vh',
          display: 'grid',
          placeContent: 'center',
          gap: 12,
          padding: 32,
          background: '#0f1720',
          color: '#e8eef4',
          font: '14px/1.5 system-ui, sans-serif',
        }}
      >
        <h1 style={{ margin: 0, fontSize: 20 }}>{t('app.errorTitle')}</h1>
        <p style={{ margin: 0, maxWidth: 480, textAlign: 'center' }}>
          {t('app.errorMessage')}
        </p>
        <pre style={{ maxWidth: 640, overflow: 'auto', background: '#1b2631', padding: 12, borderRadius: 6 }}>
          {this.state.error.message}
        </pre>
        <button type="button" onClick={() => window.location.reload()}>
          {t('app.reloadApp')}
        </button>
      </div>
    );
  }
}
