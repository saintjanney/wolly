import type {ReactNode} from 'react';
import './globals.css';
export const metadata={title:'Wolly — Back Office',referrer:'no-referrer' as const};
export default function Layout({children}:{children:ReactNode}){
 // Grammarly adds body attributes before hydration. Ignore only this shell-level
 // mismatch; nested forms and components still report genuine hydration errors.
 return <html lang="en"><body suppressHydrationWarning>{children}</body></html>;
}
