// Explicit destinations prevent login URLs from becoming open redirects.
export function readerDestination(value: string | string[] | undefined): string {
  return typeof value === 'string' && ['/reader', '/reader/store'].includes(value) ? value : '/reader';
}
