import type {NextConfig} from 'next';
import {PHASE_DEVELOPMENT_SERVER} from 'next/constants';

export default function config(phase: string): NextConfig {
  return {
    output: 'standalone',
    transpilePackages: ['@wolly/api-client'],
    // Builds must never overwrite the chunks used by a running dev server.
    distDir: phase === PHASE_DEVELOPMENT_SERVER ? '.next-dev' : '.next',
  };
}
