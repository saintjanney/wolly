import {AccountFlow} from '../../features/accounts/account-flow';
import {readerDestination} from '../../features/reader/destination';
export default async function Page({searchParams}: {searchParams: Promise<{next?: string | string[]}>}) {
  const params = await searchParams;
  return <AccountFlow redirectTo={readerDestination(params.next)}/>;
}
