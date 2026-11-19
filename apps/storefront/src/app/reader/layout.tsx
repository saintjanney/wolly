import {redirect} from 'next/navigation';
import type {ReactNode} from 'react';
import {readerSession} from '../../features/reader/session';
import {ReaderShell} from '../../features/reader/reader-shell';
import {ConnectionRecovery} from '../../features/reader/connection-recovery';
export const metadata = {title: 'Wolly — Web Reader'};
export default async function ReaderLayout({children}: {children: ReactNode}) {
  const {account, unavailable} = await readerSession();
  if (unavailable) return <ConnectionRecovery/>;
  if (!account) redirect('/sign-in?next=/reader');
  return <ReaderShell name={account.firstName}>{children}</ReaderShell>;
}
